package schema

import (
	"context"
	"fmt"
	"net/url"
)

// PublicWebsiteURL returns the publication homepage, preferring a verified
// primary domain. A space with no configured public collection has no website.
// Callers must resolve the user's space access before requesting this metadata.
func (s *Service) PublicWebsiteURL(ctx context.Context, space Space) (string, error) {
	var available bool
	var domain string
	err := s.db.QueryRowContext(ctx, `
SELECT EXISTS (
    SELECT 1 FROM collections WHERE space_id = $1 AND name IN ($2, $3, $4)
), COALESCE((
    SELECT domain FROM domains WHERE space_id = $1 AND is_primary AND verified_at IS NOT NULL
    ORDER BY created_at ASC LIMIT 1
), '');`, space.ID, space.Site.Collections.Posts, space.Site.Collections.Pages, space.Site.Collections.Links).Scan(&available, &domain)
	if err != nil {
		return "", fmt.Errorf("load public website address: %w", err)
	}
	if !available {
		return "", nil
	}
	return publicationHomeURL(space, domain), nil
}

func publicationHomeURL(space Space, domain string) string {
	base := "/" + url.PathEscape(space.Slug)
	if domain != "" {
		base = "https://" + domain
	}
	localization := space.Site.Localization
	if localization.Enabled && len(localization.Locales) > 1 {
		locale := localization.DefaultLocale
		if locale == "" {
			locale = localization.Locales[0].Code
		}
		base += "/" + url.PathEscape(locale)
	}
	return base + "/"
}
