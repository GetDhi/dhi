package permissions

import "testing"

func TestValidateRoleAcceptsSystemRoles(t *testing.T) {
	for _, role := range []string{RoleOwner, RoleAdmin, RoleEditor, RoleAuthor, RoleViewer} {
		if _, err := ValidateRole(role); err != nil {
			t.Fatalf("expected role %s to validate: %v", role, err)
		}
	}
}

func TestValidateRoleRejectsUnknownRole(t *testing.T) {
	if _, err := ValidateRole("superhero"); err == nil {
		t.Fatal("expected invalid role error")
	}
}

func TestValidateCustomRoleNameAcceptsIdentifier(t *testing.T) {
	role, err := ValidateCustomRoleName("photo_editor")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if role != "photo_editor" {
		t.Fatalf("got %q", role)
	}
}

func TestValidateCustomRoleNameRejectsSystemRole(t *testing.T) {
	if _, err := ValidateCustomRoleName(RoleEditor); err == nil {
		t.Fatal("expected system role rejection")
	}
}

func TestAuthorCapabilitiesStayScoped(t *testing.T) {
	if CanPublishEntries(RoleAuthor) {
		t.Fatal("author should not publish entries")
	}
	if !CanCreateEntries(RoleAuthor) {
		t.Fatal("author should create entries")
	}
	if CanManageMembers(RoleAuthor) {
		t.Fatal("author should not manage members")
	}
}

func TestSpaceAccessAllowsCollectionRestrictions(t *testing.T) {
	access := SpaceAccess{
		AllowedCollections: []string{"posts", "pages"},
	}
	if !access.AllowsCollection("posts") {
		t.Fatal("expected posts collection to be allowed")
	}
	if access.AllowsCollection("links") {
		t.Fatal("expected links collection to be denied")
	}
}
