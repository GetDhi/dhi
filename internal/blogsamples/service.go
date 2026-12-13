package blogsamples

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"dhi/internal/assets"
	"dhi/internal/content"
	"dhi/internal/document"
	"dhi/internal/schema"
)

type Result struct {
	Added    int    `json:"added"`
	Existing int    `json:"existing"`
	Posts    int    `json:"posts"`
	Status   string `json:"status"`
}
type Service struct {
	db      *sql.DB
	schema  *schema.Service
	content *content.Service
	assets  *assets.Service
}

func NewService(db *sql.DB, s *schema.Service, c *content.Service, a *assets.Service) *Service {
	return &Service{db: db, schema: s, content: c, assets: a}
}

// Add is resumable: existing sample slugs are never overwritten or republished.
// The advisory transaction serializes imports without holding content row locks.
func (s *Service) Add(ctx context.Context, userID, slug, role, status string) (Result, error) {
	result := Result{Status: status}
	if status != "draft" && status != "published" {
		return result, fmt.Errorf("choose drafts or published samples")
	}
	space, err := s.schema.GetSpace(ctx, userID, slug)
	if err != nil {
		return result, err
	}
	lock, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return result, err
	}
	defer lock.Rollback()
	if _, err = lock.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, space.ID+":blog-samples"); err != nil {
		return result, err
	}
	if err = s.schema.UpgradeBlog(ctx, userID, slug); err != nil {
		return result, err
	}
	examples := Definitions()
	collections := map[string]schema.Collection{}
	for _, kind := range []string{"authors", "topics", "posts", "pages"} {
		name := kind
		if kind == "posts" {
			name = space.Site.Collections.Posts
		}
		if kind == "pages" {
			name = space.Site.Collections.Pages
		}
		collection, err := s.schema.GetCollection(ctx, userID, slug, name)
		if errors.Is(err, schema.ErrNotFound) && kind == "pages" {
			definition, _ := schema.FindBuiltinTemplate("blog")
			for _, template := range definition.Collections {
				if template.Name == "pages" {
					collection, err = s.schema.CreateCollection(ctx, userID, slug, schema.CreateCollectionInput{Name: name, Label: template.Label, Schema: template.Schema})
					break
				}
			}
		}

		if err != nil {
			return result, fmt.Errorf("sample content needs a %s collection: %w", kind, err)
		}
		collections[kind] = collection
	}
	// Check document support and custom required fields before adding any entries.
	for _, example := range examples {
		collection := collections[example.Collection]
		for _, field := range collection.Schema.Fields {
			if field.Required {
				if _, ok := example.Data[field.Name]; !ok {
					return result, fmt.Errorf("%s requires %s; sample content cannot fill this custom field", collection.Label, field.Label)
				}
			}
			if field.Name == "body" && field.Type == "document" {
				if _, _, err := document.NormalizeValue(example.Data["body"], field.AllowedNodes); err != nil {
					return result, fmt.Errorf("enable the required blocks in %s → Body before adding samples: %w", collection.Label, err)
				}
			}
		}
	}
	locale := space.Site.Localization.DefaultLocale
	if locale == "" {
		locale = "en"
	}
	ids := map[string]string{}
	for _, example := range examples {
		collection := collections[example.Collection]
		var existing string
		err := s.db.QueryRowContext(ctx, `SELECT e.id FROM entries e WHERE e.space_id=$1 AND e.collection_id=$2 AND e.slug=$3 AND (NOT $5::boolean OR e.locale=$4) LIMIT 1`, space.ID, collection.ID, example.Slug, locale, collection.Schema.Localized).Scan(&existing)
		if err == nil {
			ids[example.Slug] = existing
			result.Existing++
			continue
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return result, err
		}
		// A fresh JSON copy also makes document attributes easy to replace recursively.
		raw, _ := json.Marshal(example.Data)
		data := map[string]any{}
		_ = json.Unmarshal(raw, &data)
		var replace func(any) (any, error)
		replace = func(value any) (any, error) {
			switch node := value.(type) {
			case map[string]any:
				for k, v := range node {
					if k == "asset_id" {
						if image, ok := v.(string); ok {
							assetID, err := s.image(ctx, userID, space, image)
							if err != nil {
								return nil, err
							}
							node[k] = assetID
							continue
						}
					}
					next, err := replace(v)
					if err != nil {
						return nil, err
					}
					node[k] = next
				}
			case []any:
				for i, v := range node {
					next, err := replace(v)
					if err != nil {
						return nil, err
					}
					node[i] = next
				}
			}
			return value, nil
		}
		if body, ok := data["body"]; ok {
			data["body"], err = replace(body)
			if err != nil {
				return result, err
			}
		}
		if image, ok := data["featured_image"].(string); ok {
			data["featured_image"], err = s.image(ctx, userID, space, image)
			if err != nil {
				return result, err
			}
		}
		for _, field := range []string{"authors", "topics"} {
			if values, ok := data[field].([]any); ok {
				for i, value := range values {
					id, ok := ids[fmt.Sprint(value)]
					if !ok {
						return result, fmt.Errorf("sample relation is missing")
					}
					values[i] = id
				}
			}
		}
		entry, err := s.content.CreateEntry(ctx, userID, slug, collection.Name, content.PutEntryInput{Data: data, Status: status, Locale: locale}, role)
		if err != nil {
			return result, fmt.Errorf("could not add %s: %w. Retry skips existing samples", example.Slug, err)
		}
		ids[example.Slug] = entry.ID
		result.Added++
		if example.Collection == "posts" {
			result.Posts++
		}
	}
	return result, nil
}
func (s *Service) image(ctx context.Context, userID string, space schema.Space, name string) (string, error) {
	svg, ok := Image(name)
	if !ok {
		return "", fmt.Errorf("unknown sample illustration")
	}
	var id string
	err := s.db.QueryRowContext(ctx, `SELECT id FROM assets WHERE space_id=$1 AND original_name=$2 ORDER BY created_at LIMIT 1`, space.ID, "dhi-"+name).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	asset, err := s.assets.Upload(ctx, userID, space.Slug, strings.NewReader(svg), "dhi-"+name, "", "")
	if err != nil {
		return "", err
	}
	return asset.ID, nil
}
