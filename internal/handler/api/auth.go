package api

import (
	"encoding/json"
	"errors"
	"net/http"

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

	http.SetCookie(w, h.service.SessionCookie(token))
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
		switch {
		case errors.Is(err, auth.ErrInvalidCredentials):
			respond.Error(w, http.StatusUnauthorized, "invalid credentials")
		default:
			respond.Error(w, http.StatusInternalServerError, "failed to create session")
		}
		return
	}

	http.SetCookie(w, h.service.SessionCookie(token))
	respond.JSON(w, http.StatusOK, map[string]any{
		"user": user,
	})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if err := h.service.Logout(r.Context(), h.service.TokenFromRequest(r)); err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to revoke session")
		return
	}

	http.SetCookie(w, h.service.ClearSessionCookie())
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

	token, err := h.service.CreatePasswordResetToken(r.Context(), input)
	if err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	payload := map[string]any{
		"status": "ok",
	}
	if token != "" && h.mail != nil {
		_ = h.mail.Send(r.Context(), mail.Message{
			ToEmail:  input.Email,
			Subject:  "Reset your password",
			TextBody: "Use this password reset token: " + token,
		})
	}
	if h.service.IsDevelopment() && token != "" {
		payload["debug_token"] = token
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

	http.SetCookie(w, h.service.ClearSessionCookie())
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

	http.SetCookie(w, h.service.SessionCookie(sessionToken))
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
