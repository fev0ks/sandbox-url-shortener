package domain

import (
	"net/url"
	"strings"
	"time"
)

// CreateLinkInput holds business input for creating a new link.
type CreateLinkInput struct {
	OriginalURL string
	Title       *string
	ExpiresAt   *time.Time
	MaxClicks   int64 // zero means unlimited
}

// Validate checks the business rules for a new link and returns an
// error of KindInvalid for the first broken one.
func (in CreateLinkInput) Validate(now time.Time) error {
	if strings.TrimSpace(in.OriginalURL) == "" {
		return invalid("original_url is required")
	}
	if !isAbsoluteHTTPURL(in.OriginalURL) {
		return invalid("original_url must be an absolute http or https URL")
	}
	if in.MaxClicks < 0 {
		return invalid("max_clicks must not be negative")
	}
	if in.ExpiresAt != nil && !in.ExpiresAt.After(now) {
		return invalid("expires_at must be in the future")
	}
	return nil
}

// isAbsoluteHTTPURL limits redirect targets to web pages. Schemes such as
// javascript: or data: would turn a short link into an attack on its visitor.
func isAbsoluteHTTPURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != ""
}
