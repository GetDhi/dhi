package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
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
	if len(strings.TrimSpace(input.NewPassword)) < s.config.PasswordMinLength {
		return fmt.Errorf("password must be at least %d characters", s.config.PasswordMinLength)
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
