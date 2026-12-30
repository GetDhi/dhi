package api

import (
	"errors"
	"net/http"
	"strings"

	"dhi/internal/auth"
	"dhi/internal/permissions"
	"dhi/internal/respond"
)

type Actor struct {
	User   *auth.User
	APIKey *permissions.APIKey
}

func (a Actor) UserID() string {
	if a.User != nil {
		return a.User.ID
	}
	if a.APIKey != nil {
		return a.APIKey.CreatedBy
	}
	return ""
}

func (a Actor) IsUser() bool {
	return a.User != nil
}

func requireActor(w http.ResponseWriter, r *http.Request, authService *auth.Service, permissionsService *permissions.Service) (Actor, bool) {
	if token := bearerToken(r); token != "" {
		key, err := permissionsService.AuthenticateAPIKey(r.Context(), token)
		if err != nil {
			switch {
			case errors.Is(err, permissions.ErrUnauthorized):
				respond.Error(w, http.StatusUnauthorized, "invalid api key")
			default:
				respond.Error(w, http.StatusInternalServerError, "failed to authenticate api key")
			}
			return Actor{}, false
		}
		if err := authService.CheckSpaceOrganization(r.Context(), key.SpaceID); err != nil {
			respond.Error(w, http.StatusForbidden, "API key belongs to a different organization or this address is not configured")
			return Actor{}, false
		}
		return Actor{APIKey: &key}, true
	}

	user, err := authService.CurrentUser(r.Context(), authService.TokenFromRequest(r))
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrUnauthorized):
			respond.Error(w, http.StatusUnauthorized, "authentication required")
		default:
			respond.Error(w, http.StatusInternalServerError, "failed to load current user")
		}
		return Actor{}, false
	}
	return Actor{User: &user}, true
}

func requireUserActor(w http.ResponseWriter, r *http.Request, authService *auth.Service) (auth.User, bool) {
	user, err := authService.CurrentUser(r.Context(), authService.TokenFromRequest(r))
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrUnauthorized):
			respond.Error(w, http.StatusUnauthorized, "authentication required")
		default:
			respond.Error(w, http.StatusInternalServerError, "failed to load current user")
		}
		return auth.User{}, false
	}
	return user, true
}

func resolveSpaceAccess(w http.ResponseWriter, r *http.Request, permissionsService *permissions.Service, actor Actor) (permissions.SpaceAccess, bool) {
	spaceSlug := r.PathValue("space")
	if actor.User != nil {
		access, err := permissionsService.ResolveUserAccess(r.Context(), actor.User.ID, spaceSlug)
		if err != nil {
			switch {
			case errors.Is(err, permissions.ErrForbidden):
				respond.Error(w, http.StatusForbidden, "space access denied")
			default:
				respond.Error(w, http.StatusInternalServerError, "failed to resolve space access")
			}
			return permissions.SpaceAccess{}, false
		}
		return access, true
	}

	access, err := permissionsService.ResolveAPIKeyAccess(r.Context(), *actor.APIKey, spaceSlug)
	if err != nil {
		switch {
		case errors.Is(err, permissions.ErrForbidden):
			respond.Error(w, http.StatusForbidden, "space access denied")
		default:
			respond.Error(w, http.StatusInternalServerError, "failed to resolve api key access")
		}
		return permissions.SpaceAccess{}, false
	}
	return access, true
}

func bearerToken(r *http.Request) string {
	value := strings.TrimSpace(r.Header.Get("Authorization"))
	if value == "" {
		return ""
	}
	if !strings.HasPrefix(strings.ToLower(value), "bearer ") {
		return ""
	}
	return strings.TrimSpace(value[len("Bearer "):])
}
