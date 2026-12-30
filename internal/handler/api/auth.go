package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"

	"dhi/internal/auth"
	"dhi/internal/mail"
	"dhi/internal/respond"
)

type AuthHandler struct {
	service *auth.Service
	mail    *mail.Service
}

func NewAuthHandler(service *auth.Service, mailService *mail.Service) *AuthHandler {
	return &AuthHandler{service: service, mail: mailService}
}

// Slug collisions are actionable input errors, including when wrapped by the service.
func respondOrganizationCreateError(w http.ResponseWriter, err error, kind string) {
	var pgError *pgconn.PgError
	if errors.As(err, &pgError) && pgError.Code == "23505" &&
		(pgError.ConstraintName == "organizations_slug_key" || pgError.ConstraintName == "organization_templates_organization_slug_idx") {
		respond.Error(w, http.StatusConflict, "This "+kind+" slug is already in use. Choose another slug.")
		return
	}
	respond.Error(w, http.StatusBadRequest, err.Error())
}

func (h *AuthHandler) ListOrganizations(w http.ResponseWriter, r *http.Request) {
	organizations, err := h.service.ListOrganizations(r.Context(), h.service.TokenFromRequest(r))
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrUnauthorized):
			respond.Error(w, http.StatusUnauthorized, "authentication required")
		default:
			respond.Error(w, http.StatusInternalServerError, "failed to load organizations")
		}
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"organizations": organizations,
	})
}

func (h *AuthHandler) UpdateOrganization(w http.ResponseWriter, r *http.Request) {
	var input auth.UpdateOrganizationInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	organization, err := h.service.UpdateOrganization(r.Context(), h.service.TokenFromRequest(r), input)
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrUnauthorized):
			respond.Error(w, http.StatusUnauthorized, "organization access denied")
		default:
			respond.Error(w, http.StatusBadRequest, err.Error())
		}
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"organization": organization,
	})
}

func (h *AuthHandler) CreateOrganization(w http.ResponseWriter, r *http.Request) {
	var input auth.CreateOrganizationInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	user, sessionToken, err := h.service.CreateOrganizationFromCurrentUser(r.Context(), h.service.TokenFromRequest(r), input, r)
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrUnauthorized):
			respond.Error(w, http.StatusUnauthorized, "organization access denied")
		default:
			respondOrganizationCreateError(w, err, "organization")
		}
		return
	}

	h.finishOrganizationCreation(w, r, user, sessionToken)
}

func (h *AuthHandler) ListOrganizationTemplates(w http.ResponseWriter, r *http.Request) {
	templates, err := h.service.ListOrganizationTemplates(r.Context(), h.service.TokenFromRequest(r))
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrUnauthorized):
			respond.Error(w, http.StatusUnauthorized, "organization access denied")
		default:
			respond.Error(w, http.StatusInternalServerError, "failed to load organization templates")
		}
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"templates": templates,
	})
}

func (h *AuthHandler) CreateOrganizationTemplate(w http.ResponseWriter, r *http.Request) {
	var input auth.CreateOrganizationTemplateInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	template, err := h.service.CreateOrganizationTemplate(r.Context(), h.service.TokenFromRequest(r), input)
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrUnauthorized):
			respond.Error(w, http.StatusUnauthorized, "organization access denied")
		default:
			respondOrganizationCreateError(w, err, "template")
		}
		return
	}

	respond.JSON(w, http.StatusCreated, map[string]any{
		"template": template,
	})
}

func (h *AuthHandler) CreateOrganizationFromTemplate(w http.ResponseWriter, r *http.Request) {
	var input auth.CreateOrganizationFromTemplateInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	user, sessionToken, err := h.service.CreateOrganizationFromTemplate(
		r.Context(),
		h.service.TokenFromRequest(r),
		r.PathValue("template"),
		input,
		r,
	)
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrUnauthorized):
			respond.Error(w, http.StatusUnauthorized, "organization access denied")
		default:
			respondOrganizationCreateError(w, err, "organization")
		}
		return
	}

	h.finishOrganizationCreation(w, r, user, sessionToken)
}

