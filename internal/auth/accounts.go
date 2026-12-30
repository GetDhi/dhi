package auth

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
)

// SetSessionCookies remembers server-validated sessions in host-only HttpOnly cookies.
// The existing cookie remains the active session for API compatibility.
func (s *Service) SetSessionCookies(w http.ResponseWriter, r *http.Request, cookie *http.Cookie) error {
	user, err := s.CurrentUser(r.Context(), cookie.Value)
	if err != nil {
		return err
	}
	old := s.TokenFromRequest(r)
	if old != "" && old != cookie.Value {
		previous, e := s.CurrentUser(r.Context(), old)
		if e == nil && previous.ID != user.ID {
			saved, e := s.rememberedCookie(r.Context(), old, previous.ID)
			if e != nil {
				return e
			}
			http.SetCookie(w, saved)
		} else if e == nil {
			if err = s.Logout(r.Context(), old); err != nil {
				return err
			}
		}
	}
	saved, err := s.rememberedCookie(r.Context(), cookie.Value, user.ID)
	if err != nil {
		return err
	}
	saved.Secure = saved.Secure || strings.HasPrefix(AddressFromContext(r.Context()).Origin, "https://")
	cookie.Secure = saved.Secure
	http.SetCookie(w, cookie)
	http.SetCookie(w, saved)
	return nil
}

func (s *Service) rememberedCookie(ctx context.Context, token, userID string) (*http.Cookie, error) {
	var expires time.Time
	if err := s.db.QueryRowContext(ctx, `SELECT expires_at FROM sessions WHERE token_hash=$1 AND revoked_at IS NULL AND expires_at>NOW()`, hashToken(token)).Scan(&expires); err != nil {
		return nil, err
	}
	c := s.SessionCookie(token)
	c.Secure = c.Secure || strings.HasPrefix(AddressFromContext(ctx).Origin, "https://")
	c.Name = s.config.SessionCookieName + "_account_" + userID
	c.MaxAge = int(time.Until(expires).Seconds())
	if c.MaxAge < 1 {
		c.MaxAge = 1
	}
	return c, nil
}

type RememberedAccount struct {
	ID           string              `json:"id"`
	Email        string              `json:"email"`
	Name         string              `json:"name"`
	Organization OrganizationSummary `json:"organization"`
	Current      bool                `json:"current"`
}

func (s *Service) RememberedAccounts(r *http.Request) ([]RememberedAccount, error) {
	out := []RememberedAccount{}
	seen := map[string]bool{}
	tokens := []string{s.TokenFromRequest(r)}
	for _, c := range r.Cookies() {
		if strings.HasPrefix(c.Name, s.config.SessionCookieName+"_account_") {
			tokens = append(tokens, c.Value)
		}
	}
	for _, token := range tokens {
		if token == "" {
			continue
		}
		u, err := s.CurrentUser(r.Context(), token)
		if errors.Is(err, ErrUnauthorized) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if seen[u.ID] {
			continue
		}
		seen[u.ID] = true
		out = append(out, RememberedAccount{ID: u.ID, Email: u.Email, Name: u.Name, Organization: u.Organization, Current: token == s.TokenFromRequest(r)})
	}
	return out, nil
}

func (s *Service) SwitchAccount(w http.ResponseWriter, r *http.Request, id string) (User, error) {
	if !AddressFromContext(r.Context()).Shared {
		return User{}, ErrUnauthorized
	}
	// Returning to the active organization does not replace its session, including
	// legacy browsers that only have the active-session cookie.
	if current, err := s.CurrentUser(r.Context(), s.TokenFromRequest(r)); err == nil && current.ID == id {
		return current, nil
	}
	for _, c := range r.Cookies() {
		if c.Name != s.config.SessionCookieName+"_account_"+id {
			continue
		}
		u, err := s.CurrentUser(r.Context(), c.Value)
		if err != nil {
			return User{}, err
		}
		if u.ID != id {
			return User{}, ErrUnauthorized
		}
		active, err := s.rememberedCookie(r.Context(), c.Value, id)
		if err != nil {
			return User{}, err
		}
		active.Name = s.config.SessionCookieName
		http.SetCookie(w, active)
		return u, nil
	}
	return User{}, ErrUnauthorized
}

func (s *Service) LogoutAccounts(w http.ResponseWriter, r *http.Request, all bool) error {
	activeID := ""
	if u, err := s.CurrentUser(r.Context(), s.TokenFromRequest(r)); err == nil {
		activeID = u.ID
	}
	if err := s.Logout(r.Context(), s.TokenFromRequest(r)); err != nil {
		return err
	}
	for _, c := range r.Cookies() {
		if !strings.HasPrefix(c.Name, s.config.SessionCookieName+"_account_") {
			continue
		}
		if !all && c.Name != s.config.SessionCookieName+"_account_"+activeID {
			continue
		}
		if err := s.Logout(r.Context(), c.Value); err != nil {
			return err
		}
		clear := s.ClearSessionCookie()
		clear.Name = c.Name
		http.SetCookie(w, clear)
	}
	http.SetCookie(w, s.ClearSessionCookie())
	return nil
}
