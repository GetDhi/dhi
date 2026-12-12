package database

import (
	"github.com/jackc/pgx/v5/pgtype"
	"testing"
	"time"
)

func TestUTCInstantDecoding(t *testing.T) {
	m := pgtype.NewMap()
	m.RegisterType(&pgtype.Type{Name: "timestamptz", OID: pgtype.TimestamptzOID, Codec: &utcTimestamptzCodec{}})
	expected := time.Date(2030, 1, 2, 3, 45, 0, 0, time.UTC)
	for _, format := range []int16{pgtype.TextFormatCode, pgtype.BinaryFormatCode} {
		data, err := m.Encode(pgtype.TimestamptzOID, format, pgtype.Timestamptz{Time: expected.In(time.FixedZone("server", 19800)), Valid: true}, nil)
		if err != nil {
			t.Fatal(err)
		}
		var value pgtype.Timestamptz
		if err := m.Scan(pgtype.TimestamptzOID, format, data, &value); err != nil {
			t.Fatal(err)
		}
		if !value.Time.Equal(expected) || value.Time.Location() != time.UTC {
			t.Fatalf("unexpected timestamp: %v", value.Time)
		}
		if err := m.Scan(pgtype.TimestamptzOID, format, nil, &value); err != nil || value.Valid {
			t.Fatal("null timestamp changed")
		}
	}
}
