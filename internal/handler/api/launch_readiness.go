package api

import (
	"context"
	"net/http"
	"net/url"
	"sort"
	"sync"

	"dhi/internal/auth"
	"dhi/internal/collaboration"
	"dhi/internal/content"
	"dhi/internal/extensions"
	"dhi/internal/extensionspec"
	"dhi/internal/extensionsupport"
	"dhi/internal/permissions"
	"dhi/internal/respond"
	"dhi/internal/schema"
)

type LaunchReadinessHandler struct {
	auth          *auth.Service
	content       *content.Service
	collaboration *collaboration.Service
	permissions   *permissions.Service
	schema        *schema.Service
	extensions    *extensions.Service
}

func NewLaunchReadinessHandler(
	authService *auth.Service,
	contentService *content.Service,
	collaborationService *collaboration.Service,
	permissionsService *permissions.Service,
	schemaService *schema.Service,
	extensionsService *extensions.Service,
) *LaunchReadinessHandler {
	return &LaunchReadinessHandler{
		auth:          authService,
		content:       contentService,
		collaboration: collaborationService,
		permissions:   permissionsService,
		schema:        schemaService,
		extensions:    extensionsService,
	}
}

type launchQueueCollectionSummary struct {
	Name  string `json:"name"`
	Label string `json:"label"`
	Total int    `json:"total"`
	Href  string `json:"href"`
}

type launchQueueSummary struct {
	ID                  string                         `json:"id"`
	Label               string                         `json:"label"`
	Description         string                         `json:"description"`
	Total               int                            `json:"total"`
	AffectedCollections []launchQueueCollectionSummary `json:"affected_collections"`
	ErroredCollections  []string                       `json:"errored_collections"`
}

type launchExtensionSummary struct {
	Total                int `json:"total"`
	Complete             int `json:"complete"`
	Partial              int `json:"partial"`
	Unsupported          int `json:"unsupported"`
	FallbackSurfaceCount int `json:"fallback_surface_count"`
	MissingSurfaceCount  int `json:"missing_surface_count"`
}

type launchReadinessSummary struct {
	Queues        []launchQueueSummary   `json:"queues"`
	Collaboration collaboration.Snapshot `json:"collaboration"`
	Extensions    launchExtensionSummary `json:"extensions"`
}

type launchQueueSpec struct {
	ID          string
	Label       string
	Description string
	Params      url.Values
}

var launchQueueSpecs = []launchQueueSpec{
	{
		ID:          "blocked_threads",
		Label:       "Blocked by open review threads",
		Description: "Entries that still have unresolved review blockers.",
		Params:      url.Values{"review_queue": []string{"blocked_by_open_threads"}, "page": []string{"1"}, "limit": []string{"1"}},
	},
	{
		ID:          "pending_suggestions",
		Label:       "Pending suggestions",
		Description: "Entries where suggestion decisions still need reviewer or author action.",
		Params:      url.Values{"review_queue": []string{"pending_suggestions"}, "page": []string{"1"}, "limit": []string{"1"}},
	},
	{
		ID:          "overdue_review",
		Label:       "Overdue review",
		Description: "Entries that are past their review SLA but not yet escalated.",
		Params:      url.Values{"review_queue": []string{"overdue_review"}, "page": []string{"1"}, "limit": []string{"1"}},
	},
	{
		ID:          "escalated_review",
		Label:       "Escalated review",
		Description: "Entries that have crossed the review escalation threshold.",
		Params:      url.Values{"review_queue": []string{"escalated_review"}, "page": []string{"1"}, "limit": []string{"1"}},
	},
	{
		ID:          "stale_triage",
		Label:       "Stale contribution triage",
		Description: "Contribution submissions waiting too long for a decision.",
		Params:      url.Values{"contribution_queue": []string{"stale_triage"}, "page": []string{"1"}, "limit": []string{"1"}},
	},
	{
		ID:          "escalated_triage",
		Label:       "Escalated contribution triage",
		Description: "Contribution inbox items that have crossed the escalation threshold.",
		Params:      url.Values{"contribution_queue": []string{"escalated_triage"}, "page": []string{"1"}, "limit": []string{"1"}},
	},
	{
		ID:          "recovery_recommended",
		Label:       "Recovery recommended",
		Description: "Document sessions where persisted recovery should be reviewed before launch.",
		Params:      url.Values{"editing_queue": []string{"recovery_recommended"}, "page": []string{"1"}, "limit": []string{"1"}},
	},
}

