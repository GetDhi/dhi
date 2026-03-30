package schema

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

var ErrNotFound = errors.New("not found")
var ErrForbidden = errors.New("forbidden")

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

func (s *Service) CreateSpace(ctx context.Context, userID string, input CreateSpaceInput) (Space, error) {
	if userID == "" {
		return Space{}, ErrForbidden
	}

	validated, err := ValidateSpaceInput(input)
	if err != nil {
		return Space{}, err
	}

	spaceID, err := randomID("spc")
	if err != nil {
		return Space{}, err
	}
	now := time.Now().UTC()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Space{}, fmt.Errorf("begin create space transaction: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
INSERT INTO spaces (id, name, slug, description, created_by, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $6);
`, spaceID, validated.Name, validated.Slug, validated.Description, userID, now)
	if err != nil {
		return Space{}, fmt.Errorf("insert space: %w", err)
	}

	_, err = tx.ExecContext(ctx, `
INSERT INTO space_members (user_id, space_id, role, joined_at)
VALUES ($1, $2, 'owner', $3);
`, userID, spaceID, now)
	if err != nil {
		return Space{}, fmt.Errorf("insert space membership: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return Space{}, fmt.Errorf("commit create space transaction: %w", err)
	}

	return Space{
		ID:          spaceID,
		Name:        validated.Name,
		Slug:        validated.Slug,
		Description: validated.Description,
		Role:        "owner",
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

func (s *Service) ListSpaces(ctx context.Context, userID string) ([]Space, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT sp.id, sp.name, sp.slug, sp.description, sm.role, sp.created_at, sp.updated_at
FROM spaces sp
JOIN space_members sm ON sm.space_id = sp.id
WHERE sm.user_id = $1
ORDER BY sp.created_at ASC;
`, userID)
	if err != nil {
		return nil, fmt.Errorf("list spaces: %w", err)
	}
	defer rows.Close()

	var spaces []Space
	for rows.Next() {
		var space Space
		if err := rows.Scan(
			&space.ID,
			&space.Name,
			&space.Slug,
			&space.Description,
			&space.Role,
			&space.CreatedAt,
			&space.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan space: %w", err)
		}
		spaces = append(spaces, space)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate spaces: %w", err)
	}

	return spaces, nil
}

func (s *Service) GetSpace(ctx context.Context, userID, slug string) (Space, error) {
	var space Space
	err := s.db.QueryRowContext(ctx, `
SELECT sp.id, sp.name, sp.slug, sp.description, sm.role, sp.created_at, sp.updated_at
FROM spaces sp
JOIN space_members sm ON sm.space_id = sp.id
WHERE sp.slug = $1 AND sm.user_id = $2;
`, slug, userID).Scan(
		&space.ID,
		&space.Name,
		&space.Slug,
		&space.Description,
		&space.Role,
		&space.CreatedAt,
		&space.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Space{}, ErrNotFound
		}
		return Space{}, fmt.Errorf("get space: %w", err)
	}
	return space, nil
}

func (s *Service) CreateCollection(ctx context.Context, userID, spaceSlug string, input CreateCollectionInput) (Collection, error) {
	space, err := s.GetSpace(ctx, userID, spaceSlug)
	if err != nil {
		return Collection{}, err
	}

	validated, err := ValidateCollectionInput(input)
	if err != nil {
		return Collection{}, err
	}

	collectionID, err := randomID("col")
	if err != nil {
		return Collection{}, err
	}
	now := time.Now().UTC()
	schemaJSON, err := json.Marshal(validated.Schema)
	if err != nil {
		return Collection{}, fmt.Errorf("marshal collection schema: %w", err)
	}

	_, err = s.db.ExecContext(ctx, `
INSERT INTO collections (id, space_id, name, label, schema, created_by, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $7);
`, collectionID, space.ID, validated.Name, validated.Label, schemaJSON, userID, now)
	if err != nil {
		return Collection{}, fmt.Errorf("insert collection: %w", err)
	}

	return Collection{
		ID:        collectionID,
		SpaceID:   space.ID,
		Name:      validated.Name,
		Label:     validated.Label,
		Schema:    validated.Schema,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

func (s *Service) ListCollections(ctx context.Context, userID, spaceSlug string) ([]Collection, error) {
	space, err := s.GetSpace(ctx, userID, spaceSlug)
	if err != nil {
		return nil, err
	}

	rows, err := s.db.QueryContext(ctx, `
SELECT id, space_id, name, label, schema, created_at, updated_at
FROM collections
WHERE space_id = $1
ORDER BY created_at ASC;
`, space.ID)
	if err != nil {
		return nil, fmt.Errorf("list collections: %w", err)
	}
	defer rows.Close()

	var collections []Collection
	for rows.Next() {
		collection, err := scanCollection(rows)
		if err != nil {
			return nil, err
		}
		collections = append(collections, collection)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate collections: %w", err)
	}

	return collections, nil
}

func (s *Service) GetCollection(ctx context.Context, userID, spaceSlug, collectionName string) (Collection, error) {
	space, err := s.GetSpace(ctx, userID, spaceSlug)
	if err != nil {
		return Collection{}, err
	}

	row := s.db.QueryRowContext(ctx, `
SELECT id, space_id, name, label, schema, created_at, updated_at
FROM collections
WHERE space_id = $1 AND name = $2;
`, space.ID, collectionName)

	collection, err := scanCollection(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Collection{}, ErrNotFound
		}
		return Collection{}, err
	}
	return collection, nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanCollection(row scanner) (Collection, error) {
	var collection Collection
	var schemaJSON []byte
	err := row.Scan(
		&collection.ID,
		&collection.SpaceID,
		&collection.Name,
		&collection.Label,
		&schemaJSON,
		&collection.CreatedAt,
		&collection.UpdatedAt,
	)
	if err != nil {
		return Collection{}, err
	}

	if err := json.Unmarshal(schemaJSON, &collection.Schema); err != nil {
		return Collection{}, fmt.Errorf("decode collection schema: %w", err)
	}

	return collection, nil
}

func randomID(prefix string) (string, error) {
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate %s id: %w", prefix, err)
	}
	return fmt.Sprintf("%s_%s", prefix, hex.EncodeToString(buf)), nil
}
