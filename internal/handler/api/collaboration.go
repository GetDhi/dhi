package api

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"dhi/internal/auth"
	"dhi/internal/collaboration"
	"dhi/internal/content"
	"dhi/internal/permissions"
	"dhi/internal/respond"
	"dhi/internal/schema"

	"github.com/gorilla/websocket"
)

type documentRealtimeMessage struct {
	Type     string `json:"type"`
	LastSeq  int64  `json:"last_seq,omitempty"`
	ClientID uint64 `json:"client_id,omitempty"`
	Update   []byte `json:"update,omitempty"`
	Snapshot []byte `json:"snapshot,omitempty"`
}

const (
	documentRealtimeReadTimeout       = 70 * time.Second
	documentRealtimePingInterval      = 25 * time.Second
	documentRealtimeSessionRevalidate = 60 * time.Second
)

func documentRealtimeResumeStatus(lastSeq int64, checkpoint *collaboration.DocumentRealtimeCheckpoint, updates []collaboration.DocumentRealtimeUpdate) (string, bool, string, int64) {
	serverSeq := int64(0)
	if checkpoint != nil && checkpoint.LastSeq > serverSeq {
		serverSeq = checkpoint.LastSeq
	}
	if len(updates) > 0 && updates[len(updates)-1].Seq > serverSeq {
		serverSeq = updates[len(updates)-1].Seq
	}
	if lastSeq > 0 && serverSeq < lastSeq {
		if serverSeq == 0 {
			return "degraded", true, "The realtime session could not find a durable checkpoint for your last known draft state. Local recovery may be needed until a fresh checkpoint is written.", serverSeq
		}
		return "degraded", true, "The realtime session resumed behind your last known draft sequence. Local recovery may be safer until the session catches up.", serverSeq
	}
	return "active", false, "", serverSeq
}

type CollaborationHandler struct {
	auth          *auth.Service
	collaboration *collaboration.Service
	schema        *schema.Service
	content       *content.Service
	permissions   *permissions.Service
}

func NewCollaborationHandler(authService *auth.Service, collaborationService *collaboration.Service, schemaService *schema.Service, contentService *content.Service, permissionsService *permissions.Service) *CollaborationHandler {
	return &CollaborationHandler{
		auth:          authService,
		collaboration: collaborationService,
		schema:        schemaService,
		content:       contentService,
		permissions:   permissionsService,
	}
}

func (h *CollaborationHandler) Snapshot(w http.ResponseWriter, r *http.Request) {
	actor, access, ok := h.requireUserSpaceAccess(w, r)
	if !ok {
		return
	}
	if !access.Capabilities.ReadAdmin {
		respond.Error(w, http.StatusForbidden, "collaboration access denied")
		return
	}
	visibleCollections, err := h.visibleCollaborationCollections(r.Context(), actor, access)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to resolve collaboration scope")
		return
	}
	snapshot, err := h.collaboration.Snapshot(r.Context(), r.PathValue("space"), visibleCollections)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to load collaboration snapshot")
		return
	}
	_ = actor
	respond.JSON(w, http.StatusOK, map[string]any{"snapshot": snapshot})
}

func (h *CollaborationHandler) GetSettings(w http.ResponseWriter, r *http.Request) {
	_, access, ok := h.requireUserSpaceAccess(w, r)
	if !ok {
		return
	}
	if !access.Capabilities.ReadAdmin {
		respond.Error(w, http.StatusForbidden, "collaboration access denied")
		return
	}
	space, err := h.schema.GetSpace(r.Context(), access.UserID, r.PathValue("space"))
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to load space settings")
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"settings": space.Site.Collaboration})
}

func (h *CollaborationHandler) UpdateSettings(w http.ResponseWriter, r *http.Request) {
	_, access, ok := h.requireUserSpaceAccess(w, r)
	if !ok {
		return
	}
	if access.ReadOnly || !access.Capabilities.ManageSite {
		respond.Error(w, http.StatusForbidden, "collaboration access denied")
		return
	}
	var input struct {
		Settings schema.CollaborationConfig `json:"settings"`
	}
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	space, err := h.schema.GetSpace(r.Context(), access.UserID, r.PathValue("space"))
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to load current space settings")
		return
	}
	site := space.Site
	site.Collaboration = input.Settings
	updated, err := h.schema.UpdateSite(r.Context(), access.UserID, r.PathValue("space"), schema.UpdateSiteInput{Site: site})
	if err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{
		"settings": updated.Site.Collaboration,
		"space":    updated,
	})
}

