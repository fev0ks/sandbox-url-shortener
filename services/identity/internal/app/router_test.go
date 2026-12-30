package app

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/fev0ks/sandbox-url-shortener/internal/platform/logger"
	"github.com/fev0ks/sandbox-url-shortener/services/identity/internal/config"
	authhandler "github.com/fev0ks/sandbox-url-shortener/services/identity/internal/transport/http/stdlib/auth"
)

// TestRouter_PanicIsObservable guards the middleware order: a panicking handler
// must still produce an access log line, a 500 metric, and a request_id.
func TestRouter_PanicIsObservable(t *testing.T) {
	const requestID = "req-panic"

	var logs bytes.Buffer
	log := logger.NewWithWriter(&logs, "INFO", "identity", "test")
	// The handler has a nil service, so reaching it panics with a nil dereference.
	a := &App{cfg: &config.Config{WebOrigin: "http://web.test"}, log: log, di: &container{
		authHandler: authhandler.NewHandler(nil, nil, log, "", false, "", 0),
	}}
	a.initHTTPServer()
	handler := a.srv.Handler

	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/session", nil)
	req.Header.Set("X-Request-ID", requestID)
	req.Header.Set("Origin", "http://web.test")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	var body struct {
		Error struct {
			Code      string `json:"code"`
			RequestID string `json:"request_id"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal body: %v\nbody: %s", err, rec.Body.String())
	}
	if body.Error.Code != "internal_error" || body.Error.RequestID != requestID {
		t.Errorf("error = %+v, want internal_error with request_id %q", body.Error, requestID)
	}
	// Without CORS headers the browser hides the error envelope from the web client.
	if got := rec.Header().Get(corsHeaderAllowOrigin); got != "http://web.test" {
		t.Errorf("%s = %q, want the web origin", corsHeaderAllowOrigin, got)
	}

	seen := map[string]map[string]any{}
	for _, line := range strings.Split(strings.TrimSpace(logs.String()), "\n") {
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("unmarshal log line %q: %v", line, err)
		}
		if msg, ok := entry["msg"].(string); ok {
			seen[msg] = entry
		}
	}
	if got := seen["panic recovered"]["request_id"]; got != requestID {
		t.Errorf("panic log request_id = %v, want %q", got, requestID)
	}
	if got := seen["request"]["status_code"]; got != float64(http.StatusInternalServerError) {
		t.Errorf("access log status_code = %v, want 500", got)
	}

	metricsRec := httptest.NewRecorder()
	handler.ServeHTTP(metricsRec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	wantMetric := `sandbox_url_shortener_http_requests_total{method="GET",route="GET /api/v1/auth/session",service="identity",status_code="500"}`
	if !strings.Contains(metricsRec.Body.String(), wantMetric) {
		t.Errorf("metrics do not contain %s", wantMetric)
	}
}

// TestHTTPServer_ErrorsAreStructured guards ErrorLog: without it net/http reports
// panics that Recovery cannot see as plain text on stderr.
func TestHTTPServer_ErrorsAreStructured(t *testing.T) {
	var logs bytes.Buffer
	log := logger.NewWithWriter(&logs, "INFO", "identity", "test")
	a := &App{cfg: &config.Config{}, log: log, di: &container{
		authHandler: authhandler.NewHandler(nil, nil, log, "", false, "", 0),
	}}
	a.initHTTPServer()
	srv := a.srv

	if srv.ErrorLog == nil {
		t.Fatal("ErrorLog is not set")
	}
	srv.ErrorLog.Print("http: panic serving")

	var entry map[string]any
	if err := json.Unmarshal(logs.Bytes(), &entry); err != nil {
		t.Fatalf("log line is not JSON: %v\nlog: %s", err, logs.String())
	}
	if entry["level"] != "ERROR" || entry["service"] != "identity" || entry["msg"] != "http: panic serving" {
		t.Errorf("entry = %v, want an ERROR record of identity", entry)
	}
}
