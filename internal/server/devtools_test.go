package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"dhi/internal/config"
	"dhi/internal/respond"
)

func graphCall(t *testing.T, handler http.Handler, query string, variables map[string]any) (int, map[string]any, http.Header) {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"query": query, "variables": variables})
	request := httptest.NewRequest("POST", "/api/v1/graphql", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer test-key")
	request.Header.Set("Cookie", "session=example")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	var result map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatalf("invalid JSON %s: %v", response.Body.String(), err)
	}
	return response.Code, result, response.Header()
}

func TestDeveloperCatalogAndGraphQLCoverage(t *testing.T) {
	cfg := config.Default()
	cfg.Extensions.LocalDir = t.TempDir()
	router, err := NewRouter(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	if err != nil {
		t.Fatal(err)
	}
	_, result, _ := graphCall(t, router, `{ __schema { queryType { fields { name description } } mutationType { fields { name description } } } }`, nil)
	if result["errors"] != nil {
		t.Fatal(result)
	}
	schema := result["data"].(map[string]any)["__schema"].(map[string]any)
	count := 0
	for _, kind := range []string{"queryType", "mutationType"} {
		fields := schema[kind].(map[string]any)["fields"].([]any)
		for _, raw := range fields {
			field := raw.(map[string]any)
			description := field["description"].(string)
			if strings.Contains(description, "/api/") && !strings.Contains(description, "/api/v1/") {
				t.Fatal("unversioned API", description)
			}
			if strings.Contains(description, "/graphql") {
				t.Fatal("recursive GraphQL operation", description)
			}
			count++
		}
	}
	if count < 130 {
		t.Fatalf("only %d GraphQL operations; expected the complete registered JSON API", count)
	}
	for _, path := range []string{"/api/v1/spaces/demo/dev-tools/apis", "/api/v1/spaces/demo/dev-tools/requests"} {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest("GET", path, nil))
		if response.Code != 401 {
			t.Fatalf("%s returned %d: %s", path, response.Code, response.Body.String())
		}
	}
	_, result, _ = graphCall(t, router, `{ schemaListSpaces { status body } }`, nil)
	if !strings.Contains(fmt.Sprint(result["errors"]), "HTTP 401") {
		t.Fatal("GraphQL bypassed authentication", result)
	}
}

func TestGraphQLDispatchAndValidation(t *testing.T) {
	mux := newDeveloperMux()
	// Anonymous handlers use names based on their registered route.
	mux.HandleFunc("GET /api/v1/spaces/{space}/content/{collection}", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-key" || r.Header.Get("Cookie") != "session=example" {
			t.Error("credentials were lost")
		}
		respond.JSON(w, 200, map[string]any{"space": r.PathValue("space"), "collection": r.PathValue("collection"), "query": r.URL.Query()})
	})
	mux.HandleFunc("POST /api/v1/spaces/{space}/content/{collection}", func(w http.ResponseWriter, r *http.Request) {
		var body any
		_ = json.NewDecoder(r.Body).Decode(&body)
		http.SetCookie(w, &http.Cookie{Name: "session", Value: "updated"})
		respond.JSON(w, 201, map[string]any{"input": body})
	})
	handler, err := mux.graphqlHandler()
	if err != nil {
		t.Fatal(err)
	}
	get, post := "", ""
	for _, route := range mux.routes {
		if route.Method == "GET" {
			get = route.Operation
		} else {
			post = route.Operation
		}
	}
	query := fmt.Sprintf(`query Example($space: String!, $query: JSON) { result: %s(space: $space, collection: "posts", query: $query) { status body } }`, get)
	_, result, _ := graphCall(t, handler, query, map[string]any{"space": "demo", "query": map[string]any{"page": 2, "search": "hello & world", "status": []any{"draft", "published"}}})
	if result["errors"] != nil {
		t.Fatal(result)
	}
	response := result["data"].(map[string]any)["result"].(map[string]any)
	body := response["body"].(map[string]any)
	values := body["query"].(map[string]any)
	if body["space"] != "demo" || values["search"].([]any)[0] != "hello & world" || len(values["status"].([]any)) != 2 {
		t.Fatal(body)
	}
	_, result, headers := graphCall(t, handler, fmt.Sprintf(`mutation { %s(space:"demo", collection:"posts", input:{data:{title:"Example", visible:true, count:3, tags:["one","two"]}}) { status body } }`, post), nil)
	if result["errors"] != nil || !strings.Contains(headers.Get("Set-Cookie"), "session=updated") {
		t.Fatal(result, headers)
	}
	response = result["data"].(map[string]any)[post].(map[string]any)
	if response["status"] != float64(201) {
		t.Fatal(response)
	}
	for _, invalid := range []string{`{ unknownField }`, fmt.Sprintf(`{ %s(space:"../another", collection:"posts") { status } }`, get), fmt.Sprintf(`{ %s(space:"demo",collection:"posts",query:[]) {status} }`, get)} {
		_, result, _ = graphCall(t, handler, invalid, nil)
		if result["errors"] == nil {
			t.Fatal("invalid query accepted", invalid, result)
		}
	}
	// Invalid variables and absent queries produce useful HTTP errors.
	responseRecorder := httptest.NewRecorder()
	invalidVariables := httptest.NewRequest("POST", "/api/v1/graphql", strings.NewReader(`{"query":"{x}","variables":[]}`))
	invalidVariables.Header.Set("Content-Type", "application/json")
	handler(responseRecorder, invalidVariables)
	if responseRecorder.Code != 400 {
		t.Fatal(responseRecorder.Code, responseRecorder.Body.String())
	}
}

