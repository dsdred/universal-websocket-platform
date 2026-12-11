package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/dsdred/universal-websocket-platform/internal/configurationstore"
	"github.com/dsdred/universal-websocket-platform/internal/operatorsecurity"
	"golang.org/x/term"
)

func administerOperator(store *configurationstore.Store, reset bool, logger *slog.Logger) error {
	_, err := store.OperatorVerifier(context.Background())
	switch {
	case !reset && err == nil:
		return errors.New("operator is already configured")
	case !reset && !errors.Is(err, configurationstore.ErrOperatorUninitialized):
		return err
	case reset && err != nil:
		return err
	}
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return errors.New("operator password requires an interactive terminal")
	}
	first, err := promptPassword(fd, "Operator password: ")
	if err != nil {
		return err
	}
	defer clear(first)
	second, err := promptPassword(fd, "Repeat operator password: ")
	if err != nil {
		return err
	}
	defer clear(second)
	if !bytes.Equal(first, second) {
		return errors.New("passwords do not match")
	}
	verifier, err := operatorsecurity.HashPassword(first)
	if err != nil {
		return err
	}
	if err = store.ConfigureOperator(context.Background(), verifier, reset); err != nil {
		return errors.New("operator configuration failed; verify SQLite integrity and access")
	}
	if reset {
		logger.Info("operator credentials changed")
	} else {
		logger.Info("operator initialized")
	}
	return nil
}

func promptPassword(fd int, prompt string) ([]byte, error) {
	fmt.Fprint(os.Stderr, prompt)
	password, err := term.ReadPassword(fd)
	fmt.Fprintln(os.Stderr)
	if err != nil {
		clear(password)
		return nil, errors.New("could not read operator password from terminal")
	}
	return password, nil
}
