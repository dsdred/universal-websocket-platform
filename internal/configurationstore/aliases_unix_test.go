//go:build !windows

package configurationstore

import (
	"os"
	"path/filepath"
	"testing"
)

func ownershipAliases(t *testing.T, path string) []string {
	t.Helper()
	link := filepath.Join(filepath.Dir(path), "symbolic.sqlite")
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	return []string{link}
}
