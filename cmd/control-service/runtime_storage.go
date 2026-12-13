package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"

	"github.com/dsdred/universal-websocket-platform/internal/configurationstore"
	"github.com/dsdred/universal-websocket-platform/internal/runtimecontainment"
)

func observeRuntimeStorage(path string, output io.Writer) error {
	descriptor, err := readRuntimeDescriptor(os.Getenv(runtimeDescriptorEnv))
	if err != nil {
		return err
	}
	identity, err := configurationstore.ObserveOperationalStorageIdentity(path, descriptor)
	if err != nil {
		return err
	}
	return json.NewEncoder(output).Encode(identity)
}

const runtimeStorageExpectationEnv = "UWP_RUNTIME_STORAGE_EXPECTATION"

type recoveryDeployment struct {
	descriptor runtimecontainment.LocalConfig
	storage    runtimecontainment.OperationalStorageIdentity
}

func configuredRecoveryDeployment() (*recoveryDeployment, error) {
	encoded, configured := os.LookupEnv(runtimeStorageExpectationEnv)
	if !configured {
		return nil, nil
	}
	descriptor, err := readRuntimeDescriptor(os.Getenv(runtimeDescriptorEnv))
	if err != nil {
		return nil, err
	}
	if len(encoded) == 0 || len(encoded) > maxRuntimeDescriptorBytes {
		return nil, errRuntimeDescriptor
	}
	var expected runtimecontainment.OperationalStorageIdentity
	decoder := json.NewDecoder(strings.NewReader(encoded))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&expected); err != nil {
		return nil, errRuntimeDescriptor
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		return nil, errRuntimeDescriptor
	}
	return &recoveryDeployment{descriptor: descriptor, storage: expected}, nil
}

func (d *recoveryDeployment) open(ctx context.Context, path string) (*configurationstore.Store, error) {
	if d == nil {
		return configurationstore.Open(ctx, path)
	}
	return configurationstore.OpenQualifiedOperationalStorage(ctx, path, d.descriptor, d.storage)
}

func (d *recoveryDeployment) migrate(ctx context.Context, path string) error {
	if d == nil {
		return errors.New("Runtime migration requires independent storage identity")
	}
	return configurationstore.MigrateRuntimeRecoveryStorage(ctx, path, d.descriptor, d.storage)
}
