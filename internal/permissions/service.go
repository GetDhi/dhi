package permissions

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
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

var ErrNotFound = errors.New("not found")
var ErrForbidden = errors.New("forbidden")
var ErrUnauthorized = errors.New("unauthorized")
var ErrRoleExists = errors.New("a role with this name already exists")
var ErrMemberExists = errors.New("this user is already a member; use Change role to update access")

type Service struct {
	db *sql.DB
}

type SpaceAccess struct {
	SpaceID            string
	SpaceSlug          string
	Role               string
	UserID             string
	APIKeyID           string
	APIKeyName         string
	ReadOnly           bool
	AllowedCollections []string
	Capabilities       Capabilities
}

type Member struct {
	InvitationPending    bool      `json:"invitation_pending"`
	UserID               string    `json:"user_id"`
	Email                string    `json:"email"`
	Name                 string    `json:"name"`
	Role                 string    `json:"role"`
	JoinedAt             time.Time `json:"joined_at"`
	IsCurrent            bool      `json:"is_current"`
	MFAEnabled           bool      `json:"mfa_enabled"`
	MFARequired          bool      `json:"mfa_required"`
	MFACompliant         bool      `json:"mfa_compliant"`
	MFARequirementSource string    `json:"mfa_requirement_source,omitempty"`
	MFAOverride          string    `json:"mfa_override"`
}

type AddMemberInput struct {
	Email string `json:"email"`
	Role  string `json:"role"`
}

type UpdateMemberRoleInput struct {
	Role string `json:"role"`
}

