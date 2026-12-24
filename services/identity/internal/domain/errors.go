// Package domain contains identity business types and contracts.
package domain

import "fmt"

// Kind is a category of expected failure. Transports decide how to respond by
// Kind alone, so adding an error does not touch them.
//
// Add a Kind only when clients must be told about the failure in a new way. It
// describes the meaning of the failure and knows nothing about HTTP.
type Kind int

const (
	// KindInvalid means the input breaks a rule or cannot be trusted.
	KindInvalid Kind = iota + 1
	// KindUnauthorized means the caller is not authenticated.
	KindUnauthorized
	// KindForbidden means the caller is known but the request is not allowed.
	KindForbidden
	// KindConflict means the request contradicts the stored state.
	KindConflict
	// KindUnavailable means the feature is not configured in this environment.
	KindUnavailable

	kindEnd // keep last: Kinds stops here
)

// Kinds returns every Kind. Transports use it to test that they map all of them.
func Kinds() []Kind {
	kinds := make([]Kind, 0, kindEnd-1)
	for kind := KindInvalid; kind < kindEnd; kind++ {
		kinds = append(kinds, kind)
	}
	return kinds
}

// Error is a failure the client is told about. Code and Message are returned to
// the client, so they must not contain internal details or raw input.
//
// Functions must declare the plain error type as their result: a nil *Error
// stored in an error is not equal to nil.
type Error struct {
	Kind    Kind
	Code    string // stable identifier, part of the API contract
	Message string
}

// Error implements error.
func (e *Error) Error() string { return e.Message }

const messageOAuthFailed = "oauth authentication failed"

// Errors reported to clients. Declare one here only if a client or the calling
// code reacts to it; wrap any other failure with fmt.Errorf and %w.
var (
	ErrUnauthorized    = &Error{Kind: KindUnauthorized, Code: "unauthorized", Message: "authentication required"}
	ErrInvalidCSRF     = &Error{Kind: KindForbidden, Code: "invalid_csrf", Message: "invalid csrf token"}
	ErrAccountDisabled = &Error{Kind: KindForbidden, Code: "account_disabled", Message: "account is disabled"}
	ErrAccountExists   = &Error{Kind: KindConflict, Code: "account_exists", Message: "account already exists"}

	ErrOAuthProviderInvalid = &Error{Kind: KindInvalid, Code: "oauth_provider_invalid", Message: messageOAuthFailed}
	ErrOAuthStateNotFound   = &Error{Kind: KindInvalid, Code: "invalid_oauth_state", Message: messageOAuthFailed}
	ErrOAuthStateExpired    = &Error{Kind: KindInvalid, Code: "oauth_state_expired", Message: messageOAuthFailed}
	ErrOAuthLinkingBlocked  = &Error{Kind: KindConflict, Code: "oauth_linking_blocked", Message: "provider account could not be linked safely"}
	ErrOAuthUnconfigured    = &Error{Kind: KindUnavailable, Code: "oauth_unconfigured", Message: "oauth provider is not configured"}
)

// Reasons a session is rejected. They wrap ErrUnauthorized, so clients cannot
// tell them apart while the log can.
var (
	ErrSessionNotFound = fmt.Errorf("session not found: %w", ErrUnauthorized)
	ErrSessionExpired  = fmt.Errorf("session expired: %w", ErrUnauthorized)
	ErrSessionRevoked  = fmt.Errorf("session revoked: %w", ErrUnauthorized)
)

// NewInvalidInput returns an error for input that breaks a business rule.
func NewInvalidInput(message string) error {
	return &Error{Kind: KindInvalid, Code: "validation_error", Message: message}
}
