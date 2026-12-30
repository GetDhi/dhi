package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"dhi/internal/config"
)

var (
	ErrSetupAlreadyComplete = errors.New("initial setup already complete")
	ErrInvalidCredentials   = errors.New("invalid credentials")
	ErrUnauthorized         = errors.New("unauthorized")
)

type Service struct {
	db        *sql.DB
	config    config.AuthConfig
	hasher    PasswordHasher
	appEnv    string
	appKey    string
	lookupTXT func(context.Context, string) ([]string, error)
}

type User struct {
	ID            string              `json:"id"`
	Email         string              `json:"email"`
	Name          string              `json:"name"`
	IsOwner       bool                `json:"is_owner"`
	Organization  OrganizationSummary `json:"organization"`
	Preferences   UserPreferences     `json:"preferences,omitempty"`
	EmailVerified bool                `json:"email_verified"`
	MFAEnabled    bool                `json:"mfa_enabled"`
	MFAEnforced   bool                `json:"mfa_enforced"`
	CreatedAt     time.Time           `json:"created_at"`
	LastLoginAt   *time.Time          `json:"last_login_at,omitempty"`
}

type UserPreferences struct {
	Admin UserAdminPreferences `json:"admin,omitempty"`
}

type UserAdminPreferences struct {
	TableDensity string `json:"table_density,omitempty"`
}

type SetupInput struct {
	Email            string `json:"email"`
	Name             string `json:"name"`
	Password         string `json:"password"`
	OrganizationName string `json:"organization_name"`
	OrganizationSlug string `json:"organization_slug"`
}

type LoginInput struct {
	Email            string `json:"email"`
	Password         string `json:"password"`
	OrganizationSlug string `json:"organization_slug"`
}

type UpdateProfileInput struct {
	Name            string           `json:"name"`
	CurrentPassword string           `json:"current_password"`
	NewPassword     string           `json:"new_password"`
	Preferences     *UserPreferences `json:"preferences,omitempty"`
}

type SessionInfo struct {
	ID         string    `json:"id"`
	Current    bool      `json:"current"`
	IPAddress  string    `json:"ip_address"`
	Location   string    `json:"location,omitempty"`
	UserAgent  string    `json:"user_agent,omitempty"`
	Device     string    `json:"device"`
	Browser    string    `json:"browser"`
	CreatedAt  time.Time `json:"created_at"`
	LastUsedAt time.Time `json:"last_used_at"`
	ExpiresAt  time.Time `json:"expires_at"`
}

func NewService(db *sql.DB, cfg config.AuthConfig, appEnv, appKey string) *Service {
	return &Service{
		db:        db,
		config:    cfg,
		hasher:    NewPasswordHasher(),
		appEnv:    appEnv,
		appKey:    appKey,
		lookupTXT: net.DefaultResolver.LookupTXT,
	}
}

func (s *Service) IsDevelopment() bool {
	return strings.EqualFold(s.appEnv, "development")
}

func normalizeUserPreferences(input UserPreferences) UserPreferences {
	var output UserPreferences
	switch strings.TrimSpace(input.Admin.TableDensity) {
	case "compact", "default", "comfortable":
		output.Admin.TableDensity = input.Admin.TableDensity
	}
	return output
}