func (h *CollaborationHandler) Realtime(w http.ResponseWriter, r *http.Request) {
	user, access, ok := h.requireUserSpaceAccess(w, r)
	if !ok {
		return
	}
	if !access.Capabilities.ReadAdmin {
		respond.Error(w, http.StatusForbidden, "collaboration access denied")
		return
	}
	settings, _, err := h.collaboration.GetSettings(r.Context(), r.PathValue("space"))
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to load collaboration settings")
		return
	}
	if !settings.RealtimeEnabled {
		respond.Error(w, http.StatusForbidden, "realtime collaboration is disabled for this space")
		return
	}
	_, err = h.auth.CurrentSessionPrincipal(r.Context(), h.auth.TokenFromRequest(r))
	if err != nil {
		respond.Error(w, http.StatusUnauthorized, "authentication required")
		return
	}

	upgrader := websocket.Upgrader{
		CheckOrigin: sameOriginWebsocketRequest,
	}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	visibleCollections, err := h.visibleCollaborationCollections(r.Context(), user, access)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to resolve collaboration scope")
		return
	}
	connectionID, events, unregister := h.collaboration.Register(access.SpaceID, visibleCollections)
	defer unregister()
	defer conn.Close()
	defer h.collaboration.RemovePresence(r.Context(), access.SpaceID, connectionID)

	snapshot, err := h.collaboration.Snapshot(r.Context(), r.PathValue("space"), visibleCollections)
	if err == nil {
		_ = conn.WriteJSON(collaboration.EventEnvelope{
			Type:       "snapshot",
			SpaceID:    access.SpaceID,
			OccurredAt: snapshotTimestamp(snapshot),
			Payload: map[string]any{
				"users":             snapshot.Users,
				"document_sessions": snapshot.DocumentSessions,
				"document_states":   snapshot.DocumentStates,
				"leases":            snapshot.Leases,
				"activity":          snapshot.Activity,
			},
		})
	}

	actor := collaboration.ActorSummary{UserID: user.ID, Name: user.Name, Email: user.Email}
	initial := presenceMessage{
		Workspace:       strings.TrimSpace(r.URL.Query().Get("workspace")),
		ActivityKind:    strings.TrimSpace(r.URL.Query().Get("activity_kind")),
		Status:          queryValue(r, "status", "online"),
		Location:        queryValue(r, "path", "/"),
		LocationLabel:   queryValue(r, "label", "Admin"),
		EntryID:         strings.TrimSpace(r.URL.Query().Get("entry_id")),
		Collection:      strings.TrimSpace(r.URL.Query().Get("collection")),
		FieldName:       strings.TrimSpace(r.URL.Query().Get("field_name")),
		Locale:          strings.TrimSpace(r.URL.Query().Get("locale")),
		DocumentSession: strings.TrimSpace(r.URL.Query().Get("document_session")),
	}
	_ = h.collaboration.UpdatePresence(
		r.Context(),
		access.SpaceID,
		connectionID,
		actor,
		initial.Status,
		initial.Workspace,
		initial.ActivityKind,
		initial.Location,
		initial.LocationLabel,
		initial.Collection,
		initial.EntryID,
		initial.FieldName,
		initial.Locale,
		initial.DocumentSession,
	)

	done := make(chan struct{})
	go func() {
		defer close(done)
		for envelope := range events {
			if err := conn.WriteJSON(envelope); err != nil {
				return
			}
		}
	}()

	for {
		var message presenceMessage
		if err := conn.ReadJSON(&message); err != nil {
			return
		}
		switch message.Type {
		case "", "heartbeat", "presence.update":
			_ = h.collaboration.UpdatePresence(
				r.Context(),
				access.SpaceID,
				connectionID,
				actor,
				message.Status,
				message.Workspace,
				message.ActivityKind,
				message.Location,
				message.LocationLabel,
				message.Collection,
				message.EntryID,
				message.FieldName,
				message.Locale,
				message.DocumentSession,
			)
		}
		select {
		case <-done:
			return
		default:
		}
	}
}

