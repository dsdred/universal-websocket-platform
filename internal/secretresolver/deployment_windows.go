//go:build windows

package secretresolver

import (
	"os"

	"golang.org/x/sys/windows"
)

func openManifest(name string) (*os.File, error) { return os.Open(name) }

func openRootedFile(root *os.Root, name string) (*os.File, error) { return root.Open(name) }

func singleLink(file *os.File) bool {
	var info windows.ByHandleFileInformation
	return windows.GetFileInformationByHandle(windows.Handle(file.Fd()), &info) == nil && info.NumberOfLinks == 1 &&
		info.FileAttributes&(windows.FILE_ATTRIBUTE_REPARSE_POINT|windows.FILE_ATTRIBUTE_DIRECTORY) == 0
}
