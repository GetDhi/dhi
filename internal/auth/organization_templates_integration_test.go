package auth

import (
	"context"
	"fmt"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
	"time"

	"dhi/internal/config"
	"dhi/internal/database"
	"dhi/internal/schema"
)

func TestOrganizationCopiesWithSpaces(t *testing.T) {
	dsn := os.Getenv("DHI_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set DHI_TEST_DATABASE_URL for isolated-schema PostgreSQL coverage")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	admin, err := database.Open(ctx, config.DatabaseConfig{URL: dsn, MaxOpenConns: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	namespace := fmt.Sprintf("organization_copy_%d", time.Now().UnixNano())
	if _, err = admin.ExecContext(ctx, "CREATE SCHEMA "+namespace); err != nil {
		t.Fatal(err)
	}
	defer admin.ExecContext(context.Background(), "DROP SCHEMA "+namespace+" CASCADE")
	parsed, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	query := parsed.Query()
	query.Set("search_path", namespace)
	parsed.RawQuery = query.Encode()
	db, err := database.Open(ctx, config.DatabaseConfig{URL: parsed.String(), MaxOpenConns: 10})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = database.RunMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, "DELETE FROM organizations"); err != nil {
		t.Fatal(err)
	}
	service := NewService(db, config.Default().Auth, "development", "test-secret")
	request := httptest.NewRequest("POST", "http://localhost/api/v1/auth/organizations", nil)
	owner, token, err := service.CreateInitialUser(ctx, SetupInput{Email: "owner@example.com", Name: "Owner", Password: "devpassword123", OrganizationName: "Source", OrganizationSlug: "source"}, request)
	if err != nil {
		t.Fatal(err)
	}
	spaces := schema.NewService(db)
	source, err := spaces.CreateSpace(ctx, owner.ID, schema.CreateSpaceInput{Name: "Publication", Slug: "publication", Template: "blog"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, `INSERT INTO space_auth_policies (space_id,mfa_mode,required_roles,updated_at) VALUES ($1,'selected_roles','["editor"]',NOW())`, source.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, `INSERT INTO oauth_providers (organization_id,provider,enabled,client_id,client_secret_ciphertext,updated_at) VALUES ($1,'google',true,'source-client','source-secret',NOW())`, owner.Organization.ID); err != nil {
		t.Fatal(err)
	}
	template, err := service.CreateOrganizationTemplate(ctx, token, CreateOrganizationTemplateInput{Name: "Template", Slug: "template", IncludeSpaces: true, IncludeProviders: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"duplicate", "template", "template-again"} {
		t.Run(mode, func(t *testing.T) {
			var user User
			var err error
			if mode == "duplicate" {
				user, _, err = service.DuplicateOrganization(ctx, token, DuplicateOrganizationInput{Password: "copy-password123", Name: mode, Slug: mode, IncludeSpaces: true, IncludeMembers: true, IncludeProviders: true}, request)
			} else {
				user, _, err = service.CreateOrganizationFromTemplate(ctx, token, template.ID, CreateOrganizationFromTemplateInput{Password: "copy-password123", Name: mode, Slug: mode}, request)
			}
			if err != nil {
				t.Fatal(err)
			}
			var slug string
			if err = db.QueryRowContext(ctx, `SELECT slug FROM spaces WHERE organization_id=$1`, user.Organization.ID).Scan(&slug); err != nil {
				t.Fatal(err)
			}
			if slug == source.Slug {
				t.Fatal("copied space reused source URL")
			}
			for _, table := range []string{"collections", "entries", "roles", "space_auth_policies"} {
				var sourceCount, copyCount int
				if err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+table+" WHERE space_id=$1", source.ID).Scan(&sourceCount); err != nil {
					t.Fatal(err)
				}
				if err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+table+" WHERE space_id=(SELECT id FROM spaces WHERE slug=$1)", slug).Scan(&copyCount); err != nil {
					t.Fatal(err)
				}
				if copyCount != sourceCount {
					t.Fatalf("%s: source %d, copy %d", table, sourceCount, copyCount)
				}
			}
			var mfaMode, requiredRoles string
			if err = db.QueryRowContext(ctx, `SELECT mfa_mode,required_roles::text FROM space_auth_policies WHERE space_id=(SELECT id FROM spaces WHERE slug=$1)`, slug).Scan(&mfaMode, &requiredRoles); err != nil {
				t.Fatal(err)
			}
			if mfaMode != "selected_roles" || requiredRoles != `["editor"]` {
				t.Fatalf("MFA policy changed: %s %s", mfaMode, requiredRoles)
			}
			var enabled bool
			var clientID, secret string
			if err = db.QueryRowContext(ctx, `SELECT enabled,client_id,client_secret_ciphertext FROM oauth_providers WHERE organization_id=$1 AND provider='google'`, user.Organization.ID).Scan(&enabled, &clientID, &secret); err != nil {
				t.Fatal(err)
			}
			if enabled || clientID != "source-client" || secret != "" {
				t.Fatal("provider credentials were not isolated")
			}
		})
	}
}
