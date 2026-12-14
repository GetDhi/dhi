package server

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"dhi/internal/auth"
	"dhi/internal/config"
	"dhi/internal/handler/api"
	"dhi/internal/regional"
	"dhi/internal/respond"
)

// An allowlist makes new mutation routes unavailable in demos until reviewed.
// Wrap registered handlers, rather than just the outer router: GraphQL dispatches
// through these same handlers. The public website has a separate write guard.
var demoMutations = map[string]bool{
	"POST /api/v1/auth/demo":                                                              true,
	"POST /api/v1/auth/login":                                                             true,
	"POST /api/v1/auth/logout":                                                            true,
	"POST /api/v1/graphql":                                                                true,
	"PATCH /api/v1/spaces/{space}/site":                                                   true,
	"POST /api/v1/spaces/{space}/appearance/preview":                                      true,
	"POST /api/v1/spaces/{space}/collections":                                             true,
	"PUT /api/v1/spaces/{space}/collections/{collection}":                                 true,
	"PUT /api/v1/spaces/{space}/collections/{collection}/list-view":                       true,
	"PUT /api/v1/spaces/{space}/collections/{collection}/view-preference":                 true,
	"DELETE /api/v1/spaces/{space}/collections/{collection}/view-preference":              true,
	"POST /api/v1/spaces/{space}/content/{collection}":                                    true,
	"PUT /api/v1/spaces/{space}/content/{collection}/{entry}":                             true,
	"PATCH /api/v1/spaces/{space}/content/{collection}/{entry}":                           true,
	"DELETE /api/v1/spaces/{space}/content/{collection}/{entry}":                          true,
	"POST /api/v1/spaces/{space}/content/{collection}/translations":                       true,
	"POST /api/v1/spaces/{space}/content/{collection}/{entry}/versions/{version}/restore": true,
	"POST /api/v1/spaces/{space}/content/{collection}/{entry}/schedule":                   true,
	"POST /api/v1/spaces/{space}/assets":                                                  true,
	"PATCH /api/v1/spaces/{space}/assets/{asset}":                                         true,
	"DELETE /api/v1/spaces/{space}/assets/{asset}":                                        true,
	"POST /api/v1/spaces/{space}/assets/folders":                                          true,
	"PATCH /api/v1/spaces/{space}/assets/folders/{folder}":                                true,
	"DELETE /api/v1/spaces/{space}/assets/folders/{folder}":                               true,
	"POST /api/v1/spaces/{space}/assets/move":                                             true,
	"POST /api/v1/spaces/{space}/comments/moderate":                                       true,
	"PATCH /api/v1/spaces/{space}/comments/{comment}":                                     true,
}

type demoPolicy struct {
	logins   chan struct{}
	auth     *auth.Service
	db       *sql.DB
	mu       sync.Mutex
	writes   int
	resetAt  time.Time
	schedule demoResetSchedule
}

type demoResetSchedule struct {
	clock    time.Time
	location *time.Location
}

func newDemoResetSchedule(cfg config.DemoConfig) (demoResetSchedule, error) {
	if err := cfg.ValidateResetSchedule(); err != nil {
		return demoResetSchedule{}, err
	}
	clock, _ := time.Parse("15:04", cfg.ResetTime)
	settings, _ := regional.Validate(regional.Settings{Timezone: cfg.ResetTimezone}, regional.Default())
	return demoResetSchedule{clock: clock, location: settings.Location()}, nil
}

func newDemoPolicy(db *sql.DB, schedule demoResetSchedule) *demoPolicy {
	return &demoPolicy{db: db, logins: make(chan struct{}, 2), schedule: schedule}
}

func (s demoResetSchedule) nextReset(now time.Time) time.Time {
	local := now.In(s.location)
	next := time.Date(local.Year(), local.Month(), local.Day(), s.clock.Hour(), s.clock.Minute(), 0, 0, s.location)
	if !next.After(now) {
		day := regional.NextDay(regional.DayStart(local.Year(), local.Month(), local.Day(), s.location), s.location)
		next = time.Date(day.Year(), day.Month(), day.Day(), s.clock.Hour(), s.clock.Minute(), 0, 0, s.location)
	}
	return next.UTC()
}

func demoStatus(enabled bool, schedule demoResetSchedule) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		payload := map[string]any{"enabled": enabled}
		if enabled {
			payload["next_reset_at"] = schedule.nextReset(time.Now())
			payload["max_upload_bytes"] = 2 << 20
		}
		respond.JSON(w, http.StatusOK, payload)
	}
}

