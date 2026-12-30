package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/fev0ks/sandbox-url-shortener/internal/platform/logger"
	"github.com/fev0ks/sandbox-url-shortener/services/identity/internal/domain"
	"github.com/fev0ks/sandbox-url-shortener/services/identity/internal/service"
)

const testCallbackURL = "http://web.test/auth/callback"

// failingAuth returns err from every method.
type failingAuth struct{ err error }

func (s failingAuth) Signup(context.Context, domain.SignupInput, string) (*service.IssuedSession, error) {
	return nil, s.err
}

func (s failingAuth) Login(context.Context, domain.LoginInput) (*service.IssuedSession, error) {
	return nil, s.err
}

func (s failingAuth) CurrentSession(context.Context, string, time.Time) (*domain.SessionAccount, error) {
	return nil, s.err
}

func (s failingAuth) Logout(context.Context, string, time.Time, string, string) error { return s.err }

type failingOAuth struct{ err error }

func (s failingOAuth) Start(context.Context, string, string, time.Time) (*service.OAuthStart, error) {
	return nil, s.err
}

func (s failingOAuth) Complete(context.Context, string, string, string, string, string, string, string, string, time.Time) (*service.IssuedSession, string, error) {
	return nil, "", s.err
}

func newFailingMux(err error, logs *bytes.Buffer) *http.ServeMux {
	log := logger.NewWithWriter(logs, "DEBUG", "identity", "test")
	mux := http.NewServeMux()
	NewHandler(failingAuth{err}, failingOAuth{err}, log, testCallbackURL, false, "", time.Hour).Register(mux)
	return mux
}

