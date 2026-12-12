//go:build windows

package gui

import (
	"fmt"
	"os"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

func ensureElevated() (bool, error) {
	if windows.GetCurrentProcessToken().IsElevated() {
		return true, nil
	}
	executable, err := os.Executable()
	if err != nil {
		return false, err
	}
	application, err := windows.UTF16PtrFromString(executable)
	if err != nil {
		return false, err
	}
	verb, _ := windows.UTF16PtrFromString("runas")
	args := make([]string, 0, len(os.Args)-1)
	for _, arg := range os.Args[1:] {
		args = append(args, syscall.EscapeArg(arg))
	}
	parameters, err := windows.UTF16PtrFromString(strings.Join(args, " "))
	if err != nil {
		return false, err
	}
	directory, err := os.Getwd()
	if err != nil {
		return false, err
	}
	directoryPtr, err := windows.UTF16PtrFromString(directory)
	if err != nil {
		return false, err
	}
	procedure := windows.NewLazySystemDLL("shell32.dll").NewProc("ShellExecuteW")
	result, _, _ := procedure.Call(
		0,
		uintptr(unsafe.Pointer(verb)),
		uintptr(unsafe.Pointer(application)),
		uintptr(unsafe.Pointer(parameters)),
		uintptr(unsafe.Pointer(directoryPtr)),
		1,
	)
	if result <= 32 {
		return false, fmt.Errorf("Windows elevation request failed (ShellExecute error %d)", result)
	}
	return false, nil
}
