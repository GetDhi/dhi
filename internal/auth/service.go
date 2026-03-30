package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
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
	db     *sql.DB
	config config.AuthConfig
	hasher PasswordHasher
	appEnv string
}

type User struct {
	ID            string     `json:"id"`
	Email         string     `json:"email"`
	Name          string     `json:"name"`
	IsOwner       bool       `json:"is_owner"`
	EmailVerified bool       `json:"email_verified"`
	CreatedAt     time.Time  `json:"created_at"`
	LastLoginAt   *time.Time `json:"last_login_at,omitempty"`
}

type SetupInput struct {
	Email    string `json:"email"`
	Name     string `json:"name"`
	Password string `json:"password"`
}

type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type UpdateProfileInput struct {
	Name            string `json:"name"`
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

func NewService(db *sql.DB, cfg config.AuthConfig, appEnv string) *Service {
	return &Service{
		db:     db,
		config: cfg,
		hasher: NewPasswordHasher(),
		appEnv: appEnv,
	}
}

func (s *Service) IsDevelopment() bool {
	return strings.EqualFold(s.appEnv, "development")
}

func (s *Service) SetupRequired(ctx context.Context) (bool, error) {
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users;`).Scan(&count); err != nil {
		return false, fmt.Errorf("count users: %w", err)
	}
	return count == 0, nil
}

func (s *Service) CreateInitialUser(ctx context.Context, input SetupInput, r *http.Request) (User, string, error) {
	setupRequired, err := s.SetupRequired(ctx)
	if err != nil {
		return User{}, "", err
	}
	if !setupRequired {
		return User{}, "", ErrSetupAlreadyComplete
	}

	email, name, err := s.validateCredentials(input.Email, input.Name, input.Password)
	if err != nil {
		return User{}, "", err
	}

	passwordHash, passwordAlgo, err := s.hasher.Hash(input.Password)
	if err != nil {
		return User{}, "", fmt.Errorf("hash password: %w", err)
	}

	now := time.Now().UTC()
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
	expiresAt := now.Add(s.config.SessionTTL)
	ipAddress := clientIP(r)
	userAgent := truncate(r.UserAgent(), 512)

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return User{}, "", fmt.Errorf("begin setup transaction: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
INSERT INTO users (id, email, password_hash, password_algo, name, is_owner, created_at, updated_at, last_login_at)
VALUES ($1, $2, $3, $4, $5, TRUE, $6, $6, $6);
`, userID, email, passwordHash, passwordAlgo, name, now)
	if err != nil {
		return User{}, "", fmt.Errorf("insert initial user: %w", err)
	}

	_, err = tx.ExecContext(ctx, `
INSERT INTO sessions (id, user_id, token_hash, ip, user_agent, expires_at, created_at, last_used_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $7);
`, sessionID, userID, tokenHash, ipAddress, userAgent, expiresAt, now)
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
		EmailVerified: false,
		CreatedAt:     now,
		LastLoginAt:   &now,
	}, sessionToken, nil
}

func (s *Service) Login(ctx context.Context, input LoginInput, r *http.Request) (User, string, error) {
	email := normalizeEmail(input.Email)
	if email == "" || strings.TrimSpace(input.Password) == "" {
		return User{}, "", ErrInvalidCredentials
	}

	row := s.db.QueryRowContext(ctx, `
SELECT id, email, password_hash, password_algo, name, is_owner, email_verified, created_at, last_login_at
FROM users
WHERE email = $1;
`, email)

	var user User
	var passwordHash string
	var passwordAlgo string
	if err := row.Scan(
		&user.ID,
		&user.Email,
		&passwordHash,
		&passwordAlgo,
		&user.Name,
		&user.IsOwner,
		&user.EmailVerified,
		&user.CreatedAt,
		&user.LastLoginAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return User{}, "", ErrInvalidCredentials
		}
		return User{}, "", fmt.Errorf("fetch user by email: %w", err)
	}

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

	now := time.Now().UTC()
	sessionID, err := randomID("ses")
	if err != nil {
		return User{}, "", err
	}
	sessionToken, err := randomToken()
	if err != nil {
		return User{}, "", err
	}
	expiresAt := now.Add(s.config.SessionTTL)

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
INSERT INTO sessions (id, user_id, token_hash, ip, user_agent, expires_at, created_at, last_used_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $7);
`, sessionID, user.ID, hashToken(sessionToken), clientIP(r), truncate(r.UserAgent(), 512), expiresAt, now)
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
SELECT u.id, u.email, u.name, u.is_owner, u.email_verified, u.created_at, u.last_login_at
FROM sessions s
JOIN users u ON u.id = s.user_id
WHERE s.token_hash = $1
  AND s.revoked_at IS NULL
  AND s.expires_at > NOW();
`, hashToken(token))

	var user User
	if err := row.Scan(
		&user.ID,
		&user.Email,
		&user.Name,
		&user.IsOwner,
		&user.EmailVerified,
		&user.CreatedAt,
		&user.LastLoginAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return User{}, ErrUnauthorized
		}
		return User{}, fmt.Errorf("query current user: %w", err)
	}

	_, err := s.db.ExecContext(ctx, `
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

	nextName := strings.TrimSpace(input.Name)
	if nextName == "" {
		return User{}, errors.New("name is required")
	}

	changePassword := strings.TrimSpace(input.NewPassword) != ""
	if changePassword && len(strings.TrimSpace(input.NewPassword)) < s.config.PasswordMinLength {
		return User{}, fmt.Errorf("password must be at least %d characters", s.config.PasswordMinLength)
	}
	if changePassword && strings.TrimSpace(input.CurrentPassword) == "" {
		return User{}, errors.New("current password is required to set a new password")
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

	_, err = tx.ExecContext(ctx, `
UPDATE users
SET name = $2, updated_at = NOW()
WHERE id = $1;
`, currentUser.ID, nextName)
	if err != nil {
		return User{}, fmt.Errorf("update profile name: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return User{}, fmt.Errorf("commit profile update transaction: %w", err)
	}

	currentUser.Name = nextName
	return currentUser, nil
}

func (s *Service) SessionCookie(token string) *http.Cookie {
	return &http.Cookie{
		Name:     s.config.SessionCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   s.config.SecureCookies,
		MaxAge:   int(s.config.SessionTTL.Seconds()),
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

func (s *Service) validateCredentials(email, name, password string) (string, string, error) {
	normalizedEmail := normalizeEmail(email)
	normalizedName := strings.TrimSpace(name)
	if normalizedEmail == "" || !strings.Contains(normalizedEmail, "@") {
		return "", "", errors.New("valid email is required")
	}
	if normalizedName == "" {
		return "", "", errors.New("name is required")
	}
	if len(strings.TrimSpace(password)) < s.config.PasswordMinLength {
		return "", "", fmt.Errorf("password must be at least %d characters", s.config.PasswordMinLength)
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
