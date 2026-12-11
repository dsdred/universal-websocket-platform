package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/dsdred/universal-websocket-platform/internal/config"
	"github.com/dsdred/universal-websocket-platform/internal/configurationstore"
	"github.com/dsdred/universal-websocket-platform/internal/configurationstudio"
	"github.com/dsdred/universal-websocket-platform/internal/operatorsecurity"

	httpserver "github.com/dsdred/universal-websocket-platform/internal/http"
	applog "github.com/dsdred/universal-websocket-platform/internal/log"
)

const shutdownTimeout = 10 * time.Second

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) (exitCode int) {
	cfg, err := config.Load()
	if err != nil {
		applog.New(os.Stdout, slog.LevelInfo).Error("invalid configuration", slog.String("error", err.Error()))
		return 1
	}

	logger := applog.New(os.Stdout, cfg.Log.Level)
	address := net.JoinHostPort(cfg.HTTP.Host, strconv.Itoa(cfg.HTTP.Port))
	path, err := config.StoragePath()
	if err != nil {
		logger.Error("invalid storage configuration", slog.String("error", err.Error()))
		return 1
	}
	if len(args) == 1 && args[0] == "--init-storage" {
		if err := configurationstore.Initialize(context.Background(), path); err != nil {
			logger.Error("could not initialize configuration storage", slog.String("error", err.Error()))
			return 1
		}
		logger.Info("configuration storage initialized")
		return 0
	}
	admin := len(args) == 2 && args[0] == "operator" && (args[1] == "init" || args[1] == "reset-password")
	if len(args) != 0 && !admin {
		logger.Error("usage: control-service [--init-storage | operator init | operator reset-password]")
		return 1
	}
	store, err := configurationstore.Open(context.Background(), path)
	if err != nil {
		logger.Error("could not open configuration storage", slog.String("error", err.Error()))
		return 1
	}
	defer func() {
		if err := store.Close(); err != nil {
			logger.Error("could not close configuration storage", slog.String("error", err.Error()))
			exitCode = 1
		}
	}()
	if admin {
		if err := administerOperator(store, args[1] == "reset-password", logger); err != nil {
			logger.Error("operator administration failed", slog.String("error", err.Error()))
			return 1
		}
		return 0
	}
	verifier, err := store.OperatorVerifier(context.Background())
	if err != nil {
		if errors.Is(err, configurationstore.ErrOperatorUninitialized) {
			logger.Error(err.Error())
		} else {
			logger.Error("could not read operator configuration")
		}
		return 1
	}
	origin, configured := os.LookupEnv("UWP_OPERATOR_ORIGIN")
	if configured && origin == "" {
		logger.Error("UWP_OPERATOR_ORIGIN is set but empty")
		return 1
	}
	profile, err := operatorsecurity.NewProfile(address, origin)
	if err != nil {
		logger.Error("invalid operator network configuration", slog.String("error", err.Error()))
		return 1
	}
	gate, err := operatorsecurity.New(profile, verifier, logger)
	if err != nil {
		logger.Error("operator verifier is invalid; recover with operator reset-password")
		return 1
	}
	server := httpserver.New(address, configurationstudio.RegisterRoutes, store.RegisterRoutes)
	server.Handler = gate.Protect(server.Handler)
	logLevel := strings.ToLower(cfg.Log.Level.String())

	logger.Info(
		"starting service",
		slog.String("service", "control-service"),
		slog.String("address", address),
		slog.String("log_level", logLevel),
	)

	signalContext, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if errors.Is(err, http.ErrServerClosed) {
			return 0
		}

		logger.Error("control service stopped", slog.String("error", err.Error()))
		return 1
	case <-signalContext.Done():
		logger.Info("shutdown signal received", slog.String("service", "control-service"))
	}

	shutdownContext, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := server.Shutdown(shutdownContext); err != nil {
		logger.Error("graceful shutdown failed", slog.String("error", err.Error()))
		_ = server.Close()
		return 1
	}

	if err := <-serverErrors; err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("control service stopped during shutdown", slog.String("error", err.Error()))
		return 1
	}

	logger.Info("control service stopped gracefully", slog.String("service", "control-service"))
	return 0
}
