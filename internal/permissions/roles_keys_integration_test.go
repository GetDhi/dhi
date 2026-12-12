package permissions

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"sync"
	"testing"
	"time"

	"dhi/internal/config"
	"dhi/internal/database"
)

func TestRolesAndKeysIntegration(t *testing.T) {
	dsn := os.Getenv("DHI_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set DHI_TEST_DATABASE_URL for isolated-schema PostgreSQL coverage")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	admin, err := database.Open(ctx, config.DatabaseConfig{URL: dsn, MaxOpenConns: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	namespace := fmt.Sprintf("roles_keys_%d", time.Now().UnixNano())
	if _, err := admin.ExecContext(ctx, "CREATE SCHEMA "+namespace); err != nil {
		t.Fatal(err)
	}
	defer admin.ExecContext(context.Background(), "DROP SCHEMA "+namespace+" CASCADE")
	parsed, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	q := parsed.Query()
	q.Set("search_path", namespace)
	parsed.RawQuery = q.Encode()
	db, err := database.Open(ctx, config.DatabaseConfig{URL: parsed.String(), MaxOpenConns: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.ExecContext(ctx, `
 CREATE TABLE spaces(id text PRIMARY KEY,slug text);
 CREATE TABLE collections(space_id text,name text);
 CREATE TABLE roles(id text PRIMARY KEY,space_id text,name text,label text,description text,capabilities jsonb,created_at timestamptz,updated_at timestamptz,UNIQUE(space_id,name));
 CREATE TABLE role_scopes(id text PRIMARY KEY,space_id text,role_name text,collection_name text,permissions jsonb,field_access jsonb,created_at timestamptz,updated_at timestamptz);
 CREATE TABLE api_keys(id text PRIMARY KEY,space_id text,name text,token_hash text,role text,read_only boolean,allowed_collections jsonb,created_by text,last_used_at timestamptz,expires_at timestamptz,created_at timestamptz,revoked_at timestamptz);
 CREATE TABLE space_members(user_id text,space_id text,role text);
 CREATE TABLE space_auth_policies(space_id text PRIMARY KEY,mfa_mode text,required_roles jsonb,updated_at timestamptz);
 INSERT INTO spaces VALUES('space','test-space');
 INSERT INTO collections VALUES('space','posts'),('space','pages');`)
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(db)
	var owner, adminRole RoleDefinition
	for _, def := range Definitions() {
		if def.Name == RoleOwner {
			owner = def
		}
		if def.Name == RoleAdmin {
			adminRole = def
		}
	}
	manager := RoleDefinition{Name: "role_manager", Capabilities: Capabilities{ManageRoles: true, ReadAdmin: true}}
	input := CreateRoleInput{Name: "reviewer", Label: " Reviewer ", Capabilities: Capabilities{ReadAdmin: true}}
	role, err := service.CreateRole(ctx, "space", owner, input)
	if err != nil || role.Label != "Reviewer" || len(role.CollectionScopes) != 0 {
		t.Fatalf("create inherited role: %#v, %v", role, err)
	}
	if _, err := service.CreateRole(ctx, "space", owner, input); !errors.Is(err, ErrRoleExists) {
		t.Fatalf("duplicate role: %v", err)
	}
	role, err = service.ResolveRoleDefinition(ctx, "space", "reviewer")
	if err != nil || !CollectionActionAllowed(role, "pages", "read") {
		t.Fatalf("inherited read access: %#v, %v", role, err)
	}
	scopes := []CollectionScope{{Collection: "posts", Permissions: CollectionPermissions{Read: true}, FieldAccess: map[string]FieldAccessLevel{"internal_notes": FieldAccessHidden}}}
	if _, err := service.UpdateRoleScopes(ctx, "space", "reviewer", owner, UpdateRoleScopesInput{CollectionScopes: scopes}); err != nil {
		t.Fatal(err)
	}
	role, err = service.ResolveRoleDefinition(ctx, "space", "reviewer")
	if err != nil || CollectionActionAllowed(role, "pages", "read") || FieldAccessFor(role, "posts", "internal_notes") != FieldAccessHidden {
		t.Fatalf("scoped access: %#v, %v", role, err)
	}
	if _, err := service.UpdateRoleScopes(ctx, "space", "reviewer", owner, UpdateRoleScopesInput{}); err != nil {
		t.Fatal(err)
	}
	role, err = service.ResolveRoleDefinition(ctx, "space", "reviewer")
	if err != nil || len(role.CollectionScopes) != 0 || !CollectionActionAllowed(role, "pages", "read") {
		t.Fatalf("reset inheritance: %#v, %v", role, err)
	}

	scopedActor := RoleDefinition{Name: "scoped_manager", Capabilities: Capabilities{ReadAdmin: true, ManageRoles: true}, CollectionScopes: scopes}
	if _, err := service.CreateRole(ctx, "space", scopedActor, CreateRoleInput{Name: "broad_inherited", Label: "Broad", Capabilities: Capabilities{ReadAdmin: true}}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("scoped manager granted global access: %v", err)
	}
	if _, err := service.CreateRole(ctx, "space", scopedActor, CreateRoleInput{Name: "implicit_fields", Label: "Implicit fields", Capabilities: Capabilities{ReadAdmin: true}, CollectionScopes: []CollectionScope{{Collection: "posts", Permissions: CollectionPermissions{Read: true}}}}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("omitting a field restriction broadened access: %v", err)
	}
	if _, err := service.CreateRole(ctx, "space", scopedActor, CreateRoleInput{Name: "safe_scoped", Label: "Safe", Capabilities: Capabilities{ReadAdmin: true}, CollectionScopes: scopes}); err != nil {
		t.Fatal(err)
	}
	privileged, err := service.CreateRole(ctx, "space", owner, CreateRoleInput{Name: "privileged", Label: "Privileged", Capabilities: owner.Capabilities})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.UpdateRole(ctx, "space", privileged.Name, manager, UpdateRoleInput{Label: "Downgraded", Capabilities: Capabilities{ReadAdmin: true}}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("higher role downgraded: %v", err)
	}
	if _, err := service.UpdateRoleScopes(ctx, "space", privileged.Name, manager, UpdateRoleScopesInput{}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("higher role scopes modified: %v", err)
	}
	if err := service.DeleteRole(ctx, "space", privileged.Name, manager); !errors.Is(err, ErrForbidden) {
		t.Fatalf("higher role deleted: %v", err)
	}
	if _, err := service.CreateAPIKey(ctx, "space", "user", adminRole, CreateAPIKeyInput{Name: "Owner", Role: "owner"}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("owner key created by admin: %v", err)
	}
	past := time.Now().UTC().Add(-time.Hour)
	if _, err := service.CreateAPIKey(ctx, "space", "user", owner, CreateAPIKeyInput{Name: "Past", Role: "viewer", ExpiresAt: &past}); err == nil {
		t.Fatal("past expiry accepted")
	}
	if _, err := service.CreateAPIKey(ctx, "space", "user", owner, CreateAPIKeyInput{Name: "Invalid collection", Role: "viewer", AllowedCollections: []string{"missing"}}); err == nil {
		t.Fatal("unknown collection accepted")
	}
	future := time.Now().UTC().Add(time.Hour)
	key, err := service.CreateAPIKey(ctx, "space", "user", owner, CreateAPIKeyInput{Name: " Scoped key ", Role: "reviewer", ReadOnly: true, AllowedCollections: []string{" POSTS ", "posts"}, ExpiresAt: &future})
	if err != nil || key.Token == "" || key.Name != "Scoped key" || len(key.AllowedCollections) != 1 {
		t.Fatalf("create key: %#v, %v", key, err)
	}
	authenticated, err := service.AuthenticateAPIKey(ctx, key.Token)
	if err != nil || !authenticated.ReadOnly || authenticated.Token != "" {
		t.Fatalf("authenticate: %#v, %v", authenticated, err)
	}
	access, err := service.ResolveAPIKeyAccess(ctx, authenticated, "test-space")
	if err != nil || !access.AllowsCollection("posts") || access.AllowsCollection("pages") {
		t.Fatalf("key scope: %#v, %v", access, err)
	}
	listed, err := service.ListAPIKeys(ctx, "space")
	if err != nil || len(listed) != 1 || listed[0].Token != "" || listed[0].LastUsedAt == nil {
		t.Fatalf("list key: %#v, %v", listed, err)
	}
	if err := service.DeleteRole(ctx, "space", "reviewer", owner); err == nil {
		t.Fatal("role assigned to key deleted")
	}
	ownerKey, err := service.CreateAPIKey(ctx, "space", "user", owner, CreateAPIKeyInput{Name: "Owner key", Role: "owner"})
	if err != nil {
		t.Fatal(err)
	}
	if err := service.RevokeAPIKey(ctx, "space", ownerKey.ID, adminRole); !errors.Is(err, ErrForbidden) {
		t.Fatalf("owner key revoked by admin: %v", err)
	}
	if err := service.RevokeAPIKey(ctx, "space", key.ID, owner); err != nil {
		t.Fatal(err)
	}
	if _, err := service.AuthenticateAPIKey(ctx, key.Token); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("revoked token accepted: %v", err)
	}
	if err := service.RevokeAPIKey(ctx, "space", key.ID, owner); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second revoke: %v", err)
	}
	if _, err := db.ExecContext(ctx, "INSERT INTO space_members VALUES('member','space','reviewer')"); err != nil {
		t.Fatal(err)
	}
	if err := service.DeleteRole(ctx, "space", "reviewer", owner); err == nil {
		t.Fatal("assigned role deleted")
	}
	if _, err := db.ExecContext(ctx, "DELETE FROM space_members"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.UpdateMFAPolicy(ctx, "space", UpdateMFAPolicyInput{Mode: "selected_roles", RequiredRoles: []string{"reviewer"}}); err != nil {
		t.Fatal(err)
	}
	if err := service.DeleteRole(ctx, "space", "reviewer", owner); err == nil {
		t.Fatal("policy role deleted")
	}
	if _, err := service.UpdateMFAPolicy(ctx, "space", UpdateMFAPolicyInput{Mode: "optional"}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.UpdateRoleScopes(ctx, "space", "reviewer", owner, UpdateRoleScopesInput{CollectionScopes: scopes}); err != nil {
		t.Fatal(err)
	}
	if err := service.DeleteRole(ctx, "space", "reviewer", owner); err != nil {
		t.Fatal(err)
	}
	role, err = service.CreateRole(ctx, "space", owner, input)
	if err != nil || len(role.CollectionScopes) != 0 {
		t.Fatalf("recreate: %#v, %v", role, err)
	}
	role, err = service.ResolveRoleDefinition(ctx, "space", "reviewer")
	if err != nil || len(role.CollectionScopes) != 0 {
		t.Fatalf("recreated role inherited stale scopes: %#v, %v", role, err)
	}
	if err := service.DeleteRole(ctx, "space", "viewer", owner); err == nil {
		t.Fatal("built-in role deleted")
	}
	// Deletion and a new key assignment must not both succeed for the same role.
	for i := 0; i < 5; i++ {
		name := fmt.Sprintf("race_%d", i)
		if _, err := service.CreateRole(ctx, "space", owner, CreateRoleInput{Name: name, Label: name, Capabilities: Capabilities{ReadAdmin: true}}); err != nil {
			t.Fatal(err)
		}
		var wg sync.WaitGroup
		var key APIKey
		var keyErr, deleteErr error
		wg.Add(2)
		go func() {
			defer wg.Done()
			key, keyErr = service.CreateAPIKey(ctx, "space", "user", owner, CreateAPIKeyInput{Name: name, Role: name})
		}()
		go func() { defer wg.Done(); deleteErr = service.DeleteRole(ctx, "space", name, owner) }()
		wg.Wait()
		if keyErr == nil && deleteErr == nil {
			t.Fatal("role deletion left an active key with a missing role")
		}
		if keyErr == nil {
			if err := service.RevokeAPIKey(ctx, "space", key.ID, owner); err != nil {
				t.Fatal(err)
			}
			if err := service.DeleteRole(ctx, "space", name, owner); err != nil {
				t.Fatal(err)
			}
		} else if !errors.Is(keyErr, ErrNotFound) || deleteErr != nil {
			t.Fatalf("assignment/deletion race: %v, %v", keyErr, deleteErr)
		}
	}

}
