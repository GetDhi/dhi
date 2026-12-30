package auth

import (
	"context"
	"database/sql"
	"dhi/internal/respond"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"
)

type addressKey struct{}

// AdminAddress is resolved once at the HTTP boundary, never from client-supplied organization hints.
type AdminAddress struct {
	BasePath     string               `json:"base_path"`
	Origin       string               `json:"origin"`
	Organization *OrganizationSummary `json:"organization,omitempty"`
	Shared       bool                 `json:"shared"`
	Disabled     bool                 `json:"-"`
}

func AddressFromContext(ctx context.Context) AdminAddress {
	if a, ok := ctx.Value(addressKey{}).(AdminAddress); ok {
		return a
	}
	return AdminAddress{BasePath: "/admin", Shared: true}
}

func CheckOrganization(ctx context.Context, id string) error {
	a := AddressFromContext(ctx)
	if a.Disabled || (a.Organization != nil && a.Organization.ID != id) {
		return ErrUnauthorized
	}
	return nil
}

func AdminPath(ctx context.Context, suffix string) string {
	a := AddressFromContext(ctx)
	return a.BasePath + "/" + strings.TrimPrefix(suffix, "/")
}

func ParseAdminURL(raw string) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.Opaque != "" {
		return nil, errors.New("enter a full CMS URL without credentials, query, or fragment")
	}
	if u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "localhost" || net.ParseIP(u.Hostname()) != nil && net.ParseIP(u.Hostname()).IsLoopback())) {
		return nil, errors.New("CMS addresses require HTTPS; HTTP is allowed only on localhost")
	}
	u.Host = strings.ToLower(u.Host)
	if strings.ContainsAny(u.Hostname(), "_% ") || u.RawPath != "" || strings.Contains(u.Path, "//") || strings.ContainsAny(u.Path, "\\<>\"' ") || strings.Contains(u.Path, "..") {
		return nil, errors.New("invalid CMS path")
	}
	u.Path = strings.TrimSuffix(path.Clean("/"+strings.TrimPrefix(u.Path, "/")), "/")
	for _, reserved := range []string{"/api", "/uploads", "/health", "/.well-known"} {
		if u.Path == reserved || strings.HasPrefix(u.Path, reserved+"/") {
			return nil, errors.New("CMS path conflicts with a reserved server path")
		}
	}
	return u, nil
}

func (s *Service) resolveAdminAddress(ctx context.Context, r *http.Request) (AdminAddress, error) {
	a := AdminAddress{BasePath: "/admin", Origin: requestOrigin(r), Shared: true}
	host := strings.ToLower(r.Host)
	if s.db == nil {
		return a, nil
	} // Router metadata tests construct no database.
	if s.config.SharedAdminURL == "" {
		name := normalizeHost(host)
		ip := net.ParseIP(name)
		if name != "localhost" && !(ip != nil && ip.IsLoopback()) {
			a.Disabled = true
			a.Shared = false
		}
	}
	var raw, orgID string
	err := s.db.QueryRowContext(ctx, `SELECT id,admin_url FROM organizations WHERE admin_host=$1`, host).Scan(&orgID, &raw)
	if err == nil {
		org, e := s.organizationByID(ctx, orgID)
		if e != nil {
			return a, e
		}
		u, e := ParseAdminURL(raw)
		if e != nil {
			return a, e
		}
		a.BasePath = u.Path
		a.Origin = u.Scheme + "://" + u.Host
		a.Organization = &org
		a.Shared = false
		a.Disabled = false
		return a, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return a, err
	}
	if s.config.SharedAdminURL != "" {
		u, e := ParseAdminURL(s.config.SharedAdminURL)
		if e != nil {
			return a, e
		}
		if host == u.Host {
			a.BasePath = u.Path
			a.Origin = u.Scheme + "://" + u.Host
			return a, nil
		}
		a.Disabled = true
		a.Shared = false
	}
	// Website domains constrain organization access but do not activate a CMS mount.
	if org, e := s.organizationByHost(ctx, r.Host); e == nil {
		a.Organization = &org
		a.Shared = false
		a.Disabled = true
	} else if !errors.Is(e, ErrOrganizationRequired) {
		return a, e
	}
	return a, nil
}

func requestOrigin(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}

