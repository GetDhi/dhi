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
	ManageSite          bool `json:"manage_site"`
	ManageDomains       bool `json:"manage_domains"`
	ManageMembers       bool `json:"manage_members"`
	ManageCollections   bool `json:"manage_collections"`
	ManageAPIKeys       bool `json:"manage_api_keys"`
	ManageRoles         bool `json:"manage_roles"`
	ManageAssets        bool `json:"manage_assets"`
	ManageEntries       bool `json:"manage_entries"`
	SubmitContributions bool `json:"submit_contributions"`
	ManageContributions bool `json:"manage_contributions"`
	CreateProposals     bool `json:"create_proposals"`
	SubmitProposals     bool `json:"submit_proposals"`
	ReviewProposals     bool `json:"review_proposals"`
	MergeProposals      bool `json:"merge_proposals"`
	RejectProposals     bool `json:"reject_proposals"`
	OverrideLocks       bool `json:"override_locks"`
	PublishEntries      bool `json:"publish_entries"`
	ScheduleEntries     bool `json:"schedule_entries"`
	RestoreVersions     bool `json:"restore_versions"`
	ModerateComments    bool `json:"moderate_comments"`
	ManageSubscribers   bool `json:"manage_subscribers"`
	SendNewsletters     bool `json:"send_newsletters"`
	ManageAutomation    bool `json:"manage_automation"`
	ViewAuditLogs       bool `json:"view_audit_logs"`
	ExportData          bool `json:"export_data"`
	ReadAdmin           bool `json:"read_admin"`
}

type CollectionPermissions struct {
	Create bool `json:"create"`
	Read   bool `json:"read"`
	Update bool `json:"update"`
	Delete bool `json:"delete"`
}

type FieldAccessLevel string

const (
	FieldAccessHidden FieldAccessLevel = "hidden"
	FieldAccessRead   FieldAccessLevel = "read"
	FieldAccessWrite  FieldAccessLevel = "write"
)

type CollectionScope struct {
	Collection  string                      `json:"collection"`
	Permissions CollectionPermissions       `json:"permissions"`
	FieldAccess map[string]FieldAccessLevel `json:"field_access,omitempty"`
}

type RoleDefinition struct {
	Name             string            `json:"name"`
	Label            string            `json:"label"`
	Description      string            `json:"description"`
	Capabilities     Capabilities      `json:"capabilities"`
	CollectionScopes []CollectionScope `json:"collection_scopes,omitempty"`
	IsSystem         bool              `json:"is_system"`
}

type CreateRoleInput struct {
	Name             string            `json:"name"`
	Label            string            `json:"label"`
	Description      string            `json:"description"`
	Capabilities     Capabilities      `json:"capabilities"`
	CollectionScopes []CollectionScope `json:"collection_scopes,omitempty"`
}

type UpdateRoleInput struct {
	Label            string            `json:"label"`
	Description      string            `json:"description"`
	Capabilities     Capabilities      `json:"capabilities"`
	CollectionScopes []CollectionScope `json:"collection_scopes,omitempty"`
}

