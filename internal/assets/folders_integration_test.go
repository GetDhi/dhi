package assets_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"dhi/internal/assets"
	"dhi/internal/config"
	"dhi/internal/database"
	"dhi/internal/seed"
)

// DHI_TEST_DATABASE_URL must name a disposable local PostgreSQL database. Each
// run uses its own schema and upload directory and drops both when finished.
func TestFolderLifecycleIntegration(t *testing.T) {
	raw := os.Getenv("DHI_TEST_DATABASE_URL")
	if raw == "" {
		t.Skip("set DHI_TEST_DATABASE_URL to run PostgreSQL folder integration coverage")
	}
	ctx := context.Background()
	admin, err := sql.Open("pgx", raw)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	schema := fmt.Sprintf("media_it_%d", time.Now().UnixNano())
	if _, err = admin.ExecContext(ctx, `CREATE SCHEMA `+schema); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := admin.ExecContext(ctx, `DROP SCHEMA `+schema+` CASCADE`); err != nil {
			t.Error(err)
		}
	}()
	parsed, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	q := parsed.Query()
	q.Set("search_path", schema)
	parsed.RawQuery = q.Encode()
	db, err := sql.Open("pgx", parsed.String())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = database.RunMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	directory := t.TempDir()
	if err = seed.NewService(db, directory).SeedDemo(ctx); err != nil {
		t.Fatal(err)
	}
	var userID string
	if err = db.QueryRowContext(ctx, `SELECT id FROM users WHERE email='john@example.com'`).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	svc := assets.NewService(db, config.AssetsConfig{LocalDir: directory, MaxUploadSize: 1024})
	create := func(name, parent string) assets.Folder {
		t.Helper()
		f, err := svc.CreateFolder(ctx, userID, "johns-kitchen", assets.FolderInput{Name: name, ParentPath: parent})
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	parent := create("Recipes", "")
	child := create("Été 2026", parent.Path)
	archive := create("Archive", "")
	listed, err := svc.ListFolders(ctx, userID, "johns-kitchen")
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 3 {
		t.Fatalf("empty folders did not persist: %v", listed)
	}
	if _, err = svc.CreateFolder(ctx, userID, "johns-kitchen", assets.FolderInput{Name: "Recipes"}); !errors.Is(err, assets.ErrConflict) {
		t.Fatalf("expected duplicate conflict: %v", err)
	}
	file, err := svc.Upload(ctx, userID, "johns-kitchen", strings.NewReader("test content"), "original.txt", child.Path, "")
	if err != nil {
		t.Fatal(err)
	}
	originalURL := file.URL
	alt := "Keep this alt text"
	if _, err = svc.Update(ctx, userID, "johns-kitchen", file.ID, assets.UpdateAssetInput{AltText: &alt}); err != nil {
		t.Fatal(err)
	}
	name := "renamed.txt"
	file, err = svc.Update(ctx, userID, "johns-kitchen", file.ID, assets.UpdateAssetInput{OriginalName: &name})
	if err != nil {
		t.Fatal(err)
	}
	if file.AltText != alt || file.FolderPath != child.Path {
		t.Fatalf("partial metadata update erased fields: %+v", file)
	}
	parent, err = svc.UpdateFolder(ctx, userID, "johns-kitchen", parent.ID, assets.FolderInput{Name: "Renamed", ParentPath: archive.Path})
	if err != nil {
		t.Fatal(err)
	}
	listed, err = svc.ListFolders(ctx, userID, "johns-kitchen")
	if err != nil {
		t.Fatal(err)
	}
	foundChild := false
	for _, f := range listed {
		if f.ID == child.ID {
			foundChild = true
			if f.Path != parent.Path+"/Été 2026" {
				t.Fatalf("child path not moved: %+v", f)
			}
			child = f
		}
	}
	if !foundChild {
		t.Fatal("child folder lost its identity")
	}
	file, err = svc.Get(ctx, userID, "johns-kitchen", file.ID)
	if err != nil {
		t.Fatal(err)
	}
	if file.FolderPath != child.Path || file.URL != originalURL {
		t.Fatalf("nested rename changed URL or lost file: %+v", file)
	}
	if _, err = svc.UpdateFolder(ctx, userID, "johns-kitchen", parent.ID, assets.FolderInput{Name: "Cycle", ParentPath: child.Path}); err == nil {
		t.Fatal("allowed moving a folder into its descendant")
	}
	if err = svc.DeleteFolder(ctx, userID, "johns-kitchen", parent.ID); !errors.Is(err, assets.ErrConflict) {
		t.Fatalf("allowed deleting a populated folder: %v", err)
	}
	if err = svc.MoveAssets(ctx, userID, "johns-kitchen", []string{file.ID, "missing-id"}, ""); !errors.Is(err, assets.ErrNotFound) {
		t.Fatalf("expected batch move to reject unknown asset: %v", err)
	}
	unchanged, err := svc.Get(ctx, userID, "johns-kitchen", file.ID)
	if err != nil {
		t.Fatal(err)
	}
	if unchanged.FolderPath != child.Path {
		t.Fatal("failed batch move committed a partial result")
	}
	if err = svc.MoveAssets(ctx, userID, "johns-kitchen", []string{file.ID}, ""); err != nil {
		t.Fatal(err)
	}
	file, err = svc.Get(ctx, userID, "johns-kitchen", file.ID)
	if err != nil {
		t.Fatal(err)
	}
	if file.AltText != alt || file.OriginalName != name || file.URL != originalURL || file.FolderPath != "" {
		t.Fatalf("move changed unrelated metadata: %+v", file)
	}
	for _, f := range []assets.Folder{child, parent, archive} {
		if err = svc.DeleteFolder(ctx, userID, "johns-kitchen", f.ID); err != nil {
			t.Fatal(err)
		}
	}
	if err = svc.Delete(ctx, userID, "johns-kitchen", file.ID); err != nil {
		t.Fatal(err)
	}
}

