package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"
)

var ErrOrganizationRequired = errors.New("organization is required")

type OrganizationSummary struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (s *Service) SetupRequired(ctx context.Context) (bool, error) {
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM organizations;`).Scan(&count); err != nil {
		return false, fmt.Errorf("count organizations: %w", err)
	}
	return count == 0, nil
}

func (s *Service) ListOrganizations(ctx context.Context, token string) ([]OrganizationSummary, error) {
	if strings.TrimSpace(token) == "" {
		rows, err := s.db.QueryContext(ctx, `
SELECT id, name, slug, description, created_at, updated_at
FROM organizations
ORDER BY CASE WHEN slug = 'default' THEN 1 ELSE 0 END, created_at ASC;
`)
		if err != nil {
			return nil, fmt.Errorf("list organizations: %w", err)
		}
		defer rows.Close()

		organizations := []OrganizationSummary{}
		for rows.Next() {
			var org OrganizationSummary
			if err := rows.Scan(
				&org.ID,
				&org.Name,
				&org.Slug,
				&org.Description,
				&org.CreatedAt,
				&org.UpdatedAt,
			); err != nil {
				return nil, fmt.Errorf("scan organization: %w", err)
			}
			organizations = append(organizations, org)
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("iterate organizations: %w", err)
		}
		if len(organizations) > 1 {
			filtered := make([]OrganizationSummary, 0, len(organizations))
			for _, org := range organizations {
				if org.Slug == "default" {
					continue
				}
				filtered = append(filtered, org)
			}
			if len(filtered) > 0 {
				return filtered, nil
			}
		}
		return organizations, nil
	}

	user, err := s.CurrentUser(ctx, token)
	if err != nil {
		return nil, err
	}

	rows, err := s.db.QueryContext(ctx, `
SELECT id, name, slug, description, created_at, updated_at
FROM organizations
WHERE id IN (
    SELECT organization_id
    FROM users
    WHERE email = $1
)
ORDER BY created_at ASC;
`, user.Email)
	if err != nil {
		return nil, fmt.Errorf("list organizations: %w", err)
	}
	defer rows.Close()

	var organizations []OrganizationSummary
	for rows.Next() {
		var org OrganizationSummary
		if err := rows.Scan(
			&org.ID,
			&org.Name,
			&org.Slug,
			&org.Description,
			&org.CreatedAt,
			&org.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan organization: %w", err)
		}
		organizations = append(organizations, org)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate organizations: %w", err)
	}
	return organizations, nil
}

func (s *Service) organizationBySlug(ctx context.Context, slug string) (OrganizationSummary, error) {
	var org OrganizationSummary
	err := s.db.QueryRowContext(ctx, `
SELECT id, name, slug, description, created_at, updated_at
FROM organizations
WHERE slug = $1;
`, normalizeOrganizationSlug(slug)).Scan(
		&org.ID,
		&org.Name,
		&org.Slug,
		&org.Description,
		&org.CreatedAt,
		&org.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return OrganizationSummary{}, ErrUnauthorized
		}
		return OrganizationSummary{}, fmt.Errorf("load organization by slug: %w", err)
	}
	return org, nil
}

func (s *Service) organizationByHost(ctx context.Context, host string) (OrganizationSummary, error) {
	normalizedHost := normalizeHost(host)
	if normalizedHost == "" {
		return OrganizationSummary{}, ErrOrganizationRequired
	}

	var org OrganizationSummary
	err := s.db.QueryRowContext(ctx, `
SELECT DISTINCT o.id, o.name, o.slug, o.description, o.created_at, o.updated_at
FROM organizations o
JOIN spaces sp ON sp.organization_id = o.id
JOIN domains d ON d.space_id = sp.id
WHERE LOWER(d.domain) = LOWER($1)
ORDER BY o.created_at ASC
LIMIT 1;
`, normalizedHost).Scan(
		&org.ID,
		&org.Name,
		&org.Slug,
		&org.Description,
		&org.CreatedAt,
		&org.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return OrganizationSummary{}, ErrOrganizationRequired
		}
		return OrganizationSummary{}, fmt.Errorf("load organization by host: %w", err)
	}
	return org, nil
}

func (s *Service) defaultOrganization(ctx context.Context) (OrganizationSummary, error) {
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM organizations;`).Scan(&count); err != nil {
		return OrganizationSummary{}, fmt.Errorf("count organizations: %w", err)
	}
	if count != 1 {
		return OrganizationSummary{}, ErrOrganizationRequired
	}

	var org OrganizationSummary
	err := s.db.QueryRowContext(ctx, `
SELECT id, name, slug, description, created_at, updated_at
FROM organizations
ORDER BY created_at ASC
LIMIT 1;
`).Scan(
		&org.ID,
		&org.Name,
		&org.Slug,
		&org.Description,
		&org.CreatedAt,
		&org.UpdatedAt,
	)
	if err != nil {
		return OrganizationSummary{}, fmt.Errorf("load default organization: %w", err)
	}
	return org, nil
}

func (s *Service) resolveOrganizationForRequest(ctx context.Context, r *http.Request, explicitSlug string) (OrganizationSummary, error) {
	if org, err := s.organizationByHost(ctx, r.Host); err == nil {
		return org, nil
	}
	if strings.TrimSpace(explicitSlug) != "" {
		return s.organizationBySlug(ctx, explicitSlug)
	}
	if querySlug := strings.TrimSpace(r.URL.Query().Get("org")); querySlug != "" {
		return s.organizationBySlug(ctx, querySlug)
	}
	return s.defaultOrganization(ctx)
}

func (s *Service) ResolveOrganizationForRequest(ctx context.Context, r *http.Request, explicitSlug string) (OrganizationSummary, error) {
	return s.resolveOrganizationForRequest(ctx, r, explicitSlug)
}

func normalizeOrganizationSlug(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.ReplaceAll(value, "_", "-")
	var b strings.Builder
	lastDash := false
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z':
			b.WriteRune(r)
			lastDash = false
		case r >= '0' && r <= '9':
			b.WriteRune(r)
			lastDash = false
		default:
			if !lastDash && b.Len() > 0 {
				b.WriteRune('-')
				lastDash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

func normalizeHost(host string) string {
	host = strings.ToLower(strings.TrimSpace(host))
	if host == "" {
		return ""
	}
	if parsedHost, _, err := net.SplitHostPort(host); err == nil {
		return parsedHost
	}
	return host
}
