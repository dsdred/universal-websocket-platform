package configurationstore

import (
	"context"
	"errors"
	"os"

	"github.com/dsdred/universal-websocket-platform/internal/runtimecontainment"
)

var errOperationalStorageIdentity = errors.New("configuration database operational identity is unproved")

// OpenQualifiedOperationalStorage opens an existing database under the
// normal exclusive lock and requires independently provisioned identity.
// The deployment is responsible for a protected, stable SQL namespace.
func OpenQualifiedOperationalStorage(ctx context.Context, path string, config runtimecontainment.LocalConfig, expected runtimecontainment.OperationalStorageIdentity) (*Store, error) {
	return open(ctx, path, false, func(file *os.File) error {
		return checkOperationalStorageIdentity(file, path, config, expected)
	})
}

func checkOperationalStorageIdentity(file *os.File, path string, config runtimecontainment.LocalConfig, expected runtimecontainment.OperationalStorageIdentity) error {
	actual, err := runtimecontainment.ObserveLockedOperationalFile(config, path, file)
	if err != nil || actual != expected {
		return errOperationalStorageIdentity
	}
	return nil
}

// ObserveOperationalStorageIdentity reads native identity under the exclusive
// store lock without opening SQLite. This does not establish trusted history.
func ObserveOperationalStorageIdentity(path string, config runtimecontainment.LocalConfig) (runtimecontainment.OperationalStorageIdentity, error) {
	canonical, err := localPath(path, false)
	if err != nil {
		return runtimecontainment.OperationalStorageIdentity{}, err
	}
	file, err := os.OpenFile(canonical, os.O_RDWR, 0)
	if err != nil {
		return runtimecontainment.OperationalStorageIdentity{}, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return runtimecontainment.OperationalStorageIdentity{}, errOperationalStorageIdentity
	}
	if err := lockFile(file); err != nil {
		return runtimecontainment.OperationalStorageIdentity{}, err
	}
	if _, err := readHeaderVersion(file); err != nil {
		return runtimecontainment.OperationalStorageIdentity{}, err
	}
	return runtimecontainment.ObserveLockedOperationalFile(config, path, file)
}