func (s *Service) AddressMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a, err := s.resolveAdminAddress(r.Context(), r)
		if err != nil {
			http.Error(w, "Could not resolve CMS address", http.StatusServiceUnavailable)
			return
		}
		r = r.WithContext(context.WithValue(r.Context(), addressKey{}, a))
		if strings.HasPrefix(r.URL.Path, "/api/v1/auth/") {
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("Referrer-Policy", "same-origin")
		}
		if strings.HasPrefix(r.URL.Path, "/api/v1/auth/") && a.Disabled {
			respond.Error(w, http.StatusForbidden, "CMS sign-in is not enabled at this address")
			return
		}
		// Browser mutations must originate on this host. Non-browser integrations omit Origin.
		if r.Method != "GET" && r.Method != "HEAD" && r.Method != "OPTIONS" && strings.HasPrefix(r.URL.Path, "/api/") && !strings.HasPrefix(r.URL.Path, "/api/v1/public/") && r.Header.Get("Authorization") == "" && r.Header.Get("Origin") != "" {
			origin, e := url.Parse(r.Header.Get("Origin"))
			if e != nil || !strings.EqualFold(origin.Host, r.Host) || !strings.HasPrefix(a.Origin, origin.Scheme+"://") {
				http.Error(w, "Origin does not match CMS address", http.StatusForbidden)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Service) organizationByID(ctx context.Context, id string) (OrganizationSummary, error) {
	var o OrganizationSummary
	err := s.db.QueryRowContext(ctx, `SELECT id,name,slug,description,created_at,updated_at FROM organizations WHERE id=$1`, id).Scan(&o.ID, &o.Name, &o.Slug, &o.Description, &o.CreatedAt, &o.UpdatedAt)
	return o, err
}

type AdminAddressSettings struct {
	URL               string `json:"url"`
	PendingURL        string `json:"pending_url"`
	VerificationHost  string `json:"verification_host"`
	VerificationValue string `json:"verification_value"`
}

func (s *Service) AdminAddressSettings(ctx context.Context, token string) (AdminAddressSettings, error) {
	user, err := s.CurrentUser(ctx, token)
	if err != nil {
		return AdminAddressSettings{}, err
	}
	if !user.IsOwner {
		return AdminAddressSettings{}, ErrUnauthorized
	}
	var v AdminAddressSettings
	err = s.db.QueryRowContext(ctx, `SELECT admin_url,pending_admin_url,admin_verification_token FROM organizations WHERE id=$1`, user.Organization.ID).Scan(&v.URL, &v.PendingURL, &v.VerificationValue)
	if v.PendingURL != "" {
		u, e := ParseAdminURL(v.PendingURL)
		if e != nil {
			return v, e
		}
		v.VerificationHost = "_dhi-admin." + u.Hostname()
	}
	return v, err
}

func (s *Service) SetAdminAddress(ctx context.Context, token, raw string) (AdminAddressSettings, error) {
	user, err := s.CurrentUser(ctx, token)
	if err != nil {
		return AdminAddressSettings{}, err
	}
	if !user.IsOwner {
		return AdminAddressSettings{}, ErrUnauthorized
	}
	u, err := ParseAdminURL(raw)
	if err != nil {
		return AdminAddressSettings{}, err
	}
	if s.config.SharedAdminURL != "" {
		shared, e := ParseAdminURL(s.config.SharedAdminURL)
		if e != nil {
			return AdminAddressSettings{}, e
		}
		if shared.Host == u.Host {
			return AdminAddressSettings{}, errors.New("the shared CMS hostname cannot belong to an organization")
		}
	}
	var occupied bool
	err = s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM organizations WHERE id<>$1 AND admin_host=$2) OR EXISTS(SELECT 1 FROM domains d JOIN spaces sp ON sp.id=d.space_id WHERE lower(d.domain)=$3 AND sp.organization_id<>$1)`, user.Organization.ID, u.Host, u.Hostname()).Scan(&occupied)
	if err != nil {
		return AdminAddressSettings{}, err
	}
	if occupied {
		return AdminAddressSettings{}, errors.New("this hostname belongs to another organization")
	}
	if u.Path == "" {
		var website bool
		if err = s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM domains WHERE lower(domain)=$1)`, u.Hostname()).Scan(&website); err != nil {
			return AdminAddressSettings{}, err
		}
		if website {
			return AdminAddressSettings{}, errors.New("a website uses this hostname; choose a CMS path or a dedicated hostname")
		}
	}
	challenge, err := randomToken()
	if err != nil {
		return AdminAddressSettings{}, err
	}
	_, err = s.db.ExecContext(ctx, `UPDATE organizations SET pending_admin_url=$2,admin_verification_token=$3 WHERE id=$1`, user.Organization.ID, u.String()+"/", challenge)
	if err != nil {
		return AdminAddressSettings{}, err
	}
	return s.AdminAddressSettings(ctx, token)
}

