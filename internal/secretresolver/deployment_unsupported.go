//go:build !windows && !linux

package secretresolver

import "os"

func openManifest(name string) (*os.File, error) { return os.Open(name) }

func openRootedFile(root *os.Root, name string) (*os.File, error) { return root.Open(name) }

func singleLink(*os.File) bool { return false }
