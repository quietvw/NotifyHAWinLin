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
	if err := Validate(cfg); err != nil {
		return Config{}, err
	}
	if cfg.BrokerPort == 0 {
		cfg.BrokerPort = 1883
		if cfg.TLS {
			cfg.BrokerPort = 8883
		}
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

func Validate(cfg Config) error {
	if cfg.BrokerHost == "" {
		return fmt.Errorf("broker_host must be set")
	}
	if cfg.BrokerPort != 0 && (cfg.BrokerPort < 1 || cfg.BrokerPort > 65535) {
		return fmt.Errorf("broker_port must be between 1 and 65535")
	}
	if cfg.Username == "" && cfg.Password != "" {
		return fmt.Errorf("username must be set when password is configured")
	}
	for name, value := range map[string]string{
		"client_id":     cfg.ClientID,
		"computer_name": cfg.ComputerName,
		"topic":         cfg.Topic,
		"username":      cfg.Username,
		"password":      cfg.Password,
	} {
		if len(value) > 65535 {
			return fmt.Errorf("%s exceeds the MQTT maximum of 65535 bytes", name)
		}
	}
	if cfg.Topic != "" && (strings.ContainsAny(cfg.Topic, "#+") || strings.ContainsRune(cfg.Topic, 0)) {
		return fmt.Errorf("topic must be a publish topic and cannot contain wildcards")
	}
	return nil
}

func Save(path string, cfg Config) error {
	if err := Validate(cfg); err != nil {
		return err
	}
	contents, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("encode config: %w", err)
	}
	contents = append(contents, '\n')
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0750); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}
	mode := os.FileMode(0600)
	var existingInfo os.FileInfo
	if info, err := os.Stat(path); err == nil {
		existingInfo = info
		mode = info.Mode().Perm()
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("inspect config: %w", err)
	}
	temp, err := os.CreateTemp(dir, ".config-*.json")
	if err != nil {
		return fmt.Errorf("create temporary config: %w", err)
	}
	tempPath := temp.Name()
	defer os.Remove(tempPath)
	if existingInfo != nil {
		if err := preserveOwnership(temp, existingInfo); err != nil {
			temp.Close()
			return fmt.Errorf("preserve config ownership: %w", err)
		}
	}
	if err := temp.Chmod(mode); err != nil {
		temp.Close()
		return fmt.Errorf("set config permissions: %w", err)
	}
	if _, err := temp.Write(contents); err != nil {
		temp.Close()
		return fmt.Errorf("write config: %w", err)
	}
	if err := temp.Sync(); err != nil {
		temp.Close()
		return fmt.Errorf("flush config: %w", err)
	}
	if err := temp.Close(); err != nil {
		return fmt.Errorf("close config: %w", err)
	}
	if err := os.Rename(tempPath, path); err != nil {
		return fmt.Errorf("replace config: %w", err)
	}
	return nil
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