func (h *AuthHandler) DuplicateOrganization(w http.ResponseWriter, r *http.Request) {
	var input auth.DuplicateOrganizationInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	user, sessionToken, err := h.service.DuplicateOrganization(r.Context(), h.service.TokenFromRequest(r), input, r)
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrUnauthorized):
			respond.Error(w, http.StatusUnauthorized, "organization access denied")
		default:
			respondOrganizationCreateError(w, err, "organization")
		}
		return
	}

	h.finishOrganizationCreation(w, r, user, sessionToken)
}

func (h *AuthHandler) SetupStatus(w http.ResponseWriter, r *http.Request) {
	required, err := h.service.SetupRequired(r.Context())
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to load setup status")
		return
	}

	respond.JSON(w, http.StatusOK, map[string]bool{
		"setup_required": required,
	})
}

func (h *AuthHandler) Setup(w http.ResponseWriter, r *http.Request) {
	var input auth.SetupInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	user, token, err := h.service.CreateInitialUser(r.Context(), input, r)
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrSetupAlreadyComplete):
			respond.Error(w, http.StatusConflict, "initial setup is already complete")
		default:
			respond.Error(w, http.StatusBadRequest, err.Error())
		}
		return
	}

	cookie, err := h.service.SessionCookieForContext(r.Context(), token)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to create session cookie")
		return
	}
	if err := h.service.SetSessionCookies(w, r, cookie); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	respond.JSON(w, http.StatusCreated, map[string]any{
		"user": user,
	})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var input auth.LoginInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	user, token, err := h.service.Login(r.Context(), input, r)
	if err != nil {
		var mfaErr *auth.MFAChallengeRequiredError
		switch {
		case errors.As(err, &mfaErr):
			respond.JSON(w, http.StatusAccepted, map[string]any{
				"mfa_required":    true,
				"challenge_token": mfaErr.ChallengeToken,
			})
		case errors.Is(err, auth.ErrMFAEnrollmentRequired):
			var enrollErr *auth.MFAEnrollmentRequiredError
			if errors.As(err, &enrollErr) {
				respond.JSON(w, http.StatusAccepted, map[string]any{
					"mfa_enrollment_required": true,
					"enrollment_token":        enrollErr.EnrollmentToken,
				})
				return
			}
			respond.Error(w, http.StatusForbidden, "multi-factor authentication enrollment is required")
		case errors.Is(err, auth.ErrUnauthorized):
			respond.Error(w, http.StatusUnauthorized, "organization is required or invalid")
		case errors.Is(err, auth.ErrInvalidCredentials):
			respond.Error(w, http.StatusUnauthorized, "invalid credentials")
		default:
			respond.Error(w, http.StatusInternalServerError, "failed to create session")
		}
		return
	}

	cookie, err := h.service.SessionCookieForContext(r.Context(), token)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to create session cookie")
		return
	}
	if err := h.service.SetSessionCookies(w, r, cookie); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{
		"user": user,
	})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if err := h.service.LogoutAccounts(w, r, false); err != nil {
		respond.Error(w, 500, "could not sign out")
		return
	}

	respond.JSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	user, err := h.service.CurrentUser(r.Context(), h.service.TokenFromRequest(r))
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrUnauthorized):
			respond.Error(w, http.StatusUnauthorized, "authentication required")
		default:
			respond.Error(w, http.StatusInternalServerError, "failed to load current user")
		}
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"user": user,
	})
}

func (h *AuthHandler) MFAStatus(w http.ResponseWriter, r *http.Request) {
	status, err := h.service.GetMFAStatus(r.Context(), h.service.TokenFromRequest(r))
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrUnauthorized):
			respond.Error(w, http.StatusUnauthorized, "authentication required")
		default:
			respond.Error(w, http.StatusInternalServerError, "failed to load mfa status")
		}
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"mfa": status,
	})
}

func (h *AuthHandler) BeginMFASetup(w http.ResponseWriter, r *http.Request) {
	setup, err := h.service.BeginMFASetup(
		r.Context(),
		h.service.TokenFromRequest(r),
		r.URL.Query().Get("enrollment_token"),
	)
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrUnauthorized):
			respond.Error(w, http.StatusUnauthorized, "authentication required")
		default:
			respond.Error(w, http.StatusBadRequest, err.Error())
		}
		return
	}

	respond.JSON(w, http.StatusCreated, map[string]any{
		"setup": setup,
	})
}