func (h *CollaborationHandler) DocumentRealtime(w http.ResponseWriter, r *http.Request) {
	user, access, _, ok := h.requireUserSpaceSessionAccess(w, r)
	if !ok {
		return
	}
	settings, _, err := h.collaboration.GetSettings(r.Context(), r.PathValue("space"))
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to load collaboration settings")
		return
	}
	if !settings.RealtimeEnabled {
		respond.Error(w, http.StatusForbidden, "document collaboration is disabled for this space")
		return
	}

	entry, field, locale, ok := h.resolveDocumentSessionTarget(w, r, access, false)
	if !ok {
		return
	}

	writable := h.canWriteDocumentSession(r.Context(), access, entry)
	sessionKey := collaboration.DocumentRealtimeSessionKey(entry.ID, field.Name, locale)
	upgrader := websocket.Upgrader{CheckOrigin: sameOriginWebsocketRequest}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()
	_ = conn.SetReadDeadline(time.Now().Add(documentRealtimeReadTimeout))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(documentRealtimeReadTimeout))
	})

	_, events, unregister := h.collaboration.RegisterDocumentSession(sessionKey)
	defer unregister()
	var writeMu sync.Mutex
	writeJSON := func(payload any) bool {
		writeMu.Lock()
		defer writeMu.Unlock()
		return conn.WriteJSON(payload) == nil
	}
	writeClose := func(code int, text string) {
		writeMu.Lock()
		defer writeMu.Unlock()
		_ = conn.WriteControl(
			websocket.CloseMessage,
			websocket.FormatCloseMessage(code, text),
			time.Now().Add(3*time.Second),
		)
	}

	joined := false
	var clientID atomic.Uint64
	done := make(chan struct{})
	go func() {
		defer close(done)
		for envelope := range events {
			if !writeJSON(envelope) {
				return
			}
		}
	}()
	go func() {
		ticker := time.NewTicker(documentRealtimePingInterval)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				writeMu.Lock()
				err := conn.WriteControl(websocket.PingMessage, []byte("ping"), time.Now().Add(3*time.Second))
				writeMu.Unlock()
				if err != nil {
					return
				}
			}
		}
	}()
	sessionToken := h.auth.TokenFromRequest(r)
	go func() {
		ticker := time.NewTicker(documentRealtimeSessionRevalidate)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				if _, err := h.auth.CurrentSessionPrincipal(context.Background(), sessionToken); err != nil {
					_ = writeJSON(collaboration.DocumentRealtimeEnvelope{
						Type:       "status",
						SessionKey: sessionKey,
						Status:     "disabled",
						Degraded:   true,
						Reason:     "Your admin session expired. Reauthenticate to resume live collaboration.",
						OccurredAt: time.Now().UTC(),
					})
					writeClose(websocket.ClosePolicyViolation, "session expired")
					_ = conn.Close()
					if currentClientID := clientID.Load(); currentClientID != 0 {
						h.collaboration.RemoveDocumentAwareness(context.Background(), sessionKey, currentClientID)
					}
					return
				}
			}
		}
	}()

	for {
		var message documentRealtimeMessage
		if err := conn.ReadJSON(&message); err != nil {
			if currentClientID := clientID.Load(); currentClientID != 0 {
				h.collaboration.RemoveDocumentAwareness(context.Background(), sessionKey, currentClientID)
			}
			return
		}
		switch message.Type {
		case "join", "resume":
			if message.ClientID != 0 {
				clientID.Store(message.ClientID)
			}
			checkpoint, updates, loadErr := h.collaboration.LoadDocumentRealtimeSession(r.Context(), sessionKey, message.LastSeq)
			if loadErr != nil {
				_ = writeJSON(collaboration.DocumentRealtimeEnvelope{
					Type:       "status",
					SessionKey: sessionKey,
					Status:     "degraded",
					Degraded:   true,
					Reason:     "failed to load document collaboration state",
					OccurredAt: time.Now().UTC(),
				})
				continue
			}
			joined = true
			resumeStatus, degraded, resumeReason, serverLastSeq := documentRealtimeResumeStatus(message.LastSeq, checkpoint, updates)
			_ = writeJSON(collaboration.DocumentRealtimeEnvelope{
				Type:       "joined",
				SessionKey: sessionKey,
				Status:     resumeStatus,
				Writable:   writable,
				Degraded:   degraded,
				Reason:     resumeReason,
				LastSeq: func() int64 {
					if serverLastSeq > 0 {
						return serverLastSeq
					}
					return message.LastSeq
				}(),
				OccurredAt: time.Now().UTC(),
			})
			if checkpoint != nil {
				_ = writeJSON(collaboration.DocumentRealtimeEnvelope{
					Type:       "checkpoint",
					SessionKey: sessionKey,
					Checkpoint: checkpoint,
					LastSeq:    checkpoint.LastSeq,
					OccurredAt: checkpoint.UpdatedAt,
				})
			}
			for _, awareness := range h.collaboration.ListDocumentAwareness(sessionKey) {
				_ = writeJSON(collaboration.DocumentRealtimeEnvelope{
					Type:       "awareness",
					SessionKey: sessionKey,
					Awareness:  &awareness,
					OccurredAt: awareness.UpdatedAt,
				})
			}
			if len(updates) > 0 {
				_ = writeJSON(collaboration.DocumentRealtimeEnvelope{
					Type:       "updates",
					SessionKey: sessionKey,
					Updates:    updates,
					OccurredAt: time.Now().UTC(),
				})
			}
		case "update":
			if !joined || !writable || len(message.Update) == 0 {
				continue
			}
			if _, err := h.collaboration.AppendDocumentRealtimeUpdate(r.Context(), collaboration.AppendDocumentRealtimeUpdateInput{
				SpaceID:        access.SpaceID,
				CollectionName: r.PathValue("collection"),
				EntryID:        entry.ID,
				FieldName:      field.Name,
				Locale:         locale,
				SessionKey:     sessionKey,
				ClientID:       clientID.Load(),
				Actor: collaboration.ActorSummary{
					UserID: user.ID,
					Name:   user.Name,
					Email:  user.Email,
				},
				Update: message.Update,
			}); err != nil {
				_ = writeJSON(collaboration.DocumentRealtimeEnvelope{
					Type:       "status",
					SessionKey: sessionKey,
					Status:     "degraded",
					Degraded:   true,
					Reason:     "failed to persist document collaboration update",
					OccurredAt: time.Now().UTC(),
				})
			}
		case "checkpoint":
			if !joined || !writable || len(message.Snapshot) == 0 {
				continue
			}
			if _, err := h.collaboration.SaveDocumentRealtimeCheckpoint(r.Context(), collaboration.PutDocumentRealtimeCheckpointInput{
				SpaceID:        access.SpaceID,
				CollectionName: r.PathValue("collection"),
				EntryID:        entry.ID,
				FieldName:      field.Name,
				Locale:         locale,
				SessionKey:     sessionKey,
				Snapshot:       message.Snapshot,
				LastSeq:        message.LastSeq,
				UpdatedBy: collaboration.ActorSummary{
					UserID: user.ID,
					Name:   user.Name,
					Email:  user.Email,
				},
			}); err != nil {
				_ = writeJSON(collaboration.DocumentRealtimeEnvelope{
					Type:       "status",
					SessionKey: sessionKey,
					Status:     "degraded",
					Degraded:   true,
					Reason:     "failed to persist document collaboration checkpoint",
					OccurredAt: time.Now().UTC(),
				})
			}
		case "awareness":
			if !joined || clientID.Load() == 0 || len(message.Update) == 0 {
				continue
			}
			h.collaboration.UpsertDocumentAwareness(r.Context(), sessionKey, clientID.Load(), message.Update)
		case "", "heartbeat":
			select {
			case <-done:
				return
			default:
			}
		}
	}
}

