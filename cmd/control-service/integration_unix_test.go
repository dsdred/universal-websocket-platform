//go:build !windows

package main

import (
	"os"
	"os/exec"
)

func configureNativeChild(*exec.Cmd) {}

func interruptNativeChild(child *os.Process) error {
	return child.Signal(os.Interrupt)
}
