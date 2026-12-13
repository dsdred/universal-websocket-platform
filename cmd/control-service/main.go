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
	"github.com/dsdred/universal-websocket-platform/internal/runtimepilot"

	httpserver "github.com/dsdred/universal-websocket-platform/internal/http"
	applog "github.com/dsdred/universal-websocket-platform/internal/log"
)

const shutdownTimeout = 10 * time.Second

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) (exitCode int) {
	if len(args) == 3 && args[0] == "runtime-containment" && args[1] == "init" {
		if err := provisionRuntimeContainment(args[2], os.Stdout); err != nil {
			applog.New(os.Stderr, slog.LevelInfo).Error("Runtime containment provisioning failed")
			return 1
		}
		return 0
	}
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
	if len(args) == 2 && args[0] == "runtime-storage" && args[1] == "observe" {
		if err := observeRuntimeStorage(path, os.Stdout); err != nil {
			logger.Error("operational storage identity unavailable")
			return 1
		}
		return 0
	}
	deployment, err := configuredRecoveryDeployment()
	if err != nil {
		logger.Error("invalid Runtime recovery deployment")
		return 1
	}
	if len(args) == 2 && args[0] == "runtime-storage" && args[1] == "migrate" {
		if err := deployment.migrate(context.Background(), path); err != nil {
			logger.Error("Runtime recovery migration failed", slog.String("error", err.Error()))
			return 1
		}
		return 0
	}
	admin := len(args) == 2 && args[0] == "operator" && (args[1] == "init" || args[1] == "reset-password")
	if len(args) != 0 && !admin {
		logger.Error("usage: control-service [--init-storage | operator init | operator reset-password | runtime-containment init <absolute-root> | runtime-storage observe|migrate]")
		return 1
	}
	store, err := deployment.open(context.Background(), path)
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
	containment, authority, err := configuredRuntimeContainment(context.Background())
	if err != nil {
		logger.Error("Runtime containment unavailable before startup")
		return 1
	}
	recoveryStorage, err := store.RuntimeRecoveryStorage(context.Background())
	if err != nil {
		logger.Error("Runtime storage schema unavailable")
		return 1
	}
	if recoveryStorage {
		if deployment == nil || authority == nil {
			logger.Error("Runtime recovery requires qualified deployment and containment")
			return 1
		}
		summary, err := store.RecoverLegacyAtStartup(context.Background(), path, deployment.descriptor, deployment.storage, authority)
		if err != nil {
			logger.Error("Runtime recovery startup unavailable")
			return 1
		}
		if err := store.AttachNativeRuntime(context.Background(), path, deployment.descriptor, deployment.storage, authority); err != nil {
			logger.Error("Runtime native admission unavailable")
			return 1
		}
		logger.Info("Runtime legacy recovery assessed", slog.Int("clean", summary.Clean),
			slog.Int("released", summary.Released), slog.Int("deferred", summary.Deferred))
	} else if containment != nil {
		if err := store.EnableRuntimeOperationalStorage(context.Background()); err != nil {
			logger.Error("Runtime operational storage unavailable before startup")
			return 1
		}
	}
	dependencies, err := runtimeDependencies()
	if err != nil {
		logger.Error("Runtime resolver unavailable")
		return 1
	}
	managed, err := runtimepilot.New(store, containment, dependencies)
	if err != nil {
		logger.Error("Runtime composition unavailable")
		return 1
	}
	server := httpserver.New(address, configurationstudio.RegisterRoutes, store.RegisterRoutes, managed.RegisterRoutes)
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
	containmentLost := watchRuntimeContainment(signalContext, containment)

	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.ListenAndServe()
	}()

	var serveExited bool
	select {
	case err := <-serverErrors:
		serveExited = true
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("control service stopped", slog.String("error", err.Error()))
			exitCode = 1
		}
	case <-signalContext.Done():
		logger.Info("shutdown signal received", slog.String("service", "control-service"))
	case <-containmentLost:
		exitCode = 1
		logger.Error("Runtime containment lost; stopping Control Service")
	}

	shutdownContext, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := managed.Shutdown(shutdownContext); err != nil {
		logger.Error("Runtime shutdown outcome is unproved")
		exitCode = 1
	}
	if err := server.Shutdown(shutdownContext); err != nil {
		logger.Error("graceful shutdown failed", slog.String("error", err.Error()))
		_ = server.Close()
		return 1
	}

	if !serveExited {
		if err := <-serverErrors; err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("control service stopped during shutdown", slog.String("error", err.Error()))
			return 1
		}
	}

	if exitCode == 0 {
		logger.Info("control service stopped gracefully", slog.String("service", "control-service"))
	}
	return exitCode
}
