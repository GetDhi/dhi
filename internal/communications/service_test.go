package communications

import (
	"testing"
	"time"
)

func TestNestComments(t *testing.T) {
	now := time.Now().UTC()
	comments := []Comment{
		{ID: "c1", Body: "root", CreatedAt: now},
		{ID: "c2", ParentID: "c1", Body: "reply", CreatedAt: now.Add(time.Second)},
	}

	nested := nestComments(comments)
	if len(nested) != 1 {
		t.Fatalf("expected 1 root comment, got %d", len(nested))
	}
	if len(nested[0].Replies) != 1 {
		t.Fatalf("expected 1 reply, got %d", len(nested[0].Replies))
	}
	if nested[0].Replies[0].Body != "reply" {
		t.Fatalf("unexpected reply body: %q", nested[0].Replies[0].Body)
	}
}

func TestStripHTML(t *testing.T) {
	for input, expected := range map[string]string{
		"<p>Hello<br>world</p>": "Hello world",
		`<h1 title="a > b">Hello &amp; welcome</h1><p>Message&nbsp;here</p>`:                    "Hello & welcome Message here",
		`<style>body {color:red}</style><script>alert(1)</script><p>Visible</p><!-- hidden -->`: "Visible",
	} {
		if got := stripHTML(input); got != expected {
			t.Fatalf("stripHTML(%q) = %q, want %q", input, got, expected)
		}
	}
}

func TestNestModerationComments(t *testing.T) {
	now := time.Now().UTC()
	comments := []ModerationComment{
		{Comment: Comment{ID: "c1", Body: "root", CreatedAt: now}},
		{Comment: Comment{ID: "c2", ParentID: "c1", Body: "reply", CreatedAt: now.Add(time.Second)}},
	}

	nested := nestModerationComments(comments)
	if len(nested) != 1 {
		t.Fatalf("expected 1 root comment, got %d", len(nested))
	}
	if len(nested[0].Replies) != 1 {
		t.Fatalf("expected 1 reply, got %d", len(nested[0].Replies))
	}
	if nested[0].Replies[0].Body != "reply" {
		t.Fatalf("unexpected reply body: %q", nested[0].Replies[0].Body)
	}
}

func TestNestCommentsIgnoresCycles(t *testing.T) {
	now := time.Now().UTC()
	comments := []Comment{
		{ID: "c1", ParentID: "c1", Body: "self-cycle", CreatedAt: now},
		{ID: "c2", ParentID: "missing", Body: "orphan", CreatedAt: now.Add(time.Second)},
	}

	nested := nestComments(comments)
	if len(nested) != 2 {
		t.Fatalf("expected 2 root comments, got %d", len(nested))
	}
	if nested[0].ID != "c1" || nested[1].ID != "c2" {
		t.Fatalf("unexpected root ordering or IDs: %#v", nested)
	}
}

func TestNestModerationCommentsIgnoresCycles(t *testing.T) {
	now := time.Now().UTC()
	comments := []ModerationComment{
		{Comment: Comment{ID: "c1", ParentID: "c1", Body: "self-cycle", CreatedAt: now}},
		{Comment: Comment{ID: "c2", ParentID: "missing", Body: "orphan", CreatedAt: now.Add(time.Second)}},
	}

	nested := nestModerationComments(comments)
	if len(nested) != 2 {
		t.Fatalf("expected 2 root comments, got %d", len(nested))
	}
	if nested[0].ID != "c2" || nested[1].ID != "c1" {
		t.Fatalf("unexpected moderation root ordering or IDs: %#v", nested)
	}
}

func TestExtractEntryTitle(t *testing.T) {
	got := extractEntryTitle("entry-slug", []byte(`{"title":"Hello world"}`))
	if got != "Hello world" {
		t.Fatalf("unexpected title: %q", got)
	}
	if got = extractEntryTitle("entry-slug", []byte(`{}`)); got != "entry-slug" {
		t.Fatalf("unexpected fallback title: %q", got)
	}
}

func TestParseSubscriberImportCSV(t *testing.T) {
	rows, err := parseSubscriberImportCSV("email,name,status\none@example.com,One,active\ntwo@example.com,Two,unsubscribed\n")
	if err != nil {
		t.Fatalf("parse csv: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(rows))
	}
	if rows[0].Email != "one@example.com" || rows[0].Status != "active" {
		t.Fatalf("unexpected first row: %#v", rows[0])
	}
	if rows[1].Status != "unsubscribed" {
		t.Fatalf("unexpected second row status: %#v", rows[1])
	}
}

func TestParseSubscriberImportCSVRequiresEmail(t *testing.T) {
	_, err := parseSubscriberImportCSV("name,status\nOne,active\n")
	if err == nil {
		t.Fatal("expected error for missing email column")
	}
}

func TestParseSubscriberImportCSVWithBOMAndQuotedFields(t *testing.T) {
	rows, err := parseSubscriberImportCSV("\uFEFF\"email\",name,status,subscribed_at\r\n\"one@example.com\",\"Reader, \"\"One\"\"\nSecond line\",unsubscribed,2026-12-12T08:00:00Z\r\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].Name != "Reader, \"One\"\nSecond line" || rows[0].Status != "unsubscribed" {
		t.Fatalf("unexpected rows: %#v", rows)
	}
}

func TestParseSubscriberImportCSVRejectsMissingRows(t *testing.T) {
	for _, csv := range []string{"email,name,status\n", "email\n\n"} {
		if _, err := parseSubscriberImportCSV(csv); err == nil {
			t.Fatal("expected error for CSV without subscriber rows")
		}
	}
}

func TestNormalizeImportedSubscriberStatus(t *testing.T) {
	cases := map[string]string{
		"":             "active",
		"subscribed":   "active",
		"active":       "active",
		"inactive":     "unsubscribed",
		"unsubscribed": "unsubscribed",
		"weird":        "",
	}
	for input, want := range cases {
		if got := normalizeImportedSubscriberStatus(input); got != want {
			t.Fatalf("status %q => %q, want %q", input, got, want)
		}
	}
}

func TestModerationCommentOrderingWithEqualTimestamps(t *testing.T) {
	now := time.Now().UTC()
	flat := []ModerationComment{
		{Comment: Comment{ID: "a", CreatedAt: now}},
		{Comment: Comment{ID: "b", CreatedAt: now}},
		{Comment: Comment{ID: "c", ParentID: "b", CreatedAt: now}},
		{Comment: Comment{ID: "d", ParentID: "b", CreatedAt: now}},
	}
	nested := nestModerationComments(flat)
	if len(nested) != 2 || nested[0].ID != "b" || len(nested[0].Replies) != 2 || nested[0].Replies[0].ID != "d" {
		t.Fatalf("unstable comment ordering: %#v", nested)
	}
}
