//go:build !windows && !linux

package runtimecontainment

import "os"

func inspectOperationalFile(*os.File, string, string) (string, string, error) {
	return "", "", errInvalidDescriptor
}
