package schema

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

func (s *Service) TransferSpacePreflight(ctx context.Context, userID, spaceSlug string, input SpaceTransferInput) (SpaceTransferPreflight, error) {
	space, err := s.GetSpace(ctx, userID, spaceSlug)
	if err != nil {
		return SpaceTransferPreflight{}, err
	}
	if !strings.EqualFold(strings.TrimSpace(space.Role), "owner") {
		return SpaceTransferPreflight{}, ErrForbidden
	}

	targetSlug := strings.ToLower(strings.TrimSpace(input.TargetOrganizationSlug))
	if targetSlug == "" {
		return SpaceTransferPreflight{}, errors.New("target organization is required")
	}

	var targetOrganizationID string
	var targetOrganizationName string
	err = s.db.QueryRowContext(ctx, `
SELECT id, name
FROM organizations
WHERE slug = $1;
`, targetSlug).Scan(&targetOrganizationID, &targetOrganizationName)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return SpaceTransferPreflight{}, ErrNotFound
		}
		return SpaceTransferPreflight{}, fmt.Errorf("load target organization: %w", err)
	}
	if targetOrganizationID == space.OrganizationID {
		return SpaceTransferPreflight{}, errors.New("space is already in the selected organization")
	}

	var targetOperatorID string
	err = s.db.QueryRowContext(ctx, `
SELECT target.id
FROM users source
JOIN users target
  ON target.email = source.email
 AND target.organization_id = $2
WHERE source.id = $1
  AND target.is_owner = TRUE;
`, userID, targetOrganizationID).Scan(&targetOperatorID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return SpaceTransferPreflight{}, ErrForbidden
		}
		return SpaceTransferPreflight{}, fmt.Errorf("resolve target organization access: %w", err)
	}

	rows, err := s.db.QueryContext(ctx, `
WITH member_refs AS (
  SELECT sm.user_id, sm.role, sm.joined_at, TRUE AS is_member
  FROM space_members sm
  WHERE sm.space_id = $1
), actor_refs AS (
  SELECT created_by AS user_id, ''::text AS role, NOW() AS joined_at, FALSE AS is_member
  FROM spaces
  WHERE id = $1
  UNION
  SELECT created_by, ''::text, NOW(), FALSE
  FROM collections
  WHERE space_id = $1
  UNION
  SELECT created_by, ''::text, NOW(), FALSE
  FROM entries
  WHERE space_id = $1
  UNION
  SELECT updated_by, ''::text, NOW(), FALSE
  FROM entries
  WHERE space_id = $1
  UNION
  SELECT created_by, ''::text, NOW(), FALSE
  FROM entry_versions
  WHERE space_id = $1
  UNION
  SELECT created_by, ''::text, NOW(), FALSE
  FROM assets
  WHERE space_id = $1
  UNION
  SELECT created_by, ''::text, NOW(), FALSE
  FROM api_keys
  WHERE space_id = $1
  UNION
  SELECT created_by, ''::text, NOW(), FALSE
  FROM newsletter_issues
  WHERE space_id = $1
), refs AS (
  SELECT * FROM member_refs
  UNION ALL
  SELECT * FROM actor_refs
), dedup AS (
  SELECT user_id, MAX(role) AS role, MIN(joined_at) AS joined_at, BOOL_OR(is_member) AS is_member
  FROM refs
  GROUP BY user_id
)
SELECT src.id,
       src.email,
       src.name,
       dedup.role,
       dedup.joined_at,
       dedup.is_member,
       COALESCE(target.id, ''),
       COALESCE(target.name, '')
FROM dedup
JOIN users src ON src.id = dedup.user_id
LEFT JOIN users target
  ON target.organization_id = $2
 AND target.email = src.email
ORDER BY dedup.is_member DESC, dedup.joined_at ASC, src.email ASC;
`, space.ID, targetOrganizationID)
	if err != nil {
		return SpaceTransferPreflight{}, fmt.Errorf("build transfer preflight: %w", err)
	}
	defer rows.Close()

	preflight := SpaceTransferPreflight{
		SourceOrganizationID:   space.OrganizationID,
		TargetOrganizationID:   targetOrganizationID,
		TargetOrganizationSlug: targetSlug,
		TargetOrganizationName: targetOrganizationName,
	}
	for rows.Next() {
		var mapping SpaceTransferMemberMapping
		if err := rows.Scan(
			&mapping.SourceUserID,
			&mapping.Email,
			&mapping.Name,
			&mapping.Role,
			&mapping.JoinedAt,
			&mapping.IsMember,
			&mapping.TargetUserID,
			&mapping.TargetName,
		); err != nil {
			return SpaceTransferPreflight{}, fmt.Errorf("scan transfer preflight: %w", err)
		}
		if strings.TrimSpace(mapping.TargetUserID) == "" {
			mapping.Status = "unresolved"
			preflight.UnresolvedCount++
		} else {
			mapping.Status = "ready"
		}
		preflight.MemberMappings = append(preflight.MemberMappings, mapping)
	}
	if err := rows.Err(); err != nil {
		return SpaceTransferPreflight{}, fmt.Errorf("iterate transfer preflight: %w", err)
	}

	return preflight, nil
}

