package api

import (
	"errors"
	"net/http"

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
	webhooks, err := h.automation.ListWebhooks(r.Context(), r.PathValue("space"))
	if err != nil {
		respond.Error(w, statusForAutomationError(err), "failed to list webhooks")
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"webhooks": webhooks, "role": access.Role})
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

func (h *AutomationHandler) ListWebhookLogs(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireAccess(w, r); !ok {
		return
	}
	logs, err := h.automation.ListWebhookLogs(r.Context(), r.PathValue("space"), r.PathValue("webhook"))
	if err != nil {
		respond.Error(w, statusForAutomationError(err), "failed to list webhook logs")
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"logs": logs})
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
	if _, ok := h.requireAccess(w, r); !ok {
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
	respond.JSON(w, http.StatusCreated, map[string]any{"flow": flow})
}

func (h *AutomationHandler) ListFlowRuns(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireAccess(w, r); !ok {
		return
	}
	runs, err := h.automation.ListFlowRuns(r.Context(), r.PathValue("space"), r.PathValue("flow"))
	if err != nil {
		respond.Error(w, statusForAutomationError(err), "failed to list flow runs")
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"runs": runs})
}

func (h *AutomationHandler) ListAuditLogs(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireAccess(w, r); !ok {
		return
	}
	logs, err := h.automation.ListAuditLogs(r.Context(), r.PathValue("space"))
	if err != nil {
		respond.Error(w, statusForAutomationError(err), "failed to list audit logs")
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"logs": logs})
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
	if !permissions.CanReadSpace(access.Role) {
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
	if access.ReadOnly || !permissions.CanManageSite(access.Role) {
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
		return http.StatusBadRequest
	}
}
