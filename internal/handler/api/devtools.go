package api

import (
	"dhi/internal/auth"
	"dhi/internal/permissions"
	"dhi/internal/respond"
	"net/http"
)

// DeveloperAccess applies the same site membership and MFA checks as other admin APIs.
func DeveloperAccess(authService *auth.Service, permissionService *permissions.Service, audit bool, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		actor, ok := requireActor(w, r, authService, permissionService)
		if !ok {
			return
		}
		access, ok := resolveSpaceAccess(w, r, permissionService, actor)
		if !ok {
			return
		}
		if !access.Capabilities.ReadAdmin || (audit && !access.Capabilities.ViewAuditLogs) {
			respond.Error(w, http.StatusForbidden, "developer tools access denied")
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		next(w, r)
	}
}