func (h *AuthHandler) MFASetupQRCode(w http.ResponseWriter, r *http.Request) {
	png, err := h.service.MFASetupQRCode(
		r.Context(),
		h.service.TokenFromRequest(r),
		r.URL.Query().Get("enrollment_token"),
		r.URL.Query().Get("setup_token"),
	)
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrUnauthorized):
			respond.Error(w, http.StatusUnauthorized, "invalid or expired mfa setup token")
		default:
			respond.Error(w, http.StatusBadRequest, err.Error())
		}
		return
	}

	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(png)
}

func (h *AuthHandler) EnableMFA(w http.ResponseWriter, r *http.Request) {
	var input auth.MFAEnableInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	user, sessionToken, redirectPath, err := h.service.EnableMFA(r.Context(), h.service.TokenFromRequest(r), input)
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrUnauthorized):
			respond.Error(w, http.StatusUnauthorized, "invalid or expired mfa setup token")
		default:
			respond.Error(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	if sessionToken != "" {
		cookie, err := h.service.SessionCookieForContext(r.Context(), sessionToken)
		if err != nil {
			respond.Error(w, http.StatusInternalServerError, "failed to create session cookie")
			return
		}
		if err := h.service.SetSessionCookies(w, r, cookie); err != nil {
			respond.Error(w, http.StatusBadRequest, err.Error())
			return
		}
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"user":          user,
		"redirect_path": redirectPath,
	})
}

func (h *AuthHandler) DisableMFA(w http.ResponseWriter, r *http.Request) {
	var input auth.MFADisableInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	user, err := h.service.DisableMFA(r.Context(), h.service.TokenFromRequest(r), input)
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrUnauthorized):
			respond.Error(w, http.StatusUnauthorized, "authentication required")
		case errors.Is(err, auth.ErrInvalidCredentials):
			respond.Error(w, http.StatusUnauthorized, "current password is incorrect")
		default:
			respond.Error(w, http.StatusBadRequest, err.Error())
		}
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"user": user,
	})
}

func (h *AuthHandler) VerifyMFA(w http.ResponseWriter, r *http.Request) {
	var input auth.MFALoginVerifyInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	user, sessionToken, err := h.service.VerifyMFALogin(r.Context(), input, r)
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrUnauthorized):
			respond.Error(w, http.StatusUnauthorized, "invalid or expired mfa challenge")
		default:
			respond.Error(w, http.StatusBadRequest, err.Error())
		}
		return
	}

	cookie, err := h.service.SessionCookieForContext(r.Context(), sessionToken)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to create session cookie")
		return
	}
	if err := h.service.SetSessionCookies(w, r, cookie); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{
		"user": user,
	})
}

func (h *AuthHandler) ListOAuthProviders(w http.ResponseWriter, r *http.Request) {
	user, err := h.service.CurrentUser(r.Context(), h.service.TokenFromRequest(r))
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrUnauthorized):
			respond.Error(w, http.StatusUnauthorized, "authentication required")
		default:
			respond.Error(w, http.StatusInternalServerError, "failed to load current user")
		}
		return
	}
	if !user.IsOwner {
		respond.Error(w, http.StatusForbidden, "oauth provider access denied")
		return
	}

	providers, err := h.service.ListOAuthProviders(r.Context(), user.Organization.ID, auth.AddressFromContext(r.Context()).Origin)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to load oauth providers")
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"providers": providers,
	})
}

func (h *AuthHandler) ListEnabledOAuthProviders(w http.ResponseWriter, r *http.Request) {
	org, err := h.service.ResolveOrganizationForRequest(r.Context(), r, r.URL.Query().Get("org"))
	if err != nil {
		respond.Error(w, http.StatusBadRequest, "organization context is required")
		return
	}

	providers, err := h.service.ListEnabledOAuthProviders(r.Context(), org.ID, auth.AddressFromContext(r.Context()).Origin)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to load login providers")
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{
		"providers": providers,
	})
}

func (h *AuthHandler) UpdateOAuthProvider(w http.ResponseWriter, r *http.Request) {
	user, err := h.service.CurrentUser(r.Context(), h.service.TokenFromRequest(r))
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrUnauthorized):
			respond.Error(w, http.StatusUnauthorized, "authentication required")
		default:
			respond.Error(w, http.StatusInternalServerError, "failed to load current user")
		}
		return
	}
	if !user.IsOwner {
		respond.Error(w, http.StatusForbidden, "oauth provider access denied")
		return
	}

	var input auth.UpdateOAuthProviderInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	provider, err := h.service.UpdateOAuthProvider(r.Context(), user.Organization.ID, r.PathValue("provider"), input, auth.AddressFromContext(r.Context()).Origin)
	if err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"provider": provider,
	})
}

