import type { CollectionField } from "$lib/api/spaces";
import type { EntryEditorWorkspacePreset } from "$lib/components/entries/entry-editor-workspace-presets";

export type EntryEditorDocumentEditingMode = "visual" | "source";
export type EntryEditorCollaborationMode = "write" | "source" | "compare" | "";

export type EntryEditorLocationRequests = {
  translationCompareLocale: string;
  collaboration: {
    fieldName: string;
    locale: string;
    shouldOpen: boolean;
    shouldInspectPersistedDraft: boolean;
    mode: EntryEditorCollaborationMode;
  };
};

const TRANSLATION_COMPARE_PARAM_KEYS = ["compare_locale"] as const;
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
    };
  }

  const collaborationModeValue = (params.get("collab_mode") ?? "").trim().toLowerCase();

  return {
    translationCompareLocale: (params.get("compare_locale") ?? "").trim().toLowerCase(),
    collaboration: {
      fieldName: (params.get("collab_field") ?? "").trim(),
      locale: (params.get("collab_locale") ?? "").trim().toLowerCase(),
      shouldOpen: readBooleanParam(params, "collab_open"),
      shouldInspectPersistedDraft: readBooleanParam(params, "inspect_shared_draft"),
      mode: collaborationModeValue === "write"
        || collaborationModeValue === "source"
        || collaborationModeValue === "compare"
        ? collaborationModeValue
        : "",
    },
  };
}

export function clearEntryEditorTranslationCompareRequest() {
  replaceCurrentSearchParams(TRANSLATION_COMPARE_PARAM_KEYS);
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

export async function maybeApplyRequestedCollaborationFocus(options: {
  request: EntryEditorLocationRequests["collaboration"];
  resolveField: (fieldName: string) => CollectionField | null;
  activeLocaleCode: string;
  documentEditingMode: EntryEditorDocumentEditingMode;
  workspacePreset: EntryEditorWorkspacePreset;
  clearRequest: () => void;
  touchDocumentPresenceField: (fieldName: string) => void;
  setDocumentEditingMode: (mode: EntryEditorDocumentEditingMode) => void;
  focusComparedField: (fieldName: string, mode?: "focus" | "compare") => void;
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
    options.focusComparedField(field.name, request.mode === "compare" ? "compare" : "focus");
  }
  if (request.shouldOpen && options.workspacePreset === "fullscreen") {
    options.applyWorkspacePreset("write");
  }
  if (request.shouldInspectPersistedDraft) {
    await options.inspectPersistedSharedDraft(field);
  }
  return true;
}