func (h *CollaborationHandler) GetLease(w http.ResponseWriter, r *http.Request) {
	_, access, principal, ok := h.requireUserSpaceSessionAccess(w, r)
	if !ok {
		return
	}
	if !access.Capabilities.ReadAdmin || !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "collaboration access denied")
		return
	}
	lease, err := h.collaboration.GetLease(r.Context(), access.SpaceID, r.PathValue("collection"), r.PathValue("entry"), principal.SessionID)
	if err != nil {
		if errors.Is(err, collaboration.ErrNotFound) {
			respond.JSON(w, http.StatusOK, map[string]any{"lease": nil})
			return
		}
		respond.Error(w, http.StatusInternalServerError, "failed to load entry lease")
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"lease": leaseResponseValue(lease)})
}

func (h *CollaborationHandler) AcquireLease(w http.ResponseWriter, r *http.Request) {
	user, access, principal, ok := h.requireUserSpaceSessionAccess(w, r)
	if !ok {
		return
	}
	entry, allowed := h.requireEditableEntry(w, r, access)
	if !allowed {
		return
	}
	var input struct {
		Force bool `json:"force"`
	}
	_ = decodeJSON(r, &input)
	if input.Force && !canForceLeaseOverride(access) {
		respond.Error(w, http.StatusForbidden, "lock override access denied")
		return
	}
	lease, err := h.collaboration.AcquireLease(r.Context(), r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), collaboration.ActorSummary{
		UserID: user.ID,
		Name:   user.Name,
		Email:  user.Email,
	}, principal.SessionID, input.Force)
	if err != nil {
		h.respondLeaseError(w, err)
		return
	}
	_ = entry
	respond.JSON(w, http.StatusOK, map[string]any{"lease": leaseResponseValue(lease)})
}

