package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/fev0ks/sandbox-url-shortener/services/shortener/internal/domain"
)

func TestCreate_RejectsInvalidInput(t *testing.T) {
	past := time.Now().Add(-time.Minute)
	tests := []struct {
		name  string
		input domain.CreateLinkInput
		want  string
	}{
		{"empty url", domain.CreateLinkInput{OriginalURL: "  "}, "original_url is required"},
		{"javascript url", domain.CreateLinkInput{OriginalURL: "javascript:alert(1)"}, "original_url must be an absolute http or https URL"},
		{"negative max clicks", domain.CreateLinkInput{OriginalURL: "https://example.com", MaxClicks: -1}, "max_clicks must not be negative"},
		{"past expiration", domain.CreateLinkInput{OriginalURL: "https://example.com", ExpiresAt: &past}, "expires_at must be in the future"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockLinkRepo{createFn: func(context.Context, *domain.Link) error {
				t.Error("invalid link reached the repository")
				return nil
			}}
			_, err := NewLinkService(repo, nil, nil, testLogger()).Create(context.Background(), tt.input)

			var got *domain.Error
			if !errors.As(err, &got) || got.Kind != domain.KindInvalid || got.Message != tt.want {
				t.Fatalf("error = %v, want KindInvalid %q", err, tt.want)
			}
		})
	}
}

// TestResolve_SpanStatus checks that ordinary outcomes do not show up as failed
// traces, while real failures still do.
func TestResolve_SpanStatus(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		cancel bool
		want   codes.Code
	}{
		{"not found", domain.ErrNotFound, false, codes.Unset},
		{"gone", domain.ErrLinkGone, false, codes.Unset},
		{"canceled by the client", context.Canceled, true, codes.Unset},
		{"canceled internally", context.Canceled, false, codes.Error},
		{"db failure", errors.New("connection refused"), false, codes.Error},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spans := tracetest.NewSpanRecorder()
			previous := otel.GetTracerProvider()
			otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(spans)))
			t.Cleanup(func() { otel.SetTracerProvider(previous) })

			repo := &mockLinkRepo{resolveAndIncrementFn: func(context.Context, string) (*domain.Link, error) {
				return nil, tt.err
			}}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if tt.cancel {
				cancel()
			}
			_, err := NewLinkService(repo, nil, nil, testLogger()).
				ResolveAndTrackVisit(ctx, "abc1234", domain.VisitMetadata{})
			if !errors.Is(err, tt.err) {
				t.Fatalf("error = %v, want %v", err, tt.err)
			}

			if len(spans.Ended()) != 2 {
				t.Fatalf("got %d spans, want 2", len(spans.Ended()))
			}
			for _, span := range spans.Ended() {
				if got := span.Status().Code; got != tt.want {
					t.Errorf("span %s status = %v, want %v", span.Name(), got, tt.want)
				}
			}
		})
	}
}