type APIKey struct {
	ID                 string     `json:"id"`
	SpaceID            string     `json:"space_id"`
	Name               string     `json:"name"`
	Role               string     `json:"role"`
	ReadOnly           bool       `json:"read_only"`
	AllowedCollections []string   `json:"allowed_collections"`
	CreatedBy          string     `json:"created_by"`
	LastUsedAt         *time.Time `json:"last_used_at,omitempty"`
	ExpiresAt          *time.Time `json:"expires_at,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	Token              string     `json:"token,omitempty"`
}

type CreateAPIKeyInput struct {
	Name               string     `json:"name"`
	Role               string     `json:"role"`
	ReadOnly           bool       `json:"read_only"`
	AllowedCollections []string   `json:"allowed_collections"`
	ExpiresAt          *time.Time `json:"expires_at"`
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

func (s *Service) ResolveUserAccess(ctx context.Context, userID, spaceSlug string) (SpaceAccess, error) {
	var access SpaceAccess
	err := s.db.QueryRowContext(ctx, `
SELECT sp.id, sp.slug, sm.role
FROM spaces sp
JOIN space_members sm ON sm.space_id = sp.id
WHERE sp.slug = $1 AND sm.user_id = $2;
`, spaceSlug, userID).Scan(&access.SpaceID, &access.SpaceSlug, &access.Role)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return SpaceAccess{}, ErrForbidden
		}
		return SpaceAccess{}, fmt.Errorf("resolve user access: %w", err)
	}
	access.UserID = userID
	roleDef, err := s.ResolveRoleDefinition(ctx, access.SpaceID, access.Role)
	if err != nil {
		return SpaceAccess{}, err
	}
	access.Role = roleDef.Name
	access.Capabilities = roleDef.Capabilities
	return access, nil
}

func (s *Service) AuthenticateAPIKey(ctx context.Context, token string) (APIKey, error) {
	if strings.TrimSpace(token) == "" {
		return APIKey{}, ErrUnauthorized
	}
	row := s.db.QueryRowContext(ctx, `
SELECT id, space_id, name, role, read_only, allowed_collections, created_by, last_used_at, expires_at, created_at
FROM api_keys
WHERE token_hash = $1
  AND revoked_at IS NULL
  AND (expires_at IS NULL OR expires_at > NOW());
`, hashToken(token))

	var key APIKey
	var collectionsJSON []byte
	if err := row.Scan(
		&key.ID,
		&key.SpaceID,
		&key.Name,
		&key.Role,
		&key.ReadOnly,
		&collectionsJSON,
		&key.CreatedBy,
		&key.LastUsedAt,
		&key.ExpiresAt,
		&key.CreatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return APIKey{}, ErrUnauthorized
		}
		return APIKey{}, fmt.Errorf("authenticate api key: %w", err)
	}
	if err := json.Unmarshal(collectionsJSON, &key.AllowedCollections); err != nil {
		return APIKey{}, fmt.Errorf("decode api key collections: %w", err)
	}
	_, _ = s.db.ExecContext(ctx, `UPDATE api_keys SET last_used_at = NOW() WHERE id = $1;`, key.ID)
	return key, nil
}

func (s *Service) ResolveAPIKeyAccess(ctx context.Context, key APIKey, spaceSlug string) (SpaceAccess, error) {
	var actualSpaceID string
	err := s.db.QueryRowContext(ctx, `SELECT id FROM spaces WHERE slug = $1;`, spaceSlug).Scan(&actualSpaceID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return SpaceAccess{}, ErrForbidden
		}
		return SpaceAccess{}, fmt.Errorf("resolve api key space: %w", err)
	}
	if actualSpaceID != key.SpaceID {
		return SpaceAccess{}, ErrForbidden
	}
	return SpaceAccess{
		SpaceID:            key.SpaceID,
		SpaceSlug:          spaceSlug,
		Role:               key.Role,
		UserID:             key.CreatedBy,
		APIKeyID:           key.ID,
		APIKeyName:         key.Name,
		ReadOnly:           key.ReadOnly,
		AllowedCollections: key.AllowedCollections,
		Capabilities:       roleCapabilitiesOrZero(s, ctx, key.SpaceID, key.Role),
	}, nil
}

func (a SpaceAccess) AllowsCollection(name string) bool {
	if len(a.AllowedCollections) == 0 {
		return true
	}
	for _, item := range a.AllowedCollections {
		if item == name {
			return true
		}
	}
	return false
}

func (s *Service) ListMembers(ctx context.Context, spaceID, currentUserID string) ([]Member, error) {
	policy, err := s.GetMFAPolicy(ctx, spaceID)
	if err != nil {
		return nil, err
	}

	rows, err := s.db.QueryContext(ctx, `
SELECT u.id, u.email, u.name, sm.role, sm.joined_at, u.mfa_enabled, COALESCE(ovr.mfa_override, 'inherit'), u.invitation_pending
FROM space_members sm
JOIN users u ON u.id = sm.user_id
LEFT JOIN space_member_auth_overrides ovr
  ON ovr.space_id = sm.space_id
 AND ovr.user_id = sm.user_id
WHERE sm.space_id = $1
ORDER BY sm.joined_at ASC, LOWER(u.name) ASC, u.id ASC;
`, spaceID)
	if err != nil {
		return nil, fmt.Errorf("list members: %w", err)
	}
	defer rows.Close()

	var members []Member
	for rows.Next() {
		var member Member
		if err := rows.Scan(
			&member.UserID,
			&member.Email,
			&member.Name,
			&member.Role,
			&member.JoinedAt,
			&member.MFAEnabled,
			&member.MFAOverride,
			&member.InvitationPending,
		); err != nil {
			return nil, fmt.Errorf("scan member: %w", err)
		}
		member.IsCurrent = member.UserID == currentUserID
		member.MFARequired, member.MFARequirementSource = memberMFARequirement(
			member.Role,
			policy.Mode,
			policy.RequiredRoles,
			member.MFAOverride,
		)
		member.MFACompliant = !member.MFARequired || member.MFAEnabled
		members = append(members, member)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate members: %w", err)
	}
	return members, nil
}

func (s *Service) AddMember(ctx context.Context, spaceID string, actor RoleDefinition, input AddMemberInput) (Member, error) {
	roleDef, err := s.ResolveRoleDefinition(ctx, spaceID, input.Role)
	if err != nil {
		return Member{}, err
	}
	if !CanGrantRole(actor, roleDef) {
		return Member{}, ErrForbidden
	}
	email := strings.ToLower(strings.TrimSpace(input.Email))
	if email == "" {
		return Member{}, errors.New("email is required")
	}

	var member Member
	err = s.db.QueryRowContext(ctx, `
SELECT u.id, u.email, u.name, u.mfa_enabled FROM users u
JOIN spaces sp ON sp.id = $2
WHERE u.email = $1 AND u.organization_id = sp.organization_id;
`, email, spaceID).Scan(&member.UserID, &member.Email, &member.Name, &member.MFAEnabled)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Member{}, ErrNotFound
		}
		return Member{}, fmt.Errorf("find member: %w", err)
	}
	policy, err := s.GetMFAPolicy(ctx, spaceID)
	if err != nil {
		return Member{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Member{}, err
	}
	defer tx.Rollback()
	if err := grantRoleForUse(ctx, tx, spaceID, roleDef.Name, actor); err != nil {
		return Member{}, err
	}
	err = tx.QueryRowContext(ctx, `
INSERT INTO space_members (user_id, space_id, role, joined_at)
VALUES ($1, $2, $3, NOW())
ON CONFLICT (user_id, space_id) DO NOTHING
RETURNING role, joined_at;
`, member.UserID, spaceID, roleDef.Name).Scan(&member.Role, &member.JoinedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Member{}, ErrMemberExists
	}
	if err != nil {
		return Member{}, fmt.Errorf("add member: %w", err)
	}

	// Discard any exception left by a membership removed before cleanup was added.
	if _, err := tx.ExecContext(ctx, "DELETE FROM space_member_auth_overrides WHERE space_id = $1 AND user_id = $2", spaceID, member.UserID); err != nil {
		return Member{}, err
	}
	if err := tx.Commit(); err != nil {
		return Member{}, err
	}
	member.MFAOverride = "inherit"
	member.MFARequired, member.MFARequirementSource = memberMFARequirement(member.Role, policy.Mode, policy.RequiredRoles, member.MFAOverride)
	member.MFACompliant = !member.MFARequired || member.MFAEnabled
	return member, nil
}

func (s *Service) UpdateMemberRole(ctx context.Context, spaceID, memberUserID string, actor RoleDefinition, input UpdateMemberRoleInput) error {
	roleDef, err := s.ResolveRoleDefinition(ctx, spaceID, input.Role)
	if err != nil {
		return err
	}
	if !CanGrantRole(actor, roleDef) {
		return ErrForbidden
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// The space lock also prevents concurrent demotions from removing the last owner.
	if err := grantRoleForUse(ctx, tx, spaceID, roleDef.Name, actor); err != nil {
		return err
	}
	var currentRole string
	if err := tx.QueryRowContext(ctx, "SELECT role FROM space_members WHERE space_id = $1 AND user_id = $2", spaceID, memberUserID).Scan(&currentRole); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	currentDef, err := resolveRoleDefinition(ctx, tx, spaceID, currentRole)
	if err != nil {
		return err
	}
	if !CanGrantRole(actor, currentDef) {
		return ErrForbidden
	}
	if currentRole == RoleOwner && roleDef.Name != RoleOwner {
		var owners int
		if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM space_members WHERE space_id = $1 AND role = 'owner'", spaceID).Scan(&owners); err != nil {
			return err
		}
		if owners <= 1 {
			return errors.New("the space must keep at least one owner")
		}
	}
	if _, err := tx.ExecContext(ctx, "UPDATE space_members SET role = $3 WHERE space_id = $1 AND user_id = $2", spaceID, memberUserID, roleDef.Name); err != nil {
		return fmt.Errorf("update member role: %w", err)
	}
	return tx.Commit()
}

func (s *Service) RemoveMember(ctx context.Context, spaceID, memberUserID string, actor RoleDefinition) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "SELECT id FROM spaces WHERE id = $1 FOR UPDATE", spaceID); err != nil {
		return err
	}
	var role string
	if err := tx.QueryRowContext(ctx, "SELECT role FROM space_members WHERE space_id = $1 AND user_id = $2", spaceID, memberUserID).Scan(&role); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	if NormalizeRole(role) == RoleOwner {
		return ErrForbidden
	}
	currentDef, err := resolveRoleDefinition(ctx, tx, spaceID, role)
	if err != nil {
		return err
	}
	if !CanGrantRole(actor, currentDef) {
		return ErrForbidden
	}
	// Exceptions belong to this membership, not to a future re-addition.
	if _, err := tx.ExecContext(ctx, "DELETE FROM space_member_auth_overrides WHERE space_id = $1 AND user_id = $2", spaceID, memberUserID); err != nil {
		return fmt.Errorf("remove member 2fa override: %w", err)
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM space_members WHERE space_id = $1 AND user_id = $2", spaceID, memberUserID); err != nil {
		return fmt.Errorf("remove member: %w", err)
	}
	return tx.Commit()
}

func (s *Service) ListAPIKeys(ctx context.Context, spaceID string) ([]APIKey, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT id, space_id, name, role, read_only, allowed_collections, created_by, last_used_at, expires_at, created_at
FROM api_keys
WHERE space_id = $1 AND revoked_at IS NULL
ORDER BY created_at DESC, id DESC;
`, spaceID)
	if err != nil {
		return nil, fmt.Errorf("list api keys: %w", err)
	}
	defer rows.Close()

	var keys []APIKey
	for rows.Next() {
		var key APIKey
		var collectionsJSON []byte
		if err := rows.Scan(&key.ID, &key.SpaceID, &key.Name, &key.Role, &key.ReadOnly, &collectionsJSON, &key.CreatedBy, &key.LastUsedAt, &key.ExpiresAt, &key.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan api key: %w", err)
		}
		if err := json.Unmarshal(collectionsJSON, &key.AllowedCollections); err != nil {
			return nil, fmt.Errorf("decode api key collections: %w", err)
		}
		keys = append(keys, key)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate api keys: %w", err)
	}
	return keys, nil
}

