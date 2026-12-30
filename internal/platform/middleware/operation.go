package middleware

import (
	"net/http"

	"github.com/fev0ks/sandbox-url-shortener/internal/platform/requestmeta"
)

// Operation names the operation a route performs. The logger adds the name to
// every record of the request, so handlers and services do not repeat it.
//
// It wraps a single route rather than the whole mux:
//
//	mux.HandleFunc("DELETE /links/{id}", middleware.Operation("link_delete", h.Delete))
func Operation(name string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		next(w, r.WithContext(requestmeta.WithOperation(r.Context(), name)))
	}
}
