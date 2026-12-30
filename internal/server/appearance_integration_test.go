package server

import (
	"bytes"
	"context"
	"database/sql"
	"dhi/internal/config"
	"dhi/internal/database"
	"dhi/internal/permissions"
	"dhi/internal/schema"
	"dhi/internal/seed"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAppearancePublishingIntegration(t *testing.T) {
	dsn := os.Getenv("DHI_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set DHI_TEST_DATABASE_URL for isolated PostgreSQL coverage")
	}
	ctx := context.Background()
	admin, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	namespace := fmt.Sprintf("appearance_%d", time.Now().UnixNano())
	if _, err := admin.ExecContext(ctx, "CREATE SCHEMA "+namespace); err != nil {
		t.Fatal(err)
	}
	defer admin.ExecContext(ctx, "DROP SCHEMA "+namespace+" CASCADE")
	parsed, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	query := parsed.Query()
	query.Set("search_path", namespace)
	parsed.RawQuery = query.Encode()
	db, err := sql.Open("pgx", parsed.String())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := database.RunMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.Auth.SharedAdminURL = "https://example.com/admin/"
	cfg.App.SecretKey = "appearance-test-secret"
	cfg.Assets.LocalDir = t.TempDir()
	cfg.Extensions.LocalDir = t.TempDir()
	themesRoot := t.TempDir()
	themeRoot := filepath.Join(themesRoot, "reader")
	if err := os.MkdirAll(filepath.Join(themeRoot, "layouts"), 0700); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(themeRoot, "theme.json"), []byte(`{"key":"reader","name":"Reader","settings_version":2,"migrations":[{"from_version":1,"rename":{"old_width":"reading_width"}}],"capabilities":["introduction"],"settings":[{"name":"reading_width","label":"Reading width","type":"select","default":"normal","group":"Reading","scope":"theme","options":["normal","wide"]}]}`), 0600)
	os.WriteFile(filepath.Join(themeRoot, "layouts", "home.html"), []byte(`{{ define "home.html" }}<html><body><h1>{{ .Site.SiteName }}</h1><p>{{ theme_string .Options "reading_width" "normal" }}</p></body></html>{{ end }}`), 0600)
	t.Setenv("DHI_THEMES_DIR", themesRoot)

	if err := seed.NewService(db, cfg.Assets.LocalDir).SeedDemo(ctx); err != nil {
		t.Fatal(err)
	}
	var spaceID, userID string
	if err := db.QueryRowContext(ctx, "SELECT id FROM spaces WHERE slug='johns-kitchen'").Scan(&spaceID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, "SELECT id FROM users WHERE email='john@example.com'").Scan(&userID); err != nil {
		t.Fatal(err)
	}

	service := permissions.NewService(db)
	owner, err := service.ResolveRoleDefinition(ctx, spaceID, "owner")
	if err != nil {
		t.Fatal(err)
	}
	key, err := service.CreateAPIKey(ctx, spaceID, userID, owner, permissions.CreateAPIKeyInput{Name: "Appearance manager", Role: "owner"})
	if err != nil {
		t.Fatal(err)
	}
	readonly, err := service.CreateAPIKey(ctx, spaceID, userID, owner, permissions.CreateAPIKeyInput{Name: "Read only", Role: "owner", ReadOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	scoped, err := service.CreateAPIKey(ctx, spaceID, userID, owner, permissions.CreateAPIKeyInput{Name: "Scoped", Role: "owner", AllowedCollections: []string{"links"}})
	if err != nil {
		t.Fatal(err)
	}
	viewerRole, err := service.ResolveRoleDefinition(ctx, spaceID, "viewer")
	if err != nil {
		t.Fatal(err)
	}
	viewer, err := service.CreateAPIKey(ctx, spaceID, userID, owner, permissions.CreateAPIKeyInput{Name: "Viewer", Role: viewerRole.Name})
	if err != nil {
		t.Fatal(err)
	}
	handler, err := NewRouter(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), db)
	if err != nil {
		t.Fatal(err)
	}
	request := func(method, path, token string, payload any, status int) []byte {
		t.Helper()
		data, _ := json.Marshal(payload)
		req := httptest.NewRequest(method, path, bytes.NewReader(data))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != status {
			t.Fatalf("%s %s = %d want %d: %s", method, path, rec.Code, status, rec.Body.String())
		}
		return rec.Body.Bytes()
	}
	root := "/api/v1/spaces/johns-kitchen"
	request("GET", root+"/appearance", "", nil, 401)
	request("GET", root+"/appearance", viewer.Token, nil, 403)
	request("GET", root+"/appearance", key.Token, nil, 200)
	request("POST", root+"/blog/upgrade", readonly.Token, nil, 403)
	request("POST", root+"/blog/upgrade", scoped.Token, nil, 403)
	request("POST", root+"/blog/upgrade", key.Token, nil, 200)
	request("POST", root+"/blog/upgrade", key.Token, nil, 200)
	var cols struct {
		Collections []schema.Collection `json:"collections"`
	}
	_ = json.Unmarshal(request("GET", root+"/collections", key.Token, nil, 200), &cols)
	for _, col := range cols.Collections {
		if col.Name == "posts" {
			found := false
			for _, f := range col.Schema.Fields {
				if f.Name == "featured_image" {
					found = true
				}
			}
			if !found {
				t.Fatal("upgrade missing image field")
			}
		}
	}
	// Only published profiles and posts may enter public archives.
	create := func(collection string, data map[string]any, status string) string {
		var result struct {
			Entry struct {
				ID   string `json:"id"`
				Slug string `json:"slug"`
			} `json:"entry"`
		}
		_ = json.Unmarshal(request("POST", root+"/content/"+collection, key.Token, map[string]any{"data": data, "status": status, "locale": "en"}, 201), &result)
		return result.Entry.ID
	}
	author := create("authors", map[string]any{"name": "Appearance Author", "slug": "appearance-author", "bio": "Independent writing."}, "published")
	topic := create("topics", map[string]any{"name": "Ideas", "description": "New perspectives."}, "published")
	doc := map[string]any{"type": "doc", "version": 1, "children": []any{map[string]any{"type": "paragraph", "children": []any{map[string]any{"type": "text", "text": "An article for publication verification."}}}}}
	create("posts", map[string]any{"title": "Appearance published article", "slug": "appearance-published", "body": doc, "authors": []string{author}, "topics": []string{topic}, "featured": true}, "published")
	create("posts", map[string]any{"title": "Appearance secret draft", "slug": "appearance-secret", "body": doc, "authors": []string{author}, "topics": []string{topic}}, "draft")
	html := string(request("GET", "/johns-kitchen/en/authors/appearance-author", "", nil, 200))
	if !strings.Contains(html, "Appearance published article") || strings.Contains(html, "Appearance secret draft") {
		t.Fatal("author archive publication boundary failed")
	}
	topicHTML := string(request("GET", "/johns-kitchen/en/topics/ideas", "", nil, 200))
	if !strings.Contains(topicHTML, "Appearance published article") || strings.Contains(topicHTML, "Appearance secret draft") {
		t.Fatal("topic archive publication boundary failed")
	}

	// Draft preview changes must not alter live settings.
	var loaded struct {
		Space schema.Space `json:"space"`
	}
	_ = json.Unmarshal(request("GET", root, key.Token, nil, 200), &loaded)
	draft := loaded.Space.Site
	draft.Publication = map[string]any{"intro_title": "Private appearance preview"}
	draft.Theme.Settings["layout"] = "magazine"
	preview := string(request("POST", root+"/appearance/preview", key.Token, map[string]any{"site": draft}, 200))
	if !strings.Contains(preview, "Private appearance preview") {
		t.Fatal("preview did not use draft")
	}
	live := string(request("GET", "/johns-kitchen/en/", "", nil, 200))
	if strings.Contains(live, "Private appearance preview") || strings.Contains(live, "Appearance secret draft") {
		t.Fatal("draft leaked to live site")
	}
	request("PATCH", root+"/site", readonly.Token, map[string]any{"site": map[string]any{"brand": map[string]any{"text_color": "#123456"}}}, 403)
	request("PATCH", root+"/site", key.Token, map[string]any{"site": map[string]any{"theme": map[string]any{"key": "missing"}}}, 400)
	request("POST", "/api/v1/public/spaces/johns-kitchen/newsletter/subscribe", "", map[string]any{"email": "appearance-integration@example.com"}, 201)
	request("PATCH", root+"/site", key.Token, map[string]any{"site": map[string]any{"publication": map[string]any{"newsletter_enabled": false, "comments_title": "Reader notes"}, "footer_navigation": []schema.NavigationItem{{Label: "About", URL: "/about"}}}}, 200)
	request("POST", "/api/v1/public/spaces/johns-kitchen/newsletter/subscribe", "", map[string]any{"email": "blocked@example.com"}, 403)
	live = string(request("GET", "/johns-kitchen/en/", "", nil, 200))
	if strings.Contains(live, "data-newsletter-form data-action") || !strings.Contains(live, `href="/johns-kitchen/en/about"`) {
		t.Fatal("publication settings not reflected")
	}
	request("GET", "/johns-kitchen/en/authors/no-such-author", "", nil, 404)
	postHTML := string(request("GET", "/johns-kitchen/en/blog/appearance-published", "", nil, 200))
	if !strings.Contains(postHTML, "Reader notes") {
		t.Fatal("shared comment copy not rendered")
	}
	request("POST", "/api/v1/public/spaces/johns-kitchen/comments/posts/appearance-published", "", map[string]any{"author_name": "Review reader", "author_email": "review@example.com", "body": "A thoughtful test contribution."}, 201)
	created, err := schema.NewService(db).CreateSpace(ctx, userID, schema.CreateSpaceInput{Name: "A New Publication", Slug: "appearance-new-blog", Template: "blog"})
	if err != nil {
		t.Fatal(err)
	}
	if created.Site.SiteName != "A New Publication" {
		t.Fatal("starter replaced publication name")
	}
	blank := string(request("GET", "/appearance-new-blog/", "", nil, 200))
	if !strings.Contains(blank, "No posts yet") || strings.Contains(blank, "Tell your readers") {
		t.Fatal("new blog leaks starter instructions")
	}

	// Preview navigation retains draft branding on articles and archives.
	articlePreview := string(request("POST", root+"/appearance/preview", key.Token, map[string]any{"site": draft, "path": "/johns-kitchen/en/blog/appearance-published"}, 200))
	if !strings.Contains(articlePreview, "Appearance published article") || !strings.Contains(articlePreview, "dhi:preview:navigate") {
		t.Fatal("article preview navigation missing")
	}
	request("POST", root+"/appearance/preview", key.Token, map[string]any{"site": draft, "path": "https://example.com/"}, 400)
	samplePreview := string(request("POST", root+"/appearance/preview", key.Token, map[string]any{"site": draft, "sample_content": true, "path": "/blog/sample-formatting-guide"}, 200))
	if !strings.Contains(samplePreview, "data-list-style=\"checklist\"") || !strings.Contains(samplePreview, "<pre") || !strings.Contains(samplePreview, "<table") {
		t.Fatal("sample formatting preview incomplete")
	}
	request("POST", root+"/blog/samples", readonly.Token, map[string]any{"status": "published"}, 403)
	request("POST", root+"/blog/samples", scoped.Token, map[string]any{"status": "draft"}, 403)
	var sampleResult struct {
		Result struct {
			Added    int `json:"added"`
			Existing int `json:"existing"`
			Posts    int `json:"posts"`
		} `json:"result"`
	}
	sampleRoot := "/api/v1/spaces/appearance-new-blog"
	// An API key belongs to one space; use a new key for the new publication.
	newOwner, err := service.ResolveRoleDefinition(ctx, created.ID, "owner")
	if err != nil {
		t.Fatal(err)
	}
	newKey, err := service.CreateAPIKey(ctx, created.ID, userID, newOwner, permissions.CreateAPIKeyInput{Name: "Sample manager", Role: "owner"})
	if err != nil {
		t.Fatal(err)
	}
	_ = json.Unmarshal(request("POST", sampleRoot+"/blog/samples", newKey.Token, map[string]any{"status": "draft"}, 200), &sampleResult)
	if sampleResult.Result.Added != 10 || sampleResult.Result.Posts != 5 {
		t.Fatalf("unexpected samples: %#v", sampleResult)
	}
	live = string(request("GET", "/appearance-new-blog/", "", nil, 200))
	if strings.Contains(live, "A place for new ideas") {
		t.Fatal("sample drafts leaked")
	}
	_ = json.Unmarshal(request("POST", sampleRoot+"/blog/samples", newKey.Token, map[string]any{"status": "published"}, 200), &sampleResult)
	if sampleResult.Result.Added != 0 || sampleResult.Result.Existing != 10 {
		t.Fatalf("sample import not idempotent: %#v", sampleResult)
	}
	live = string(request("GET", "/appearance-new-blog/", "", nil, 200))
	if strings.Contains(live, "A place for new ideas") {
		t.Fatal("rerunning samples republished drafts")
	}

	var sampleAssetCount int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM assets WHERE space_id=$1`, created.ID).Scan(&sampleAssetCount); err != nil {
		t.Fatal(err)
	}
	if sampleAssetCount != 3 {
		t.Fatalf("sample assets duplicated: %d", sampleAssetCount)
	}
	if _, err := db.ExecContext(ctx, `UPDATE entries SET data=jsonb_set(data,'{title}','"Edited sample"'::jsonb) WHERE space_id=$1 AND slug='sample-formatting-guide'`, created.ID); err != nil {
		t.Fatal(err)
	}
	request("POST", sampleRoot+"/blog/samples", newKey.Token, map[string]any{"status": "draft"}, 200)
	var edited string
	if err := db.QueryRowContext(ctx, `SELECT data->>'title' FROM entries WHERE space_id=$1 AND slug='sample-formatting-guide'`, created.ID).Scan(&edited); err != nil {
		t.Fatal(err)
	}
	if edited != "Edited sample" {
		t.Fatal("sample import overwrote an edit")
	}
	publicSamples, err := schema.NewService(db).CreateSpace(ctx, userID, schema.CreateSpaceInput{Name: "Published examples", Slug: "appearance-public-samples", Template: "blog"})
	if err != nil {
		t.Fatal(err)
	}
	publicRole, err := service.ResolveRoleDefinition(ctx, publicSamples.ID, "owner")
	if err != nil {
		t.Fatal(err)
	}
	publicKey, err := service.CreateAPIKey(ctx, publicSamples.ID, userID, publicRole, permissions.CreateAPIKeyInput{Name: "Public sample manager", Role: "owner"})
	if err != nil {
		t.Fatal(err)
	}
	request("POST", "/api/v1/spaces/appearance-public-samples/blog/samples", publicKey.Token, map[string]any{"status": "published"}, 200)
	publishedGuide := string(request("GET", "/appearance-public-samples/blog/sample-formatting-guide", "", nil, 200))
	if !strings.Contains(publishedGuide, "data-list-style=\"checklist\"") || !strings.Contains(publishedGuide, "/uploads/appearance-public-samples/") {
		t.Fatal("published samples do not render canonical documents and local images")
	}

	blankSpace, err := schema.NewService(db).CreateSpace(ctx, userID, schema.CreateSpaceInput{Name: "Blank sample trial", Slug: "appearance-blank-samples"})
	if err != nil {
		t.Fatal(err)
	}
	blankRole, err := service.ResolveRoleDefinition(ctx, blankSpace.ID, "owner")
	if err != nil {
		t.Fatal(err)
	}
	blankKey, err := service.CreateAPIKey(ctx, blankSpace.ID, userID, blankRole, permissions.CreateAPIKeyInput{Name: "Blank sample manager", Role: "owner"})
	if err != nil {
		t.Fatal(err)
	}
	_ = json.Unmarshal(request("POST", "/api/v1/spaces/appearance-blank-samples/blog/samples", blankKey.Token, map[string]any{}, 200), &sampleResult)
	if sampleResult.Result.Added != 10 {
		t.Fatal("samples cannot initialize a blank publication")
	}
	live = string(request("GET", "/appearance-blank-samples/", "", nil, 200))
	if strings.Contains(live, "A place for new ideas") {
		t.Fatal("default sample status is not draft")
	}

	request("PATCH", root+"/site", key.Token, map[string]any{"site": map[string]any{"theme": map[string]any{"key": "reader", "settings_version": 1, "settings": map[string]any{"old_width": "wide"}}}}, 200)
	request("PATCH", root+"/site", key.Token, map[string]any{"site": map[string]any{"theme": map[string]any{"key": "default", "settings": map[string]any{"layout": "journal"}}}}, 200)
	var restored struct {
		Space schema.Space `json:"space"`
	}
	_ = json.Unmarshal(request("PATCH", root+"/site", key.Token, map[string]any{"site": map[string]any{"theme": map[string]any{"key": "reader"}}}, 200), &restored)
	if restored.Space.Site.Theme.Settings["reading_width"] != "wide" || restored.Space.Site.Publication["comments_title"] != "Reader notes" {
		t.Fatal("switching lost theme or publication settings")
	}
	customPreview := string(request("POST", root+"/appearance/preview", key.Token, map[string]any{"site": restored.Space.Site, "path": "/"}, 200))
	if strings.Count(customPreview, "data-dhi-preview-bridge") != 1 {
		t.Fatal("custom theme preview has no CMS-owned navigation bridge")
	}

	if !strings.Contains(string(request("GET", "/johns-kitchen/en/", "", nil, 200)), "wide") {
		t.Fatal("custom theme template did not render")
	}

}