func (s *Service) CreateAPIKey(ctx context.Context, spaceID, createdBy string, actor RoleDefinition, input CreateAPIKeyInput) (APIKey, error) {
	roleDef, err := s.ResolveRoleDefinition(ctx, spaceID, input.Role)
	if err != nil {
		return APIKey{}, err
	}
	if !CanGrantRole(actor, roleDef) {
		return APIKey{}, ErrForbidden
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return APIKey{}, errors.New("name is required")
	}
	allowedCollections := normalizeCollections(input.AllowedCollections)
	collectionsJSON, err := json.Marshal(allowedCollections)
	if err != nil {
		return APIKey{}, fmt.Errorf("marshal api key collections: %w", err)
	}
	now := time.Now().UTC()
	if input.ExpiresAt != nil && !input.ExpiresAt.After(now) {
		return APIKey{}, errors.New("expiry must be in the future")
	}
	for _, collection := range allowedCollections {
		var exists bool
		if err := s.db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM collections WHERE space_id=$1 AND name=$2)", spaceID, collection).Scan(&exists); err != nil {
			return APIKey{}, err
		}
		if !exists {
			return APIKey{}, fmt.Errorf("collection %q does not exist", collection)
		}
	}
	keyID, err := randomID("key")
	if err != nil {
		return APIKey{}, err
	}
	token, err := randomToken()
	if err != nil {
		return APIKey{}, err
	}
	token = "sk_" + token
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return APIKey{}, err
	}
	defer tx.Rollback()
	if err := grantRoleForUse(ctx, tx, spaceID, roleDef.Name, actor); err != nil {
		return APIKey{}, err
	}
	if _, err := tx.ExecContext(ctx, `
INSERT INTO api_keys (id, space_id, name, token_hash, role, read_only, allowed_collections, created_by, last_used_at, expires_at, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NULL, $9, $10);
`, keyID, spaceID, name, hashToken(token), roleDef.Name, input.ReadOnly, collectionsJSON, createdBy, input.ExpiresAt, now); err != nil {
		return APIKey{}, fmt.Errorf("create api key: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return APIKey{}, err
	}
	return APIKey{
		ID:                 keyID,
		SpaceID:            spaceID,
		Name:               name,
		Role:               roleDef.Name,
		ReadOnly:           input.ReadOnly,
		AllowedCollections: allowedCollections,
		CreatedBy:          createdBy,
		ExpiresAt:          input.ExpiresAt,
		CreatedAt:          now,
		Token:              token,
	}, nil
}

