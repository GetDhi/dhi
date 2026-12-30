package server

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"dhi/internal/config"
	"dhi/internal/database"
)

func TestAdminAddressMountsIntegration(t *testing.T) {
	dsn := os.Getenv("DHI_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set DHI_TEST_DATABASE_URL for isolated-schema PostgreSQL coverage")
	}
	ctx := context.Background()
	admin, err := database.Open(ctx, config.DatabaseConfig{URL: dsn, MaxOpenConns: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	ns := fmt.Sprintf("admin_mounts_%d", time.Now().UnixNano())
	if _, err = admin.ExecContext(ctx, "CREATE SCHEMA "+ns); err != nil {
		t.Fatal(err)
	}
	defer admin.ExecContext(ctx, "DROP SCHEMA "+ns+" CASCADE")
	parsed, _ := url.Parse(dsn)
	q := parsed.Query()
	q.Set("search_path", ns)
	parsed.RawQuery = q.Encode()
	db, err := database.Open(ctx, config.DatabaseConfig{URL: parsed.String(), MaxOpenConns: 4})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = database.RunMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`UPDATE organizations SET name='Acme',slug='acme',admin_url='https://admin.acme.example/cp/',admin_host='admin.acme.example' WHERE id='org_default'`); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.Auth.SharedAdminURL = "https://shared.example/cms/"
	cfg.Extensions.LocalDir = t.TempDir()
	cfg.Assets.LocalDir = t.TempDir()
	handler, err := NewRouter(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), db)
	if err != nil {
		t.Fatal(err)
	}
	check := func(address, base, organization string) {
		t.Helper()
		r := httptest.NewRequest("GET", address, nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, r)
		if rec.Code != 200 {
			t.Fatalf("%s: %d %s", address, rec.Code, rec.Body.String())
		}
		html := rec.Body.String()
		if !strings.Contains(html, `<base href="`+base+`">`) {
			t.Fatalf("missing mount %s: %.300s", base, html)
		}
		if !strings.Contains(html, `window.__DHI_ADMIN__=`) {
			t.Fatal("missing bootstrap")
		}
		if organization != "" && !strings.Contains(html, `"name":"`+organization+`"`) {
			t.Fatal("missing organization scope")
		}
		// Fetch a real asset through the configured mount, not the old /admin path.
		marker := `src="./assets/`
		start := strings.Index(html, marker)
		if start < 0 {
			t.Fatal("admin must be built with relocatable asset paths")
		}
		asset := strings.Split(html[start+len(`src="./`):], `"`)[0]
		u, _ := url.Parse(address)
		u.Path = base + asset
		rec = httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest("GET", u.String(), nil))
		if rec.Code != 200 || !strings.Contains(rec.Header().Get("Content-Type"), "javascript") {
			t.Fatalf("asset %s: %d %s", u, rec.Code, rec.Header().Get("Content-Type"))
		}
	}
	check("https://shared.example/cms/login", "/cms/", "")
	check("https://admin.acme.example/cp/login", "/cp/", "Acme")
	if _, err = db.Exec(`UPDATE organizations SET admin_url='https://admin.acme.example/' WHERE id='org_default'`); err != nil {
		t.Fatal(err)
	}
	check("https://admin.acme.example/login", "/", "Acme")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest("GET", "https://unknown.example/api/v1/auth/organizations", nil))
	if rec.Code != 403 {
		t.Fatalf("unknown host auth: %d", rec.Code)
	}
	// A changed shared URL must not require database edits or move tenant data.
	cfg.Auth.SharedAdminURL = "https://new-shared.example/dhi/"
	handler, err = NewRouter(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), db)
	if err != nil {
		t.Fatal(err)
	}
	check("https://new-shared.example/dhi/login", "/dhi/", "")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest("GET", "https://shared.example/api/v1/auth/organizations", nil))
	if rec.Code != 403 {
		t.Fatal("old shared address still authenticates")
	}
}
