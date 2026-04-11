package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"dhi/internal/content"
	"dhi/internal/permissions"
)

func TestCanRestoreEntryVersionRequiresRestoreCapability(t *testing.T) {
	access := permissions.SpaceAccess{
		UserID: "user_1",
		Role:   permissions.RoleEditor,
		Capabilities: permissions.Capabilities{
			ManageEntries:   true,
			PublishEntries:  true,
			RestoreVersions: false,
		},
	}
	roleDef := permissions.RoleDefinition{Name: permissions.RoleEditor, Capabilities: access.Capabilities}
	existing := content.Entry{CreatedBy: "user_1"}
	target := content.EntryVersion{Status: "draft"}

	if canRestoreEntryVersion(access, roleDef, "posts", existing, target) {
		t.Fatal("expected restore to be denied without restore_versions capability")
	}
}

func TestCanRestoreEntryVersionRequiresPublishPermissionForPublishedTarget(t *testing.T) {
	access := permissions.SpaceAccess{
		UserID: "author_1",
		Role:   permissions.RoleAuthor,
		Capabilities: permissions.Capabilities{
			ManageEntries:   true,
			RestoreVersions: true,
		},
	}
	roleDef := permissions.RoleDefinition{Name: permissions.RoleAuthor, Capabilities: access.Capabilities}
	existing := content.Entry{CreatedBy: "author_1"}
	target := content.EntryVersion{Status: "published"}

	if canRestoreEntryVersion(access, roleDef, "posts", existing, target) {
		t.Fatal("expected restore to be denied when restoring a published version without publish permission")
	}
}

func TestCanRestoreEntryVersionAllowsOwnedDraftRestoreForAuthor(t *testing.T) {
	access := permissions.SpaceAccess{
		UserID: "author_1",
		Role:   permissions.RoleAuthor,
		Capabilities: permissions.Capabilities{
			ManageEntries:   true,
			RestoreVersions: true,
		},
	}
	roleDef := permissions.RoleDefinition{Name: permissions.RoleAuthor, Capabilities: access.Capabilities}
	existing := content.Entry{CreatedBy: "author_1"}
	target := content.EntryVersion{Status: "draft"}

	if !canRestoreEntryVersion(access, roleDef, "posts", existing, target) {
		t.Fatal("expected restore to be allowed for an author's own draft version")
	}
}

func TestCanMutateEntryRequiresScheduleCapabilityForScheduledStatus(t *testing.T) {
	access := permissions.SpaceAccess{
		UserID: "author_1",
		Role:   permissions.RoleAuthor,
		Capabilities: permissions.Capabilities{
			ManageEntries:   true,
			PublishEntries:  true,
			ScheduleEntries: false,
		},
	}
	roleDef := permissions.RoleDefinition{Name: permissions.RoleAuthor, Capabilities: access.Capabilities}
	entry := content.Entry{CreatedBy: "author_1"}

	if canMutateEntry(access, roleDef, "posts", entry, "scheduled") {
		t.Fatal("expected scheduling to be denied without schedule capability")
	}
}

func TestCanMutateEntryAllowsPublishWithoutScheduleCapability(t *testing.T) {
	access := permissions.SpaceAccess{
		UserID: "editor_1",
		Role:   permissions.RoleEditor,
		Capabilities: permissions.Capabilities{
			ManageEntries:   true,
			PublishEntries:  true,
			ScheduleEntries: false,
		},
	}
	roleDef := permissions.RoleDefinition{Name: permissions.RoleEditor, Capabilities: access.Capabilities}
	entry := content.Entry{CreatedBy: "editor_1"}

	if !canMutateEntry(access, roleDef, "posts", entry, "published") {
		t.Fatal("expected publish to remain allowed with publish capability")
	}
}

func TestCanMutateEntryAllowsCustomScopedUpdateWithoutGlobalManageEntries(t *testing.T) {
	access := permissions.SpaceAccess{
		UserID: "reviewer_1",
		Role:   "section_editor",
		Capabilities: permissions.Capabilities{
			ReadAdmin: true,
		},
	}
	roleDef := permissions.RoleDefinition{
		Name:         "section_editor",
		Capabilities: access.Capabilities,
		CollectionScopes: []permissions.CollectionScope{
			{
				Collection: "posts",
				Permissions: permissions.CollectionPermissions{
					Read:   true,
					Update: true,
				},
			},
		},
	}
	entry := content.Entry{CreatedBy: "someone_else"}

	if !canMutateEntry(access, roleDef, "posts", entry, "draft") {
		t.Fatal("expected scoped custom role to update entries without global manage_entries capability")
	}
}

