import type { DocumentSessionState } from "$lib/api/collaboration";

export type DocumentSessionStateMaps = {
  states: Record<string, DocumentSessionState | null>;
  pendingStates: Record<string, DocumentSessionState | null>;
  loading: Record<string, boolean>;
  saving: Record<string, boolean>;
  syncErrors: Record<string, string>;
  syncedSnapshots: Record<string, string>;
  loadTokens: Record<string, string>;
};

export function emptyDocumentSessionStateMaps(): DocumentSessionStateMaps {
  return {
    states: {},
    pendingStates: {},
    loading: {},
    saving: {},
    syncErrors: {},
    syncedSnapshots: {},
    loadTokens: {},
  };
}

export function documentSessionStateForField(
  maps: DocumentSessionStateMaps,
  fieldName: string,
): DocumentSessionState | null {
  return maps.states[fieldName] ?? null;
}

export function pendingDocumentSessionStateForField(
  maps: DocumentSessionStateMaps,
  fieldName: string,
): DocumentSessionState | null {
  return maps.pendingStates[fieldName] ?? null;
}

export function documentSessionLoadingField(
  maps: DocumentSessionStateMaps,
  fieldName: string,
): boolean {
  return Boolean(maps.loading[fieldName]);
}

export function documentSessionSyncing(
  maps: DocumentSessionStateMaps,
  fieldName: string,
): boolean {
  return Boolean(maps.saving[fieldName]);
}

export function documentSessionSyncError(
  maps: DocumentSessionStateMaps,
  fieldName: string,
): string {
  return maps.syncErrors[fieldName] ?? "";
}

export function documentSessionHasUnsyncedLocalChanges(
  maps: DocumentSessionStateMaps,
  fieldName: string,
  currentSnapshot: string,
): boolean {
  return maps.syncedSnapshots[fieldName] !== currentSnapshot;
}

export function withDocumentSessionLoading(
  maps: DocumentSessionStateMaps,
  fieldName: string,
  isLoading: boolean,
): DocumentSessionStateMaps {
  return {
    ...maps,
    loading: {
      ...maps.loading,
      [fieldName]: isLoading,
    },
  };
}

export function withDocumentSessionSaving(
  maps: DocumentSessionStateMaps,
  fieldName: string,
  isSaving: boolean,
): DocumentSessionStateMaps {
  return {
    ...maps,
    saving: {
      ...maps.saving,
      [fieldName]: isSaving,
    },
  };
}

export function withDocumentSessionError(
  maps: DocumentSessionStateMaps,
  fieldName: string,
  message: string,
): DocumentSessionStateMaps {
  return {
    ...maps,
    syncErrors: {
      ...maps.syncErrors,
      [fieldName]: message,
    },
  };
}

export function clearDocumentSessionError(
  maps: DocumentSessionStateMaps,
  fieldName: string,
): DocumentSessionStateMaps {
  if (!maps.syncErrors[fieldName]) return maps;
  const nextErrors = { ...maps.syncErrors };
  delete nextErrors[fieldName];
  return {
    ...maps,
    syncErrors: nextErrors,
  };
}

export function withMissingDocumentSessionState(
  maps: DocumentSessionStateMaps,
  fieldName: string,
): DocumentSessionStateMaps {
  return {
    ...maps,
    states: {
      ...maps.states,
      [fieldName]: null,
    },
    pendingStates: {
      ...maps.pendingStates,
      [fieldName]: null,
    },
  };
}

export function withPendingDocumentSessionState(
  maps: DocumentSessionStateMaps,
  fieldName: string,
  state: DocumentSessionState,
): DocumentSessionStateMaps {
  return {
    ...maps,
    states: {
      ...maps.states,
      [fieldName]: state,
    },
    pendingStates: {
      ...maps.pendingStates,
      [fieldName]: state,
    },
  };
}

export function withAppliedDocumentSessionState(
  maps: DocumentSessionStateMaps,
  fieldName: string,
  state: DocumentSessionState,
  syncedSnapshot: string,
): DocumentSessionStateMaps {
  return {
    ...maps,
    states: {
      ...maps.states,
      [fieldName]: state,
    },
    pendingStates: {
      ...maps.pendingStates,
      [fieldName]: null,
    },
    syncedSnapshots: {
      ...maps.syncedSnapshots,
      [fieldName]: syncedSnapshot,
    },
  };
}

export function withDismissedPendingDocumentSessionState(
  maps: DocumentSessionStateMaps,
  fieldName: string,
): DocumentSessionStateMaps {
  const pending = maps.pendingStates[fieldName] ?? null;
  if (!pending) return maps;
  return {
    ...maps,
    states: {
      ...maps.states,
      [fieldName]: pending,
    },
    pendingStates: {
      ...maps.pendingStates,
      [fieldName]: null,
    },
  };
}

export function withDocumentSessionLoadToken(
  maps: DocumentSessionStateMaps,
  fieldName: string,
  token: string,
): DocumentSessionStateMaps {
  return {
    ...maps,
    loadTokens: {
      ...maps.loadTokens,
      [fieldName]: token,
    },
  };
}
