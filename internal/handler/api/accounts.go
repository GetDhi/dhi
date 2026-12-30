package api

import (
	"dhi/internal/auth"
	"dhi/internal/mail"
	"dhi/internal/respond"
	"net/http"
)

func (h *AuthHandler) Accounts(w http.ResponseWriter, r *http.Request) {
	accounts, err := h.service.RememberedAccounts(r)
	if err != nil {
		respond.Error(w, 500, "could not load accounts")
		return
	}
	respond.JSON(w, 200, map[string]any{"accounts": accounts, "address": auth.AddressFromContext(r.Context())})
}
func (h *AuthHandler) SwitchAccount(w http.ResponseWriter, r *http.Request) {
	var input struct {
		AccountID string `json:"account_id"`
	}
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, 400, err.Error())
		return
	}
	user, err := h.service.SwitchAccount(w, r, input.AccountID)
	if err != nil {
		respond.Error(w, 401, "Your session for this organization expired. Sign in again.")
		return
	}
	respond.JSON(w, 200, map[string]any{"user": user})
}
func (h *AuthHandler) LogoutAll(w http.ResponseWriter, r *http.Request) {
	if err := h.service.LogoutAccounts(w, r, true); err != nil {
		respond.Error(w, 500, "could not sign out of all accounts")
		return
	}
	w.WriteHeader(204)
}
func (h *AuthHandler) AdminAddress(w http.ResponseWriter, r *http.Request) {
	var v auth.AdminAddressSettings
	var err error
	token := h.service.TokenFromRequest(r)
	switch r.Method {
	case "GET":
		v, err = h.service.AdminAddressSettings(r.Context(), token)
	case "PUT":
		var input struct {
			URL string `json:"url"`
		}
		if err = decodeJSON(r, &input); err == nil {
			v, err = h.service.SetAdminAddress(r.Context(), token, input.URL)
		}
	case "POST":
		v, err = h.service.VerifyAdminAddress(r.Context(), token)
	case "DELETE":
		if r.URL.Query().Get("pending") == "1" {
			v, err = h.service.CancelPendingAdminAddress(r.Context(), token)
		} else {
			err = h.service.ClearAdminAddress(r.Context(), token)
		}
	}
	if err != nil {
		respond.Error(w, 400, err.Error())
		return
	}
	respond.JSON(w, 200, v)
}
func (h *AuthHandler) Invitations(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.PendingInvitations(r.Context(), h.service.TokenFromRequest(r))
	if err != nil {
		respond.Error(w, 403, "owner access required")
		return
	}
	respond.JSON(w, 200, map[string]any{"invitations": items})
}
func (h *AuthHandler) SendInvitation(w http.ResponseWriter, r *http.Request) {
	email, org, link, err := h.service.IssueInvitation(r.Context(), h.service.TokenFromRequest(r), r.PathValue("user"))
	if err != nil {
		respond.Error(w, 400, err.Error())
		return
	}
	// Return the link to the authenticated owner so invitations also work without SMTP.
	sent := false
	if h.mail != nil && h.mail.Enabled() {
		if err = h.mail.Send(r.Context(), mail.Message{ToEmail: email, Subject: "Invitation to " + org, TextBody: "You are invited to " + org + ". Set up your account: " + link}); err != nil {
			respond.JSON(w, 200, map[string]any{"link": link, "sent": false, "error": "Email delivery failed. Share the invitation link or retry."})
			return
		}
		sent = true
	}
	respond.JSON(w, 200, map[string]any{"link": link, "sent": sent})
}
func (h *AuthHandler) RevokeInvitation(w http.ResponseWriter, r *http.Request) {
	if err := h.service.RevokeInvitation(r.Context(), h.service.TokenFromRequest(r), r.PathValue("user")); err != nil {
		respond.Error(w, 400, err.Error())
		return
	}
	w.WriteHeader(204)
}
func (h *AuthHandler) InvitationDetails(w http.ResponseWriter, r *http.Request) {
	v, err := h.service.InvitationDetails(r.Context(), r.URL.Query().Get("token"))
	if err != nil {
		respond.Error(w, 400, "Invitation is invalid, expired, or belongs to another organization.")
		return
	}
	respond.JSON(w, 200, v)
}
func (h *AuthHandler) AcceptInvitation(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Token    string `json:"token"`
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, 400, err.Error())
		return
	}
	if err := h.service.AcceptInvitation(r.Context(), input.Token, input.Password); err != nil {
		respond.Error(w, 400, err.Error())
		return
	}
	w.WriteHeader(204)
}

func (h *AuthHandler) PasswordResetDetails(w http.ResponseWriter, r *http.Request) {
	v, err := h.service.PasswordResetDetails(r.Context(), r.URL.Query().Get("token"))
	if err != nil {
		respond.Error(w, 400, "Reset link is invalid, expired, or belongs to another organization.")
		return
	}
	respond.JSON(w, 200, v)
}

func (h *AuthHandler) finishOrganizationCreation(w http.ResponseWriter, r *http.Request, user auth.User, sessionToken string) {
	enrollment, err := h.service.PrepareOrganizationEnrollment(r.Context(), user.ID, sessionToken)
	if err != nil {
		respond.Error(w, 500, "Organization created, but sign-in could not be completed. Sign in to the new organization to continue.")
		return
	}
	if enrollment != "" {
		respond.JSON(w, http.StatusCreated, map[string]any{"user": user, "mfa_enrollment_required": true, "enrollment_token": enrollment})
		return
	}
	cookie, err := h.service.SessionCookieForContext(r.Context(), sessionToken)
	if err != nil {
		respond.Error(w, 500, "Organization created, but sign-in could not be completed. Sign in to the new organization to continue.")
		return
	}
	if err = h.service.SetSessionCookies(w, r, cookie); err != nil {
		respond.Error(w, 500, "Organization created, but sign-in could not be completed. Sign in to the new organization to continue.")
		return
	}
	respond.JSON(w, http.StatusCreated, map[string]any{"user": user})
}
