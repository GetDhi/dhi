package communications

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"os"
	"testing"
	"time"

	"dhi/internal/config"
	"dhi/internal/database"
	"dhi/internal/mail"
)

func TestSubscriberImportIntegration(t *testing.T) {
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
	schemaName := fmt.Sprintf("subscriber_import_%d", time.Now().UnixNano())
	if _, err = admin.ExecContext(ctx, "CREATE SCHEMA "+schemaName); err != nil {
		t.Fatal(err)
	}
	defer admin.ExecContext(ctx, "DROP SCHEMA "+schemaName+" CASCADE")
	parsed, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	query := parsed.Query()
	query.Set("search_path", schemaName)
	parsed.RawQuery = query.Encode()
	db, err := database.Open(ctx, config.DatabaseConfig{URL: parsed.String(), MaxOpenConns: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.ExecContext(ctx, `CREATE TABLE spaces(id text PRIMARY KEY,slug text,site_settings jsonb DEFAULT '{}',organization_id text DEFAULT 'org',name text DEFAULT 'Site',description text DEFAULT '',created_at timestamptz DEFAULT NOW(),updated_at timestamptz DEFAULT NOW());
 CREATE TABLE subscribers(id text PRIMARY KEY,space_id text,email text,name text,status text,unsubscribe_token text UNIQUE,metadata jsonb,subscribed_at timestamptz,unsubscribed_at timestamptz,created_at timestamptz,updated_at timestamptz, UNIQUE(space_id,email));
 INSERT INTO spaces(id,slug) VALUES('one','newsletter-subscriber-import'),('two','two');`)
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(db, nil, nil, nil)
	original, err := service.Subscribe(ctx, "newsletter-subscriber-import", CreateSubscriberInput{Email: "one@example.com", Name: "One", Meta: map[string]any{"source": "signup"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = service.Unsubscribe(ctx, original.UnsubscribeToken); err != nil {
		t.Fatal(err)
	}
	result, err := service.ImportSubscribers(ctx, "newsletter-subscriber-import", ImportSubscribersInput{CSV: "email,name,status\none@example.com,Renamed,unsubscribed\ntwo@example.com,Two,active\ntwo@example.com,Duplicate,active\ninvalid,Invalid,active\n"})
	if err != nil {
		t.Fatal(err)
	}
	if result.TotalRows != 4 || result.Updated != 1 || result.Imported != 1 || result.Skipped != 2 || len(result.Errors) != 2 {
		t.Fatalf("unexpected result: %#v", result)
	}
	subscribers, err := service.ListSubscribers(ctx, "newsletter-subscriber-import")
	if err != nil {
		t.Fatal(err)
	}
	if len(subscribers) != 2 {
		t.Fatalf("subscribers: %#v", subscribers)
	}
	for _, subscriber := range subscribers {
		if subscriber.Email != "one@example.com" {
			continue
		}
		if subscriber.Name != "Renamed" || subscriber.Status != "unsubscribed" || subscriber.UnsubscribedAt == nil || subscriber.Metadata["source"] != "signup" || subscriber.UnsubscribeToken != original.UnsubscribeToken || !subscriber.SubscribedAt.Equal(original.SubscribedAt) {
			t.Fatalf("existing subscriber not preserved correctly: %#v", subscriber)
		}
	}
	result, err = service.ImportSubscribers(ctx, "newsletter-subscriber-import", ImportSubscribersInput{CSV: "email,name,status\none@example.com,One,active\n"})
	if err != nil || result.Reactivated != 1 {
		t.Fatalf("reactivation: %#v, %v", result, err)
	}
	// An unsubscribe link issued before either import must still work.
	unsubscribed, err := service.Unsubscribe(ctx, original.UnsubscribeToken)
	if err != nil || unsubscribed.Status != "unsubscribed" {
		t.Fatalf("old unsubscribe link: %#v, %v", unsubscribed, err)
	}
	other, err := service.ListSubscribers(ctx, "two")
	if err != nil || len(other) != 0 {
		t.Fatalf("cross-space leak: %#v, %v", other, err)
	}
	// Delivery failure must not count a successfully saved subscriber as skipped.
	service.mail = mail.NewService(config.EmailConfig{Enabled: true, SMTPHost: "127.0.0.1", SMTPPort: 0, FromEmail: "sender@example.com"}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	result, err = service.ImportSubscribers(ctx, "newsletter-subscriber-import", ImportSubscribersInput{CSV: "email,name,status\ntwo@example.com,Two,active\n", SendWelcome: true})
	if err != nil || result.Updated != 1 || result.Skipped != 0 || result.WelcomeFailed != 1 || len(result.Errors) != 1 {
		t.Fatalf("welcome failure: %#v, %v", result, err)
	}
}
