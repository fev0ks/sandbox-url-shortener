// Package redirect serves the public short-code redirect endpoint.
package redirect

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"sandbox_url_shortener/internal/platform/httppolicy"
	"sandbox_url_shortener/internal/platform/metrics"
	"sandbox_url_shortener/internal/platform/requestmeta"
	"sandbox_url_shortener/services/shortener/internal/domain"
	"sandbox_url_shortener/services/shortener/internal/transport/http/stdlib/apierror"
)

// Handler holds the dependencies needed to resolve and redirect short codes.
type Handler struct {
	svc Resolver
	log *slog.Logger
}

// Resolver is the exact capability the redirect transport needs.
type Resolver interface {
	ResolveAndTrackVisit(ctx context.Context, shortCode string, visit domain.VisitMetadata) (*domain.Link, error)
}

// NewHandler creates a new redirect HTTP handler.
func NewHandler(svc Resolver, log *slog.Logger) *Handler {
	return &Handler{svc: svc, log: log}
}

// Register wires the redirect catch-all route onto the given mux.
//
// Note: Go 1.22+ http.ServeMux resolves by pattern specificity, not by
// registration order, so this catch-all does NOT shadow more specific
// routes registered elsewhere.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /{shortCode}", h.Redirect)
}

// Redirect handles GET /{shortCode} — resolves the code and 302s to the original URL.
func (h *Handler) Redirect(w http.ResponseWriter, r *http.Request) {
	shortCode := r.PathValue("shortCode")
	h.log.DebugContext(r.Context(), "redirect requested",
		slog.String("operation", "redirect_resolve"),
		slog.String("short_code", shortCode),
	)

	link, err := h.svc.ResolveAndTrackVisit(r.Context(), shortCode, domain.VisitMetadata{
		RequestID:  requestmeta.RequestID(r.Context()),
		OccurredAt: time.Now().UTC(),
		IP:         httppolicy.ClientIP(r),
		UserAgent:  r.UserAgent(),
		Referer:    r.Referer(),
	})
	if err != nil {
		resp := apierror.From(r.Context(), err)
		metrics.ObserveRedirectResolve("shortener", resolveResult(resp.Status))
		h.log.LogAttrs(r.Context(), resp.Level, "redirect failed",
			slog.String("operation", "redirect_resolve"),
			slog.String("error_kind", resp.Code),
			slog.String("short_code", shortCode),
			slog.Any("error", err),
		)
		// The client is a browser following a link, so the body is plain text.
		http.Error(w, http.StatusText(resp.Status), resp.Status)
		return
	}

	metrics.ObserveRedirectResolve("shortener", "success")
	h.log.DebugContext(r.Context(), "redirect resolved",
		slog.String("operation", "redirect_resolve"),
		slog.String("short_code", shortCode),
		slog.String("link_id", link.ID.String()),
	)
	http.Redirect(w, r, link.OriginalURL, http.StatusFound)
}

// resolveResult returns the metric label for a failed redirect.
func resolveResult(status int) string {
	switch status {
	case http.StatusNotFound:
		return "not_found"
	case http.StatusGone:
		return "gone"
	case apierror.StatusClientClosedRequest:
		return "canceled"
	default:
		return "error"
	}
}
