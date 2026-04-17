package analytics

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"net/url"
	"strings"
	"time"
)

type Service struct {
	db     *sql.DB
	secret string
}

type TrackPageViewInput struct {
	SpaceID   string
	EntryID   string
	Path      string
	Locale    string
	Host      string
	Referrer  string
	UserAgent string
	VisitorID string
	ViewedAt  time.Time
}

type Summary struct {
	PageViews         int `json:"page_views"`
	UniqueVisitors    int `json:"unique_visitors"`
	ContentViews      int `json:"content_views"`
	ExternalReferrals int `json:"external_referrals"`
}

type SummaryMetric struct {
	Label   string `json:"label"`
	Value   int    `json:"value"`
	Change  int    `json:"change"`
	TrendUp bool   `json:"trend_up"`
}

type TimeseriesPoint struct {
	Label          string `json:"label"`
	PageViews      int    `json:"page_views"`
	UniqueVisitors int    `json:"unique_visitors"`
}

type TopContentItem struct {
	EntryID         string `json:"entry_id,omitempty"`
	Collection      string `json:"collection,omitempty"`
	CollectionLabel string `json:"collection_label,omitempty"`
	Title           string `json:"title"`
	Path            string `json:"path"`
	Views           int    `json:"views"`
	VisitorCount    int    `json:"visitor_count"`
}

type BreakdownItem struct {
	Label      string  `json:"label"`
	Value      int     `json:"value"`
	Percentage float64 `json:"percentage"`
}

type Overview struct {
	Period       string            `json:"period"`
	Summary      Summary           `json:"summary"`
	SummaryCards []SummaryMetric   `json:"summary_cards"`
	Timeseries   []TimeseriesPoint `json:"timeseries"`
	TopContent   []TopContentItem  `json:"top_content"`
	Referrers    []BreakdownItem   `json:"referrers"`
	Devices      []BreakdownItem   `json:"devices"`
	Browsers     []BreakdownItem   `json:"browsers"`
}

func NewService(db *sql.DB, secret string) *Service {
	return &Service{db: db, secret: secret}
}

func GenerateVisitorID() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func (s *Service) TrackPageView(ctx context.Context, input TrackPageViewInput) error {
	if strings.TrimSpace(input.SpaceID) == "" || strings.TrimSpace(input.Path) == "" || strings.TrimSpace(input.VisitorID) == "" {
		return nil
	}
	viewedAt := input.ViewedAt.UTC()
	if viewedAt.IsZero() {
		viewedAt = time.Now().UTC()
	}
	referrerHost := normalizeReferrerHost(input.Referrer)
	currentHost := normalizeHost(input.Host)
	if referrerHost != "" && currentHost != "" && referrerHost == currentHost {
		referrerHost = ""
	}
	deviceType := classifyDeviceType(input.UserAgent)
	browserName := classifyBrowser(input.UserAgent)
	visitorHash := s.visitorHash(input.SpaceID, input.VisitorID)
	id, err := GenerateVisitorID()
	if err != nil {
		return fmt.Errorf("generate analytics id: %w", err)
	}
	if _, err := s.db.ExecContext(ctx, `
INSERT INTO analytics_page_views (id, space_id, entry_id, path, locale, referrer_host, device_type, browser_name, visitor_hash, viewed_at)
VALUES ($1, $2, NULLIF($3, ''), $4, $5, $6, $7, $8, $9, $10);
`, id, input.SpaceID, strings.TrimSpace(input.EntryID), strings.TrimSpace(input.Path), strings.TrimSpace(input.Locale), referrerHost, deviceType, browserName, visitorHash, viewedAt); err != nil {
		return fmt.Errorf("insert analytics page view: %w", err)
	}
	return nil
}

