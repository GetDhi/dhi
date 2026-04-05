package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type ForgotPasswordInput struct {
	Email string `json:"email"`
}

type ResetPasswordInput struct {
	Token       string `json:"token"`
	NewPassword string `json:"new_password"`
}

type VerifyEmailInput struct {
	Token string `json:"token"`
}

type MagicLinkInput struct {
	Email string `json:"email"`
}

func (s *Service) CreatePasswordResetToken(ctx context.Context, input ForgotPasswordInput) (string, error) {
	email := normalizeEmail(input.Email)
	if email == "" {
		return "", errors.New("valid email is required")
	}

	var userID string
	err := s.db.QueryRowContext(ctx, `SELECT id FROM users WHERE email = $1;`, email).Scan(&userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
		return "", fmt.Errorf("fetch user for password reset: %w", err)
	}

	token, err := randomToken()
	if err != nil {
		return "", err
	}
	tokenID, err := randomID("prt")
	if err != nil {
		return "", err
	}

	_, err = s.db.ExecContext(ctx, `
UPDATE password_reset_tokens
SET consumed_at = NOW()
WHERE user_id = $1 AND consumed_at IS NULL;
`, userID)
	if err != nil {
		return "", fmt.Errorf("expire prior password reset tokens: %w", err)
	}

	_, err = s.db.ExecContext(ctx, `
INSERT INTO password_reset_tokens (id, user_id, token_hash, expires_at)
VALUES ($1, $2, $3, $4);
`, tokenID, userID, hashToken(token), time.Now().UTC().Add(1*time.Hour))
	if err != nil {
		return "", fmt.Errorf("insert password reset token: %w", err)
	}

	return token, nil
}

func (s *Service) ResetPassword(ctx context.Context, input ResetPasswordInput) error {
	if strings.TrimSpace(input.Token) == "" {
		return errors.New("token is required")
	}
	if err := s.validatePasswordWithPolicy(ctx, input.NewPassword); err != nil {
		return err
	}

	var resetID string
	var userID string
	err := s.db.QueryRowContext(ctx, `
SELECT id, user_id
FROM password_reset_tokens
WHERE token_hash = $1
  AND consumed_at IS NULL
  AND expires_at > NOW();
`, hashToken(input.Token)).Scan(&resetID, &userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrUnauthorized
		}
		return fmt.Errorf("lookup password reset token: %w", err)
	}

	passwordHash, passwordAlgo, err := s.hasher.Hash(input.NewPassword)
	if err != nil {
		return fmt.Errorf("hash new password: %w", err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin password reset transaction: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
UPDATE users
SET password_hash = $2, password_algo = $3, updated_at = NOW()
WHERE id = $1;
`, userID, passwordHash, passwordAlgo)
	if err != nil {
		return fmt.Errorf("update password hash: %w", err)
	}

	_, err = tx.ExecContext(ctx, `
UPDATE password_reset_tokens
SET consumed_at = NOW()
WHERE id = $1;
`, resetID)
	if err != nil {
		return fmt.Errorf("consume password reset token: %w", err)
	}

	_, err = tx.ExecContext(ctx, `
UPDATE sessions
SET revoked_at = NOW()
WHERE user_id = $1 AND revoked_at IS NULL;
`, userID)
	if err != nil {
		return fmt.Errorf("revoke sessions after password reset: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit password reset transaction: %w", err)
	}

	return nil
}

func (s *Service) CreateEmailVerificationToken(ctx context.Context, userID string) (string, error) {
	if userID == "" {
		return "", ErrUnauthorized
	}

	token, err := randomToken()
	if err != nil {
		return "", err
	}
	tokenID, err := randomID("evt")
	if err != nil {
		return "", err
	}

	_, err = s.db.ExecContext(ctx, `
UPDATE email_verification_tokens
SET consumed_at = NOW()
WHERE user_id = $1 AND consumed_at IS NULL;
`, userID)
	if err != nil {
		return "", fmt.Errorf("expire prior email verification tokens: %w", err)
	}

	_, err = s.db.ExecContext(ctx, `
INSERT INTO email_verification_tokens (id, user_id, token_hash, expires_at)
VALUES ($1, $2, $3, $4);
`, tokenID, userID, hashToken(token), time.Now().UTC().Add(24*time.Hour))
	if err != nil {
		return "", fmt.Errorf("insert email verification token: %w", err)
	}

	return token, nil
}

func (s *Service) VerifyEmail(ctx context.Context, input VerifyEmailInput) error {
	if strings.TrimSpace(input.Token) == "" {
		return errors.New("token is required")
	}

	var tokenID string
	var userID string
	err := s.db.QueryRowContext(ctx, `
SELECT id, user_id
FROM email_verification_tokens
WHERE token_hash = $1
  AND consumed_at IS NULL
  AND expires_at > NOW();
`, hashToken(input.Token)).Scan(&tokenID, &userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrUnauthorized
		}
		return fmt.Errorf("lookup email verification token: %w", err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin email verification transaction: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
UPDATE users
SET email_verified = TRUE, updated_at = NOW()
WHERE id = $1;
`, userID)
	if err != nil {
		return fmt.Errorf("mark email verified: %w", err)
	}

	_, err = tx.ExecContext(ctx, `
UPDATE email_verification_tokens
SET consumed_at = NOW()
WHERE id = $1;
`, tokenID)
	if err != nil {
		return fmt.Errorf("consume email verification token: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit email verification transaction: %w", err)
	}

	return nil
}

