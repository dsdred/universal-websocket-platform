//go:build linux

package secretresolver

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

func TestDeploymentRefusesFIFOAndSymbolicAliases(t *testing.T) {
	root := t.TempDir()
	fifo := filepath.Join(root, "fifo")
	if err := unix.Mkfifo(fifo, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewDeployment(root, fifo); !errors.Is(err, ErrInvalidSecretReference) {
		t.Fatalf("FIFO manifest: %v", err)
	}
	other := t.TempDir()
	if err := os.WriteFile(filepath.Join(other, "key"), []byte("fixture"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(other, filepath.Join(root, "linked")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("linked/key", filepath.Join(root, "key")); err != nil {
		t.Fatal(err)
	}
	directory, err := os.OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	defer directory.Close()
	for _, name := range []string{"fifo", "key", "linked/key"} {
		if _, err := readRootedSecret(directory, name); !errors.Is(err, ErrSecretNotFound) {
			t.Fatalf("unsafe secret %s was opened: %v", name, err)
		}
	}
}

func TestDeploymentRefusesMountedDescendant(t *testing.T) {
	shared, err := os.MkdirTemp("/dev/shm", "uwp-secret-mount-")
	if err != nil {
		t.Skipf("separate native tmpfs unavailable: %v", err)
	}
	defer os.RemoveAll(shared)
	key := filepath.Join(shared, "fixture")
	if err := os.WriteFile(key, []byte("fixture"), 0o600); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot("/")
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if _, err := readRootedSecret(root, strings.TrimPrefix(key, "/")); !errors.Is(err, ErrSecretNotFound) {
		t.Fatalf("mounted descendant was opened: %v", err)
	}
}
