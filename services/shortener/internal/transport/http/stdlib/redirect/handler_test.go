package redirect

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/fev0ks/sandbox-url-shortener/internal/platform/logger"
	"github.com/fev0ks/sandbox-url-shortener/services/shortener/internal/domain"
)

type stubResolver struct {
	link *domain.Link
	err  error
}

func (s stubResolver) ResolveAndTrackVisit(context.Context, string, domain.VisitMetadata) (*domain.Link, error) {
	return s.link, s.err
}

func TestRedirect(t *testing.T) {
	tests := []struct {
		name       string
		link       *domain.Link
		err        error
		cancel     bool
		wantStatus int
		wantBody   string
	}{
		{name: "success", link: &domain.Link{OriginalURL: "https://example.com/a"}, wantStatus: http.StatusFound},
		{name: "not found", err: domain.ErrNotFound, wantStatus: http.StatusNotFound, wantBody: "Not Found"},
		{name: "gone", err: domain.ErrLinkGone, wantStatus: http.StatusGone, wantBody: "Gone"},
		{name: "client canceled", err: context.Canceled, cancel: true, wantStatus: 499},
		{
			name: "unexpected", err: errors.New("dial tcp 10.0.0.1:5432: refused"),
			wantStatus: http.StatusInternalServerError, wantBody: "Internal Server Error",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mux := http.NewServeMux()
			var logs bytes.Buffer
			NewHandler(stubResolver{link: tt.link, err: tt.err}, logger.NewWithWriter(&logs, "DEBUG", "shortener", "test")).Register(mux)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if tt.cancel {
				cancel()
			}
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, httptest.NewRequestWithContext(ctx, http.MethodGet, "/abc1234", nil))

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if got := strings.Count(logs.String(), `"operation":"redirect_resolve"`); got != 1 {
				t.Errorf("got %d redirect_resolve records, want 1: %s", got, logs.String())
			}
			if tt.link != nil {
				if got := rec.Header().Get("Location"); got != tt.link.OriginalURL {
					t.Errorf("Location = %q, want %q", got, tt.link.OriginalURL)
				}
				return
			}
			if got := strings.TrimSpace(rec.Body.String()); got != tt.wantBody {
				t.Errorf("body = %q, want %q", got, tt.wantBody)
			}
		})
	}
}