func (s *Service) CreateInitialUser(ctx context.Context, input SetupInput, r *http.Request) (User, string, error) {
	setupRequired, err := s.SetupRequired(ctx)
	if err != nil {
		return User{}, "", err
	}
	if !setupRequired {
		return User{}, "", ErrSetupAlreadyComplete
	}

	email, name, err := s.validateCredentials(r.Context(), "", input.Email, input.Name, input.Password)
	if err != nil {
		return User{}, "", err
	}

	passwordHash, passwordAlgo, err := s.hasher.Hash(input.Password)
	if err != nil {
		return User{}, "", fmt.Errorf("hash password: %w", err)
	}

	orgName := strings.TrimSpace(input.OrganizationName)
	if orgName == "" {
		orgName = "My Organization"
	}
	orgSlug := normalizeOrganizationSlug(input.OrganizationSlug)
	if orgSlug == "" {
		orgSlug = normalizeOrganizationSlug(orgName)
	}
	if orgSlug == "" {
		return User{}, "", errors.New("organization slug is required")
	}

	now := time.Now().UTC()
	orgID, err := randomID("org")
	if err != nil {
		return User{}, "", err
	}
	userID, err := randomID("usr")
	if err != nil {
		return User{}, "", err
	}
	sessionID, err := randomID("ses")
	if err != nil {
		return User{}, "", err
	}
	sessionToken, err := randomToken()
	if err != nil {
		return User{}, "", err
	}
	tokenHash := hashToken(sessionToken)
	sessionTTL, err := s.sessionTTL(ctx, orgID)
	if err != nil {
		return User{}, "", err
	}
	expiresAt := now.Add(sessionTTL)
	ipAddress := clientIP(r)
	userAgent := truncate(r.UserAgent(), 512)

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return User{}, "", fmt.Errorf("begin setup transaction: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
INSERT INTO organizations (id, slug, name, description, created_at, updated_at)
VALUES ($1, $2, $3, '', $4, $4);
`, orgID, orgSlug, orgName, now)
	if err != nil {
		return User{}, "", fmt.Errorf("insert organization: %w", err)
	}

	_, err = tx.ExecContext(ctx, `
INSERT INTO users (id, organization_id, email, password_hash, password_algo, name, is_owner, created_at, updated_at, last_login_at)
VALUES ($1, $2, $3, $4, $5, $6, TRUE, $7, $7, $7);
`, userID, orgID, email, passwordHash, passwordAlgo, name, now)
	if err != nil {
		return User{}, "", fmt.Errorf("insert initial user: %w", err)
	}

	_, err = tx.ExecContext(ctx, `
INSERT INTO auth_settings (id, organization_id, session_ttl_hours, password_min_length, require_uppercase, require_numbers, require_special, updated_at)
VALUES ($1, $1, $2, $3, FALSE, FALSE, FALSE, $4);
`, orgID, int(s.config.SessionTTL/time.Hour), s.config.PasswordMinLength, now)
	if err != nil {
		return User{}, "", fmt.Errorf("insert initial auth settings: %w", err)
	}

	_, err = tx.ExecContext(ctx, `
INSERT INTO sessions (id, organization_id, user_id, token_hash, ip, user_agent, expires_at, created_at, last_used_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $8);
`, sessionID, orgID, userID, tokenHash, ipAddress, userAgent, expiresAt, now)
	if err != nil {
		return User{}, "", fmt.Errorf("insert initial session: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return User{}, "", fmt.Errorf("commit setup transaction: %w", err)
	}

	return User{
		ID:            userID,
		Email:         email,
		Name:          name,
		IsOwner:       true,
		Organization:  OrganizationSummary{ID: orgID, Name: orgName, Slug: orgSlug, CreatedAt: now, UpdatedAt: now},
		Preferences:   UserPreferences{},
		EmailVerified: false,
		MFAEnabled:    false,
		CreatedAt:     now,
		LastLoginAt:   &now,
	}, sessionToken, nil
}

func (s *Service) Login(ctx context.Context, input LoginInput, r *http.Request) (User, string, error) {
	org, err := s.resolveOrganizationForRequest(ctx, r, input.OrganizationSlug)
	if err != nil {
		if errors.Is(err, ErrOrganizationRequired) {
			return User{}, "", ErrUnauthorized
		}
		return User{}, "", err
	}
	email := normalizeEmail(input.Email)
	if email == "" || strings.TrimSpace(input.Password) == "" {
		return User{}, "", ErrInvalidCredentials
	}

	row := s.db.QueryRowContext(ctx, `
SELECT id, email, password_hash, password_algo, name, is_owner, COALESCE(preferences, '{}'::jsonb), email_verified, mfa_enabled, created_at, last_login_at
FROM users
WHERE organization_id = $1 AND email = $2 AND NOT invitation_pending;
`, org.ID, email)

	var user User
	var passwordHash string
	var passwordAlgo string
	var rawPreferences []byte
	if err := row.Scan(
		&user.ID,
		&user.Email,
		&passwordHash,
		&passwordAlgo,
		&user.Name,
		&user.IsOwner,
		&rawPreferences,
		&user.EmailVerified,
		&user.MFAEnabled,
		&user.CreatedAt,
		&user.LastLoginAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return User{}, "", ErrInvalidCredentials
		}
		return User{}, "", fmt.Errorf("fetch user by email: %w", err)
	}
	if len(rawPreferences) > 0 {
		if err := json.Unmarshal(rawPreferences, &user.Preferences); err != nil {
			return User{}, "", fmt.Errorf("decode user preferences: %w", err)
		}
	}
	user.Preferences = normalizeUserPreferences(user.Preferences)

	if passwordAlgo != passwordAlgorithm {
		return User{}, "", fmt.Errorf("unsupported password algorithm: %s", passwordAlgo)
	}

	match, needsRehash, err := s.hasher.Verify(input.Password, passwordHash)
	if err != nil {
		return User{}, "", fmt.Errorf("verify password: %w", err)
	}
	if !match {
		return User{}, "", ErrInvalidCredentials
	}
	user.Organization = org
	requirement, err := s.requiresMFAEnrollment(ctx, user.ID)
	if err != nil {
		return User{}, "", err
	}
	user.MFAEnforced = requirement.Required
	if requirement.Required && !user.MFAEnabled {
		enrollmentToken, err := s.createMFAEnrollmentToken(ctx, user.ID, AdminPath(ctx, ""))
		if err != nil {
			return User{}, "", err
		}
		return User{}, "", &MFAEnrollmentRequiredError{EnrollmentToken: enrollmentToken}
	}
	if user.MFAEnabled {
		challengeToken, err := s.maybeCreateMFAChallenge(ctx, user.ID)
		if err != nil {
			return User{}, "", err
		}
		return User{}, "", &MFAChallengeRequiredError{ChallengeToken: challengeToken}
	}

	now := time.Now().UTC()
	sessionID, err := randomID("ses")
	if err != nil {
		return User{}, "", err
	}
	sessionToken, err := randomToken()
	if err != nil {
		return User{}, "", err
	}
	sessionTTL, err := s.sessionTTL(ctx, org.ID)
	if err != nil {
		return User{}, "", err
	}
	expiresAt := now.Add(sessionTTL)

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return User{}, "", fmt.Errorf("begin login transaction: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
UPDATE users
SET last_login_at = $2, updated_at = $2
WHERE id = $1;
`, user.ID, now)
	if err != nil {
		return User{}, "", fmt.Errorf("update last login: %w", err)
	}

	if needsRehash {
		newHash, newAlgo, err := s.hasher.Hash(input.Password)
		if err != nil {
			return User{}, "", fmt.Errorf("rehash password: %w", err)
		}
		_, err = tx.ExecContext(ctx, `
UPDATE users
SET password_hash = $2, password_algo = $3, updated_at = $4
WHERE id = $1;
`, user.ID, newHash, newAlgo, now)
		if err != nil {
			return User{}, "", fmt.Errorf("persist rehashed password: %w", err)
		}
	}

	_, err = tx.ExecContext(ctx, `
INSERT INTO sessions (id, organization_id, user_id, token_hash, ip, user_agent, expires_at, created_at, last_used_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $8);
`, sessionID, org.ID, user.ID, hashToken(sessionToken), clientIP(r), truncate(r.UserAgent(), 512), expiresAt, now)
	if err != nil {
		return User{}, "", fmt.Errorf("insert session: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return User{}, "", fmt.Errorf("commit login transaction: %w", err)
	}

	user.LastLoginAt = &now
	return user, sessionToken, nil
}

func (s *Service) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}

	_, err := s.db.ExecContext(ctx, `
UPDATE sessions
SET revoked_at = NOW()
WHERE token_hash = $1 AND revoked_at IS NULL;
`, hashToken(token))
	if err != nil {
		return fmt.Errorf("revoke session: %w", err)
	}

	return nil
}