func (s *Service) ListRoles(ctx context.Context, spaceID string) ([]RoleDefinition, error) {
	roles := Definitions()
	rows, err := s.db.QueryContext(ctx, `
SELECT name, label, description, capabilities
FROM roles
WHERE space_id = $1
ORDER BY created_at ASC, name ASC;
`, spaceID)
	if err != nil {
		return nil, fmt.Errorf("list roles: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var role RoleDefinition
		var capabilitiesJSON []byte
		if err := rows.Scan(&role.Name, &role.Label, &role.Description, &capabilitiesJSON); err != nil {
			return nil, fmt.Errorf("scan role: %w", err)
		}
		if err := json.Unmarshal(capabilitiesJSON, &role.Capabilities); err != nil {
			return nil, fmt.Errorf("decode role capabilities: %w", err)
		}
		role.IsSystem = false
		roles = append(roles, role)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate roles: %w", err)
	}
	scopesByRole, err := s.loadRoleScopes(ctx, spaceID)
	if err != nil {
		return nil, err
	}
	for i := range roles {
		roles[i].CollectionScopes = scopesByRole[roles[i].Name]
	}
	return roles, nil
}

func (s *Service) ResolveRoleDefinition(ctx context.Context, spaceID, role string) (RoleDefinition, error) {
	return resolveRoleDefinition(ctx, s.db, spaceID, role)
}

type roleQuerier interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func resolveRoleDefinition(ctx context.Context, db roleQuerier, spaceID, role string) (RoleDefinition, error) {
	role = NormalizeRole(role)
	scopesByRole, err := loadRoleScopes(ctx, db, spaceID)
	if err != nil {
		return RoleDefinition{}, err
	}
	for _, definition := range Definitions() {
		if definition.Name == role {
			definition.CollectionScopes = scopesByRole[definition.Name]
			return definition, nil
		}
	}

	var custom RoleDefinition
	var capabilitiesJSON []byte
	err = db.QueryRowContext(ctx, `
SELECT name, label, description, capabilities
FROM roles
WHERE space_id = $1 AND name = $2;
`, spaceID, role).Scan(&custom.Name, &custom.Label, &custom.Description, &capabilitiesJSON)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return RoleDefinition{}, ErrNotFound
		}
		return RoleDefinition{}, fmt.Errorf("resolve role definition: %w", err)
	}
	if err := json.Unmarshal(capabilitiesJSON, &custom.Capabilities); err != nil {
		return RoleDefinition{}, fmt.Errorf("decode custom role capabilities: %w", err)
	}
	custom.CollectionScopes = scopesByRole[custom.Name]
	return custom, nil
}