func canForceLeaseOverride(access permissions.SpaceAccess) bool {
	return !access.ReadOnly && access.Capabilities.OverrideLocks
}

func leaseResponseValue(lease collaboration.EntryLease) any {
	if lease.EntryID == "" && lease.SessionID == "" {
		return nil
	}
	return lease
}

func (h *CollaborationHandler) RenewLease(w http.ResponseWriter, r *http.Request) {
	_, access, principal, ok := h.requireUserSpaceSessionAccess(w, r)
	if !ok {
		return
	}
	if !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "collaboration access denied")
		return
	}
	lease, err := h.collaboration.RenewLease(r.Context(), r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), principal.SessionID)
	if err != nil {
		h.respondLeaseError(w, err)
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"lease": leaseResponseValue(lease)})
}

func (h *CollaborationHandler) ReleaseLease(w http.ResponseWriter, r *http.Request) {
	_, access, principal, ok := h.requireUserSpaceSessionAccess(w, r)
	if !ok {
		return
	}
	if !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "collaboration access denied")
		return
	}
	if err := h.collaboration.ReleaseLease(r.Context(), r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), principal.SessionID); err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to release lease")
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"status": "ok"})
}

func (h *CollaborationHandler) GetDocumentSession(w http.ResponseWriter, r *http.Request) {
	_, access, _, ok := h.requireUserSpaceSessionAccess(w, r)
	if !ok {
		return
	}
	settings, _, err := h.collaboration.GetSettings(r.Context(), r.PathValue("space"))
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to load collaboration settings")
		return
	}
	if !settings.RealtimeEnabled {
		respond.Error(w, http.StatusForbidden, "document collaboration is disabled for this space")
		return
	}
	entry, field, locale, ok := h.resolveDocumentSessionTarget(w, r, access, false)
	if !ok {
		return
	}
	state, err := h.collaboration.GetDocumentState(r.Context(), access.SpaceID, r.PathValue("collection"), entry.ID, field.Name, locale)
	if err != nil {
		if errors.Is(err, collaboration.ErrNotFound) {
			respond.JSON(w, http.StatusOK, map[string]any{"state": nil})
			return
		}
		respond.Error(w, http.StatusInternalServerError, "failed to load document collaboration state")
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"state": state})
}

