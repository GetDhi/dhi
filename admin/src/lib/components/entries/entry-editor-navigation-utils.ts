import type { CollectionField } from "$lib/api/spaces";
import type { EntryEditorWorkspacePreset } from "$lib/components/entries/entry-editor-workspace-presets";
export type EntryEditorDocumentEditingMode = "visual" | "source";
export type EntryEditorLocationRequests = {
  translationCompareLocale: string;
};
const TRANSLATION_COMPARE_PARAM_KEYS = ["compare_locale"] as const;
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
    };
  }
  return {
    translationCompareLocale: (params.get("compare_locale") ?? "").trim().toLowerCase(),
  };
}
export function clearEntryEditorTranslationCompareRequest() {
  replaceCurrentSearchParams(TRANSLATION_COMPARE_PARAM_KEYS);
}