func (s *Service) CreateRole(ctx context.Context, spaceID string, actor RoleDefinition, input CreateRoleInput) (RoleDefinition, error) {
	name, err := ValidateCustomRoleName(input.Name)
	if err != nil {
		return RoleDefinition{}, err
	}
	label := strings.TrimSpace(input.Label)
	if label == "" {
		return RoleDefinition{}, errors.New("role label is required")
	}
	scopes, err := NormalizeCollectionScopes(input.CollectionScopes)
	if err != nil {
		return RoleDefinition{}, err
	}
	target := RoleDefinition{
		Name:             name,
		Label:            label,
		Description:      strings.TrimSpace(input.Description),
		Capabilities:     input.Capabilities,
		CollectionScopes: scopes,
	}
	if !CanGrantRole(actor, target) {
		return RoleDefinition{}, ErrForbidden
	}
	capabilitiesJSON, err := json.Marshal(input.Capabilities)
	if err != nil {
		return RoleDefinition{}, fmt.Errorf("marshal role capabilities: %w", err)
	}
	roleID, err := randomID("rol")
	if err != nil {
		return RoleDefinition{}, err
	}
	now := time.Now().UTC()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return RoleDefinition{}, fmt.Errorf("begin role create tx: %w", err)
	}
	defer tx.Rollback()
	var locked string
	if err := tx.QueryRowContext(ctx, "SELECT id FROM spaces WHERE id=$1 FOR UPDATE", spaceID).Scan(&locked); err != nil {
		return RoleDefinition{}, err
	}
	if _, err := tx.ExecContext(ctx, `
INSERT INTO roles (id, space_id, name, label, description, capabilities, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $7);
`, roleID, spaceID, name, label, strings.TrimSpace(input.Description), capabilitiesJSON, now); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return RoleDefinition{}, ErrRoleExists
		}
		return RoleDefinition{}, fmt.Errorf("create role: %w", err)
	}
	if err := s.replaceRoleScopes(ctx, tx, spaceID, name, scopes, now); err != nil {
		return RoleDefinition{}, err
	}
	if err := tx.Commit(); err != nil {
		return RoleDefinition{}, fmt.Errorf("commit role create tx: %w", err)
	}
	return target, nil
}

