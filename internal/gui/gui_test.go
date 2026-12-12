package gui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/quietvw/NotifyHAWinLin/internal/config"
)

type fakeController struct {
	state    string
	starts   int
	stops    int
	restarts int
	logs     string
}

func (c *fakeController) Status() (string, error) { return c.state, nil }
func (c *fakeController) Start() error            { c.starts++; return nil }
func (c *fakeController) Stop() error             { c.stops++; return nil }
func (c *fakeController) Restart() error          { c.restarts++; return nil }
func (c *fakeController) Logs() (string, error)   { return c.logs, nil }

func TestHandlerRequiresTokenAndLoopback(t *testing.T) {
	handler := NewHandler(filepath.Join(t.TempDir(), "config.json"), &fakeController{}, "secret")
	request := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	request.RemoteAddr = "127.0.0.1:1234"
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status without token = %d, want %d", response.Code, http.StatusUnauthorized)
	}

	request = httptest.NewRequest(http.MethodGet, "/api/status", nil)
	request.RemoteAddr = "192.0.2.1:1234"
	request.Header.Set("X-NotifyHAWinLin-Token", "secret")
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusForbidden {
		t.Fatalf("non-loopback status = %d, want %d", response.Code, http.StatusForbidden)
	}
}

func TestHandlerSavesAndRestartsRunningService(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"broker_host":"old.local","broker_port":1883}`), 0600); err != nil {
		t.Fatal(err)
	}
	controller := &fakeController{state: "running"}
	handler := NewHandler(path, controller, "secret")
	body := `{"broker_host":"mqtt.local","broker_port":1884,"username":"mqtt"}`
	request := httptest.NewRequest(http.MethodPut, "/api/config", strings.NewReader(body))
	request.RemoteAddr = "127.0.0.1:1234"
	request.Header.Set("X-NotifyHAWinLin-Token", "secret")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("save status = %d, body = %s", response.Code, response.Body.String())
	}
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.BrokerHost != "mqtt.local" || cfg.BrokerPort != 1884 {
		t.Fatalf("saved config = %+v", cfg)
	}
	if controller.restarts != 1 {
		t.Fatalf("restart count = %d, want 1", controller.restarts)
	}
}

func TestHandlerRunsServiceActionAndReturnsLogs(t *testing.T) {
	controller := &fakeController{state: "stopped", logs: "service log"}
	handler := NewHandler(filepath.Join(t.TempDir(), "config.json"), controller, "secret")
	for _, path := range []string{"/api/start", "/api/stop", "/api/restart"} {
		request := httptest.NewRequest(http.MethodPost, path, nil)
		request.RemoteAddr = "127.0.0.1:1234"
		request.Header.Set("X-NotifyHAWinLin-Token", "secret")
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("%s status = %d, body = %s", path, response.Code, response.Body.String())
		}
	}
	if controller.starts != 1 || controller.stops != 1 || controller.restarts != 1 {
		t.Fatalf("service calls start=%d stop=%d restart=%d", controller.starts, controller.stops, controller.restarts)
	}
	request := httptest.NewRequest(http.MethodGet, "/api/logs", nil)
	request.RemoteAddr = "127.0.0.1:1234"
	request.Header.Set("X-NotifyHAWinLin-Token", "secret")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if got := response.Body.String(); got != controller.logs {
		t.Fatalf("logs = %q, want %q", got, controller.logs)
	}
}

func TestHandlerPageUsesTokenQuery(t *testing.T) {
	handler := NewHandler(filepath.Join(t.TempDir(), "config.json"), &fakeController{}, "secret")
	request := httptest.NewRequest(http.MethodGet, "/?key=secret", nil)
	request.RemoteAddr = "127.0.0.1:1234"
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("page status = %d, body = %s", response.Code, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `content="secret"`) {
		t.Fatal("page did not include API token")
	}
	var decoded map[string]string
	if err := json.Unmarshal([]byte(`{"ok":"yes"}`), &decoded); err != nil {
		t.Fatal(err)
	}
}
