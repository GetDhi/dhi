package api

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"dhi/internal/auth"
	"dhi/internal/automation"
	"dhi/internal/permissions"
	"dhi/internal/respond"
)

type AutomationHandler struct {
	auth        *auth.Service
	automation  *automation.Service
	permissions *permissions.Service
}

func NewAutomationHandler(authService *auth.Service, automationService *automation.Service, permissionsService *permissions.Service) *AutomationHandler {
	return &AutomationHandler{
		auth:        authService,
		automation:  automationService,
		permissions: permissionsService,
	}
}

func (h *AutomationHandler) ListWebhooks(w http.ResponseWriter, r *http.Request) {
	access, ok := h.requireAccess(w, r)
	if !ok {
		return
	}
	if !access.Capabilities.ManageAutomation {
		respond.Error(w, http.StatusForbidden, "automation access denied")
		return
	}
	webhooks, err := h.automation.ListWebhooks(r.Context(), r.PathValue("space"))
	if err != nil {
		respond.Error(w, statusForAutomationError(err), "failed to list webhooks")
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"webhooks": webhooks, "role": access.Role})
}

func (h *AutomationHandler) Catalog(w http.ResponseWriter, r *http.Request) {
	access, ok := h.requireAccess(w, r)
	if !ok {
		return
	}
	if !access.Capabilities.ManageAutomation {
		respond.Error(w, http.StatusForbidden, "automation access denied")
		return
	}
	actionCatalog, err := h.extensionActionCatalog(r.Context(), r.PathValue("space"))
	if err != nil {
		respond.Error(w, statusForAutomationError(err), "failed to load automation catalog")
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{
		"events": automation.EventCatalog(),
		"trigger_types": []map[string]string{
			{"value": "event", "label": "Event", "description": "Triggered by a system event."},
			{"value": "schedule", "label": "Schedule", "description": "Runs on a cron schedule."},
		},
		"step_types": append([]map[string]any{
			{"value": "http_request", "label": "HTTP Request", "description": "Send an HTTP request to an external URL."},
			{"value": "send_email", "label": "Send Email", "description": "Send an email notification."},
			{"value": "log", "label": "Log Message", "description": "Write to the audit log."},
		}, actionCatalog...),
	})
}

func (h *AutomationHandler) extensionActionCatalog(ctx context.Context, spaceSlug string) ([]map[string]any, error) {
	definitions, err := h.automation.EnabledActionTypes(ctx, spaceSlug)
	if err != nil {
		return nil, err
	}
	items := make([]map[string]any, 0, len(definitions))
	for _, definition := range definitions {
		items = append(items, map[string]any{
			"value":         definition.Key,
			"label":         definition.Name,
			"description":   definition.Description,
			"handler":       definition.Handler,
			"category":      definition.Category,
			"config_fields": definition.ConfigFields,
			"defaults":      definition.Defaults,
		})
	}
	return items, nil
}

func (h *AutomationHandler) CreateWebhook(w http.ResponseWriter, r *http.Request) {
	access, ok := h.requireWriteAccess(w, r)
	if !ok {
		return
	}
	var input automation.CreateWebhookInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	webhook, err := h.automation.CreateWebhook(r.Context(), r.PathValue("space"), input)
	if err != nil {
		respond.Error(w, statusForAutomationError(err), err.Error())
		return
	}
	_ = h.automation.LogAudit(r.Context(), access.SpaceID, access.UserID, "webhook.created", "webhook", webhook.ID, map[string]any{"name": webhook.Name})
	respond.JSON(w, http.StatusCreated, map[string]any{"webhook": webhook, "role": access.Role})
}

