package apierror

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"testing"

	"github.com/fev0ks/sandbox-url-shortener/services/shortener/internal/domain"
)

func TestFrom(t *testing.T) {
	invalid := &domain.Error{Kind: domain.KindInvalid, Code: "validation_error", Message: "max_clicks must not be negative"}
	internal := Response{http.StatusInternalServerError, "internal_error", "internal server error", slog.LevelError}

	tests := []struct {
		name       string
		clientLeft bool
		err        error
		want       Response
	}{
		{
			"validation", false, invalid,
			Response{http.StatusBadRequest, "validation_error", "max_clicks must not be negative", slog.LevelDebug},
		},
		{
			"wrapped validation does not leak the wrapping", false, fmt.Errorf("repo at 10.0.0.1: %w", invalid),
			Response{http.StatusBadRequest, "validation_error", "max_clicks must not be negative", slog.LevelDebug},
		},
		{
			"not found", false, fmt.Errorf("get: %w", domain.ErrNotFound),
			Response{http.StatusNotFound, "not_found", "link not found", slog.LevelInfo},
		},
		{
			"gone", false, domain.ErrLinkGone,
			Response{http.StatusGone, "link_gone", "link is no longer available", slog.LevelInfo},
		},
		{
			"canceled by the client", true, fmt.Errorf("query: %w", context.Canceled),
			Response{StatusClientClosedRequest, "client_closed_request", "client closed request", slog.LevelInfo},
		},
		{
			"timeout", false, fmt.Errorf("query: %w", context.DeadlineExceeded),
			Response{http.StatusGatewayTimeout, "timeout", "request timed out", slog.LevelError},
		},
		{"canceled internally", false, context.Canceled, internal},
		{"real failure after the client left", true, errors.New("connection refused"), internal},
		{"unknown kind", false, &domain.Error{Kind: -1, Code: "secret", Message: "secret"}, internal},
		{"internal sentinel", false, domain.ErrShortCodeCollision, internal},
		{"unexpected", false, errors.New("connection refused"), internal},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if tt.clientLeft {
				cancel()
			}
			if got := From(ctx, tt.err); got != tt.want {
				t.Errorf("From() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

// TestOutcomes_CoverEveryKind fails when a new domain.Kind has no HTTP status,
// which would silently turn its errors into a 500.
func TestOutcomes_CoverEveryKind(t *testing.T) {
	for _, kind := range domain.Kinds() {
		if _, ok := outcomes[kind]; !ok {
			t.Errorf("domain.Kind %d has no outcome", kind)
		}
	}
	if len(outcomes) != len(domain.Kinds()) {
		t.Errorf("got %d outcomes for %d kinds", len(outcomes), len(domain.Kinds()))
	}
}