func newPost(path string) *http.Request {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{}`))
	req.AddCookie(&http.Cookie{Name: service.CSRFCookieName, Value: "token"})
	req.Header.Set(service.CSRFHeaderName, "token")
	return req
}

// failureLogs returns the records that report a failure.
func failureLogs(t *testing.T, logs *bytes.Buffer) []map[string]any {
	t.Helper()
	var failures []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(logs.String()), "\n") {
		if line == "" {
			continue
		}
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("unmarshal log line %q: %v", line, err)
		}
		if entry["error"] != nil {
			failures = append(failures, entry)
		}
	}
	return failures
}

// TestHandler_ServiceErrors fixes the JSON error contract of every endpoint.
func TestHandler_ServiceErrors(t *testing.T) {
	const oauthFailed = "oauth authentication failed"
	tests := []struct {
		name        string
		err         error
		wantStatus  int
		wantCode    string
		wantMessage string
		wantLevel   string
	}{
		{"account exists", domain.ErrAccountExists, http.StatusConflict, "account_exists", "account already exists", "INFO"},
		{"unauthorized", domain.ErrUnauthorized, http.StatusUnauthorized, "unauthorized", "authentication required", "DEBUG"},
		{"session not found", domain.ErrSessionNotFound, http.StatusUnauthorized, "unauthorized", "authentication required", "DEBUG"},
		{"session expired", domain.ErrSessionExpired, http.StatusUnauthorized, "unauthorized", "authentication required", "DEBUG"},
		{"session revoked", domain.ErrSessionRevoked, http.StatusUnauthorized, "unauthorized", "authentication required", "DEBUG"},
		{"invalid csrf", domain.ErrInvalidCSRF, http.StatusForbidden, "invalid_csrf", "invalid csrf token", "INFO"},
		{"account disabled", domain.ErrAccountDisabled, http.StatusForbidden, "account_disabled", "account is disabled", "INFO"},
		{"oauth unconfigured", domain.ErrOAuthUnconfigured, http.StatusServiceUnavailable, "oauth_unconfigured", "oauth provider is not configured", "ERROR"},
		{"linking blocked", domain.ErrOAuthLinkingBlocked, http.StatusConflict, "oauth_linking_blocked", "provider account could not be linked safely", "INFO"},
		{"provider invalid", domain.ErrOAuthProviderInvalid, http.StatusBadRequest, "oauth_provider_invalid", oauthFailed, "INFO"},
		{"state not found", domain.ErrOAuthStateNotFound, http.StatusBadRequest, "invalid_oauth_state", oauthFailed, "INFO"},
		{"state expired", domain.ErrOAuthStateExpired, http.StatusBadRequest, "oauth_state_expired", oauthFailed, "INFO"},
		{"unexpected", errors.New("dial tcp 10.0.0.1:5432: refused"), http.StatusInternalServerError, "internal_error", "identity request failed", "ERROR"},
	}
	requests := map[string]func() *http.Request{ // by operation
		"auth_signup":           func() *http.Request { return newPost("/api/v1/auth/signup") },
		"auth_login":            func() *http.Request { return newPost("/api/v1/auth/login") },
		"auth_logout":           func() *http.Request { return newPost("/api/v1/auth/logout") },
		"auth_session_validate": func() *http.Request { return newPost("/api/v1/auth/validate") },
		"auth_session_get":      func() *http.Request { return httptest.NewRequest(http.MethodGet, "/api/v1/auth/session", nil) },
		"auth_oauth_start": func() *http.Request {
			return httptest.NewRequest(http.MethodGet, "/api/v1/auth/oauth/google/start", nil)
		},
	}
	for _, tt := range tests {
		for operation, newRequest := range requests {
			t.Run(tt.name+"/"+operation, func(t *testing.T) {
				var logs bytes.Buffer
				err := fmt.Errorf("repo at 10.0.0.1: %w", tt.err)
				rec := httptest.NewRecorder()
				newFailingMux(err, &logs).ServeHTTP(rec, newRequest())

				var body struct {
					Error struct{ Code, Message string } `json:"error"`
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
					t.Fatalf("unmarshal body: %v\nbody: %s", err, rec.Body.String())
				}
				if rec.Code != tt.wantStatus || body.Error.Code != tt.wantCode || body.Error.Message != tt.wantMessage {
					t.Errorf("got %d %+v, want %d %s %q", rec.Code, body.Error, tt.wantStatus, tt.wantCode, tt.wantMessage)
				}

				failures := failureLogs(t, &logs)
				if len(failures) != 1 {
					t.Fatalf("LOG: got %d failure records, want 1", len(failures))
				}
				if got := failures[0]; got["operation"] != operation || got["level"] != tt.wantLevel || got["error_kind"] != tt.wantCode || got["error"] != err.Error() {
					t.Errorf("LOG: got %v, want operation %s, level %s, error_kind %s, error %q", got, operation, tt.wantLevel, tt.wantCode, err)
				}
			})
		}
	}
}

// TestOAuthCallback_Errors fixes the codes the web callback page receives.
func TestOAuthCallback_Errors(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		wantCode string
	}{
		{"linking blocked", domain.ErrOAuthLinkingBlocked, "oauth_linking_blocked"},
		{"state expired", domain.ErrOAuthStateExpired, "oauth_state_expired"},
		{"state not found", domain.ErrOAuthStateNotFound, "invalid_oauth_state"},
		{"unconfigured", domain.ErrOAuthUnconfigured, "oauth_unconfigured"},
		{"provider invalid", fmt.Errorf("%w: nonce mismatch", domain.ErrOAuthProviderInvalid), "oauth_provider_invalid"},
		{"provider unreachable", errors.Join(domain.ErrOAuthProviderInvalid, errors.New("dial tcp: refused")), "oauth_provider_invalid"},
		{"db failure", errors.New("dial tcp 10.0.0.1:5432: refused"), "internal_error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/oauth/google/callback?state=s&code=c", nil)
			req.AddCookie(&http.Cookie{Name: "oauth_pkce_google", Value: "verifier"})
			rec := httptest.NewRecorder()
			newFailingMux(tt.err, &logs).ServeHTTP(rec, req)

			location, err := url.Parse(rec.Header().Get("Location"))
			if err != nil {
				t.Fatalf("parse Location: %v", err)
			}
			if rec.Code != http.StatusFound || !strings.HasPrefix(location.String(), testCallbackURL) {
				t.Fatalf("got %d to %q, want a redirect to the web callback", rec.Code, location)
			}
			if got := location.Query().Get("error"); got != tt.wantCode {
				t.Errorf("error = %q, want %q", got, tt.wantCode)
			}
			if failures := failureLogs(t, &logs); len(failures) != 1 || failures[0]["error_kind"] != tt.wantCode ||
				failures[0]["operation"] != "auth_oauth_callback" {
				t.Errorf("LOG: got %v, want one auth_oauth_callback record with error_kind %s", failures, tt.wantCode)
			}
		})
	}
}
