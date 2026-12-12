package permissions

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

type MFAPolicy struct {
	Mode          string    `json:"mode"`
	RequiredRoles []string  `json:"required_roles"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type UpdateMFAPolicyInput struct {
	Mode          string   `json:"mode"`
	RequiredRoles []string `json:"required_roles"`
}

type UpdateMemberMFAOverrideInput struct {
	Override string `json:"override"`
}

func (s *Service) GetMFAPolicy(ctx context.Context, spaceID string) (MFAPolicy, error) {
	row := s.db.QueryRowContext(ctx, `
SELECT mfa_mode, required_roles::text, updated_at
FROM space_auth_policies
WHERE space_id = $1;
`, spaceID)

	var policy MFAPolicy
	var rolesJSON string
	if err := row.Scan(&policy.Mode, &rolesJSON, &policy.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return MFAPolicy{
				Mode:          "optional",
				RequiredRoles: []string{},
				UpdatedAt:     time.Now().UTC(),
			}, nil
		}
		return MFAPolicy{}, fmt.Errorf("load mfa policy: %w", err)
	}
	if err := json.Unmarshal([]byte(rolesJSON), &policy.RequiredRoles); err != nil {
		return MFAPolicy{}, fmt.Errorf("decode mfa required roles: %w", err)
	}
	return policy, nil
}

func (s *Service) UpdateMFAPolicy(ctx context.Context, spaceID string, input UpdateMFAPolicyInput) (MFAPolicy, error) {
	mode, err := normalizeMFAPolicyMode(input.Mode)
	if err != nil {
		return MFAPolicy{}, err
	}
	requiredRoles, err := s.normalizePolicyRoles(ctx, spaceID, input.RequiredRoles)
	if err != nil {
		return MFAPolicy{}, err
	}
	if mode == "selected_roles" && len(requiredRoles) == 0 {
		return MFAPolicy{}, errors.New("select at least one role that requires 2fa")
	}
	if mode != "selected_roles" {
		requiredRoles = []string{}
	}
	requiredRolesJSON, err := json.Marshal(requiredRoles)
	if err != nil {
		return MFAPolicy{}, fmt.Errorf("marshal mfa required roles: %w", err)
	}

	_, err = s.db.ExecContext(ctx, `
INSERT INTO space_auth_policies (space_id, mfa_mode, required_roles, updated_at)
VALUES ($1, $2, $3, NOW())
ON CONFLICT (space_id) DO UPDATE
SET mfa_mode = EXCLUDED.mfa_mode,
    required_roles = EXCLUDED.required_roles,
    updated_at = NOW();
`, spaceID, mode, requiredRolesJSON)
	if err != nil {
		return MFAPolicy{}, fmt.Errorf("upsert mfa policy: %w", err)
	}
	return s.GetMFAPolicy(ctx, spaceID)
}

func (s *Service) UpdateMemberMFAOverride(ctx context.Context, spaceID, memberUserID string, input UpdateMemberMFAOverrideInput) error {
	override, err := normalizeMemberMFAOverride(input.Override)
	if err != nil {
		return err
	}

	var role string
	err = s.db.QueryRowContext(ctx, `
SELECT role
FROM space_members
WHERE space_id = $1 AND user_id = $2;
`, spaceID, memberUserID).Scan(&role)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return fmt.Errorf("load member for mfa override: %w", err)
	}

	if override == "not_required" && NormalizeRole(role) == RoleOwner {
		return errors.New("owners cannot be exempted from 2fa requirements")
	}

	if override == "inherit" {
		_, err = s.db.ExecContext(ctx, `
DELETE FROM space_member_auth_overrides
WHERE space_id = $1 AND user_id = $2;
`, spaceID, memberUserID)
		if err != nil {
			return fmt.Errorf("delete member mfa override: %w", err)
		}
		return nil
	}

	_, err = s.db.ExecContext(ctx, `
INSERT INTO space_member_auth_overrides (space_id, user_id, mfa_override, updated_at)
VALUES ($1, $2, $3, NOW())
ON CONFLICT (space_id, user_id) DO UPDATE
SET mfa_override = EXCLUDED.mfa_override,
    updated_at = NOW();
`, spaceID, memberUserID, override)
	if err != nil {
		return fmt.Errorf("upsert member mfa override: %w", err)
	}
	return nil
}

func (s *Service) normalizePolicyRoles(ctx context.Context, spaceID string, input []string) ([]string, error) {
	items := make([]string, 0, len(input))
	seen := map[string]struct{}{}
	for _, role := range input {
		role = NormalizeRole(role)
		if role == "" {
			continue
		}
		if _, ok := seen[role]; ok {
			continue
		}
		if _, err := s.ResolveRoleDefinition(ctx, spaceID, role); err != nil {
			if errors.Is(err, ErrNotFound) {
				return nil, fmt.Errorf("role %q does not exist", role)
			}
			return nil, err
		}
		seen[role] = struct{}{}
		items = append(items, role)
	}
	return items, nil
}

func normalizeMFAPolicyMode(value string) (string, error) {
	mode := strings.TrimSpace(strings.ToLower(value))
	switch mode {
	case "", "optional":
		return "optional", nil
	case "admins_and_above", "selected_roles", "all_members":
		return mode, nil
	default:
		return "", errors.New("invalid 2fa requirement mode")
	}
}

func normalizeMemberMFAOverride(value string) (string, error) {
	override := strings.TrimSpace(strings.ToLower(value))
	switch override {
	case "", "inherit":
		return "inherit", nil
	case "required", "not_required":
		return override, nil
	default:
		return "", errors.New("invalid 2fa override")
	}
}

func memberMFARequirement(role, mode string, requiredRoles []string, override string) (bool, string) {
	role = NormalizeRole(role)
	switch normalizeOverrideValue(override) {
	case "required":
		return true, "user override"
	case "not_required":
		if role == RoleOwner {
			break
		}
		return false, ""
	}

	switch normalizePolicyModeValue(mode) {
	case "all_members":
		return true, "all members"
	case "admins_and_above":
		if role == RoleOwner || role == RoleAdmin {
			return true, "admins and above"
		}
	case "selected_roles":
		for _, item := range requiredRoles {
			if NormalizeRole(item) == role {
				return true, "role requirement"
			}
		}
	}
	return false, ""
}

func normalizePolicyModeValue(value string) string {
	mode, err := normalizeMFAPolicyMode(value)
	if err != nil {
		return "optional"
	}
	return mode
}

func normalizeOverrideValue(value string) string {
	override, err := normalizeMemberMFAOverride(value)
	if err != nil {
		return "inherit"
	}
	return override
}
