import type { ReviewThreadTargetSummary } from "$lib/api/content";
import type { CollectionField } from "$lib/api/spaces";

export type EntryEditorWorkspacePreset = "write" | "collaborate" | "structured" | "review" | "fullscreen";
export type EntryEditorDocumentEditingMode = "visual" | "source";
export type EntryEditorReviewFilter = "all" | "pending_suggestions" | "applied_suggestions" | "comments";
export type EntryEditorCollaborationMode = "write" | "source" | "review" | "compare" | "";

export type EntryEditorReviewAnchor = {
  from: number;
  to: number;
} | null;

export type EntryEditorLocationRequests = {
  translationCompareLocale: string;
  collaboration: {
    fieldName: string;
    locale: string;
    shouldOpen: boolean;
    shouldInspectPersistedDraft: boolean;
    mode: EntryEditorCollaborationMode;
  };
  review: {
    fieldName: string;
    threadId: string;
    filter: EntryEditorReviewFilter;
    openReview: boolean;
    openCompare: boolean;
    compareFieldName: string;
    anchor: EntryEditorReviewAnchor;
  };
};

const TRANSLATION_COMPARE_PARAM_KEYS = ["compare_locale"] as const;
const REVIEW_PARAM_KEYS = [
  "review_field",
  "review_thread",
  "review_filter",
  "open_review",
  "review_compare",
  "compare_field",
  "review_anchor_from",
  "review_anchor_to",
] as const;
const COLLABORATION_PARAM_KEYS = [
  "collab_field",
  "collab_locale",
  "collab_open",
  "collab_mode",
  "inspect_shared_draft",
] as const;

function readCurrentSearchParams(): URLSearchParams | null {
  if (typeof window === "undefined") return null;
  return new URLSearchParams(window.location.search);
}

function readBooleanParam(params: URLSearchParams, key: string): boolean {
  const value = (params.get(key) ?? "").trim().toLowerCase();
  return value === "1" || value === "true" || value === "yes";
}

function replaceCurrentSearchParams(deleteKeys: readonly string[]) {
  if (typeof window === "undefined") return;
  const url = new URL(window.location.href);
  for (const key of deleteKeys) {
    url.searchParams.delete(key);
  }
  window.history.replaceState({}, "", `${url.pathname}${url.search}${url.hash}`);
}

export function readEntryEditorLocationRequests(): EntryEditorLocationRequests {
  const params = readCurrentSearchParams();
  if (!params) {
    return {
      translationCompareLocale: "",
      collaboration: {
        fieldName: "",
        locale: "",
        shouldOpen: false,
        shouldInspectPersistedDraft: false,
        mode: "",
      },
      review: {
        fieldName: "",
        threadId: "",
        filter: "all",
        openReview: false,
        openCompare: false,
        compareFieldName: "",
        anchor: null,
      },
    };
  }

  const reviewFilterValue = (params.get("review_filter") ?? "").trim().toLowerCase();
  const collaborationModeValue = (params.get("collab_mode") ?? "").trim().toLowerCase();
  const reviewAnchorFrom = Number(params.get("review_anchor_from") ?? "");
  const reviewAnchorTo = Number(params.get("review_anchor_to") ?? "");

  return {
    translationCompareLocale: (params.get("compare_locale") ?? "").trim().toLowerCase(),
    collaboration: {
      fieldName: (params.get("collab_field") ?? "").trim(),
      locale: (params.get("collab_locale") ?? "").trim().toLowerCase(),
      shouldOpen: readBooleanParam(params, "collab_open"),
      shouldInspectPersistedDraft: readBooleanParam(params, "inspect_shared_draft"),
      mode: collaborationModeValue === "write"
        || collaborationModeValue === "source"
        || collaborationModeValue === "review"
        || collaborationModeValue === "compare"
        ? collaborationModeValue
        : "",
    },
    review: {
      fieldName: (params.get("review_field") ?? "").trim(),
      threadId: (params.get("review_thread") ?? "").trim(),
      filter: reviewFilterValue === "pending_suggestions"
        || reviewFilterValue === "applied_suggestions"
        || reviewFilterValue === "comments"
        ? reviewFilterValue
        : "all",
      openReview: readBooleanParam(params, "open_review"),
      openCompare: (params.get("review_compare") ?? "").trim().toLowerCase() === "live",
      compareFieldName: (params.get("compare_field") ?? "").trim(),
      anchor: Number.isInteger(reviewAnchorFrom) && Number.isInteger(reviewAnchorTo) && reviewAnchorFrom > 0 && reviewAnchorTo > reviewAnchorFrom
        ? { from: reviewAnchorFrom, to: reviewAnchorTo }
        : null,
    },
  };
}

export function clearEntryEditorTranslationCompareRequest() {
  replaceCurrentSearchParams(TRANSLATION_COMPARE_PARAM_KEYS);
}

export function clearEntryEditorReviewRequest() {
  replaceCurrentSearchParams(REVIEW_PARAM_KEYS);
}

export function clearEntryEditorCollaborationRequest() {
  replaceCurrentSearchParams(COLLABORATION_PARAM_KEYS);
}