func TestMediaFolderMigrationBackfill(t *testing.T) {
	raw := os.Getenv("DHI_TEST_DATABASE_URL")
	if raw == "" {
		t.Skip("set DHI_TEST_DATABASE_URL to test folder migration backfill")
	}
	db, err := sql.Open("pgx", raw)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	schema := fmt.Sprintf("media_migration_%d", time.Now().UnixNano())
	if _, err = tx.ExecContext(ctx, `CREATE SCHEMA `+schema+`; SET LOCAL search_path TO `+schema+`; CREATE TABLE spaces(id TEXT PRIMARY KEY); CREATE TABLE assets(id TEXT PRIMARY KEY,space_id TEXT,folder_path TEXT); INSERT INTO spaces VALUES('space_a'); INSERT INTO assets VALUES('a','space_a','Recipes/Photos'),('b','space_a','Recipes/Photos/2026'),('c','space_a',''),('d','space_a','Other');`); err != nil {
		t.Fatal(err)
	}
	migration, err := os.ReadFile("../database/migrations/056_media_folders.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = tx.ExecContext(ctx, string(migration)); err != nil {
		t.Fatal(err)
	}
	var count int
	if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM media_folders`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 4 {
		t.Fatalf("expected four distinct persisted folders, got %d", count)
	}
	for _, path := range []string{"Recipes", "Recipes/Photos", "Recipes/Photos/2026", "Other"} {
		var exists bool
		if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM media_folders WHERE space_id='space_a' AND path=$1)`, path).Scan(&exists); err != nil || !exists {
			t.Fatalf("missing existing path %q: %v", path, err)
		}
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO assets VALUES('e','space_a','New/Imported')`); err != nil {
		t.Fatal(err)
	}
	if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM media_folders WHERE path='New' OR path='New/Imported'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatal("asset imports did not register the parent folder tree")
	}
}
