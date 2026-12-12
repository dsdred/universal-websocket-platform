//go:build linux

package runtimecontainment

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

const capabilityPrefix = "@uwp-runtime-containment-"

type heldCapability struct {
	fd   int
	name string
}

func tryAcquire(domain Domain) (heldCapability, bool, bool) {
	fd, err := unix.Socket(unix.AF_UNIX, unix.SOCK_STREAM|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		return heldCapability{}, false, false
	}
	capability := heldCapability{fd: fd, name: capabilityPrefix + domain.text()}
	if err := unix.Bind(fd, &unix.SockaddrUnix{Name: capability.name}); err != nil {
		_ = unix.Close(fd)
		return heldCapability{}, false, false
	}
	// The keeper retains the bound descriptor until process termination.
	return capability, true, validateHeld(capability)
}

func validateHeld(capability heldCapability) bool {
	if capability.name == "" {
		return false
	}
	address, err := unix.Getsockname(capability.fd)
	if err != nil {
		return false
	}
	bound, ok := address.(*unix.SockaddrUnix)
	flags, flagErr := unix.FcntlInt(uintptr(capability.fd), unix.F_GETFD, 0)
	return ok && bound.Name == capability.name && flagErr == nil && flags&unix.FD_CLOEXEC != 0
}

func inspectExecutionScope() (string, error) {
	boot, err := os.ReadFile("/proc/sys/kernel/random/boot_id")
	if err != nil || len(strings.TrimSpace(string(boot))) != 36 {
		return "", errInvalidDescriptor
	}
	namespace, err := os.Readlink("/proc/self/ns/net")
	if err != nil || !strings.HasPrefix(namespace, "net:[") || !strings.HasSuffix(namespace, "]") {
		return "", errInvalidDescriptor
	}
	return strings.TrimSpace(string(boot)) + "/" + namespace, nil
}

func inspectRoot(path string) (string, string, error) {
	if !filepath.IsAbs(path) {
		return "", "", errInvalidDescriptor
	}
	fd, err := unix.Openat2(unix.AT_FDCWD, path, &unix.OpenHow{
		Flags:   unix.O_RDONLY | unix.O_DIRECTORY | unix.O_CLOEXEC,
		Resolve: unix.RESOLVE_NO_SYMLINKS | unix.RESOLVE_NO_MAGICLINKS,
	})
	if err != nil {
		return "", "", errInvalidDescriptor
	}
	defer unix.Close(fd)
	canonical, identity, err := inspectLinuxFD(fd, unix.S_IFDIR)
	if err != nil || canonical != filepath.Clean(path) {
		return "", "", errInvalidDescriptor
	}
	return canonical, identity, nil
}

func inspectFile(file *os.File) (string, string, error) {
	return inspectLinuxFD(int(file.Fd()), unix.S_IFREG)
}

func inspectLinuxFD(fd int, kind uint32) (string, string, error) {
	var file unix.Stat_t
	var filesystem unix.Statfs_t
	if unix.Fstat(fd, &file) != nil || file.Mode&unix.S_IFMT != kind ||
		(kind == unix.S_IFREG && file.Nlink != 1) ||
		unix.Fstatfs(fd, &filesystem) != nil || filesystem.Type != unix.EXT4_SUPER_MAGIC {
		return "", "", errInvalidDescriptor
	}
	fdPath := fmt.Sprintf("/proc/self/fd/%d", fd)
	path, err := os.Readlink(fdPath)
	if err != nil || !filepath.IsAbs(path) || strings.HasSuffix(path, " (deleted)") {
		return "", "", errInvalidDescriptor
	}
	// The ext4 file handle differentiates recycled inode numbers.
	handle, mountID, err := unix.NameToHandleAt(unix.AT_FDCWD, fdPath, unix.AT_SYMLINK_FOLLOW)
	if err != nil || len(handle.Bytes()) == 0 {
		return "", "", errInvalidDescriptor
	}
	identity := fmt.Sprintf("%x:%x:%x", file.Dev, handle.Type(), handle.Bytes())
	if kind == unix.S_IFDIR {
		identity = fmt.Sprintf("%s:%x", identity, mountID)
	}
	return path, identity, nil
}

func validateDescriptorFile(file *os.File) error {
	_, _, err := inspectFile(file)
	return err
}

func verifyLedgerMount(root, directory, ledger string) bool {
	mount := func(path string) (uint64, bool) {
		var stat unix.Statx_t
		err := unix.Statx(unix.AT_FDCWD, path, unix.AT_SYMLINK_NOFOLLOW, unix.STATX_MNT_ID, &stat)
		return stat.Mnt_id, err == nil && stat.Mask&unix.STATX_MNT_ID != 0
	}
	rootMount, rootOK := mount(root)
	directoryMount, directoryOK := mount(directory)
	ledgerMount, ledgerOK := mount(ledger)
	return rootOK && directoryOK && ledgerOK && rootMount == directoryMount && rootMount == ledgerMount
}
