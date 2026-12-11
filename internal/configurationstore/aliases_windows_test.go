package configurationstore

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func ownershipAliases(t *testing.T, path string) []string {
	t.Helper()
	aliases := []string{strings.ToUpper(path)}
	root := t.TempDir()
	link := filepath.Join(root, "symlink.sqlite")
	if err := os.Symlink(path, link); err == nil {
		aliases = append(aliases, link)
	} else {
		t.Logf("file symlink creation unavailable: %v", err)
	}
	junction := filepath.Join(root, "junction")
	if out, err := exec.Command("cmd.exe", "/d", "/c", "mklink", "/J", junction, filepath.Dir(path)).CombinedOutput(); err == nil {
		aliases = append(aliases, filepath.Join(junction, filepath.Base(path)))
	} else {
		t.Logf("junction fixture unavailable: %v (%s)", err, out)
	}
	return aliases
}
