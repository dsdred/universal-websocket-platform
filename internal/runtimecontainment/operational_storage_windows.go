package runtimecontainment

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

func inspectOperationalFile(file *os.File, originalPath, root string) (string, string, error) {
	handle := windows.Handle(file.Fd())
	if validateDescriptorFile(file) != nil {
		return "", "", errInvalidDescriptor
	}
	// Inspect every ancestor, including junctions whose target might otherwise
	// resolve to the expected directory.
	leaf, err := windows.UTF16PtrFromString(originalPath)
	if err != nil {
		return "", "", errInvalidDescriptor
	}
	attributes, err := windows.GetFileAttributes(leaf)
	if err != nil || attributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
		return "", "", errInvalidDescriptor
	}
	for component := root; ; component = filepath.Dir(component) {
		name, err := windows.UTF16PtrFromString(component)
		if err != nil {
			return "", "", errInvalidDescriptor
		}
		attributes, err := windows.GetFileAttributes(name)
		if err != nil || attributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
			return "", "", errInvalidDescriptor
		}
		if component == filepath.Dir(component) {
			break
		}
	}
	var filesystem [windows.MAX_PATH + 1]uint16
	if windows.GetVolumeInformationByHandle(handle, nil, 0, nil, nil, nil, &filesystem[0], uint32(len(filesystem))) != nil ||
		!strings.EqualFold(windows.UTF16ToString(filesystem[:]), "NTFS") {
		return "", "", errInvalidDescriptor
	}
	var info windows.ByHandleFileInformation
	// FILE_ID_INFO is aligned to its 64-bit volume serial field.
	var id struct {
		Volume uint64
		FileID [16]byte
	}
	if windows.GetFileInformationByHandle(handle, &info) != nil ||
		windows.GetFileInformationByHandleEx(handle, windows.FileIdInfo, (*byte)(unsafe.Pointer(&id)), uint32(unsafe.Sizeof(id))) != nil ||
		id.Volume == 0 || id.FileID == [16]byte{} || info.CreationTime == (windows.Filetime{}) {
		return "", "", errInvalidDescriptor
	}
	path, err := finalPath(handle)
	if err != nil {
		return "", "", err
	}
	identity := fmt.Sprintf("%016x:%x:%08x%08x", id.Volume, id.FileID, info.CreationTime.HighDateTime, info.CreationTime.LowDateTime)
	return strings.ToLower(path), identity, nil
}
