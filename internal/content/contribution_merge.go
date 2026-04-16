package content

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"dhi/internal/permissions"
	"dhi/internal/schema"
)

type contributionStateUpdate struct {
	Status string
	ActorID string
	Note string
	Merge *ContributionMergeSummary
}

func normalizeContributionMergeFields(collectionFields []string, requested []string) ([]string, error) {
	if len(requested) == 0 {
		return nil, nil
	}
	allowed := make(map[string]struct{}, len(collectionFields))
	for _, fieldName := range collectionFields {
		allowed[strings.TrimSpace(fieldName)] = struct{}{}
	}
	normalized := make([]string, 0, len(requested))
	seen := make(map[string]struct{}, len(requested))
	for _, fieldName := range requested {
		fieldName = strings.TrimSpace(fieldName)
		if fieldName == "" {
			continue
		}
		if _, ok := allowed[fieldName]; !ok {
			return nil, fmt.Errorf("%w: contribution partial merge field %s is not part of this collection", ErrInvalid, fieldName)
		}
		if _, exists := seen[fieldName]; exists {
			continue
		}
		seen[fieldName] = struct{}{}
		normalized = append(normalized, fieldName)
	}
	if len(normalized) == 0 {
		return nil, fmt.Errorf("%w: choose at least one field for a partial contribution merge", ErrInvalid)
	}
	slices.Sort(normalized)
	return normalized, nil
}

func loadContributionMergeBaselineTx(ctx context.Context, tx *sql.Tx, entry Entry) (map[string]any, *ContributionMergeSummary, error) {
	liveRow := tx.QueryRowContext(ctx, `
SELECT id, entry_id, version, translation_key, data, status, locale, COALESCE(slug, ''), scheduled_at, published_at, created_by, created_at
       , COALESCE(comment_mode, 'inherit')
FROM entry_versions
WHERE entry_id = $1 AND status = 'published'
ORDER BY published_at DESC NULLS LAST, version DESC
LIMIT 1;
`, entry.ID)
	liveVersion, err := scanEntryVersion(liveRow)
	if err == nil && liveVersion.Version < entry.CurrentVersion {
		return copyMap(liveVersion.Data), &ContributionMergeSummary{
			Mode:            "partial",
			BaselineKind:    "live",
			BaselineVersion: liveVersion.Version,
		}, nil
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, nil, fmt.Errorf("load contribution live baseline: %w", err)
	}

	if entry.CurrentVersion > 1 {
		previousRow := tx.QueryRowContext(ctx, `
SELECT id, entry_id, version, translation_key, data, status, locale, COALESCE(slug, ''), scheduled_at, published_at, created_by, created_at
       , COALESCE(comment_mode, 'inherit')
FROM entry_versions
WHERE entry_id = $1 AND version = $2;
`, entry.ID, entry.CurrentVersion-1)
		previousVersion, previousErr := scanEntryVersion(previousRow)
		if previousErr == nil {
			return copyMap(previousVersion.Data), &ContributionMergeSummary{
				Mode:            "partial",
				BaselineKind:    "previous_version",
				BaselineVersion: previousVersion.Version,
			}, nil
		}
		if !errors.Is(previousErr, sql.ErrNoRows) {
			return nil, nil, fmt.Errorf("load contribution previous baseline: %w", previousErr)
		}
	}

	return map[string]any{}, &ContributionMergeSummary{
		Mode:         "partial",
		BaselineKind: "empty",
	}, nil
}

func collectionFieldNames(collectionFields []schema.FieldDefinition) []string {
	out := make([]string, 0, len(collectionFields))
	for _, field := range collectionFields {
		out = append(out, field.Name)
	}
	return out
}

func (s *Service) applyContributionPartialMergeTx(
	ctx context.Context,
	tx *sql.Tx,
	cc CollectionContext,
	role permissions.RoleDefinition,
	entry Entry,
	actorID string,
	mergeFields []string,
) (Entry, []relationWrite, *ContributionMergeSummary, error) {
	if _, err := tx.ExecContext(ctx, `SELECT 1 FROM entries WHERE id = $1 FOR UPDATE;`, entry.ID); err != nil {
		return Entry{}, nil, nil, fmt.Errorf("lock entry for contribution partial merge: %w", err)
	}
	normalizedFields, err := normalizeContributionMergeFields(collectionFieldNames(cc.Collection.Schema.Fields), mergeFields)
	if err != nil {
		return Entry{}, nil, nil, err
	}
	baselineData, mergeSummary, err := loadContributionMergeBaselineTx(ctx, tx, entry)
	if err != nil {
		return Entry{}, nil, nil, err
	}
	if mergeSummary == nil {
		mergeSummary = &ContributionMergeSummary{Mode: "partial"}
	}
	mergeSummary.Mode = "partial"
	mergeSummary.FieldNames = normalizedFields

	mergedData := copyMap(baselineData)
	for _, fieldName := range normalizedFields {
		if value, ok := entry.Data[fieldName]; ok {
			mergedData[fieldName] = value
		} else {
			delete(mergedData, fieldName)
		}
	}

	validatedData, relations, _, _, _, _, err := s.validateEntryData(
		ctx,
		cc,
		mergedData,
		entry.Locale,
		entry.Status,
		entry.ScheduledAt,
		role,
		entry.ID,
	)
	if err != nil {
		return Entry{}, nil, nil, err
	}

	next := entry
	next.Data = validatedData
	next.UpdatedBy = actorID
	next.UpdatedAt = time.Now().UTC()
	next.CurrentVersion++
	return next, relations, mergeSummary, nil
}
