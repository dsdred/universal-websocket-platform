package configurationstore

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

func lockFile(file *os.File) error {
	fd := int(file.Fd())
	var stat unix.Stat_t
	if err := unix.Fstat(fd, &stat); err != nil {
		return err
	}
	if stat.Nlink != 1 {
		return errors.New("database files with multiple hard links are unsupported")
	}
	var filesystem unix.Statfs_t
	if err := unix.Fstatfs(fd, &filesystem); err != nil {
		return err
	}
	switch filesystem.Type {
	case unix.NFS_SUPER_MAGIC, unix.CIFS_SUPER_MAGIC, unix.SMB2_SUPER_MAGIC:
		return errors.New("configuration storage requires a local filesystem")
	}
	return unix.Flock(fd, unix.LOCK_EX|unix.LOCK_NB)
}
