package logger

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"

	"github.com/fev0ks/sandbox-url-shortener/internal/platform/requestmeta"
)

// TestOperationFromContext checks that a record carries exactly one operation:
// its own if it names one, otherwise the operation of the request.
func TestOperationFromContext(t *testing.T) {
	tests := []struct {
		name      string
		inRequest string // operation of the request; empty means none
		log       func(context.Context, *slog.Logger)
		want      string // empty means the field is absent
	}{
		{
			"taken from the request", "link_delete",
			func(ctx context.Context, log *slog.Logger) { log.InfoContext(ctx, "m") }, "link_delete",
		},
		{
			"record overrides the request", "link_delete",
			func(ctx context.Context, log *slog.Logger) {
				log.InfoContext(ctx, "m", slog.String("operation", "cache_invalidate"))
			}, "cache_invalidate",
		},
		{
			"bound logger overrides the request", "link_delete",
			func(ctx context.Context, log *slog.Logger) {
				log.With("operation", "cache_set").With("k", "v").InfoContext(ctx, "m")
			}, "cache_set",
		},
		{
			"unrelated bound attributes keep the request operation", "link_delete",
			func(ctx context.Context, log *slog.Logger) { log.With("k", "v").InfoContext(ctx, "m") }, "link_delete",
		},
		{
			"no operation", "",
			func(ctx context.Context, log *slog.Logger) { log.InfoContext(ctx, "m") }, "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			ctx := requestmeta.WithRequestID(context.Background(), "req-1")
			if tt.inRequest != "" {
				ctx = requestmeta.WithOperation(ctx, tt.inRequest)
			}
			tt.log(ctx, NewWithWriter(&out, "DEBUG", "svc", "test"))

			// Decoding hides duplicate keys, so they are counted in the raw line.
			wantKeys := 1
			if tt.want == "" {
				wantKeys = 0
			}
			if got := strings.Count(out.String(), `"operation":`); got != wantKeys {
				t.Errorf("record has %d operation keys, want %d: %s", got, wantKeys, out.String())
			}
			var entry map[string]any
			if err := json.Unmarshal(out.Bytes(), &entry); err != nil {
				t.Fatalf("unmarshal log line %q: %v", out.String(), err)
			}
			if got, _ := entry["operation"].(string); got != tt.want {
				t.Errorf("operation = %q, want %q", got, tt.want)
			}
			if entry["request_id"] != "req-1" {
				t.Errorf("request_id = %v, want req-1", entry["request_id"])
			}
		})
	}
}