func (s *Service) UpdateRole(ctx context.Context, spaceID, roleName string, actor RoleDefinition, input UpdateRoleInput) (RoleDefinition, error) {
	roleName, err := ValidateCustomRoleName(roleName)
	if err != nil {
		return RoleDefinition{}, err
	}
	label := strings.TrimSpace(input.Label)
	if label == "" {
		return RoleDefinition{}, errors.New("role label is required")
	}
	scopes, err := NormalizeCollectionScopes(input.CollectionScopes)
	if err != nil {
		return RoleDefinition{}, err
	}
	target := RoleDefinition{
		Name:             roleName,
		Label:            label,
		Description:      strings.TrimSpace(input.Description),
		Capabilities:     input.Capabilities,
		CollectionScopes: scopes,
	}
	if !CanGrantRole(actor, target) {
		return RoleDefinition{}, ErrForbidden
	}
	capabilitiesJSON, err := json.Marshal(input.Capabilities)
	if err != nil {
		return RoleDefinition{}, fmt.Errorf("marshal role capabilities: %w", err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return RoleDefinition{}, fmt.Errorf("begin role update tx: %w", err)
	}
	defer tx.Rollback()
	if err := lockRoleForUse(ctx, tx, spaceID, roleName); err != nil {
		return RoleDefinition{}, err
	}
	current, err := resolveRoleDefinition(ctx, tx, spaceID, roleName)
	if err != nil {
		return RoleDefinition{}, err
	}
	if !CanGrantRole(actor, current) {
		return RoleDefinition{}, ErrForbidden
	}
	result, err := tx.ExecContext(ctx, `
UPDATE roles
SET label = $3, description = $4, capabilities = $5, updated_at = $6
WHERE space_id = $1 AND name = $2;
`, spaceID, roleName, label, strings.TrimSpace(input.Description), capabilitiesJSON, time.Now().UTC())
	if err != nil {
		return RoleDefinition{}, fmt.Errorf("update role: %w", err)
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return RoleDefinition{}, ErrNotFound
	}
	now := time.Now().UTC()
	if err := s.replaceRoleScopes(ctx, tx, spaceID, roleName, scopes, now); err != nil {
		return RoleDefinition{}, err
	}
	if err := tx.Commit(); err != nil {
		return RoleDefinition{}, fmt.Errorf("commit role update tx: %w", err)
	}
	return target, nil
}

func (s *Service) UpdateRoleScopes(ctx context.Context, spaceID, roleName string, actor RoleDefinition, input UpdateRoleScopesInput) (RoleDefinition, error) {
	roleName = NormalizeRole(roleName)
	if roleName == "" {
		return RoleDefinition{}, ErrInvalidRole
	}
	roleDef, err := s.ResolveRoleDefinition(ctx, spaceID, roleName)
	if err != nil {
		return RoleDefinition{}, err
	}
	scopes, err := NormalizeCollectionScopes(input.CollectionScopes)
	if err != nil {
		return RoleDefinition{}, err
	}
	target := roleDef
	target.CollectionScopes = scopes
	if !CanGrantRole(actor, target) {
		return RoleDefinition{}, ErrForbidden
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return RoleDefinition{}, fmt.Errorf("begin role scopes tx: %w", err)
	}
	defer tx.Rollback()
	if err := lockRoleForUse(ctx, tx, spaceID, roleName); err != nil {
		return RoleDefinition{}, err
	}
	current, err := resolveRoleDefinition(ctx, tx, spaceID, roleName)
	if err != nil {
		return RoleDefinition{}, err
	}
	if !CanGrantRole(actor, current) {
		return RoleDefinition{}, ErrForbidden
	}
	if err := s.replaceRoleScopes(ctx, tx, spaceID, roleName, scopes, time.Now().UTC()); err != nil {
		return RoleDefinition{}, err
	}
	if err := tx.Commit(); err != nil {
		return RoleDefinition{}, fmt.Errorf("commit role scopes tx: %w", err)
	}
	return target, nil
}

func (s *Service) DeleteRole(ctx context.Context, spaceID, roleName string, actor RoleDefinition) error {
	roleName, err := ValidateCustomRoleName(roleName)
	if err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := lockRoleForUse(ctx, tx, spaceID, roleName); err != nil {
		return err
	}
	current, err := resolveRoleDefinition(ctx, tx, spaceID, roleName)
	if err != nil {
		return err
	}
	if !CanGrantRole(actor, current) {
		return ErrForbidden
	}
	var count int
	if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM space_members WHERE space_id=$1 AND role=$2", spaceID, roleName).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return errors.New("reassign members using this role before deleting it")
	}
	if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM api_keys WHERE space_id=$1 AND role=$2 AND revoked_at IS NULL", spaceID, roleName).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return errors.New("revoke API keys using this role before deleting it")
	}
	var required bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM space_auth_policies WHERE space_id=$1 AND mfa_mode='selected_roles' AND required_roles ? $2)", spaceID, roleName).Scan(&required); err != nil {
		return err
	}
	if required {
		return errors.New("remove this role from the 2FA policy before deleting it")
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM role_scopes WHERE space_id=$1 AND role_name=$2", spaceID, roleName); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM roles WHERE space_id=$1 AND name=$2", spaceID, roleName); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Service) RevokeAPIKey(ctx context.Context, spaceID, apiKeyID string, actor RoleDefinition) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var id, role string
	if err := tx.QueryRowContext(ctx, "SELECT id FROM spaces WHERE id=$1 FOR UPDATE", spaceID).Scan(&id); err != nil {
		return err
	}
	if err := tx.QueryRowContext(ctx, "SELECT role FROM api_keys WHERE space_id=$1 AND id=$2 AND revoked_at IS NULL", spaceID, apiKeyID).Scan(&role); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	current, err := resolveRoleDefinition(ctx, tx, spaceID, role)
	if err != nil {
		return err
	}
	if !CanGrantRole(actor, current) {
		return ErrForbidden
	}
	if _, err := tx.ExecContext(ctx, "UPDATE api_keys SET revoked_at=NOW() WHERE space_id=$1 AND id=$2", spaceID, apiKeyID); err != nil {
		return err
	}
	return tx.Commit()
}