func (s *Service) CreateMagicLinkToken(ctx context.Context, input MagicLinkInput) (string, error) {
	email := normalizeEmail(input.Email)
	if email == "" {
		return "", errors.New("valid email is required")
	}

	var userID string
	err := s.db.QueryRowContext(ctx, `SELECT id FROM users WHERE email = $1;`, email).Scan(&userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
		return "", fmt.Errorf("fetch user for magic link: %w", err)
	}

	token, err := randomToken()
	if err != nil {
		return "", err
	}
	tokenID, err := randomID("mlt")
	if err != nil {
		return "", err
	}

	_, err = s.db.ExecContext(ctx, `
UPDATE magic_link_tokens
SET consumed_at = NOW()
WHERE user_id = $1 AND consumed_at IS NULL;
`, userID)
	if err != nil {
		return "", fmt.Errorf("expire prior magic-link tokens: %w", err)
	}

	_, err = s.db.ExecContext(ctx, `
INSERT INTO magic_link_tokens (id, user_id, token_hash, expires_at, created_at)
VALUES ($1, $2, $3, $4, NOW());
`, tokenID, userID, hashToken(token), time.Now().UTC().Add(30*time.Minute))
	if err != nil {
		return "", fmt.Errorf("insert magic-link token: %w", err)
	}

	return token, nil
}

func (s *Service) VerifyMagicLink(ctx context.Context, token string, r *http.Request) (User, string, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return User{}, "", errors.New("token is required")
	}

	var tokenID string
	var userID string
	err := s.db.QueryRowContext(ctx, `
SELECT id, user_id
FROM magic_link_tokens
WHERE token_hash = $1
  AND consumed_at IS NULL
  AND expires_at > NOW();
`, hashToken(token)).Scan(&tokenID, &userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return User{}, "", ErrUnauthorized
		}
		return User{}, "", fmt.Errorf("lookup magic-link token: %w", err)
	}

	userRow := s.db.QueryRowContext(ctx, `
SELECT id, email, name, is_owner, email_verified, mfa_enabled, created_at, last_login_at
FROM users
WHERE id = $1;
`, userID)

	var user User
	if err := userRow.Scan(&user.ID, &user.Email, &user.Name, &user.IsOwner, &user.EmailVerified, &user.MFAEnabled, &user.CreatedAt, &user.LastLoginAt); err != nil {
		return User{}, "", fmt.Errorf("load user for magic link: %w", err)
	}

	sessionID, err := randomID("ses")
	if err != nil {
		return User{}, "", err
	}
	sessionToken, err := randomToken()
	if err != nil {
		return User{}, "", err
	}
	now := time.Now().UTC()
	sessionTTL, err := s.sessionTTL(ctx)
	if err != nil {
		return User{}, "", err
	}
	expiresAt := now.Add(sessionTTL)

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return User{}, "", fmt.Errorf("begin magic-link transaction: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
UPDATE magic_link_tokens
SET consumed_at = NOW()
WHERE id = $1;
`, tokenID)
	if err != nil {
		return User{}, "", fmt.Errorf("consume magic-link token: %w", err)
	}

	_, err = tx.ExecContext(ctx, `
UPDATE users
SET last_login_at = $2, updated_at = $2
WHERE id = $1;
`, user.ID, now)
	if err != nil {
		return User{}, "", fmt.Errorf("touch user after magic link: %w", err)
	}

	_, err = tx.ExecContext(ctx, `
INSERT INTO sessions (id, user_id, token_hash, ip, user_agent, expires_at, created_at, last_used_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $7);
`, sessionID, user.ID, hashToken(sessionToken), clientIP(r), truncate(r.UserAgent(), 512), expiresAt, now)
	if err != nil {
		return User{}, "", fmt.Errorf("insert magic-link session: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return User{}, "", fmt.Errorf("commit magic-link transaction: %w", err)
	}

	user.LastLoginAt = &now
	return user, sessionToken, nil
}