func (h *AuthHandler) StartOAuth(w http.ResponseWriter, r *http.Request) {
	provider := r.PathValue("provider")
	flow := strings.TrimSpace(r.URL.Query().Get("flow"))
	org, err := h.service.ResolveOrganizationForRequest(r.Context(), r, r.URL.Query().Get("org"))
	if err != nil {
		respond.Error(w, http.StatusBadRequest, "organization context is required")
		return
	}
	authorizeURL, err := h.service.StartOAuthFlow(r.Context(), org.ID, provider, flow, h.service.TokenFromRequest(r), auth.AddressFromContext(r.Context()).Origin)
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrUnauthorized):
			respond.Error(w, http.StatusUnauthorized, "authentication required")
		default:
			respond.Error(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	http.Redirect(w, r, authorizeURL, http.StatusFound)
}

func (h *AuthHandler) OAuthCallback(w http.ResponseWriter, r *http.Request) {
	provider := r.PathValue("provider")
	if errValue := strings.TrimSpace(r.URL.Query().Get("error")); errValue != "" {
		http.Redirect(w, r, auth.AdminPath(r.Context(), "login?error="+url.QueryEscape(errValue)), http.StatusFound)
		return
	}

	result, err := h.service.CompleteOAuthFlow(
		r.Context(),
		provider,
		r.URL.Query().Get("state"),
		r.URL.Query().Get("code"),
		auth.AddressFromContext(r.Context()).Origin,
		r,
	)
	if err != nil {
		http.Redirect(w, r, auth.AdminPath(r.Context(), "login?error="+url.QueryEscape(err.Error())), http.StatusFound)
		return
	}
	if result.SessionToken != "" {
		cookie, err := h.service.SessionCookieForContext(r.Context(), result.SessionToken)
		if err != nil {
			respond.Error(w, http.StatusInternalServerError, "failed to create session cookie")
			return
		}
		if err := h.service.SetSessionCookies(w, r, cookie); err != nil {
			respond.Error(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	redirectPath := result.RedirectPath
	if strings.TrimSpace(redirectPath) == "" {
		redirectPath = auth.AdminPath(r.Context(), "")
	}
	http.Redirect(w, r, oauthAdminRedirect(redirectPath), http.StatusFound)
}

func (h *AuthHandler) ListLinkedOAuthAccounts(w http.ResponseWriter, r *http.Request) {
	accounts, err := h.service.ListLinkedOAuthAccounts(r.Context(), h.service.TokenFromRequest(r))
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrUnauthorized):
			respond.Error(w, http.StatusUnauthorized, "authentication required")
		default:
			respond.Error(w, http.StatusInternalServerError, "failed to load linked oauth accounts")
		}
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{
		"accounts": accounts,
	})
}

func (h *AuthHandler) UnlinkOAuthAccount(w http.ResponseWriter, r *http.Request) {
	if err := h.service.UnlinkOAuthAccount(r.Context(), h.service.TokenFromRequest(r), r.PathValue("provider")); err != nil {
		switch {
		case errors.Is(err, auth.ErrUnauthorized):
			respond.Error(w, http.StatusUnauthorized, "authentication required")
		default:
			respond.Error(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	respond.JSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}

func (h *AuthHandler) GetSecurityPolicy(w http.ResponseWriter, r *http.Request) {
	user, err := h.service.CurrentUser(r.Context(), h.service.TokenFromRequest(r))
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrUnauthorized):
			respond.Error(w, http.StatusUnauthorized, "authentication required")
		default:
			respond.Error(w, http.StatusInternalServerError, "failed to load current user")
		}
		return
	}
	if !user.IsOwner {
		respond.Error(w, http.StatusForbidden, "security policy access denied")
		return
	}

	policy, err := h.service.GetSecurityPolicyForOrganization(r.Context(), user.Organization.ID)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to load security policy")
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{
		"policy": policy,
	})
}