export function hasRequestedCollaborationFocus(
  request: EntryEditorLocationRequests["collaboration"],
): boolean {
  return Boolean(
    request.fieldName
    || request.shouldOpen
    || request.shouldInspectPersistedDraft
    || request.mode,
  );
}

export function hasRequestedReviewFocus(
  request: EntryEditorLocationRequests["review"],
): boolean {
  return Boolean(
    request.fieldName
    || request.threadId
    || request.openReview
    || request.openCompare
    || request.compareFieldName
    || request.anchor,
  );
}

export function reviewThreadFilterHintForTarget(
  target: Pick<ReviewThreadTargetSummary, "suggested_count" | "applied_suggestion_count">,
): EntryEditorReviewFilter {
  if ((target.suggested_count ?? 0) > 0) return "pending_suggestions";
  if ((target.applied_suggestion_count ?? 0) > 0) return "applied_suggestions";
  return "comments";
}

export async function maybeApplyRequestedCollaborationFocus(options: {
  request: EntryEditorLocationRequests["collaboration"];
  resolveField: (fieldName: string) => CollectionField | null;
  activeLocaleCode: string;
  documentEditingMode: EntryEditorDocumentEditingMode;
  workspacePreset: EntryEditorWorkspacePreset;
  clearRequest: () => void;
  touchDocumentPresenceField: (fieldName: string) => void;
  setDocumentEditingMode: (mode: EntryEditorDocumentEditingMode) => void;
  focusComparedField: (fieldName: string, mode?: "focus" | "review") => void;
  applyWorkspacePreset: (preset: EntryEditorWorkspacePreset) => void;
  inspectPersistedSharedDraft: (field: CollectionField) => Promise<void> | void;
}) {
  const { request } = options;
  if (!hasRequestedCollaborationFocus(request)) return false;
  options.clearRequest();
  const field = request.fieldName ? options.resolveField(request.fieldName) : null;
  if (!field) return false;
  if (request.locale && field.localized && request.locale !== options.activeLocaleCode) {
    return false;
  }
  options.touchDocumentPresenceField(field.name);
  if (request.mode === "source") {
    if (options.documentEditingMode !== "source") {
      options.setDocumentEditingMode("source");
    }
    options.focusComparedField(field.name);
  } else {
    if (options.documentEditingMode !== "visual") {
      options.setDocumentEditingMode("visual");
    }
    options.focusComparedField(field.name, request.mode === "review" ? "review" : "focus");
  }
  if (request.shouldOpen && options.workspacePreset === "fullscreen") {
    options.applyWorkspacePreset(request.mode === "review" || request.mode === "compare" ? "review" : "collaborate");
  }
  if (request.shouldInspectPersistedDraft) {
    await options.inspectPersistedSharedDraft(field);
  }
  return true;
}

export async function maybeApplyRequestedReviewFocus(options: {
  request: EntryEditorLocationRequests["review"];
  hasLiveBaseline: boolean;
  isNew: boolean;
  workspacePreset: EntryEditorWorkspacePreset;
  clearRequest: () => void;
  resolveField: (fieldName: string) => CollectionField | null;
  openDraftToLiveCompare: (focusFieldName?: string) => Promise<void> | void;
  focusComparedField: (fieldName: string, mode?: "focus" | "review") => void;
  documentEditingMode: EntryEditorDocumentEditingMode;
  setDocumentEditingMode: (mode: EntryEditorDocumentEditingMode) => void;
  setDocumentReviewFocus: (fieldName: string, anchor: NonNullable<EntryEditorReviewAnchor>) => void;
  setFocusedReviewThreadId: (threadId: string) => void;
  setReviewThreadFilterHint: (filter: EntryEditorReviewFilter) => void;
  setRightRailOpen: (open: boolean) => void;
  applyWorkspacePreset: (preset: EntryEditorWorkspacePreset) => void;
}) {
  const { request } = options;
  if (!hasRequestedReviewFocus(request)) return false;
  options.clearRequest();

  if (request.openCompare && options.hasLiveBaseline) {
    await options.openDraftToLiveCompare(request.compareFieldName || request.fieldName);
  }

  if (request.fieldName) {
    const field = options.resolveField(request.fieldName);
    if (field) {
      options.focusComparedField(request.fieldName, "review");
      options.setReviewThreadFilterHint(request.filter);
      if (request.anchor) {
        if (options.documentEditingMode !== "visual") {
          options.setDocumentEditingMode("visual");
        }
        options.setDocumentReviewFocus(request.fieldName, request.anchor);
      }
      if (request.threadId) {
        options.setFocusedReviewThreadId(request.threadId);
        options.setRightRailOpen(true);
      }
      return true;
    }
  }

  if (request.threadId && !options.isNew) {
    options.setFocusedReviewThreadId(request.threadId);
    options.setReviewThreadFilterHint(request.filter);
    options.setRightRailOpen(true);
    if (options.workspacePreset === "fullscreen") {
      options.applyWorkspacePreset("collaborate");
    }
  }

  if (request.openReview && !options.isNew) {
    options.setReviewThreadFilterHint(request.filter);
    options.setRightRailOpen(true);
    if (options.workspacePreset === "fullscreen") {
      options.applyWorkspacePreset("collaborate");
    }
  }

  return true;
}
