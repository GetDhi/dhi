package analytics

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"testing"
	"time"

	"dhi/internal/config"
	"dhi/internal/database"
	"dhi/internal/regional"
)

func TestRegionalSQLBucketsIntegration(t *testing.T) {
	dsn := os.Getenv("DHI_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set DHI_TEST_DATABASE_URL for database integration")
	}
	ctx := context.Background()
	admin, err := database.Open(ctx, config.DatabaseConfig{URL: dsn, MaxOpenConns: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	name := fmt.Sprintf("regional_analytics_%d", time.Now().UnixNano())
	if _, err := admin.ExecContext(ctx, "CREATE SCHEMA "+name); err != nil {
		t.Fatal(err)
	}
	defer admin.ExecContext(ctx, "DROP SCHEMA "+name+" CASCADE")
	parsed, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	query := parsed.Query()
	query.Set("search_path", name)
	parsed.RawQuery = query.Encode()
	db, err := database.Open(ctx, config.DatabaseConfig{URL: parsed.String(), MaxOpenConns: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.ExecContext(ctx, `CREATE TABLE analytics_page_views(space_id text,viewed_at timestamptz,visitor_hash text)`); err != nil {
		t.Fatal(err)
	}
	service := NewService(db, "test")
	for _, tc := range []struct {
		zone, bucket, from, to string
		events                 []string
		counts                 []int
	}{
		{"Asia/Kolkata", "day", "2025-12-31T18:30:00Z", "2026-01-02T18:30:00Z", []string{"2026-01-01T18:15:00Z", "2026-01-01T18:45:00Z"}, []int{1, 1}},
		{"America/Santiago", "day", "2026-09-06T04:00:00Z", "2026-09-08T03:00:00Z", []string{"2026-09-06T03:30:00Z", "2026-09-06T04:15:00Z", "2026-09-07T03:30:00Z"}, []int{1, 1}},
		{"America/New_York", "hour", "2026-11-01T04:00:00Z", "2026-11-01T08:00:00Z", []string{"2026-11-01T05:15:00Z", "2026-11-01T06:15:00Z"}, []int{0, 1, 1, 0}},
	} {
		t.Run(tc.zone+tc.bucket, func(t *testing.T) {
			if _, err := db.ExecContext(ctx, `TRUNCATE analytics_page_views`); err != nil {
				t.Fatal(err)
			}
			for _, event := range tc.events {
				if _, err := db.ExecContext(ctx, `INSERT INTO analytics_page_views VALUES('site',$1,'visitor')`, event); err != nil {
					t.Fatal(err)
				}
			}
			from, _ := time.Parse(time.RFC3339, tc.from)
			to, _ := time.Parse(time.RFC3339, tc.to)
			points, err := service.timeseriesBetween(ctx, "site", from, to, tc.bucket, regional.Normalize(regional.Settings{Timezone: tc.zone}))
			if err != nil {
				t.Fatal(err)
			}
			if len(points) != len(tc.counts) {
				t.Fatalf("got %d points, want %d", len(points), len(tc.counts))
			}
			for i, point := range points {
				if point.PageViews != tc.counts[i] {
					t.Fatalf("bucket %d: got %d views, want %d", i, point.PageViews, tc.counts[i])
				}
				if point.BucketStart.Location() != time.UTC {
					t.Fatal("bucket is not UTC")
				}
			}
		})
	}
}
