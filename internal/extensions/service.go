package extensions

import (
	"context"
	"database/sql"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"dhi/internal/automation"
	"dhi/internal/blocks"
	"dhi/internal/document"
	"dhi/internal/extensionspec"
	"dhi/internal/extensionsupport"
	"dhi/internal/schema"
)

//go:embed bundled/*.json
var bundledManifests embed.FS

var (
	ErrNotFound  = errors.New("not found")
	ErrInvalid   = errors.New("invalid extension")
	ErrInUse     = errors.New("extension is in use")
	ErrInstalled = errors.New("extension already installed")
)

type LifecycleEvent struct {
	Type         string         `json:"type"`
	SpaceID      string         `json:"space_id"`
	ExtensionKey string         `json:"extension_key"`
	OccurredAt   time.Time      `json:"occurred_at"`
	Settings     map[string]any `json:"settings,omitempty"`
}

type Installed struct {
	Key              string                       `json:"key"`
	Name             string                       `json:"name"`
	Description      string                       `json:"description"`
	Author           string                       `json:"author"`
	Version          string                       `json:"version"`
	Website          string                       `json:"website,omitempty"`
	Category         string                       `json:"category,omitempty"`
	Icon             string                       `json:"icon,omitempty"`
	Tags             []string                     `json:"tags,omitempty"`
	LifecycleHooks   []string                     `json:"lifecycle_hooks,omitempty"`
	SettingsFields   []extensionspec.SettingField `json:"settings_fields,omitempty"`
	Settings         map[string]any               `json:"settings,omitempty"`
	FieldTypes       []extensionspec.FieldType    `json:"field_types,omitempty"`
	BlockTypes       []extensionspec.BlockType    `json:"block_types,omitempty"`
	ActionTypes      []extensionspec.ActionType   `json:"action_types,omitempty"`
	Installed        bool                         `json:"installed"`
	Enabled          bool                         `json:"enabled"`
	InstalledVersion string                       `json:"installed_version,omitempty"`
	InstalledAt      *time.Time                   `json:"installed_at,omitempty"`
	UpdatedAt        *time.Time                   `json:"updated_at,omitempty"`
}

type UpdateInput struct {
	Enabled  bool           `json:"enabled"`
	Settings map[string]any `json:"settings"`
}

type Service struct {
	db        *sql.DB
	localDir  string
	mu        sync.RWMutex
	manifests map[string]extensionspec.Manifest
	listeners []func(LifecycleEvent)
}

type enabledContributions struct {
	FieldTypes  []extensionspec.FieldType
	BlockTypes  []extensionspec.BlockType
	ActionTypes []extensionspec.ActionType
}

func NewService(db *sql.DB, localDir string) (*Service, error) {
	svc := &Service{
		db:        db,
		localDir:  strings.TrimSpace(localDir),
		manifests: map[string]extensionspec.Manifest{},
	}
	if err := svc.reload(); err != nil {
		return nil, err
	}
	return svc, nil
}

func (s *Service) SubscribeLifecycle(listener func(LifecycleEvent)) {
	if listener == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.listeners = append(s.listeners, listener)
}

func (s *Service) List(ctx context.Context, spaceSlug string) ([]Installed, error) {
	spaceID, err := s.lookupSpaceID(ctx, spaceSlug)
	if err != nil {
		return nil, err
	}
	installed, err := s.loadInstalledBySpace(ctx, spaceID)
	if err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]Installed, 0, len(s.manifests))
	for _, manifest := range s.manifests {
		item := Installed{
			Key:            manifest.Key,
			Name:           manifest.Name,
			Description:    manifest.Description,
			Author:         manifest.Author,
			Version:        manifest.Version,
			Website:        manifest.Website,
			Category:       manifest.Category,
			Icon:           manifest.Icon,
			Tags:           append([]string(nil), manifest.Tags...),
			LifecycleHooks: append([]string(nil), manifest.LifecycleHooks...),
			SettingsFields: cloneSettingsFields(manifest.SettingsFields),
			Settings:       cloneMap(manifest.DefaultSettings),
			FieldTypes:     append([]extensionspec.FieldType(nil), manifest.FieldTypes...),
			BlockTypes:     cloneBlockTypes(manifest.BlockTypes),
			ActionTypes:    append([]extensionspec.ActionType(nil), manifest.ActionTypes...),
		}
		if state, ok := installed[manifest.Key]; ok {
			item.Installed = true
			item.Enabled = state.Enabled
			item.InstalledVersion = state.InstalledVersion
			item.InstalledAt = state.InstalledAt
			item.UpdatedAt = state.UpdatedAt
			item.Settings = cloneMap(state.Settings)
		}
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Installed != items[j].Installed {
			return items[i].Installed && !items[j].Installed
		}
		return items[i].Name < items[j].Name
	})
	return items, nil
}