// Use the existing credential checks, session creation, and cookie handling.
// These are intentionally public seed credentials; never accept an account
// selection from the caller of this endpoint.
func demoLogin(handler *api.AuthHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, _ := json.Marshal(map[string]string{
			"email": "john@example.com", "password": "devpassword123",
			"organization_slug": "johns-kitchen-media",
		})
		request := r.Clone(r.Context())
		request.Body = io.NopCloser(bytes.NewReader(body))
		request.ContentLength = int64(len(body))
		request.Header = r.Header.Clone()
		request.Header.Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		handler.Login(w, request)
	}
}

func demoAllowed(pattern string) bool {
	method, path, _ := strings.Cut(pattern, " ")
	// Some GET endpoints cause external requests or change subscriptions.
	if strings.Contains(path, "/oauth/") && (strings.HasSuffix(path, "/start") || strings.HasSuffix(path, "/callback")) ||
		strings.Contains(path, "/magic-link/verify") || strings.HasSuffix(path, "/unsubscribe") {
		return false
	}
	if method == "GET" || method == "HEAD" {
		return true
	}
	return demoMutations[pattern]
}

func (d *demoPolicy) wrap(pattern string, next http.Handler) http.Handler {
	method, _, _ := strings.Cut(pattern, " ")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !demoAllowed(pattern) {
			respond.Error(w, http.StatusForbidden, "This action is unavailable in the shared demo.")
			return
		}
		// GraphQL's individual operations run this guard again. Never hold the
		// mutation lock around its outer request, which would deadlock the executor.
		if method == "GET" || method == "HEAD" || pattern == "POST /api/v1/graphql" {
			next.ServeHTTP(w, r)
			return
		}
		// Argon2 uses 64 MiB per password check. Keep bursts of public demo
		// logins within the memory budget of small demo servers, including GraphQL.
		if pattern == "POST /api/v1/auth/demo" || pattern == "POST /api/v1/auth/login" {
			select {
			case d.logins <- struct{}{}:
				defer func() { <-d.logins }()
			default:
				w.Header().Set("Retry-After", "2")
				respond.Error(w, http.StatusTooManyRequests, "The demo is busy. Try signing in again shortly.")
				return
			}
		}
		upload := pattern == "POST /api/v1/spaces/{space}/assets"
		bodyLimit := int64(1 << 20)
		if upload {
			bodyLimit = (2 << 20) + (64 << 10)
		}
		r.Body = http.MaxBytesReader(w, r.Body, bodyLimit)
		if !strings.Contains(pattern, "/auth/") {
			if _, err := d.auth.CurrentUser(r.Context(), d.auth.TokenFromRequest(r)); err != nil {
				respond.Error(w, http.StatusUnauthorized, "Sign in to try the demo.")
				return
			}
		}
		if !strings.Contains(pattern, "/auth/") && !strings.HasSuffix(pattern, "/appearance/preview") {
			// One demo server process per database. Serialize writes so parallel uploads
			// or GraphQL aliases cannot race past the shared resource limits.
			d.mu.Lock()
			defer d.mu.Unlock()
			now := time.Now()
			if !now.Before(d.resetAt) {
				d.writes = 0
				d.resetAt = d.schedule.nextReset(now)
			}
			if d.writes >= 2000 {
				respond.Error(w, http.StatusTooManyRequests, "The demo activity limit has been reached. Try again after the daily reset.")
				return
			}
			d.writes++
			var entries, collections, assets int
			var storage int64
			err := d.db.QueryRowContext(r.Context(), `SELECT
    (SELECT count(*) FROM entries), (SELECT count(*) FROM collections),
    (SELECT count(*) FROM assets), (SELECT COALESCE(sum(size_bytes),0) FROM assets)`).Scan(&entries, &collections, &assets, &storage)
			if err != nil {
				respond.Error(w, http.StatusServiceUnavailable, "The demo is temporarily unavailable. Try again shortly.")
				return
			}
			creatingEntry := pattern == "POST /api/v1/spaces/{space}/content/{collection}" || pattern == "POST /api/v1/spaces/{space}/content/{collection}/translations"
			if creatingEntry && entries >= 200 || pattern == "POST /api/v1/spaces/{space}/collections" && collections >= 20 || upload && (assets >= 100 || storage+(2<<20) > 100<<20) {
				respond.Error(w, http.StatusConflict, "The demo storage or content limit has been reached. Remove an item or try after the daily reset.")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// Public site forms bypass the API mux; they must be blocked separately.
func demoPublicWrites(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Robots-Tag", "noindex, nofollow")
		w.Header().Set("Cache-Control", "no-store")
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions && !isReservedPath(r.URL.Path) {
			respond.Error(w, http.StatusForbidden, "Public submissions are unavailable in the demo.")
			return
		}
		next.ServeHTTP(w, r)
	})
}
