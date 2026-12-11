package main

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"syscall"
	"testing"

	"golang.org/x/sys/windows"
)

func configureNativeChild(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NEW_CONSOLE, HideWindow: true}
}

func interruptNativeChild(child *os.Process) error {
	cmd := exec.Command(os.Args[0], "-test.run=^TestSendControlServiceInterrupt$")
	cmd.Env = append(os.Environ(), "UWP_TEST_INTERRUPT_TARGET="+strconv.Itoa(child.Pid))
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("send console interrupt: %w\n%s", err, output)
	}
	return nil
}

// Send CTRL_BREAK only to the hidden console created for the tested binary.
func TestSendControlServiceInterrupt(t *testing.T) {
	target := os.Getenv("UWP_TEST_INTERRUPT_TARGET")
	if target == "" {
		return
	}
	pid, err := strconv.Atoi(target)
	if err != nil {
		t.Fatal(err)
	}
	dll := windows.NewLazySystemDLL("kernel32.dll")
	_, _, _ = dll.NewProc("FreeConsole").Call()
	if ok, _, err := dll.NewProc("AttachConsole").Call(uintptr(pid)); ok == 0 {
		t.Fatal(err)
	}
	callback := syscall.NewCallback(func(event uint32) uintptr { return 1 })
	if ok, _, err := dll.NewProc("SetConsoleCtrlHandler").Call(callback, 1); ok == 0 {
		t.Fatal(err)
	}
	if ok, _, err := dll.NewProc("GenerateConsoleCtrlEvent").Call(1, 0); ok == 0 {
		t.Fatal(err)
	}
}
