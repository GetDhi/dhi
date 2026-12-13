package assets

import (
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"dhi/internal/config"
)

var ErrNotFound = errors.New("not found")
var ErrConflict = errors.New("conflict")

type Service struct {
	db     *sql.DB
	config config.AssetsConfig
}

type Asset struct {
	ID           string    `json:"id"`
	SpaceID      string    `json:"space_id"`
	Filename     string    `json:"filename"`
	OriginalName string    `json:"original_name"`
	URL          string    `json:"url"`
	ContentType  string    `json:"content_type"`
	SizeBytes    int64     `json:"size_bytes"`
	Width        *int      `json:"width,omitempty"`
	Height       *int      `json:"height,omitempty"`
	AltText      string    `json:"alt_text,omitempty"`
	FolderPath   string    `json:"folder_path,omitempty"`
	CreatedBy    string    `json:"created_by"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type UpdateAssetInput struct {
	OriginalName *string `json:"original_name"`
	AltText      *string `json:"alt_text"`
	FolderPath   *string `json:"folder_path"`
}

func NewService(db *sql.DB, cfg config.AssetsConfig) *Service {
	return &Service{db: db, config: cfg}
}

func (s *Service) Upload(ctx context.Context, userID, spaceSlug string, file io.Reader, originalName, folderPath, requestedName string) (Asset, error) {
	spaceID, err := s.lookupSpace(ctx, userID, spaceSlug)
	if err != nil {
		return Asset{}, err
	}

	folderPath, err = validateAssetFolderPath(folderPath)
	if err != nil {
		return Asset{}, err
	}

	data, err := io.ReadAll(io.LimitReader(file, s.config.MaxUploadSize+1))
	if err != nil {
		return Asset{}, fmt.Errorf("read upload: %w", err)
	}
	if int64(len(data)) > s.config.MaxUploadSize {
		return Asset{}, fmt.Errorf("upload exceeds max size of %d bytes", s.config.MaxUploadSize)
	}
	if len(data) == 0 {
		return Asset{}, errors.New("upload is empty")
	}

	contentType := http.DetectContentType(data)
	if s.config.ImagesOnly {
		switch contentType {
		case "image/png", "image/jpeg", "image/gif", "image/webp":
		default:
			return Asset{}, fmt.Errorf("demo uploads support PNG, JPEG, GIF, and WebP images only")
		}
	}

	assetID, err := randomID("ast")
	if err != nil {
		return Asset{}, err
	}

	displayName := firstNonEmpty(strings.TrimSpace(requestedName), strings.TrimSpace(originalName))
	safeOriginal := sanitizeFilename(displayName)
	if safeOriginal == "" {
		safeOriginal = assetID
	}
	filename := fmt.Sprintf("%s-%s", assetID, safeOriginal)
	storagePath := filepath.Join(spaceSlug, assetID, filename)
	absolutePath := filepath.Join(s.config.LocalDir, storagePath)

	if err := os.MkdirAll(filepath.Dir(absolutePath), 0o755); err != nil {
		return Asset{}, fmt.Errorf("create asset directory: %w", err)
	}
	if err := os.WriteFile(absolutePath, data, 0o644); err != nil {
		return Asset{}, fmt.Errorf("write asset file: %w", err)
	}

	if ext := filepath.Ext(safeOriginal); ext != "" {
		if guess := mime.TypeByExtension(ext); guess != "" && !s.config.ImagesOnly {
			contentType = guess
		}
	}

	var width *int
	var height *int
	if imgConfig, _, err := image.DecodeConfig(bytes.NewReader(data)); err == nil {
		width = ptr(imgConfig.Width)
		height = ptr(imgConfig.Height)
	}

	now := time.Now().UTC()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		_ = os.Remove(absolutePath)
		return Asset{}, err
	}
	defer tx.Rollback()
	if err = lockFolderTree(ctx, tx, spaceID); err != nil {
		_ = os.Remove(absolutePath)
		return Asset{}, err
	}
	if err = requireFolder(ctx, tx, spaceID, folderPath); err != nil {
		_ = os.Remove(absolutePath)
		return Asset{}, err
	}
	_, err = tx.ExecContext(ctx, `
INSERT INTO assets (id, space_id, filename, original_name, storage_path, content_type, size_bytes, width, height, alt_text, folder_path, created_by, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, '', $10, $11, $12, $12);
`, assetID, spaceID, filename, safeOriginal, storagePath, contentType, len(data), width, height, folderPath, userID, now)
	if err != nil {
		_ = os.Remove(absolutePath)
		return Asset{}, fmt.Errorf("insert asset: %w", err)
	}

	if err = tx.Commit(); err != nil {
		_ = os.Remove(absolutePath)
		return Asset{}, err
	}

	return Asset{
		ID:           assetID,
		SpaceID:      spaceID,
		Filename:     filename,
		OriginalName: safeOriginal,
		URL:          s.publicURL(spaceSlug, assetID, filename),
		ContentType:  contentType,
		SizeBytes:    int64(len(data)),
		Width:        width,
		Height:       height,
		FolderPath:   folderPath,
		CreatedBy:    userID,
		CreatedAt:    now,
		UpdatedAt:    now,
	}, nil
}

func (s *Service) List(ctx context.Context, userID, spaceSlug string) ([]Asset, error) {
	spaceID, err := s.lookupSpace(ctx, userID, spaceSlug)
	if err != nil {
		return nil, err
	}

	rows, err := s.db.QueryContext(ctx, `
SELECT id, space_id, filename, original_name, content_type, size_bytes, width, height, alt_text, folder_path, created_by, created_at, updated_at
FROM assets
WHERE space_id = $1
ORDER BY created_at DESC;
`, spaceID)
	if err != nil {
		return nil, fmt.Errorf("list assets: %w", err)
	}
	defer rows.Close()

	var assets []Asset
	for rows.Next() {
		var asset Asset
		if err := rows.Scan(&asset.ID, &asset.SpaceID, &asset.Filename, &asset.OriginalName, &asset.ContentType, &asset.SizeBytes, &asset.Width, &asset.Height, &asset.AltText, &asset.FolderPath, &asset.CreatedBy, &asset.CreatedAt, &asset.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan asset: %w", err)
		}
		asset.URL = s.publicURL(spaceSlug, asset.ID, asset.Filename)
		assets = append(assets, asset)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate assets: %w", err)
	}
	return assets, nil
}

func (s *Service) Get(ctx context.Context, userID, spaceSlug, assetID string) (Asset, error) {
	spaceID, err := s.lookupSpace(ctx, userID, spaceSlug)
	if err != nil {
		return Asset{}, err
	}

	var asset Asset
	err = s.db.QueryRowContext(ctx, `
SELECT id, space_id, filename, original_name, content_type, size_bytes, width, height, alt_text, folder_path, created_by, created_at, updated_at
FROM assets
WHERE id = $1 AND space_id = $2;
`, assetID, spaceID).Scan(&asset.ID, &asset.SpaceID, &asset.Filename, &asset.OriginalName, &asset.ContentType, &asset.SizeBytes, &asset.Width, &asset.Height, &asset.AltText, &asset.FolderPath, &asset.CreatedBy, &asset.CreatedAt, &asset.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Asset{}, ErrNotFound
		}
		return Asset{}, fmt.Errorf("get asset: %w", err)
	}
	asset.URL = s.publicURL(spaceSlug, asset.ID, asset.Filename)
	return asset, nil
}

func (s *Service) Update(ctx context.Context, userID, spaceSlug, assetID string, input UpdateAssetInput) (Asset, error) {
	spaceID, err := s.lookupSpace(ctx, userID, spaceSlug)
	if err != nil {
		return Asset{}, err
	}

	var originalName *string
	if input.OriginalName != nil {
		name := sanitizeFilename(strings.TrimSpace(*input.OriginalName))
		if name == "" {
			return Asset{}, errors.New("asset name is required")
		}
		originalName = &name
	}
	var altText *string
	if input.AltText != nil {
		value := strings.TrimSpace(*input.AltText)
		altText = &value
	}
	var folderPath *string
	if input.FolderPath != nil {
		value, err := validateAssetFolderPath(*input.FolderPath)
		if err != nil {
			return Asset{}, err
		}
		folderPath = &value
	}
	now := time.Now().UTC()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Asset{}, err
	}
	defer tx.Rollback()
	if err = lockFolderTree(ctx, tx, spaceID); err != nil {
		return Asset{}, err
	}
	if folderPath != nil {
		if err = requireFolder(ctx, tx, spaceID, *folderPath); err != nil {
			return Asset{}, err
		}
	}
	result, err := tx.ExecContext(ctx, `
UPDATE assets
SET original_name = COALESCE($3, original_name), alt_text = COALESCE($4, alt_text), folder_path = COALESCE($5, folder_path), updated_at = $6
WHERE id = $1 AND space_id = $2;
`, assetID, spaceID, originalName, altText, folderPath, now)
	if err != nil {
		return Asset{}, fmt.Errorf("update asset: %w", err)
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return Asset{}, ErrNotFound
	}

	if err = tx.Commit(); err != nil {
		return Asset{}, err
	}

	return s.Get(ctx, userID, spaceSlug, assetID)
}

func (s *Service) Delete(ctx context.Context, userID, spaceSlug, assetID string) error {
	spaceID, err := s.lookupSpace(ctx, userID, spaceSlug)
	if err != nil {
		return err
	}

	var (
		filename    string
		storagePath string
	)
	err = s.db.QueryRowContext(ctx, `
SELECT filename, storage_path
FROM assets
WHERE id = $1 AND space_id = $2;
`, assetID, spaceID).Scan(&filename, &storagePath)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return fmt.Errorf("lookup asset for delete: %w", err)
	}

	var referenceCount int
	if err := s.db.QueryRowContext(ctx, `
SELECT COUNT(*)
FROM entries
WHERE space_id = $1
  AND POSITION($2 IN data::text) > 0;
`, spaceID, assetID).Scan(&referenceCount); err != nil {
		return fmt.Errorf("count asset references: %w", err)
	}
	if referenceCount > 0 {
		noun := "entries"
		if referenceCount == 1 {
			noun = "entry"
		}
		return fmt.Errorf("%w: asset is still referenced by %d %s", ErrConflict, referenceCount, noun)
	}

	result, err := s.db.ExecContext(ctx, `
DELETE FROM assets
WHERE id = $1 AND space_id = $2;
`, assetID, spaceID)
	if err != nil {
		return fmt.Errorf("delete asset: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete asset rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}

	absolutePath := filepath.Join(s.config.LocalDir, storagePath)
	if err := os.Remove(absolutePath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("delete asset file %s: %w", filename, err)
	}
	_ = os.Remove(filepath.Dir(absolutePath))

	return nil
}

func (s *Service) ValidateAssetReference(ctx context.Context, spaceID, assetID string) error {
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM assets WHERE id = $1 AND space_id = $2;`, assetID, spaceID).Scan(&count); err != nil {
		return fmt.Errorf("validate asset reference: %w", err)
	}
	if count == 0 {
		return fmt.Errorf("asset %s was not found", assetID)
	}
	return nil
}

