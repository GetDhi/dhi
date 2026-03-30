package permissions

import (
	"errors"
	"regexp"
	"strings"
)

const (
	RoleOwner  = "owner"
	RoleAdmin  = "admin"
	RoleEditor = "editor"
	RoleAuthor = "author"
	RoleViewer = "viewer"
)

var ErrInvalidRole = errors.New("invalid role")
var roleNamePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

type Capabilities struct {
	ManageSite        bool `json:"manage_site"`
	ManageMembers     bool `json:"manage_members"`
	ManageCollections bool `json:"manage_collections"`
	ManageAPIKeys     bool `json:"manage_api_keys"`
	ManageRoles       bool `json:"manage_roles"`
	ManageAssets      bool `json:"manage_assets"`
	ManageEntries     bool `json:"manage_entries"`
	PublishEntries    bool `json:"publish_entries"`
	ReadAdmin         bool `json:"read_admin"`
}

type RoleDefinition struct {
	Name         string       `json:"name"`
	Label        string       `json:"label"`
	Description  string       `json:"description"`
	Capabilities Capabilities `json:"capabilities"`
	IsSystem     bool         `json:"is_system"`
}

type CreateRoleInput struct {
	Name         string       `json:"name"`
	Label        string       `json:"label"`
	Description  string       `json:"description"`
	Capabilities Capabilities `json:"capabilities"`
}

type UpdateRoleInput struct {
	Label        string       `json:"label"`
	Description  string       `json:"description"`
	Capabilities Capabilities `json:"capabilities"`
}

func Definitions() []RoleDefinition {
	return []RoleDefinition{
		{Name: RoleOwner, Label: "Owner", Description: "Full access to the space, members, settings, and API keys.", Capabilities: capabilitiesFor(RoleOwner), IsSystem: true},
		{Name: RoleAdmin, Label: "Admin", Description: "Manage content, settings, members, and integrations for the space.", Capabilities: capabilitiesFor(RoleAdmin), IsSystem: true},
		{Name: RoleEditor, Label: "Editor", Description: "Manage and publish content, but not space settings or members.", Capabilities: capabilitiesFor(RoleEditor), IsSystem: true},
		{Name: RoleAuthor, Label: "Author", Description: "Create and edit only their own content and uploads.", Capabilities: capabilitiesFor(RoleAuthor), IsSystem: true},
		{Name: RoleViewer, Label: "Viewer", Description: "Read-only access to the admin surface.", Capabilities: capabilitiesFor(RoleViewer), IsSystem: true},
	}
}

func NormalizeRole(role string) string {
	return strings.TrimSpace(strings.ToLower(role))
}

func ValidateRole(role string) (string, error) {
	role = NormalizeRole(role)
	switch role {
	case RoleOwner, RoleAdmin, RoleEditor, RoleAuthor, RoleViewer:
		return role, nil
	default:
		return "", ErrInvalidRole
	}
}

func ValidateCustomRoleName(role string) (string, error) {
	role = NormalizeRole(role)
	if role == "" || !roleNamePattern.MatchString(role) {
		return "", ErrInvalidRole
	}
	switch role {
	case RoleOwner, RoleAdmin, RoleEditor, RoleAuthor, RoleViewer:
		return "", ErrInvalidRole
	default:
		return role, nil
	}
}

func CapabilitiesFor(role string) Capabilities {
	return capabilitiesFor(NormalizeRole(role))
}

func capabilitiesFor(role string) Capabilities {
	switch role {
	case RoleOwner:
		return Capabilities{
			ManageSite:        true,
			ManageMembers:     true,
			ManageCollections: true,
			ManageAPIKeys:     true,
			ManageRoles:       true,
			ManageAssets:      true,
			ManageEntries:     true,
			PublishEntries:    true,
			ReadAdmin:         true,
		}
	case RoleAdmin:
		return Capabilities{
			ManageSite:        true,
			ManageMembers:     true,
			ManageCollections: true,
			ManageAPIKeys:     true,
			ManageAssets:      true,
			ManageEntries:     true,
			PublishEntries:    true,
			ReadAdmin:         true,
		}
	case RoleEditor:
		return Capabilities{
			ManageAssets:   true,
			ManageEntries:  true,
			PublishEntries: true,
			ReadAdmin:      true,
		}
	case RoleAuthor:
		return Capabilities{
			ManageAssets:  true,
			ManageEntries: true,
			ReadAdmin:     true,
		}
	case RoleViewer:
		return Capabilities{ReadAdmin: true}
	default:
		return Capabilities{}
	}
}

func CanReadSpace(role string) bool {
	return CapabilitiesFor(role).ReadAdmin
}

func CanManageSite(role string) bool {
	return CapabilitiesFor(role).ManageSite
}

func CanManageMembers(role string) bool {
	return CapabilitiesFor(role).ManageMembers
}

func CanManageCollections(role string) bool {
	return CapabilitiesFor(role).ManageCollections
}

func CanManageAPIKeys(role string) bool {
	return CapabilitiesFor(role).ManageAPIKeys
}

func CanManageRoles(role string) bool {
	return CapabilitiesFor(role).ManageRoles
}

func CanReadEntries(role string) bool {
	return CanReadSpace(role)
}

func CanCreateEntries(role string) bool {
	return CapabilitiesFor(role).ManageEntries
}

func CanPublishEntries(role string) bool {
	return CapabilitiesFor(role).PublishEntries
}

func CanUpdateAnyEntries(role string) bool {
	switch NormalizeRole(role) {
	case RoleOwner, RoleAdmin, RoleEditor:
		return true
	default:
		return false
	}
}

func CanDeleteAnyEntries(role string) bool {
	return CanUpdateAnyEntries(role)
}

func CanUpdateOwnEntries(role string) bool {
	switch NormalizeRole(role) {
	case RoleOwner, RoleAdmin, RoleEditor, RoleAuthor:
		return true
	default:
		return false
	}
}

func CanDeleteOwnEntries(role string) bool {
	switch NormalizeRole(role) {
	case RoleOwner, RoleAdmin, RoleEditor, RoleAuthor:
		return true
	default:
		return false
	}
}

func CanReadAssets(role string) bool {
	return CanReadSpace(role)
}

func CanCreateAssets(role string) bool {
	return CapabilitiesFor(role).ManageAssets
}
