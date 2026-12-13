package api

import (
	"errors"
	"net"
	"net/http"
	"strconv"
	"strings"

	"dhi/internal/auth"
	"dhi/internal/content"
	"dhi/internal/database"
	"dhi/internal/forms"
	"dhi/internal/permissions"
	"dhi/internal/respond"
)

type FormsHandler struct {
	auth        *auth.Service
	forms       *forms.Service
	permissions *permissions.Service
}

func NewFormsHandler(authService *auth.Service, formsService *forms.Service, permissionsService *permissions.Service) *FormsHandler {
	return &FormsHandler{
		auth:        authService,
		forms:       formsService,
		permissions: permissionsService,
	}
}

func (h *FormsHandler) ListDefinitions(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if !access.Capabilities.ReadAdmin {
		respond.Error(w, http.StatusForbidden, "forms access denied")
		return
	}
	roleDef := h.resolveRoleDefinition(r, access)

	items, err := h.forms.ListDefinitions(r.Context(), access.UserID, r.PathValue("space"))
	if err != nil {
		respond.Error(w, statusForFormsError(err), "failed to load forms")
		return
	}

	filtered := make([]forms.Definition, 0, len(items))
	for _, item := range items {
		if access.AllowsCollection(item.CollectionName) && allowsFormCollectionRead(roleDef, item.CollectionName) {
			filtered = append(filtered, item)
		}
	}
	respond.JSON(w, http.StatusOK, map[string]any{"forms": filtered})
}

func (h *FormsHandler) CreateForm(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.Capabilities.ManageCollections {
		respond.Error(w, http.StatusForbidden, "forms access denied")
		return
	}

	var input forms.CreateFormInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if len(access.AllowedCollections) > 0 && !access.AllowsCollection(strings.TrimSpace(input.CollectionName)) {
		respond.Error(w, http.StatusForbidden, "forms access denied")
		return
	}
	roleDef := h.resolveRoleDefinition(r, access)
	if !permissions.CollectionActionAllowed(roleDef, input.CollectionName, "create") &&
		!permissions.CollectionActionAllowed(roleDef, input.CollectionName, "update") {
		respond.Error(w, http.StatusForbidden, "forms access denied")
		return
	}

	form, err := h.forms.CreateForm(r.Context(), access.UserID, r.PathValue("space"), input)
	if err != nil {
		respond.Error(w, statusForFormsError(err), err.Error())
		return
	}
	respond.JSON(w, http.StatusCreated, map[string]any{"form": form})
}

func (h *FormsHandler) UpdateConfig(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.Capabilities.ManageCollections || !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "forms access denied")
		return
	}
	roleDef := h.resolveRoleDefinition(r, access)
	if !permissions.CollectionActionAllowed(roleDef, r.PathValue("collection"), "update") {
		respond.Error(w, http.StatusForbidden, "forms access denied")
		return
	}

	var input forms.UpdateFormConfigInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	form, err := h.forms.UpdateConfig(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), input)
	if err != nil {
		respond.Error(w, statusForFormsError(err), err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"form": form})
}

func (h *FormsHandler) UpdateSchema(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.Capabilities.ManageCollections || !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "forms access denied")
		return
	}
	roleDef := h.resolveRoleDefinition(r, access)
	if !permissions.CollectionActionAllowed(roleDef, r.PathValue("collection"), "update") {
		respond.Error(w, http.StatusForbidden, "forms access denied")
		return
	}

	var input forms.UpdateFormSchemaInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	form, err := h.forms.UpdateSchema(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), input)
	if err != nil {
		respond.Error(w, statusForFormsError(err), err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"form": form})
}

func (h *FormsHandler) ListSubmissions(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if !access.Capabilities.ReadAdmin {
		respond.Error(w, http.StatusForbidden, "forms access denied")
		return
	}
	roleDef := h.resolveRoleDefinition(r, access)

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := h.forms.ListSubmissions(
		r.Context(),
		access.UserID,
		r.PathValue("space"),
		access.AllowedCollections,
		roleDef,
		r.URL.Query().Get("status"),
		r.URL.Query().Get("form"),
		page, limit,
	)
	if err != nil {
		respond.Error(w, statusForFormsError(err), "failed to load submissions")
		return
	}
	respond.JSON(w, http.StatusOK, items)
}

