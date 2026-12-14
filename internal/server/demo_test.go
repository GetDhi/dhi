package server

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"dhi/internal/config"
)

func demoTestRouter(t *testing.T, enabled bool) http.Handler {
	t.Helper()
	cfg := config.Default()
	cfg.Demo.Enabled = enabled
	cfg.Extensions.LocalDir = t.TempDir()
	router, err := NewRouter(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	if err != nil {
		t.Fatal(err)
	}
	return router
}

func TestDemoRestrictions(t *testing.T) {
	router := demoTestRouter(t, true)
	// These must fail before database access, including GET routes with side effects.
	for _, route := range []string{
		"POST /api/v1/auth/setup", "PATCH /api/v1/auth/profile", "POST /api/v1/auth/reset-password",
		"POST /api/v1/auth/mfa/setup", "POST /api/v1/auth/sessions/revoke-others",
		"POST /api/v1/auth/organizations", "PATCH /api/v1/auth/organization",
		"POST /api/v1/spaces", "POST /api/v1/import/space",
		"DELETE /api/v1/spaces/johns-kitchen/collections/posts",
		"PATCH /api/v1/spaces/johns-kitchen/members/member",
		"POST /api/v1/spaces/johns-kitchen/api-keys",
		"POST /api/v1/spaces/johns-kitchen/domains",
		"POST /api/v1/spaces/johns-kitchen/webhooks/hook/test",
		"POST /api/v1/spaces/johns-kitchen/flows",
		"POST /api/v1/spaces/johns-kitchen/newsletter/issues",
		"POST /api/v1/spaces/johns-kitchen/static-export/targets/target/deploy",
		"POST /api/v1/spaces/johns-kitchen/extensions/test/install",
		"GET /api/v1/auth/oauth/google/start", "GET /api/v1/auth/oauth/google/callback",
		"GET /api/v1/auth/magic-link/verify",
		"GET /api/v1/public/spaces/johns-kitchen/newsletter/unsubscribe",
		"POST /api/v1/public/spaces/johns-kitchen/forms/contact/submit",
		"POST /johns-kitchen/contact",
	} {
		t.Run(route, func(t *testing.T) {
			method, path, _ := strings.Cut(route, " ")
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(`{}`)))
			if rec.Code != http.StatusForbidden {
				t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestDemoGraphQLCannotBypassRestrictions(t *testing.T) {
	router := demoTestRouter(t, true)
	payload, _ := json.Marshal(map[string]string{"query": `mutation { a: authUpdateProfile(input: {email:"changed@example.com"}) { status } b: schemaCreateSpace(input:{name:"Other"}) { status } }`})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/v1/graphql", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)
	if rec.Code != 200 || strings.Count(rec.Body.String(), "shared demo") != 2 {
		t.Fatalf("GraphQL restrictions: %d %s", rec.Code, rec.Body.String())
	}
}

func TestDemoMetadataAndDisabledLogin(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		router := demoTestRouter(t, enabled)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest("GET", "/api/v1/demo", nil))
		var payload struct {
			Enabled bool   `json:"enabled"`
			Reset   string `json:"next_reset_at"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
			t.Fatal(err)
		}
		if payload.Enabled != enabled || (payload.Reset != "") != enabled || rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("metadata: %s", rec.Body.String())
		}
		if !enabled {
			rec = httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequest("POST", "/api/v1/auth/demo", nil))
			if rec.Code != 404 {
				t.Fatalf("demo login exposed: %d", rec.Code)
			}
		}
	}
	// Unknown/new mutations must fail closed until explicitly reviewed.
	if demoAllowed("POST /api/v1/spaces/{space}/future-feature") {
		t.Fatal("unreviewed mutation allowed")
	}
}

func TestDemoResetUsesUTC(t *testing.T) {
	now := time.Date(2026, 12, 15, 2, 30, 0, 0, time.FixedZone("UTC+0530", 19800))
	got := nextDemoReset(now)
	if got.Format(time.RFC3339) != "2026-12-15T00:00:00Z" {
		t.Fatalf("reset: %s", got)
	}
}

func TestDemoLimitsConcurrentPasswordChecks(t *testing.T) {
	policy := newDemoPolicy(nil)
	entered := make(chan struct{}, 4)
	release := make(chan struct{})
	handler := policy.wrap("POST /api/v1/auth/demo", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		entered <- struct{}{}
		<-release
		w.WriteHeader(http.StatusNoContent)
	}))
	var running sync.WaitGroup
	for range 2 {
		running.Add(1)
		go func() {
			defer running.Done()
			handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("POST", "/api/v1/auth/demo", nil))
		}()
	}
	<-entered
	<-entered
	rejected := httptest.NewRecorder()
	handler.ServeHTTP(rejected, httptest.NewRequest("POST", "/api/v1/auth/demo", nil))
	if rejected.Code != http.StatusTooManyRequests || rejected.Header().Get("Retry-After") == "" {
		t.Fatalf("burst login: %d %s", rejected.Code, rejected.Body.String())
	}
	close(release)
	running.Wait()
	next := httptest.NewRecorder()
	handler.ServeHTTP(next, httptest.NewRequest("POST", "/api/v1/auth/demo", nil))
	if next.Code != http.StatusNoContent {
		t.Fatalf("login slot was not released: %d", next.Code)
	}
}
