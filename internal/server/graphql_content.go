package server

import (
	"context"
	"errors"
	"net/url"

	"github.com/graphql-go/graphql"
)

// Core content also has a navigable graph. The generated operation fields cover
// the rest of the JSON API without duplicating its validation and permissions.
func addContentGraph(queries graphql.Fields, jsonType *graphql.Scalar, mux *developerMux) {
	call := func(ctx context.Context, operation string, args map[string]any, key string) (any, error) {
		for _, route := range mux.routes {
			if route.Operation != operation {
				continue
			}
			result, err := mux.resolveGraphRoute(ctx, args, route)
			if err != nil {
				return nil, err
			}
			response := result.(map[string]any)
			body, ok := response["body"].(map[string]any)
			if !ok {
				return nil, errors.New("unexpected content API response")
			}
			if key == "" {
				return body, nil
			}
			return body[key], nil
		}
		return nil, errors.New("content operation is unavailable")
	}
	stringFields := func(names ...string) graphql.Fields {
		fields := graphql.Fields{}
		for _, name := range names {
			fields[name] = &graphql.Field{Type: graphql.String}
		}
		return fields
	}
	entryFields := stringFields("id", "slug", "status", "locale", "translation_key", "created_at", "updated_at", "published_at", "scheduled_at")
	entryFields["data"] = &graphql.Field{Type: jsonType, Description: "Content fields visible to the current role."}
	entryFields["current_version"] = &graphql.Field{Type: graphql.Int}
	entryType := graphql.NewObject(graphql.ObjectConfig{Name: "Entry", Fields: entryFields})
	pageType := graphql.NewObject(graphql.ObjectConfig{Name: "EntryPage", Fields: graphql.Fields{
		"entries": &graphql.Field{Type: graphql.NewList(entryType)},
		"total":   &graphql.Field{Type: graphql.Int}, "page": &graphql.Field{Type: graphql.Int}, "limit": &graphql.Field{Type: graphql.Int},
		"active_locale": &graphql.Field{Type: graphql.String}, "default_locale": &graphql.Field{Type: graphql.String}, "available_locales": &graphql.Field{Type: graphql.NewList(graphql.String)},
	}})
	schemaFieldType := graphql.NewObject(graphql.ObjectConfig{Name: "CollectionField", Fields: func() graphql.Fields {
		fields := stringFields("name", "label", "type")
		fields["required"] = &graphql.Field{Type: graphql.Boolean}
		return fields
	}()})
	schemaType := graphql.NewObject(graphql.ObjectConfig{Name: "CollectionSchema", Fields: graphql.Fields{"fields": &graphql.Field{Type: graphql.NewList(schemaFieldType)}}})
	collectionFields := stringFields("id", "name", "label", "created_at", "updated_at")
	collectionFields["schema"] = &graphql.Field{Type: schemaType}
	collectionFields["entries"] = &graphql.Field{Type: pageType, Args: graphql.FieldConfigArgument{"query": &graphql.ArgumentConfig{Type: jsonType}}, Resolve: func(p graphql.ResolveParams) (any, error) {
		source := p.Source.(map[string]any)
		return call(p.Context, "contentListEntries", map[string]any{"space": source["_space"], "collection": source["name"], "query": p.Args["query"]}, "")
	}}
	collectionFields["entry"] = &graphql.Field{Type: entryType, Args: graphql.FieldConfigArgument{"id": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.String)}}, Resolve: func(p graphql.ResolveParams) (any, error) {
		source := p.Source.(map[string]any)
		return call(p.Context, "contentGetEntry", map[string]any{"space": source["_space"], "collection": source["name"], "entry": p.Args["id"]}, "entry")
	}}
	collectionType := graphql.NewObject(graphql.ObjectConfig{Name: "Collection", Fields: collectionFields})
	spaceFields := stringFields("id", "slug", "name", "description", "role", "created_at", "updated_at")
	spaceFields["collections"] = &graphql.Field{Type: graphql.NewList(collectionType), Resolve: func(p graphql.ResolveParams) (any, error) {
		source := p.Source.(map[string]any)
		space := source["slug"].(string)
		result, err := call(p.Context, "schemaListCollections", map[string]any{"space": space}, "collections")
		if err != nil {
			return nil, err
		}
		if collections, ok := result.([]any); ok {
			for _, value := range collections {
				if collection, ok := value.(map[string]any); ok {
					collection["_space"] = space
				}
			}
		}
		return result, nil
	}}
	spaceFields["collection"] = &graphql.Field{Type: collectionType, Args: graphql.FieldConfigArgument{"name": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.String)}}, Resolve: func(p graphql.ResolveParams) (any, error) {
		source := p.Source.(map[string]any)
		space := source["slug"].(string)
		result, err := call(p.Context, "schemaGetCollection", map[string]any{"space": space, "collection": p.Args["name"]}, "collection")
		if err != nil {
			return nil, err
		}
		if collection, ok := result.(map[string]any); ok {
			collection["_space"] = space
		}
		return result, nil
	}}
	spaceType := graphql.NewObject(graphql.ObjectConfig{Name: "Space", Fields: spaceFields})
	queries["spaces"] = &graphql.Field{Type: graphql.NewList(spaceType), Description: "Spaces accessible to the signed-in user.", Resolve: func(p graphql.ResolveParams) (any, error) {
		return call(p.Context, "schemaListSpaces", map[string]any{}, "spaces")
	}}
	queries["space"] = &graphql.Field{Type: spaceType, Description: "A space with collections and paginated entries, using current role and field permissions.", Args: graphql.FieldConfigArgument{"slug": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.String)}}, Resolve: func(p graphql.ResolveParams) (any, error) {
		// Keep identifiers as single path segments, just like generated operations.
		slug := p.Args["slug"].(string)
		if _, err := url.PathUnescape(slug); err != nil {
			return nil, errors.New("invalid space slug")
		}
		return call(p.Context, "schemaGetSpace", map[string]any{"space": slug}, "space")
	}}
}
