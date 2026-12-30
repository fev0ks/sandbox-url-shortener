// Package apierror is the single place that maps identity errors to HTTP
// responses, so that every endpoint reports the same failure the same way.
package apierror

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/fev0ks/sandbox-url-shortener/services/identity/internal/domain"
)

// StatusClientClosedRequest is the nginx convention for a request abandoned by
// the client. Nobody reads the response; the status keeps such requests out of
// the 5xx rate.
const StatusClientClosedRequest = 499

// Codes of failures that are not domain errors. Like the codes in the domain
// package, they are part of the public API contract.
const (
	codeClientClosed = "client_closed_request"
	codeTimeout      = "timeout"
	codeInternal     = "internal_error"
)

// Response describes how to report an error to the client and to the log. Code
// also serves as the error_kind log field.
type Response struct {
	Status  int
	Code    string
	Message string
	Level   slog.Level
}

type outcome struct {
	status int
	level  slog.Level
}

// outcomes must cover every domain.Kind.
//
// Unauthorized is DEBUG because every anonymous page view asks for the current
// session; failed logins are recorded by the audit log. Unavailable is ERROR
// because only a deployment change can fix it.
var outcomes = map[domain.Kind]outcome{
	domain.KindInvalid:      {http.StatusBadRequest, slog.LevelInfo},
	domain.KindUnauthorized: {http.StatusUnauthorized, slog.LevelDebug},
	domain.KindForbidden:    {http.StatusForbidden, slog.LevelInfo},
	domain.KindConflict:     {http.StatusConflict, slog.LevelInfo},
	domain.KindUnavailable:  {http.StatusServiceUnavailable, slog.LevelError},
}

// From maps err to a response. ctx is the request context: it tells a request
// abandoned by the client from an internal cancellation, which is a failure.
//
// Only a domain.Error contributes its own text to the message. Any other error
// may carry internal details and belongs in the log alone.
func From(ctx context.Context, err error) Response {
	var known *domain.Error
	if errors.As(err, &known) {
		if out, ok := outcomes[known.Kind]; ok {
			return Response{out.status, known.Code, known.Message, out.level}
		}
	}

	switch {
	case errors.Is(err, context.Canceled) && errors.Is(ctx.Err(), context.Canceled):
		return Response{StatusClientClosedRequest, codeClientClosed, "client closed request", slog.LevelInfo}
	case errors.Is(err, context.DeadlineExceeded):
		return Response{http.StatusGatewayTimeout, codeTimeout, "request timed out", slog.LevelError}
	default:
		return Response{http.StatusInternalServerError, codeInternal, "identity request failed", slog.LevelError}
	}
}