func normalizeCollections(input []string) []string {
	seen := map[string]struct{}{}
	items := make([]string, 0, len(input))
	for _, item := range input {
		item = strings.TrimSpace(strings.ToLower(item))
		if item == "" {
			continue
		}
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		items = append(items, item)
	}
	return items
}

func roleCapabilitiesOrZero(s *Service, ctx context.Context, spaceID, role string) Capabilities {
	def, err := s.ResolveRoleDefinition(ctx, spaceID, role)
	if err != nil {
		return Capabilities{}
	}
	return def.Capabilities
}

func (s *Service) loadRoleScopes(ctx context.Context, spaceID string) (map[string][]CollectionScope, error) {
	return loadRoleScopes(ctx, s.db, spaceID)
}

func loadRoleScopes(ctx context.Context, db roleQuerier, spaceID string) (map[string][]CollectionScope, error) {
	rows, err := db.QueryContext(ctx, `
SELECT role_name, collection_name, permissions, field_access
FROM role_scopes
WHERE space_id = $1
ORDER BY collection_name ASC;
`, spaceID)
	if err != nil {
		return nil, fmt.Errorf("list role scopes: %w", err)
	}
	defer rows.Close()

	scopesByRole := map[string][]CollectionScope{}
	for rows.Next() {
		var roleName string
		var scope CollectionScope
		var permissionsJSON []byte
		var fieldAccessJSON []byte
		if err := rows.Scan(&roleName, &scope.Collection, &permissionsJSON, &fieldAccessJSON); err != nil {
			return nil, fmt.Errorf("scan role scope: %w", err)
		}
		if err := json.Unmarshal(permissionsJSON, &scope.Permissions); err != nil {
			return nil, fmt.Errorf("decode role scope permissions: %w", err)
		}
		if len(fieldAccessJSON) > 0 {
			if err := json.Unmarshal(fieldAccessJSON, &scope.FieldAccess); err != nil {
				return nil, fmt.Errorf("decode role scope fields: %w", err)
			}
		}
		if scope.FieldAccess == nil {
			scope.FieldAccess = map[string]FieldAccessLevel{}
		}
		scopesByRole[roleName] = append(scopesByRole[roleName], scope)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate role scopes: %w", err)
	}
	return scopesByRole, nil
}

