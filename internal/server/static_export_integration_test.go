package server

import (
	"archive/zip"
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"dhi/internal/assets"
	"dhi/internal/config"
	"dhi/internal/database"
	"dhi/internal/seed"
	"dhi/internal/staticexport"
	"golang.org/x/net/html"
)

func TestStaticExportRoutesRequireAuthentication(t *testing.T) {
	cfg := config.Default()
	cfg.Auth.SharedAdminURL = "https://example.com/admin/"
	cfg.Extensions.LocalDir = t.TempDir()
	handler, err := NewRouter(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, route := range []struct{ method, path string }{{"GET", "routes"}, {"GET", "builds"}, {"POST", "builds"}, {"GET", "builds/b/download"}, {"DELETE", "builds/b"}, {"GET", "targets"}, {"POST", "targets"}, {"PUT", "targets/t"}, {"DELETE", "targets/t"}, {"POST", "targets/t/deploy"}, {"GET", "deployments"}} {
		t.Run(route.method+route.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(route.method, "/api/v1/spaces/demo/static-export/"+route.path, nil))
			if rec.Code != 401 {
				t.Fatalf("expected authentication, got %d: %s", rec.Code, rec.Body.String())
			}
		})
	}
}

// Uses an isolated schema and temporary assets; never changes the review site's data.
func TestStaticExportLifecycleIntegration(t *testing.T) {
	raw := os.Getenv("DHI_TEST_DATABASE_URL")
	if raw == "" {
		t.Skip("set DHI_TEST_DATABASE_URL for the static export lifecycle test")
	}
	ctx := context.Background()
	admin, err := sql.Open("pgx", raw)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	schemaName := fmt.Sprintf("static_it_%d", time.Now().UnixNano())
	if _, err = admin.ExecContext(ctx, `CREATE SCHEMA `+schemaName); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := admin.ExecContext(ctx, `DROP SCHEMA `+schemaName+` CASCADE`); err != nil {
			t.Error(err)
		}
	}()
	u, _ := url.Parse(raw)
	q := u.Query()
	q.Set("search_path", schemaName)
	u.RawQuery = q.Encode()
	db, err := sql.Open("pgx", u.String())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = database.RunMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.Auth.SharedAdminURL = "https://example.com/admin/"
	cfg.App.SecretKey = "static-export-integration-test-secret"
	cfg.Extensions.LocalDir = t.TempDir()
	cfg.Assets.LocalDir = t.TempDir()
	if err = seed.NewService(db, cfg.Assets.LocalDir).SeedDemo(ctx); err != nil {
		t.Fatal(err)
	}
	var userID, spaceID string
	if err = db.QueryRow(`SELECT id FROM users WHERE email='john@example.com'`).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRow(`SELECT id FROM spaces WHERE slug='johns-kitchen'`).Scan(&spaceID); err != nil {
		t.Fatal(err)
	}
	assetService := assets.NewService(db, cfg.Assets)
	asset, err := assetService.Upload(ctx, userID, "johns-kitchen", strings.NewReader("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"2\" height=\"2\"></svg>"), "logo.svg", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`UPDATE spaces SET site_settings=jsonb_set(site_settings,'{logo_url}',to_jsonb($1::text)) WHERE id=$2`, asset.URL, spaceID); err != nil {
		t.Fatal(err)
	}
	handler, err := NewRouter(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), db)
	if err != nil {
		t.Fatal(err)
	}
	request := func(method, path string, payload any, cookie *http.Cookie) *httptest.ResponseRecorder {
		t.Helper()
		var body io.Reader
		if payload != nil {
			data, _ := json.Marshal(payload)
			body = bytes.NewReader(data)
		}
		req := httptest.NewRequest(method, path, body)
		req.Header.Set("Content-Type", "application/json")
		if cookie != nil {
			req.AddCookie(cookie)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}
	login := request("POST", "/api/v1/auth/login", map[string]string{"email": "john@example.com", "password": "devpassword123", "organization_slug": "johns-kitchen-media"}, nil)
	if login.Code != 200 {
		t.Fatalf("login %d %s", login.Code, login.Body.String())
	}
	cookies := login.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("missing session")
	}
	cookie := cookies[0]
	root := "/api/v1/spaces/johns-kitchen/static-export/"
	check := func(rec *httptest.ResponseRecorder, status int) {
		t.Helper()
		if rec.Code != status {
			t.Fatalf("got %d want %d: %s", rec.Code, status, rec.Body.String())
		}
	}
	r := request("GET", root+"routes", nil, cookie)
	check(r, 200)
	var listed struct {
		Routes []staticexport.Route `json:"routes"`
	}
	if err = json.Unmarshal(r.Body.Bytes(), &listed); err != nil {
		t.Fatal(err)
	}
	paths := []string{}
	for _, route := range listed.Routes {
		if strings.Contains(route.Path, "search") || strings.Contains(route.Path, "forms/") {
			t.Fatal("interactive route offered")
		}
		paths = append(paths, route.Path)
	}
	if len(paths) < 4 {
		t.Fatalf("too few routes: %v", paths)
	}
	o := staticexport.Options{SiteURL: "https://example.com/docs/", IncludeAssets: true, Sitemap: true, Routes: paths}
	bad := o
	bad.Routes = []string{"/made-up/"}
	check(request("POST", root+"builds", bad, cookie), 400)
	started := request("POST", root+"builds", o, cookie)
	check(started, 202)
	var result struct {
		Build staticexport.Build `json:"build"`
	}
	if err = json.Unmarshal(started.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	buildID := result.Build.ID
	var built staticexport.Build
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		res := request("GET", root+"builds", nil, cookie)
		check(res, 200)
		var data struct {
			Builds []staticexport.Build `json:"builds"`
			Total  int                  `json:"total"`
		}
		json.Unmarshal(res.Body.Bytes(), &data)
		if data.Total != 1 {
			t.Fatal("build not persisted")
		}
		built = data.Builds[0]
		if built.Status != "building" {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if built.Status != "success" {
		t.Fatalf("build did not succeed: %+v", built)
	}
	if built.Pages != len(paths) || built.Size == 0 || built.Assets < 3 {
		t.Fatalf("wrong metrics: %+v", built)
	}
	download := request("GET", root+"builds/"+buildID+"/download", nil, cookie)
	check(download, 200)
	archive, err := zip.NewReader(bytes.NewReader(download.Body.Bytes()), int64(download.Body.Len()))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, f := range archive.File {
		rd, _ := f.Open()
		body, _ := io.ReadAll(rd)
		rd.Close()
		if strings.HasSuffix(f.Name, ".html") && !utf8.Valid(body) {
			t.Fatalf("invalid Unicode in %s", f.Name)
		}
		files[f.Name] = string(body)
	}
	for name, body := range files {
		if !strings.HasSuffix(name, ".html") {
			continue
		}
		document, err := html.Parse(strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		var inspect func(*html.Node)
		inspect = func(n *html.Node) {
			for _, a := range n.Attr {
				if a.Key != "href" && a.Key != "src" && a.Key != "poster" {
					continue
				}
				if !strings.HasPrefix(a.Val, "/") || strings.HasPrefix(a.Val, "//") {
					continue
				}
				u, err := url.Parse(a.Val)
				if err != nil {
					t.Fatal(err)
				}
				target := strings.TrimPrefix(u.Path, "/")
				if _, ok := files[target]; ok {
					continue
				}
				if _, ok := files[strings.TrimRight(target, "/")+"/index.html"]; !ok {
					t.Errorf("broken local link in %s: %s", name, a.Val)
				}
			}
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				inspect(c)
			}
		}
		inspect(document)
	}
	home := files["docs/en/index.html"]
	if !strings.Contains(home, `href="/docs/en/blog/"`) || !strings.Contains(home, `https://example.com/docs/`) {
		t.Fatalf("links do not match deployment base path: %.500s", home)
	}
	if strings.Contains(home, "data-newsletter-form") || strings.Contains(home, `href="/docs/search"`) || strings.Contains(home, "static-export.invalid") {
		t.Fatalf("interactive controls or temporary URLs leaked: newsletter=%v search=%v temporary=%v", strings.Contains(home, "data-newsletter-form"), strings.Contains(home, `href="/docs/search"`), strings.Contains(home, "static-export.invalid"))
	}
	if !strings.Contains(files["docs/index.html"], `url=/docs/en/`) {
		t.Fatal("missing default-locale redirect")
	}
	if !strings.Contains(home, `src="/docs/media/`) {
		t.Fatal("local media was not bundled")
	}
	if !strings.Contains(files["docs/sitemap.xml"], "https://example.com/docs/") {
		t.Fatal("missing sitemap")
	}
	if _, ok := files["docs/_themes/default/style.css"]; !ok {
		t.Fatal("missing theme")
	}
	// The archive and history are space scoped, even when a valid build ID is supplied.
	check(request("GET", "/api/v1/spaces/unknown/static-export/builds/"+buildID+"/download", nil, cookie), 403)
	target := staticexport.Target{Name: "Review target", Provider: "netlify", Project: "existing-project", SiteURL: o.SiteURL, Token: "private-integration-token"}
	saved := request("POST", root+"targets", target, cookie)
	check(saved, 200)
	if strings.Contains(saved.Body.String(), target.Token) {
		t.Fatal("credential echoed")
	}
	var tr struct {
		Target staticexport.Target `json:"target"`
	}
	json.Unmarshal(saved.Body.Bytes(), &tr)
	var stored string
	if err = db.QueryRow(`SELECT token_ciphertext FROM static_deploy_targets WHERE id=$1`, tr.Target.ID).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored == target.Token || stored == "" {
		t.Fatal("credential stored without encryption")
	}
	check(request("GET", root+"targets", nil, cookie), 200)
	target.SiteURL = "https://other.example.com/"
	target.ID = tr.Target.ID
	target.Token = ""
	check(request("PUT", root+"targets/"+target.ID, target, cookie), 200)
	check(request("POST", root+"targets/"+target.ID+"/deploy", map[string]string{"build_id": buildID}, cookie), 400)
	check(request("DELETE", root+"targets/"+target.ID, nil, cookie), 204)
	// Viewer cannot create builds or inspect deployment credentials.
	viewer := request("POST", "/api/v1/auth/login", map[string]string{"email": "violet.viewer@example.com", "password": "devpassword123", "organization_slug": "johns-kitchen-media"}, nil)
	check(viewer, 200)
	vc := viewer.Result().Cookies()[0]
	check(request("POST", root+"builds", o, vc), 403)
	check(request("GET", root+"targets", nil, vc), 403)
	// A missing local asset produces a persisted, downloadable-only-on-success failure.
	if _, err = db.Exec(`UPDATE spaces SET site_settings=jsonb_set(site_settings,'{logo_url}',to_jsonb('/uploads/johns-kitchen/missing/missing.svg'::text)) WHERE id=$1`, spaceID); err != nil {
		t.Fatal(err)
	}
	failedStart := request("POST", root+"builds", o, cookie)
	check(failedStart, 202)
	var failedResult struct {
		Build staticexport.Build `json:"build"`
	}
	json.Unmarshal(failedStart.Body.Bytes(), &failedResult)
	failedStatus := "building"
	deadline = time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if err = db.QueryRow(`SELECT status FROM static_builds WHERE id=$1`, failedResult.Build.ID).Scan(&failedStatus); err != nil {
			t.Fatal(err)
		}
		if failedStatus != "building" {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if failedStatus != "error" {
		t.Fatal("failed build was not recorded")
	}
	check(request("GET", root+"builds/"+failedResult.Build.ID+"/download", nil, cookie), 404)
	// Even an otherwise privileged read-only API key cannot create an export or alter targets.
	keyResponse := request("POST", "/api/v1/spaces/johns-kitchen/api-keys", map[string]any{"name": "Read-only export test", "role": "admin", "read_only": true}, cookie)
	check(keyResponse, 201)
	var keyResult struct {
		Key struct {
			Token string `json:"token"`
		} `json:"api_key"`
	}
	json.Unmarshal(keyResponse.Body.Bytes(), &keyResult)
	for _, operation := range []struct{ method, path string }{{"POST", "builds"}, {"POST", "targets"}, {"DELETE", "builds/" + buildID}} {
		req := httptest.NewRequest(operation.method, root+operation.path, strings.NewReader("{}"))
		req.Header.Set("Authorization", "Bearer "+keyResult.Key.Token)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		check(rec, 403)
	}
	// Server restart marks interrupted jobs failed rather than inventing success.
	if _, err = db.Exec(`INSERT INTO static_builds(id,space_id,status,options) VALUES('interrupted',$1,'building',$2)`, spaceID, `{"site_url":"https://example.com/","routes":["/"]}`); err != nil {
		t.Fatal(err)
	}
	if _, err = staticexport.NewService(db, nil, cfg.App.SecretKey); err != nil {
		t.Fatal(err)
	}
	var status string
	if err = db.QueryRow(`SELECT status FROM static_builds WHERE id='interrupted'`).Scan(&status); err != nil || status != "error" {
		t.Fatalf("restart recovery failed: %s %v", status, err)
	}
	check(request("DELETE", root+"builds/"+buildID, nil, cookie), 204)
	check(request("GET", root+"builds/"+buildID+"/download", nil, cookie), 404)
}