func TestRespondContentMutationErrorOpenReviewThreadsConflict(t *testing.T) {
	handler := &ContentHandler{}
	req := httptest.NewRequest(http.MethodPatch, "/spaces/demo/content/posts/entry_1", nil)
	rec := httptest.NewRecorder()

	handler.respondContentMutationError(rec, req, permissions.SpaceAccess{}, "entry_1", &content.OpenReviewThreadsConflictError{
		OpenThreadCount: 3,
		OpenThreadTargets: []content.ReviewThreadTargetSummary{
			{ThreadID: "rth_1", FieldName: "body", Locale: "en", Count: 2, AnchoredCount: 1, SuggestedCount: 1, AppliedSuggestionCount: 2, AnchorQuote: "Quoted blocker", AnchorFrom: 12, AnchorTo: 28},
		},
	})

	if rec.Code != http.StatusConflict {
		t.Fatalf("got status %d want %d", rec.Code, http.StatusConflict)
	}

	var payload struct {
		Code     string `json:"code"`
		Conflict struct {
			OpenThreadCount   int `json:"open_thread_count"`
			OpenThreadTargets []struct {
				ThreadID               string `json:"thread_id"`
				FieldName              string `json:"field_name"`
				Locale                 string `json:"locale"`
				Count                  int    `json:"count"`
				AnchoredCount          int    `json:"anchored_count"`
				SuggestedCount         int    `json:"suggested_count"`
				AppliedSuggestionCount int    `json:"applied_suggestion_count"`
				AnchorQuote            string `json:"anchor_quote"`
				AnchorFrom             int    `json:"anchor_from"`
				AnchorTo               int    `json:"anchor_to"`
			} `json:"open_thread_targets"`
		} `json:"conflict"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload.Code != "open_review_threads" {
		t.Fatalf("got code %q want open_review_threads", payload.Code)
	}
	if payload.Conflict.OpenThreadCount != 3 {
		t.Fatalf("got open thread count %d want 3", payload.Conflict.OpenThreadCount)
	}
	if len(payload.Conflict.OpenThreadTargets) != 1 {
		t.Fatalf("expected one target, got %#v", payload.Conflict.OpenThreadTargets)
	}
	if payload.Conflict.OpenThreadTargets[0].ThreadID != "rth_1" ||
		payload.Conflict.OpenThreadTargets[0].FieldName != "body" ||
		payload.Conflict.OpenThreadTargets[0].Locale != "en" ||
		payload.Conflict.OpenThreadTargets[0].Count != 2 ||
		payload.Conflict.OpenThreadTargets[0].AnchoredCount != 1 ||
		payload.Conflict.OpenThreadTargets[0].SuggestedCount != 1 ||
		payload.Conflict.OpenThreadTargets[0].AppliedSuggestionCount != 2 ||
		payload.Conflict.OpenThreadTargets[0].AnchorQuote != "Quoted blocker" ||
		payload.Conflict.OpenThreadTargets[0].AnchorFrom != 12 ||
		payload.Conflict.OpenThreadTargets[0].AnchorTo != 28 {
		t.Fatalf("unexpected open thread target payload: %#v", payload.Conflict.OpenThreadTargets[0])
	}
}

func TestRespondContentMutationErrorSelfApprovalConflict(t *testing.T) {
	handler := &ContentHandler{}
	req := httptest.NewRequest(http.MethodPatch, "/spaces/demo/content/posts/entry_1/review-state", nil)
	rec := httptest.NewRecorder()

	handler.respondContentMutationError(rec, req, permissions.SpaceAccess{}, "entry_1", &content.SelfApprovalConflictError{})

	if rec.Code != http.StatusConflict {
		t.Fatalf("got status %d want %d", rec.Code, http.StatusConflict)
	}

	var payload struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload.Code != "self_approval_disallowed" {
		t.Fatalf("got code %q want self_approval_disallowed", payload.Code)
	}
}

func TestRespondContentMutationErrorReviewAssigneesRequired(t *testing.T) {
	handler := &ContentHandler{}
	req := httptest.NewRequest(http.MethodPatch, "/spaces/demo/content/posts/entry_1/review-state", nil)
	rec := httptest.NewRecorder()

	handler.respondContentMutationError(rec, req, permissions.SpaceAccess{}, "entry_1", &content.ReviewAssigneesRequiredError{})

	if rec.Code != http.StatusConflict {
		t.Fatalf("got status %d want %d", rec.Code, http.StatusConflict)
	}

	var payload struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload.Code != "review_assignees_required" {
		t.Fatalf("got code %q want review_assignees_required", payload.Code)
	}
}

func TestRespondContentMutationErrorReviewApproversRequired(t *testing.T) {
	handler := &ContentHandler{}
	req := httptest.NewRequest(http.MethodPatch, "/spaces/demo/content/posts/entry_1/review-state", nil)
	rec := httptest.NewRecorder()

	handler.respondContentMutationError(rec, req, permissions.SpaceAccess{}, "entry_1", &content.ReviewApproversRequiredError{
		RequiredApprovals: 2,
		AssignedApprovers: 1,
	})

	if rec.Code != http.StatusConflict {
		t.Fatalf("got status %d want %d", rec.Code, http.StatusConflict)
	}

	var payload struct {
		Code     string `json:"code"`
		Conflict struct {
			RequiredApprovals int `json:"required_approvals"`
			AssignedApprovers int `json:"assigned_approvers"`
		} `json:"conflict"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload.Code != "review_approvers_required" {
		t.Fatalf("got code %q want review_approvers_required", payload.Code)
	}
	if payload.Conflict.RequiredApprovals != 2 || payload.Conflict.AssignedApprovers != 1 {
		t.Fatalf("unexpected conflict payload: %#v", payload.Conflict)
	}
}

func TestRespondContentMutationErrorReviewAssignmentRequired(t *testing.T) {
	handler := &ContentHandler{}
	req := httptest.NewRequest(http.MethodPatch, "/spaces/demo/content/posts/entry_1/review-state", nil)
	rec := httptest.NewRecorder()

	handler.respondContentMutationError(rec, req, permissions.SpaceAccess{}, "entry_1", &content.ReviewAssignmentConflictError{})

	if rec.Code != http.StatusConflict {
		t.Fatalf("got status %d want %d", rec.Code, http.StatusConflict)
	}

	var payload struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload.Code != "review_assignment_required" {
		t.Fatalf("got code %q want review_assignment_required", payload.Code)
	}
}

func TestRespondContentMutationErrorTranslationCompletionRequired(t *testing.T) {
	handler := &ContentHandler{}
	req := httptest.NewRequest(http.MethodPatch, "/spaces/demo/content/posts/entry_1", nil)
	rec := httptest.NewRecorder()

	handler.respondContentMutationError(rec, req, permissions.SpaceAccess{}, "entry_1", &content.TranslationCompletionConflictError{
		Policy:         "require_all_locales_live",
		MissingLocales: []string{"fr"},
		NonLiveLocales: []string{"de"},
	})

	if rec.Code != http.StatusConflict {
		t.Fatalf("got status %d want %d", rec.Code, http.StatusConflict)
	}

	var payload struct {
		Code     string `json:"code"`
		Conflict struct {
			Policy         string   `json:"policy"`
			MissingLocales []string `json:"missing_locales"`
			NonLiveLocales []string `json:"non_live_locales"`
		} `json:"conflict"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload.Code != "translation_completion_required" {
		t.Fatalf("got code %q want translation_completion_required", payload.Code)
	}
	if payload.Conflict.Policy != "require_all_locales_live" {
		t.Fatalf("unexpected policy: %#v", payload.Conflict)
	}
	if len(payload.Conflict.MissingLocales) != 1 || payload.Conflict.MissingLocales[0] != "fr" {
		t.Fatalf("unexpected missing locales: %#v", payload.Conflict.MissingLocales)
	}
	if len(payload.Conflict.NonLiveLocales) != 1 || payload.Conflict.NonLiveLocales[0] != "de" {
		t.Fatalf("unexpected non-live locales: %#v", payload.Conflict.NonLiveLocales)
	}
}