func (h *CollaborationHandler) PutDocumentSession(w http.ResponseWriter, r *http.Request) {
	user, access, principal, ok := h.requireUserSpaceSessionAccess(w, r)
	if !ok {
		return
	}
	settings, _, err := h.collaboration.GetSettings(r.Context(), r.PathValue("space"))
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to load collaboration settings")
		return
	}
	if !settings.RealtimeEnabled {
		respond.Error(w, http.StatusForbidden, "document collaboration is disabled for this space")
		return
	}
	entry, field, locale, ok := h.resolveDocumentSessionTarget(w, r, access, true)
	if !ok {
		return
	}
	if err := h.collaboration.AssertMutationAllowed(r.Context(), r.PathValue("space"), r.PathValue("collection"), entry.ID, principal.SessionID); err != nil {
		h.respondLeaseError(w, err)
		return
	}
	var input struct {
		Document any `json:"document"`
	}
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	state, err := h.collaboration.SaveDocumentState(r.Context(), collaboration.PutDocumentStateInput{
		SpaceID:        access.SpaceID,
		CollectionName: r.PathValue("collection"),
		EntryID:        entry.ID,
		FieldName:      field.Name,
		Locale:         locale,
		Document:       input.Document,
		UpdatedBy: collaboration.ActorSummary{
			UserID: user.ID,
			Name:   user.Name,
			Email:  user.Email,
		},
	})
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to save document collaboration state")
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"state": state})
}

func sameOriginWebsocketRequest(r *http.Request) bool {
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin == "" {
		return false
	}
	parsed, err := url.Parse(origin)
	if err != nil {
		return false
	}
	return strings.EqualFold(parsed.Host, r.Host)
}

func (h *CollaborationHandler) visibleCollaborationCollections(ctx context.Context, user auth.User, access permissions.SpaceAccess) ([]string, error) {
	roleDef, err := h.permissions.ResolveRoleDefinition(ctx, access.SpaceID, access.Role)
	if err != nil {
		return nil, err
	}
	collections, err := h.schema.ListCollections(ctx, user.ID, access.SpaceSlug)
	if err != nil {
		return nil, err
	}
	visible := make([]string, 0, len(collections))
	for _, collection := range collections {
		if !access.AllowsCollection(collection.Name) {
			continue
		}
		if permissions.CollectionActionAllowed(roleDef, collection.Name, "read") ||
			permissions.CollectionActionAllowed(roleDef, collection.Name, "create") ||
			permissions.CollectionActionAllowed(roleDef, collection.Name, "update") ||
			permissions.CollectionActionAllowed(roleDef, collection.Name, "delete") {
			visible = append(visible, collection.Name)
		}
	}
	return visible, nil
}

type presenceMessage struct {
	Type            string `json:"type"`
	Workspace       string `json:"workspace"`
	ActivityKind    string `json:"activity_kind"`
	Status          string `json:"status"`
	Location        string `json:"location"`
	LocationLabel   string `json:"location_label"`
	Collection      string `json:"collection"`
	EntryID         string `json:"entry_id"`
	FieldName       string `json:"field_name"`
	Locale          string `json:"locale"`
	DocumentSession string `json:"document_session"`
}

func (h *CollaborationHandler) requireUserSpaceAccess(w http.ResponseWriter, r *http.Request) (auth.User, permissions.SpaceAccess, bool) {
	user, ok := requireUserActor(w, r, h.auth)
	if !ok {
		return auth.User{}, permissions.SpaceAccess{}, false
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, Actor{User: &user})
	if !ok {
		return auth.User{}, permissions.SpaceAccess{}, false
	}
	return user, access, true
}

func (h *CollaborationHandler) requireUserSpaceSessionAccess(w http.ResponseWriter, r *http.Request) (auth.User, permissions.SpaceAccess, auth.SessionPrincipal, bool) {
	user, access, ok := h.requireUserSpaceAccess(w, r)
	if !ok {
		return auth.User{}, permissions.SpaceAccess{}, auth.SessionPrincipal{}, false
	}
	principal, err := h.auth.CurrentSessionPrincipal(r.Context(), h.auth.TokenFromRequest(r))
	if err != nil {
		respond.Error(w, http.StatusUnauthorized, "authentication required")
		return auth.User{}, permissions.SpaceAccess{}, auth.SessionPrincipal{}, false
	}
	return user, access, principal, true
}