func (h *LaunchReadinessHandler) Summary(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if !access.Capabilities.ReadAdmin {
		respond.Error(w, http.StatusForbidden, "launch readiness access denied")
		return
	}

	collections, err := h.visibleLaunchCollections(r.Context(), access)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to resolve launch readiness collections")
		return
	}

	queueSummary, err := h.loadQueueSummary(r.Context(), access, collections)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to load launch readiness queues")
		return
	}

	collaborationSnapshot, err := h.collaboration.Snapshot(r.Context(), access.SpaceSlug, collectionNames(collections))
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to load collaboration snapshot")
		return
	}

	extensionSummary, err := h.loadExtensionSummary(r.Context(), access.SpaceSlug)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to load extension launch summary")
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"summary": launchReadinessSummary{
			Queues:        queueSummary,
			Collaboration: collaborationSnapshot,
			Extensions:    extensionSummary,
		},
	})
}

type launchCollection struct {
	Name  string
	Label string
}

func (h *LaunchReadinessHandler) visibleLaunchCollections(ctx context.Context, access permissions.SpaceAccess) ([]launchCollection, error) {
	collections, err := h.schema.ListCollections(ctx, access.UserID, access.SpaceSlug)
	if err != nil {
		return nil, err
	}
	roleDef, err := h.permissions.ResolveRoleDefinition(ctx, access.SpaceID, access.Role)
	if err != nil {
		return nil, err
	}
	visible := make([]launchCollection, 0, len(collections))
	for _, collection := range collections {
		if !access.AllowsCollection(collection.Name) {
			continue
		}
		if permissions.CollectionActionAllowed(roleDef, collection.Name, "read") ||
			permissions.CollectionActionAllowed(roleDef, collection.Name, "create") ||
			permissions.CollectionActionAllowed(roleDef, collection.Name, "update") ||
			permissions.CollectionActionAllowed(roleDef, collection.Name, "delete") {
			visible = append(visible, launchCollection{
				Name:  collection.Name,
				Label: collection.Label,
			})
		}
	}
	return visible, nil
}

