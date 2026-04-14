package content

import (
	"context"
	"encoding/json"
	"sort"
	"strings"
	"time"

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

func documentStateForSessionKey(states []collaboration.DocumentState, sessionKey string) (collaboration.DocumentState, bool) {
	for _, state := range states {
		if state.Key == sessionKey {
			return state, true
		}
	}
	return collaboration.DocumentState{}, false
}

func documentCollabRecoveryStatus(
	healthStatus string,
	persistedState collaboration.DocumentState,
	hasPersistedState bool,
	checkpoint collaboration.DocumentRealtimeCheckpointState,
	hasCheckpoint bool,
) (bool, bool, string) {
	if !hasPersistedState {
		return false, false, ""
	}
	switch {
	case !hasCheckpoint:
		return true, healthStatus == "pending" || healthStatus == "degraded" || healthStatus == "disabled", "A persisted shared draft exists for this field, but no CRDT checkpoint is available yet."
	case persistedState.UpdatedAt.After(checkpoint.UpdatedAt):
		return true, healthStatus == "stale" || healthStatus == "degraded", "The persisted shared draft is newer than the latest CRDT checkpoint for this field."
	default:
		return false, false, ""
	}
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

	entryIndexesBySpace := map[string][]int{}
	for i := range entries {
		if entries[i].DocumentCollab == nil || !entries[i].DocumentCollab.Enabled || strings.TrimSpace(entries[i].SpaceID) == "" || strings.TrimSpace(entries[i].ID) == "" {
			continue
		}
		entryIndexesBySpace[strings.TrimSpace(entries[i].SpaceID)] = append(entryIndexesBySpace[strings.TrimSpace(entries[i].SpaceID)], i)
	}

	for spaceID, indexes := range entryIndexesBySpace {
		sessions, err := s.collab.ListDocumentSessions(ctx, spaceID, []string{collection.Name})
		if err != nil {
			return err
		}
		sessionsByEntry := map[string][]collaboration.DocumentSession{}
		for _, session := range sessions {
			sessionsByEntry[session.EntryID] = append(sessionsByEntry[session.EntryID], session)
		}

		entryIDs := make([]string, 0, len(indexes))
		for _, index := range indexes {
			entryIDs = append(entryIDs, entries[index].ID)
		}
		checkpoints, err := s.collab.ListDocumentRealtimeCheckpointStates(ctx, spaceID, []string{collection.Name}, entryIDs)
		if err != nil {
			return err
		}
		checkpointsByEntry := map[string]map[string]collaboration.DocumentRealtimeCheckpointState{}
		for _, checkpoint := range checkpoints {
			if checkpointsByEntry[checkpoint.EntryID] == nil {
				checkpointsByEntry[checkpoint.EntryID] = map[string]collaboration.DocumentRealtimeCheckpointState{}
			}
			checkpointsByEntry[checkpoint.EntryID][checkpoint.SessionKey] = checkpoint
		}
		states, err := s.collab.ListDocumentStates(ctx, spaceID, collection.Name, entryIDs)
		if err != nil {
			return err
		}
		statesByEntry := map[string][]collaboration.DocumentState{}
		for _, state := range states {
			statesByEntry[state.EntryID] = append(statesByEntry[state.EntryID], state)
		}

		for _, index := range indexes {
			entry := &entries[index]
			activeSessions := sessionsByEntry[entry.ID]
			activeSessionByKey := map[string]collaboration.DocumentSession{}
			if len(activeSessions) > 0 {
				fieldSessions := make([]EntryDocumentCollabSession, 0, len(activeSessions))
				sharedCount := 0
				for _, session := range activeSessions {
					activeSessionByKey[session.Key] = session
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

			fieldCheckpoints := checkpointsByEntry[entry.ID]
			enrichedFields := make([]EntryDocumentCollabField, 0, len(entry.DocumentCollab.DocumentFields))
			healthyCount := 0
			pendingCount := 0
			staleCount := 0
			degradedCount := 0
			for _, field := range entry.DocumentCollab.DocumentFields {
				session, hasSession := activeSessionByKey[field.SessionKey]
				checkpoint, hasCheckpoint := fieldCheckpoints[field.SessionKey]
				persistedState, hasPersistedState := documentStateForSessionKey(statesByEntry[entry.ID], field.SessionKey)
				var checkpointRef *collaboration.DocumentRealtimeCheckpointState
				if hasCheckpoint {
					checkpointRef = &checkpoint
					field.CheckpointLastSeq = checkpoint.LastSeq
					field.CheckpointUpdatedAt = &checkpoint.UpdatedAt
				}
				if hasSession {
					field.HasActiveSession = true
					field.ParticipantCount = session.ParticipantCount
					field.LastActivityAt = &session.LastSeen
				}
				if hasPersistedState {
					field.PersistedStateVersion = persistedState.Version
					field.PersistedStateUpdatedAt = &persistedState.UpdatedAt
				}
				field.HealthStatus, field.HealthMessage = collaboration.DocumentRealtimeHealth(hasSession, checkpointRef, time.Now().UTC())
				field.RecoveryAvailable, field.RecoveryRecommended, field.RecoveryMessage = documentCollabRecoveryStatus(
					field.HealthStatus,
					persistedState,
					hasPersistedState,
					checkpoint,
					hasCheckpoint,
				)
				switch field.HealthStatus {
				case "healthy":
					healthyCount++
				case "pending":
					pendingCount++
				case "stale":
					staleCount++
				case "degraded":
					degradedCount++
				}
				enrichedFields = append(enrichedFields, field)
			}
			entry.DocumentCollab.DocumentFields = enrichedFields
			entry.DocumentCollab.HealthyFieldCount = healthyCount
			entry.DocumentCollab.PendingFieldCount = pendingCount
			entry.DocumentCollab.StaleFieldCount = staleCount
			entry.DocumentCollab.DegradedFieldCount = degradedCount
			if entry.DocumentCollab.RuntimeStatus != "disabled" {
				if degradedCount > 0 {
					entry.DocumentCollab.RuntimeStatus = "degraded"
				} else {
					entry.DocumentCollab.RuntimeStatus = "active"
				}
			}

			fieldStates := make([]EntryDocumentCollabState, 0, len(statesByEntry[entry.ID]))
			divergedCount := 0
			for _, state := range statesByEntry[entry.ID] {
				diverged := documentStateDiffersFromEntry(*entry, state)
				if diverged {
					divergedCount++
				}
				fieldStates = append(fieldStates, EntryDocumentCollabState{
					Key:               state.Key,
					FieldName:         state.FieldName,
					Locale:            state.Locale,
					Shared:            state.Shared,
					Version:           state.Version,
					UpdatedBy:         state.UpdatedBy,
					UpdatedByName:     state.UpdatedByName,
					UpdatedAt:         state.UpdatedAt,
					DivergedFromEntry: diverged,
				})
			}
			sort.Slice(fieldStates, func(left, right int) bool {
				return fieldStates[left].UpdatedAt.After(fieldStates[right].UpdatedAt)
			})
			entry.DocumentCollab.FieldStates = fieldStates
			entry.DocumentCollab.PersistedStateCount = len(fieldStates)
			entry.DocumentCollab.DivergedFieldCount = divergedCount
		}
	}
	return nil
}

func documentStateDiffersFromEntry(entry Entry, state collaboration.DocumentState) bool {
	entryValue, ok := entry.Data[state.FieldName]
	if !ok {
		return true
	}
	entryJSON, err := json.Marshal(entryValue)
	if err != nil {
		return true
	}
	stateJSON, err := json.Marshal(state.Document)
	if err != nil {
		return true
	}
	return string(entryJSON) != string(stateJSON)
}

func buildDocumentCollabBootstrap(collection schema.Collection, entry Entry, settings collaboration.Settings) *EntryDocumentCollab {
	documentFields := make([]EntryDocumentCollabField, 0)
	for _, field := range collection.Schema.Fields {
		if field.Type != "document" && field.Type != "blocks" {
			continue
		}
		healthStatus := "disabled"
		healthMessage := "Realtime CRDT collaboration is disabled for this space."
		if settings.RealtimeEnabled {
			healthStatus = "idle"
			healthMessage = "No live CRDT checkpoint has been stored for this field yet."
		}
		documentFields = append(documentFields, EntryDocumentCollabField{
			FieldName:     field.Name,
			SessionKey:    documentCollabSessionKey(entry, field),
			Localizable:   field.Localized,
			HealthStatus:  healthStatus,
			HealthMessage: healthMessage,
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
		Enabled:           enabled,
		RealtimeEnabled:   settings.RealtimeEnabled,
		PresenceEnabled:   settings.PresenceEnabled,
		CrdtEnabled:       settings.RealtimeEnabled,
		FallbackAvailable: true,
		Transport:         "yjs",
		RuntimeStatus: func() string {
			if settings.RealtimeEnabled {
				return "active"
			}
			return "disabled"
		}(),
		SupportedModes:      supportedModes,
		DocumentFields:      documentFields,
		ActiveSessionCount:  0,
		SharedSessionCount:  0,
		PersistedStateCount: 0,
		DivergedFieldCount:  0,
		HealthyFieldCount:   0,
		PendingFieldCount:   0,
		StaleFieldCount:     0,
		DegradedFieldCount:  0,
		FieldSessions:       []EntryDocumentCollabSession{},
		FieldStates:         []EntryDocumentCollabState{},
	}
}
