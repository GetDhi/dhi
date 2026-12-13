package server

import (
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"dhi/internal/auth"
	"dhi/internal/handler/api"
	"dhi/internal/permissions"
	"dhi/internal/respond"
)

type apiRoute struct {
	Method      string `json:"method"`
	Path        string `json:"path"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Operation   string `json:"operation,omitempty"`
	GraphQL     bool   `json:"graphql"`
	Mutation    bool   `json:"mutation"`
}

type developerRequest struct {
	ID        uint64    `json:"id"`
	Method    string    `json:"method"`
	Path      string    `json:"path"`
	Status    int       `json:"status"`
	Duration  float64   `json:"duration"`
	Timestamp time.Time `json:"timestamp"`
	space     string
}

type developerMux struct {
	*http.ServeMux
	demo        *demoPolicy
	routes      []apiRoute
	mu          sync.Mutex
	requests    []developerRequest
	requestHead int
	sequence    uint64
	started     time.Time
}

func newDeveloperMux() *developerMux {
	return &developerMux{ServeMux: http.NewServeMux(), started: time.Now()}
}

func (m *developerMux) HandleFunc(pattern string, handler func(http.ResponseWriter, *http.Request)) {
	m.register(pattern, http.HandlerFunc(handler), runtime.FuncForPC(reflect.ValueOf(handler).Pointer()).Name())
}
func (m *developerMux) Handle(pattern string, handler http.Handler) { m.register(pattern, handler, "") }

var camelWords = regexp.MustCompile(`([a-z0-9])([A-Z])`)
var pathParameter = regexp.MustCompile(`\{([a-zA-Z0-9_]+)\}`)

func (m *developerMux) register(pattern string, handler http.Handler, name string) {
	method, path, ok := strings.Cut(pattern, " ")
	if ok && (strings.HasPrefix(path, "/api/") || path == "/health" || strings.HasPrefix(path, "/uploads/")) {
		operation := ""
		if owner := strings.Index(name, "(*"); owner >= 0 {
			parts := strings.Split(strings.TrimSuffix(name[owner+2:], "-fm"), ").")
			if len(parts) == 2 && strings.HasSuffix(parts[0], "Handler") && !strings.Contains(parts[1], ".") {
				operation = strings.TrimSuffix(parts[0], "Handler") + parts[1]
			}
		}
		if operation == "" {
			// Wrapped rate-limited handlers still receive stable, unique operation names.
			operation = strings.ToLower(method)
			words := regexp.MustCompile(`[^a-zA-Z0-9]+`).Split(strings.TrimPrefix(path, "/api/v1/"), -1)
			for _, word := range words {
				if word != "" {
					operation += strings.ToUpper(word[:1]) + word[1:]
				}
			}
		}
		operation = strings.ToLower(operation[:1]) + operation[1:]
		description := strings.ReplaceAll(camelWords.ReplaceAllString(strings.TrimPrefix(operation, categoryPrefix(name)), "$1 $2"), "_", " ")
		description = strings.ToUpper(description[:1]) + description[1:]
		switch path {
		case "/health":
			description = "Server health"
		case "/api/v1/runtime":
			description = "Runtime status"
		case "/uploads/{space}/{asset}/{filename}":
			description = "Download asset file"
		case "/api/v1/graphql":
			description = "Run a GraphQL operation"
		case "/api/v1/spaces/{space}/dev-tools/apis":
			description = "API catalog"
		case "/api/v1/spaces/{space}/dev-tools/requests":
			description = "Request history"
		}
		category := routeCategory(path)
		if category == "Assets" {
			switch method {
			case "POST":
				if strings.HasSuffix(path, "/assets") {
					description = "Upload asset"
				}
			case "GET":
				if strings.HasSuffix(path, "/assets") {
					description = "List assets"
				} else if strings.HasSuffix(path, "/{asset}") {
					description = "Get asset"
				}
			case "PATCH":
				if strings.HasSuffix(path, "/{asset}") {
					description = "Update asset"
				}
			case "DELETE":
				if strings.HasSuffix(path, "/{asset}") {
					description = "Delete asset"
				}
			}
		}
		jsonRoute := !strings.HasPrefix(path, "/uploads/") && !strings.HasSuffix(path, "/start") && !strings.HasSuffix(path, "/callback") && !strings.HasSuffix(path, "/qr") && !(method == "POST" && strings.HasSuffix(path, "/assets")) && !strings.Contains(path, "/magic-link/verify") && path != "/api/v1/graphql"
		m.routes = append(m.routes, apiRoute{method, path, description, category, operation, jsonRoute, method != "GET" || strings.HasSuffix(path, "/unsubscribe")})
	}
	if m.demo != nil {
		handler = m.demo.wrap(pattern, handler)
	}
	m.ServeMux.Handle(pattern, handler)
}

func (m *developerMux) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.EscapedPath()
	parts := strings.Split(strings.TrimPrefix(path, "/api/v1/"), "/")
	if len(parts) > 0 && parts[0] == "public" {
		parts = parts[1:]
	}
	if !strings.HasPrefix(path, "/api/v1/") || len(parts) < 2 || parts[0] != "spaces" || (len(parts) > 2 && parts[2] == "dev-tools") {
		m.ServeMux.ServeHTTP(w, r)
		return
	}
	space, err := url.PathUnescape(parts[1])
	if err != nil {
		space = parts[1]
	}
	start := time.Now()
	response := &statusWriter{ResponseWriter: w, status: 200}
	defer func() {
		failure := recover()
		if failure != nil {
			response.status = 500
		}
		m.mu.Lock()
		m.sequence++
		row := developerRequest{m.sequence, r.Method, path, response.status, float64(time.Since(start).Microseconds()) / 1000, start.UTC(), space}
		if len(m.requests) < 5000 {
			m.requests = append(m.requests, row)
		} else {
			m.requests[m.requestHead] = row
			m.requestHead = (m.requestHead + 1) % len(m.requests)
		}
		m.mu.Unlock()
		if failure != nil {
			panic(failure)
		}
	}()
	m.ServeMux.ServeHTTP(response, r)
}

func categoryPrefix(name string) string {
	if index := strings.Index(name, "(*"); index >= 0 {
		if end := strings.Index(name[index+2:], "Handler"); end >= 0 {
			prefix := name[index+2 : index+2+end]
			return strings.ToLower(prefix[:1]) + prefix[1:]
		}
	}
	return ""
}
func routeCategory(path string) string {
	if path == "/health" || strings.HasSuffix(path, "/runtime") {
		return "System"
	}
	if strings.HasPrefix(path, "/uploads/") {
		return "Uploads"
	}
	parts := strings.Split(strings.TrimPrefix(path, "/api/v1/"), "/")
	if parts[0] == "public" {
		return "Public"
	}
	if parts[0] == "spaces" && len(parts) > 2 {
		parts = parts[2:]
	}
	if len(parts) == 0 || parts[0] == "{space}" {
		return "Spaces"
	}
	return strings.ToUpper(parts[0][:1]) + strings.ReplaceAll(parts[0][1:], "-", " ")
}

type statusWriter struct {
	http.ResponseWriter
	status int
	wrote  bool
}

func (w *statusWriter) WriteHeader(status int) {
	if !w.wrote {
		w.status = status
		w.wrote = true
		w.ResponseWriter.WriteHeader(status)
	}
}
func (w *statusWriter) Write(data []byte) (int, error) {
	if !w.wrote {
		w.WriteHeader(200)
	}
	return w.ResponseWriter.Write(data)
}
func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (m *developerMux) mountDeveloperTools(authService *auth.Service, permissionService *permissions.Service) error {
	var graph http.HandlerFunc
	m.HandleFunc("POST /api/v1/graphql", func(w http.ResponseWriter, r *http.Request) { graph(w, r) })
	m.HandleFunc("GET /api/v1/spaces/{space}/dev-tools/apis", api.DeveloperAccess(authService, permissionService, false, func(w http.ResponseWriter, r *http.Request) {
		respond.JSON(w, 200, map[string]any{"endpoints": m.routes})
	}))
	m.HandleFunc("GET /api/v1/spaces/{space}/dev-tools/requests", api.DeveloperAccess(authService, permissionService, true, m.listRequests))
	var err error
	graph, err = m.graphqlHandler()
	if err != nil {
		return fmt.Errorf("build GraphQL schema: %w", err)
	}
	return nil
}
func (m *developerMux) listRequests(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	limit, _ := strconv.Atoi(q.Get("limit"))
	page = max(1, page)
	if limit < 1 {
		limit = 25
	}
	limit = min(limit, 100)
	search := strings.ToLower(strings.TrimSpace(q.Get("search")))
	rows := []developerRequest{}
	m.mu.Lock()
	for offset := 0; offset < len(m.requests); offset++ {
		row := m.requests[(m.requestHead+len(m.requests)-1-offset)%len(m.requests)]
		if row.space != r.PathValue("space") || (q.Get("method") != "" && row.Method != q.Get("method")) || (search != "" && !strings.Contains(strings.ToLower(row.Path), search)) {
			continue
		}
		group := q.Get("status")
		if group != "" && strconv.Itoa(row.Status/100) != group {
			continue
		}
		rows = append(rows, row)
	}
	m.mu.Unlock()
	total := len(rows)
	page = min(page, max(1, (total+limit-1)/limit))
	start := min(total, (page-1)*limit)
	respond.JSON(w, 200, map[string]any{"logs": rows[start:min(total, start+limit)], "total": total, "page": page, "limit": limit, "capacity": 5000, "started_at": m.started.UTC()})
}

// Stable ordering also makes the operation catalog straightforward to compare in tests.
func (m *developerMux) sortedRoutes() []apiRoute {
	routes := append([]apiRoute(nil), m.routes...)
	sort.Slice(routes, func(i, j int) bool { return routes[i].Operation < routes[j].Operation })
	return routes
}
