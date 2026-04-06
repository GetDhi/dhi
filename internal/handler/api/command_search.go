package api

import (
	"database/sql"
	"fmt"
	"net/http"
	"strings"

	"dhi/internal/auth"
	"dhi/internal/content"
	"dhi/internal/permissions"
	"dhi/internal/respond"
)

type CommandSearchHandler struct {
	db          *sql.DB
	auth        *auth.Service
	content     *content.Service
	permissions *permissions.Service
}

type commandSearchCollection struct {
	Name  string `json:"name"`
	Label string `json:"label"`
}

type commandSearchAsset struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type commandSearchMember struct {
	UserID      string `json:"user_id"`
	Name        string `json:"name"`
	Email       string `json:"email"`
	Role        string `json:"role"`
	Description string `json:"description"`
}

type commandSearchRole struct {
	Name        string `json:"name"`
	Label       string `json:"label"`
	Description string `json:"description"`
}

type commandSearchAPIKey struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Role        string `json:"role"`
	Description string `json:"description"`
}

type commandSearchWebhook struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type commandSearchFlow struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

func NewCommandSearchHandler(db *sql.DB, authService *auth.Service, contentService *content.Service, permissionsService *permissions.Service) *CommandSearchHandler {
	return &CommandSearchHandler{
		db:          db,
		auth:        authService,
		content:     contentService,
		permissions: permissionsService,
	}
}

func (h *CommandSearchHandler) Search(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if !access.Capabilities.ReadAdmin {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}

	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if len(query) < 2 {
		respond.JSON(w, http.StatusOK, map[string]any{
			"entries":     []content.SearchResult{},
			"collections": []commandSearchCollection{},
			"assets":      []commandSearchAsset{},
			"members":     []commandSearchMember{},
			"roles":       []commandSearchRole{},
			"api_keys":    []commandSearchAPIKey{},
			"webhooks":    []commandSearchWebhook{},
			"flows":       []commandSearchFlow{},
		})
		return
	}

	entries, err := h.content.SearchEntries(r.Context(), access.UserID, r.PathValue("space"), query, 6, access.Role, access.AllowedCollections)
	if err != nil {
		respond.Error(w, statusForContentError(err), "failed to search content")
		return
	}

	collections, err := h.searchCollections(r, access, query)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to search collections")
		return
	}

	assets, err := h.searchAssets(r, access, query)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to search assets")
		return
	}
	members, err := h.searchMembers(r, access, query)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to search members")
		return
	}
	roles, err := h.searchRoles(r, access, query)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to search roles")
		return
	}
	apiKeys, err := h.searchAPIKeys(r, access, query)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to search api keys")
		return
	}
	webhooks, err := h.searchWebhooks(r, access, query)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to search webhooks")
		return
	}
	flows, err := h.searchFlows(r, access, query)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to search flows")
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"entries":     entries,
		"collections": collections,
		"assets":      assets,
		"members":     members,
		"roles":       roles,
		"api_keys":    apiKeys,
		"webhooks":    webhooks,
		"flows":       flows,
	})
}

