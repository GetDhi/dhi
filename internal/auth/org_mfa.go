package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"dhi/internal/permissions"
)

type MFARequirementMode string

const (
	MFARequirementOptional       MFARequirementMode = "optional"
	MFARequirementAdminsAndAbove MFARequirementMode = "admins_and_above"
	MFARequirementSelectedRoles  MFARequirementMode = "selected_roles"
	MFARequirementAllMembers     MFARequirementMode = "all_members"
)

type MemberMFAOverride string

const (
	MemberMFAOverrideInherit     MemberMFAOverride = "inherit"
	MemberMFAOverrideRequired    MemberMFAOverride = "required"
	MemberMFAOverrideNotRequired MemberMFAOverride = "not_required"
)

var ErrMFAEnrollmentRequired = errors.New("multi-factor authentication enrollment required")

type MFAEnrollmentRequiredError struct {
	EnrollmentToken string
}

func (e *MFAEnrollmentRequiredError) Error() string {
	return ErrMFAEnrollmentRequired.Error()
}

func (e *MFAEnrollmentRequiredError) Unwrap() error {
	return ErrMFAEnrollmentRequired
}

type userMFARequirement struct {
	Required bool
	Spaces   []string
}

type enrollmentUserRecord struct {
	User         User
	RedirectPath string
}

