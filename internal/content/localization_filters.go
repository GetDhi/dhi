package content

import (
	"fmt"
	"strings"

	"dhi/internal/schema"
)

func translationQueueEnabled(config schema.LocalizationConfig) bool {
	return config.Enabled && len(config.Locales) > 1
}

func applyTranslationCompletionPolicyFilter(collection schema.Collection, config schema.LocalizationConfig, conditions *[]string, args *[]any) {
	if !translationCompletionPolicyEnabled(collection, config) {
		return
	}

	existsConditions := make([]string, 0, len(config.Locales))
	liveConditions := make([]string, 0, len(config.Locales))
	for _, locale := range config.Locales {
		*args = append(*args, locale.Code)
		placeholder := fmt.Sprintf("$%d", len(*args))
		existsConditions = append(existsConditions, fmt.Sprintf(`EXISTS (
SELECT 1 FROM entries tr
WHERE tr.space_id = entries.space_id
  AND tr.collection_id = entries.collection_id
  AND tr.translation_key = entries.translation_key
  AND tr.locale = %s
)`, placeholder))
		liveConditions = append(liveConditions, fmt.Sprintf(`EXISTS (
SELECT 1 FROM entries tr
WHERE tr.space_id = entries.space_id
  AND tr.collection_id = entries.collection_id
  AND tr.translation_key = entries.translation_key
  AND tr.locale = %s
  AND tr.status IN ('published', 'scheduled')
)`, placeholder))
	}

	*conditions = append(*conditions, fmt.Sprintf("(%s)", strings.Join(existsConditions, " AND ")))
	if translationCompletionPolicy(collection) == "require_all_locales_live" {
		*conditions = append(*conditions, fmt.Sprintf("(%s)", strings.Join(liveConditions, " AND ")))
	}
}

func applyTranslationQueueFilter(config schema.LocalizationConfig, queue string, conditions *[]string, args *[]any) {
	if !translationQueueEnabled(config) {
		return
	}

	existsConditions := make([]string, 0, len(config.Locales))
	missingConditions := make([]string, 0, len(config.Locales))
	for _, locale := range config.Locales {
		*args = append(*args, locale.Code)
		placeholder := fmt.Sprintf("$%d", len(*args))
		existsConditions = append(existsConditions, fmt.Sprintf(`EXISTS (
SELECT 1 FROM entries tr
WHERE tr.space_id = entries.space_id
  AND tr.collection_id = entries.collection_id
  AND tr.translation_key = entries.translation_key
  AND tr.locale = %s
)`, placeholder))
		missingConditions = append(missingConditions, fmt.Sprintf(`NOT EXISTS (
SELECT 1 FROM entries tr
WHERE tr.space_id = entries.space_id
  AND tr.collection_id = entries.collection_id
  AND tr.translation_key = entries.translation_key
  AND tr.locale = %s
)`, placeholder))
	}

	switch queue {
	case "missing_locales":
		*conditions = append(*conditions, fmt.Sprintf("(%s)", strings.Join(missingConditions, " OR ")))
	case "unpublished_translations":
		*conditions = append(*conditions, `EXISTS (
SELECT 1 FROM entries tr
WHERE tr.space_id = entries.space_id
  AND tr.collection_id = entries.collection_id
  AND tr.translation_key = entries.translation_key
  AND tr.status <> 'published'
)`)
	case "fully_translated":
		*conditions = append(*conditions, fmt.Sprintf("(%s)", strings.Join(existsConditions, " AND ")))
		*conditions = append(*conditions, `NOT EXISTS (
SELECT 1 FROM entries tr
WHERE tr.space_id = entries.space_id
  AND tr.collection_id = entries.collection_id
  AND tr.translation_key = entries.translation_key
  AND tr.status <> 'published'
)`)
	}
}
