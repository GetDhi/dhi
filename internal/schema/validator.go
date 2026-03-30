package schema

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

var (
	spaceSlugPattern      = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	identifierPattern     = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	supportedFieldTypes   = map[string]struct{}{"text": {}, "number": {}, "date": {}, "boolean": {}, "json": {}, "relation": {}, "asset": {}, "blocks": {}}
	supportedBlockTypes   = map[string]struct{}{"paragraph": {}, "heading": {}, "image": {}, "quote": {}, "code": {}}
	errUnsupportedField   = errors.New("unsupported field type")
	errInvalidIdentifier  = errors.New("invalid identifier")
	errDuplicateFieldName = errors.New("duplicate field name")
)

func ValidateSpaceInput(input CreateSpaceInput) (CreateSpaceInput, error) {
	name := strings.TrimSpace(input.Name)
	slug := normalizeSpaceSlug(input.Slug)
	if slug == "" {
		slug = normalizeSpaceSlug(name)
	}

	if name == "" {
		return CreateSpaceInput{}, errors.New("space name is required")
	}
	if !spaceSlugPattern.MatchString(slug) {
		return CreateSpaceInput{}, errors.New("space slug must contain lowercase letters, numbers, and hyphens only")
	}

	return CreateSpaceInput{
		Name:        name,
		Slug:        slug,
		Description: strings.TrimSpace(input.Description),
	}, nil
}

func ValidateCollectionInput(input CreateCollectionInput) (CreateCollectionInput, error) {
	name := normalizeIdentifier(input.Name)
	label := strings.TrimSpace(input.Label)
	if name == "" {
		return CreateCollectionInput{}, errors.New("collection name is required")
	}
	if !identifierPattern.MatchString(name) {
		return CreateCollectionInput{}, fmt.Errorf("%w: collection name must start with a letter and contain only lowercase letters, numbers, and underscores", errInvalidIdentifier)
	}
	if label == "" {
		return CreateCollectionInput{}, errors.New("collection label is required")
	}

	schema, err := ValidateCollectionSchema(input.Schema)
	if err != nil {
		return CreateCollectionInput{}, err
	}

	return CreateCollectionInput{
		Name:   name,
		Label:  label,
		Schema: schema,
	}, nil
}

func ValidateCollectionSchema(input CollectionSchema) (CollectionSchema, error) {
	if len(input.Fields) == 0 {
		return CollectionSchema{}, errors.New("at least one field is required")
	}

	seen := make(map[string]struct{}, len(input.Fields))
	fields := make([]FieldDefinition, 0, len(input.Fields))
	for _, field := range input.Fields {
		next, err := ValidateFieldDefinition(field)
		if err != nil {
			return CollectionSchema{}, err
		}
		if _, exists := seen[next.Name]; exists {
			return CollectionSchema{}, fmt.Errorf("%w: %s", errDuplicateFieldName, next.Name)
		}
		seen[next.Name] = struct{}{}
		fields = append(fields, next)
	}

	return CollectionSchema{Fields: fields}, nil
}

func ValidateFieldDefinition(input FieldDefinition) (FieldDefinition, error) {
	name := normalizeIdentifier(input.Name)
	label := strings.TrimSpace(input.Label)
	fieldType := strings.TrimSpace(strings.ToLower(input.Type))

	if name == "" {
		return FieldDefinition{}, errors.New("field name is required")
	}
	if !identifierPattern.MatchString(name) {
		return FieldDefinition{}, fmt.Errorf("%w: field names must start with a letter and contain only lowercase letters, numbers, and underscores", errInvalidIdentifier)
	}
	if label == "" {
		label = humanizeIdentifier(name)
	}
	if _, ok := supportedFieldTypes[fieldType]; !ok {
		return FieldDefinition{}, fmt.Errorf("%w: %s", errUnsupportedField, fieldType)
	}
	target := normalizeIdentifier(input.Target)
	if fieldType == "relation" {
		if target == "" {
			return FieldDefinition{}, errors.New("relation fields require a target collection")
		}
		if !identifierPattern.MatchString(target) {
			return FieldDefinition{}, fmt.Errorf("%w: relation targets must contain only lowercase letters, numbers, and underscores", errInvalidIdentifier)
		}
	}

	allowedBlocks := make([]string, 0, len(input.AllowedBlocks))
	if fieldType == "blocks" {
		seen := map[string]struct{}{}
		for _, raw := range input.AllowedBlocks {
			blockType := strings.TrimSpace(strings.ToLower(raw))
			if blockType == "" {
				continue
			}
			if _, ok := supportedBlockTypes[blockType]; !ok {
				return FieldDefinition{}, fmt.Errorf("%w: unsupported block type %s", errUnsupportedField, blockType)
			}
			if _, exists := seen[blockType]; exists {
				continue
			}
			seen[blockType] = struct{}{}
			allowedBlocks = append(allowedBlocks, blockType)
		}
	}

	return FieldDefinition{
		Name:          name,
		Label:         label,
		Type:          fieldType,
		Required:      input.Required,
		Target:        target,
		AllowedBlocks: allowedBlocks,
	}, nil
}

func normalizeSpaceSlug(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.ReplaceAll(value, "_", "-")
	value = strings.Join(strings.Fields(value), "-")
	for strings.Contains(value, "--") {
		value = strings.ReplaceAll(value, "--", "-")
	}
	return strings.Trim(value, "-")
}

func normalizeIdentifier(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.ReplaceAll(value, "-", "_")
	value = strings.Join(strings.Fields(value), "_")
	for strings.Contains(value, "__") {
		value = strings.ReplaceAll(value, "__", "_")
	}
	return strings.Trim(value, "_")
}

func humanizeIdentifier(value string) string {
	parts := strings.Split(value, "_")
	for i, part := range parts {
		if part == "" {
			continue
		}
		parts[i] = strings.ToUpper(part[:1]) + part[1:]
	}
	return strings.Join(parts, " ")
}