func (s *Service) Overview(ctx context.Context, spaceID, period string) (Overview, error) {
	window, bucket := periodWindow(period)
	now := time.Now().UTC()
	from := now.Add(-window)
	prevFrom := from.Add(-window)

	current, err := s.summaryBetween(ctx, spaceID, from, now)
	if err != nil {
		return Overview{}, err
	}
	previous, err := s.summaryBetween(ctx, spaceID, prevFrom, from)
	if err != nil {
		return Overview{}, err
	}
	timeseries, err := s.timeseriesBetween(ctx, spaceID, from, now, bucket)
	if err != nil {
		return Overview{}, err
	}
	topContent, err := s.topContentBetween(ctx, spaceID, from, now)
	if err != nil {
		return Overview{}, err
	}
	referrers, err := s.breakdownBetween(ctx, spaceID, from, now, "referrer_host")
	if err != nil {
		return Overview{}, err
	}
	devices, err := s.breakdownBetween(ctx, spaceID, from, now, "device_type")
	if err != nil {
		return Overview{}, err
	}
	browsers, err := s.breakdownBetween(ctx, spaceID, from, now, "browser_name")
	if err != nil {
		return Overview{}, err
	}

	return Overview{
		Period:  period,
		Summary: current,
		SummaryCards: []SummaryMetric{
			buildMetric("Page views", current.PageViews, previous.PageViews),
			buildMetric("Unique visitors", current.UniqueVisitors, previous.UniqueVisitors),
			buildMetric("Content views", current.ContentViews, previous.ContentViews),
			buildMetric("External referrals", current.ExternalReferrals, previous.ExternalReferrals),
		},
		Timeseries: timeseries,
		TopContent: topContent,
		Referrers:  referrers,
		Devices:    devices,
		Browsers:   browsers,
	}, nil
}

func (s *Service) summaryBetween(ctx context.Context, spaceID string, from, to time.Time) (Summary, error) {
	var summary Summary
	if err := s.db.QueryRowContext(ctx, `
SELECT
	COUNT(*) AS page_views,
	COUNT(DISTINCT visitor_hash) AS unique_visitors,
	COUNT(*) FILTER (WHERE entry_id IS NOT NULL) AS content_views,
	COUNT(*) FILTER (WHERE referrer_host <> '') AS external_referrals
FROM analytics_page_views
WHERE space_id = $1 AND viewed_at >= $2 AND viewed_at < $3;
`, spaceID, from, to).Scan(
		&summary.PageViews,
		&summary.UniqueVisitors,
		&summary.ContentViews,
		&summary.ExternalReferrals,
	); err != nil {
		return Summary{}, fmt.Errorf("query analytics summary: %w", err)
	}
	return summary, nil
}

func (s *Service) timeseriesBetween(ctx context.Context, spaceID string, from, to time.Time, bucket string) ([]TimeseriesPoint, error) {
	rows, err := s.db.QueryContext(ctx, fmt.Sprintf(`
SELECT
	DATE_TRUNC('%s', viewed_at) AS bucket,
	COUNT(*) AS page_views,
	COUNT(DISTINCT visitor_hash) AS unique_visitors
FROM analytics_page_views
WHERE space_id = $1 AND viewed_at >= $2 AND viewed_at < $3
GROUP BY bucket
ORDER BY bucket ASC;
`, bucket), spaceID, from, to)
	if err != nil {
		return nil, fmt.Errorf("query analytics timeseries: %w", err)
	}
	defer rows.Close()

	points := []TimeseriesPoint{}
	for rows.Next() {
		var bucketTime time.Time
		var point TimeseriesPoint
		if err := rows.Scan(&bucketTime, &point.PageViews, &point.UniqueVisitors); err != nil {
			return nil, fmt.Errorf("scan analytics timeseries: %w", err)
		}
		if bucket == "hour" {
			point.Label = bucketTime.Format("15:00")
		} else {
			point.Label = bucketTime.Format("Jan 2")
		}
		points = append(points, point)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate analytics timeseries: %w", err)
	}
	return points, nil
}