type UpdateRoleScopesInput struct {
	CollectionScopes []CollectionScope `json:"collection_scopes"`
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
			ManageSite:          true,
			ManageDomains:       true,
			ManageMembers:       true,
			ManageCollections:   true,
			ManageAPIKeys:       true,
			ManageRoles:         true,
			ManageAssets:        true,
			ManageEntries:       true,
			SubmitContributions: true,
			ManageContributions: true,
			CreateProposals:     true,
			SubmitProposals:     true,
			ReviewProposals:     true,
			MergeProposals:      true,
			RejectProposals:     true,
			OverrideLocks:       true,
			PublishEntries:      true,
			ScheduleEntries:     true,
			RestoreVersions:     true,
			ModerateComments:    true,
			ManageSubscribers:   true,
			SendNewsletters:     true,
			ManageAutomation:    true,
			ViewAuditLogs:       true,
			ExportData:          true,
			ReadAdmin:           true,
		}
	case RoleAdmin:
		return Capabilities{
			ManageSite:          true,
			ManageDomains:       true,
			ManageMembers:       true,
			ManageCollections:   true,
			ManageAPIKeys:       true,
			ManageAssets:        true,
			ManageEntries:       true,
			SubmitContributions: true,
			ManageContributions: true,
			CreateProposals:     true,
			SubmitProposals:     true,
			ReviewProposals:     true,
			MergeProposals:      true,
			RejectProposals:     true,
			OverrideLocks:       true,
			PublishEntries:      true,
			ScheduleEntries:     true,
			RestoreVersions:     true,
			ModerateComments:    true,
			ManageSubscribers:   true,
			SendNewsletters:     true,
			ManageAutomation:    true,
			ViewAuditLogs:       true,
			ExportData:          true,
			ReadAdmin:           true,
		}
	case RoleEditor:
		return Capabilities{
			ManageAssets:        true,
			ManageEntries:       true,
			SubmitContributions: true,
			ManageContributions: true,
			CreateProposals:     true,
			SubmitProposals:     true,
			ReviewProposals:     true,
			MergeProposals:      true,
			RejectProposals:     true,
			PublishEntries:      true,
			ScheduleEntries:     true,
			RestoreVersions:     true,
			ModerateComments:    true,
			ReadAdmin:           true,
		}
	case RoleAuthor:
		return Capabilities{
			ManageAssets:        true,
			ManageEntries:       true,
			SubmitContributions: true,
			CreateProposals:     true,
			SubmitProposals:     true,
			ScheduleEntries:     false,
			ReadAdmin:           true,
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

func CanManageDomains(role string) bool {
	return CapabilitiesFor(role).ManageDomains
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

func CanSubmitContributions(role string) bool {
	return CapabilitiesFor(role).SubmitContributions
}

func CanManageContributions(role string) bool {
	return CapabilitiesFor(role).ManageContributions
}

func CanCreateProposals(role string) bool {
	return CapabilitiesFor(role).CreateProposals
}

func CanSubmitProposals(role string) bool {
	return CapabilitiesFor(role).SubmitProposals
}

func CanReviewProposals(role string) bool {
	return CapabilitiesFor(role).ReviewProposals
}

func CanMergeProposals(role string) bool {
	capabilities := CapabilitiesFor(role)
	return capabilities.MergeProposals && capabilities.ManageEntries
}

func CanRejectProposals(role string) bool {
	return CapabilitiesFor(role).RejectProposals
}

func CanOverrideLocks(role string) bool {
	return CapabilitiesFor(role).OverrideLocks
}

func CanScheduleEntries(role string) bool {
	return CapabilitiesFor(role).ScheduleEntries
}

func CanRestoreVersions(role string) bool {
	return CapabilitiesFor(role).RestoreVersions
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

func CanUpdateAssets(role string) bool {
	return CapabilitiesFor(role).ManageAssets
}

func CanModerateComments(role string) bool {
	return CapabilitiesFor(role).ModerateComments
}

func CanManageSubscribers(role string) bool {
	return CapabilitiesFor(role).ManageSubscribers
}

func CanSendNewsletters(role string) bool {
	return CapabilitiesFor(role).SendNewsletters
}

func CanManageAutomation(role string) bool {
	return CapabilitiesFor(role).ManageAutomation
}

func CanViewAuditLogs(role string) bool {
	return CapabilitiesFor(role).ViewAuditLogs
}

func CanExportData(role string) bool {
	return CapabilitiesFor(role).ExportData
}

func IsSystemRole(role string) bool {
	switch NormalizeRole(role) {
	case RoleOwner, RoleAdmin, RoleEditor, RoleAuthor, RoleViewer:
		return true
	default:
		return false
	}
}

func NormalizeCollectionScopes(scopes []CollectionScope) ([]CollectionScope, error) {
	seenCollections := map[string]struct{}{}
	normalized := make([]CollectionScope, 0, len(scopes))
	for _, rawScope := range scopes {
		collection := strings.TrimSpace(strings.ToLower(rawScope.Collection))
		if collection == "" || !roleNamePattern.MatchString(collection) {
			return nil, ErrInvalidRole
		}
		if _, ok := seenCollections[collection]; ok {
			return nil, errors.New("duplicate collection scope")
		}
		seenCollections[collection] = struct{}{}

		fieldAccess := map[string]FieldAccessLevel{}
		for rawField, rawLevel := range rawScope.FieldAccess {
			field := strings.TrimSpace(strings.ToLower(rawField))
			if field == "" || !roleNamePattern.MatchString(field) {
				return nil, ErrInvalidRole
			}
			level := FieldAccessLevel(strings.TrimSpace(strings.ToLower(string(rawLevel))))
			switch level {
			case FieldAccessHidden, FieldAccessRead, FieldAccessWrite:
			default:
				return nil, errors.New("invalid field access level")
			}
			fieldAccess[field] = level
		}

		normalized = append(normalized, CollectionScope{
			Collection: collection,
			Permissions: CollectionPermissions{
				Create: rawScope.Permissions.Create,
				Read:   rawScope.Permissions.Read,
				Update: rawScope.Permissions.Update,
				Delete: rawScope.Permissions.Delete,
			},
			FieldAccess: fieldAccess,
		})
	}
	return normalized, nil
}

func CollectionActionAllowed(def RoleDefinition, collection, action string) bool {
	collection = strings.TrimSpace(strings.ToLower(collection))
	action = strings.TrimSpace(strings.ToLower(action))
	for _, scope := range def.CollectionScopes {
		if scope.Collection != collection {
			continue
		}
		switch action {
		case "create":
			return scope.Permissions.Create
		case "read":
			return scope.Permissions.Read
		case "update":
			return scope.Permissions.Update
		case "delete":
			return scope.Permissions.Delete
		default:
			return false
		}
	}

	if !IsSystemRole(def.Name) {
		switch action {
		case "create", "update", "delete":
			return def.Capabilities.ManageEntries
		case "read":
			return def.Capabilities.ReadAdmin
		default:
			return false
		}
	}

	switch action {
	case "create":
		return CanCreateEntries(def.Name)
	case "read":
		return CanReadEntries(def.Name)
	case "update":
		return CanUpdateAnyEntries(def.Name) || CanUpdateOwnEntries(def.Name)
	case "delete":
		return CanDeleteAnyEntries(def.Name) || CanDeleteOwnEntries(def.Name)
	default:
		return false
	}
}

func FieldAccessFor(def RoleDefinition, collection, field string) FieldAccessLevel {
	collection = strings.TrimSpace(strings.ToLower(collection))
	field = strings.TrimSpace(strings.ToLower(field))
	for _, scope := range def.CollectionScopes {
		if scope.Collection != collection {
			continue
		}
		if level, ok := scope.FieldAccess[field]; ok {
			return level
		}
		break
	}
	return FieldAccessWrite
}

func CapabilitySuperset(actor, target Capabilities) bool {
	return (!target.ManageSite || actor.ManageSite) &&
		(!target.ManageDomains || actor.ManageDomains) &&
		(!target.ManageMembers || actor.ManageMembers) &&
		(!target.ManageCollections || actor.ManageCollections) &&
		(!target.ManageAPIKeys || actor.ManageAPIKeys) &&
		(!target.ManageRoles || actor.ManageRoles) &&
		(!target.ManageAssets || actor.ManageAssets) &&
		(!target.ManageEntries || actor.ManageEntries) &&
		(!target.SubmitContributions || actor.SubmitContributions) &&
		(!target.ManageContributions || actor.ManageContributions) &&
		(!target.CreateProposals || actor.CreateProposals) &&
		(!target.SubmitProposals || actor.SubmitProposals) &&
		(!target.ReviewProposals || actor.ReviewProposals) &&
		(!target.MergeProposals || actor.MergeProposals) &&
		(!target.RejectProposals || actor.RejectProposals) &&
		(!target.OverrideLocks || actor.OverrideLocks) &&
		(!target.PublishEntries || actor.PublishEntries) &&
		(!target.ScheduleEntries || actor.ScheduleEntries) &&
		(!target.RestoreVersions || actor.RestoreVersions) &&
		(!target.ModerateComments || actor.ModerateComments) &&
		(!target.ManageSubscribers || actor.ManageSubscribers) &&
		(!target.SendNewsletters || actor.SendNewsletters) &&
		(!target.ManageAutomation || actor.ManageAutomation) &&
		(!target.ViewAuditLogs || actor.ViewAuditLogs) &&
		(!target.ExportData || actor.ExportData) &&
		(!target.ReadAdmin || actor.ReadAdmin)
}

func fieldAccessRank(level FieldAccessLevel) int {
	switch level {
	case FieldAccessWrite:
		return 2
	case FieldAccessRead:
		return 1
	default:
		return 0
	}
}

func collectionScopesCover(actor RoleDefinition, scopes []CollectionScope) bool {
	for _, scope := range scopes {
		if scope.Permissions.Create && !CollectionActionAllowed(actor, scope.Collection, "create") {
			return false
		}
		if scope.Permissions.Read && !CollectionActionAllowed(actor, scope.Collection, "read") {
			return false
		}
		if scope.Permissions.Update && !CollectionActionAllowed(actor, scope.Collection, "update") {
			return false
		}
		if scope.Permissions.Delete && !CollectionActionAllowed(actor, scope.Collection, "delete") {
			return false
		}
		for field, level := range scope.FieldAccess {
			if fieldAccessRank(FieldAccessFor(actor, scope.Collection, field)) < fieldAccessRank(level) {
				return false
			}
		}
	}
	return true
}

func CanGrantRole(actor, target RoleDefinition) bool {
	actorName := NormalizeRole(actor.Name)
	targetName := NormalizeRole(target.Name)
	if actorName == "" {
		return false
	}
	if actorName == RoleOwner {
		return true
	}
	if targetName == RoleOwner {
		return false
	}
	if !CapabilitySuperset(actor.Capabilities, target.Capabilities) {
		return false
	}
	return collectionScopesCover(actor, target.CollectionScopes)
}
