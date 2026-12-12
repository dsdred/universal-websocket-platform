//go:build linux

package runtimecontainment

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

func TestLinuxRejectsForeignExecutionNamespaceBeforeLedgerWrite(t *testing.T) {
	if err := exec.Command("unshare", "-Urn", "true").Run(); err != nil {
		t.Skipf("test environment cannot create an isolated network namespace: %v", err)
	}
	domain := testDomain(t)
	config := provisionForTest(t, domain, t.TempDir())
	command := helperCommand(domain, config, false)
	input := append([]string{"-Urn", "--", command.Path}, command.Args[1:]...)
	foreign := exec.Command("unshare", input...)
	foreign.Env = command.Env
	output, err := foreign.CombinedOutput()
	if err != nil || !strings.Contains(string(output), "UNAVAILABLE") {
		t.Fatalf("foreign namespace was not refused: %v\n%s", err, output)
	}
	assertProvisionedEmpty(t, domain, config)
	if got := runHelper(t, domain, config); !strings.HasPrefix(got, "ACTIVE ") {
		t.Fatalf("provisioned namespace refused after foreign attempt: %q", got)
	}
}

func TestLinuxRejectsUnexpectedExecutionScopeAndLedgerAliases(t *testing.T) {
	domain := testDomain(t)
	config := provisionForTest(t, domain, t.TempDir())
	wrongScope := config
	wrongScope.ExpectedExecutionScope += "-mismatch"
	assertUnavailable(t, runHelper(t, domain, wrongScope))
	assertProvisionedEmpty(t, domain, config)

	path := ledgerPath(config.RootDir, domain)
	hardLink := filepath.Join(config.RootDir, "alternate.db")
	if err := os.Link(path, hardLink); err != nil {
		t.Fatal(err)
	}
	assertFatal(t, runHelper(t, domain, config))
	if err := os.Remove(hardLink); err != nil {
		t.Fatal(err)
	}
	assertProvisionedEmpty(t, domain, config)
}

func assertProvisionedEmpty(t *testing.T, domain Domain, config LocalConfig) {
	t.Helper()
	descriptor, valid := parseDescriptor(domain, config)
	if !valid {
		t.Fatal("invalid fixture descriptor")
	}
	db, err := openExistingProvisioned(domain, descriptor)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, empty, err := readTail(db, domain)
	if err != nil || !empty {
		t.Fatalf("rejected process changed the ledger: empty=%v err=%v", empty, err)
	}
}

func TestLinuxLostCapabilityPreventsSameProcessReacquisition(t *testing.T) {
	domain := testDomain(t)
	config := provisionForTest(t, domain, t.TempDir())
	authority, ok := AcquireProcessContainment(domain, config).Authority()
	if !ok {
		t.Fatal("original acquisition failed")
	}
	if err := unix.Close(authority.keeper.capability.fd); err != nil {
		t.Fatal(err)
	}
	if authority.IsAuthoritative() {
		t.Fatal("closed capability still proved current")
	}
	if result := AcquireProcessContainment(domain, config); !result.IsUnavailable() {
		t.Fatal("lost capability reacquired in the same process")
	}
}

func TestLinuxRejectsAuthenticRootMountedThroughAlias(t *testing.T) {
	probe := t.TempDir()
	if err := exec.Command("unshare", "-Urm", "/bin/sh", "-c",
		"mount --bind \"$1\" \"$1\"", "test", probe).Run(); err != nil {
		t.Skipf("test environment cannot create an isolated bind mount: %v", err)
	}
	domain := testDomain(t)
	config := provisionForTest(t, domain, t.TempDir())
	command := helperCommand(domain, config, false)
	input := append([]string{"-Urm", "/bin/sh", "-c",
		"mount --bind \"$1\" \"$1\" && shift && exec \"$@\"", "test",
		config.RootDir, command.Path}, command.Args[1:]...)
	aliased := exec.Command("unshare", input...)
	aliased.Env = command.Env
	output, err := aliased.CombinedOutput()
	if err != nil || !strings.Contains(string(output), "FATAL") {
		t.Fatalf("same-path bind mount was not refused: %v\n%s", err, output)
	}
	assertProvisionedEmpty(t, domain, config)
}
