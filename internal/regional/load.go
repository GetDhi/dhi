package regional

import (
	"context"
	"database/sql"
	"encoding/json"
)

func Load(ctx context.Context, db *sql.DB, spaceID string) (Settings, error) {
	var raw []byte
	if err := db.QueryRowContext(ctx, `SELECT COALESCE(site_settings->'regional','{}'::jsonb) FROM spaces WHERE id=$1`, spaceID).Scan(&raw); err != nil {
		return Settings{}, err
	}
	var settings Settings
	if err := json.Unmarshal(raw, &settings); err != nil {
		return settings, err
	}
	return Validate(settings, Default())
}
