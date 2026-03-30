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
	got := stripHTML("<p>Hello<br>world</p>")
	if got != "Hello world" {
		t.Fatalf("unexpected text: %q", got)
	}
}
