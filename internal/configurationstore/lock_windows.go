package configurationstore

import (
	"errors"
	"os"

	"golang.org/x/sys/windows"
)

func lockFile(file *os.File) error {
	handle := windows.Handle(file.Fd())
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(handle, &info); err != nil {
		return err
	}
	if info.NumberOfLinks != 1 {
		return errors.New("database files with multiple hard links are unsupported")
	}
	root, err := windows.UTF16PtrFromString(file.Name()[:2] + "\\")
	if err != nil {
		return err
	}
	switch windows.GetDriveType(root) {
	case windows.DRIVE_FIXED, windows.DRIVE_REMOVABLE:
	default:
		return errors.New("configuration storage requires a local filesystem")
	}

	// SQLite locks bytes starting at 0x40000000. Use a separate byte well
	// beyond SQLite's page range, without locking bytes the engine reads.
	overlapped := windows.Overlapped{OffsetHigh: 1 << 16}
	return windows.LockFileEx(handle, windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &overlapped)
}
