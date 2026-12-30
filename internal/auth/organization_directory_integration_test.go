package auth

import (
	"context"
	"errors"
	"net/http/httptest"
	"testing"
)

func TestOrganizationDirectorySearchAndPagination(t *testing.T) {
	service, ctx, current, token := accountTestService(t)
	signed, _, err := service.CreateOrganizationFromCurrentUser(ctx, token, CreateOrganizationInput{Name: "Zulu", Slug: "zulu", Password: "SeparatePassword123!"}, httptest.NewRequest("POST", "http://localhost:8090/", nil))
	if err != nil {
		t.Fatal(err)
	}
	_, err = service.db.ExecContext(ctx, `
 INSERT INTO organizations(id,name,slug) SELECT 'org_directory_'||n, 'Team '||lpad(n::text,3,'0'), 'team-'||n FROM generate_series(1,100) n;
 INSERT INTO organizations(id,name,slug) VALUES('org_percent','100% Studio','percent-studio'),('org_bootstrap','Default Organization','default'),('org_pending','Pending Organization','pending');
 INSERT INTO users(id,organization_id,email,name,password_hash,password_algo,invitation_pending)
 SELECT 'user_'||id,id,'person@example.com','Directory fixture','unused','unused',false FROM organizations WHERE id LIKE 'org_directory_%' OR id='org_percent';
 INSERT INTO users(id,organization_id,email,name,password_hash,password_algo,invitation_pending) VALUES('pending_user','org_pending','pending@example.com','Pending','','',true);
 `)
	if err != nil {
		t.Fatal(err)
	}
	first, err := service.SearchOrganizations(ctx, "", 1, 10, current.Organization.ID, []string{signed.Organization.ID})
	if err != nil {
		t.Fatal(err)
	}
	if first.Total != 103 || len(first.Organizations) != 10 || first.Page != 1 {
		t.Fatalf("incorrect page: %+v", first)
	}
	if first.Organizations[0].ID != current.Organization.ID || first.Organizations[1].ID != signed.Organization.ID {
		t.Fatal("current and signed-in organizations must precede the directory")
	}
	second, err := service.SearchOrganizations(ctx, "", 2, 10, current.Organization.ID, []string{signed.Organization.ID})
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, org := range first.Organizations {
		seen[org.ID] = true
	}
	for _, org := range second.Organizations {
		if seen[org.ID] {
			t.Fatalf("organization repeated between pages: %s", org.ID)
		}
	}
	last, err := service.SearchOrganizations(ctx, "", 999, 10, "", nil)
	if err != nil || last.Page != 11 || len(last.Organizations) != 3 {
		t.Fatalf("last page: %+v %v", last, err)
	}
	matches, err := service.SearchOrganizations(ctx, "TEAM 07", 1, 10, "", nil)
	if err != nil || matches.Total != 10 {
		t.Fatalf("case-insensitive name search: %+v %v", matches, err)
	}
	bySlug, err := service.SearchOrganizations(ctx, "team-99", 1, 10, "", nil)
	if err != nil || bySlug.Total != 1 {
		t.Fatalf("slug search: %+v %v", bySlug, err)
	}
	literal, err := service.SearchOrganizations(ctx, "%", 1, 10, "", nil)
	if err != nil || literal.Total != 1 || literal.Organizations[0].ID != "org_percent" {
		t.Fatalf("percent must be literal: %+v %v", literal, err)
	}
	empty, err := service.SearchOrganizations(ctx, "_", 1, 10, "", nil)
	if err != nil || empty.Total != 0 {
		t.Fatalf("underscore must be literal: %+v %v", empty, err)
	}
	bound := context.WithValue(ctx, addressKey{}, AdminAddress{Organization: &current.Organization})
	scoped, err := service.SearchOrganizations(bound, "", 1, 10, "", nil)
	if err != nil || scoped.Total != 1 || scoped.Organizations[0].ID != current.Organization.ID {
		t.Fatalf("bound host leaked organizations: %+v %v", scoped, err)
	}
	disabled := context.WithValue(ctx, addressKey{}, AdminAddress{Disabled: true})
	if _, err = service.SearchOrganizations(disabled, "", 1, 10, "", nil); !errors.Is(err, ErrUnauthorized) {
		t.Fatal("directory available at disabled address")
	}
}

func TestReturningToCurrentOrganizationPreservesSession(t *testing.T) {
	service, ctx, user, token := accountTestService(t)
	request := httptest.NewRequest("POST", "http://localhost:8090/api/v1/auth/accounts/switch", nil)
	request.AddCookie(service.SessionCookie(token))
	recorder := httptest.NewRecorder()
	selected, err := service.SwitchAccount(recorder, request, user.ID)
	if err != nil || selected.ID != user.ID {
		t.Fatal("current account with only an active cookie must remain usable", err)
	}
	if len(recorder.Result().Cookies()) != 0 {
		t.Fatal("returning to the current organization replaced its session")
	}
	if _, err = service.CurrentUser(ctx, token); err != nil {
		t.Fatal("current session was revoked", err)
	}
}
