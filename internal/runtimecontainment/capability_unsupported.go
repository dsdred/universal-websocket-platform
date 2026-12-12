//go:build !windows && !linux

package runtimecontainment

import "os"

type heldCapability struct{}

func tryAcquire(Domain) (heldCapability, bool, bool) { return heldCapability{}, false, false }
func validateHeld(heldCapability) bool               { return false }
func inspectExecutionScope() (string, error)         { return "", errInvalidDescriptor }
func verifyLedgerMount(string, string, string) bool  { return false }
func validateDescriptorFile(*os.File) error          { return errInvalidDescriptor }
func inspectRoot(string) (string, string, error) {
	return "", "", errInvalidDescriptor
}
func inspectFile(*os.File) (string, string, error) { return "", "", errInvalidDescriptor }
