package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSPAEntryIsNotCached(t *testing.T) {
	for _, path := range []string{"/", "/settings"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d", path, rec.Code)
		}
		cache := strings.ToLower(rec.Header().Get("Cache-Control"))
		if !strings.Contains(cache, "no-store") {
			t.Fatalf("%s cache-control = %q", path, cache)
		}
	}
}
