package assets

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
)

type Folder struct {
	ID        string    `json:"id"`
	SpaceID   string    `json:"space_id"`
	Path      string    `json:"path"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type FolderInput struct {
	Name       string `json:"name"`
	ParentPath string `json:"parent_path"`
}

func folderTarget(parent, name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, `/\`) || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return "", errors.New("folder name must be a single name without slashes or control characters")
	}
	if parent != strings.Trim(parent, "/") || strings.Contains(parent, "//") || strings.Contains(parent, `\`) || strings.IndexFunc(parent, unicode.IsControl) >= 0 {
		return "", errors.New("invalid parent folder")
	}
	for _, part := range strings.Split(parent, "/") {
		if part == "." || part == ".." {
			return "", errors.New("invalid parent folder")
		}
	}
	target := name
	if parent != "" {
		target = parent + "/" + name
	}
	if len(target) > 1024 {
		return "", errors.New("folder path is too long")
	}
	return target, nil
}

func lockFolderTree(ctx context.Context, tx *sql.Tx, spaceID string) error {
	_, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('media-folders:' || $1, 0))`, spaceID)
	return err
}
func requireFolder(ctx context.Context, tx *sql.Tx, spaceID, path string) error {
	if path == "" {
		return nil
	}
	var exists bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM media_folders WHERE space_id=$1 AND path=$2)`, spaceID, path).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return ErrNotFound
	}
	return nil
}
func scanFolder(row interface{ Scan(...any) error }) (Folder, error) {
	var f Folder
	err := row.Scan(&f.ID, &f.SpaceID, &f.Path, &f.CreatedAt, &f.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Folder{}, ErrNotFound
	}
	return f, err
}
func (s *Service) ListFolders(ctx context.Context, userID, spaceSlug string) ([]Folder, error) {
	spaceID, err := s.lookupSpace(ctx, userID, spaceSlug)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id,space_id,path,created_at,updated_at FROM media_folders WHERE space_id=$1 ORDER BY path`, spaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Folder{}
	for rows.Next() {
		f, err := scanFolder(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}
func (s *Service) CreateFolder(ctx context.Context, userID, spaceSlug string, input FolderInput) (Folder, error) {
	target, err := folderTarget(input.ParentPath, input.Name)
	if err != nil {
		return Folder{}, err
	}
	spaceID, err := s.lookupSpace(ctx, userID, spaceSlug)
	if err != nil {
		return Folder{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Folder{}, err
	}
	defer tx.Rollback()
	if err = lockFolderTree(ctx, tx, spaceID); err != nil {
		return Folder{}, err
	}
	if err = requireFolder(ctx, tx, spaceID, input.ParentPath); err != nil {
		return Folder{}, err
	}
	id, err := randomID("fld")
	if err != nil {
		return Folder{}, err
	}
	f, err := scanFolder(tx.QueryRowContext(ctx, `INSERT INTO media_folders (id,space_id,path) VALUES($1,$2,$3) ON CONFLICT(space_id,path) DO NOTHING RETURNING id,space_id,path,created_at,updated_at`, id, spaceID, target))
	if errors.Is(err, ErrNotFound) {
		return Folder{}, fmt.Errorf("%w: a folder with this name already exists", ErrConflict)
	}
	if err != nil {
		return Folder{}, err
	}
	return f, tx.Commit()
}
func (s *Service) UpdateFolder(ctx context.Context, userID, spaceSlug, id string, input FolderInput) (Folder, error) {
	target, err := folderTarget(input.ParentPath, input.Name)
	if err != nil {
		return Folder{}, err
	}
	spaceID, err := s.lookupSpace(ctx, userID, spaceSlug)
	if err != nil {
		return Folder{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Folder{}, err
	}
	defer tx.Rollback()
	if err = lockFolderTree(ctx, tx, spaceID); err != nil {
		return Folder{}, err
	}
	old, err := scanFolder(tx.QueryRowContext(ctx, `SELECT id,space_id,path,created_at,updated_at FROM media_folders WHERE id=$1 AND space_id=$2 FOR UPDATE`, id, spaceID))
	if err != nil {
		return Folder{}, err
	}
	if input.ParentPath == old.Path || strings.HasPrefix(input.ParentPath, old.Path+"/") {
		return Folder{}, errors.New("a folder cannot be moved into itself or a child folder")
	}
	if err = requireFolder(ctx, tx, spaceID, input.ParentPath); err != nil {
		return Folder{}, err
	}
	if target != old.Path {
		var exists bool
		if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM media_folders WHERE space_id=$1 AND path=$2)`, spaceID, target).Scan(&exists); err != nil {
			return Folder{}, err
		}
		if exists {
			return Folder{}, fmt.Errorf("%w: a folder with this name already exists", ErrConflict)
		}
		_, err = tx.ExecContext(ctx, `UPDATE media_folders SET path=$3 || substr(path,length($2)+1),updated_at=NOW() WHERE space_id=$1 AND (path=$2 OR starts_with(path,$2 || '/'))`, spaceID, old.Path, target)
		if err != nil {
			return Folder{}, err
		}
		_, err = tx.ExecContext(ctx, `UPDATE assets SET folder_path=$3 || substr(folder_path,length($2)+1),updated_at=NOW() WHERE space_id=$1 AND (folder_path=$2 OR starts_with(folder_path,$2 || '/'))`, spaceID, old.Path, target)
		if err != nil {
			return Folder{}, err
		}
	}
	f, err := scanFolder(tx.QueryRowContext(ctx, `SELECT id,space_id,path,created_at,updated_at FROM media_folders WHERE id=$1 AND space_id=$2`, id, spaceID))
	if err != nil {
		return Folder{}, err
	}
	return f, tx.Commit()
}
func (s *Service) DeleteFolder(ctx context.Context, userID, spaceSlug, id string) error {
	spaceID, err := s.lookupSpace(ctx, userID, spaceSlug)
	if err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = lockFolderTree(ctx, tx, spaceID); err != nil {
		return err
	}
	f, err := scanFolder(tx.QueryRowContext(ctx, `SELECT id,space_id,path,created_at,updated_at FROM media_folders WHERE id=$1 AND space_id=$2 FOR UPDATE`, id, spaceID))
	if err != nil {
		return err
	}
	var nonempty bool
	err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM assets WHERE space_id=$1 AND (folder_path=$2 OR starts_with(folder_path,$2 || '/'))) OR EXISTS(SELECT 1 FROM media_folders WHERE space_id=$1 AND starts_with(path,$2 || '/'))`, spaceID, f.Path).Scan(&nonempty)
	if err != nil {
		return err
	}
	if nonempty {
		return fmt.Errorf("%w: move or delete the folder's contents first", ErrConflict)
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM media_folders WHERE id=$1 AND space_id=$2`, id, spaceID); err != nil {
		return err
	}
	return tx.Commit()
}
func (s *Service) MoveAssets(ctx context.Context, userID, spaceSlug string, ids []string, target string) error {
	if len(ids) == 0 || len(ids) > 500 {
		return errors.New("select between 1 and 500 files")
	}
	spaceID, err := s.lookupSpace(ctx, userID, spaceSlug)
	if err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = lockFolderTree(ctx, tx, spaceID); err != nil {
		return err
	}
	if err = requireFolder(ctx, tx, spaceID, target); err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		result, err := tx.ExecContext(ctx, `UPDATE assets SET folder_path=$3,updated_at=NOW() WHERE id=$1 AND space_id=$2`, id, spaceID, target)
		if err != nil {
			return err
		}
		n, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if n != 1 {
			return ErrNotFound
		}
	}
	return tx.Commit()
}

func validateAssetFolderPath(value string) (string, error) {
	if value == "" {
		return "", nil
	}
	parts := strings.Split(value, "/")
	parent := ""
	for _, part := range parts {
		path, err := folderTarget(parent, part)
		if err != nil {
			return "", err
		}
		parent = path
	}
	return parent, nil
}
