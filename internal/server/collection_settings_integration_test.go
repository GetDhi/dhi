package server

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
	"time"

	"dhi/internal/config"
	"dhi/internal/content"
	"dhi/internal/database"
	"dhi/internal/permissions"
	"dhi/internal/seed"
)

// Exercise the real routes with isolated data so scoped keys cannot alter other collections.
func TestCollectionSettingsScopedMutationsIntegration(t *testing.T) {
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
	namespace := fmt.Sprintf("collection_settings_%d", time.Now().UnixNano())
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
	cfg.App.SecretKey = "collection-settings-test-secret"
	cfg.Assets.LocalDir = t.TempDir()
	cfg.Extensions.LocalDir = t.TempDir()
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
	key, err := service.CreateAPIKey(ctx, spaceID, userID, owner, permissions.CreateAPIKeyInput{Name: "Scoped collection manager", Role: "owner", AllowedCollections: []string{"links"}})
	if err != nil {
		t.Fatal(err)
	}
	readOnly, err := service.CreateAPIKey(ctx, spaceID, userID, owner, permissions.CreateAPIKeyInput{Name: "Read only", Role: "owner", ReadOnly: true, AllowedCollections: []string{"links"}})
	if err != nil {
		t.Fatal(err)
	}
	handler, err := NewRouter(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), db)
	if err != nil {
		t.Fatal(err)
	}
	request := func(method, collection, token string, payload any, expected int) []byte {
		t.Helper()
		body, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(method, "/api/v1/spaces/johns-kitchen/collections/"+collection, bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != expected {
			t.Fatalf("%s %s: got %d, want %d: %s", method, collection, rec.Code, expected, rec.Body.String())
		}
		return rec.Body.Bytes()
	}
	var loaded struct {
		Collection struct {
			Label    string `json:"label"`
			Schema   any    `json:"schema"`
			Settings any    `json:"settings"`
		} `json:"collection"`
	}
	if err := json.Unmarshal(request("GET", "links", key.Token, nil, 200), &loaded); err != nil {
		t.Fatal(err)
	}
	payload := map[string]any{"label": "Updated links", "schema": loaded.Collection.Schema, "settings": loaded.Collection.Settings}
	for _, method := range []string{"GET", "PUT", "DELETE"} {
		request(method, "pages", key.Token, payload, 403)
	}
	for _, method := range []string{"PUT", "DELETE"} {
		request(method, "links", readOnly.Token, payload, 403)
	}
	request("PUT", "links", key.Token, payload, 200)
	var saved struct {
		Collection struct {
			Label string `json:"label"`
		} `json:"collection"`
	}
	if err := json.Unmarshal(request("GET", "links", key.Token, nil, 200), &saved); err != nil {
		t.Fatal(err)
	}
	if saved.Collection.Label != "Updated links" {
		t.Fatalf("label was not persisted: %s", saved.Collection.Label)
	}
	// The Unique flag survives schema normalization and governs all entry mutations.
	definition := loaded.Collection.Schema.(map[string]any)
	definition["fields"] = append(definition["fields"].([]any), map[string]any{"name": "unique_code", "label": "Unique code", "type": "text", "unique": true})
	payload["schema"] = definition
	request("PUT", "links", key.Token, payload, 200)
	contentRequest := func(method, suffix string, data any, expected int) []byte {
		t.Helper()
		body, _ := json.Marshal(data)
		req := httptest.NewRequest(method, "/api/v1/spaces/johns-kitchen/content/links"+suffix, bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+key.Token)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != expected {
			t.Fatalf("content %s %s: got %d want %d: %s", method, suffix, rec.Code, expected, rec.Body.String())
		}
		return rec.Body.Bytes()
	}
	entryData := map[string]any{"data": map[string]any{"title": "Unique test", "url": "https://example.test", "unique_code": "ONE"}}
	created := contentRequest("POST", "", entryData, 201)
	duplicate := contentRequest("POST", "", entryData, 409)
	var detail struct {
		Code  string `json:"code"`
		Field string `json:"field"`
	}
	if err := json.Unmarshal(duplicate, &detail); err != nil {
		t.Fatal(err)
	}
	if detail.Code != "unique_field" || detail.Field != "unique_code" {
		t.Fatalf("unexpected conflict: %s", duplicate)
	}
	var first struct {
		Entry struct {
			ID string `json:"id"`
		} `json:"entry"`
	}
	if err := json.Unmarshal(created, &first); err != nil {
		t.Fatal(err)
	}
	contentRequest("PATCH", "/"+first.Entry.ID, map[string]any{"data": map[string]any{"unique_code": "ONE"}}, 200)

	// Public submissions and revision restores must not bypass uniqueness.
	publicContent := content.NewService(db, nil, service)
	_, err = publicContent.CreatePublicEntry(ctx, userID, "johns-kitchen", "links", content.PutEntryInput{Data: map[string]any{"title": "Public", "url": "https://example.test", "unique_code": "ONE"}})
	if database.UniqueFieldViolation(err) == nil {
		t.Fatalf("public duplicate was accepted: %v", err)
	}
	contentRequest("PATCH", "/"+first.Entry.ID, map[string]any{"data": map[string]any{"unique_code": "TWO"}}, 200)
	entryData["data"].(map[string]any)["title"] = "Another unique test"
	secondBody := contentRequest("POST", "", entryData, 201)
	var second struct {
		Entry struct {
			ID string `json:"id"`
		} `json:"entry"`
	}
	if err := json.Unmarshal(secondBody, &second); err != nil {
		t.Fatal(err)
	}
	contentRequest("PATCH", "/"+second.Entry.ID, map[string]any{"data": map[string]any{"unique_code": "TWO"}}, 409)
	contentRequest("POST", "/"+first.Entry.ID+"/versions/1/restore", map[string]any{}, 409)
	var afterFailure struct {
		Entry struct {
			Data           map[string]any `json:"data"`
			CurrentVersion int            `json:"current_version"`
		} `json:"entry"`
	}
	if err := json.Unmarshal(contentRequest("GET", "/"+first.Entry.ID, nil, 200), &afterFailure); err != nil {
		t.Fatal(err)
	}
	if afterFailure.Entry.Data["unique_code"] != "TWO" || afterFailure.Entry.CurrentVersion != 3 {
		t.Fatalf("failed restore changed the entry: %#v", afterFailure)
	}
	contentRequest("DELETE", "/"+second.Entry.ID, nil, 200)
	contentRequest("POST", "/"+first.Entry.ID+"/versions/1/restore", map[string]any{}, 200)

}
