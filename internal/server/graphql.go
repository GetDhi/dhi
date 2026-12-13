package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"time"

	"dhi/internal/respond"
	"github.com/graphql-go/graphql"
	"github.com/graphql-go/graphql/gqlerrors"
	"github.com/graphql-go/graphql/language/ast"
	"github.com/graphql-go/graphql/language/parser"
	"github.com/graphql-go/graphql/language/visitor"
)

type graphRequestKey struct{}
type graphRequest struct {
	request *http.Request
	mu      sync.Mutex
	cookies []string
	calls   int
}

func jsonLiteral(value ast.Value) any {
	switch value := value.(type) {
	case *ast.StringValue:
		return value.Value
	case *ast.BooleanValue:
		return value.Value
	case *ast.IntValue:
		var v any
		_ = json.Unmarshal([]byte(value.Value), &v)
		return v
	case *ast.FloatValue:
		var v any
		_ = json.Unmarshal([]byte(value.Value), &v)
		return v
	case *ast.ListValue:
		values := []any{}
		for _, v := range value.Values {
			values = append(values, jsonLiteral(v))
		}
		return values
	case *ast.ObjectValue:
		values := map[string]any{}
		for _, v := range value.Fields {
			values[v.Name.Value] = jsonLiteral(v.Value)
		}
		return values
	}
	return nil
}

// Build operations from the actual registered handlers. This keeps REST and GraphQL
// validation, field redaction, collection scopes, API-key restrictions and MFA identical.
func (m *developerMux) graphqlHandler() (http.HandlerFunc, error) {
	jsonType := graphql.NewScalar(graphql.ScalarConfig{Name: "JSON", Description: "A JSON value, including schema-defined content fields.", Serialize: func(v any) any { return v }, ParseValue: func(v any) any { return v }, ParseLiteral: jsonLiteral})
	responseType := graphql.NewObject(graphql.ObjectConfig{Name: "APIResponse", Fields: graphql.Fields{
		"status": &graphql.Field{Type: graphql.NewNonNull(graphql.Int)},
		"body":   &graphql.Field{Type: jsonType},
	}})
	queries, mutations := graphql.Fields{}, graphql.Fields{}
	for _, route := range m.sortedRoutes() {
		if !route.GraphQL {
			continue
		}
		route := route
		args := graphql.FieldConfigArgument{"query": &graphql.ArgumentConfig{Type: jsonType, Description: "REST query parameters, including search, filters, page and limit."}}
		for _, match := range pathParameter.FindAllStringSubmatch(route.Path, -1) {
			args[match[1]] = &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.String)}
		}
		if route.Method != "GET" {
			args["input"] = &graphql.ArgumentConfig{Type: jsonType, Description: "REST JSON request body."}
		}
		field := &graphql.Field{Type: responseType, Description: route.Method + " " + route.Path, Args: args, Resolve: func(p graphql.ResolveParams) (any, error) {
			return m.resolveGraphRoute(p.Context, p.Args, route)
		}}
		if !route.Mutation {
			queries[route.Operation] = field
		} else {
			mutations[route.Operation] = field
		}
	}
	addContentGraph(queries, jsonType, m)
	schema, err := graphql.NewSchema(graphql.SchemaConfig{Query: graphql.NewObject(graphql.ObjectConfig{Name: "Query", Fields: queries}), Mutation: graphql.NewObject(graphql.ObjectConfig{Name: "Mutation", Fields: mutations})})
	if err != nil {
		return nil, err
	}
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		contentType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if contentType != "application/json" {
			respond.Error(w, 415, "use Content-Type: application/json")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 256<<10)
		var input struct {
			Query         string         `json:"query"`
			Variables     map[string]any `json:"variables"`
			OperationName string         `json:"operationName"`
		}
		decoder := json.NewDecoder(r.Body)
		if err := decoder.Decode(&input); err != nil {
			respond.Error(w, 400, "provide a GraphQL query and variables as a JSON object")
			return
		}
		if decoder.Decode(&struct{}{}) != io.EOF {
			respond.Error(w, 400, "provide a single JSON request object")
			return
		}
		if strings.TrimSpace(input.Query) == "" || len(input.Query) > 64<<10 {
			respond.Error(w, 400, "query must contain between 1 and 65536 bytes")
			return
		}
		document, parseErr := parser.Parse(parser.ParseParams{Source: input.Query})
		if parseErr != nil {
			respond.JSON(w, 200, map[string]any{"errors": gqlerrors.FormatErrors(parseErr)})
			return
		}
		fields, depth := 0, 0
		visitor.Visit(document, &visitor.VisitorOptions{Enter: func(p visitor.VisitFuncParams) (string, interface{}) {
			if _, ok := p.Node.(*ast.Field); ok {
				fields++
				depth = max(depth, len(p.Ancestors))
			}
			return visitor.ActionNoChange, nil
		}}, nil)
		if fields > 500 || depth > 40 {
			respond.Error(w, 400, "query exceeds the field or depth limit")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		state := &graphRequest{request: r}
		result := graphql.Do(graphql.Params{Schema: schema, RequestString: input.Query, VariableValues: input.Variables, OperationName: input.OperationName, Context: context.WithValue(ctx, graphRequestKey{}, state)})
		state.mu.Lock()
		for _, cookie := range state.cookies {
			w.Header().Add("Set-Cookie", cookie)
		}
		state.mu.Unlock()
		respond.JSON(w, 200, result)
	}, nil
}

