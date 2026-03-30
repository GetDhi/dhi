package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"dhi/internal/auth"
	"dhi/internal/automation"
	"dhi/internal/communications"
	"dhi/internal/permissions"
	"dhi/internal/respond"
)

type CommunicationsHandler struct {
	auth           *auth.Service
	automation     *automation.Service
	communications *communications.Service
	permissions    *permissions.Service
}

func NewCommunicationsHandler(authService *auth.Service, automationService *automation.Service, communicationsService *communications.Service, permissionsService *permissions.Service) *CommunicationsHandler {
	return &CommunicationsHandler{
		auth:           authService,
		automation:     automationService,
		communications: communicationsService,
		permissions:    permissionsService,
	}
}

func (h *CommunicationsHandler) PublicListComments(w http.ResponseWriter, r *http.Request) {
	comments, err := h.communications.ListComments(r.Context(), r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), false)
	if err != nil {
		respond.Error(w, statusForCommunicationsError(err), "failed to list comments")
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"comments": comments})
}

func (h *CommunicationsHandler) PublicCreateComment(w http.ResponseWriter, r *http.Request) {
	var input communications.CreateCommentInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	comment, err := h.communications.CreateComment(r.Context(), r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), input)
	if err != nil {
		respond.Error(w, statusForCommunicationsError(err), err.Error())
		return
	}
	respond.JSON(w, http.StatusCreated, map[string]any{"comment": comment})
	h.emitEvent(comment.SpaceID, "comment.created", map[string]any{"comment": comment})
}

func (h *CommunicationsHandler) PublicSubscribe(w http.ResponseWriter, r *http.Request) {
	var input communications.CreateSubscriberInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	subscriber, err := h.communications.Subscribe(r.Context(), r.PathValue("space"), input)
	if err != nil {
		respond.Error(w, statusForCommunicationsError(err), err.Error())
		return
	}
	respond.JSON(w, http.StatusCreated, map[string]any{"subscriber": subscriber})
	h.emitEvent(subscriber.SpaceID, "subscriber.added", map[string]any{"subscriber": subscriber})
}

func (h *CommunicationsHandler) PublicUnsubscribe(w http.ResponseWriter, r *http.Request) {
	if err := h.communications.Unsubscribe(r.Context(), r.URL.Query().Get("token")); err != nil {
		respond.Error(w, statusForCommunicationsError(err), err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *CommunicationsHandler) ListComments(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if !permissions.CanReadEntries(access.Role) {
		respond.Error(w, http.StatusForbidden, "communications access denied")
		return
	}
	comments, err := h.communications.ListComments(r.Context(), r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), true)
	if err != nil {
		respond.Error(w, statusForCommunicationsError(err), "failed to list comments")
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"comments": comments})
}

func (h *CommunicationsHandler) ModerateComment(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !permissions.CanPublishEntries(access.Role) {
		respond.Error(w, http.StatusForbidden, "communications access denied")
		return
	}
	var input struct {
		Status string `json:"status"`
	}
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	comment, err := h.communications.ModerateComment(r.Context(), r.PathValue("space"), r.PathValue("comment"), input.Status)
	if err != nil {
		respond.Error(w, statusForCommunicationsError(err), err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"comment": comment})
	if comment.Status == "approved" {
		h.emitEvent(comment.SpaceID, "comment.approved", map[string]any{"comment": comment})
	}
}

func (h *CommunicationsHandler) ListSubscribers(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if !permissions.CanReadEntries(access.Role) {
		respond.Error(w, http.StatusForbidden, "communications access denied")
		return
	}
	subscribers, err := h.communications.ListSubscribers(r.Context(), r.PathValue("space"))
	if err != nil {
		respond.Error(w, statusForCommunicationsError(err), "failed to list subscribers")
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"subscribers": subscribers})
}

func (h *CommunicationsHandler) SendNewsletter(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !permissions.CanPublishEntries(access.Role) {
		respond.Error(w, http.StatusForbidden, "communications access denied")
		return
	}
	var input communications.SendNewsletterInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	issue, err := h.communications.SendNewsletter(r.Context(), access.UserID, r.PathValue("space"), input)
	if err != nil {
		respond.Error(w, statusForCommunicationsError(err), err.Error())
		return
	}
	respond.JSON(w, http.StatusCreated, map[string]any{"issue": issue})
}

func (h *CommunicationsHandler) ListIssues(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if !permissions.CanReadEntries(access.Role) {
		respond.Error(w, http.StatusForbidden, "communications access denied")
		return
	}
	issues, err := h.communications.ListIssues(r.Context(), r.PathValue("space"))
	if err != nil {
		respond.Error(w, statusForCommunicationsError(err), "failed to list newsletter issues")
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"issues": issues})
}

func statusForCommunicationsError(err error) int {
	switch {
	case errors.Is(err, communications.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, communications.ErrInvalid):
		return http.StatusBadRequest
	default:
		return http.StatusBadRequest
	}
}

func (h *CommunicationsHandler) emitEvent(spaceID, name string, data map[string]any) {
	if h.automation == nil || spaceID == "" {
		return
	}
	h.automation.EmitEvent(context.Background(), automation.Event{
		Name:      name,
		Timestamp: time.Now().UTC(),
		SpaceID:   spaceID,
		Data:      data,
	})
}
