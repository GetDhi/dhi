package collaboration

import (
	"context"
	"testing"
	"time"
)

func TestListPresenceIncludesDocumentSessionMetadata(t *testing.T) {
	service := &Service{
		presence: map[string]map[string]*presenceSession{
			"space_1": {
				"conn_1": {
					UserID:          "user_1",
					Name:            "Ada Lovelace",
					Email:           "ada@example.com",
					Status:          "editing",
					Workspace:       "review",
					ActivityKind:    "review_thread",
					Location:        "/content/posts/entry_1",
					LocationLabel:   "Editing: Launch post",
					Collection:      "posts",
					EntryID:         "entry_1",
					FieldName:       "body",
					Locale:          "fr",
					DocumentSession: "entry_1:body:fr",
					ThreadID:        "thread_1",
					LastSeen:        time.Now().UTC(),
				},
			},
		},
	}

	users, err := service.listPresence(context.Background(), "space_1", Settings{
		RealtimeEnabled: true,
		PresenceEnabled: true,
		IdleTimeoutSecs: 60,
	}, nil)
	if err != nil {
		t.Fatalf("list presence: %v", err)
	}
	if len(users) != 1 {
		t.Fatalf("expected 1 presence user, got %d", len(users))
	}
	if users[0].FieldName != "body" {
		t.Fatalf("expected field_name body, got %q", users[0].FieldName)
	}
	if users[0].Locale != "fr" {
		t.Fatalf("expected locale fr, got %q", users[0].Locale)
	}
	if users[0].DocumentSession != "entry_1:body:fr" {
		t.Fatalf("expected document session metadata to round-trip, got %q", users[0].DocumentSession)
	}
	if users[0].Workspace != "review" {
		t.Fatalf("expected workspace review, got %q", users[0].Workspace)
	}
	if users[0].ActivityKind != "review_thread" {
		t.Fatalf("expected activity kind review_thread, got %q", users[0].ActivityKind)
	}
	if users[0].ThreadID != "thread_1" {
		t.Fatalf("expected thread id thread_1, got %q", users[0].ThreadID)
	}
}
