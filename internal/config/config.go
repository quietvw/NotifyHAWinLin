package config

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

type Config struct {
	BrokerHost   string `json:"broker_host"`
	BrokerPort   int    `json:"broker_port"`
	Username     string `json:"username,omitempty"`
	Password     string `json:"password,omitempty"`
	TLS          bool   `json:"tls"`
	ComputerName string `json:"computer_name,omitempty"`
	Topic        string `json:"topic,omitempty"`
	ClientID     string `json:"client_id,omitempty"`
}

func Load(path string) (Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return Config{}, fmt.Errorf("open config %q: %w", path, err)
	}
	defer file.Close()

	var cfg Config
	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("decode config %q: %w", path, err)
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return Config{}, fmt.Errorf("decode config %q: expected a single JSON object", path)
	}
	if cfg.BrokerHost == "" {
		return Config{}, fmt.Errorf("broker_host must be set in %q", path)
	}
	if cfg.BrokerPort == 0 {
		cfg.BrokerPort = 1883
		if cfg.TLS {
			cfg.BrokerPort = 8883
		}
	}
	if cfg.BrokerPort < 1 || cfg.BrokerPort > 65535 {
		return Config{}, fmt.Errorf("broker_port must be between 1 and 65535")
	}
	if cfg.Username == "" && cfg.Password != "" {
		return Config{}, fmt.Errorf("username must be set when password is configured")
	}
	for name, value := range map[string]string{
		"client_id":     cfg.ClientID,
		"computer_name": cfg.ComputerName,
		"topic":         cfg.Topic,
		"username":      cfg.Username,
		"password":      cfg.Password,
	} {
		if len(value) > 65535 {
			return Config{}, fmt.Errorf("%s exceeds the MQTT maximum of 65535 bytes", name)
		}
	}
	if cfg.Topic != "" && (strings.ContainsAny(cfg.Topic, "#+") || strings.ContainsRune(cfg.Topic, 0)) {
		return Config{}, fmt.Errorf("topic must be a publish topic and cannot contain wildcards")
	}
	if cfg.ClientID == "" {
		host, err := os.Hostname()
		if err != nil {
			return Config{}, fmt.Errorf("get client ID: %w", err)
		}
		cfg.ClientID = "notifyhawinlin-" + TopicSegment(host)
	}
	return cfg, nil
}

func DefaultPath() string {
	if runtime.GOOS == "windows" {
		base := os.Getenv("ProgramData")
		if base == "" {
			base = `C:\ProgramData`
		}
		return filepath.Join(base, "NotifyHAWinLin", "config.json")
	}
	return "/etc/notifyhawinlin/config.json"
}

func Platform() string {
	return runtime.GOOS
}

func TopicSegment(value string) string {
	value = strings.ToLower(value)
	var out strings.Builder
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-', r == '_':
			out.WriteRune(r)
		default:
			out.WriteByte('_')
		}
	}
	if out.Len() == 0 {
		return "computer"
	}
	return out.String()
}
