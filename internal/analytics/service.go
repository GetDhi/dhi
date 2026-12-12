package analytics

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"dhi/internal/regional"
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
	BucketStart    time.Time `json:"bucket_start"`
	Label          string    `json:"label"`
	PageViews      int       `json:"page_views"`
	UniqueVisitors int       `json:"unique_visitors"`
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
	settings, err := regional.Load(ctx, s.db, spaceID)
	if err != nil {
		return Overview{}, err
	}
	loc := settings.Location()
	now := time.Now().UTC()
	from := periodStart(now, window, bucket, loc)
	prevFrom := from.Add(-window)
	prevTo := now.Add(-window)
	if bucket == "day" {
		days := int(window / (24 * time.Hour))
		previousDay := from.In(loc).AddDate(0, 0, -days)
		prevFrom = regional.DayStart(previousDay.Year(), previousDay.Month(), previousDay.Day(), loc)
		prevTo = now.In(loc).AddDate(0, 0, -days)
	}

	current, err := s.summaryBetween(ctx, spaceID, from, now)
	if err != nil {
		return Overview{}, err
	}
	previous, err := s.summaryBetween(ctx, spaceID, prevFrom, prevTo)
	if err != nil {
		return Overview{}, err
	}
	timeseries, err := s.timeseriesBetween(ctx, spaceID, from, now, bucket, settings)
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

func (s *Service) timeseriesBetween(ctx context.Context, spaceID string, from, to time.Time, bucket string, settings regional.Settings) ([]TimeseriesPoint, error) {
	expression := "date_bin('1 hour', viewed_at, $2)"
	args := []any{spaceID, from, to}
	if bucket == "day" {
		expression = "DATE_TRUNC('day', viewed_at AT TIME ZONE $4) AT TIME ZONE $4"
		args = append(args, settings.Timezone)
	}
	rows, err := s.db.QueryContext(ctx, fmt.Sprintf(`
SELECT
	%s AS bucket,
	COUNT(*) AS page_views,
	COUNT(DISTINCT visitor_hash) AS unique_visitors
FROM analytics_page_views
WHERE space_id = $1 AND viewed_at >= $2 AND viewed_at < $3
GROUP BY bucket
ORDER BY bucket ASC;
`, expression), args...)
	if err != nil {
		return nil, fmt.Errorf("query analytics timeseries: %w", err)
	}
	defer rows.Close()

	counts := map[time.Time]TimeseriesPoint{}
	for rows.Next() {
		var bucketTime time.Time
		var point TimeseriesPoint
		if err := rows.Scan(&bucketTime, &point.PageViews, &point.UniqueVisitors); err != nil {
			return nil, fmt.Errorf("scan analytics timeseries: %w", err)
		}
		if bucket == "day" {
			local := bucketTime.In(settings.Location())
			bucketTime = regional.DayStart(local.Year(), local.Month(), local.Day(), settings.Location())
		}
		counts[bucketTime.UTC()] = point
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate analytics timeseries: %w", err)
	}
	points := completeTimeseries(from, to, bucket, counts, settings.Location())
	for i := range points {
		if bucket == "day" {
			points[i].Label = settings.Date(points[i].BucketStart)
		}
	}
	return points, nil
}

func bucketStep(bucket string) time.Duration {
	if bucket == "hour" {
		return time.Hour
	}
	return 24 * time.Hour
}

// Include the current bucket and the preceding 23 hours, 6 days or 29 days.
func periodStart(now time.Time, window time.Duration, bucket string, locations ...*time.Location) time.Time {
	loc := time.UTC
	if len(locations) > 0 {
		loc = locations[0]
	}
	now = now.Add(-time.Nanosecond).In(loc)
	if bucket == "day" {
		date := time.Date(now.Year(), now.Month(), now.Day()+1-int(window/(24*time.Hour)), 12, 0, 0, 0, time.UTC)
		return regional.DayStart(date.Year(), date.Month(), date.Day(), loc)
	}
	return now.Add(-time.Duration(now.Minute())*time.Minute - time.Duration(now.Second())*time.Second - time.Duration(now.Nanosecond())).Add(time.Hour - window)
}

func completeTimeseries(from, to time.Time, bucket string, counts map[time.Time]TimeseriesPoint, locations ...*time.Location) []TimeseriesPoint {
	loc := time.UTC
	if len(locations) > 0 {
		loc = locations[0]
	}
	next := func(t time.Time) time.Time {
		if bucket == "day" {
			return regional.NextDay(t, loc)
		}
		return t.Add(time.Hour)
	}
	points := []TimeseriesPoint{}
	for start := from.In(loc); start.Before(to); start = next(start) {
		point := counts[start.UTC()]
		point.BucketStart = start.UTC()
		if bucket == "hour" {
			point.Label = start.Format("15:00")
		} else {
			point.Label = start.Format("Jan 2")
		}
		points = append(points, point)
	}
	return points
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
