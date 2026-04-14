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

func TestSummarizeDocumentStateNotices(t *testing.T) {
	now := time.Now().UTC()
	summary := summarizeDocumentStateNotices([]DocumentStateNotice{
		{
			Key:            "entry_1:body:shared",
			CollectionName: "posts",
			EntryID:        "entry_1",
			FieldName:      "body",
			Shared:         true,
			Version:        4,
			UpdatedAt:      now,
		},
		{
			Key:            "entry_2:body:fr",
			CollectionName: "posts",
			EntryID:        "entry_2",
			FieldName:      "body",
			Locale:         "fr",
			Version:        2,
			UpdatedAt:      now.Add(-time.Minute),
		},
		{
			Key:            "entry_3:hero:shared",
			CollectionName: "pages",
			EntryID:        "entry_3",
			FieldName:      "hero",
			Shared:         true,
			Version:        1,
			UpdatedAt:      now.Add(-2 * time.Minute),
		},
	}, 2)

	if summary.PersistedCount != 3 {
		t.Fatalf("expected 3 persisted states, got %d", summary.PersistedCount)
	}
	if len(summary.Recent) != 2 {
		t.Fatalf("expected 2 recent items, got %d", len(summary.Recent))
	}
	if len(summary.Collections) != 2 {
		t.Fatalf("expected 2 collection summaries, got %d", len(summary.Collections))
	}
	if summary.Collections[0].CollectionName != "posts" || summary.Collections[0].Count != 2 {
		t.Fatalf("unexpected leading collection summary: %+v", summary.Collections[0])
	}
}

func TestDocumentRealtimeHealth(t *testing.T) {
	now := time.Now().UTC()
	checkpoint := &DocumentRealtimeCheckpointState{
		SessionKey: "entry_1:body:shared",
		UpdatedAt:  now.Add(-time.Minute),
		LastSeq:    12,
	}

	status, _ := DocumentRealtimeHealth(true, nil, now)
	if status != "pending" {
		t.Fatalf("expected pending status without checkpoint, got %q", status)
	}

	status, _ = DocumentRealtimeHealth(false, nil, now)
	if status != "idle" {
		t.Fatalf("expected idle status without active session, got %q", status)
	}

	status, _ = DocumentRealtimeHealth(true, checkpoint, now)
	if status != "healthy" {
		t.Fatalf("expected healthy status for fresh checkpoint, got %q", status)
	}

	status, _ = DocumentRealtimeHealth(true, &DocumentRealtimeCheckpointState{
		SessionKey: "entry_1:body:shared",
		UpdatedAt:  now.Add(-5 * time.Minute),
	}, now)
	if status != "stale" {
		t.Fatalf("expected stale status for aging checkpoint, got %q", status)
	}

	status, _ = DocumentRealtimeHealth(true, &DocumentRealtimeCheckpointState{
		SessionKey: "entry_1:body:shared",
		UpdatedAt:  now.Add(-15 * time.Minute),
	}, now)
	if status != "degraded" {
		t.Fatalf("expected degraded status for very old checkpoint, got %q", status)
	}
}

func TestSummarizeDocumentRealtimeSessions(t *testing.T) {
	now := time.Now().UTC()
	summary := SummarizeDocumentRealtimeSessions([]DocumentSession{
		{
			Key:              "entry_1:body:shared",
			Collection:       "posts",
			EntryID:          "entry_1",
			FieldName:        "body",
			ParticipantCount: 2,
			LastSeen:         now,
		},
		{
			Key:              "entry_2:body:fr",
			Collection:       "posts",
			EntryID:          "entry_2",
			FieldName:        "body",
			Locale:           "fr",
			ParticipantCount: 1,
			LastSeen:         now.Add(-time.Minute),
		},
	}, []DocumentRealtimeCheckpointState{
		{
			SessionKey: "entry_1:body:shared",
			UpdatedAt:  now.Add(-30 * time.Second),
			LastSeq:    9,
		},
	}, now)

	if summary.ActiveCount != 2 {
		t.Fatalf("expected 2 active sessions, got %d", summary.ActiveCount)
	}
	if summary.HealthyCount != 1 {
		t.Fatalf("expected 1 healthy session, got %d", summary.HealthyCount)
	}
	if summary.PendingCount != 1 {
		t.Fatalf("expected 1 pending session, got %d", summary.PendingCount)
	}
	if len(summary.Sessions) != 2 {
		t.Fatalf("expected 2 session summaries, got %d", len(summary.Sessions))
	}
	if summary.Sessions[0].SessionKey != "entry_1:body:shared" {
		t.Fatalf("expected freshest session first, got %q", summary.Sessions[0].SessionKey)
	}
}

func TestPruneExpiredDocumentAwareness(t *testing.T) {
	now := time.Now().UTC()
	service := &Service{
		documentAwareness: map[string]map[uint64]documentAwarenessState{
			"entry_1:body:shared": {
				1: {
					ClientID:  1,
					Update:    []byte{1, 2, 3},
					UpdatedAt: now.Add(-2 * documentAwarenessTTL),
				},
				2: {
					ClientID:  2,
					Update:    []byte{4, 5, 6},
					UpdatedAt: now,
				},
			},
		},
		documentSubscribers: map[string]map[string]documentSubscriber{},
	}

	service.pruneExpiredDocumentAwareness(now)

	sessionAwareness := service.documentAwareness["entry_1:body:shared"]
	if len(sessionAwareness) != 1 {
		t.Fatalf("expected 1 remaining awareness state, got %d", len(sessionAwareness))
	}
	if _, ok := sessionAwareness[1]; ok {
		t.Fatal("expected expired awareness state to be removed")
	}
	if _, ok := sessionAwareness[2]; !ok {
		t.Fatal("expected fresh awareness state to remain")
	}
}
