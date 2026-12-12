package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/quietvw/NotifyHAWinLin/internal/config"
	"github.com/quietvw/NotifyHAWinLin/internal/gui"
	"github.com/quietvw/NotifyHAWinLin/internal/mqtt"
	"github.com/quietvw/NotifyHAWinLin/internal/service"
)

func main() {
	configPath := flag.String("config", "", "path to the JSON configuration file")
	installService := flag.Bool("install-service", false, "install and start the Windows service")
	uninstallService := flag.Bool("uninstall-service", false, "stop and remove the Windows service")
	openGUI := flag.Bool("gui", false, "open the configuration and service management GUI")
	flag.Parse()

	if *installService {
		exitOnError(service.Install())
		return
	}
	if *uninstallService {
		exitOnError(service.Uninstall())
		return
	}
	if *openGUI {
		exitOnError(gui.Run())
		return
	}

	setupRuntimeLogging()
	path := *configPath
	if path == "" {
		path = config.DefaultPath()
	}
	exitOnError(service.Run(func(ctx context.Context) error {
		return run(ctx, path)
	}))
}

func setupRuntimeLogging() {
	if runtime.GOOS != "windows" {
		return
	}
	base := os.Getenv("ProgramData")
	if base == "" {
		base = `C:\ProgramData`
	}
	directory := filepath.Join(base, "NotifyHAWinLin")
	if err := os.MkdirAll(directory, 0700); err != nil {
		log.Printf("create log directory: %v", err)
		return
	}
	file, err := os.OpenFile(filepath.Join(directory, "notifyhawinlin.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		log.Printf("open service log: %v", err)
		return
	}
	log.SetOutput(file)
}

func run(ctx context.Context, path string) error {
	cfg, err := config.Load(path)
	if err != nil {
		return err
	}
	name := cfg.ComputerName
	if name == "" {
		name, err = os.Hostname()
		if err != nil {
			return fmt.Errorf("get computer name: %w", err)
		}
	}
	operatingSystem := platformName()
	topic := cfg.Topic
	if topic == "" {
		topic = "notifyhawinlin/" + config.TopicSegment(name) + "/state"
	}
	for {
		payload, err := statePayload(name, operatingSystem, time.Now())
		if err != nil {
			return fmt.Errorf("encode state: %w", err)
		}
		if err := mqtt.Publish(cfg, topic, payload); err == nil {
			log.Printf("published %s boot state for %s to %s", operatingSystem, name, topic)
			break
		} else {
			log.Printf("MQTT publish failed; retrying in 10 seconds")
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(10 * time.Second):
		}
	}

	<-ctx.Done()
	return nil
}

func statePayload(name, operatingSystem string, communicatedAt time.Time) ([]byte, error) {
	return json.Marshal(map[string]string{
		"computer_name":      name,
		"operating_system":   operatingSystem,
		"state":              "online",
		"last_communication": communicatedAt.UTC().Format(time.RFC3339),
	})
}

func exitOnError(err error) {
	if err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

func platformName() string {
	switch strings.ToLower(config.Platform()) {
	case "windows":
		return "Windows"
	case "linux":
		return "Linux"
	default:
		return config.Platform()
	}
}