func (h *FormsHandler) UpdateSubmissionStatus(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.Capabilities.ManageEntries {
		respond.Error(w, http.StatusForbidden, "forms access denied")
		return
	}
	roleDef := h.resolveRoleDefinition(r, access)

	var input struct {
		Status string `json:"status"`
	}
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	submission, err := h.forms.GetSubmission(
		r.Context(),
		access.UserID,
		r.PathValue("space"),
		r.PathValue("entry"),
		access.AllowedCollections,
	)
	if err != nil {
		respond.Error(w, statusForFormsError(err), err.Error())
		return
	}
	if !permissions.CollectionActionAllowed(roleDef, submission.FormName, "update") {
		respond.Error(w, http.StatusForbidden, "forms access denied")
		return
	}

	item, err := h.forms.UpdateSubmissionStatus(
		r.Context(),
		access.UserID,
		r.PathValue("space"),
		r.PathValue("entry"),
		input.Status,
		access.AllowedCollections,
	)
	if err != nil {
		respond.Error(w, statusForFormsError(err), err.Error())
		return
	}
	item = h.forms.FilterSubmissionForRole(r.Context(), access.UserID, r.PathValue("space"), item, roleDef)
	respond.JSON(w, http.StatusOK, map[string]any{"submission": item})
}

func (h *FormsHandler) DeleteSubmission(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.Capabilities.ManageEntries {
		respond.Error(w, http.StatusForbidden, "forms access denied")
		return
	}
	roleDef := h.resolveRoleDefinition(r, access)

	submission, err := h.forms.GetSubmission(
		r.Context(),
		access.UserID,
		r.PathValue("space"),
		r.PathValue("entry"),
		access.AllowedCollections,
	)
	if err != nil {
		respond.Error(w, statusForFormsError(err), err.Error())
		return
	}
	if !permissions.CollectionActionAllowed(roleDef, submission.FormName, "delete") {
		respond.Error(w, http.StatusForbidden, "forms access denied")
		return
	}
	if err := h.forms.DeleteSubmission(
		r.Context(),
		access.UserID,
		r.PathValue("space"),
		r.PathValue("entry"),
		access.AllowedCollections,
	); err != nil {
		respond.Error(w, statusForFormsError(err), err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *FormsHandler) PublicForm(w http.ResponseWriter, r *http.Request) {
	form, err := h.forms.PublicForm(r.Context(), r.PathValue("space"), r.PathValue("collection"), requestBaseURL(r))
	if err != nil {
		respond.Error(w, statusForFormsError(err), "failed to load form")
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"form": form})
}

func (h *FormsHandler) PublicSubmit(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		respond.Error(w, http.StatusBadRequest, "failed to parse form submission")
		return
	}
	result, err := h.forms.Submit(
		r.Context(),
		r.PathValue("space"),
		r.PathValue("collection"),
		r.PostForm,
		clientIP(r),
		strings.TrimSpace(r.UserAgent()),
	)
	if err != nil {
		respond.Error(w, statusForFormsError(err), err.Error())
		return
	}
	respond.JSON(w, http.StatusCreated, map[string]any{
		"submission":      result.Entry,
		"success_message": result.SuccessMessage,
		"redirect_url":    result.RedirectURL,
	})
}

func statusForFormsError(err error) int {
	if database.UniqueFieldViolation(err) != nil {
		return http.StatusConflict
	}
	switch {
	case errors.Is(err, forms.ErrForbidden):
		return http.StatusForbidden
	case errors.Is(err, forms.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, permissions.ErrForbidden):
		return http.StatusForbidden
	case errors.Is(err, auth.ErrUnauthorized):
		return http.StatusUnauthorized
	case errors.Is(err, forms.ErrInvalid), errors.Is(err, content.ErrInvalid):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}

func clientIP(r *http.Request) string {
	if forwarded := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); forwarded != "" {
		parts := strings.Split(forwarded, ",")
		return strings.TrimSpace(parts[0])
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil {
		return host
	}
	return strings.TrimSpace(r.RemoteAddr)
}

func (h *FormsHandler) resolveRoleDefinition(r *http.Request, access permissions.SpaceAccess) permissions.RoleDefinition {
	roleDef, err := h.permissions.ResolveRoleDefinition(r.Context(), access.SpaceID, access.Role)
	if err != nil {
		return permissions.RoleDefinition{
			Name:         access.Role,
			Capabilities: access.Capabilities,
		}
	}
	return roleDef
}

func allowsFormCollectionRead(role permissions.RoleDefinition, collection string) bool {
	return permissions.CollectionActionAllowed(role, collection, "read") ||
		permissions.CollectionActionAllowed(role, collection, "update") ||
		permissions.CollectionActionAllowed(role, collection, "create") ||
		permissions.CollectionActionAllowed(role, collection, "delete")
}