func (s *Service) CurrentUser(ctx context.Context, token string) (User, error) {
	if token == "" {
		return User{}, ErrUnauthorized
	}

	row := s.db.QueryRowContext(ctx, `
SELECT u.id, u.email, u.name, u.is_owner, o.id, o.name, o.slug, o.description, o.created_at, o.updated_at, COALESCE(u.preferences, '{}'::jsonb), u.email_verified, u.mfa_enabled, u.created_at, u.last_login_at
FROM sessions s
JOIN users u ON u.id = s.user_id
JOIN organizations o ON o.id = s.organization_id
WHERE s.token_hash = $1
  AND s.revoked_at IS NULL
  AND s.expires_at > NOW() AND NOT u.invitation_pending;
`, hashToken(token))

	var user User
	var rawPreferences []byte
	if err := row.Scan(
		&user.ID,
		&user.Email,
		&user.Name,
		&user.IsOwner,
		&user.Organization.ID,
		&user.Organization.Name,
		&user.Organization.Slug,
		&user.Organization.Description,
		&user.Organization.CreatedAt,
		&user.Organization.UpdatedAt,
		&rawPreferences,
		&user.EmailVerified,
		&user.MFAEnabled,
		&user.CreatedAt,
		&user.LastLoginAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return User{}, ErrUnauthorized
		}
		return User{}, fmt.Errorf("query current user: %w", err)
	}
	if err := CheckOrganization(ctx, user.Organization.ID); err != nil {
		return User{}, err
	}
	if len(rawPreferences) > 0 {
		if err := json.Unmarshal(rawPreferences, &user.Preferences); err != nil {
			return User{}, fmt.Errorf("decode user preferences: %w", err)
		}
	}
	user.Preferences = normalizeUserPreferences(user.Preferences)
	requirement, err := s.requiresMFAEnrollment(ctx, user.ID)
	if err != nil {
		return User{}, err
	}
	user.MFAEnforced = requirement.Required

	_, err = s.db.ExecContext(ctx, `
UPDATE sessions
SET last_used_at = NOW()
WHERE token_hash = $1 AND revoked_at IS NULL;
`, hashToken(token))
	if err != nil {
		return User{}, fmt.Errorf("touch session: %w", err)
	}

	return user, nil
}

