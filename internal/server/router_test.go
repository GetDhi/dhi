package server

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"dhi/internal/config"
)

func TestSubscriberRoutesRequireAuthentication(t *testing.T) {
	var cfg config.Config
	cfg.Extensions.LocalDir = t.TempDir()
	router, err := NewRouter(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	if err != nil {
		t.Fatal(err)
	}

	for _, route := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/v1/spaces/demo/subscribers"},
		{http.MethodPost, "/api/v1/spaces/demo/subscribers/import"},
	} {
		t.Run(route.method+" "+route.path, func(t *testing.T) {
			request := httptest.NewRequest(route.method, route.path, nil)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)

			// Exercise the full router: missing registrations return 404 instead.
			if response.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401; body = %s", response.Code, response.Body.String())
			}
		})
	}
}
