package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"sandbox_url_shortener/internal/platform/requestmeta"
)

func TestOperation(t *testing.T) {
	var got string
	handler := Operation("link_delete", func(_ http.ResponseWriter, r *http.Request) {
		got = requestmeta.Operation(r.Context())
	})
	handler(httptest.NewRecorder(), httptest.NewRequest(http.MethodDelete, "/", nil))

	if got != "link_delete" {
		t.Errorf("operation = %q, want link_delete", got)
	}
}
