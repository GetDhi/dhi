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
	CreatedBy    string    `json:"created_by"`
	CreatedAt    time.Time `json:"created_at"`
}

func NewService(db *sql.DB, cfg config.AssetsConfig) *Service {
	return &Service{db: db, config: cfg}
}

func (s *Service) Upload(ctx context.Context, userID, spaceSlug string, file io.Reader, originalName string) (Asset, error) {
	spaceID, err := s.lookupSpace(ctx, userID, spaceSlug)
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

	assetID, err := randomID("ast")
	if err != nil {
		return Asset{}, err
	}

	safeOriginal := sanitizeFilename(originalName)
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

	contentType := http.DetectContentType(data)
	if ext := filepath.Ext(safeOriginal); ext != "" {
		if guess := mime.TypeByExtension(ext); guess != "" {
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
	_, err = s.db.ExecContext(ctx, `
INSERT INTO assets (id, space_id, filename, original_name, storage_path, content_type, size_bytes, width, height, created_by, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11);
`, assetID, spaceID, filename, safeOriginal, storagePath, contentType, len(data), width, height, userID, now)
	if err != nil {
		return Asset{}, fmt.Errorf("insert asset: %w", err)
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
		CreatedBy:    userID,
		CreatedAt:    now,
	}, nil
}

func (s *Service) List(ctx context.Context, userID, spaceSlug string) ([]Asset, error) {
	spaceID, err := s.lookupSpace(ctx, userID, spaceSlug)
	if err != nil {
		return nil, err
	}

	rows, err := s.db.QueryContext(ctx, `
SELECT id, space_id, filename, original_name, content_type, size_bytes, width, height, created_by, created_at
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
		if err := rows.Scan(&asset.ID, &asset.SpaceID, &asset.Filename, &asset.OriginalName, &asset.ContentType, &asset.SizeBytes, &asset.Width, &asset.Height, &asset.CreatedBy, &asset.CreatedAt); err != nil {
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
SELECT id, space_id, filename, original_name, content_type, size_bytes, width, height, created_by, created_at
FROM assets
WHERE id = $1 AND space_id = $2;
`, assetID, spaceID).Scan(&asset.ID, &asset.SpaceID, &asset.Filename, &asset.OriginalName, &asset.ContentType, &asset.SizeBytes, &asset.Width, &asset.Height, &asset.CreatedBy, &asset.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Asset{}, ErrNotFound
		}
		return Asset{}, fmt.Errorf("get asset: %w", err)
	}
	asset.URL = s.publicURL(spaceSlug, asset.ID, asset.Filename)
	return asset, nil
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
