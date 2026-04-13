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

func TestBuildDocumentSessionsAggregatesPresenceUsers(t *testing.T) {
	now := time.Now().UTC()
	sessions := buildDocumentSessions([]PresenceUser{
		{
			ID:              "user_1",
			Name:            "Ada Lovelace",
			Status:          "editing",
			Collection:      "posts",
			EntryID:         "entry_1",
			LocationLabel:   "Editing: Launch post",
			FieldName:       "body",
			Locale:          "fr",
			DocumentSession: "entry_1:body:fr",
			Workspace:       "review",
			ActivityKind:    "review_thread",
			LastSeen:        now.Add(-time.Minute),
		},
		{
			ID:              "user_2",
			Name:            "Grace Hopper",
			Status:          "editing",
			Collection:      "posts",
			EntryID:         "entry_1",
			LocationLabel:   "Editing: Launch post",
			FieldName:       "body",
			Locale:          "fr",
			DocumentSession: "entry_1:body:fr",
			Workspace:       "collaborate",
			ActivityKind:    "write_field",
			LastSeen:        now,
		},
	})
	if len(sessions) != 1 {
		t.Fatalf("expected 1 document session, got %d", len(sessions))
	}
	if sessions[0].ParticipantCount != 2 {
		t.Fatalf("expected participant count 2, got %d", sessions[0].ParticipantCount)
	}
	if !sessions[0].Shared {
		t.Fatalf("expected shared session to be true")
	}
	if sessions[0].FieldName != "body" {
		t.Fatalf("expected field body, got %q", sessions[0].FieldName)
	}
	if sessions[0].Locale != "fr" {
		t.Fatalf("expected locale fr, got %q", sessions[0].Locale)
	}
	if len(sessions[0].Users) != 2 {
		t.Fatalf("expected 2 session users, got %d", len(sessions[0].Users))
	}
}

func TestFilterEnvelopeForSubscriberDocumentSessionUpdate(t *testing.T) {
	service := &Service{}
	sub := subscriber{
		allowedCollections: map[string]struct{}{
			"posts": {},
		},
	}

	filtered, ok := service.filterEnvelopeForSubscriber("space_1", sub, EventEnvelope{
		Type: "document.session.updated",
		Payload: map[string]any{
			"state": DocumentStateNotice{
				CollectionName: "posts",
				EntryID:        "entry_1",
				FieldName:      "body",
				Version:        2,
			},
		},
	})
	if !ok {
		t.Fatal("expected document session update to be visible for allowed collection")
	}
	if filtered.Type != "document.session.updated" {
		t.Fatalf("unexpected filtered type %q", filtered.Type)
	}

	if _, ok := service.filterEnvelopeForSubscriber("space_1", sub, EventEnvelope{
		Type: "document.session.updated",
		Payload: map[string]any{
			"state": DocumentStateNotice{
				CollectionName: "pages",
				EntryID:        "entry_2",
				FieldName:      "body",
				Version:        1,
			},
		},
	}); ok {
		t.Fatal("expected document session update to be hidden for disallowed collection")
	}
}
