package runtimecontainment

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// OperationalStorageIdentity ties a physical SQLite file to a deployment and
// its containment domain. An observation only becomes an expectation through
// independent, trusted deployment provisioning.
type OperationalStorageIdentity struct {
	Domain         string
	Deployment     string
	ExecutionScope string
	Root           string
	RootIdentity   string
	Name           string
	FileIdentity   string
}

// ObserveLockedOperationalFile inspects the actual operational file handle.
// The caller must hold exclusive ownership and use a deployment namespace
// protected for the lifetime of the SQL connection.
func ObserveLockedOperationalFile(config LocalConfig, path string, file *os.File) (OperationalStorageIdentity, error) {
	domain, err := ParseDomain(config.ExpectedDomain)
	if err != nil {
		return OperationalStorageIdentity{}, err
	}
	d, ok := parseDescriptor(domain, config)
	if !ok || !d.matchesExecutionScope() || file == nil || !filepath.IsAbs(path) || path != filepath.Clean(path) {
		return OperationalStorageIdentity{}, errInvalidDescriptor
	}
	root := filepath.Dir(path)
	canonicalRoot, rootIdentity, err := inspectRoot(root)
	if err != nil || !sameOperationalPath(root, canonicalRoot) {
		return OperationalStorageIdentity{}, errInvalidDescriptor
	}
	filePath, fileIdentity, err := inspectOperationalFile(file, path, root)
	if err != nil || !sameOperationalPath(path, filePath) || fileIdentity == "" {
		return OperationalStorageIdentity{}, errInvalidDescriptor
	}
	// A rename or alias observed at this cut invalidates the observation. The
	// namespace protection remains necessary across the path-based SQL open.
	pathInfo, err := os.Lstat(path)
	if err != nil || !pathInfo.Mode().IsRegular() {
		return OperationalStorageIdentity{}, errInvalidDescriptor
	}
	fileInfo, err := file.Stat()
	if err != nil || !os.SameFile(pathInfo, fileInfo) {
		return OperationalStorageIdentity{}, errInvalidDescriptor
	}
	return OperationalStorageIdentity{
		Domain: config.ExpectedDomain, Deployment: config.StorageAuthorityID, ExecutionScope: config.ExpectedExecutionScope,
		Root: canonicalRoot, RootIdentity: rootIdentity, Name: filepath.Base(filePath), FileIdentity: fileIdentity,
	}, nil
}

func sameOperationalPath(path, canonical string) bool {
	if runtime.GOOS == "windows" {
		return len(filepath.VolumeName(path)) == 2 && strings.EqualFold(path, strings.TrimPrefix(canonical, `\\?\`))
	}
	return path == canonical
}

// FenceOperationalDeployment invalidates the keeper for its matching
// deployment after the application detects a shared storage identity failure.
func (a *ActiveAuthority) FenceOperationalDeployment(config LocalConfig) {
	domain, err := ParseDomain(config.ExpectedDomain)
	if err != nil || a == nil || a.keeper == nil || a.keeper.domain != domain {
		return
	}
	expected, ok := parseDescriptor(domain, config)
	if ok && a.keeper.descriptor == expected {
		a.keeper.publishFatal()
	}
}

// MatchesOperationalDeployment confirms that config names the exact protected
// containment deployment of this currently authoritative keeper.
func (a *ActiveAuthority) MatchesOperationalDeployment(ctx context.Context, config LocalConfig) bool {
	domain, err := ParseDomain(config.ExpectedDomain)
	if err != nil || a == nil || a.keeper == nil || a.keeper.domain != domain {
		return false
	}
	expected, ok := parseDescriptor(domain, config)
	return ok && a.keeper.descriptor == expected &&
		a.ReadGeneration(ctx, domain, a.CurrentGeneration()).Kind() == EvidenceGenerationLive
}
