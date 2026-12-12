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

func TestCollectionActionAllowedUsesScopesWhenPresent(t *testing.T) {
	role := RoleDefinition{
		Name: RoleEditor,
		CollectionScopes: []CollectionScope{
			{
				Collection: "posts",
				Permissions: CollectionPermissions{
					Create: true,
					Read:   true,
					Update: false,
					Delete: false,
				},
			},
		},
	}
	if CollectionActionAllowed(role, "posts", "update") {
		t.Fatal("expected scoped update permission to be denied")
	}
	if !CollectionActionAllowed(role, "posts", "read") {
		t.Fatal("expected scoped read permission to be allowed")
	}
	if !CollectionActionAllowed(role, "pages", "update") {
		t.Fatal("expected fallback update permission for editor on unscoped collection")
	}
}

func TestCollectionActionAllowedUsesCapabilitiesForCustomRolesWithoutScopes(t *testing.T) {
	role := RoleDefinition{
		Name: "section_editor",
		Capabilities: Capabilities{
			ReadAdmin:     true,
			ManageEntries: true,
		},
	}
	if !CollectionActionAllowed(role, "posts", "create") {
		t.Fatal("expected custom role with manage_entries to create on unscoped collections")
	}
	if !CollectionActionAllowed(role, "posts", "update") {
		t.Fatal("expected custom role with manage_entries to update on unscoped collections")
	}
	if !CollectionActionAllowed(role, "posts", "delete") {
		t.Fatal("expected custom role with manage_entries to delete on unscoped collections")
	}
	if !CollectionActionAllowed(role, "posts", "read") {
		t.Fatal("expected custom role with read_admin to read on unscoped collections")
	}
}

func TestCollectionActionAllowedRestrictsScopedCustomRolesToScopedCollections(t *testing.T) {
	role := RoleDefinition{
		Name: "contributor",
		Capabilities: Capabilities{
			ReadAdmin: true,
		},
		CollectionScopes: []CollectionScope{
			{
				Collection: "posts",
				Permissions: CollectionPermissions{
					Read: true,
				},
			},
		},
	}
	if !CollectionActionAllowed(role, "posts", "read") {
		t.Fatal("expected scoped collection read to be allowed")
	}
	if CollectionActionAllowed(role, "pages", "read") {
		t.Fatal("expected unscoped collection read to be denied for custom scoped role")
	}
	if CollectionActionAllowed(role, "pages", "update") {
		t.Fatal("expected unscoped collection update to be denied for custom scoped role")
	}
}

func TestFieldAccessForDefaultsAndOverrides(t *testing.T) {
	role := RoleDefinition{
		Name: RoleEditor,
		CollectionScopes: []CollectionScope{
			{
				Collection: "posts",
				FieldAccess: map[string]FieldAccessLevel{
					"seo_title": FieldAccessRead,
				},
			},
		},
	}
	if got := FieldAccessFor(role, "posts", "seo_title"); got != FieldAccessRead {
		t.Fatalf("got %q want %q", got, FieldAccessRead)
	}
	if got := FieldAccessFor(role, "posts", "body"); got != FieldAccessWrite {
		t.Fatalf("got %q want %q", got, FieldAccessWrite)
	}
}

func TestFieldAccessForHidesUnscopedCollectionsForCustomScopedRoles(t *testing.T) {
	role := RoleDefinition{
		Name: "contributor",
		CollectionScopes: []CollectionScope{
			{
				Collection: "posts",
				FieldAccess: map[string]FieldAccessLevel{
					"title": FieldAccessWrite,
				},
			},
		},
	}
	if got := FieldAccessFor(role, "pages", "title"); got != FieldAccessHidden {
		t.Fatalf("got %q want %q", got, FieldAccessHidden)
	}
}

func TestCanGrantRoleBlocksOwnerEscalation(t *testing.T) {
	actor := RoleDefinition{Name: RoleAdmin, Capabilities: CapabilitiesFor(RoleAdmin)}
	target := RoleDefinition{Name: RoleOwner, Capabilities: CapabilitiesFor(RoleOwner)}
	if CanGrantRole(actor, target) {
		t.Fatal("admin should not be able to grant owner")
	}
}

