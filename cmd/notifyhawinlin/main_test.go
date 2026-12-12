package main

import (
	"encoding/json"
	"testing"
	"time"
)

func TestStatePayloadIncludesUTCCommunicationTime(t *testing.T) {
	payload, err := statePayload("office-pc", "Linux", time.Date(2026, 12, 12, 19, 30, 0, 0, time.FixedZone("local", 3600)))
	if err != nil {
		t.Fatal(err)
	}
	var state map[string]string
	if err := json.Unmarshal(payload, &state); err != nil {
		t.Fatal(err)
	}
	if got, want := state["last_communication"], "2026-12-12T18:30:00Z"; got != want {
		t.Fatalf("last_communication = %q, want %q", got, want)
	}
	if state["operating_system"] != "Linux" {
		t.Fatalf("operating_system = %q, want Linux", state["operating_system"])
	}
}
