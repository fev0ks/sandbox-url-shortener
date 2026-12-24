package domain

import "errors"

// Kind is a category of expected failure. Transports decide how to respond by
// Kind alone, so adding an error does not touch them.
//
// Add a Kind only when clients must be told about the failure in a new way. It
// describes the meaning of the failure and knows nothing about HTTP.
type Kind int

const (
	// KindInvalid means the input breaks a business rule.
	KindInvalid Kind = iota + 1
	// KindNotFound means the entity does not exist for the caller.
	KindNotFound
	// KindGone means the entity existed but is no longer available.
	KindGone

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

// Errors reported to clients. Declare one here only if a client or the calling
// code reacts to it; wrap any other failure with fmt.Errorf and %w.
var (
	// ErrNotFound indicates a link was not found or has been soft-deleted.
	ErrNotFound = &Error{Kind: KindNotFound, Code: "not_found", Message: "link not found"}

	// ErrLinkGone indicates a link is expired or has reached its max click limit.
	ErrLinkGone = &Error{Kind: KindGone, Code: "link_gone", Message: "link is no longer available"}
)

// ErrShortCodeCollision indicates a generated short code already exists. The
// service retries on it and clients never see it, so it has no Kind.
var ErrShortCodeCollision = errors.New("short code collision")

// invalid returns an error for input that breaks a business rule.
func invalid(message string) error {
	return &Error{Kind: KindInvalid, Code: "validation_error", Message: message}
}
