package domain

import (
	"errors"
	"testing"
	"time"
)

func TestCreateLinkInput_Validate(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	at := func(d time.Duration) *time.Time { v := now.Add(d); return &v }
	const okURL = "https://example.com/path?q=1"

	tests := []struct {
		name  string
		input CreateLinkInput
		want  string // empty means valid
	}{
		{"https", CreateLinkInput{OriginalURL: okURL}, ""},
		{"http with port", CreateLinkInput{OriginalURL: "http://localhost:8080/health/live"}, ""},
		{"upper case scheme", CreateLinkInput{OriginalURL: "HTTPS://example.com"}, ""},
		{"limits set", CreateLinkInput{OriginalURL: okURL, MaxClicks: 1, ExpiresAt: at(time.Second)}, ""},

		{"empty", CreateLinkInput{}, "original_url is required"},
		{"blank", CreateLinkInput{OriginalURL: " \t"}, "original_url is required"},
		{"plain text", CreateLinkInput{OriginalURL: "not a url"}, "original_url must be an absolute http or https URL"},
		{"no scheme", CreateLinkInput{OriginalURL: "example.com"}, "original_url must be an absolute http or https URL"},
		{"relative", CreateLinkInput{OriginalURL: "//example.com"}, "original_url must be an absolute http or https URL"},
		{"javascript", CreateLinkInput{OriginalURL: "javascript:alert(1)"}, "original_url must be an absolute http or https URL"},
		{"ftp", CreateLinkInput{OriginalURL: "ftp://example.com"}, "original_url must be an absolute http or https URL"},
		{"no host", CreateLinkInput{OriginalURL: "http://:80/a"}, "original_url must be an absolute http or https URL"},
		{"control character", CreateLinkInput{OriginalURL: "https://example.com/\r\nX: 1"}, "original_url must be an absolute http or https URL"},

		{"negative max clicks", CreateLinkInput{OriginalURL: okURL, MaxClicks: -1}, "max_clicks must not be negative"},
		{"expires now", CreateLinkInput{OriginalURL: okURL, ExpiresAt: at(0)}, "expires_at must be in the future"},
		{"expired", CreateLinkInput{OriginalURL: okURL, ExpiresAt: at(-time.Hour)}, "expires_at must be in the future"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Validate(now)
			if tt.want == "" {
				if err != nil {
					t.Fatalf("Validate() = %v, want nil", err)
				}
				return
			}
			var got *Error
			if !errors.As(err, &got) || got.Kind != KindInvalid || got.Message != tt.want {
				t.Fatalf("Validate() = %v, want KindInvalid %q", err, tt.want)
			}
		})
	}
}