func TestCanGrantRoleRequiresCapabilitySuperset(t *testing.T) {
	actor := RoleDefinition{Name: RoleEditor, Capabilities: CapabilitiesFor(RoleEditor)}
	target := RoleDefinition{
		Name: "newsletter_manager",
		Capabilities: Capabilities{
			ReadAdmin:       true,
			SendNewsletters: true,
		},
	}
	if CanGrantRole(actor, target) {
		t.Fatal("editor should not be able to grant newsletter send capability")
	}
}

func TestCanGrantRoleRequiresScopeCoverage(t *testing.T) {
	actor := RoleDefinition{
		Name:         "limited_manager",
		Capabilities: Capabilities{ReadAdmin: true, ManageEntries: true},
		CollectionScopes: []CollectionScope{
			{
				Collection: "posts",
				Permissions: CollectionPermissions{
					Read:   true,
					Update: true,
				},
				FieldAccess: map[string]FieldAccessLevel{
					"title": FieldAccessWrite,
					"body":  FieldAccessRead,
				},
			},
		},
	}
	target := RoleDefinition{
		Name:         "broader_role",
		Capabilities: Capabilities{ReadAdmin: true, ManageEntries: true},
		CollectionScopes: []CollectionScope{
			{
				Collection: "posts",
				Permissions: CollectionPermissions{
					Read:   true,
					Update: true,
				},
				FieldAccess: map[string]FieldAccessLevel{
					"body": FieldAccessWrite,
				},
			},
		},
	}
	if CanGrantRole(actor, target) {
		t.Fatal("actor should not be able to grant field write access they do not have")
	}
}

func TestCanGrantRoleCoversImplicitAccess(t *testing.T) {
	actor := RoleDefinition{Name: "limited_manager", Capabilities: Capabilities{ReadAdmin: true, ManageEntries: true}, CollectionScopes: []CollectionScope{{Collection: "posts", Permissions: CollectionPermissions{Read: true, Update: true}, FieldAccess: map[string]FieldAccessLevel{"body": FieldAccessRead, "secret": FieldAccessHidden}}}}
	tests := []struct {
		name    string
		target  RoleDefinition
		allowed bool
	}{
		{"unrestricted custom role", RoleDefinition{Name: "global_reader", Capabilities: Capabilities{ReadAdmin: true}}, false},
		{"system role defaults", RoleDefinition{Name: RoleViewer, Capabilities: CapabilitiesFor(RoleViewer)}, false},
		{"omitted field write restriction", RoleDefinition{Name: "writer", Capabilities: Capabilities{ReadAdmin: true}, CollectionScopes: []CollectionScope{{Collection: "posts", Permissions: CollectionPermissions{Read: true, Update: true}, FieldAccess: map[string]FieldAccessLevel{"secret": FieldAccessHidden}}}}, false},
		{"omitted hidden field restriction", RoleDefinition{Name: "reader", Capabilities: Capabilities{ReadAdmin: true}, CollectionScopes: []CollectionScope{{Collection: "posts", Permissions: CollectionPermissions{Read: true}}}}, false},
		{"read-only field default", RoleDefinition{Name: "reader", Capabilities: Capabilities{ReadAdmin: true}, CollectionScopes: []CollectionScope{{Collection: "posts", Permissions: CollectionPermissions{Read: true}, FieldAccess: map[string]FieldAccessLevel{"secret": FieldAccessHidden}}}}, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := CanGrantRole(actor, test.target); got != test.allowed {
				t.Fatalf("CanGrantRole=%v, want %v", got, test.allowed)
			}
		})
	}
	// A system role's explicit restriction also constrains its otherwise-global defaults.
	systemActor := RoleDefinition{Name: RoleAdmin, Capabilities: CapabilitiesFor(RoleAdmin), CollectionScopes: []CollectionScope{{Collection: "posts", Permissions: CollectionPermissions{}}}}
	if CanGrantRole(systemActor, RoleDefinition{Name: RoleViewer, Capabilities: CapabilitiesFor(RoleViewer)}) {
		t.Fatal("an omitted target scope bypassed the system role's explicit restriction")
	}
}