func (s *Service) UpdateProfile(ctx context.Context, token string, input UpdateProfileInput) (User, error) {
	currentUser, err := s.CurrentUser(ctx, token)
	if err != nil {
		return User{}, err
	}

	nextName := currentUser.Name
	if trimmed := strings.TrimSpace(input.Name); trimmed != "" {
		nextName = trimmed
	}

	changePassword := strings.TrimSpace(input.NewPassword) != ""
	if changePassword && strings.TrimSpace(input.CurrentPassword) == "" {
		return User{}, errors.New("current password is required to set a new password")
	}
	if changePassword {
		if err := s.validatePasswordWithPolicy(ctx, currentUser.Organization.ID, input.NewPassword); err != nil {
			return User{}, err
		}
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return User{}, fmt.Errorf("begin profile update transaction: %w", err)
	}
	defer tx.Rollback()

	if changePassword {
		var existingHash string
		var existingAlgo string
		err := tx.QueryRowContext(ctx, `
SELECT password_hash, password_algo
FROM users
WHERE id = $1;
`, currentUser.ID).Scan(&existingHash, &existingAlgo)
		if err != nil {
			return User{}, fmt.Errorf("load password for profile update: %w", err)
		}

		if existingAlgo != passwordAlgorithm {
			return User{}, fmt.Errorf("unsupported password algorithm: %s", existingAlgo)
		}

		match, _, err := s.hasher.Verify(input.CurrentPassword, existingHash)
		if err != nil {
			return User{}, fmt.Errorf("verify current password: %w", err)
		}
		if !match {
			return User{}, ErrInvalidCredentials
		}

		nextHash, nextAlgo, err := s.hasher.Hash(input.NewPassword)
		if err != nil {
			return User{}, fmt.Errorf("hash new password: %w", err)
		}

		_, err = tx.ExecContext(ctx, `
UPDATE users
SET password_hash = $2, password_algo = $3, updated_at = NOW()
WHERE id = $1;
`, currentUser.ID, nextHash, nextAlgo)
		if err != nil {
			return User{}, fmt.Errorf("update password during profile change: %w", err)
		}

		_, err = tx.ExecContext(ctx, `
UPDATE sessions
SET revoked_at = NOW()
WHERE user_id = $1
  AND token_hash <> $2
  AND revoked_at IS NULL;
`, currentUser.ID, hashToken(token))
		if err != nil {
			return User{}, fmt.Errorf("revoke other sessions after password change: %w", err)
		}
	}

	nextPreferences := currentUser.Preferences
	if input.Preferences != nil {
		nextPreferences = normalizeUserPreferences(*input.Preferences)
	}
	preferencesJSON, err := json.Marshal(nextPreferences)
	if err != nil {
		return User{}, fmt.Errorf("marshal user preferences: %w", err)
	}

	_, err = tx.ExecContext(ctx, `
UPDATE users
SET name = $2, preferences = $3, updated_at = NOW()
WHERE id = $1;
`, currentUser.ID, nextName, preferencesJSON)
	if err != nil {
		return User{}, fmt.Errorf("update profile: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return User{}, fmt.Errorf("commit profile update transaction: %w", err)
	}

	currentUser.Name = nextName
	currentUser.Preferences = nextPreferences
	return currentUser, nil
}

func (s *Service) ListSessions(ctx context.Context, token string) ([]SessionInfo, error) {
	principal, err := s.currentPrincipal(ctx, token)
	if err != nil {
		return nil, err
	}

	rows, err := s.db.QueryContext(ctx, `
SELECT id, COALESCE(ip, ''), COALESCE(user_agent, ''), created_at, last_used_at, expires_at
FROM sessions
WHERE user_id = $1
  AND revoked_at IS NULL
  AND expires_at > NOW()
ORDER BY CASE WHEN id = $2 THEN 0 ELSE 1 END, last_used_at DESC, created_at DESC;
`, principal.UserID, principal.SessionID)
	if err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}
	defer rows.Close()

	sessions := make([]SessionInfo, 0)
	for rows.Next() {
		var item SessionInfo
		if err := rows.Scan(
			&item.ID,
			&item.IPAddress,
			&item.UserAgent,
			&item.CreatedAt,
			&item.LastUsedAt,
			&item.ExpiresAt,
		); err != nil {
			return nil, fmt.Errorf("scan session: %w", err)
		}

		item.Current = item.ID == principal.SessionID
		item.Device = describeDevice(item.UserAgent)
		item.Browser = describeBrowser(item.UserAgent)
		sessions = append(sessions, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate sessions: %w", err)
	}

	return sessions, nil
}

func (s *Service) RevokeSession(ctx context.Context, token, sessionID string) error {
	principal, err := s.currentPrincipal(ctx, token)
	if err != nil {
		return err
	}
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return errors.New("session id is required")
	}
	if sessionID == principal.SessionID {
		return errors.New("current session must be ended with logout")
	}

	res, err := s.db.ExecContext(ctx, `
UPDATE sessions
SET revoked_at = NOW()
WHERE id = $1
  AND user_id = $2
  AND revoked_at IS NULL;
`, sessionID, principal.UserID)
	if err != nil {
		return fmt.Errorf("revoke session by id: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("session revoke rows affected: %w", err)
	}
	if affected == 0 {
		return ErrUnauthorized
	}

	return nil
}

func (s *Service) RevokeOtherSessions(ctx context.Context, token string) (int64, error) {
	principal, err := s.currentPrincipal(ctx, token)
	if err != nil {
		return 0, err
	}

	res, err := s.db.ExecContext(ctx, `
UPDATE sessions
SET revoked_at = NOW()
WHERE user_id = $1
  AND id <> $2
  AND revoked_at IS NULL
  AND expires_at > NOW();
`, principal.UserID, principal.SessionID)
	if err != nil {
		return 0, fmt.Errorf("revoke other sessions: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("other session revoke rows affected: %w", err)
	}

	return affected, nil
}

func (s *Service) SessionCookie(token string) *http.Cookie {
	return s.sessionCookieWithTTL(token, s.config.SessionTTL)
}

func (s *Service) SessionCookieForContext(ctx context.Context, token string) (*http.Cookie, error) {
	principal, err := s.currentPrincipal(ctx, token)
	if err != nil {
		return nil, err
	}
	ttl, err := s.sessionTTL(ctx, principal.OrganizationID)
	if err != nil {
		return nil, err
	}
	return s.sessionCookieWithTTL(token, ttl), nil
}

func (s *Service) sessionCookieWithTTL(token string, ttl time.Duration) *http.Cookie {
	return &http.Cookie{
		Name:     s.config.SessionCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   s.config.SecureCookies,
		MaxAge:   int(ttl.Seconds()),
	}
}

func (s *Service) ClearSessionCookie() *http.Cookie {
	return &http.Cookie{
		Name:     s.config.SessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   s.config.SecureCookies,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
	}
}

func (s *Service) TokenFromRequest(r *http.Request) string {
	cookie, err := r.Cookie(s.config.SessionCookieName)
	if err != nil {
		return ""
	}
	return cookie.Value
}

func (s *Service) validateCredentials(ctx context.Context, organizationID, email, name, password string) (string, string, error) {
	normalizedEmail := normalizeEmail(email)
	normalizedName := strings.TrimSpace(name)
	if normalizedEmail == "" || !strings.Contains(normalizedEmail, "@") {
		return "", "", errors.New("valid email is required")
	}
	if normalizedName == "" {
		return "", "", errors.New("name is required")
	}
	if err := s.validatePasswordWithPolicy(ctx, organizationID, password); err != nil {
		return "", "", err
	}

	return normalizedEmail, normalizedName, nil
}

func normalizeEmail(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func randomID(prefix string) (string, error) {
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate %s id: %w", prefix, err)
	}
	return fmt.Sprintf("%s_%s", prefix, hex.EncodeToString(buf)), nil
}

func randomToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate session token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil {
		return host
	}
	return strings.TrimSpace(r.RemoteAddr)
}

func truncate(value string, max int) string {
	if len(value) <= max {
		return value
	}
	return value[:max]
}

type sessionPrincipal struct {
	UserID         string
	SessionID      string
	OrganizationID string
}

type SessionPrincipal struct {
	UserID         string
	SessionID      string
	OrganizationID string
}

func (s *Service) currentPrincipal(ctx context.Context, token string) (sessionPrincipal, error) {
	if token == "" {
		return sessionPrincipal{}, ErrUnauthorized
	}

	var principal sessionPrincipal
	err := s.db.QueryRowContext(ctx, `
SELECT user_id, id, organization_id
FROM sessions
WHERE token_hash = $1
  AND revoked_at IS NULL
  AND expires_at > NOW();
`, hashToken(token)).Scan(&principal.UserID, &principal.SessionID, &principal.OrganizationID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return sessionPrincipal{}, ErrUnauthorized
		}
		return sessionPrincipal{}, fmt.Errorf("load current session principal: %w", err)
	}

	if err := CheckOrganization(ctx, principal.OrganizationID); err != nil {
		return sessionPrincipal{}, err
	}
	return principal, nil
}

