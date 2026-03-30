package middleware

import (
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"dhi/internal/respond"
)

type rateLimiter struct {
	window  time.Duration
	limit   int
	now     func() time.Time
	mu      sync.Mutex
	buckets map[string]rateBucket
}

type rateBucket struct {
	count    int
	resetsAt time.Time
}

func RateLimit(limit int, window time.Duration) Middleware {
	limiter := &rateLimiter{
		window:  window,
		limit:   limit,
		now:     time.Now,
		buckets: make(map[string]rateBucket),
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if limit <= 0 || window <= 0 {
				next.ServeHTTP(w, r)
				return
			}

			if !limiter.allow(bucketKey(r)) {
				retryAfter := int(window.Seconds())
				if retryAfter < 1 {
					retryAfter = 1
				}
				w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
				respond.Error(w, http.StatusTooManyRequests, "rate limit exceeded")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func (r *rateLimiter) allow(key string) bool {
	now := r.now()

	r.mu.Lock()
	defer r.mu.Unlock()

	r.prune(now)

	bucket, ok := r.buckets[key]
	if !ok || now.After(bucket.resetsAt) {
		r.buckets[key] = rateBucket{
			count:    1,
			resetsAt: now.Add(r.window),
		}
		return true
	}

	if bucket.count >= r.limit {
		return false
	}

	bucket.count++
	r.buckets[key] = bucket
	return true
}

func (r *rateLimiter) prune(now time.Time) {
	for key, bucket := range r.buckets {
		if now.After(bucket.resetsAt) {
			delete(r.buckets, key)
		}
	}
}

func bucketKey(r *http.Request) string {
	return strings.Join([]string{r.Method, r.URL.Path, clientIP(r)}, "|")
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil {
		return host
	}
	return strings.TrimSpace(r.RemoteAddr)
}