func (h *AutomationHandler) UpdateWebhook(w http.ResponseWriter, r *http.Request) {
	access, ok := h.requireWriteAccess(w, r)
	if !ok {
		return
	}
	var input automation.UpdateWebhookInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	webhook, err := h.automation.UpdateWebhook(r.Context(), r.PathValue("space"), r.PathValue("webhook"), input)
	if err != nil {
		respond.Error(w, statusForAutomationError(err), err.Error())
		return
	}
	_ = h.automation.LogAudit(r.Context(), access.SpaceID, access.UserID, "webhook.updated", "webhook", webhook.ID, map[string]any{"name": webhook.Name, "enabled": webhook.Enabled})
	respond.JSON(w, http.StatusOK, map[string]any{"webhook": webhook, "role": access.Role})
}

func (h *AutomationHandler) DeleteWebhook(w http.ResponseWriter, r *http.Request) {
	access, ok := h.requireWriteAccess(w, r)
	if !ok {
		return
	}
	if err := h.automation.DeleteWebhook(r.Context(), r.PathValue("space"), r.PathValue("webhook")); err != nil {
		respond.Error(w, statusForAutomationError(err), err.Error())
		return
	}
	_ = h.automation.LogAudit(r.Context(), access.SpaceID, access.UserID, "webhook.deleted", "webhook", r.PathValue("webhook"), map[string]any{})
	respond.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *AutomationHandler) ListWebhookLogs(w http.ResponseWriter, r *http.Request) {
	access, ok := h.requireAccess(w, r)
	if !ok {
		return
	}
	if !access.Capabilities.ManageAutomation {
		respond.Error(w, http.StatusForbidden, "automation access denied")
		return
	}
	logs, err := h.automation.ListWebhookLogs(r.Context(), r.PathValue("space"), r.PathValue("webhook"), historyQuery(r))
	if err != nil {
		respond.Error(w, statusForAutomationError(err), "failed to list webhook logs")
		return
	}
	respond.JSON(w, http.StatusOK, logs)
}

func (h *AutomationHandler) TestWebhook(w http.ResponseWriter, r *http.Request) {
	access, ok := h.requireWriteAccess(w, r)
	if !ok {
		return
	}
	if err := h.automation.TestWebhook(r.Context(), r.PathValue("space"), r.PathValue("webhook")); err != nil {
		respond.Error(w, statusForAutomationError(err), err.Error())
		return
	}
	_ = h.automation.LogAudit(r.Context(), access.SpaceID, access.UserID, "webhook.tested", "webhook", r.PathValue("webhook"), map[string]any{})
	respond.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *AutomationHandler) ListFlows(w http.ResponseWriter, r *http.Request) {
	access, ok := h.requireAccess(w, r)
	if !ok {
		return
	}
	if !access.Capabilities.ManageAutomation {
		respond.Error(w, http.StatusForbidden, "automation access denied")
		return
	}
	flows, err := h.automation.ListFlows(r.Context(), r.PathValue("space"))
	if err != nil {
		respond.Error(w, statusForAutomationError(err), "failed to list flows")
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"flows": flows})
}

func (h *AutomationHandler) CreateFlow(w http.ResponseWriter, r *http.Request) {
	access, ok := h.requireWriteAccess(w, r)
	if !ok {
		return
	}
	var input automation.CreateFlowInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	flow, err := h.automation.CreateFlow(r.Context(), r.PathValue("space"), input)
	if err != nil {
		respond.Error(w, statusForAutomationError(err), err.Error())
		return
	}
	_ = h.automation.LogAudit(r.Context(), access.SpaceID, access.UserID, "flow.created", "flow", flow.ID, map[string]any{"name": flow.Name})
	h.automation.EmitEvent(r.Context(), automation.Event{
		Name:      "flow.created",
		Timestamp: flow.CreatedAt,
		SpaceID:   access.SpaceID,
		Data: automation.EventPayload("flow", flow.ID, map[string]any{
			"flow": map[string]any{
				"id":             flow.ID,
				"name":           flow.Name,
				"trigger_type":   flow.TriggerType,
				"trigger_config": flow.TriggerConfig,
				"enabled":        flow.Enabled,
				"steps_count":    len(flow.Steps),
			},
		}),
	})
	respond.JSON(w, http.StatusCreated, map[string]any{"flow": flow})
}

