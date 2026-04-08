package api

import (
	"testing"

	"dhi/internal/content"
	"dhi/internal/permissions"
)

func TestCanRestoreEntryVersionRequiresRestoreCapability(t *testing.T) {
	access := permissions.SpaceAccess{
		UserID: "user_1",
		Role:   permissions.RoleEditor,
		Capabilities: permissions.Capabilities{
			ManageEntries:   true,
			PublishEntries:  true,
			RestoreVersions: false,
		},
	}
	existing := content.Entry{CreatedBy: "user_1"}
	target := content.EntryVersion{Status: "draft"}

	if canRestoreEntryVersion(access, existing, target) {
		t.Fatal("expected restore to be denied without restore_versions capability")
	}
}

func TestCanRestoreEntryVersionRequiresPublishPermissionForPublishedTarget(t *testing.T) {
	access := permissions.SpaceAccess{
		UserID: "author_1",
		Role:   permissions.RoleAuthor,
		Capabilities: permissions.Capabilities{
			ManageEntries:   true,
			RestoreVersions: true,
		},
	}
	existing := content.Entry{CreatedBy: "author_1"}
	target := content.EntryVersion{Status: "published"}

	if canRestoreEntryVersion(access, existing, target) {
		t.Fatal("expected restore to be denied when restoring a published version without publish permission")
	}
}

func TestCanRestoreEntryVersionAllowsOwnedDraftRestoreForAuthor(t *testing.T) {
	access := permissions.SpaceAccess{
		UserID: "author_1",
		Role:   permissions.RoleAuthor,
		Capabilities: permissions.Capabilities{
			ManageEntries:   true,
			RestoreVersions: true,
		},
	}
	existing := content.Entry{CreatedBy: "author_1"}
	target := content.EntryVersion{Status: "draft"}

	if !canRestoreEntryVersion(access, existing, target) {
		t.Fatal("expected restore to be allowed for an author's own draft version")
	}
}
