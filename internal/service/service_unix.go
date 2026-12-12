//go:build !windows

package service

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
)

func Run(run func(context.Context) error) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return run(ctx)
}

func Install() error {
	return errWindowsOnly
}

func Uninstall() error {
	return errWindowsOnly
}

func Status() (string, error) {
	output, err := exec.Command("systemctl", "is-active", "notifyhawinlin.service").CombinedOutput()
	state := strings.TrimSpace(string(output))
	if err != nil && state == "" {
		return "", fmt.Errorf("check service status: %w", err)
	}
	if state == "" {
		state = "unknown"
	}
	return state, nil
}

func Start() error {
	return runSystemctl("start")
}

func Stop() error {
	return runSystemctl("stop")
}

func Restart() error {
	return runSystemctl("restart")
}

func Logs() (string, error) {
	output, err := exec.Command("journalctl", "--no-pager", "-n", "200", "-u", "notifyhawinlin.service").CombinedOutput()
	if err != nil {
		return string(output), fmt.Errorf("read service logs: %w", err)
	}
	return string(output), nil
}

func runSystemctl(action string) error {
	output, err := exec.Command("systemctl", action, "notifyhawinlin.service").CombinedOutput()
	if err != nil {
		return fmt.Errorf("systemctl %s failed: %s", action, strings.TrimSpace(string(output)))
	}
	return nil
}
