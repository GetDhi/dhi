package content

import (
	"context"
	"dhi/internal/regional"
)

func (s *Service) RegionalSettings(ctx context.Context, spaceID string) (regional.Settings, error) {
	return regional.Load(ctx, s.db, spaceID)
}