func (s *Service) replaceRoleScopes(ctx context.Context, tx *sql.Tx, spaceID, roleName string, scopes []CollectionScope, now time.Time) error {
	if _, err := tx.ExecContext(ctx, `
DELETE FROM role_scopes
WHERE space_id = $1 AND role_name = $2;
`, spaceID, roleName); err != nil {
		return fmt.Errorf("clear role scopes: %w", err)
	}
	for _, scope := range scopes {
		id, err := randomID("rsc")
		if err != nil {
			return err
		}
		permissionsJSON, err := json.Marshal(scope.Permissions)
		if err != nil {
			return fmt.Errorf("marshal role scope permissions: %w", err)
		}
		fieldAccessJSON, err := json.Marshal(scope.FieldAccess)
		if err != nil {
			return fmt.Errorf("marshal role scope fields: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `
INSERT INTO role_scopes (id, space_id, role_name, collection_name, permissions, field_access, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $7);
`, id, spaceID, roleName, scope.Collection, permissionsJSON, fieldAccessJSON, now); err != nil {
			return fmt.Errorf("insert role scope: %w", err)
		}
	}
	return nil
}

func randomID(prefix string) (string, error) {
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate %s id: %w", prefix, err)
	}
	return fmt.Sprintf("%s_%s", prefix, hex.EncodeToString(buf)), nil
}

func randomToken() (string, error) {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate api key token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func lockRoleForUse(ctx context.Context, tx *sql.Tx, spaceID, role string) error {
	var id string
	if err := tx.QueryRowContext(ctx, "SELECT id FROM spaces WHERE id=$1 FOR UPDATE", spaceID).Scan(&id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	if IsSystemRole(role) {
		return nil
	}
	if err := tx.QueryRowContext(ctx, "SELECT name FROM roles WHERE space_id=$1 AND name=$2", spaceID, role).Scan(&id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	return nil
}

func grantRoleForUse(ctx context.Context, tx *sql.Tx, spaceID, role string, actor RoleDefinition) error {
	if err := lockRoleForUse(ctx, tx, spaceID, role); err != nil {
		return err
	}
	current, err := resolveRoleDefinition(ctx, tx, spaceID, role)
	if err != nil {
		return err
	}
	if !CanGrantRole(actor, current) {
		return ErrForbidden
	}
	return nil
}