func (h *AuthHandler) UpdateSecurityPolicy(w http.ResponseWriter, r *http.Request) {
	user, err := h.service.CurrentUser(r.Context(), h.service.TokenFromRequest(r))
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrUnauthorized):
			respond.Error(w, http.StatusUnauthorized, "authentication required")
		default:
			respond.Error(w, http.StatusInternalServerError, "failed to load current user")
		}
		return
	}
	if !user.IsOwner {
		respond.Error(w, http.StatusForbidden, "security policy access denied")
		return
	}

	var input auth.UpdateSecurityPolicyInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	policy, err := h.service.UpdateSecurityPolicyForOrganization(r.Context(), user.Organization.ID, input)
	if err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{
		"policy": policy,
	})
}

func (h *AuthHandler) ListSessions(w http.ResponseWriter, r *http.Request) {
	sessions, err := h.service.ListSessions(r.Context(), h.service.TokenFromRequest(r))
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrUnauthorized):
			respond.Error(w, http.StatusUnauthorized, "authentication required")
		default:
			respond.Error(w, http.StatusInternalServerError, "failed to load sessions")
		}
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"sessions": sessions,
	})
}

func (h *AuthHandler) RevokeSession(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("session")
	if err := h.service.RevokeSession(r.Context(), h.service.TokenFromRequest(r), sessionID); err != nil {
		switch {
		case errors.Is(err, auth.ErrUnauthorized):
			respond.Error(w, http.StatusUnauthorized, "authentication required")
		default:
			respond.Error(w, http.StatusBadRequest, err.Error())
		}
		return
	}

	respond.JSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}

func (h *AuthHandler) RevokeOtherSessions(w http.ResponseWriter, r *http.Request) {
	revoked, err := h.service.RevokeOtherSessions(r.Context(), h.service.TokenFromRequest(r))
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrUnauthorized):
			respond.Error(w, http.StatusUnauthorized, "authentication required")
		default:
			respond.Error(w, http.StatusInternalServerError, "failed to revoke other sessions")
		}
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"status":  "ok",
		"revoked": revoked,
	})
}

func (h *AuthHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	var input auth.UpdateProfileInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	user, err := h.service.UpdateProfile(r.Context(), h.service.TokenFromRequest(r), input)
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrUnauthorized):
			respond.Error(w, http.StatusUnauthorized, "authentication required")
		case errors.Is(err, auth.ErrInvalidCredentials):
			respond.Error(w, http.StatusUnauthorized, "current password is incorrect")
		default:
			respond.Error(w, http.StatusBadRequest, err.Error())
		}
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"user": user,
	})
}

func (h *AuthHandler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var input auth.ForgotPasswordInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	org, err := h.service.ResolveOrganizationForRequest(r.Context(), r, input.OrganizationSlug)
	if err != nil {
		respond.Error(w, 400, "Select the organization for this account.")
		return
	}
	input.OrganizationSlug = org.Slug
	resetURL, err := h.service.AccountURL(r.Context(), org.ID, "reset-password")
	if err != nil {
		respond.Error(w, 400, err.Error())
		return
	}
	if !h.service.IsDevelopment() && (h.mail == nil || !h.mail.Enabled()) {
		respond.Error(w, 503, "Password recovery email is not configured. Contact your organization owner.")
		return
	}
	token, err := h.service.CreatePasswordResetToken(r.Context(), input)
	if err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	payload := map[string]any{
		"status": "ok",
	}
	if token != "" && h.mail != nil && h.mail.Enabled() {
		err = h.mail.Send(r.Context(), mail.Message{
			ToEmail:  input.Email,
			Subject:  "Reset your password for " + org.Name,
			TextBody: "Reset your password for " + org.Name + ": " + strings.Replace(resetURL, "/reset-password?", "/reset-password/"+url.PathEscape(token)+"?", 1),
		})
		if err != nil {
			respond.Error(w, 503, "Could not send the reset link. Try again.")
			return
		}
	}
	if h.service.IsDevelopment() && token != "" {
		payload["debug_token"] = token
		payload["debug_url"] = strings.Replace(resetURL, "/reset-password?", "/reset-password/"+url.PathEscape(token)+"?", 1)
	}

	respond.JSON(w, http.StatusOK, payload)
}