func (s *Service) CurrentSessionPrincipal(ctx context.Context, token string) (SessionPrincipal, error) {
	principal, err := s.currentPrincipal(ctx, token)
	if err != nil {
		return SessionPrincipal{}, err
	}
	return SessionPrincipal{
		UserID:         principal.UserID,
		SessionID:      principal.SessionID,
		OrganizationID: principal.OrganizationID,
	}, nil
}

func describeDevice(userAgent string) string {
	ua := strings.ToLower(strings.TrimSpace(userAgent))
	switch {
	case ua == "":
		return "Unknown device"
	case strings.Contains(ua, "iphone"):
		return "iPhone"
	case strings.Contains(ua, "ipad"):
		return "iPad"
	case strings.Contains(ua, "android"):
		return "Android device"
	case strings.Contains(ua, "windows"):
		return "Windows"
	case strings.Contains(ua, "mac os x") || strings.Contains(ua, "macintosh"):
		return "macOS"
	case strings.Contains(ua, "linux"):
		return "Linux"
	default:
		return "Unknown device"
	}
}

func describeBrowser(userAgent string) string {
	ua := strings.ToLower(strings.TrimSpace(userAgent))
	switch {
	case ua == "":
		return "Unknown browser"
	case strings.Contains(ua, "edg/"):
		return "Microsoft Edge"
	case strings.Contains(ua, "chrome/") && !strings.Contains(ua, "edg/"):
		return "Google Chrome"
	case strings.Contains(ua, "firefox/"):
		return "Mozilla Firefox"
	case strings.Contains(ua, "safari/") && !strings.Contains(ua, "chrome/"):
		return "Safari"
	default:
		return "Unknown browser"
	}
}
