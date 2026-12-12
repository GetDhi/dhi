package api

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strconv"
	"strings"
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
	comments, presentation, err := h.communications.PublicListComments(r.Context(), r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"))
	if err != nil {
		respond.Error(w, statusForCommunicationsError(err), "failed to list comments")
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"comments": comments, "presentation": presentation})
}

func (h *CommunicationsHandler) PublicCreateComment(w http.ResponseWriter, r *http.Request) {
	var input communications.CreateCommentInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	var author communications.PublicCommentAuthor
	if token := h.auth.TokenFromRequest(r); token != "" {
		if user, err := h.auth.CurrentUser(r.Context(), token); err == nil {
			author = communications.PublicCommentAuthor{
				UserID: user.ID,
				Email:  user.Email,
				Name:   user.Name,
			}
		}
	}
	result, err := h.communications.CreatePublicComment(r.Context(), r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), input, author, communications.PublicCommentRequest{
		IP:        commentClientIP(r),
		UserAgent: r.UserAgent(),
	})
	if err != nil {
		respond.Error(w, statusForCommunicationsError(err), err.Error())
		return
	}
	comment := result.Comment
	respond.JSON(w, http.StatusCreated, map[string]any{"comment": comment})
	if result.Policy.EmitAutomationEvents {
		h.emitEvent(comment.SpaceID, "comment.created", automation.EventPayload("comment", comment.ID, map[string]any{
			"comment":    comment,
			"collection": r.PathValue("collection"),
			"entry":      r.PathValue("entry"),
			"source":     "public",
		}))
	}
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
	h.emitEvent(subscriber.SpaceID, "subscriber.added", automation.EventPayload("subscriber", subscriber.ID, map[string]any{
		"subscriber": subscriber,
		"source":     "public",
	}))
}

func (h *CommunicationsHandler) PublicUnsubscribe(w http.ResponseWriter, r *http.Request) {
	subscriber, err := h.communications.Unsubscribe(r.Context(), r.URL.Query().Get("token"))
	if err != nil {
		respond.Error(w, statusForCommunicationsError(err), err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	h.emitEvent(subscriber.SpaceID, "subscriber.unsubscribed", automation.EventPayload("subscriber", subscriber.ID, map[string]any{
		"subscriber": subscriber,
		"source":     "public",
	}))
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
	if !access.Capabilities.ModerateComments && !access.Capabilities.ReadAdmin {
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

func (h *CommunicationsHandler) ListModerationComments(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if !access.Capabilities.ModerateComments && !access.Capabilities.ReadAdmin {
		respond.Error(w, http.StatusForbidden, "communications access denied")
		return
	}
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	result, err := h.communications.ListCommentsForModeration(
		r.Context(),
		r.PathValue("space"),
		r.URL.Query().Get("status"),
		r.URL.Query().Get("search"), page, limit,
	)
	if err != nil {
		respond.Error(w, statusForCommunicationsError(err), "failed to list comments")
		return
	}
	respond.JSON(w, http.StatusOK, result)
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
	if access.ReadOnly || !access.Capabilities.ModerateComments {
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
		h.emitEvent(comment.SpaceID, "comment.approved", automation.EventPayload("comment", comment.ID, map[string]any{"comment": comment}))
	} else if comment.Status == "rejected" {
		h.emitEvent(comment.SpaceID, "comment.rejected", automation.EventPayload("comment", comment.ID, map[string]any{"comment": comment}))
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
	if !access.Capabilities.ManageSubscribers {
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

func (h *CommunicationsHandler) ImportSubscribers(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.Capabilities.ManageSubscribers {
		respond.Error(w, http.StatusForbidden, "communications access denied")
		return
	}
	var input communications.ImportSubscribersInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	result, err := h.communications.ImportSubscribers(r.Context(), r.PathValue("space"), input)
	if err != nil {
		respond.Error(w, statusForCommunicationsError(err), err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"result": result})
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
	if access.ReadOnly || !access.Capabilities.SendNewsletters {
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
	if issue.ScheduledAt != nil && issue.SentAt == nil {
		h.emitEvent(issue.SpaceID, "newsletter.scheduled", automation.EventPayload("newsletter_issue", issue.ID, map[string]any{
			"issue": issue,
		}))
	}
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
	if !access.Capabilities.ManageSubscribers && !access.Capabilities.SendNewsletters {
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

func (h *CommunicationsHandler) ListIssueDeliveries(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if !access.Capabilities.ManageSubscribers && !access.Capabilities.SendNewsletters {
		respond.Error(w, http.StatusForbidden, "communications access denied")
		return
	}
	issue, err := h.communications.GetIssue(r.Context(), r.PathValue("space"), r.PathValue("issue"))
	if err != nil {
		respond.Error(w, statusForCommunicationsError(err), "failed to load newsletter issue")
		return
	}
	deliveries, err := h.communications.ListIssueDeliveries(r.Context(), r.PathValue("space"), r.PathValue("issue"))
	if err != nil {
		respond.Error(w, statusForCommunicationsError(err), "failed to list newsletter deliveries")
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"issue": issue, "deliveries": deliveries})
}

func statusForCommunicationsError(err error) int {
	switch {
	case errors.Is(err, communications.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, communications.ErrForbidden):
		return http.StatusForbidden
	case errors.Is(err, communications.ErrRateLimited):
		return http.StatusTooManyRequests
	case errors.Is(err, communications.ErrInvalid):
		return http.StatusBadRequest
	default:
		return http.StatusBadRequest
	}
}

func commentClientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil {
		return host
	}
	return strings.TrimSpace(r.RemoteAddr)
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

func (h *CommunicationsHandler) BulkModerateComments(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.Capabilities.ModerateComments {
		respond.Error(w, http.StatusForbidden, "communications access denied")
		return
	}
	var input struct {
		IDs    []string `json:"ids"`
		Status string   `json:"status"`
	}
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	comments, err := h.communications.BulkModerateComments(r.Context(), r.PathValue("space"), input.IDs, input.Status)
	if err != nil {
		respond.Error(w, statusForCommunicationsError(err), err.Error())
		return
	}
	for _, comment := range comments {
		h.emitEvent(comment.SpaceID, "comment."+comment.Status, automation.EventPayload("comment", comment.ID, map[string]any{"comment": comment}))
	}
	respond.JSON(w, http.StatusOK, map[string]any{"comments": comments, "updated": len(comments)})
}
