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

func TestMemberWorkflowsIntegration(t *testing.T) {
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
	namespace := fmt.Sprintf("members_%d", time.Now().UnixNano())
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
	// Two connections also exercise concurrent membership transactions without pool deadlocks.
	db, err := database.Open(ctx, config.DatabaseConfig{URL: parsed.String(), MaxOpenConns: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.ExecContext(ctx, `
 CREATE TABLE spaces(id text PRIMARY KEY,organization_id text);
 CREATE TABLE users(id text PRIMARY KEY,email text,name text,organization_id text,mfa_enabled boolean DEFAULT false,invitation_pending boolean DEFAULT false);
 CREATE TABLE space_members(user_id text,space_id text,role text,joined_at timestamptz DEFAULT now(),PRIMARY KEY(user_id,space_id));
 CREATE TABLE roles(space_id text,name text,label text,description text,capabilities jsonb,created_at timestamptz);
 CREATE TABLE role_scopes(space_id text,role_name text,collection_name text,permissions jsonb,field_access jsonb);
 CREATE TABLE space_auth_policies(space_id text PRIMARY KEY,mfa_mode text,required_roles jsonb,updated_at timestamptz);
 CREATE TABLE space_member_auth_overrides(space_id text,user_id text,mfa_override text,updated_at timestamptz,PRIMARY KEY(space_id,user_id));
 INSERT INTO spaces VALUES('space','org');
 INSERT INTO users(id,email,name,organization_id) VALUES ('owner','owner@example.com','Owner','org'),('second','second@example.com','Second','org'),('editor','editor@example.com','Editor','org'),('outside','outside@example.com','Outside','other');
 INSERT INTO space_members(user_id,space_id,role) VALUES('owner','space','owner'),('editor','space','editor');`)
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(db)
	var owner, adminRole RoleDefinition
	for _, role := range Definitions() {
		if role.Name == RoleOwner {
			owner = role
		}
		if role.Name == RoleAdmin {
			adminRole = role
		}
	}
	limited := RoleDefinition{Name: "member_manager", Capabilities: Capabilities{ManageMembers: true, ReadAdmin: true}}
	if _, err := db.ExecContext(ctx, "INSERT INTO space_member_auth_overrides VALUES ('space', 'second', 'not_required', NOW())"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.AddMember(ctx, "space", owner, AddMemberInput{Email: "owner@example.com", Role: "viewer"}); !errors.Is(err, ErrMemberExists) {
		t.Fatalf("duplicate add: %v", err)
	}
	if _, err := service.AddMember(ctx, "space", owner, AddMemberInput{Email: "outside@example.com", Role: "viewer"}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-organization add: %v", err)
	}
	if _, err := service.AddMember(ctx, "space", owner, AddMemberInput{Email: "missing@example.com", Role: "viewer"}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing account: %v", err)
	}
	if _, err := service.AddMember(ctx, "space", adminRole, AddMemberInput{Email: "second@example.com", Role: "owner"}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("owner grant by admin: %v", err)
	}
	if err := service.UpdateMemberRole(ctx, "space", "owner", adminRole, UpdateMemberRoleInput{Role: "viewer"}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("owner demotion by admin: %v", err)
	}
	if err := service.UpdateMemberRole(ctx, "space", "owner", owner, UpdateMemberRoleInput{Role: "viewer"}); err == nil {
		t.Fatal("last owner demoted")
	}
	if err := service.UpdateMemberRole(ctx, "space", "editor", limited, UpdateMemberRoleInput{Role: "viewer"}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("higher-privilege target demoted: %v", err)
	}
	if err := service.RemoveMember(ctx, "space", "editor", limited); !errors.Is(err, ErrForbidden) {
		t.Fatalf("higher-privilege target removed: %v", err)
	}
	if err := service.RemoveMember(ctx, "space", "owner", owner); !errors.Is(err, ErrForbidden) {
		t.Fatalf("owner removed: %v", err)
	}
	member, err := service.AddMember(ctx, "space", owner, AddMemberInput{Email: " SECOND@example.com ", Role: "owner"})
	if err != nil || member.UserID != "second" || member.MFAOverride != "inherit" || !member.MFACompliant {
		t.Fatalf("add normalized email: %#v, %v", member, err)
	}
	var staleOverrides int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM space_member_auth_overrides WHERE user_id='second'").Scan(&staleOverrides); err != nil || staleOverrides != 0 {
		t.Fatalf("re-added member retained exemption: %d, %v", staleOverrides, err)
	}
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for _, id := range []string{"owner", "second"} {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			results <- service.UpdateMemberRole(ctx, "space", id, owner, UpdateMemberRoleInput{Role: "viewer"})
		}(id)
	}
	wg.Wait()
	close(results)
	successes := 0
	for err := range results {
		if err == nil {
			successes++
		}
	}
	if successes != 1 {
		t.Fatalf("concurrent demotions succeeded %d times; want one", successes)
	}
	var owners int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM space_members WHERE role='owner'").Scan(&owners); err != nil || owners != 1 {
		t.Fatalf("owner count=%d, err=%v", owners, err)
	}
	if err := service.UpdateMemberRole(ctx, "space", "editor", owner, UpdateMemberRoleInput{Role: "author"}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.UpdateMFAPolicy(ctx, "space", UpdateMFAPolicyInput{Mode: "selected_roles"}); err == nil {
		t.Fatal("empty selected-role policy accepted")
	}
	if _, err := service.UpdateMFAPolicy(ctx, "space", UpdateMFAPolicyInput{Mode: "selected_roles", RequiredRoles: []string{"author"}}); err != nil {
		t.Fatal(err)
	}
	members, err := service.ListMembers(ctx, "space", "owner")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, item := range members {
		if item.UserID == "editor" {
			found = true
			if !item.MFARequired || item.MFACompliant {
				t.Fatalf("required 2FA state: %#v", item)
			}
		}
	}
	if !found {
		t.Fatal("missing editor")
	}
	if err := service.UpdateMemberMFAOverride(ctx, "space", "editor", UpdateMemberMFAOverrideInput{Override: "not_required"}); err != nil {
		t.Fatal(err)
	}
	members, err = service.ListMembers(ctx, "space", "owner")
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range members {
		if item.UserID == "editor" && (item.MFARequired || !item.MFACompliant) {
			t.Fatalf("exempt state: %#v", item)
		}
		if item.Role == "owner" {
			if err := service.UpdateMemberMFAOverride(ctx, "space", item.UserID, UpdateMemberMFAOverrideInput{Override: "not_required"}); err == nil {
				t.Fatal("owner exempted")
			}
		}
	}
	if err := service.UpdateMemberMFAOverride(ctx, "space", "editor", UpdateMemberMFAOverrideInput{Override: "inherit"}); err != nil {
		t.Fatal(err)
	}
	if err := service.UpdateMemberMFAOverride(ctx, "space", "editor", UpdateMemberMFAOverrideInput{Override: "not_required"}); err != nil {
		t.Fatal(err)
	}
	if err := service.RemoveMember(ctx, "space", "editor", owner); err != nil {
		t.Fatal(err)
	}
	var overrides int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM space_member_auth_overrides WHERE user_id = 'editor'").Scan(&overrides); err != nil || overrides != 0 {
		t.Fatalf("removed membership retained overrides: %d, %v", overrides, err)
	}
	if err := service.RemoveMember(ctx, "space", "editor", owner); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing removal: %v", err)
	}
}