func (s *Service) Install(ctx context.Context, spaceSlug, extensionKey string) (Installed, error) {
	spaceID, err := s.lookupSpaceID(ctx, spaceSlug)
	if err != nil {
		return Installed{}, err
	}
	manifest, ok := s.Manifest(extensionKey)
	if !ok {
		return Installed{}, ErrNotFound
	}
	settings, err := extensionspec.ValidateFields(nil, manifest.SettingsFields, manifest.DefaultSettings)
	if err != nil {
		return Installed{}, err
	}
	payload, _ := json.Marshal(settings)
	now := time.Now().UTC()
	_, err = s.db.ExecContext(ctx, `
INSERT INTO space_extensions (space_id, extension_key, enabled, installed_version, settings, installed_at, updated_at)
VALUES ($1, $2, TRUE, $3, $4, $5, $5);
`, spaceID, manifest.Key, manifest.Version, payload, now)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate") {
			return Installed{}, ErrInstalled
		}
		return Installed{}, fmt.Errorf("install extension: %w", err)
	}
	s.emit(LifecycleEvent{
		Type:         "installed",
		SpaceID:      spaceID,
		ExtensionKey: manifest.Key,
		OccurredAt:   now,
		Settings:     settings,
	})
	return s.Get(ctx, spaceSlug, manifest.Key)
}

