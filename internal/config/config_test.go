package config

import (
	"os"
	"path/filepath"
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

func TestTopicSegmentSanitizesName(t *testing.T) {
	if got, want := TopicSegment("My PC / #1"), "my_pc____1"; got != want {
		t.Fatalf("TopicSegment() = %q, want %q", got, want)
	}
}
