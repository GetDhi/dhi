import type { EntryVersion } from "$lib/api/content";
import type { CollectionField } from "$lib/api/spaces";
import { normalizeSourceDocument } from "$lib/components/entries/entry-editor-source-utils";

export type SourceDraftState = {
  sourceDrafts: Record<string, string>;
  sourceLiveDrafts: Record<string, string>;
  sourceErrors: Record<string, string>;
  sourceLiveDrift: Record<string, boolean>;
};

export type CompareState = {
  compareFocusedField: string;
};

export function syncSourceDraftState(options: {
  fieldName: string;
  value: unknown;
  documentEditingMode: "visual" | "source";
  state: SourceDraftState;
}): SourceDraftState {
  const nextDraft = normalizeSourceDocument(options.value);
  const previousLiveDraft = options.state.sourceLiveDrafts[options.fieldName];
  const currentLocalDraft = options.state.sourceDrafts[options.fieldName];
  const preserveLocalSourceDraft =
    options.documentEditingMode === "source"
    && typeof currentLocalDraft === "string"
    && typeof previousLiveDraft === "string"
    && currentLocalDraft !== previousLiveDraft;

  const nextState: SourceDraftState = {
    sourceDrafts: { ...options.state.sourceDrafts },
    sourceLiveDrafts: {
      ...options.state.sourceLiveDrafts,
      [options.fieldName]: nextDraft,
    },
    sourceErrors: { ...options.state.sourceErrors },
    sourceLiveDrift: { ...options.state.sourceLiveDrift },
  };

  if (preserveLocalSourceDraft) {
    nextState.sourceLiveDrift[options.fieldName] = currentLocalDraft !== nextDraft;
    return nextState;
  }

  nextState.sourceDrafts[options.fieldName] = nextDraft;
  delete nextState.sourceLiveDrift[options.fieldName];
  delete nextState.sourceErrors[options.fieldName];
  return nextState;
}

export function updateSourceDraftState(options: {
  fieldName: string;
  raw: string;
  state: SourceDraftState;
}): SourceDraftState {
  const nextState: SourceDraftState = {
    sourceDrafts: {
      ...options.state.sourceDrafts,
      [options.fieldName]: options.raw,
    },
    sourceLiveDrafts: { ...options.state.sourceLiveDrafts },
    sourceErrors: { ...options.state.sourceErrors },
    sourceLiveDrift: { ...options.state.sourceLiveDrift },
  };
  try {
    JSON.parse(options.raw);
    delete nextState.sourceErrors[options.fieldName];
  } catch (err) {
    nextState.sourceErrors[options.fieldName] = err instanceof Error ? err.message : "Invalid JSON";
  }
  return nextState;
}

export function resetSourceDraftState(options: {
  fieldName: string;
  nextDraft: string;
  state: SourceDraftState;
}): SourceDraftState {
  const nextState: SourceDraftState = {
    sourceDrafts: {
      ...options.state.sourceDrafts,
      [options.fieldName]: options.nextDraft,
    },
    sourceLiveDrafts: { ...options.state.sourceLiveDrafts },
    sourceErrors: { ...options.state.sourceErrors },
    sourceLiveDrift: { ...options.state.sourceLiveDrift },
  };
  delete nextState.sourceErrors[options.fieldName];
  delete nextState.sourceLiveDrift[options.fieldName];
  return nextState;
}

export function commitSourceDraftState(options: {
  fieldName: string;
  parsed: unknown;
  state: SourceDraftState;
}): SourceDraftState {
  const normalized = normalizeSourceDocument(options.parsed);
  const nextState: SourceDraftState = {
    sourceDrafts: {
      ...options.state.sourceDrafts,
      [options.fieldName]: normalized,
    },
    sourceLiveDrafts: {
      ...options.state.sourceLiveDrafts,
      [options.fieldName]: normalized,
    },
    sourceErrors: { ...options.state.sourceErrors },
    sourceLiveDrift: { ...options.state.sourceLiveDrift },
  };
  delete nextState.sourceErrors[options.fieldName];
  delete nextState.sourceLiveDrift[options.fieldName];
  return nextState;
}

export function buildVersionCompareState(options: {
  leftVersion: EntryVersion;
  rightVersion: EntryVersion;
  visibleFields: CollectionField[];
  focusedFieldName: string;
}): CompareState {
  return {
    compareFocusedField: options.focusedFieldName,
  };
}

export function buildDraftLiveCompareState(options: {
  liveVersion: EntryVersion;
  draftSnapshot: EntryVersion;
  visibleFields: CollectionField[];
  focusedFieldName: string;
}): CompareState {
  return {
    compareFocusedField: options.focusedFieldName,
  };
}

export function buildTranslationCompareState(options: {
  currentSnapshot: EntryVersion;
  targetSnapshot: EntryVersion;
  currentLocaleLabel: string;
  targetLocaleLabel: string;
  targetStatusLabel: string;
  visibleFields: CollectionField[];
  focusedFieldName: string;
  defaultLocale: string;
}): CompareState {
  return {
    compareFocusedField: options.focusedFieldName,
  };
}
