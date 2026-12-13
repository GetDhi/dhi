package content

import (
	"context"
	"fmt"
	"strings"
)

// PublishedProfiles resolves only published snapshots from the same publication.
func (s *Service) PublishedProfiles(ctx context.Context, spaceSlug, collection, locale string, ids []string) (map[string]Entry, error) {
	out := map[string]Entry{}
	if len(ids) == 0 {
		return out, nil
	}
	cc, err := s.loadPublicCollectionContext(ctx, spaceSlug, collection)
	if err != nil {
		return out, err
	}
	if !cc.Collection.Schema.Localized {
		locale = ""
	}
	locale, err = resolveLocale(cc, locale)
	if err != nil {
		return out, err
	}
	args := []any{cc.Space.ID, cc.Collection.ID, locale}
	slots := []string{}
	for _, id := range ids {
		if len(args) >= 503 {
			break
		}
		args = append(args, id)
		slots = append(slots, fmt.Sprintf("$%d", len(args)))
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id, space_id, collection_id, translation_key, data, status, locale, COALESCE(slug, ''), created_by, updated_by, published_at, created_at, updated_at, current_version, scheduled_at, COALESCE(comment_mode, 'inherit') FROM published_entries WHERE space_id=$1 AND collection_id=$2 AND locale=$3 AND status='published' AND id IN (`+strings.Join(slots, ",")+`)`, args...)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		entry, err := scanEntry(rows, collection)
		if err != nil {
			return out, err
		}
		out[entry.ID] = entry
	}
	return out, rows.Err()
}
