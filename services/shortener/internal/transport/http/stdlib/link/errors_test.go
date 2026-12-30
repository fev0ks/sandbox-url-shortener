package link

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"github.com/fev0ks/sandbox-url-shortener/internal/platform/logger"
	"github.com/fev0ks/sandbox-url-shortener/services/shortener/internal/domain"
)

// failingService returns err from every method.
type failingService struct{ err error }

func (s failingService) Create(context.Context, domain.CreateLinkInput) (*domain.Link, error) {
	return nil, s.err
}
func (s failingService) ListRecent(context.Context) ([]*domain.Link, error) { return nil, s.err }
func (s failingService) GetByID(context.Context, uuid.UUID) (*domain.Link, error) {
	return nil, s.err
}

func (s failingService) Disable(context.Context, uuid.UUID) (*domain.Link, error) {
	return nil, s.err
}
func (s failingService) Enable(context.Context, uuid.UUID) (*domain.Link, error) { return nil, s.err }
func (s failingService) SoftDelete(context.Context, uuid.UUID) error             { return s.err }

type endpoint struct {
	operation, method, path, body string
}

func linkEndpoints() []endpoint {
	const byID = "/api/v1/links/019d6f15-7ff2-7309-b7db-a8d24b35c2fe"
	return []endpoint{
		{"link_create", http.MethodPost, "/api/v1/links", `{"original_url":"https://example.com"}`},
		{"link_list_recent", http.MethodGet, "/api/v1/links", ""},
		{"link_get", http.MethodGet, byID, ""},
		{"link_disable", http.MethodPost, byID + "/disable", ""},
		{"link_enable", http.MethodPost, byID + "/enable", ""},
		{"link_delete", http.MethodDelete, byID, ""},
	}
}

// TestHandler_ServiceErrors checks that every endpoint shares one error mapping
// and logs a failure exactly once.
func TestHandler_ServiceErrors(t *testing.T) {
	tests := []struct {
		name        string
		err         error
		cancel      bool
		wantStatus  int
		wantCode    string
		wantMessage string
		wantLevel   string
	}{
		{
			name:       "validation",
			err:        fmt.Errorf("link service create: %w", &domain.Error{Kind: domain.KindInvalid, Code: "validation_error", Message: "max_clicks must not be negative"}),
			wantStatus: http.StatusBadRequest, wantCode: "validation_error",
			wantMessage: "max_clicks must not be negative", wantLevel: "DEBUG",
		},
		{
			name: "not found", err: domain.ErrNotFound,
			wantStatus: http.StatusNotFound, wantCode: "not_found",
			wantMessage: "link not found", wantLevel: "INFO",
		},
		{
			name: "client canceled", err: fmt.Errorf("link repo: %w", context.Canceled), cancel: true,
			wantStatus: 499, wantCode: "client_closed_request",
			wantMessage: "client closed request", wantLevel: "INFO",
		},
		{
			name: "unexpected", err: errors.New("dial tcp 10.0.0.1:5432: refused"),
			wantStatus: http.StatusInternalServerError, wantCode: "internal_error",
			wantMessage: "internal server error", wantLevel: "ERROR",
		},
	}
	for _, tt := range tests {
		for _, ep := range linkEndpoints() {
			t.Run(tt.name+"/"+ep.operation, func(t *testing.T) {
				var logs bytes.Buffer
				log := logger.NewWithWriter(&logs, "DEBUG", "shortener", "test")
				mux := http.NewServeMux()
				NewHandler(failingService{err: tt.err}, log, "http://x", nil, nil).Register(mux)

				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				if tt.cancel {
					cancel()
				}
				req := httptest.NewRequestWithContext(ctx, ep.method, ep.path, bytes.NewBufferString(ep.body))
				rec := httptest.NewRecorder()
				mux.ServeHTTP(rec, req)

				if rec.Code != tt.wantStatus {
					t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
				}
				var body struct {
					Error struct{ Code, Message string } `json:"error"`
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
					t.Fatalf("unmarshal body: %v\nbody: %s", err, rec.Body.String())
				}
				if body.Error.Code != tt.wantCode || body.Error.Message != tt.wantMessage {
					t.Errorf("error = %+v, want code %q and message %q", body.Error, tt.wantCode, tt.wantMessage)
				}

				var failures []map[string]any
				for _, line := range bytes.Split(bytes.TrimSpace(logs.Bytes()), []byte("\n")) {
					var entry map[string]any
					if err := json.Unmarshal(line, &entry); err != nil {
						t.Fatalf("unmarshal log line %q: %v", line, err)
					}
					if entry["error_kind"] != nil {
						failures = append(failures, entry)
					}
				}
				if len(failures) != 1 {
					t.Fatalf("logged %d failures, want 1: %v", len(failures), failures)
				}
				got := failures[0]
				if got["level"] != tt.wantLevel || got["error_kind"] != tt.wantCode ||
					got["operation"] != ep.operation || got["error"] != tt.err.Error() {
					t.Errorf("log = %v, want level %s, error_kind %s, operation %s, error %q",
						got, tt.wantLevel, tt.wantCode, ep.operation, tt.err)
				}
			})
		}
	}
}