func (s *Service) Update(ctx context.Context, spaceSlug, extensionKey string, input UpdateInput) (Installed, error) {
	spaceID, err := s.lookupSpaceID(ctx, spaceSlug)
	if err != nil {
		return Installed{}, err
	}
	manifest, ok := s.Manifest(extensionKey)
	if !ok {
		return Installed{}, ErrNotFound
	}
	if !input.Enabled {
		if err := s.ensureNotInUse(ctx, spaceID, manifest); err != nil {
			return Installed{}, err
		}
	}
	settings, err := extensionspec.ValidateFields(input.Settings, manifest.SettingsFields, manifest.DefaultSettings)
	if err != nil {
		return Installed{}, err
	}
	payload, _ := json.Marshal(settings)
	now := time.Now().UTC()
	res, err := s.db.ExecContext(ctx, `
UPDATE space_extensions
SET enabled = $3,
    settings = $4,
    installed_version = $5,
    updated_at = $6
WHERE space_id = $1 AND extension_key = $2;
`, spaceID, manifest.Key, input.Enabled, payload, manifest.Version, now)
	if err != nil {
		return Installed{}, fmt.Errorf("update extension: %w", err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return Installed{}, ErrNotFound
	}
	s.emit(LifecycleEvent{
		Type:         "updated",
		SpaceID:      spaceID,
		ExtensionKey: manifest.Key,
		OccurredAt:   now,
		Settings:     settings,
	})
	return s.Get(ctx, spaceSlug, manifest.Key)
}

func (s *Service) Uninstall(ctx context.Context, spaceSlug, extensionKey string) error {
	spaceID, err := s.lookupSpaceID(ctx, spaceSlug)
	if err != nil {
		return err
	}
	manifest, ok := s.Manifest(extensionKey)
	if !ok {
		return ErrNotFound
	}
	if err := s.ensureNotInUse(ctx, spaceID, manifest); err != nil {
		return err
	}
	res, err := s.db.ExecContext(ctx, `
DELETE FROM space_extensions
WHERE space_id = $1 AND extension_key = $2;
`, spaceID, extensionKey)
	if err != nil {
		return fmt.Errorf("uninstall extension: %w", err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return ErrNotFound
	}
	s.emit(LifecycleEvent{
		Type:         "uninstalled",
		SpaceID:      spaceID,
		ExtensionKey: extensionKey,
		OccurredAt:   time.Now().UTC(),
	})
	return nil
}

func (s *Service) Get(ctx context.Context, spaceSlug, extensionKey string) (Installed, error) {
	items, err := s.List(ctx, spaceSlug)
	if err != nil {
		return Installed{}, err
	}
	for _, item := range items {
		if item.Key == extensionKey {
			return item, nil
		}
	}
	return Installed{}, ErrNotFound
}

func (s *Service) EnabledFieldTypes(ctx context.Context, spaceSlug string) ([]extensionspec.FieldType, error) {
	contributions, err := s.enabledForSpace(ctx, spaceSlug)
	if err != nil {
		return nil, err
	}
	return contributions.FieldTypes, nil
}

func (s *Service) EnabledBlockTypes(ctx context.Context, spaceSlug string) ([]extensionspec.BlockType, error) {
	contributions, err := s.enabledForSpace(ctx, spaceSlug)
	if err != nil {
		return nil, err
	}
	return contributions.BlockTypes, nil
}

func (s *Service) EnabledActionTypes(ctx context.Context, spaceSlug string) ([]extensionspec.ActionType, error) {
	contributions, err := s.enabledForSpace(ctx, spaceSlug)
	if err != nil {
		return nil, err
	}
	return contributions.ActionTypes, nil
}

func (s *Service) ListInstalledExtensions(ctx context.Context, spaceSlug string) ([]schema.SpaceExtensionInstall, error) {
	items, err := s.List(ctx, spaceSlug)
	if err != nil {
		return nil, err
	}
	out := make([]schema.SpaceExtensionInstall, 0, len(items))
	for _, item := range items {
		if !item.Installed {
			continue
		}
		out = append(out, schema.SpaceExtensionInstall{
			Key:              item.Key,
			Enabled:          item.Enabled,
			InstalledVersion: item.InstalledVersion,
			Settings:         cloneMap(item.Settings),
		})
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Key < out[j].Key
	})
	return out, nil
}

func (s *Service) ApplyInstalledExtensions(ctx context.Context, spaceSlug string, items []schema.SpaceExtensionInstall) error {
	if len(items) == 0 {
		return nil
	}
	for _, item := range items {
		key := strings.TrimSpace(item.Key)
		if key == "" {
			return fmt.Errorf("%w: extension key is required", ErrInvalid)
		}
		manifest, ok := s.Manifest(key)
		if !ok {
			return fmt.Errorf("%w: extension %s is not available in this deployment", ErrInvalid, key)
		}
		settings, err := extensionspec.ValidateFields(item.Settings, manifest.SettingsFields, manifest.DefaultSettings)
		if err != nil {
			return fmt.Errorf("%w: extension %s %v", ErrInvalid, key, err)
		}
		if _, err := s.Install(ctx, spaceSlug, key); err != nil && !errors.Is(err, ErrInstalled) {
			return err
		}
		if _, err := s.Update(ctx, spaceSlug, key, UpdateInput{
			Enabled:  item.Enabled,
			Settings: settings,
		}); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) Manifest(key string) (extensionspec.Manifest, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	manifest, ok := s.manifests[strings.TrimSpace(key)]
	return manifest, ok
}

func (s *Service) reload() error {
	manifests := map[string]extensionspec.Manifest{}
	if err := loadManifestFS(bundledManifests, "bundled", manifests); err != nil {
		return err
	}
	if s.localDir != "" {
		if _, err := os.Stat(s.localDir); err == nil {
			if err := loadManifestDir(s.localDir, manifests); err != nil {
				return err
			}
		}
	}
	s.mu.Lock()
	s.manifests = manifests
	s.mu.Unlock()
	registerManifests(manifests)
	return nil
}

func registerManifests(manifests map[string]extensionspec.Manifest) {
	fieldTypes := make([]extensionspec.FieldType, 0)
	blockTypes := make([]extensionspec.BlockType, 0)
	actionTypes := make([]extensionspec.ActionType, 0)
	for _, manifest := range manifests {
		fieldTypes = append(fieldTypes, manifest.FieldTypes...)
		blockTypes = append(blockTypes, manifest.BlockTypes...)
		actionTypes = append(actionTypes, manifest.ActionTypes...)
	}
	schema.RegisterExtensionFieldTypes(fieldTypes)
	blocks.RegisterExtensionDefinitions(blockTypes)
	document.RegisterExtensionDefinitions(blockTypes)
	automation.RegisterExtensionActionTypes(actionTypes)
}

func loadManifestFS(fsys fs.FS, root string, manifests map[string]extensionspec.Manifest) error {
	entries, err := fs.ReadDir(fsys, root)
	if err != nil {
		return fmt.Errorf("read extension manifests: %w", err)
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		data, err := fs.ReadFile(fsys, filepath.Join(root, entry.Name()))
		if err != nil {
			return fmt.Errorf("read extension manifest %s: %w", entry.Name(), err)
		}
		manifest, err := parseManifest(data)
		if err != nil {
			return err
		}
		manifests[manifest.Key] = manifest
	}
	return nil
}

func loadManifestDir(root string, manifests map[string]extensionspec.Manifest) error {
	entries, err := os.ReadDir(root)
	if err != nil {
		return fmt.Errorf("read local extensions: %w", err)
	}
	for _, entry := range entries {
		switch {
		case entry.IsDir():
			path := filepath.Join(root, entry.Name(), "extension.json")
			data, err := os.ReadFile(path)
			if err != nil {
				if errors.Is(err, os.ErrNotExist) {
					continue
				}
				return fmt.Errorf("read local extension manifest %s: %w", path, err)
			}
			manifest, err := parseManifest(data)
			if err != nil {
				return err
			}
			manifests[manifest.Key] = manifest
		case strings.HasSuffix(entry.Name(), ".json"):
			path := filepath.Join(root, entry.Name())
			data, err := os.ReadFile(path)
			if err != nil {
				return fmt.Errorf("read local extension manifest %s: %w", path, err)
			}
			manifest, err := parseManifest(data)
			if err != nil {
				return err
			}
			manifests[manifest.Key] = manifest
		}
	}
	return nil
}

func parseManifest(data []byte) (extensionspec.Manifest, error) {
	var manifest extensionspec.Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return extensionspec.Manifest{}, fmt.Errorf("%w: parse extension manifest: %v", ErrInvalid, err)
	}
	manifest.Key = strings.TrimSpace(manifest.Key)
	manifest.Name = strings.TrimSpace(manifest.Name)
	manifest.Version = strings.TrimSpace(manifest.Version)
	if manifest.Key == "" || manifest.Name == "" || manifest.Version == "" {
		return extensionspec.Manifest{}, fmt.Errorf("%w: extension key, name, and version are required", ErrInvalid)
	}
	if len(manifest.FieldTypes)+len(manifest.BlockTypes)+len(manifest.ActionTypes) == 0 {
		return extensionspec.Manifest{}, fmt.Errorf("%w: extension %s has no contributions", ErrInvalid, manifest.Key)
	}
	if _, err := extensionspec.ValidateFields(nil, manifest.SettingsFields, manifest.DefaultSettings); err != nil {
		return extensionspec.Manifest{}, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	return manifest, nil
}

type installedState struct {
	Enabled          bool
	InstalledVersion string
	Settings         map[string]any
	InstalledAt      *time.Time
	UpdatedAt        *time.Time
}

func (s *Service) loadInstalledBySpace(ctx context.Context, spaceID string) (map[string]installedState, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT extension_key, enabled, installed_version, settings, installed_at, updated_at
FROM space_extensions
WHERE space_id = $1;
`, spaceID)
	if err != nil {
		return nil, fmt.Errorf("list installed extensions: %w", err)
	}
	defer rows.Close()
	out := map[string]installedState{}
	for rows.Next() {
		var key string
		var enabled bool
		var version string
		var settingsJSON []byte
		var installedAt time.Time
		var updatedAt time.Time
		if err := rows.Scan(&key, &enabled, &version, &settingsJSON, &installedAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("scan installed extension: %w", err)
		}
		settings := map[string]any{}
		_ = json.Unmarshal(settingsJSON, &settings)
		out[key] = installedState{
			Enabled:          enabled,
			InstalledVersion: version,
			Settings:         settings,
			InstalledAt:      &installedAt,
			UpdatedAt:        &updatedAt,
		}
	}
	return out, rows.Err()
}

func (s *Service) ensureNotInUse(ctx context.Context, spaceID string, manifest extensionspec.Manifest) error {
	rows, err := s.db.QueryContext(ctx, `
SELECT id, schema
FROM collections
WHERE space_id = $1;
`, spaceID)
	if err != nil {
		return fmt.Errorf("inspect collection extension usage: %w", err)
	}
	defer rows.Close()
	fieldKeys := keysForFieldTypes(manifest.FieldTypes)
	blockKeys := keysForBlockTypes(manifest.BlockTypes)
	for rows.Next() {
		var collectionID string
		var schemaJSON []byte
		if err := rows.Scan(&collectionID, &schemaJSON); err != nil {
			return fmt.Errorf("scan collection schema: %w", err)
		}
		var collectionSchema schema.CollectionSchema
		if err := json.Unmarshal(schemaJSON, &collectionSchema); err != nil {
			return fmt.Errorf("decode collection schema: %w", err)
		}
		for _, field := range collectionSchema.Fields {
			if _, ok := fieldKeys[field.Type]; ok {
				return fmt.Errorf("%w: field type %s is still used in collection schemas", ErrInUse, field.Type)
			}
			for _, blockType := range field.AllowedBlocks {
				if _, ok := blockKeys[blockType]; ok {
					return fmt.Errorf("%w: block type %s is still allowed by a collection schema", ErrInUse, blockType)
				}
			}
		}
		if err := s.ensureBlocksNotUsedByEntries(ctx, collectionID, collectionSchema, blockKeys); err != nil {
			return err
		}
	}
	flowRows, err := s.db.QueryContext(ctx, `
SELECT steps
FROM flows
WHERE space_id = $1;
`, spaceID)
	if err != nil {
		return fmt.Errorf("inspect flow extension usage: %w", err)
	}
	defer flowRows.Close()
	actionKeys := keysForActionTypes(manifest.ActionTypes)
	for flowRows.Next() {
		var stepsJSON []byte
		if err := flowRows.Scan(&stepsJSON); err != nil {
			return fmt.Errorf("scan flow steps: %w", err)
		}
		var steps []automation.FlowStep
		if err := json.Unmarshal(stepsJSON, &steps); err != nil {
			return fmt.Errorf("decode flow steps: %w", err)
		}
		for _, step := range steps {
			if _, ok := actionKeys[step.Type]; ok {
				return fmt.Errorf("%w: action type %s is still used by a flow", ErrInUse, step.Type)
			}
		}
	}
	return nil
}

func (s *Service) enabledForSpace(ctx context.Context, spaceSlug string) (enabledContributions, error) {
	spaceID, err := s.lookupSpaceID(ctx, spaceSlug)
	if err != nil {
		return enabledContributions{}, err
	}
	installed, err := s.loadInstalledBySpace(ctx, spaceID)
	if err != nil {
		return enabledContributions{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := enabledContributions{}
	for key, state := range installed {
		if !state.Enabled {
			continue
		}
		manifest, ok := s.manifests[key]
		if !ok {
			continue
		}
		out.FieldTypes = append(out.FieldTypes, manifest.FieldTypes...)
		out.BlockTypes = append(out.BlockTypes, manifest.BlockTypes...)
		out.ActionTypes = append(out.ActionTypes, manifest.ActionTypes...)
	}
	return out, nil
}

func (s *Service) ensureBlocksNotUsedByEntries(ctx context.Context, collectionID string, collectionSchema schema.CollectionSchema, blockKeys map[string]struct{}) error {
	if len(blockKeys) == 0 {
		return nil
	}
	blockFields := make([]string, 0)
	for _, field := range collectionSchema.Fields {
		if field.Type == "document" {
			blockFields = append(blockFields, field.Name)
		}
	}
	if len(blockFields) == 0 {
		return nil
	}
	rows, err := s.db.QueryContext(ctx, `
SELECT data
FROM entries
WHERE collection_id = $1;
`, collectionID)
	if err != nil {
		return fmt.Errorf("inspect entry block usage: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var dataJSON []byte
		if err := rows.Scan(&dataJSON); err != nil {
			return fmt.Errorf("scan entry data: %w", err)
		}
		var data map[string]any
		if err := json.Unmarshal(dataJSON, &data); err != nil {
			return fmt.Errorf("decode entry data: %w", err)
		}
		for _, fieldName := range blockFields {
			if value, ok := data[fieldName]; ok && containsExtensionBlocks(value, blockKeys) {
				return fmt.Errorf("%w: block type is still used by stored entry content", ErrInUse)
			}
		}
	}
	return rows.Err()
}

func containsExtensionBlocks(value any, blockKeys map[string]struct{}) bool {
	switch typed := value.(type) {
	case []any:
		for _, raw := range typed {
			if containsExtensionBlocks(raw, blockKeys) {
				return true
			}
		}
	case map[string]any:
		if blockType, ok := typed["type"].(string); ok {
			if _, exists := blockKeys[strings.TrimSpace(strings.ToLower(blockType))]; exists {
				return true
			}
		}
		if data, ok := typed["data"].(map[string]any); ok {
			for _, nested := range data {
				if containsExtensionBlocks(nested, blockKeys) {
					return true
				}
			}
		}
		for _, nested := range typed {
			if containsExtensionBlocks(nested, blockKeys) {
				return true
			}
		}
	}
	return false
}

func (s *Service) lookupSpaceID(ctx context.Context, spaceSlug string) (string, error) {
	var spaceID string
	if err := s.db.QueryRowContext(ctx, `SELECT id FROM spaces WHERE slug = $1;`, spaceSlug).Scan(&spaceID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrNotFound
		}
		return "", fmt.Errorf("lookup space: %w", err)
	}
	return spaceID, nil
}

func (s *Service) emit(event LifecycleEvent) {
	s.mu.RLock()
	listeners := append([]func(LifecycleEvent){}, s.listeners...)
	s.mu.RUnlock()
	for _, listener := range listeners {
		go listener(event)
	}
}

func keysForFieldTypes(items []extensionspec.FieldType) map[string]struct{} {
	out := map[string]struct{}{}
	for _, item := range items {
		out[item.Key] = struct{}{}
	}
	return out
}

func keysForBlockTypes(items []extensionspec.BlockType) map[string]struct{} {
	out := map[string]struct{}{}
	for _, item := range items {
		out[item.Key] = struct{}{}
	}
	return out
}

func keysForActionTypes(items []extensionspec.ActionType) map[string]struct{} {
	out := map[string]struct{}{}
	for _, item := range items {
		out[item.Key] = struct{}{}
	}
	return out
}

func cloneMap(input map[string]any) map[string]any {
	if len(input) == 0 {
		return map[string]any{}
	}
	out := make(map[string]any, len(input))
	for key, value := range input {
		out[key] = value
	}
	return out
}

func cloneSettingsFields(input []extensionspec.SettingField) []extensionspec.SettingField {
	if len(input) == 0 {
		return nil
	}
	out := make([]extensionspec.SettingField, len(input))
	copy(out, input)
	return out
}

func cloneBlockTypes(input []extensionspec.BlockType) []extensionspec.BlockType {
	if len(input) == 0 {
		return nil
	}
	out := make([]extensionspec.BlockType, len(input))
	for i, item := range input {
		next := item
		fields := cloneSettingsFields(item.Fields)
		next.Fields = fields
		support := extensionsupport.BlockSupport(item)
		next.Support = &support
		out[i] = next
	}
	return out
}
