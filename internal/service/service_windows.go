//go:build windows

package service

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"syscall"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

const serviceName = "NotifyHAWinLin"

func Run(run func(context.Context) error) error {
	isService, err := svc.IsWindowsService()
	if err != nil {
		return err
	}
	if !isService {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		return run(ctx)
	}
	return svc.Run(serviceName, serviceHandler{run: run})
}

func Install() error {
	manager, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer manager.Disconnect()

	executable, err := os.Executable()
	if err != nil {
		return err
	}
	cfg := mgr.Config{
		DisplayName: "Notify Home Assistant OS",
		Description: "Publishes this computer's operating system to Home Assistant over MQTT.",
		StartType:   mgr.StartAutomatic,
	}
	service, err := manager.CreateService(serviceName, executable, cfg)
	if err != nil {
		if !errors.Is(err, windows.ERROR_SERVICE_EXISTS) {
			return err
		}
		service, err = manager.OpenService(serviceName)
		if err != nil {
			return err
		}
		existingConfig, err := service.Config()
		if err != nil {
			service.Close()
			return err
		}
		existingConfig.BinaryPathName = executable
		existingConfig.DisplayName = cfg.DisplayName
		existingConfig.Description = cfg.Description
		existingConfig.StartType = cfg.StartType
		if err := service.UpdateConfig(existingConfig); err != nil {
			service.Close()
			return err
		}
	}
	defer service.Close()
	status, err := service.Query()
	if err != nil {
		return err
	}
	if status.State == svc.Running || status.State == svc.StartPending {
		return nil
	}
	return service.Start()
}

func Uninstall() error {
	manager, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer manager.Disconnect()
	service, err := manager.OpenService(serviceName)
	if err != nil {
		return err
	}
	defer service.Close()
	_, _ = service.Control(svc.Stop)
	return service.Delete()
}

type serviceHandler struct {
	run func(context.Context) error
}

func (h serviceHandler) Execute(_ []string, requests <-chan svc.ChangeRequest, statuses chan<- svc.Status) (bool, uint32) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	statuses <- svc.Status{State: svc.StartPending}
	done := make(chan error, 1)
	go func() { done <- h.run(ctx) }()

	status := svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}
	statuses <- status
	for {
		select {
		case request := <-requests:
			switch request.Cmd {
			case svc.Interrogate:
				statuses <- status
			case svc.Stop, svc.Shutdown:
				statuses <- svc.Status{State: svc.StopPending}
				cancel()
				err := <-done
				if err != nil {
					return false, 1
				}
				return false, 0
			}
		case err := <-done:
			if err != nil && !errors.Is(err, context.Canceled) {
				return false, 1
			}
			return false, 0
		}
	}
}
