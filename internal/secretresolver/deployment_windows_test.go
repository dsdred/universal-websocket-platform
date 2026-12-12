//go:build windows

package secretresolver

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestDeploymentRefusesJunctionDescendant(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "key"), []byte("fixture"), 0o600); err != nil {
		t.Fatal(err)
	}
	junction := filepath.Join(root, "junction")
	if out, err := exec.Command("cmd.exe", "/c", "mklink", "/J", junction, outside).CombinedOutput(); err != nil {
		t.Fatalf("junction fixture: %v, %s", err, out)
	}
	directory, err := os.OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	defer directory.Close()
	if _, err := readRootedSecret(directory, "junction/key"); !errors.Is(err, ErrSecretNotFound) {
		t.Fatalf("junction was traversed: %v", err)
	}
}