func TestRequestHistoryScopeFiltersAndBounds(t *testing.T) {
	mux := newDeveloperMux()
	mux.HandleFunc("GET /api/v1/spaces/{space}/content/{collection}", func(w http.ResponseWriter, r *http.Request) { respond.JSON(w, 200, map[string]bool{"ok": true}) })
	for _, path := range []string{"/api/v1/spaces/alpha/content/posts?secret=never-store", "/api/v1/spaces/beta/content/posts", "/api/v1/spaces/alpha/missing", "/api/v1/spaces/alpha/content/pages"} {
		mux.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", path, nil))
	}
	query := func(path string) map[string]any {
		request := httptest.NewRequest("GET", path, nil)
		request.SetPathValue("space", "alpha")
		response := httptest.NewRecorder()
		mux.listRequests(response, request)
		var data map[string]any
		_ = json.Unmarshal(response.Body.Bytes(), &data)
		if strings.Contains(response.Body.String(), "never-store") || strings.Contains(response.Body.String(), "beta") {
			t.Fatal("history leaked", response.Body.String())
		}
		return data
	}
	result := query("/requests?page=1&limit=1")
	if result["total"] != float64(3) || len(result["logs"].([]any)) != 1 {
		t.Fatal(result)
	}
	result = query("/requests?status=4")
	if result["total"] != float64(1) || result["logs"].([]any)[0].(map[string]any)["status"] != float64(404) {
		t.Fatal(result)
	}
	result = query("/requests?search=posts&page=99999999999999999&limit=1")
	if result["page"] != float64(1) || result["total"] != float64(1) {
		t.Fatal(result)
	}
	result = query("/requests?method=POST")
	if result["total"] != float64(0) || len(result["logs"].([]any)) != 0 {
		t.Fatal(result)
	}
	for i := 0; i < 5005; i++ {
		mux.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/api/v1/spaces/alpha/content/posts", nil))
	}
	if len(mux.requests) != 5000 || mux.requests[0].ID <= 4 {
		t.Fatal("request retention is not bounded")
	}
	if mux.requests[0].Timestamp.Location() != time.UTC {
		t.Fatal("timestamps must be UTC instants")
	}
}

func TestGraphQLTransportAndLiveGET(t *testing.T) {
	cfg := config.Default()
	cfg.Extensions.LocalDir = t.TempDir()
	handler, err := NewRouter(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	if err != nil {
		t.Fatal(err)
	}
	_, result, _ := graphCall(t, handler, `{__schema {queryType {fields {name description}} mutationType {fields {name description}}}}`, nil)
	root := result["data"].(map[string]any)["__schema"].(map[string]any)
	found := false
	for _, kind := range []string{"queryType", "mutationType"} {
		for _, value := range root[kind].(map[string]any)["fields"].([]any) {
			field := value.(map[string]any)
			if strings.HasSuffix(fmt.Sprint(field["description"]), "/newsletter/unsubscribe") {
				found = true
				if kind != "mutationType" {
					t.Fatal("unsubscribe changes state and must be a mutation")
				}
			}
		}
	}
	if !found {
		t.Fatal("unsubscribe is missing")
	}
	for _, test := range []struct {
		body, contentType string
		status            int
	}{
		{`{"query":"{__typename}"}`, "text/plain", 415},
		{`{"query":"{__typename}"} {}`, "application/json", 400},
		{`{"query":"query {`, "application/json", 400},
		{`{"query":"{notImplemented}"}`, "application/json", 200},
	} {
		request := httptest.NewRequest("POST", "/api/v1/graphql", strings.NewReader(test.body))
		request.Header.Set("Content-Type", test.contentType)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != test.status {
			t.Fatalf("%s = %d: %s", test.body, response.Code, response.Body.String())
		}
	}
}