func (h *CommandSearchHandler) searchCollections(r *http.Request, access permissions.SpaceAccess, query string) ([]commandSearchCollection, error) {
	if !access.Capabilities.ReadAdmin {
		return []commandSearchCollection{}, nil
	}
	roleDef, err := h.permissions.ResolveRoleDefinition(r.Context(), access.SpaceID, access.Role)
	if err != nil {
		return nil, err
	}
	rows, err := h.db.QueryContext(r.Context(), `
SELECT name, label
FROM collections
WHERE space_id = $1
  AND (name ILIKE $2 OR label ILIKE $2)
ORDER BY label ASC, name ASC
LIMIT 6;
`, access.SpaceID, likePattern(query))
	if err != nil {
		return nil, fmt.Errorf("query collections: %w", err)
	}
	defer rows.Close()

	items := []commandSearchCollection{}
	for rows.Next() {
		var item commandSearchCollection
		if err := rows.Scan(&item.Name, &item.Label); err != nil {
			return nil, fmt.Errorf("scan collections: %w", err)
		}
		if !permissions.CollectionActionAllowed(roleDef, item.Name, "read") || !access.AllowsCollection(item.Name) {
			continue
		}
		if strings.TrimSpace(item.Label) == "" {
			item.Label = item.Name
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (h *CommandSearchHandler) searchAssets(r *http.Request, access permissions.SpaceAccess, query string) ([]commandSearchAsset, error) {
	if !access.Capabilities.ReadAdmin {
		return []commandSearchAsset{}, nil
	}
	rows, err := h.db.QueryContext(r.Context(), `
SELECT id, COALESCE(original_name, filename), COALESCE(folder_path, '')
FROM assets
WHERE space_id = $1
  AND (
    filename ILIKE $2 OR
    COALESCE(original_name, '') ILIKE $2 OR
    COALESCE(alt_text, '') ILIKE $2 OR
    COALESCE(folder_path, '') ILIKE $2
  )
ORDER BY created_at DESC
LIMIT 6;
`, access.SpaceID, likePattern(query))
	if err != nil {
		return nil, fmt.Errorf("query assets: %w", err)
	}
	defer rows.Close()

	items := []commandSearchAsset{}
	for rows.Next() {
		var item commandSearchAsset
		if err := rows.Scan(&item.ID, &item.Name, &item.Description); err != nil {
			return nil, fmt.Errorf("scan assets: %w", err)
		}
		if strings.TrimSpace(item.Description) != "" {
			item.Description = "Media · " + item.Description
		} else {
			item.Description = "Media asset"
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (h *CommandSearchHandler) searchMembers(r *http.Request, access permissions.SpaceAccess, query string) ([]commandSearchMember, error) {
	if !access.Capabilities.ManageMembers {
		return []commandSearchMember{}, nil
	}
	rows, err := h.db.QueryContext(r.Context(), `
SELECT u.id, u.name, u.email, sm.role
FROM space_members sm
JOIN users u ON u.id = sm.user_id
WHERE sm.space_id = $1
  AND (
    COALESCE(u.name, '') ILIKE $2 OR
    u.email ILIKE $2 OR
    sm.role ILIKE $2
  )
ORDER BY sm.joined_at ASC
LIMIT 6;
`, access.SpaceID, likePattern(query))
	if err != nil {
		return nil, fmt.Errorf("query members: %w", err)
	}
	defer rows.Close()

	items := []commandSearchMember{}
	for rows.Next() {
		var item commandSearchMember
		if err := rows.Scan(&item.UserID, &item.Name, &item.Email, &item.Role); err != nil {
			return nil, fmt.Errorf("scan members: %w", err)
		}
		item.Description = fmt.Sprintf("%s · %s", item.Email, item.Role)
		items = append(items, item)
	}
	return items, rows.Err()
}

func (h *CommandSearchHandler) searchRoles(r *http.Request, access permissions.SpaceAccess, query string) ([]commandSearchRole, error) {
	if !access.Capabilities.ManageRoles {
		return []commandSearchRole{}, nil
	}
	rows, err := h.db.QueryContext(r.Context(), `
SELECT name, label, description
FROM roles
WHERE space_id = $1
  AND (
    name ILIKE $2 OR
    label ILIKE $2 OR
    COALESCE(description, '') ILIKE $2
  )
ORDER BY is_system DESC, label ASC, name ASC
LIMIT 6;
`, access.SpaceID, likePattern(query))
	if err != nil {
		return nil, fmt.Errorf("query roles: %w", err)
	}
	defer rows.Close()

	items := []commandSearchRole{}
	for rows.Next() {
		var item commandSearchRole
		if err := rows.Scan(&item.Name, &item.Label, &item.Description); err != nil {
			return nil, fmt.Errorf("scan roles: %w", err)
		}
		if strings.TrimSpace(item.Label) == "" {
			item.Label = item.Name
		}
		if strings.TrimSpace(item.Description) == "" {
			item.Description = "Role and permission profile"
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (h *CommandSearchHandler) searchAPIKeys(r *http.Request, access permissions.SpaceAccess, query string) ([]commandSearchAPIKey, error) {
	if !access.Capabilities.ManageAPIKeys {
		return []commandSearchAPIKey{}, nil
	}
	rows, err := h.db.QueryContext(r.Context(), `
SELECT id, name, role
FROM api_keys
WHERE space_id = $1
  AND revoked_at IS NULL
  AND (
    name ILIKE $2 OR
    role ILIKE $2
  )
ORDER BY created_at DESC
LIMIT 6;
`, access.SpaceID, likePattern(query))
	if err != nil {
		return nil, fmt.Errorf("query api keys: %w", err)
	}
	defer rows.Close()

	items := []commandSearchAPIKey{}
	for rows.Next() {
		var item commandSearchAPIKey
		if err := rows.Scan(&item.ID, &item.Name, &item.Role); err != nil {
			return nil, fmt.Errorf("scan api keys: %w", err)
		}
		item.Description = "API key · " + item.Role
		items = append(items, item)
	}
	return items, rows.Err()
}

func (h *CommandSearchHandler) searchWebhooks(r *http.Request, access permissions.SpaceAccess, query string) ([]commandSearchWebhook, error) {
	if !access.Capabilities.ManageAutomation {
		return []commandSearchWebhook{}, nil
	}
	rows, err := h.db.QueryContext(r.Context(), `
SELECT id, name, url
FROM webhooks
WHERE space_id = $1
  AND (
    name ILIKE $2 OR
    url ILIKE $2
  )
ORDER BY created_at DESC
LIMIT 6;
`, access.SpaceID, likePattern(query))
	if err != nil {
		return nil, fmt.Errorf("query webhooks: %w", err)
	}
	defer rows.Close()

	items := []commandSearchWebhook{}
	for rows.Next() {
		var item commandSearchWebhook
		if err := rows.Scan(&item.ID, &item.Name, &item.Description); err != nil {
			return nil, fmt.Errorf("scan webhooks: %w", err)
		}
		item.Description = "Webhook · " + item.Description
		items = append(items, item)
	}
	return items, rows.Err()
}

func (h *CommandSearchHandler) searchFlows(r *http.Request, access permissions.SpaceAccess, query string) ([]commandSearchFlow, error) {
	if !access.Capabilities.ManageAutomation {
		return []commandSearchFlow{}, nil
	}
	rows, err := h.db.QueryContext(r.Context(), `
SELECT id, name, trigger_type
FROM flows
WHERE space_id = $1
  AND (
    name ILIKE $2 OR
    trigger_type ILIKE $2
  )
ORDER BY created_at DESC
LIMIT 6;
`, access.SpaceID, likePattern(query))
	if err != nil {
		return nil, fmt.Errorf("query flows: %w", err)
	}
	defer rows.Close()

	items := []commandSearchFlow{}
	for rows.Next() {
		var item commandSearchFlow
		if err := rows.Scan(&item.ID, &item.Name, &item.Description); err != nil {
			return nil, fmt.Errorf("scan flows: %w", err)
		}
		item.Description = "Flow · " + item.Description
		items = append(items, item)
	}
	return items, rows.Err()
}

func likePattern(query string) string {
	return "%" + strings.TrimSpace(query) + "%"
}
