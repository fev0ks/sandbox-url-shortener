package app

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/fev0ks/sandbox-url-shortener/internal/platform/logger"
	"github.com/fev0ks/sandbox-url-shortener/services/mcp-logs/internal/config"
)

func TestHTTPStartsAndStopsWithUnavailableUpstreams(t *testing.T) {
	t.Setenv("MCP_LOGS_TRANSPORT", "http")
	t.Setenv("MCP_LOGS_HTTP_ADDRESS", "127.0.0.1:0")
	t.Setenv("MCP_LOGS_ELASTICSEARCH_URL", "http://127.0.0.1:1")
	t.Setenv("MCP_LOGS_TEMPO_URL", "http://127.0.0.1:1")
	t.Setenv("MCP_LOGS_POSTGRES_DSN", "postgres://reader:unused@127.0.0.1:1/missing?sslmode=disable")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	a, err := NewApp(ctx)
	if err != nil {
		t.Fatalf("unavailable upstream prevented startup: %v", err)
	}
	if a.httpHandler == nil || a.database == nil {
		t.Fatal("HTTP/database dependencies not wired")
	}
	cancel()
	done := make(chan error, 1)
	go func() { done <- a.Run(ctx) }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("HTTP shutdown exceeded deadline")
	}
}

func TestInvalidDSNDoesNotLeakConnectionDetails(t *testing.T) {
	t.Setenv("MCP_LOGS_POSTGRES_DSN", "postgres://reader:secret-password@[invalid/missing")
	_, err := NewApp(context.Background())
	if err == nil || strings.Contains(err.Error(), "secret-password") {
		t.Fatalf("unsafe configuration failure: %v", err)
	}
}

// TestHTTPServer_ErrorsAreStructured guards ErrorLog: without it net/http reports
// panics that Recovery cannot see as plain text on stderr.
func TestHTTPServer_ErrorsAreStructured(t *testing.T) {
	var logs bytes.Buffer
	log := logger.NewWithWriter(&logs, "INFO", "mcp-logs", "test")
	a := &App{cfg: &config.Config{}, log: log}
	srv := a.newHTTPServer(context.Background())

	if srv.ErrorLog == nil {
		t.Fatal("ErrorLog is not set")
	}
	srv.ErrorLog.Print("http: panic serving")

	var entry map[string]any
	if err := json.Unmarshal(logs.Bytes(), &entry); err != nil {
		t.Fatalf("log line is not JSON: %v\nlog: %s", err, logs.String())
	}
	if entry["level"] != "ERROR" || entry["service"] != "mcp-logs" || entry["msg"] != "http: panic serving" {
		t.Errorf("entry = %v, want an ERROR record of mcp-logs", entry)
	}
}
