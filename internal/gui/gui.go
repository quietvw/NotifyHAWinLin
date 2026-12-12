package gui

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"time"

	"github.com/quietvw/NotifyHAWinLin/internal/config"
	"github.com/quietvw/NotifyHAWinLin/internal/service"
)

//go:embed web/*
var webFiles embed.FS

type Controller interface {
	Status() (string, error)
	Start() error
	Stop() error
	Restart() error
	Logs() (string, error)
}

func Run() error {
	elevated, err := ensureElevated()
	if err != nil {
		return err
	}
	if !elevated {
		return nil
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("start local GUI server: %w", err)
	}
	defer listener.Close()

	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return fmt.Errorf("create GUI access token: %w", err)
	}
	token := hex.EncodeToString(tokenBytes)
	path := config.DefaultPath()
	server := &http.Server{
		Handler:           NewHandler(path, serviceController{}, token),
		ReadHeaderTimeout: 5 * time.Second,
	}
	url := fmt.Sprintf("http://%s/?key=%s", listener.Addr().String(), token)
	if err := openBrowser(url); err != nil {
		log.Printf("Open this local URL in your browser: %s", url)
	}

	ctx, stop := signalContext()
	defer stop()
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdown)
	}()
	err = server.Serve(listener)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

type serviceController struct{}

func (serviceController) Status() (string, error) { return service.Status() }
func (serviceController) Start() error            { return service.Start() }
func (serviceController) Stop() error             { return service.Stop() }
func (serviceController) Restart() error          { return service.Restart() }
func (serviceController) Logs() (string, error)   { return service.Logs() }

func NewHandler(configPath string, controller Controller, token string) http.Handler {
	mux := http.NewServeMux()
	page, err := template.ParseFS(webFiles, "web/index.html")
	if err != nil {
		panic(err)
	}
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" || !authorized(r, token) {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; connect-src 'self'; style-src 'self'; script-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		_ = page.Execute(w, struct{ Token string }{Token: token})
	})
	mux.HandleFunc("GET /app.js", serveAsset("web/app.js", "text/javascript; charset=utf-8"))
	mux.HandleFunc("GET /style.css", serveAsset("web/style.css", "text/css; charset=utf-8"))
	mux.HandleFunc("GET /api/config", api(token, func(w http.ResponseWriter, r *http.Request) {
		cfg, err := config.Load(configPath)
		if err != nil {
			if os.IsNotExist(err) {
				writeJSON(w, http.StatusOK, config.Config{BrokerPort: 1883})
				return
			}
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, cfg)
	}))
	mux.HandleFunc("PUT /api/config", api(token, func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		var cfg config.Config
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&cfg); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		if err := decoder.Decode(&struct{}{}); err != io.EOF {
			writeError(w, http.StatusBadRequest, fmt.Errorf("expected a single JSON object"))
			return
		}
		if err := config.Save(configPath, cfg); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		if state, err := controller.Status(); err == nil && state == "running" {
			if err := controller.Restart(); err != nil {
				writeError(w, http.StatusInternalServerError, fmt.Errorf("settings saved but service restart failed: %w", err))
				return
			}
		}
		writeJSON(w, http.StatusOK, map[string]string{"message": "Configuration saved. A running service has been restarted."})
	}))
	mux.HandleFunc("GET /api/status", api(token, func(w http.ResponseWriter, _ *http.Request) {
		state, err := controller.Status()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"state": state})
	}))
	mux.HandleFunc("POST /api/start", api(token, serviceAction(controller.Start)))
	mux.HandleFunc("POST /api/stop", api(token, serviceAction(controller.Stop)))
	mux.HandleFunc("POST /api/restart", api(token, serviceAction(controller.Restart)))
	mux.HandleFunc("GET /api/logs", api(token, func(w http.ResponseWriter, _ *http.Request) {
		logs, err := controller.Logs()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = io.WriteString(w, logs)
	}))
	return loopbackOnly(mux)
}

func serveAsset(path, contentType string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		content, err := webFiles.ReadFile(path)
		if err != nil {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", contentType)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		_, _ = w.Write(content)
	}
}

func api(token string, handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !authorized(r, token) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		handler(w, r)
	}
}

func authorized(r *http.Request, token string) bool {
	if token == "" || !isLoopback(r.RemoteAddr) {
		return false
	}
	provided := r.Header.Get("X-NotifyHAWinLin-Token")
	if provided == "" && r.URL.Path == "/" {
		provided = r.URL.Query().Get("key")
	}
	return subtle.ConstantTimeCompare([]byte(provided), []byte(token)) == 1
}

func isLoopback(address string) bool {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return false
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func loopbackOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isLoopback(r.RemoteAddr) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func serviceAction(action func() error) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		if err := action(); err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"message": "Service command completed."})
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func openBrowser(url string) error {
	var command string
	var args []string
	switch runtime.GOOS {
	case "windows":
		command, args = "rundll32", []string{"url.dll,FileProtocolHandler", url}
	case "darwin":
		command, args = "open", []string{url}
	default:
		command, args = "xdg-open", []string{url}
	}
	cmd := exec.Command(command, args...)
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

func signalContext() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), os.Interrupt)
}