func (h *CollaborationHandler) requireEditableEntry(w http.ResponseWriter, r *http.Request, access permissions.SpaceAccess) (content.Entry, bool) {
	if access.ReadOnly || !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "collaboration access denied")
		return content.Entry{}, false
	}
	roleDef, err := h.permissions.ResolveRoleDefinition(r.Context(), access.SpaceID, access.Role)
	if err != nil {
		roleDef = permissions.RoleDefinition{
			Name:         access.Role,
			Capabilities: access.Capabilities,
		}
	}
	entry, err := h.content.GetEntry(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), "")
	if err != nil {
		respond.Error(w, statusForContentError(err), "failed to load entry")
		return content.Entry{}, false
	}
	if !canMutateEntry(access, roleDef, r.PathValue("collection"), entry, entry.Status) {
		respond.Error(w, http.StatusForbidden, "collaboration access denied")
		return content.Entry{}, false
	}
	return entry, true
}

func (h *CollaborationHandler) respondLeaseError(w http.ResponseWriter, err error) {
	var leaseErr *collaboration.LeaseConflictError
	if errors.As(err, &leaseErr) {
		respond.JSON(w, http.StatusConflict, map[string]any{
			"error": "entry is currently being edited by another user",
			"code":  "lease_conflict",
			"conflict": map[string]any{
				"lease": leaseErr.Lease,
			},
		})
		return
	}
	if errors.Is(err, collaboration.ErrNotFound) {
		respond.Error(w, http.StatusNotFound, "entry lease not found")
		return
	}
	if h.auth != nil && h.auth.IsDevelopment() {
		respond.JSON(w, http.StatusInternalServerError, map[string]any{
			"error":  "failed to manage entry lease",
			"detail": err.Error(),
		})
		return
	}
	respond.Error(w, http.StatusInternalServerError, "failed to manage entry lease")
}

func queryValue(r *http.Request, key, fallback string) string {
	if value := strings.TrimSpace(r.URL.Query().Get(key)); value != "" {
		return value
	}
	return fallback
}

func (h *CollaborationHandler) resolveDocumentSessionTarget(w http.ResponseWriter, r *http.Request, access permissions.SpaceAccess, requireWrite bool) (content.Entry, schema.FieldDefinition, string, bool) {
	if !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "collaboration access denied")
		return content.Entry{}, schema.FieldDefinition{}, "", false
	}

	var (
		entry content.Entry
		err   error
	)
	if requireWrite {
		var ok bool
		entry, ok = h.requireEditableEntry(w, r, access)
		if !ok {
			return content.Entry{}, schema.FieldDefinition{}, "", false
		}
	} else {
		entry, err = h.content.GetEntry(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), "")
		if err != nil {
			respond.Error(w, statusForContentError(err), "failed to load entry")
			return content.Entry{}, schema.FieldDefinition{}, "", false
		}
	}

	collection, err := h.schema.GetCollection(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"))
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to load collection schema")
		return content.Entry{}, schema.FieldDefinition{}, "", false
	}
	fieldName := strings.TrimSpace(r.PathValue("field"))
	for _, field := range collection.Schema.Fields {
		if field.Name != fieldName {
			continue
		}
		if field.Type != "document" {
			respond.Error(w, http.StatusBadRequest, "field does not support document collaboration")
			return content.Entry{}, schema.FieldDefinition{}, "", false
		}
		locale := ""
		if field.Localized {
			locale = strings.TrimSpace(r.URL.Query().Get("locale"))
			if locale == "" {
				locale = strings.TrimSpace(entry.Locale)
			}
			if locale == "" {
				locale = strings.TrimSpace(entry.DefaultLocale)
			}
		}
		return entry, field, locale, true
	}

	respond.Error(w, http.StatusNotFound, "field not found")
	return content.Entry{}, schema.FieldDefinition{}, "", false
}

func (h *CollaborationHandler) canWriteDocumentSession(ctx context.Context, access permissions.SpaceAccess, entry content.Entry) bool {
	if access.ReadOnly {
		return false
	}
	roleDef, err := h.permissions.ResolveRoleDefinition(ctx, access.SpaceID, access.Role)
	if err != nil {
		roleDef = permissions.RoleDefinition{
			Name:         access.Role,
			Capabilities: access.Capabilities,
		}
	}
	return canMutateEntry(access, roleDef, entry.Collection, entry, entry.Status)
}

func snapshotTimestamp(snapshot collaboration.Snapshot) time.Time {
	if len(snapshot.Activity) > 0 {
		return snapshot.Activity[0].Timestamp
	}
	return time.Now().UTC()
}