func (h *AuthHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var input auth.ResetPasswordInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.service.ResetPassword(r.Context(), input); err != nil {
		switch {
		case errors.Is(err, auth.ErrUnauthorized):
			respond.Error(w, http.StatusUnauthorized, "invalid or expired reset token")
		default:
			respond.Error(w, http.StatusBadRequest, err.Error())
		}
		return
	}

	respond.JSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}

func (h *AuthHandler) RequestEmailVerification(w http.ResponseWriter, r *http.Request) {
	user, err := h.service.CurrentUser(r.Context(), h.service.TokenFromRequest(r))
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrUnauthorized):
			respond.Error(w, http.StatusUnauthorized, "authentication required")
		default:
			respond.Error(w, http.StatusInternalServerError, "failed to load current user")
		}
		return
	}

	payload := map[string]any{
		"status": "ok",
	}
	if user.EmailVerified {
		payload["already_verified"] = true
		respond.JSON(w, http.StatusOK, payload)
		return
	}

	token, err := h.service.CreateEmailVerificationToken(r.Context(), user.ID)
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrUnauthorized):
			respond.Error(w, http.StatusUnauthorized, "authentication required")
		default:
			respond.Error(w, http.StatusInternalServerError, "failed to create email verification token")
		}
		return
	}

	if h.service.IsDevelopment() && token != "" {
		payload["debug_token"] = token
	}
	if token != "" && h.mail != nil {
		_ = h.mail.Send(r.Context(), mail.Message{
			ToEmail:  user.Email,
			ToName:   user.Name,
			Subject:  "Verify your email",
			TextBody: "Use this verification token: " + token,
		})
	}
	respond.JSON(w, http.StatusOK, payload)
}

func (h *AuthHandler) VerifyEmail(w http.ResponseWriter, r *http.Request) {
	var input auth.VerifyEmailInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.service.VerifyEmail(r.Context(), input); err != nil {
		switch {
		case errors.Is(err, auth.ErrUnauthorized):
			respond.Error(w, http.StatusUnauthorized, "invalid or expired verification token")
		default:
			respond.Error(w, http.StatusBadRequest, err.Error())
		}
		return
	}

	respond.JSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}

func (h *AuthHandler) RequestMagicLink(w http.ResponseWriter, r *http.Request) {
	var input auth.MagicLinkInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	org, err := h.service.ResolveOrganizationForRequest(r.Context(), r, input.OrganizationSlug)
	if err != nil {
		respond.Error(w, 400, "Select the organization for this account.")
		return
	}
	input.OrganizationSlug = org.Slug
	token, err := h.service.CreateMagicLinkToken(r.Context(), input)
	if err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	payload := map[string]any{"status": "ok"}
	if token != "" && h.mail != nil {
		_ = h.mail.Send(r.Context(), mail.Message{
			ToEmail:  input.Email,
			Subject:  "Your sign-in link",
			TextBody: "Use this magic-link token: " + token,
		})
	}
	if h.service.IsDevelopment() && token != "" {
		payload["debug_token"] = token
	}
	respond.JSON(w, http.StatusOK, payload)
}

func (h *AuthHandler) VerifyMagicLink(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	if token == "" {
		token = r.FormValue("token")
	}

	user, sessionToken, err := h.service.VerifyMagicLink(r.Context(), token, r)
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrUnauthorized):
			respond.Error(w, http.StatusUnauthorized, "invalid or expired magic link")
		default:
			respond.Error(w, http.StatusBadRequest, err.Error())
		}
		return
	}

	if err := h.service.SetSessionCookies(w, r, h.service.SessionCookie(sessionToken)); err != nil {
		respond.Error(w, 400, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{
		"user": user,
	})
}

func decodeJSON(r *http.Request, target any) error {
	defer r.Body.Close()

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}

	if decoder.More() {
		return errors.New("request body must contain a single JSON object")
	}

	return nil
}

func requestBaseURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	if forwarded := strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")); forwarded != "" {
		scheme = forwarded
	}
	host := strings.TrimSpace(r.Host)
	if host == "" {
		return ""
	}
	return scheme + "://" + host
}

func oauthAdminRedirect(path string) string {
	if strings.HasPrefix(path, "/admin") {
		return path
	}
	if strings.HasPrefix(path, "/") && !strings.HasPrefix(path, "//") {
		return path
	}
	return "/admin/"
}
