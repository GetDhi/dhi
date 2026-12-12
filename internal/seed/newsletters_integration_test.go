package seed

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"dhi/internal/communications"
	"dhi/internal/config"
	"dhi/internal/database"
)

func TestNewsletterSeedIntegration(t *testing.T) {
	dsn := os.Getenv("DHI_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set DHI_TEST_DATABASE_URL for isolated-schema PostgreSQL coverage")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	admin, err := database.Open(ctx, config.DatabaseConfig{URL: dsn, MaxOpenConns: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	schemaName := fmt.Sprintf("newsletter_seed_%d", time.Now().UnixNano())
	if _, err = admin.ExecContext(ctx, "CREATE SCHEMA "+schemaName); err != nil {
		t.Fatal(err)
	}
	defer admin.ExecContext(context.Background(), "DROP SCHEMA "+schemaName+" CASCADE")
	parsed, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	query := parsed.Query()
	query.Set("search_path", schemaName)
	parsed.RawQuery = query.Encode()
	db, err := database.Open(ctx, config.DatabaseConfig{URL: parsed.String(), MaxOpenConns: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.ExecContext(ctx, `CREATE TABLE users(id text PRIMARY KEY);
 CREATE TABLE spaces(id text PRIMARY KEY,slug text,created_by text REFERENCES users(id));
 CREATE TABLE collections(id text PRIMARY KEY,space_id text REFERENCES spaces(id),name text);
 CREATE TABLE entries(id text PRIMARY KEY,space_id text REFERENCES spaces(id),collection_id text REFERENCES collections(id),slug text,locale text);
 CREATE TABLE subscribers(id text PRIMARY KEY,space_id text REFERENCES spaces(id),email text);
 CREATE TABLE newsletter_issues(id text PRIMARY KEY,space_id text REFERENCES spaces(id),subject text,body_html text,body_text text,source_entry_id text REFERENCES entries(id),created_by text REFERENCES users(id),recipient_count integer,scheduled_at timestamptz,sent_at timestamptz,created_at timestamptz,updated_at timestamptz);
 CREATE TABLE newsletter_deliveries(id text PRIMARY KEY,issue_id text REFERENCES newsletter_issues(id),subscriber_id text REFERENCES subscribers(id),email text,status text,error text,sent_at timestamptz);
 INSERT INTO users VALUES('owner');
 INSERT INTO spaces VALUES('demo','johns-kitchen','owner');
 INSERT INTO collections VALUES('posts','demo','posts');
 INSERT INTO entries VALUES('post','demo','posts','weeknight-pasta','en');
 INSERT INTO subscribers VALUES('original-mina','demo','mina.reader@example.com'),('original-sam','demo','sam.weeknight@example.com');
 INSERT INTO newsletter_issues VALUES('custom','demo','Keep my newsletter','<p>Custom</p>','Custom',NULL,'owner',0,NULL,NOW(),NOW(),NOW());`)
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(db, t.TempDir())
	for i := 0; i < 2; i++ {
		if err = service.SeedNewsletters(ctx); err != nil {
			t.Fatal(err)
		}
	}
	issues, err := communications.NewService(db, nil, nil, nil).ListIssues(ctx, "johns-kitchen")
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 4 {
		t.Fatalf("reseed duplicated issues: %d", len(issues))
	}
	partial, examples := 0, 0
	for _, issue := range issues {
		if issue.ID == "custom" {
			if issue.Subject != "Keep my newsletter" {
				t.Fatal("custom issue overwritten")
			}
			continue
		}
		examples++
		if issue.SentAt == nil || issue.SentAt.After(time.Now()) || issue.ScheduledAt != nil || issue.RecipientCount != 2 || issue.Delivery.Total != 2 || issue.BodyHTML == "" || issue.BodyText == "" {
			t.Fatalf("incomplete seed issue: %#v", issue)
		}
		if issue.Delivery.Failed > 0 {
			partial++
			if issue.Delivery.Failed != 1 || issue.Delivery.Sent != 1 {
				t.Fatalf("unexpected failure summary: %#v", issue.Delivery)
			}
		} else if issue.Delivery.Sent != 2 {
			t.Fatalf("unexpected success summary: %#v", issue.Delivery)
		}
		if strings.Contains(issue.Subject, "pasta") && issue.SourceEntryID != "post" {
			t.Fatal("published source reference missing")
		}
		deliveries, err := communications.NewService(db, nil, nil, nil).ListIssueDeliveries(ctx, "johns-kitchen", issue.ID)
		if err != nil || len(deliveries) != 2 {
			t.Fatalf("delivery details: %#v %v", deliveries, err)
		}
		for _, delivery := range deliveries {
			if delivery.Status == "failed" && delivery.Error == "" {
				t.Fatal("failure has no explanation")
			}
		}
	}
	if examples != 3 || partial != 1 {
		t.Fatalf("examples=%d partial failures=%d", examples, partial)
	}
	var count int
	if err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM newsletter_deliveries WHERE subscriber_id NOT IN ('original-mina','original-sam')`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("subscriber links incorrect: %d %v", count, err)
	}
	if err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM newsletter_issues WHERE sent_at IS NULL AND scheduled_at IS NOT NULL`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("seed queued real delivery: %d %v", count, err)
	}
	// Missing prerequisites must roll back all fixture changes.
	if _, err = db.ExecContext(ctx, `UPDATE subscribers SET email='different@example.com' WHERE id='original-sam'`); err != nil {
		t.Fatal(err)
	}
	if err = service.SeedNewsletters(ctx); err == nil {
		t.Fatal("expected missing demo subscriber error")
	}
	if err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM newsletter_deliveries`).Scan(&count); err != nil || count != 6 {
		t.Fatalf("failed seed changed delivery records: %d %v", count, err)
	}
}
