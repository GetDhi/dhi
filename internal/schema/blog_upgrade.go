package schema

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

// UpgradeBlog adds optional publishing fields in one transaction. It never
// changes existing field definitions, entries, or publication routes.
func (s *Service) UpgradeBlog(ctx context.Context, userID, slug string) error {
	space, err := s.GetSpace(ctx, userID, slug)
	if err != nil {
		return err
	}
	available, err := s.availableExtensions(ctx, slug)
	if err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Serialize upgrades for this publication; existing collections are locked below.
	if _, err = tx.ExecContext(ctx, `SELECT id FROM spaces WHERE id=$1 FOR UPDATE`, space.ID); err != nil {
		return err
	}
	def, _ := FindBuiltinTemplate("blog")
	for _, collection := range def.Collections {
		if collection.Name == "pages" {
			continue
		}
		if collection.Name == "posts" && space.Site.Collections.Posts != "" {
			collection.Name = space.Site.Collections.Posts
		}
		var id, label string
		var raw []byte
		err = tx.QueryRowContext(ctx, `SELECT id,label,schema FROM collections WHERE space_id=$1 AND name=$2 FOR UPDATE`, space.ID, collection.Name).Scan(&id, &label, &raw)
		if err != nil && err != sql.ErrNoRows {
			return err
		}
		if err == sql.ErrNoRows {
			validated, err := ValidateCollectionInputWithExtensions(CreateCollectionInput{Name: collection.Name, Label: collection.Label, Schema: collection.Schema}, available)
			if err != nil {
				return err
			}
			id, err = randomID("col")
			if err != nil {
				return err
			}
			schemaJSON, _ := json.Marshal(validated.Schema)
			settingsJSON, _ := json.Marshal(validated.Settings)
			_, err = tx.ExecContext(ctx, `INSERT INTO collections(id,space_id,name,label,schema,settings,created_by,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$8)`, id, space.ID, collection.Name, collection.Label, schemaJSON, settingsJSON, userID, time.Now().UTC())
			if err != nil {
				return err
			}
			continue
		}
		var existing CollectionSchema
		if err = json.Unmarshal(raw, &existing); err != nil {
			return err
		}
		present := map[string]FieldDefinition{}
		for _, field := range existing.Fields {
			present[field.Name] = field
		}
		for _, field := range collection.Schema.Fields {
			if current, ok := present[field.Name]; ok {
				if (current.Type != field.Type && !(collection.Name == "authors" && field.Name == "bio" && current.Type == "text")) || (field.Type == "relation" && (current.Target != field.Target || current.Cardinality != field.Cardinality)) {
					return fmt.Errorf("%w: %s.%s uses a different field definition; update it before upgrading", ErrConflict, collection.Name, field.Name)
				}
				continue
			}
			field.Required = false
			existing.Fields = append(existing.Fields, field)
		}
		validated, err := ValidateCollectionSchemaWithExtensions(existing, available)
		if err != nil {
			return err
		}
		schemaJSON, _ := json.Marshal(validated)
		if _, err = tx.ExecContext(ctx, `UPDATE collections SET schema=$2,updated_at=$3 WHERE id=$1`, id, schemaJSON, time.Now().UTC()); err != nil {
			return err
		}
	}
	return tx.Commit()
}