// Handler recovery runs inside the executor goroutine, preserving the HTTP server's
// panic boundary even when a handler fails before it writes a response.
func dispatchGraphQL(handler http.Handler, w http.ResponseWriter, r *http.Request) (err error) {
	defer func() {
		if recover() != nil {
			err = errors.New("internal server error")
		}
	}()
	handler.ServeHTTP(w, r)
	return nil
}

func (m *developerMux) resolveGraphRoute(ctx context.Context, args map[string]any, route apiRoute) (any, error) {
	state := ctx.Value(graphRequestKey{}).(*graphRequest)
	state.mu.Lock()
	state.calls++
	calls := state.calls
	state.mu.Unlock()
	if calls > 50 {
		return nil, errors.New("at most 50 operations may execute per request")
	}
	path := route.Path
	for _, match := range pathParameter.FindAllStringSubmatch(path, -1) {
		value := args[match[1]].(string)
		if value == "" || strings.ContainsAny(value, "/\\") || value == "." || value == ".." {
			return nil, fmt.Errorf("invalid %s", match[1])
		}
		path = strings.ReplaceAll(path, match[0], url.PathEscape(value))
	}
	parameters := url.Values{}
	if raw, exists := args["query"]; exists && raw != nil {
		values, ok := raw.(map[string]any)
		if !ok {
			return nil, errors.New("query must be a JSON object")
		}
		for k, v := range values {
			if list, ok := v.([]any); ok {
				for _, item := range list {
					parameters.Add(k, fmt.Sprint(item))
				}
			} else {
				parameters.Set(k, fmt.Sprint(v))
			}
		}
	}
	body, err := json.Marshal(args["input"])
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequestWithContext(ctx, route.Method, path+"?"+parameters.Encode(), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	request.Header = state.request.Header.Clone()
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")
	request.Header.Del("Content-Length")
	request.TLS = state.request.TLS
	request.Host = state.request.Host
	request.RemoteAddr = state.request.RemoteAddr
	response := httptest.NewRecorder()
	if err := dispatchGraphQL(m, response, request); err != nil {
		return nil, err
	}
	state.mu.Lock()
	state.cookies = append(state.cookies, response.Header().Values("Set-Cookie")...)
	state.mu.Unlock()
	var payload any
	if len(response.Body.Bytes()) > 0 {
		if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
			return nil, errors.New("this response is not JSON; use REST")
		}
	}
	// Failed HTTP operations become field errors; successful siblings can still return data.
	if response.Code >= 400 {
		message := http.StatusText(response.Code)
		if value, ok := payload.(map[string]any); ok {
			if msg, ok := value["error"].(string); ok {
				message = msg
			}
		}
		return nil, fmt.Errorf("HTTP %d: %s", response.Code, message)
	}
	return map[string]any{"status": response.Code, "body": payload}, nil
}
