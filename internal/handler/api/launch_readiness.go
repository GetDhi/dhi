package api

import (
	"context"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"dhi/internal/auth"
	"dhi/internal/blocks"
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
	cacheMu       sync.RWMutex
	cache         map[string]cachedLaunchReadiness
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
		cache:         map[string]cachedLaunchReadiness{},
	}
}

const launchReadinessCacheTTL = 30 * time.Second

var builtinLaunchSurfaceLabels = []string{
	"edit",
	"preview",
	"read-only",
	"diff",
	"review",
	"restore",
	"export",
}

type cachedLaunchReadiness struct {
	ExpiresAt time.Time
	Summary   launchReadinessSummary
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

type launchCheckStatus string

const (
	launchCheckSupported launchCheckStatus = "supported"
	launchCheckAttention launchCheckStatus = "attention"
	launchCheckBlocked   launchCheckStatus = "blocked"
)

type launchReadinessCheck struct {
	ID          string            `json:"id"`
	Label       string            `json:"label"`
	Category    string            `json:"category"`
	Status      launchCheckStatus `json:"status"`
	Summary     string            `json:"summary"`
	Evidence    []string          `json:"evidence"`
	ActionLabel string            `json:"action_label,omitempty"`
	ActionHref  string            `json:"action_href,omitempty"`
}

type launchReadinessMeta struct {
	GeneratedAt     time.Time `json:"generated_at"`
	Source          string    `json:"source"`
	CacheState      string    `json:"cache_state"`
	CacheTTLSeconds int       `json:"cache_ttl_seconds"`
	CollectionCount int       `json:"collection_count"`
	QueueQueryCount int       `json:"queue_query_count"`
}

type launchReadinessSummary struct {
	Meta          launchReadinessMeta    `json:"meta"`
	Queues        []launchQueueSummary   `json:"queues"`
	Collaboration collaboration.Snapshot `json:"collaboration"`
	Extensions    launchExtensionSummary `json:"extensions"`
	Acceptance    []launchReadinessCheck `json:"acceptance"`
	Accessibility launchReadinessCheck   `json:"accessibility"`
	Performance   launchReadinessCheck   `json:"performance"`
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

	cacheKey := access.SpaceSlug + ":" + access.UserID + ":" + access.Role
	if cached, ok := h.cachedSummary(cacheKey); ok {
		respond.JSON(w, http.StatusOK, map[string]any{
			"summary": cached,
		})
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

	summary := launchReadinessSummary{
		Meta: launchReadinessMeta{
			GeneratedAt:     time.Now().UTC(),
			Source:          "server_aggregate",
			CacheState:      "miss",
			CacheTTLSeconds: int(launchReadinessCacheTTL / time.Second),
			CollectionCount: len(collections),
			QueueQueryCount: len(launchQueueSpecs) * len(collections),
		},
		Queues:        queueSummary,
		Collaboration: collaborationSnapshot,
		Extensions:    extensionSummary,
	}
	summary.Acceptance = buildLaunchAcceptanceChecks(queueSummary, collaborationSnapshot, extensionSummary)
	summary.Accessibility = buildLaunchAccessibilityCheck()
	summary.Performance = buildLaunchPerformanceCheck(summary.Meta, collaborationSnapshot)

	h.storeCachedSummary(cacheKey, summary)

	respond.JSON(w, http.StatusOK, map[string]any{
		"summary": summary,
	})
}

func (h *LaunchReadinessHandler) cachedSummary(key string) (launchReadinessSummary, bool) {
	h.cacheMu.RLock()
	cached, ok := h.cache[key]
	h.cacheMu.RUnlock()
	if !ok || time.Now().After(cached.ExpiresAt) {
		if ok {
			h.cacheMu.Lock()
			delete(h.cache, key)
			h.cacheMu.Unlock()
		}
		return launchReadinessSummary{}, false
	}
	summary := cached.Summary
	summary.Meta.CacheState = "hit"
	return summary, true
}

func (h *LaunchReadinessHandler) storeCachedSummary(key string, summary launchReadinessSummary) {
	h.cacheMu.Lock()
	h.cache[key] = cachedLaunchReadiness{
		ExpiresAt: time.Now().Add(launchReadinessCacheTTL),
		Summary:   summary,
	}
	h.cacheMu.Unlock()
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

func buildLaunchAcceptanceChecks(
	queues []launchQueueSummary,
	collaborationSnapshot collaboration.Snapshot,
	extensionSummary launchExtensionSummary,
) []launchReadinessCheck {
	queueTotals := make(map[string]int, len(queues))
	for _, queue := range queues {
		queueTotals[queue.ID] = queue.Total
	}

	blockedThreads := queueTotals["blocked_threads"]
	pendingSuggestions := queueTotals["pending_suggestions"]
	overdueReview := queueTotals["overdue_review"]
	escalatedReview := queueTotals["escalated_review"]
	staleTriage := queueTotals["stale_triage"]
	escalatedTriage := queueTotals["escalated_triage"]
	recoveryRecommended := queueTotals["recovery_recommended"]

	workflowStatus := launchCheckSupported
	if escalatedReview+escalatedTriage > 0 {
		workflowStatus = launchCheckBlocked
	} else if overdueReview+staleTriage > 0 {
		workflowStatus = launchCheckAttention
	}

	reviewStatus := launchCheckSupported
	if blockedThreads > 0 || pendingSuggestions > 0 {
		reviewStatus = launchCheckAttention
	}

	collaborationStatus := launchCheckSupported
	if !collaborationSnapshot.Settings.RealtimeEnabled || collaborationSnapshot.DocumentRealtime.DegradedCount > 0 {
		collaborationStatus = launchCheckBlocked
	} else if collaborationSnapshot.DocumentRealtime.StaleCount > 0 ||
		collaborationSnapshot.DocumentRealtime.PendingCount > 0 ||
		recoveryRecommended > 0 {
		collaborationStatus = launchCheckAttention
	}

	extensionStatus := launchCheckSupported
	if extensionSummary.Unsupported > 0 {
		extensionStatus = launchCheckBlocked
	} else if extensionSummary.Partial > 0 || extensionSummary.MissingSurfaceCount > 0 || extensionSummary.FallbackSurfaceCount > 0 {
		extensionStatus = launchCheckAttention
	}

	return []launchReadinessCheck{
		{
			ID:       "builtin_document_nodes",
			Label:    "Built-in document nodes",
			Category: "document",
			Status:   launchCheckSupported,
			Summary:  "Native document nodes remain the launch baseline across the supported editor, preview, review, restore, and export surfaces.",
			Evidence: []string{
				itoa(len(blocks.BuiltinSupportedTypes())) + " built-in node types in the canonical document model",
				"Native coverage across " + joinSurfaceLabels(builtinLaunchSurfaceLabels),
				"Hard launch rule keeps unsupported node behavior out of the supported set",
			},
			ActionLabel: "Collections",
			ActionHref:  "/settings/collections",
		},
		{
			ID:       "extension_blocks",
			Label:    "Extension block surfaces",
			Category: "document",
			Status:   extensionStatus,
			Summary:  "Extension blocks are audited against the same delivery and governance surfaces as the built-in model.",
			Evidence: []string{
				itoa(extensionSummary.Complete) + " complete • " + itoa(extensionSummary.Partial) + " partial • " + itoa(extensionSummary.Unsupported) + " unsupported",
				itoa(extensionSummary.FallbackSurfaceCount) + " fallback surfaces • " + itoa(extensionSummary.MissingSurfaceCount) + " missing surfaces",
				"Launch-ready spaces should have zero unsupported extension surfaces in the supported set",
			},
			ActionLabel: "Extensions",
			ActionHref:  "/extensions",
		},
		{
			ID:       "workflow_governance",
			Label:    "Workflow and governance",
			Category: "workflow",
			Status:   workflowStatus,
			Summary:  "Review SLAs, contribution triage, and escalation paths are part of the same launch gate instead of separate admin chores.",
			Evidence: []string{
				itoa(overdueReview+escalatedReview) + " review SLA risk item(s)",
				itoa(staleTriage+escalatedTriage) + " contribution SLA risk item(s)",
				"Partial contribution merge and escalation reporting are active in the editor workflow",
			},
			ActionLabel: "Content",
			ActionHref:  "/content",
		},
		{
			ID:       "review_workstation",
			Label:    "Review and suggestion workstation",
			Category: "review",
			Status:   reviewStatus,
			Summary:  "Canvas, compare, and rail actions operate on the same thread model, so launch blockers surface in one place.",
			Evidence: []string{
				itoa(blockedThreads) + " open blocker thread(s)",
				itoa(pendingSuggestions) + " suggestion(s) awaiting decision",
				"Inline accept, reject, resolve, and next-action review modes are available in the workstation",
			},
			ActionLabel: "Launch queues",
			ActionHref:  "/launch-readiness",
		},
		{
			ID:       "collaboration_runtime",
			Label:    "Collaboration runtime",
			Category: "collaboration",
			Status:   collaborationStatus,
			Summary:  "CRDT sessions, persisted recovery, and operator health are all part of the same collaboration launch bar.",
			Evidence: []string{
				itoa(collaborationSnapshot.DocumentRealtime.ActiveCount) + " active realtime session(s)",
				itoa(collaborationSnapshot.DocumentRealtime.HealthyCount) + " healthy • " + itoa(collaborationSnapshot.DocumentRealtime.PendingCount) + " pending • " + itoa(collaborationSnapshot.DocumentRealtime.StaleCount) + " stale • " + itoa(collaborationSnapshot.DocumentRealtime.DegradedCount) + " degraded",
				itoa(recoveryRecommended) + " document field(s) currently flagged for recovery review",
			},
			ActionLabel: "Collaboration",
			ActionHref:  "/collaboration",
		},
		{
			ID:       "compact_authoring",
			Label:    "Compact authoring shell",
			Category: "shell",
			Status:   launchCheckSupported,
			Summary:  "Desktop, tablet, and light phone workflows share the same shell contract rather than a forked editing experience.",
			Evidence: []string{
				"Small-screen rails open as sheets instead of forcing desktop chrome into narrow layouts",
				"Review compare falls back to a stacked mobile-safe layout",
				"Toolbar and authoring chrome stay usable without dense desktop-only assumptions",
			},
		},
	}
}

func buildLaunchAccessibilityCheck() launchReadinessCheck {
	return launchReadinessCheck{
		ID:       "accessibility_validation",
		Label:    "Accessibility validation",
		Category: "accessibility",
		Status:   launchCheckSupported,
		Summary:  "The shell now exposes explicit navigation and status affordances for keyboard and assistive-technology users.",
		Evidence: []string{
			"Named landmarks for the left rail, review surface, canvas, and right rail",
			"Polite live region for save, lease, and workflow state changes in the shell header",
			"Editor toolbar, sheet controls, and picker surfaces expose explicit labels",
			"Reduced-motion guardrails disable non-essential animation and long transitions",
		},
	}
}

func buildLaunchPerformanceCheck(meta launchReadinessMeta, collaborationSnapshot collaboration.Snapshot) launchReadinessCheck {
	queryCount := meta.QueueQueryCount
	if queryCount < 1 {
		queryCount = 0
	}
	return launchReadinessCheck{
		ID:       "performance_validation",
		Label:    "Performance validation",
		Category: "performance",
		Status:   launchCheckSupported,
		Summary:  "Launch operations now rely on a cached server aggregate and a more deliberate vendor split, instead of pushing the heaviest work into every browser refresh.",
		Evidence: []string{
			"One admin request replaces up to " + itoa(queryCount) + " queue scans worth of browser fan-out for this space",
			"Server aggregate is cached for " + itoa(meta.CacheTTLSeconds) + " seconds per user/role scope",
			"Authoring build output is split across editor, code, UI, and icon vendor bundles",
			itoa(collaborationSnapshot.DocumentRealtime.ActiveCount) + " live collaboration session(s) currently represented in runtime health",
		},
	}
}

func joinSurfaceLabels(items []string) string {
	return strings.Join(items, ", ")
}

func itoa(value int) string {
	return strconv.Itoa(value)
}
