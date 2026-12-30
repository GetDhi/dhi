package auth

import (
	"context"
	"encoding/json"
	"strings"
)

type OrganizationPage struct {
	Organizations []OrganizationSummary `json:"organizations"`
	Page          int                   `json:"page"`
	PageSize      int                   `json:"page_size"`
	Total         int                   `json:"total"`
}

// SearchOrganizations exposes the shared sign-in directory without downloading
// every organization. Remembered sessions affect ordering, never permissions.
func (s *Service) SearchOrganizations(ctx context.Context, query string, page, pageSize int, currentID string, signedInIDs []string) (OrganizationPage, error) {
	result := OrganizationPage{Organizations: []OrganizationSummary{}, Page: page, PageSize: pageSize}
	address := AddressFromContext(ctx)
	if address.Disabled {
		return result, ErrUnauthorized
	}
	if pageSize < 1 || pageSize > 50 {
		pageSize = 10
	}
	if page < 1 {
		page = 1
	}
	result.PageSize = pageSize
	boundID := ""
	if address.Organization != nil {
		boundID = address.Organization.ID
	}
	escaped := strings.NewReplacer("\\", "\\\\", "%", "\\%", "_", "\\_").Replace(strings.TrimSpace(query))
	pattern := "%" + escaped + "%"
	// Empty bootstrap organizations have no account that can sign in.
	const filter = ` WHERE ($2='' OR o.id=$2) AND (o.name ILIKE $1 OR o.slug ILIKE $1)
 AND EXISTS(SELECT 1 FROM users u WHERE u.organization_id=o.id AND NOT u.invitation_pending)`
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM organizations o`+filter, pattern, boundID).Scan(&result.Total); err != nil {
		return result, err
	}
	last := (result.Total + pageSize - 1) / pageSize
	if last < 1 {
		last = 1
	}
	if page > last {
		page = last
	}
	result.Page = page
	if signedInIDs == nil {
		signedInIDs = []string{}
	}
	priority, err := json.Marshal(signedInIDs)
	if err != nil {
		return result, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT o.id,o.name,o.slug,o.description,o.created_at,o.updated_at FROM organizations o`+filter+`
 ORDER BY CASE WHEN o.id=$3 THEN 0 WHEN o.id IN(SELECT jsonb_array_elements_text($4::jsonb)) THEN 1 ELSE 2 END,
 lower(o.name),o.id LIMIT $5 OFFSET $6`, pattern, boundID, currentID, string(priority), pageSize, (page-1)*pageSize)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	for rows.Next() {
		var org OrganizationSummary
		if err = rows.Scan(&org.ID, &org.Name, &org.Slug, &org.Description, &org.CreatedAt, &org.UpdatedAt); err != nil {
			return result, err
		}
		result.Organizations = append(result.Organizations, org)
	}
	return result, rows.Err()
}
