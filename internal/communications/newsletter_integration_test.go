package communications

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/url"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"dhi/internal/config"
	"dhi/internal/database"
	"dhi/internal/mail"
)

func TestNewsletterDeliveryIntegration(t *testing.T) {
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
	schemaName := fmt.Sprintf("newsletter_delivery_%d", time.Now().UnixNano())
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
	// A send must work even when its transaction holds the only database connection.
	db, err := database.Open(ctx, config.DatabaseConfig{URL: parsed.String(), MaxOpenConns: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.ExecContext(ctx, `CREATE TABLE spaces(id text PRIMARY KEY,slug text,site_settings jsonb DEFAULT '{}',organization_id text DEFAULT 'org',name text DEFAULT 'Site',description text DEFAULT '',created_at timestamptz DEFAULT NOW(),updated_at timestamptz DEFAULT NOW());
 CREATE TABLE entries(id text PRIMARY KEY,space_id text);
 CREATE TABLE subscribers(id text PRIMARY KEY,space_id text,email text,name text,status text,unsubscribe_token text UNIQUE,metadata jsonb,subscribed_at timestamptz,unsubscribed_at timestamptz,created_at timestamptz,updated_at timestamptz,UNIQUE(space_id,email));
 CREATE TABLE newsletter_issues(id text PRIMARY KEY,space_id text,subject text,body_html text,body_text text,source_entry_id text,created_by text,recipient_count integer,scheduled_at timestamptz,sent_at timestamptz,created_at timestamptz,updated_at timestamptz);
 CREATE TABLE newsletter_deliveries(id text PRIMARY KEY,issue_id text,subscriber_id text,email text,status text,error text,sent_at timestamptz);
 INSERT INTO spaces(id,slug,site_settings) VALUES('one','one','{}'),('two','two','{}');
 INSERT INTO entries VALUES('own-entry','one'),('foreign-entry','two');`)
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(db, nil, nil, nil)
	for _, email := range []string{"ok@example.com", "broken@example.com", "unsubscribed@example.com"} {
		subscriber, err := service.Subscribe(ctx, "one", CreateSubscriberInput{Email: email})
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(email, "unsubscribed") {
			if _, err = service.Unsubscribe(ctx, subscriber.UnsubscribeToken); err != nil {
				t.Fatal(err)
			}
		}
	}
	if _, err = service.Subscribe(ctx, "two", CreateSubscriberInput{Email: "other@example.com"}); err != nil {
		t.Fatal(err)
	}
	port, accepted, rejectBroken := newsletterSMTPRecorder(t)
	service.mail = mail.NewService(config.EmailConfig{Enabled: true, SMTPHost: "127.0.0.1", SMTPPort: port, FromEmail: "sender@example.com"}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	sender := service.mail
	input := SendNewsletterInput{Subject: "Immediate", BodyHTML: "<h1>Hello &amp; welcome</h1><p>Message</p>", SourceEntryID: "own-entry"}
	issue, err := service.SendNewsletter(ctx, "user", "one", input)
	if err != nil {
		t.Fatal(err)
	}
	if issue.SentAt == nil || issue.RecipientCount != 2 || issue.Delivery.Sent != 2 || issue.Delivery.Failed != 0 || accepted.Load() != 2 {
		t.Fatalf("immediate send: %#v accepted=%d", issue, accepted.Load())
	}
	if strings.Contains(issue.BodyText, "<") || !strings.Contains(issue.BodyText, "Hello & welcome") {
		t.Fatalf("plain text fallback: %q", issue.BodyText)
	}
	deliveries, err := service.ListIssueDeliveries(ctx, "one", issue.ID)
	if err != nil || len(deliveries) != 2 {
		t.Fatalf("deliveries: %#v %v", deliveries, err)
	}
	for _, slug := range []string{"one", "two"} {
		id := issue.ID
		if slug == "one" {
			id = "missing"
		}
		if _, err = service.GetIssue(ctx, slug, id); !errors.Is(err, ErrNotFound) {
			t.Fatalf("missing/foreign detail: %v", err)
		}
	}
	input.SourceEntryID = "foreign-entry"
	if _, err = service.SendNewsletter(ctx, "user", "one", input); !errors.Is(err, ErrInvalid) {
		t.Fatalf("foreign source: %v", err)
	}
	input.SourceEntryID = ""
	input.ScheduledAt = time.Now().Add(-time.Hour).UTC().Format(time.RFC3339)
	if _, err = service.SendNewsletter(ctx, "user", "one", input); !errors.Is(err, ErrInvalid) {
		t.Fatalf("past schedule: %v", err)
	}
	input.ScheduledAt = time.Now().Add(time.Hour).UTC().Format(time.RFC3339)
	scheduled, err := service.SendNewsletter(ctx, "user", "one", input)
	if err != nil || scheduled.SentAt != nil || accepted.Load() != 2 {
		t.Fatalf("schedule dispatched early: %#v %v", scheduled, err)
	}
	if _, err = db.ExecContext(ctx, `UPDATE newsletter_issues SET scheduled_at=NOW()-interval '1 minute' WHERE id=$1`, scheduled.ID); err != nil {
		t.Fatal(err)
	}
	if count, err := service.RunDueScheduledIssues(ctx); err != nil || count != 1 {
		t.Fatalf("due worker: %d %v", count, err)
	}
	if count, err := service.RunDueScheduledIssues(ctx); err != nil || count != 0 {
		t.Fatalf("repeated worker: %d %v", count, err)
	}
	if accepted.Load() != 4 {
		t.Fatalf("scheduled duplicates: %d", accepted.Load())
	}
	// Competing dispatchers must lock the issue before checking whether it was sent.
	concurrent, err := service.SendNewsletter(ctx, "user", "one", input)
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(4)
	var workers sync.WaitGroup
	failures := make(chan error, 2)
	for i := 0; i < 2; i++ {
		workers.Add(1)
		go func() { defer workers.Done(); failures <- service.dispatchNewsletterIssue(ctx, "one", concurrent.ID) }()
	}
	workers.Wait()
	close(failures)
	for err := range failures {
		if err != nil {
			t.Fatal(err)
		}
	}
	deliveries, err = service.ListIssueDeliveries(ctx, "one", concurrent.ID)
	if err != nil || len(deliveries) != 2 || accepted.Load() != 6 {
		t.Fatalf("concurrent duplicate send: %d records, %d accepted, %v", len(deliveries), accepted.Load(), err)
	}
	input.ScheduledAt = ""
	rejectBroken.Store(true)
	partial, err := service.SendNewsletter(ctx, "user", "one", input)
	if err != nil || partial.Delivery.Sent != 1 || partial.Delivery.Failed != 1 || partial.RecipientCount != 2 {
		t.Fatalf("partial failure: %#v %v", partial, err)
	}
	service.mail = nil
	unavailable, err := service.SendNewsletter(ctx, "user", "one", input)
	if err != nil || unavailable.Delivery.Sent != 0 || unavailable.Delivery.Failed != 2 {
		t.Fatalf("missing mail service marked sent: %#v %v", unavailable, err)
	}
	// A failed settings query aborts the transaction; no SMTP send may follow it.
	service.mail = sender
	before := accepted.Load()
	if _, err = db.ExecContext(ctx, "ALTER TABLE spaces RENAME COLUMN site_settings TO missing_settings"); err != nil {
		t.Fatal(err)
	}
	if _, err = service.SendNewsletter(ctx, "user", "one", input); err == nil || accepted.Load() != before {
		t.Fatalf("sent mail after settings lookup failed: accepted=%d before=%d err=%v", accepted.Load(), before, err)
	}
}

func newsletterSMTPRecorder(t *testing.T) (int, *atomic.Int32, *atomic.Bool) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	accepted := new(atomic.Int32)
	rejectBroken := new(atomic.Bool)
	go func() {
		for {
			connection, err := listener.Accept()
			if err != nil {
				return
			}
			go func() {
				defer connection.Close()
				connection.SetDeadline(time.Now().Add(5 * time.Second))
				reader := bufio.NewReader(connection)
				fmt.Fprint(connection, "220 localhost test SMTP\r\n")
				for {
					line, err := reader.ReadString('\n')
					if err != nil {
						return
					}
					command := strings.ToUpper(strings.TrimSpace(line))
					switch {
					case strings.HasPrefix(command, "EHLO"), strings.HasPrefix(command, "HELO"):
						fmt.Fprint(connection, "250 localhost\r\n")
					case strings.HasPrefix(command, "MAIL FROM"), strings.HasPrefix(command, "RSET"):
						fmt.Fprint(connection, "250 OK\r\n")
					case strings.HasPrefix(command, "RCPT TO"):
						if rejectBroken.Load() && strings.Contains(command, "BROKEN@EXAMPLE.COM") {
							fmt.Fprint(connection, "550 Recipient rejected\r\n")
						} else {
							fmt.Fprint(connection, "250 OK\r\n")
						}
					case command == "DATA":
						fmt.Fprint(connection, "354 Send message\r\n")
						for {
							line, err = reader.ReadString('\n')
							if err != nil {
								return
							}
							if line == ".\r\n" {
								break
							}
						}
						accepted.Add(1)
						fmt.Fprint(connection, "250 Accepted\r\n")
					case command == "QUIT":
						fmt.Fprint(connection, "221 Bye\r\n")
						return
					default:
						fmt.Fprint(connection, "500 Unsupported\r\n")
					}
				}
			}()
		}
	}()
	return listener.Addr().(*net.TCPAddr).Port, accepted, rejectBroken
}
