package runtimecontainment

import (
	"os"

	"golang.org/x/sys/unix"
)

func inspectOperationalFile(file *os.File, _, root string) (string, string, error) {
	path, identity, err := inspectFile(file)
	if err != nil {
		return "", "", err
	}
	var held, parent unix.Statx_t
	if unix.Statx(int(file.Fd()), "", unix.AT_EMPTY_PATH, unix.STATX_MNT_ID, &held) != nil ||
		unix.Statx(unix.AT_FDCWD, root, unix.AT_SYMLINK_NOFOLLOW, unix.STATX_MNT_ID, &parent) != nil ||
		held.Mask&unix.STATX_MNT_ID == 0 || parent.Mask&unix.STATX_MNT_ID == 0 || held.Mnt_id != parent.Mnt_id {
		return "", "", errInvalidDescriptor
	}
	return path, identity, nil
}
