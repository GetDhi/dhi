package database

import "github.com/jackc/pgx/v5/pgtype"

// pgx v5.5 decodes timestamptz using time.Local. Normalize at the driver boundary
// so database/sql, API responses and exports consistently expose UTC instants.
type utcTimestamptzCodec struct{ pgtype.TimestamptzCodec }

func (c *utcTimestamptzCodec) PlanScan(m *pgtype.Map, oid uint32, format int16, target any) pgtype.ScanPlan {
	plan := c.TimestamptzCodec.PlanScan(m, oid, format, target)
	if plan == nil {
		return nil
	}
	if _, ok := target.(pgtype.TimestamptzScanner); ok {
		return utcTimestamptzPlan{plan}
	}
	return plan
}

type utcTimestamptzPlan struct{ pgtype.ScanPlan }

func (p utcTimestamptzPlan) Scan(src []byte, target any) error {
	return p.ScanPlan.Scan(src, utcTimestamptzScanner{target.(pgtype.TimestamptzScanner)})
}

type utcTimestamptzScanner struct{ pgtype.TimestamptzScanner }

func (s utcTimestamptzScanner) ScanTimestamptz(value pgtype.Timestamptz) error {
	if value.Valid && value.InfinityModifier == pgtype.Finite {
		value.Time = value.Time.UTC()
	}
	return s.TimestamptzScanner.ScanTimestamptz(value)
}
