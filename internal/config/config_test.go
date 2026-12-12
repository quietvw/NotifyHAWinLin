package config

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestLoadDefaultsPortAndClientID(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"broker_host":"mqtt.local"}`), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.BrokerPort != 1883 {
		t.Fatalf("BrokerPort = %d, want 1883", cfg.BrokerPort)
	}
	if !strings.HasPrefix(cfg.ClientID, "notifyhawinlin-") {
		t.Fatalf("ClientID = %q, want generated client ID", cfg.ClientID)
	}
}

func TestLoadRejectsPublishTopicWildcard(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"broker_host":"mqtt.local","topic":"home/+/state"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("Load accepted a topic containing a wildcard")
	}
}

func TestLoadRejectsTrailingJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"broker_host":"mqtt.local"} {"broker_host":"other"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("Load accepted trailing JSON data")
	}
}

func TestSavePreservesPermissionsAndWritesLoadableConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"broker_host":"old.local"}`), 0640); err != nil {
		t.Fatal(err)
	}
	want := Config{BrokerHost: "mqtt.local", BrokerPort: 1884, Username: "sensor"}
	if err := Save(path, want); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.BrokerHost != want.BrokerHost || got.BrokerPort != want.BrokerPort || got.Username != want.Username {
		t.Fatalf("Load(Save(config)) = %+v, want %+v", got, want)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		if got := info.Mode().Perm(); got != 0640 {
			t.Fatalf("config permissions = %04o, want 0640", got)
		}
	}
}

func TestSaveRejectsInvalidConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := Save(path, Config{}); err == nil {
		t.Fatal("Save accepted config without broker host")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("invalid config created target file, stat error = %v", err)
	}
}

func TestTopicSegmentSanitizesName(t *testing.T) {
	if got, want := TopicSegment("My PC / #1"), "my_pc____1"; got != want {
		t.Fatalf("TopicSegment() = %q, want %q", got, want)
	}
}
