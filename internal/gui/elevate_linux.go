//go:build linux

package gui

import (
	"fmt"
	"os"
	"os/exec"
)

func ensureElevated() (bool, error) {
	if os.Geteuid() == 0 {
		return true, nil
	}
	pkexec, err := exec.LookPath("pkexec")
	if err != nil {
		return false, fmt.Errorf("the GUI needs root privileges; install polkit and run it with pkexec")
	}
	executable, err := os.Executable()
	if err != nil {
		return false, err
	}
	args := append([]string{executable}, os.Args[1:]...)
	if err := exec.Command(pkexec, args...).Start(); err != nil {
		return false, fmt.Errorf("request root privileges: %w", err)
	}
	return false, nil
}