func (h *LaunchReadinessHandler) loadQueueSummary(ctx context.Context, access permissions.SpaceAccess, collections []launchCollection) ([]launchQueueSummary, error) {
	if len(collections) == 0 {
		summaries := make([]launchQueueSummary, 0, len(launchQueueSpecs))
		for _, spec := range launchQueueSpecs {
			summaries = append(summaries, launchQueueSummary{
				ID:                  spec.ID,
				Label:               spec.Label,
				Description:         spec.Description,
				AffectedCollections: []launchQueueCollectionSummary{},
				ErroredCollections:  []string{},
			})
		}
		return summaries, nil
	}

	type queueCollectionResult struct {
		SpecID  string
		Label   string
		Name    string
		Href    string
		Total   int
		Errored bool
	}

	results := make(chan queueCollectionResult, len(launchQueueSpecs)*len(collections))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 8)

	for _, spec := range launchQueueSpecs {
		for _, collection := range collections {
			wg.Add(1)
			go func(spec launchQueueSpec, collection launchCollection) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()

				result := queueCollectionResult{
					SpecID: spec.ID,
					Label:  collection.Label,
					Name:   collection.Name,
					Href:   launchQueueHref(spec.ID, collection.Name),
				}
				listResult, err := h.content.ListEntries(ctx, access.UserID, access.SpaceSlug, collection.Name, spec.Params, access.Role)
				if err != nil {
					result.Errored = true
				} else {
					result.Total = listResult.Total
				}
				results <- result
			}(spec, collection)
		}
	}

	wg.Wait()
	close(results)

	bySpec := make(map[string]*launchQueueSummary, len(launchQueueSpecs))
	for _, spec := range launchQueueSpecs {
		copySpec := spec
		bySpec[spec.ID] = &launchQueueSummary{
			ID:                  copySpec.ID,
			Label:               copySpec.Label,
			Description:         copySpec.Description,
			AffectedCollections: []launchQueueCollectionSummary{},
			ErroredCollections:  []string{},
		}
	}

	for result := range results {
		summary := bySpec[result.SpecID]
		if summary == nil {
			continue
		}
		if result.Errored {
			summary.ErroredCollections = append(summary.ErroredCollections, result.Label)
			continue
		}
		if result.Total <= 0 {
			continue
		}
		summary.Total += result.Total
		summary.AffectedCollections = append(summary.AffectedCollections, launchQueueCollectionSummary{
			Name:  result.Name,
			Label: result.Label,
			Total: result.Total,
			Href:  result.Href,
		})
	}

	out := make([]launchQueueSummary, 0, len(launchQueueSpecs))
	for _, spec := range launchQueueSpecs {
		summary := bySpec[spec.ID]
		sort.Slice(summary.AffectedCollections, func(i, j int) bool {
			if summary.AffectedCollections[i].Total == summary.AffectedCollections[j].Total {
				return summary.AffectedCollections[i].Label < summary.AffectedCollections[j].Label
			}
			return summary.AffectedCollections[i].Total > summary.AffectedCollections[j].Total
		})
		sort.Strings(summary.ErroredCollections)
		out = append(out, *summary)
	}
	return out, nil
}

func (h *LaunchReadinessHandler) loadExtensionSummary(ctx context.Context, spaceSlug string) (launchExtensionSummary, error) {
	blockTypes, err := h.extensions.EnabledBlockTypes(ctx, spaceSlug)
	if err != nil {
		return launchExtensionSummary{}, err
	}
	summary := launchExtensionSummary{Total: len(blockTypes)}
	for _, blockType := range blockTypes {
		support := blockType.Support
		if support == nil {
			computed := extensionsupport.BlockSupport(blockType)
			support = &computed
		}
		switch support.Level {
		case string(extensionsupport.SupportLevelComplete):
			summary.Complete++
		case string(extensionsupport.SupportLevelPartial):
			summary.Partial++
		default:
			summary.Unsupported++
		}
		for _, mode := range supportModes(*support) {
			if mode == string(extensionsupport.SupportModeNone) {
				summary.MissingSurfaceCount++
				continue
			}
			if mode != string(extensionsupport.SupportModeNative) {
				summary.FallbackSurfaceCount++
			}
		}
	}
	return summary, nil
}

func supportModes(support extensionspec.BlockSupport) []string {
	return []string{
		support.CanonicalSchema,
		support.EditorNodeView,
		support.InspectorConfig,
		support.ReadOnly,
		support.PublicRender,
		support.Diff,
		support.Review,
		support.Restore,
		support.Export,
		support.Localization,
		support.PlainText,
		support.SourceMode,
	}
}

func collectionNames(items []launchCollection) []string {
	names := make([]string, 0, len(items))
	for _, item := range items {
		names = append(names, item.Name)
	}
	return names
}

func launchQueueHref(id, collectionName string) string {
	switch id {
	case "blocked_threads":
		return "/content/" + collectionName + "?review_queue=blocked_by_open_threads"
	case "pending_suggestions":
		return "/content/" + collectionName + "?review_queue=pending_suggestions"
	case "overdue_review":
		return "/content/" + collectionName + "?review_queue=overdue_review"
	case "escalated_review":
		return "/content/" + collectionName + "?review_queue=escalated_review"
	case "stale_triage":
		return "/content/" + collectionName + "?contribution_queue=stale_triage"
	case "escalated_triage":
		return "/content/" + collectionName + "?contribution_queue=escalated_triage"
	case "recovery_recommended":
		return "/content/" + collectionName + "?editing_queue=recovery_recommended"
	default:
		return "/content/" + collectionName
	}
}
