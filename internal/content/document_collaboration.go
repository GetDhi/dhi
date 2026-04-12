package content

import (
	"context"
	"sort"
	"strings"

	"dhi/internal/collaboration"
	"dhi/internal/schema"
)

func documentCollabSupportedModes() []string {
	return []string{"write", "source", "review", "compare"}
}

func documentCollabSessionKey(entry Entry, field schema.FieldDefinition) string {
	locale := ""
	if field.Localized {
		locale = strings.TrimSpace(entry.Locale)
	}
	if locale == "" {
		locale = "shared"
	}
	return entry.ID + ":" + field.Name + ":" + locale
}

func (s *Service) attachDocumentCollabStates(ctx context.Context, collection schema.Collection, entries []Entry) error {
	settingsBySpace := map[string]collaboration.Settings{}
	for i := range entries {
		settings := collaboration.Settings{}
		if s.collab != nil && strings.TrimSpace(entries[i].SpaceID) != "" {
			spaceID := strings.TrimSpace(entries[i].SpaceID)
			if cached, ok := settingsBySpace[spaceID]; ok {
				settings = cached
			} else {
				resolved, err := s.collab.GetSettingsBySpaceID(ctx, spaceID)
				if err != nil {
					return err
				}
				settingsBySpace[spaceID] = resolved
				settings = resolved
			}
		}
		entries[i].DocumentCollab = buildDocumentCollabBootstrap(collection, entries[i], settings)
	}
	if s.collab == nil || len(entries) == 0 {
		return nil
	}

	for i := range entries {
		entry := &entries[i]
		if entry.DocumentCollab == nil || !entry.DocumentCollab.Enabled || strings.TrimSpace(entry.SpaceID) == "" || strings.TrimSpace(entry.ID) == "" {
			continue
		}
		sessions, err := s.collab.ListEntryDocumentSessions(ctx, entry.SpaceID, entry.Collection, entry.ID)
		if err != nil {
			return err
		}
		if len(sessions) == 0 {
			continue
		}
		fieldSessions := make([]EntryDocumentCollabSession, 0, len(sessions))
		sharedCount := 0
		for _, session := range sessions {
			fieldSessions = append(fieldSessions, EntryDocumentCollabSession{
				Key:              session.Key,
				FieldName:        session.FieldName,
				Locale:           session.Locale,
				Workspace:        session.Workspace,
				ActivityKind:     session.ActivityKind,
				Shared:           session.Shared,
				ParticipantCount: session.ParticipantCount,
				LastSeen:         session.LastSeen,
			})
			if session.Shared {
				sharedCount++
			}
		}
		sort.Slice(fieldSessions, func(left, right int) bool {
			return fieldSessions[left].LastSeen.After(fieldSessions[right].LastSeen)
		})
		entry.DocumentCollab.FieldSessions = fieldSessions
		entry.DocumentCollab.ActiveSessionCount = len(fieldSessions)
		entry.DocumentCollab.SharedSessionCount = sharedCount
	}
	return nil
}

func buildDocumentCollabBootstrap(collection schema.Collection, entry Entry, settings collaboration.Settings) *EntryDocumentCollab {
	documentFields := make([]EntryDocumentCollabField, 0)
	for _, field := range collection.Schema.Fields {
		if field.Type != "document" && field.Type != "blocks" {
			continue
		}
		documentFields = append(documentFields, EntryDocumentCollabField{
			FieldName:   field.Name,
			SessionKey:  documentCollabSessionKey(entry, field),
			Localizable: field.Localized,
			Locale: func() string {
				if field.Localized {
					return strings.TrimSpace(entry.Locale)
				}
				return ""
			}(),
		})
	}
	if len(documentFields) == 0 {
		return nil
	}
	enabled := settings.RealtimeEnabled || settings.PresenceEnabled
	supportedModes := []string{}
	if enabled {
		supportedModes = documentCollabSupportedModes()
	}
	return &EntryDocumentCollab{
		Enabled:            enabled,
		RealtimeEnabled:    settings.RealtimeEnabled,
		PresenceEnabled:    settings.PresenceEnabled,
		SupportedModes:     supportedModes,
		DocumentFields:     documentFields,
		ActiveSessionCount: 0,
		SharedSessionCount: 0,
		FieldSessions:      []EntryDocumentCollabSession{},
	}
}
