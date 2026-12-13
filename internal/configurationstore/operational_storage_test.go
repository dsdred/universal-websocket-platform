//go:build windows || linux

package configurationstore

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/dsdred/universal-websocket-platform/internal/runtimecontainment"
)

func TestQualifiedOperationalStorageChecksLockedPhysicalFile(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	containmentRoot := filepath.Join(root, "containment")
	if err := os.Mkdir(containmentRoot, 0o700); err != nil {
		t.Fatal(err)
	}
	config, err := runtimecontainment.Provision(containmentRoot)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "configuration.sqlite")
	if err := Initialize(ctx, path); err != nil {
		t.Fatal(err)
	}
	expected, err := ObserveOperationalStorageIdentity(path, config)
	if err != nil {
		t.Fatal(err)
	}
	store, err := OpenQualifiedOperationalStorage(ctx, path, config, expected)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	if _, err := ObserveOperationalStorageIdentity(path, config); err == nil {
		t.Error("observed identity while another store held exclusive ownership")
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	assertRejected := func(path string, expected runtimecontainment.OperationalStorageIdentity) {
		t.Helper()
		if opened, err := OpenQualifiedOperationalStorage(ctx, path, config, expected); err == nil {
			_ = opened.Close()
			t.Fatal("opened storage with an unproved operational identity")
		}
	}
	foreign := expected
	foreign.Deployment += "1"
	assertRejected(path, foreign)
	foreign = expected
	foreign.Domain += "1"
	assertRejected(path, foreign)
	foreign = expected
	foreign.RootIdentity += "1"
	assertRejected(path, foreign)
	reopened, err := OpenQualifiedOperationalStorage(ctx, path, config, expected)
	if err != nil {
		t.Fatalf("exact open after rejected observations: %v", err)
	}
	if err := reopened.Close(); err != nil {
		t.Fatal(err)
	}

	hardLink := filepath.Join(root, "alias.sqlite")
	if err := os.Link(path, hardLink); err != nil {
		t.Fatal(err)
	}
	assertRejected(path, expected)
	if err := os.Remove(hardLink); err != nil {
		t.Fatal(err)
	}
	original := filepath.Join(root, "original.sqlite")
	if err := os.Rename(path, original); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(original)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	assertRejected(path, expected)
	if after, err := os.ReadFile(path); err != nil || string(after) != string(data) {
		t.Fatalf("rejected open changed the replacement: %v", err)
	}
}
