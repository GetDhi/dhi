package communications

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"testing"
	"time"

	"dhi/internal/config"
	"dhi/internal/database"
)

func TestModerationPaginationAndBulkIntegration(t *testing.T) {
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
	schemaName := fmt.Sprintf("comment_moderation_%d", time.Now().UnixNano())
	if _, err = admin.ExecContext(ctx, "CREATE SCHEMA "+schemaName); err != nil {
		t.Fatal(err)
	}
	defer admin.ExecContext(ctx, "DROP SCHEMA "+schemaName+" CASCADE")
	parsed, _ := url.Parse(dsn)
	query := parsed.Query()
	query.Set("search_path", schemaName)
	parsed.RawQuery = query.Encode()
	db, err := database.Open(ctx, config.DatabaseConfig{URL: parsed.String(), MaxOpenConns: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.ExecContext(ctx, `CREATE TABLE spaces(id text PRIMARY KEY,slug text);
 CREATE TABLE collections(id text PRIMARY KEY,name text,label text);
 CREATE TABLE entries(id text PRIMARY KEY,collection_id text,slug text,data jsonb);
 CREATE TABLE comments(id text PRIMARY KEY,space_id text,entry_id text,parent_id text,author_user_id text,author_name text,author_email text,body text,status text,approved_at timestamptz,created_at timestamptz,updated_at timestamptz);
 INSERT INTO spaces VALUES('one','one'),('two','two');
 INSERT INTO collections VALUES('posts','posts','Posts');
 INSERT INTO entries VALUES('entry','posts','post-slug','{"title":"Entry title"}');
 INSERT INTO comments SELECT 'c'||lpad(i::text,2,'0'),'one','entry',CASE WHEN i=24 THEN 'c00' ELSE NULL END,NULL,CASE WHEN i=0 THEN 'Parent author' ELSE 'Author '||i END,'person@example.com',CASE WHEN i=24 THEN 'needle reply' ELSE 'Body '||i END,CASE WHEN i=0 THEN 'approved' ELSE 'pending' END,NULL,'2030-01-01'::timestamptz+i*interval '1 minute',NOW() FROM generate_series(0,24) AS i;
 INSERT INTO comments VALUES('foreign','two','entry',NULL,NULL,'Other','other@example.com','Other body','pending',NULL,NOW(),NOW());`)
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(db, nil, nil, nil)
	first, err := service.ListCommentsForModeration(ctx, "one", "all", "", 1, 5)
	if err != nil {
		t.Fatal(err)
	}
	if first.Total != 25 || first.Counts.Pending != 24 || len(first.Comments) != 5 || first.Comments[0].ID != "c24" {
		t.Fatalf("unexpected first page: %#v", first)
	}
	if first.Comments[0].ParentAuthorName != "Parent author" || first.Comments[0].ParentBody != "Body 0" {
		t.Fatalf("parent context missing: %#v", first.Comments[0])
	}
	second, err := service.ListCommentsForModeration(ctx, "one", "all", "", 2, 5)
	if err != nil {
		t.Fatal(err)
	}
	if second.Comments[0].ID != "c19" {
		t.Fatalf("page overlap/order: %#v", second.Comments)
	}
	filtered, err := service.ListCommentsForModeration(ctx, "one", "pending", "needle", 99, 5)
	if err != nil {
		t.Fatal(err)
	}
	if filtered.Page != 1 || filtered.Total != 1 || filtered.Counts.All != 1 || filtered.Comments[0].ID != "c24" {
		t.Fatalf("search/status/clamping: %#v", filtered)
	}
	empty, err := service.ListCommentsForModeration(ctx, "one", "rejected", "", 99, 0)
	if err != nil {
		t.Fatal(err)
	}
	if empty.Total != 0 || empty.Page != 1 || empty.Limit != 20 || len(empty.Comments) != 0 {
		t.Fatalf("empty/default page: %#v", empty)
	}
	capped, err := service.ListCommentsForModeration(ctx, "one", "all", "Entry title", 1, 1000)
	if err != nil {
		t.Fatal(err)
	}
	if capped.Limit != 100 || capped.Total != 25 {
		t.Fatalf("limit/title search: %#v", capped)
	}
	if _, err = service.ListCommentsForModeration(ctx, "one", "invalid", "", 1, 20); err == nil {
		t.Fatal("invalid status accepted")
	}
	// Foreign and missing IDs must roll back every update in the batch.
	for _, id := range []string{"foreign", "missing"} {
		if _, err = service.BulkModerateComments(ctx, "one", []string{"c01", id}, "approved"); err == nil {
			t.Fatal("invalid batch accepted")
		}
		var status string
		if err = db.QueryRowContext(ctx, "SELECT status FROM comments WHERE id='c01'").Scan(&status); err != nil || status != "pending" {
			t.Fatalf("batch partially committed: %s %v", status, err)
		}
	}
	updated, err := service.BulkModerateComments(ctx, "one", []string{"c01", "c02", "c01"}, "approved")
	if err != nil {
		t.Fatal(err)
	}
	if len(updated) != 2 || updated[0].ApprovedAt == nil {
		t.Fatalf("approval/deduplication failed: %#v", updated)
	}
	updated, err = service.BulkModerateComments(ctx, "one", []string{"c01", "c02"}, "rejected")
	if err != nil {
		t.Fatal(err)
	}
	if len(updated) != 2 || updated[0].ApprovedAt != nil {
		t.Fatalf("rejection failed: %#v", updated)
	}
	for _, ids := range [][]string{nil, {""}, make([]string, 101)} {
		if _, err = service.BulkModerateComments(ctx, "one", ids, "approved"); err == nil {
			t.Fatal("invalid ID count accepted")
		}
	}
	if _, err = service.BulkModerateComments(ctx, "one", []string{"c01"}, "pending"); err == nil {
		t.Fatal("invalid moderation status accepted")
	}
	final, err := service.ListCommentsForModeration(ctx, "one", "pending", "", 1, 20)
	if err != nil {
		t.Fatal(err)
	}
	if final.Total != 22 || final.Counts.Approved != 1 || final.Counts.Rejected != 2 {
		t.Fatalf("post-moderation counts: %#v", final)
	}
}