func (s *Service) VerifyAdminAddress(ctx context.Context, token string) (AdminAddressSettings, error) {
	user, err := s.CurrentUser(ctx, token)
	if err != nil {
		return AdminAddressSettings{}, err
	}
	v, err := s.AdminAddressSettings(ctx, token)
	if err != nil {
		return v, err
	}
	if v.PendingURL == "" {
		return v, errors.New("save a CMS address before verifying")
	}
	lookupCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	records, err := s.lookupTXT(lookupCtx, v.VerificationHost)
	if err != nil {
		return v, fmt.Errorf("DNS verification failed: %w", err)
	}
	found := false
	for _, record := range records {
		if record == v.VerificationValue {
			found = true
		}
	}
	if !found {
		return v, errors.New("verification TXT record was not found")
	}
	u, _ := ParseAdminURL(v.PendingURL)
	if s.config.SharedAdminURL != "" {
		shared, err := ParseAdminURL(s.config.SharedAdminURL)
		if err != nil {
			return v, err
		}
		if u.Host == shared.Host {
			return v, errors.New("this hostname is now reserved for shared CMS sign-in")
		}
	}
	// Lock the organization and hostname namespace while checking public-domain conflicts.
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return v, err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `LOCK TABLE organizations,domains IN SHARE ROW EXCLUSIVE MODE`); err != nil {
		return v, err
	}
	var conflict bool
	err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM domains d JOIN spaces sp ON sp.id=d.space_id WHERE lower(d.domain)=$1 AND (sp.organization_id<>$2 OR $3))`, u.Hostname(), user.Organization.ID, u.Path == "").Scan(&conflict)
	if err != nil {
		return v, err
	}
	if conflict {
		return v, errors.New("this hostname belongs to another organization")
	}
	res, err := tx.ExecContext(ctx, `UPDATE organizations SET admin_url=pending_admin_url,admin_host=$2,pending_admin_url='',admin_verification_token='' WHERE id=$1 AND pending_admin_url=$3 AND admin_verification_token=$4`, user.Organization.ID, u.Host, v.PendingURL, v.VerificationValue)
	if err != nil {
		return v, err
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return v, errors.New("address changed; verify the current address")
	}
	if err = tx.Commit(); err != nil {
		return v, err
	}
	return s.AdminAddressSettings(ctx, token)
}

func (s *Service) ClearAdminAddress(ctx context.Context, token string) error {
	user, err := s.CurrentUser(ctx, token)
	if err != nil {
		return err
	}
	if !user.IsOwner {
		return ErrUnauthorized
	}
	a := AddressFromContext(ctx)
	if !a.Shared {
		return errors.New("remove the address from the shared CMS to avoid losing access")
	}
	_, err = s.db.ExecContext(ctx, `UPDATE organizations SET admin_url='',admin_host=NULL,pending_admin_url='',admin_verification_token='' WHERE id=$1`, user.Organization.ID)
	return err
}

// AccountURL uses configured addresses for emailed links; incoming Host is never trusted.
func (s *Service) AccountURL(ctx context.Context, organizationID, suffix string) (string, error) {
	var raw string
	if err := s.db.QueryRowContext(ctx, `SELECT admin_url FROM organizations WHERE id=$1`, organizationID).Scan(&raw); err != nil {
		return "", err
	}
	if raw == "" {
		raw = s.config.SharedAdminURL
	}
	if raw == "" {
		return "", errors.New("configure a shared CMS address or organization CMS address before sending account links")
	}
	u, err := ParseAdminURL(raw)
	if err != nil {
		return "", err
	}
	u.Path = strings.TrimRight(u.Path, "/") + "/" + strings.TrimPrefix(suffix, "/")
	q := u.Query()
	var slug string
	if err = s.db.QueryRowContext(ctx, `SELECT slug FROM organizations WHERE id=$1`, organizationID).Scan(&slug); err != nil {
		return "", err
	}
	q.Set("org", slug)
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func AdminBootstrap(ctx context.Context) string {
	a := AddressFromContext(ctx)
	data, _ := json.Marshal(a)
	return "<script>window.__DHI_ADMIN__=" + string(data) + ";</script>"
}

func boundOrganizationID(ctx context.Context) string {
	a := AddressFromContext(ctx)
	if a.Organization != nil {
		return a.Organization.ID
	}
	return ""
}

// CheckSpaceOrganization applies hostname boundaries to API keys as well as browser sessions.
func (s *Service) CheckSpaceOrganization(ctx context.Context, spaceID string) error {
	a := AddressFromContext(ctx)
	var organizationID string
	if err := s.db.QueryRowContext(ctx, `SELECT organization_id FROM spaces WHERE id=$1`, spaceID).Scan(&organizationID); err != nil {
		return ErrUnauthorized
	}
	if a.Organization != nil {
		if a.Organization.ID != organizationID {
			return ErrUnauthorized
		}
		return nil
	}
	if a.Disabled {
		return ErrUnauthorized
	}
	return nil
}

func (s *Service) CancelPendingAdminAddress(ctx context.Context, token string) (AdminAddressSettings, error) {
	user, err := s.CurrentUser(ctx, token)
	if err != nil {
		return AdminAddressSettings{}, err
	}
	if !user.IsOwner {
		return AdminAddressSettings{}, ErrUnauthorized
	}
	_, err = s.db.ExecContext(ctx, `UPDATE organizations SET pending_admin_url='',admin_verification_token='' WHERE id=$1`, user.Organization.ID)
	if err != nil {
		return AdminAddressSettings{}, err
	}
	return s.AdminAddressSettings(ctx, token)
}

func (s *Service) ValidateWebsiteHostname(host string) error {
	if s.config.SharedAdminURL == "" {
		return nil
	}
	shared, err := ParseAdminURL(s.config.SharedAdminURL)
	if err != nil {
		return err
	}
	if normalizeHost(host) == shared.Hostname() {
		return errors.New("this hostname is reserved for shared CMS sign-in")
	}
	return nil
}