func (h *AutomationHandler) UpdateFlow(w http.ResponseWriter, r *http.Request) {
	access, ok := h.requireWriteAccess(w, r)
	if !ok {
		return
	}
	var input automation.CreateFlowInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	flow, err := h.automation.UpdateFlow(r.Context(), r.PathValue("space"), r.PathValue("flow"), input)
	if err != nil {
		respond.Error(w, statusForAutomationError(err), err.Error())
		return
	}
	_ = h.automation.LogAudit(r.Context(), access.SpaceID, access.UserID, "flow.updated", "flow", flow.ID, map[string]any{"name": flow.Name, "enabled": flow.Enabled})
	respond.JSON(w, http.StatusOK, map[string]any{"flow": flow})
}

func (h *AutomationHandler) DeleteFlow(w http.ResponseWriter, r *http.Request) {
	access, ok := h.requireWriteAccess(w, r)
	if !ok {
		return
	}
	if err := h.automation.DeleteFlow(r.Context(), r.PathValue("space"), r.PathValue("flow")); err != nil {
		respond.Error(w, statusForAutomationError(err), err.Error())
		return
	}
	_ = h.automation.LogAudit(r.Context(), access.SpaceID, access.UserID, "flow.deleted", "flow", r.PathValue("flow"), map[string]any{})
	respond.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *AutomationHandler) ListFlowRuns(w http.ResponseWriter, r *http.Request) {
	access, ok := h.requireAccess(w, r)
	if !ok {
		return
	}
	if !access.Capabilities.ManageAutomation {
		respond.Error(w, http.StatusForbidden, "automation access denied")
		return
	}
	runs, err := h.automation.ListFlowRuns(r.Context(), r.PathValue("space"), r.PathValue("flow"), historyQuery(r))
	if err != nil {
		respond.Error(w, statusForAutomationError(err), "failed to list flow runs")
		return
	}
	respond.JSON(w, http.StatusOK, runs)
}

func (h *AutomationHandler) ListAuditLogs(w http.ResponseWriter, r *http.Request) {
	access, ok := h.requireAccess(w, r)
	if !ok {
		return
	}
	if !access.Capabilities.ViewAuditLogs {
		respond.Error(w, http.StatusForbidden, "automation access denied")
		return
	}
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit == 0 {
		limit = 25
	}
	logs, err := h.automation.ListAuditLogs(r.Context(), r.PathValue("space"), automation.AuditLogQuery{Page: page, Limit: limit, Search: r.URL.Query().Get("search"), Action: r.URL.Query().Get("action"), Resource: r.URL.Query().Get("resource")})
	if err != nil {
		respond.Error(w, statusForAutomationError(err), "failed to list audit logs")
		return
	}
	respond.JSON(w, http.StatusOK, logs)
}

func (h *AutomationHandler) requireAccess(w http.ResponseWriter, r *http.Request) (permissions.SpaceAccess, bool) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return permissions.SpaceAccess{}, false
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return permissions.SpaceAccess{}, false
	}
	if !access.Capabilities.ManageAutomation && !access.Capabilities.ViewAuditLogs && !access.Capabilities.ReadAdmin {
		respond.Error(w, http.StatusForbidden, "automation access denied")
		return permissions.SpaceAccess{}, false
	}
	return access, true
}

func (h *AutomationHandler) requireWriteAccess(w http.ResponseWriter, r *http.Request) (permissions.SpaceAccess, bool) {
	access, ok := h.requireAccess(w, r)
	if !ok {
		return permissions.SpaceAccess{}, false
	}
	if access.ReadOnly || !access.Capabilities.ManageAutomation {
		respond.Error(w, http.StatusForbidden, "automation access denied")
		return permissions.SpaceAccess{}, false
	}
	return access, true
}

func statusForAutomationError(err error) int {
	switch {
	case errors.Is(err, automation.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, automation.ErrInvalid):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}

func historyQuery(r *http.Request) automation.HistoryQuery {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	return automation.HistoryQuery{Page: page, Limit: limit}
}
