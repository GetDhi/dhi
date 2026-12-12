package forms

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"testing"
	"time"

	"dhi/internal/config"
	"dhi/internal/database"
	"dhi/internal/permissions"
)

func TestSubmissionPaginationIntegration(t *testing.T) {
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
	namespace := fmt.Sprintf("forms_pagination_%d", time.Now().UnixNano())
	if _, err = admin.ExecContext(ctx, "CREATE SCHEMA "+namespace); err != nil {
		t.Fatal(err)
	}
	defer admin.ExecContext(ctx, "DROP SCHEMA "+namespace+" CASCADE")
	parsed, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	q := parsed.Query()
	q.Set("search_path", namespace)
	parsed.RawQuery = q.Encode()
	db, err := database.Open(ctx, config.DatabaseConfig{URL: parsed.String(), MaxOpenConns: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.ExecContext(ctx, `CREATE TABLE collections(id text PRIMARY KEY,name text,label text,schema jsonb);
 CREATE TABLE entries(id text PRIMARY KEY,collection_id text,data jsonb,status text);
 CREATE TABLE form_submissions(entry_id text,space_id text,submitted_at timestamptz,submitted_ip text);
 INSERT INTO collections VALUES ('one','contact','Contact','{"fields":[{"name":"name","type":"text"},{"name":"private","type":"text","read_roles":["owner"]}]}'),('two','survey','Survey','{"fields":[]}'),('three','restricted','Restricted','{"fields":[]}');
 INSERT INTO entries SELECT 'ent_'||lpad(i::text,3,'0'),CASE WHEN i<=41 THEN 'one' WHEN i<=45 THEN 'two' ELSE 'three' END,'{"name":"Visitor","private":"Secret"}',CASE WHEN i%2=0 THEN 'reviewed' ELSE 'new' END FROM generate_series(1,47) i;
 INSERT INTO form_submissions SELECT id,'space','2026-12-12T12:00:00Z','127.0.0.1' FROM entries;
 INSERT INTO entries VALUES('other-space','one','{}','new');
 INSERT INTO form_submissions VALUES('other-space','other','2026-12-13T12:00:00Z','');`)
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(db, nil, nil, nil)
	role := permissions.RoleDefinition{Name: "reviewer", Capabilities: permissions.Capabilities{ReadAdmin: true}}
	query := func(status, form string, page, limit int) SubmissionPage {
		t.Helper()
		result, err := service.querySubmissionPage(ctx, "space", []string{"contact", "survey"}, role, status, form, page, limit)
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	seen := map[string]bool{}
	for page := 1; page <= 3; page++ {
		result := query("", "", page, 20)
		expected := 20
		if page == 3 {
			expected = 5
		}
		if result.Total != 45 || result.Page != page || result.Limit != 20 || len(result.Submissions) != expected {
			t.Fatalf("page %d: %#v", page, result)
		}
		for _, item := range result.Submissions {
			if seen[item.EntryID] {
				t.Fatal("overlapping pages")
			}
			seen[item.EntryID] = true
			if _, ok := item.Data["private"]; ok {
				t.Fatal("private field leaked")
			}
		}
	}
	result := query("new", "", 1, 20)
	if result.Total != 23 || len(result.Submissions) != 20 {
		t.Fatalf("status total: %#v", result)
	}
	result = query("new", "survey", 3, 20)
	if result.Total != 2 || result.Page != 1 || len(result.Submissions) != 2 {
		t.Fatalf("combined filters: %#v", result)
	}
	result = query("all", "restricted", 1, 20)
	if result.Total != 0 || len(result.Submissions) != 0 {
		t.Fatal("restricted collection counted")
	}
	result = query("", "", 999999999, 200)
	if result.Page != 1 || result.Limit != 100 || len(result.Submissions) != 45 {
		t.Fatalf("bounds: %#v", result)
	}
	result = query("", "", -1, 0)
	if result.Page != 1 || result.Limit != 20 {
		t.Fatalf("defaults: %#v", result)
	}
	if _, err = service.querySubmissionPage(ctx, "space", []string{"contact"}, role, "invalid", "", 1, 20); err == nil {
		t.Fatal("invalid status accepted")
	}
	if _, err = db.ExecContext(ctx, "DELETE FROM form_submissions WHERE entry_id IN ('ent_001','ent_002','ent_003','ent_004','ent_005')"); err != nil {
		t.Fatal(err)
	}
	result = query("", "", 3, 20)
	if result.Total != 40 || result.Page != 2 || len(result.Submissions) != 20 {
		t.Fatalf("empty last page not clamped: %#v", result)
	}
	if _, err = db.ExecContext(ctx, "DELETE FROM form_submissions WHERE space_id='space'"); err != nil {
		t.Fatal(err)
	}
	result = query("", "", 2, 20)
	if result.Total != 0 || result.Page != 1 || len(result.Submissions) != 0 {
		t.Fatalf("empty result: %#v", result)
	}
}