func (s *Service) ResolveAssetReference(ctx context.Context, spaceID, assetID string) (Asset, error) {
	var (
		asset     Asset
		spaceSlug string
	)
	err := s.db.QueryRowContext(ctx, `
SELECT a.id, a.space_id, a.filename, a.original_name, a.content_type, a.size_bytes, a.width, a.height, a.created_by, a.created_at, sp.slug
FROM assets a
JOIN spaces sp ON sp.id = a.space_id
WHERE a.id = $1 AND a.space_id = $2;
`, assetID, spaceID).Scan(&asset.ID, &asset.SpaceID, &asset.Filename, &asset.OriginalName, &asset.ContentType, &asset.SizeBytes, &asset.Width, &asset.Height, &asset.CreatedBy, &asset.CreatedAt, &spaceSlug)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Asset{}, ErrNotFound
		}
		return Asset{}, fmt.Errorf("resolve asset reference: %w", err)
	}
	asset.URL = s.publicURL(spaceSlug, asset.ID, asset.Filename)
	return asset, nil
}

// ReferenceURL resolves the short asset references emitted by the admin editor.
// Require membership before resolving an ID without its space and filename.
func (s *Service) ReferenceURL(ctx context.Context, userID, assetID string) (string, error) {
	var spaceSlug, filename string
	err := s.db.QueryRowContext(ctx, `
SELECT sp.slug, a.filename
FROM assets a
JOIN spaces sp ON sp.id = a.space_id
JOIN space_members sm ON sm.space_id = sp.id
WHERE a.id = $1 AND sm.user_id = $2;
`, assetID, userID).Scan(&spaceSlug, &filename)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("resolve editor asset: %w", err)
	}
	return s.publicURL(spaceSlug, assetID, filename), nil
}

