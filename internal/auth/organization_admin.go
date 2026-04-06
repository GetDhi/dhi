package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type UpdateOrganizationInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type CreateOrganizationInput struct {
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
}

func (s *Service) UpdateOrganization(ctx context.Context, token string, input UpdateOrganizationInput) (OrganizationSummary, error) {
	user, err := s.CurrentUser(ctx, token)
	if err != nil {
		return OrganizationSummary{}, err
	}
	if !user.IsOwner {
		return OrganizationSummary{}, ErrUnauthorized
	}

	name := strings.TrimSpace(input.Name)
	if name == "" {
		return OrganizationSummary{}, errors.New("organization name is required")
	}
	description := strings.TrimSpace(input.Description)

	_, err = s.db.ExecContext(ctx, `
UPDATE organizations
SET name = $2,
    description = $3,
    updated_at = NOW()
WHERE id = $1;
`, user.Organization.ID, name, description)
	if err != nil {
		return OrganizationSummary{}, fmt.Errorf("update organization: %w", err)
	}

	return s.organizationBySlug(ctx, user.Organization.Slug)
}

func (s *Service) CreateOrganizationFromCurrentUser(ctx context.Context, token string, input CreateOrganizationInput, r *http.Request) (User, string, error) {
	currentUser, err := s.CurrentUser(ctx, token)
	if err != nil {
		return User{}, "", err
	}
	if !currentUser.IsOwner {
		return User{}, "", ErrUnauthorized
	}

	name := strings.TrimSpace(input.Name)
	if name == "" {
		return User{}, "", errors.New("organization name is required")
	}
	slug := normalizeOrganizationSlug(input.Slug)
	if slug == "" {
		slug = normalizeOrganizationSlug(name)
	}
	if slug == "" {
		return User{}, "", errors.New("organization slug is required")
	}
	description := strings.TrimSpace(input.Description)

	var passwordHash string
	var passwordAlgo string
	var emailVerified bool
	var mfaEnabled bool
	err = s.db.QueryRowContext(ctx, `
SELECT password_hash, password_algo, email_verified, mfa_enabled
FROM users
WHERE id = $1;
`, currentUser.ID).Scan(&passwordHash, &passwordAlgo, &emailVerified, &mfaEnabled)
	if err != nil {
		return User{}, "", fmt.Errorf("load current user credentials: %w", err)
	}

	currentPolicy, err := s.GetSecurityPolicyForOrganization(ctx, currentUser.Organization.ID)
	if err != nil {
		return User{}, "", err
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
	sessionTTL, err := s.sessionTTL(ctx, currentUser.Organization.ID)
	if err != nil {
		return User{}, "", err
	}
	expiresAt := now.Add(sessionTTL)

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return User{}, "", fmt.Errorf("begin organization create transaction: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
INSERT INTO organizations (id, slug, name, description, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $5);
`, orgID, slug, name, description, now)
	if err != nil {
		return User{}, "", fmt.Errorf("insert organization: %w", err)
	}

	_, err = tx.ExecContext(ctx, `
INSERT INTO users (id, organization_id, email, password_hash, password_algo, name, is_owner, email_verified, mfa_enabled, created_at, updated_at, last_login_at)
VALUES ($1, $2, $3, $4, $5, $6, TRUE, $7, FALSE, $8, $8, $8);
`, userID, orgID, currentUser.Email, passwordHash, passwordAlgo, currentUser.Name, emailVerified, now)
	if err != nil {
		return User{}, "", fmt.Errorf("insert organization owner: %w", err)
	}

	_, err = tx.ExecContext(ctx, `
INSERT INTO auth_settings (id, organization_id, session_ttl_hours, password_min_length, require_uppercase, require_numbers, require_special, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);
`, orgID, orgID, currentPolicy.SessionTTLHours, currentPolicy.PasswordMinLength, currentPolicy.RequireUppercase, currentPolicy.RequireNumbers, currentPolicy.RequireSpecial, now)
	if err != nil {
		return User{}, "", fmt.Errorf("insert organization auth settings: %w", err)
	}

	_, err = tx.ExecContext(ctx, `
INSERT INTO sessions (id, organization_id, user_id, token_hash, ip, user_agent, expires_at, created_at, last_used_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $8);
`, sessionID, orgID, userID, hashToken(sessionToken), clientIP(r), truncate(r.UserAgent(), 512), expiresAt, now)
	if err != nil {
		return User{}, "", fmt.Errorf("insert organization owner session: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return User{}, "", fmt.Errorf("commit organization create transaction: %w", err)
	}

	return User{
		ID:            userID,
		Email:         currentUser.Email,
		Name:          currentUser.Name,
		IsOwner:       true,
		Organization:  OrganizationSummary{ID: orgID, Slug: slug, Name: name, Description: description, CreatedAt: now, UpdatedAt: now},
		EmailVerified: emailVerified,
		MFAEnabled:    false,
		CreatedAt:     now,
		LastLoginAt:   &now,
	}, sessionToken, nil
}
