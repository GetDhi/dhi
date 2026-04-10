package content

import (
	"context"
	"fmt"
	"strings"

	"dhi/internal/schema"
)

type TranslationCompletionConflictError struct {
	Policy         string   `json:"policy"`
	MissingLocales []string `json:"missing_locales,omitempty"`
	NonLiveLocales []string `json:"non_live_locales,omitempty"`
}

func (e *TranslationCompletionConflictError) Error() string {
	switch e.Policy {
	case "require_all_locales_live":
		if len(e.MissingLocales) > 0 && len(e.NonLiveLocales) > 0 {
			return "all configured locales must exist and be live before this entry can go live"
		}
		if len(e.MissingLocales) > 0 {
			return "all configured locales must exist before this entry can go live"
		}
		return "all configured locales must be published or scheduled before this entry can go live"
	case "require_all_locales_present":
		return "all configured locales must exist before this entry can go live"
	default:
		return "translation completion requirements are not satisfied"
	}
}

func (e *TranslationCompletionConflictError) Is(target error) bool {
	return target == ErrConflict
}

func translationCompletionPolicy(collection schema.Collection) string {
	switch strings.TrimSpace(strings.ToLower(collection.Settings.Editor.TranslationCompletionPolicy)) {
	case "require_all_locales_present":
		return "require_all_locales_present"
	case "require_all_locales_live":
		return "require_all_locales_live"
	default:
		return "optional"
	}
}

func translationStatusCountsAsLive(status string) bool {
	switch strings.TrimSpace(strings.ToLower(status)) {
	case "published", "scheduled":
		return true
	default:
		return false
	}
}

func translationCompletionPolicyEnabled(collection schema.Collection, config schema.LocalizationConfig) bool {
	return collection.Schema.Localized && translationQueueEnabled(config) && translationCompletionPolicy(collection) != "optional"
}

func (s *Service) requireTranslationCompletionState(ctx context.Context, cc CollectionContext, currentEntryID, translationKey, pendingLocale, pendingStatus string) error {
	policy := translationCompletionPolicy(cc.Collection)
	if policy == "optional" {
		return nil
	}
	if !translationStatusCountsAsLive(pendingStatus) {
		return nil
	}

	config := localizationConfig(cc.Space)
	if !translationCompletionPolicyEnabled(cc.Collection, config) {
		return nil
	}

	localesByStatus := map[string]string{}
	normalizedPendingLocale := normalizeLocale(pendingLocale)
	if normalizedPendingLocale != "" {
		localesByStatus[normalizedPendingLocale] = strings.TrimSpace(strings.ToLower(pendingStatus))
	}

	if strings.TrimSpace(translationKey) != "" {
		query := `
SELECT locale, status
FROM entries
WHERE space_id = $1 AND collection_id = $2 AND translation_key = $3`
		args := []any{cc.Space.ID, cc.Collection.ID, translationKey}
		if strings.TrimSpace(currentEntryID) != "" {
			query += " AND id <> $4"
			args = append(args, currentEntryID)
		}
		rows, err := s.db.QueryContext(ctx, query, args...)
		if err != nil {
			return fmt.Errorf("list translation completion state: %w", err)
		}
		defer rows.Close()

		for rows.Next() {
			var locale string
			var status string
			if err := rows.Scan(&locale, &status); err != nil {
				return fmt.Errorf("scan translation completion state: %w", err)
			}
			normalizedLocale := normalizeLocale(locale)
			if normalizedLocale == "" {
				continue
			}
			if _, overridden := localesByStatus[normalizedLocale]; overridden {
				continue
			}
			localesByStatus[normalizedLocale] = strings.TrimSpace(strings.ToLower(status))
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("iterate translation completion state: %w", err)
		}
	}

	missingLocales := make([]string, 0, len(config.Locales))
	nonLiveLocales := make([]string, 0, len(config.Locales))
	for _, locale := range config.Locales {
		status, ok := localesByStatus[locale.Code]
		if !ok {
			missingLocales = append(missingLocales, locale.Code)
			continue
		}
		if policy == "require_all_locales_live" && !translationStatusCountsAsLive(status) {
			nonLiveLocales = append(nonLiveLocales, locale.Code)
		}
	}

	if len(missingLocales) == 0 && len(nonLiveLocales) == 0 {
		return nil
	}

	return &TranslationCompletionConflictError{
		Policy:         policy,
		MissingLocales: missingLocales,
		NonLiveLocales: nonLiveLocales,
	}
}