func (s *Service) topContentBetween(ctx context.Context, spaceID string, from, to time.Time) ([]TopContentItem, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT
	COALESCE(e.id, '') AS entry_id,
	COALESCE(c.name, '') AS collection_name,
	COALESCE(c.label, c.name, '') AS collection_label,
	COALESCE(e.data->>'title', e.data->>'name', e.data->>'headline', e.slug, apv.path) AS title,
	apv.path,
	COUNT(*) AS views,
	COUNT(DISTINCT apv.visitor_hash) AS visitors
FROM analytics_page_views apv
LEFT JOIN entries e ON e.id = apv.entry_id
LEFT JOIN collections c ON c.id = e.collection_id
WHERE apv.space_id = $1 AND apv.viewed_at >= $2 AND apv.viewed_at < $3
GROUP BY e.id, c.name, c.label, title, apv.path
ORDER BY views DESC, visitors DESC, apv.path ASC
LIMIT 8;
`, spaceID, from, to)
	if err != nil {
		return nil, fmt.Errorf("query analytics top content: %w", err)
	}
	defer rows.Close()

	items := []TopContentItem{}
	for rows.Next() {
		var item TopContentItem
		if err := rows.Scan(&item.EntryID, &item.Collection, &item.CollectionLabel, &item.Title, &item.Path, &item.Views, &item.VisitorCount); err != nil {
			return nil, fmt.Errorf("scan analytics top content: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate analytics top content: %w", err)
	}
	return items, nil
}

func (s *Service) breakdownBetween(ctx context.Context, spaceID string, from, to time.Time, field string) ([]BreakdownItem, error) {
	var column string
	switch field {
	case "referrer_host", "device_type", "browser_name":
		column = field
	default:
		return nil, fmt.Errorf("unsupported analytics breakdown field: %s", field)
	}

	rows, err := s.db.QueryContext(ctx, fmt.Sprintf(`
SELECT %s AS label, COUNT(*) AS value
FROM analytics_page_views
WHERE space_id = $1 AND viewed_at >= $2 AND viewed_at < $3
GROUP BY %s
ORDER BY value DESC, label ASC
LIMIT 8;
`, column, column), spaceID, from, to)
	if err != nil {
		return nil, fmt.Errorf("query analytics breakdown: %w", err)
	}
	defer rows.Close()

	total := 0
	type row struct {
		label string
		value int
	}
	rowsData := []row{}
	for rows.Next() {
		var item row
		if err := rows.Scan(&item.label, &item.value); err != nil {
			return nil, fmt.Errorf("scan analytics breakdown: %w", err)
		}
		total += item.value
		rowsData = append(rowsData, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate analytics breakdown: %w", err)
	}

	items := make([]BreakdownItem, 0, len(rowsData))
	for _, item := range rowsData {
		label := strings.TrimSpace(item.label)
		if column == "referrer_host" && label == "" {
			label = "Direct"
		}
		if label == "" {
			label = "Unknown"
		}
		percentage := 0.0
		if total > 0 {
			percentage = float64(item.value) * 100 / float64(total)
		}
		items = append(items, BreakdownItem{
			Label:      label,
			Value:      item.value,
			Percentage: percentage,
		})
	}
	return items, nil
}

func (s *Service) visitorHash(spaceID, visitorID string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(s.secret) + ":" + spaceID + ":" + visitorID))
	return hex.EncodeToString(sum[:])
}

func periodWindow(period string) (time.Duration, string) {
	switch strings.TrimSpace(period) {
	case "24h":
		return 24 * time.Hour, "hour"
	case "30d":
		return 30 * 24 * time.Hour, "day"
	default:
		return 7 * 24 * time.Hour, "day"
	}
}

func normalizeReferrerHost(raw string) string {
	ref := strings.TrimSpace(raw)
	if ref == "" {
		return ""
	}
	parsed, err := url.Parse(ref)
	if err != nil {
		return ""
	}
	return normalizeHost(parsed.Hostname())
}

func normalizeHost(raw string) string {
	return strings.ToLower(strings.TrimPrefix(strings.TrimSpace(raw), "www."))
}

func classifyDeviceType(userAgent string) string {
	agent := strings.ToLower(userAgent)
	switch {
	case strings.Contains(agent, "ipad") || strings.Contains(agent, "tablet"):
		return "Tablet"
	case strings.Contains(agent, "mobile") || strings.Contains(agent, "iphone") || strings.Contains(agent, "android"):
		return "Mobile"
	default:
		return "Desktop"
	}
}

func classifyBrowser(userAgent string) string {
	agent := strings.ToLower(userAgent)
	switch {
	case strings.Contains(agent, "edg/"):
		return "Edge"
	case strings.Contains(agent, "chrome/") && !strings.Contains(agent, "edg/"):
		return "Chrome"
	case strings.Contains(agent, "firefox/"):
		return "Firefox"
	case strings.Contains(agent, "safari/") && !strings.Contains(agent, "chrome/"):
		return "Safari"
	default:
		return "Other"
	}
}

func buildMetric(label string, current, previous int) SummaryMetric {
	change := current - previous
	return SummaryMetric{
		Label:   label,
		Value:   current,
		Change:  change,
		TrendUp: change >= 0,
	}
}
