package api

import (
	"dhi/internal/auth"
	"dhi/internal/respond"
	"net/http"
	"strconv"
)

func (h *AuthHandler) SearchOrganizations(w http.ResponseWriter, r *http.Request) {
	page := 1
	if raw := r.URL.Query().Get("page"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 {
			respond.Error(w, 400, "Invalid organization page.")
			return
		}
		page = value
	}
	accounts, err := h.service.RememberedAccounts(r)
	if err != nil {
		respond.Error(w, 500, "Could not load organization sessions.")
		return
	}
	signedIn := []string{}
	currentID := ""
	for _, account := range accounts {
		signedIn = append(signedIn, account.Organization.ID)
		if account.Current {
			currentID = account.Organization.ID
		}
	}
	result, err := h.service.SearchOrganizations(r.Context(), r.URL.Query().Get("q"), page, 10, currentID, signedIn)
	if err != nil {
		respond.Error(w, 400, "Could not load organizations.")
		return
	}
	respond.JSON(w, 200, map[string]any{"organizations": result.Organizations, "page": result.Page, "page_size": result.PageSize, "total": result.Total, "accounts": accounts})
}

func (h *AuthHandler) LoginOrganization(w http.ResponseWriter, r *http.Request) {
	org, err := h.service.ResolveOrganizationForRequest(r.Context(), r, r.URL.Query().Get("org"))
	if err != nil {
		respond.Error(w, 404, "Organization not found at this sign-in address.")
		return
	}
	respond.JSON(w, 200, map[string]auth.OrganizationSummary{"organization": org})
}