func (s *Service) TransferSpace(ctx context.Context, userID, spaceSlug string, input SpaceTransferInput) (Space, error) {
	preflight, err := s.TransferSpacePreflight(ctx, userID, spaceSlug, input)
	if err != nil {
		return Space{}, err
	}
	if preflight.UnresolvedCount > 0 {
		return Space{}, errors.New("space transfer requires matching users in the target organization for every carried reference")
	}

	space, err := s.GetSpace(ctx, userID, spaceSlug)
	if err != nil {
		return Space{}, err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Space{}, fmt.Errorf("begin transfer transaction: %w", err)
	}
	defer tx.Rollback()

	for _, mapping := range preflight.MemberMappings {
		if mapping.TargetUserID == "" || mapping.TargetUserID == mapping.SourceUserID {
			continue
		}
		if _, err := tx.ExecContext(ctx, `UPDATE spaces SET created_by = $2 WHERE id = $1 AND created_by = $3;`, space.ID, mapping.TargetUserID, mapping.SourceUserID); err != nil {
			return Space{}, fmt.Errorf("remap space owner: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `UPDATE collections SET created_by = $2 WHERE space_id = $1 AND created_by = $3;`, space.ID, mapping.TargetUserID, mapping.SourceUserID); err != nil {
			return Space{}, fmt.Errorf("remap collection creator: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `UPDATE entries SET created_by = $2 WHERE space_id = $1 AND created_by = $3;`, space.ID, mapping.TargetUserID, mapping.SourceUserID); err != nil {
			return Space{}, fmt.Errorf("remap entry creator: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `UPDATE entries SET updated_by = $2 WHERE space_id = $1 AND updated_by = $3;`, space.ID, mapping.TargetUserID, mapping.SourceUserID); err != nil {
			return Space{}, fmt.Errorf("remap entry updater: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `UPDATE entry_versions SET created_by = $2 WHERE space_id = $1 AND created_by = $3;`, space.ID, mapping.TargetUserID, mapping.SourceUserID); err != nil {
			return Space{}, fmt.Errorf("remap entry version creator: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `UPDATE assets SET created_by = $2 WHERE space_id = $1 AND created_by = $3;`, space.ID, mapping.TargetUserID, mapping.SourceUserID); err != nil {
			return Space{}, fmt.Errorf("remap asset creator: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `UPDATE api_keys SET created_by = $2 WHERE space_id = $1 AND created_by = $3;`, space.ID, mapping.TargetUserID, mapping.SourceUserID); err != nil {
			return Space{}, fmt.Errorf("remap api key creator: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `UPDATE newsletter_issues SET created_by = $2 WHERE space_id = $1 AND created_by = $3;`, space.ID, mapping.TargetUserID, mapping.SourceUserID); err != nil {
			return Space{}, fmt.Errorf("remap newsletter issue creator: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `UPDATE audit_logs SET actor_id = $2 WHERE space_id = $1 AND actor_id = $3;`, space.ID, mapping.TargetUserID, mapping.SourceUserID); err != nil {
			return Space{}, fmt.Errorf("remap audit actor: %w", err)
		}
	}

	overrideRows, err := tx.QueryContext(ctx, `
SELECT ovr.user_id, ovr.mfa_override, ovr.created_at
FROM space_member_auth_overrides ovr
WHERE ovr.space_id = $1;
`, space.ID)
	if err != nil {
		return Space{}, fmt.Errorf("load member auth overrides: %w", err)
	}
	type memberOverride struct {
		UserID      string
		MFAOverride string
		CreatedAt   time.Time
	}
	var overrides []memberOverride
	for overrideRows.Next() {
		var item memberOverride
		if err := overrideRows.Scan(&item.UserID, &item.MFAOverride, &item.CreatedAt); err != nil {
			overrideRows.Close()
			return Space{}, fmt.Errorf("scan member auth override: %w", err)
		}
		overrides = append(overrides, item)
	}
	if err := overrideRows.Err(); err != nil {
		overrideRows.Close()
		return Space{}, fmt.Errorf("iterate member auth overrides: %w", err)
	}
	overrideRows.Close()

	if _, err := tx.ExecContext(ctx, `
DELETE FROM space_member_auth_overrides
WHERE space_id = $1;
`, space.ID); err != nil {
		return Space{}, fmt.Errorf("clear member auth overrides: %w", err)
	}

	mappingBySource := make(map[string]string, len(preflight.MemberMappings))
	for _, mapping := range preflight.MemberMappings {
		if mapping.TargetUserID != "" {
			mappingBySource[mapping.SourceUserID] = mapping.TargetUserID
		}
	}
	for _, override := range overrides {
		targetUserID := mappingBySource[override.UserID]
		if targetUserID == "" {
			continue
		}
		if _, err := tx.ExecContext(ctx, `
INSERT INTO space_member_auth_overrides (space_id, user_id, mfa_override, created_at, updated_at)
VALUES ($1, $2, $3, $4, NOW());
`, space.ID, targetUserID, override.MFAOverride, override.CreatedAt); err != nil {
			return Space{}, fmt.Errorf("remap member auth overrides: %w", err)
		}
	}

	if _, err := tx.ExecContext(ctx, `
DELETE FROM space_members
WHERE space_id = $1;
`, space.ID); err != nil {
		return Space{}, fmt.Errorf("clear space members: %w", err)
	}

	for _, mapping := range preflight.MemberMappings {
		if !mapping.IsMember || mapping.TargetUserID == "" {
			continue
		}
		if _, err := tx.ExecContext(ctx, `
INSERT INTO space_members (user_id, space_id, role, joined_at)
VALUES ($1, $2, $3, $4);
`, mapping.TargetUserID, space.ID, firstNonEmpty(mapping.Role, "editor"), mapping.JoinedAt); err != nil {
			return Space{}, fmt.Errorf("insert remapped member: %w", err)
		}
	}

	if _, err := tx.ExecContext(ctx, `
UPDATE spaces
SET organization_id = $2,
    updated_at = NOW()
WHERE id = $1;
`, space.ID, preflight.TargetOrganizationID); err != nil {
		return Space{}, fmt.Errorf("update space organization: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return Space{}, fmt.Errorf("commit space transfer transaction: %w", err)
	}

	var currentEmail string
	if err := s.db.QueryRowContext(ctx, `SELECT email FROM users WHERE id = $1;`, userID).Scan(&currentEmail); err != nil {
		return Space{}, fmt.Errorf("load current user email after transfer: %w", err)
	}
	var targetUserID string
	if err := s.db.QueryRowContext(ctx, `
SELECT id
FROM users
WHERE organization_id = $1 AND email = $2;
`, preflight.TargetOrganizationID, currentEmail).Scan(&targetUserID); err != nil {
		return Space{}, fmt.Errorf("load target organization user after transfer: %w", err)
	}
	return s.GetSpace(ctx, targetUserID, spaceSlug)
}
