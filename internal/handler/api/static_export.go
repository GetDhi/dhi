package api

import (
	"errors"
	"github.com/jackc/pgx/v5/pgconn"
	"net/http"
	"strconv"

	"dhi/internal/auth"
	"dhi/internal/permissions"
	"dhi/internal/respond"
	"dhi/internal/staticexport"
)

type StaticExportHandler struct {
	auth        *auth.Service
	permissions *permissions.Service
	service     *staticexport.Service
}

func NewStaticExportHandler(a *auth.Service, p *permissions.Service, s *staticexport.Service) *StaticExportHandler {
	return &StaticExportHandler{a, p, s}
}
func (h *StaticExportHandler) access(w http.ResponseWriter, r *http.Request, deploy bool) (permissions.SpaceAccess, bool) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return permissions.SpaceAccess{}, false
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return access, false
	}
	if !access.Capabilities.ExportData || deploy && !access.Capabilities.ManageSite || access.ReadOnly && r.Method != http.MethodGet {
		respond.Error(w, 403, "static export access denied")
		return access, false
	}
	return access, true
}
func staticError(w http.ResponseWriter, err error) {
	var databaseError *pgconn.PgError
	if errors.As(err, &databaseError) {
		respond.Error(w, 500, "could not save static export data; try again")
		return
	}
	status := http.StatusBadRequest
	if errors.Is(err, staticexport.ErrNotFound) {
		status = 404
	}
	if errors.Is(err, staticexport.ErrConflict) {
		status = 409
	}
	respond.Error(w, status, err.Error())
}
func staticPage(r *http.Request) int {
	p, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if p < 1 {
		p = 1
	}
	if p > 100000 {
		p = 100000
	}
	return p
}
func (h *StaticExportHandler) Routes(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.access(w, r, false); !ok {
		return
	}
	items, err := h.service.Routes(r.Context(), r.PathValue("space"))
	if err != nil {
		respond.Error(w, 500, "could not load published routes")
		return
	}
	respond.JSON(w, 200, map[string]any{"routes": items})
}
func (h *StaticExportHandler) Builds(w http.ResponseWriter, r *http.Request) {
	a, ok := h.access(w, r, false)
	if !ok {
		return
	}
	items, total, err := h.service.Builds(r.Context(), a.SpaceID, staticPage(r))
	if err != nil {
		respond.Error(w, 500, "could not load build history")
		return
	}
	respond.JSON(w, 200, map[string]any{"builds": items, "total": total})
}
func (h *StaticExportHandler) CreateBuild(w http.ResponseWriter, r *http.Request) {
	a, ok := h.access(w, r, false)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
	var o staticexport.Options
	if err := decodeJSON(r, &o); err != nil {
		respond.Error(w, 400, "invalid build options")
		return
	}
	b, err := h.service.StartBuild(r.Context(), a.SpaceID, r.PathValue("space"), o)
	if err != nil {
		staticError(w, err)
		return
	}
	respond.JSON(w, 202, map[string]any{"build": b})
}
func (h *StaticExportHandler) Download(w http.ResponseWriter, r *http.Request) {
	a, ok := h.access(w, r, false)
	if !ok {
		return
	}
	data, err := h.service.Download(r.Context(), a.SpaceID, r.PathValue("build"))
	if err != nil {
		staticError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="static-site.zip"`)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	_, _ = w.Write(data)
}
func (h *StaticExportHandler) DeleteBuild(w http.ResponseWriter, r *http.Request) {
	a, ok := h.access(w, r, false)
	if !ok {
		return
	}
	if err := h.service.DeleteBuild(r.Context(), a.SpaceID, r.PathValue("build")); err != nil {
		staticError(w, err)
		return
	}
	w.WriteHeader(204)
}
func (h *StaticExportHandler) Targets(w http.ResponseWriter, r *http.Request) {
	a, ok := h.access(w, r, true)
	if !ok {
		return
	}
	items, err := h.service.Targets(r.Context(), a.SpaceID)
	if err != nil {
		respond.Error(w, 500, "could not load deployment targets")
		return
	}
	respond.JSON(w, 200, map[string]any{"targets": items})
}
func (h *StaticExportHandler) SaveTarget(w http.ResponseWriter, r *http.Request) {
	a, ok := h.access(w, r, true)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	var t staticexport.Target
	if err := decodeJSON(r, &t); err != nil {
		respond.Error(w, 400, "invalid deployment target")
		return
	}
	t.ID = r.PathValue("target")
	if t.ID != "" {
		items, err := h.service.Targets(r.Context(), a.SpaceID)
		if err != nil {
			respond.Error(w, 500, "could not load deployment targets")
			return
		}
		found := false
		for _, i := range items {
			if i.ID == t.ID {
				found = true
				if t.Token == "" && (i.Provider != t.Provider || i.Project != t.Project || i.Account != t.Account) {
					respond.Error(w, 400, "enter a new token when changing the provider or project")
					return
				}
			}
		}
		if !found {
			staticError(w, staticexport.ErrNotFound)
			return
		}
	}
	saved, err := h.service.SaveTarget(r.Context(), a.SpaceID, t)
	if err != nil {
		staticError(w, err)
		return
	}
	respond.JSON(w, 200, map[string]any{"target": saved})
}
func (h *StaticExportHandler) DeleteTarget(w http.ResponseWriter, r *http.Request) {
	a, ok := h.access(w, r, true)
	if !ok {
		return
	}
	if err := h.service.DeleteTarget(r.Context(), a.SpaceID, r.PathValue("target")); err != nil {
		staticError(w, err)
		return
	}
	w.WriteHeader(204)
}
func (h *StaticExportHandler) Deployments(w http.ResponseWriter, r *http.Request) {
	a, ok := h.access(w, r, false)
	if !ok {
		return
	}
	items, total, err := h.service.Deployments(r.Context(), a.SpaceID, staticPage(r))
	if err != nil {
		respond.Error(w, 500, "could not load deployment history")
		return
	}
	respond.JSON(w, 200, map[string]any{"deployments": items, "total": total})
}
func (h *StaticExportHandler) Deploy(w http.ResponseWriter, r *http.Request) {
	a, ok := h.access(w, r, true)
	if !ok {
		return
	}
	var input struct {
		BuildID string `json:"build_id"`
	}
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, 400, "choose a successful build")
		return
	}
	d, err := h.service.Deploy(r.Context(), a.SpaceID, input.BuildID, r.PathValue("target"))
	if err != nil {
		staticError(w, err)
		return
	}
	respond.JSON(w, 202, map[string]any{"deployment": d})
}
