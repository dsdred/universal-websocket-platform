//go:build !linux && !windows

package configurationstore

import (
	"errors"
	"os"
)

func lockFile(*os.File) error {
	return errors.New("configuration storage requires Windows or Linux")
}
