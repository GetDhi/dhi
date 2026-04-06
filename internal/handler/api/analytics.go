package api

import (
	"net/http"

	"dhi/internal/analytics"
	"dhi/internal/auth"
	"dhi/internal/permissions"
	"dhi/internal/respond"
)

type AnalyticsHandler struct {
	auth        *auth.Service
	analytics   *analytics.Service
	permissions *permissions.Service
}

func NewAnalyticsHandler(authService *auth.Service, analyticsService *analytics.Service, permissionsService *permissions.Service) *AnalyticsHandler {
	return &AnalyticsHandler{
		auth:        authService,
		analytics:   analyticsService,
		permissions: permissionsService,
	}
}

func (h *AnalyticsHandler) Overview(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if !access.Capabilities.ReadAdmin {
		respond.Error(w, http.StatusForbidden, "analytics access denied")
		return
	}

	overview, err := h.analytics.Overview(r.Context(), access.SpaceID, r.URL.Query().Get("period"))
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to load analytics")
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"overview": overview,
	})
}
