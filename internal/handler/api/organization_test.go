package api

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestOrganizationSlugConflict(t *testing.T) {
	for _, constraint := range []string{"organizations_slug_key", "organization_templates_organization_slug_idx", "users_organization_email_idx"} {
		t.Run(constraint, func(t *testing.T) {
			response := httptest.NewRecorder()
			err := fmt.Errorf("create: %w", &pgconn.PgError{Code: "23505", ConstraintName: constraint})
			respondOrganizationCreateError(response, err, "organization")
			if constraint == "users_organization_email_idx" {
				if response.Code != 400 {
					t.Fatalf("unrelated conflict returned %d", response.Code)
				}
			} else if response.Code != 409 || !strings.Contains(response.Body.String(), "Choose another slug") || strings.Contains(response.Body.String(), constraint) {
				t.Fatalf("unexpected slug response: %d %s", response.Code, response.Body.String())
			}
		})
	}
}
