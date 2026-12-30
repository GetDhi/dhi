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
	Email            string `json:"email"`
	OrganizationSlug string `json:"organization_slug"`
}

type ResetPasswordInput struct {
	Token       string `json:"token"`
	NewPassword string `json:"new_password"`
}

type VerifyEmailInput struct {
	Token string `json:"token"`
}

type MagicLinkInput struct {
	Email            string `json:"email"`
	OrganizationSlug string `json:"organization_slug"`
}

func (s *Service) CreatePasswordResetToken(ctx context.Context, input ForgotPasswordInput) (string, error) {
	email := normalizeEmail(input.Email)
	if email == "" {
		return "", errors.New("valid email is required")
	}

	org, err := s.organizationBySlug(ctx, input.OrganizationSlug)
	if err != nil {
		return "", err
	}

	if err := CheckOrganization(ctx, org.ID); err != nil {
		return "", err
	}
	var userID string
	err = s.db.QueryRowContext(ctx, `SELECT id FROM users WHERE organization_id = $1 AND email = $2 AND NOT invitation_pending;`, org.ID, email).Scan(&userID)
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

	var resetID string
	var userID string
	var organizationID string
	err := s.db.QueryRowContext(ctx, `
SELECT prt.id, prt.user_id, u.organization_id
FROM password_reset_tokens prt
JOIN users u ON u.id = prt.user_id
WHERE prt.token_hash = $1
  AND prt.consumed_at IS NULL
  AND prt.expires_at > NOW();
`, hashToken(input.Token)).Scan(&resetID, &userID, &organizationID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrUnauthorized
		}
		return fmt.Errorf("lookup password reset token: %w", err)
	}
	if err := CheckOrganization(ctx, organizationID); err != nil {
		return err
	}
	if err := s.validatePasswordWithPolicy(ctx, organizationID, input.NewPassword); err != nil {
		return err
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

	var locked string
	if err = tx.QueryRowContext(ctx, `UPDATE password_reset_tokens SET consumed_at=NOW() WHERE id=$1 AND consumed_at IS NULL AND expires_at>NOW() RETURNING id`, resetID).Scan(&locked); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrUnauthorized
		}
		return err
	}

	_, err = tx.ExecContext(ctx, `
UPDATE users
SET password_hash = $2, password_algo = $3, updated_at = NOW()
WHERE id = $1;
`, userID, passwordHash, passwordAlgo)
	if err != nil {
		return fmt.Errorf("update password hash: %w", err)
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

	var orgID string
	if err := s.db.QueryRowContext(ctx, `SELECT organization_id FROM users WHERE id=$1`, userID).Scan(&orgID); err != nil {
		return err
	}
	if err := CheckOrganization(ctx, orgID); err != nil {
		return err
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

	org, err := s.organizationBySlug(ctx, input.OrganizationSlug)
	if err != nil {
		return "", err
	}

	if err := CheckOrganization(ctx, org.ID); err != nil {
		return "", err
	}
	var userID string
	err = s.db.QueryRowContext(ctx, `SELECT id FROM users WHERE organization_id = $1 AND email = $2 AND NOT invitation_pending;`, org.ID, email).Scan(&userID)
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
	var organizationID string
	err := s.db.QueryRowContext(ctx, `
SELECT mlt.id, mlt.user_id, u.organization_id
FROM magic_link_tokens mlt
JOIN users u ON u.id = mlt.user_id
WHERE mlt.token_hash = $1
  AND mlt.consumed_at IS NULL
  AND mlt.expires_at > NOW();
`, hashToken(token)).Scan(&tokenID, &userID, &organizationID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return User{}, "", ErrUnauthorized
		}
		return User{}, "", fmt.Errorf("lookup magic-link token: %w", err)
	}

	if err := CheckOrganization(ctx, organizationID); err != nil {
		return User{}, "", err
	}
	userRow := s.db.QueryRowContext(ctx, `
SELECT u.id, u.email, u.name, u.is_owner, o.id, o.name, o.slug, o.description, o.created_at, o.updated_at, u.email_verified, u.mfa_enabled, u.created_at, u.last_login_at
FROM users u
JOIN organizations o ON o.id = u.organization_id
WHERE u.id = $1;
`, userID)

	var user User
	if err := userRow.Scan(&user.ID, &user.Email, &user.Name, &user.IsOwner, &user.Organization.ID, &user.Organization.Name, &user.Organization.Slug, &user.Organization.Description, &user.Organization.CreatedAt, &user.Organization.UpdatedAt, &user.EmailVerified, &user.MFAEnabled, &user.CreatedAt, &user.LastLoginAt); err != nil {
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
	sessionTTL, err := s.sessionTTL(ctx, organizationID)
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
INSERT INTO sessions (id, organization_id, user_id, token_hash, ip, user_agent, expires_at, created_at, last_used_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $8);
`, sessionID, organizationID, user.ID, hashToken(sessionToken), clientIP(r), truncate(r.UserAgent(), 512), expiresAt, now)
	if err != nil {
		return User{}, "", fmt.Errorf("insert magic-link session: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return User{}, "", fmt.Errorf("commit magic-link transaction: %w", err)
	}

	user.LastLoginAt = &now
	return user, sessionToken, nil
}

// PasswordResetDetails identifies the account from the token, never from a URL hint.
func (s *Service) PasswordResetDetails(ctx context.Context, token string) (InvitationDetails, error) {
	var v InvitationDetails
	var orgID string
	err := s.db.QueryRowContext(ctx, `SELECT u.organization_id,u.email,u.name FROM password_reset_tokens t JOIN users u ON u.id=t.user_id WHERE t.token_hash=$1 AND t.consumed_at IS NULL AND t.expires_at>NOW() AND NOT u.invitation_pending`, hashToken(token)).Scan(&orgID, &v.Email, &v.Name)
	if errors.Is(err, sql.ErrNoRows) {
		return v, ErrUnauthorized
	}
	if err != nil {
		return v, err
	}
	if err = CheckOrganization(ctx, orgID); err != nil {
		return v, err
	}
	v.Organization, err = s.organizationByID(ctx, orgID)
	if err != nil {
		return v, err
	}
	v.Policy, err = s.GetSecurityPolicyForOrganization(ctx, orgID)
	return v, err
}