func (s *Service) StoragePath(ctx context.Context, spaceSlug, assetID string) (string, string, error) {
	var filename string
	var storagePath string
	err := s.db.QueryRowContext(ctx, `
SELECT filename, storage_path
FROM assets a
JOIN spaces s ON s.id = a.space_id
WHERE s.slug = $1 AND a.id = $2;
`, spaceSlug, assetID).Scan(&filename, &storagePath)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", "", ErrNotFound
		}
		return "", "", fmt.Errorf("lookup asset storage path: %w", err)
	}
	return filename, filepath.Join(s.config.LocalDir, storagePath), nil
}

func (s *Service) publicURL(spaceSlug, assetID, filename string) string {
	return fmt.Sprintf("/uploads/%s/%s/%s", spaceSlug, assetID, filename)
}

func (s *Service) lookupSpace(ctx context.Context, userID, spaceSlug string) (string, error) {
	var spaceID string
	err := s.db.QueryRowContext(ctx, `
SELECT sp.id
FROM spaces sp
JOIN space_members sm ON sm.space_id = sp.id
WHERE sp.slug = $1 AND sm.user_id = $2;
`, spaceSlug, userID).Scan(&spaceID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrNotFound
		}
		return "", fmt.Errorf("lookup space for assets: %w", err)
	}
	return spaceID, nil
}

func sanitizeFilename(name string) string {
	name = filepath.Base(strings.TrimSpace(name))
	name = strings.ReplaceAll(name, " ", "-")
	name = strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z':
			return r
		case r >= 'A' && r <= 'Z':
			return r + ('a' - 'A')
		case r >= '0' && r <= '9':
			return r
		case r == '.', r == '-', r == '_':
			return r
		default:
			return -1
		}
	}, name)
	return strings.Trim(name, ".-")
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func randomID(prefix string) (string, error) {
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate %s id: %w", prefix, err)
	}
	return fmt.Sprintf("%s_%s", prefix, hex.EncodeToString(buf)), nil
}

func ptr[T any](value T) *T {
	return &value
}
