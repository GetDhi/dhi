package server

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"dhi/internal/assets"
	"dhi/internal/config"
	"dhi/internal/content"
	"dhi/internal/database"
	"dhi/internal/document"
	"dhi/internal/permissions"
	"dhi/internal/schema"
	"dhi/internal/seed"
)

func TestPublicDemoIntegration(t *testing.T) {
	raw := os.Getenv("DHI_TEST_DATABASE_URL")
	if raw == "" {
		t.Skip("set DHI_TEST_DATABASE_URL to test the public demo in an isolated schema")
	}
	ctx := context.Background()
	admin, err := sql.Open("pgx", raw)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	schemaName := fmt.Sprintf("demo_it_%d", time.Now().UnixNano())
	if _, err := admin.ExecContext(ctx, `CREATE SCHEMA `+schemaName); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := admin.Exec(`DROP SCHEMA ` + schemaName + ` CASCADE`); err != nil {
			t.Error(err)
		}
	}()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	query := u.Query()
	query.Set("search_path", schemaName)
	u.RawQuery = query.Encode()
	db, err := sql.Open("pgx", u.String())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := database.RunMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.Auth.SharedAdminURL = "https://example.com/admin/"
	cfg.Demo.Enabled = true
	cfg.App.SecretKey = "public-demo-integration-test-secret"
	cfg.Assets.LocalDir = t.TempDir()
	cfg.Extensions.LocalDir = t.TempDir()
	if err := seed.NewService(db, cfg.Assets.LocalDir).SeedDemo(ctx); err != nil {
		t.Fatal(err)
	}
	router, err := NewRouter(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), db)
	if err != nil {
		t.Fatal(err)
	}
	t.Run("localized listing releases a single pooled connection", func(t *testing.T) {
		var ownerID string
		if err := db.QueryRow(`SELECT id FROM users WHERE email='john@example.com'`).Scan(&ownerID); err != nil {
			t.Fatal(err)
		}
		db.SetMaxOpenConns(1)
		defer db.SetMaxOpenConns(8)
		limited, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		service := content.NewService(db, assets.NewService(db, cfg.Assets), permissions.NewService(db))
		result, err := service.ListEntries(limited, ownerID, "johns-kitchen", "posts", url.Values{}, "owner")
		if err != nil {
			t.Fatal(err)
		}
		if len(result.Entries) == 0 {
			t.Fatal("no localized sample entries")
		}
	})
	var cookie *http.Cookie
	request := func(method, path string, payload any) *httptest.ResponseRecorder {
		t.Helper()
		body, _ := json.Marshal(payload)
		req := httptest.NewRequest(method, path, bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if cookie != nil {
			req.AddCookie(cookie)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}
	requireStatus := func(rec *httptest.ResponseRecorder, status int) {
		t.Helper()
		if rec.Code != status {
			t.Fatalf("expected %d, got %d: %s", status, rec.Code, rec.Body.String())
		}
	}
	login := request("POST", "/api/v1/auth/demo", map[string]string{"email": "attacker@example.com"})
	requireStatus(login, 200)
	if cookies := login.Result().Cookies(); len(cookies) != 2 {
		t.Fatal("missing session cookie")
	} else {
		cookie = cookies[0]
	}
	if !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode {
		t.Fatalf("unsafe cookie: %+v", cookie)
	}
	requireStatus(request("GET", "/api/v1/auth/me", nil), 200)
	t.Run("website navigation uses public settings and verified domains", func(t *testing.T) {
		assertAddress := func(path, expected string) {
			t.Helper()
			response := request("GET", path, nil)
			if response.Code != 200 {
				t.Fatalf("space response: %d %s", response.Code, response.Body.String())
			}
			var payload struct {
				Space schema.Space `json:"space"`
			}
			if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
				t.Fatal(err)
			}
			if payload.Space.PublicURL != expected {
				t.Fatalf("website address: got %q want %q", payload.Space.PublicURL, expected)
			}
		}
		assertAddress("/api/v1/spaces/johns-kitchen", "/johns-kitchen/en/")
		var ownerID string
		if err := db.QueryRow(`SELECT id FROM users WHERE email='john@example.com'`).Scan(&ownerID); err != nil {
			t.Fatal(err)
		}
		service := schema.NewService(db)
		domain, err := service.CreateDomain(ctx, ownerID, "johns-kitchen", schema.CreateDomainInput{Domain: "kitchen.example", IsPrimary: true})
		if err != nil {
			t.Fatal(err)
		}
		defer db.Exec(`DELETE FROM domains WHERE id=$1`, domain.ID)
		assertAddress("/api/v1/spaces/johns-kitchen", "/johns-kitchen/en/")
		if _, err := db.Exec(`UPDATE domains SET verified_at=NOW() WHERE id=$1`, domain.ID); err != nil {
			t.Fatal(err)
		}
		assertAddress("/api/v1/spaces/johns-kitchen", "https://kitchen.example/en/")
		headless, err := service.CreateSpace(ctx, ownerID, schema.CreateSpaceInput{Name: "Headless", Slug: "demo-headless"})
		if err != nil {
			t.Fatal(err)
		}
		assertAddress("/api/v1/spaces/"+headless.Slug, "")
	})
	t.Run("published kitchen notebook includes the formatting samples", func(t *testing.T) {
		page := request("GET", "/johns-kitchen/en/blog/kitchen-notebook", nil)
		if page.Code != 200 {
			t.Fatalf("notebook response: %d %s", page.Code, page.Body.String())
		}
		for _, element := range []string{"<table", "<figcaption", "type=\"checkbox\"", "data-grid-columns=\"2\"", "Cook tonight"} {
			if !strings.Contains(page.Body.String(), element) {
				t.Errorf("published notebook missing %s", element)
			}
		}
	})

	t.Run("seeded content buttons stay in their publication and locale", func(t *testing.T) {
		get := func(path string) *httptest.ResponseRecorder {
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
			return response
		}
		// Include historical versions and drafts: restoring or publishing them
		// must not bring back a broken link.
		rows, err := db.Query(`SELECT e.locale, e.data FROM entries e JOIN spaces s ON s.id=e.space_id WHERE s.slug='johns-kitchen'
UNION ALL SELECT v.locale, v.data FROM entry_versions v JOIN spaces s ON s.id=v.space_id WHERE s.slug='johns-kitchen'`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		destinations := map[string]bool{}
		for rows.Next() {
			var locale string
			var data []byte
			if err := rows.Scan(&locale, &data); err != nil {
				t.Fatal(err)
			}
			var entry struct {
				Body document.Document `json:"body"`
			}
			if err := json.Unmarshal(data, &entry); err != nil {
				t.Fatal(err)
			}
			var visit func([]document.Node)
			visit = func(nodes []document.Node) {
				for _, node := range nodes {
					if node.Type == "button" {
						target, _ := node.Attrs["url"].(string)
						if !strings.HasPrefix(target, "/johns-kitchen/"+locale+"/") {
							t.Errorf("%s button %q leaves its publication or locale: %q", locale, node.Attrs["label"], target)
						}
						destinations[target] = true
					}
					visit(node.Children)
				}
			}
			visit(entry.Body.Children)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		rows.Close()
		if len(destinations) == 0 {
			t.Fatal("no seeded content buttons checked")
		}
		for target := range destinations {
			response := get(target)
			if response.Code != http.StatusOK {
				t.Errorf("button destination %q returned %d", target, response.Code)
			}
		}
		contact := get("/johns-kitchen/en/contact")
		if contact.Code != http.StatusOK || !strings.Contains(contact.Body.String(), `href="/johns-kitchen/en/forms/contact_requests"`) {
			t.Fatal("published contact page does not link to its public form")
		}
		form := get("/johns-kitchen/en/forms/contact_requests")
		if form.Code != http.StatusOK || !strings.Contains(form.Body.String(), `name="message"`) || !strings.Contains(form.Body.String(), `/api/v1/public/spaces/johns-kitchen/forms/contact_requests/submit`) {
			t.Fatal("contact button does not lead to a working public contact form")
		}
	})

	t.Run("publication language navigation", func(t *testing.T) {
		for _, page := range []struct{ path, target string }{
			{"/johns-kitchen/en/", "/johns-kitchen/es/"},
			{"/johns-kitchen/en/blog/weeknight-pasta", "/johns-kitchen/es/blog/weeknight-pasta"},
			{"/johns-kitchen/en/about", "/johns-kitchen/es/about"},
			{"/johns-kitchen/en/contact", "/johns-kitchen/es/"},
			{"/johns-kitchen/ar/forms/contact_requests", "/johns-kitchen/es/forms/contact_requests"},
		} {
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, page.path, nil))
			if response.Code != 200 || !strings.Contains(response.Body.String(), `data-language-switcher`) || !strings.Contains(response.Body.String(), `href="`+page.target+`" hreflang="es"`) {
				t.Errorf("%s is missing its language navigation to %s", page.path, page.target)
			}
			target := httptest.NewRecorder()
			router.ServeHTTP(target, httptest.NewRequest(http.MethodGet, page.target, nil))
			if target.Code != 200 {
				t.Errorf("language destination %s returned %d", page.target, target.Code)
			}
		}
	})

	t.Run("language navigation keeps published translation slugs during draft edits", func(t *testing.T) {
		var id, slug, status string
		if err := db.QueryRow(`SELECT id, slug, status FROM entries WHERE locale='es' AND slug='weeknight-pasta'`).Scan(&id, &slug, &status); err != nil {
			t.Fatal(err)
		}
		defer db.Exec(`UPDATE entries SET slug=$2, status=$3 WHERE id=$1`, id, slug, status)
		if _, err := db.Exec(`UPDATE entries SET slug='private-draft-slug', status='draft' WHERE id=$1`, id); err != nil {
			t.Fatal(err)
		}
		page := httptest.NewRecorder()
		router.ServeHTTP(page, httptest.NewRequest(http.MethodGet, "/johns-kitchen/en/blog/weeknight-pasta", nil))
		if page.Code != 200 || !strings.Contains(page.Body.String(), `href="/johns-kitchen/es/blog/weeknight-pasta" hreflang="es"`) || strings.Contains(page.Body.String(), "private-draft-slug") {
			t.Fatal("language navigation uses a draft slug instead of the published translation")
		}
		target := httptest.NewRecorder()
		router.ServeHTTP(target, httptest.NewRequest(http.MethodGet, "/johns-kitchen/es/blog/weeknight-pasta", nil))
		if target.Code != 200 {
			t.Fatalf("published translation returned %d", target.Code)
		}
	})

	var seededAsset string
	if err := db.QueryRow(`SELECT id FROM assets LIMIT 1`).Scan(&seededAsset); err != nil {
		t.Fatal(err)
	}
	reference := request("GET", "/uploads/"+seededAsset, nil)
	requireStatus(reference, http.StatusTemporaryRedirect)
	requireStatus(request("GET", reference.Header().Get("Location"), nil), http.StatusOK)
	previousCookie := cookie
	cookie = nil
	requireStatus(request("GET", "/uploads/"+seededAsset, nil), http.StatusUnauthorized)
	cookie = previousCookie

	requireStatus(request("PATCH", "/api/v1/auth/profile", map[string]any{"email": "hijack@example.com"}), 403)
	requireStatus(request("POST", "/api/v1/spaces/johns-kitchen/webhooks/test/test", nil), 403)

	entryData := map[string]any{"title": "Grant demo test", "slug": "grant-demo-test", "body": map[string]any{"type": "doc", "version": 1, "children": []any{map[string]any{"type": "paragraph", "children": []any{map[string]any{"type": "text", "text": "A real editable demo."}}}}}}
	created := request("POST", "/api/v1/spaces/johns-kitchen/content/posts", map[string]any{"locale": "en", "status": "draft", "data": entryData})
	requireStatus(created, 201)
	var payload struct {
		Entry struct {
			ID string `json:"id"`
		} `json:"entry"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	entryPath := "/api/v1/spaces/johns-kitchen/content/posts/" + payload.Entry.ID
	requireStatus(request("PATCH", entryPath, map[string]any{"status": "published"}), 200)
	requireStatus(request("PATCH", "/api/v1/spaces/johns-kitchen/site", map[string]any{"site": map[string]any{"tagline": "Demo appearance changed"}}), 200)
	requireStatus(request("GET", "/johns-kitchen/en/", nil), 200)

	upload := func(data []byte, name string) *httptest.ResponseRecorder {
		t.Helper()
		var body bytes.Buffer
		form := multipart.NewWriter(&body)
		file, err := form.CreateFormFile("file", name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = file.Write(data); err != nil {
			t.Fatal(err)
		}
		form.Close()
		req := httptest.NewRequest("POST", "/api/v1/spaces/johns-kitchen/assets", &body)
		req.Header.Set("Content-Type", form.FormDataContentType())
		req.AddCookie(cookie)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}
	png, _ := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+j8x8AAAAASUVORK5CYII=")
	requireStatus(upload(png, "small.png"), 201)
	rejected := upload([]byte("<svg xmlns=\"http://www.w3.org/2000/svg\"></svg>"), "unsafe.svg")
	if rejected.Code < 400 || !strings.Contains(rejected.Body.String(), "images only") {
		t.Fatalf("unsafe upload: %d %s", rejected.Code, rejected.Body.String())
	}
	rejected = upload(make([]byte, (2<<20)+1), "large.png")
	if rejected.Code < 400 {
		t.Fatal("oversized upload accepted")
	}

	// Inflate only this schema's aggregate, then ensure the upload admission check
	// rejects it without writing a file. Reset removes all such visitor changes.
	if _, err = db.Exec(`UPDATE assets SET size_bytes=100*1024*1024 WHERE id=(SELECT id FROM assets LIMIT 1)`); err != nil {
		t.Fatal(err)
	}
	requireStatus(upload(png, "over-quota.png"), 409)
	requireStatus(request("DELETE", entryPath, nil), 200)
	if _, err = db.Exec(`DELETE FROM sessions`); err != nil {
		t.Fatal(err)
	}
	requireStatus(request("GET", "/api/v1/auth/me", nil), 401)
	requireStatus(request("POST", "/api/v1/auth/demo", nil), 200)
}