func (s *Service) requiresMFAEnrollment(ctx context.Context, userID string) (userMFARequirement, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT sp.slug,
       sm.role,
       COALESCE(pol.mfa_mode, 'optional'),
       COALESCE(pol.required_roles, '[]'::jsonb)::text,
       COALESCE(ovr.mfa_override, 'inherit')
FROM space_members sm
JOIN spaces sp ON sp.id = sm.space_id
LEFT JOIN space_auth_policies pol ON pol.space_id = sm.space_id
LEFT JOIN space_member_auth_overrides ovr
  ON ovr.space_id = sm.space_id
 AND ovr.user_id = sm.user_id
WHERE sm.user_id = $1;
`, userID)
	if err != nil {
		return userMFARequirement{}, fmt.Errorf("list mfa requirement memberships: %w", err)
	}
	defer rows.Close()

	requirement := userMFARequirement{}
	for rows.Next() {
		var spaceSlug string
		var role string
		var mode string
		var requiredRolesJSON string
		var override string
		if err := rows.Scan(&spaceSlug, &role, &mode, &requiredRolesJSON, &override); err != nil {
			return userMFARequirement{}, fmt.Errorf("scan mfa requirement membership: %w", err)
		}
		requiredRoles, err := unmarshalStringSlice(requiredRolesJSON)
		if err != nil {
			return userMFARequirement{}, fmt.Errorf("decode required roles: %w", err)
		}
		if membershipRequiresMFA(role, MFARequirementMode(mode), requiredRoles, MemberMFAOverride(override)) {
			requirement.Required = true
			requirement.Spaces = append(requirement.Spaces, spaceSlug)
		}
	}
	if err := rows.Err(); err != nil {
		return userMFARequirement{}, fmt.Errorf("iterate mfa requirement memberships: %w", err)
	}
	return requirement, nil
}

func membershipRequiresMFA(role string, mode MFARequirementMode, requiredRoles []string, override MemberMFAOverride) bool {
	role = permissions.NormalizeRole(role)
	switch override {
	case MemberMFAOverrideRequired:
		return true
	case MemberMFAOverrideNotRequired:
		if role == permissions.RoleOwner {
			break
		}
		return false
	}

	switch mode {
	case MFARequirementAllMembers:
		return true
	case MFARequirementAdminsAndAbove:
		return role == permissions.RoleOwner || role == permissions.RoleAdmin
	case MFARequirementSelectedRoles:
		for _, item := range requiredRoles {
			if permissions.NormalizeRole(item) == role {
				return true
			}
		}
		return false
	default:
		return false
	}
}

func normalizeMFARequirementMode(value string) (MFARequirementMode, error) {
	mode := MFARequirementMode(strings.TrimSpace(strings.ToLower(value)))
	switch mode {
	case "", MFARequirementOptional:
		return MFARequirementOptional, nil
	case MFARequirementAdminsAndAbove, MFARequirementSelectedRoles, MFARequirementAllMembers:
		return mode, nil
	default:
		return "", errors.New("invalid mfa requirement mode")
	}
}

func normalizeMemberMFAOverride(value string) (MemberMFAOverride, error) {
	override := MemberMFAOverride(strings.TrimSpace(strings.ToLower(value)))
	switch override {
	case "", MemberMFAOverrideInherit:
		return MemberMFAOverrideInherit, nil
	case MemberMFAOverrideRequired, MemberMFAOverrideNotRequired:
		return override, nil
	default:
		return "", errors.New("invalid member mfa override")
	}
}

func normalizeRoleList(input []string) []string {
	seen := map[string]struct{}{}
	items := make([]string, 0, len(input))
	for _, role := range input {
		role = permissions.NormalizeRole(role)
		if role == "" {
			continue
		}
		if _, ok := seen[role]; ok {
			continue
		}
		seen[role] = struct{}{}
		items = append(items, role)
	}
	return items
}

func (s *Service) createMFAEnrollmentToken(ctx context.Context, userID, redirectPath string) (string, error) {
	token, err := randomToken()
	if err != nil {
		return "", err
	}
	id, err := randomID("mfe")
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(redirectPath) == "" {
		redirectPath = AdminPath(ctx, "")
	}
	_, err = s.db.ExecContext(ctx, `
INSERT INTO mfa_enrollment_tokens (id, user_id, token_hash, redirect_path, expires_at)
VALUES ($1, $2, $3, $4, $5);
`, id, userID, hashToken(token), redirectPath, time.Now().UTC().Add(10*time.Minute))
	if err != nil {
		return "", fmt.Errorf("insert mfa enrollment token: %w", err)
	}
	return token, nil
}

func (s *Service) loadEnrollmentUser(ctx context.Context, enrollmentToken string) (enrollmentUserRecord, error) {
	enrollmentToken = strings.TrimSpace(enrollmentToken)
	if enrollmentToken == "" {
		return enrollmentUserRecord{}, ErrUnauthorized
	}

	var user User
	var redirectPath string
	err := s.db.QueryRowContext(ctx, `
SELECT u.id, u.email, u.name, u.is_owner, u.email_verified, u.mfa_enabled, u.created_at, u.last_login_at,
       t.redirect_path
FROM mfa_enrollment_tokens t
JOIN users u ON u.id = t.user_id
WHERE t.token_hash = $1
  AND t.consumed_at IS NULL
  AND t.expires_at > NOW();
`, hashToken(enrollmentToken)).Scan(
		&user.ID,
		&user.Email,
		&user.Name,
		&user.IsOwner,
		&user.EmailVerified,
		&user.MFAEnabled,
		&user.CreatedAt,
		&user.LastLoginAt,
		&redirectPath,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return enrollmentUserRecord{}, ErrUnauthorized
		}
		return enrollmentUserRecord{}, fmt.Errorf("load mfa enrollment token: %w", err)
	}

	user, err = s.loadUserByID(ctx, user.ID)
	if err != nil {
		return enrollmentUserRecord{}, err
	}

	return enrollmentUserRecord{
		User:         user,
		RedirectPath: redirectPath,
	}, nil
}

func (s *Service) consumeEnrollmentToken(ctx context.Context, enrollmentToken string) (string, error) {
	enrollmentToken = strings.TrimSpace(enrollmentToken)
	if enrollmentToken == "" {
		return "", ErrUnauthorized
	}

	var redirectPath string
	err := s.db.QueryRowContext(ctx, `
UPDATE mfa_enrollment_tokens
SET consumed_at = NOW()
WHERE token_hash = $1
  AND consumed_at IS NULL
  AND expires_at > NOW()
RETURNING redirect_path;
`, hashToken(enrollmentToken)).Scan(&redirectPath)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrUnauthorized
		}
		return "", fmt.Errorf("consume mfa enrollment token: %w", err)
	}

	if strings.TrimSpace(redirectPath) == "" {
		redirectPath = AdminPath(ctx, "")
	}
	return redirectPath, nil
}

func enrollmentRedirectPath(ctx context.Context, token, organizationSlug string) string {
	params := url.Values{}
	params.Set("enroll_token", token)
	if strings.TrimSpace(organizationSlug) != "" {
		params.Set("org", organizationSlug)
	}
	return AdminPath(ctx, "login?") + params.Encode()
}
