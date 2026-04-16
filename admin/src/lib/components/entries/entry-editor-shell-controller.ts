import { ApiError } from "$lib/api/client";
import { collaborationApi, type EntryLease } from "$lib/api/collaboration";
import { extensionsApi, type ExtensionBlockType, type ExtensionFieldType } from "$lib/api/extensions";
import { contentApi, type Entry, type EntryReviewState, type TranslationInfo } from "$lib/api/content";
import { spacesApi, type Collection, type SiteSettings } from "$lib/api/spaces";
import { systemApi, type RuntimeStatus } from "$lib/api/system";
import { toast } from "$lib/stores/toast.svelte";
import { emptyDocumentSessionStateMaps, type DocumentSessionStateMaps } from "$lib/components/entries/entry-editor-document-session-utils";
import {
  buildLoadedEntryEditorState,
  buildNewEntryEditorState,
} from "$lib/components/entries/entry-editor-entry-state-utils";
import { clearEntryEditorTranslationCompareRequest, readEntryEditorLocationRequests } from "$lib/components/entries/entry-editor-navigation-utils";
import {
  buildEntryEditorWorkspaceChromeState,
  normalizeEntryEditorWorkspacePreset,
  type EntryEditorDocumentEditingMode,
  type EntryEditorReviewLayout,
  type EntryEditorWorkspacePreset,
} from "$lib/components/entries/entry-editor-workspace-presets";
import type { DocumentCollabSession, DocumentCollabSessionSnapshot } from "$lib/collaboration/document-collab";
type CommentMode = "inherit" | "disabled" | "open" | "closed";

type LoadedEditorState = {
  formData: Record<string, unknown>;
  status: string;
  commentMode: CommentMode;
  scheduledAt: string;
  currentLocale: string;
  reviewState: EntryReviewState | null;
  lastSavedData: string;
};

type NewEditorState = {
  formData: Record<string, unknown>;
  status: string;
  commentMode: CommentMode;
  scheduledAt: string;
  currentLocale: string;
  reviewState: EntryReviewState | null;
  lastSavedData: string;
};

type ShellControllerOptions = {
  getSpaceSlug: () => string;
  getCollectionName: () => string;
  getEntryId: () => string;
  getIsNew: () => boolean;
  getCanReviewEntries: () => boolean;
  getCanApproveEntries: () => boolean;
  getCanOverrideLocks: () => boolean;
  getEffectiveEntryLockingMode: () => string;
  getCollectionLocalized: () => boolean;
  getLocalizationActive: () => boolean;
  getDocumentCollaborationRealtimeEnabled: () => boolean;
  getDocumentCollaborationCrdtEnabled: () => boolean;
  getDocumentFields: () => Array<{ name: string }>;
  getDocumentFieldLocale: (field: { name: string; localized?: boolean }) => string;
  getActivePresenceDocumentField: () => { name: string } | null;
  getCurrentLocale: () => string;
  getDefaultLocale: () => string;
  getEntry: () => Entry | null;
  setEntry: (entry: Entry | null) => void;
  setCollection: (collection: Collection | null) => void;
  setExtensionFieldTypes: (types: ExtensionFieldType[]) => void;
  setExtensionBlockTypes: (types: ExtensionBlockType[]) => void;
  setLocalizationEnabled: (enabled: boolean) => void;
  setAvailableLocales: (locales: { code: string; label: string; direction?: "ltr" | "rtl" }[]) => void;
  setDefaultLocale: (locale: string) => void;
  setCollaborationSettings: (settings: Record<string, unknown>) => void;
  setFormData: (data: Record<string, unknown>) => void;
  setStatus: (status: string) => void;
  setCommentMode: (mode: CommentMode) => void;
  setScheduledAt: (value: string) => void;
  setCurrentLocale: (locale: string) => void;
  setReviewState: (state: EntryReviewState | null) => void;
  setCurrentLease: (lease: EntryLease | null) => void;
  setLeaseBlockedBy: (lease: EntryLease | null) => void;
  setLastSavedData: (snapshot: string) => void;
  applyDocumentSessionMaps: (maps: DocumentSessionStateMaps) => void;
  setTranslations: (translations: TranslationInfo[]) => void;
  setSourceDrafts: (drafts: Record<string, string>) => void;
  setSourceLiveDrafts: (drafts: Record<string, string>) => void;
  setSourceErrors: (errors: Record<string, string>) => void;
  setSourceLiveDrift: (drift: Record<string, boolean>) => void;
  setLoading: (loading: boolean) => void;
  setRuntimeStatus: (status: RuntimeStatus | null) => void;
  setSchedulerStatusLoading: (loading: boolean) => void;
  getRuntimeRequestedSpace: () => string;
  setRuntimeRequestedSpace: (space: string) => void;
  getLoadRequestedKey: () => string;
  setLoadRequestedKey: (key: string) => void;
  getLeaseBootstrapKey: () => string;
  setLeaseBootstrapKey: (key: string) => void;
  getEntryTitle: () => string;
  formatDateTimeLocal: (value: string | null | undefined) => string;
  editorSnapshot: (
    data: Record<string, unknown>,
    status: string,
    commentMode: CommentMode,
    scheduledAt: string | null | undefined,
    locale: string,
  ) => string;
  syncLeaseStateFromEntry: (entry: Entry | null) => void;
  maybeOpenRequestedTranslationCompare: (locale: string) => Promise<void>;
  maybeOpenRequestedCollaborationFocus: (request?: ReturnType<typeof readEntryEditorLocationRequests>["collaboration"]) => Promise<void>;
  maybeOpenRequestedReviewFocus: (request?: ReturnType<typeof readEntryEditorLocationRequests>["review"]) => Promise<void>;
  setWorkspacePreset: (preset: EntryEditorWorkspacePreset) => void;
  getEditorDefaultWorkspace: () => EntryEditorWorkspacePreset;
  availableWorkspacePresetValues: () => EntryEditorWorkspacePreset[];
  getCurrentLease: () => EntryLease | null;
  getLeaseRenewTimer: () => ReturnType<typeof setInterval> | undefined;
  setLeaseRenewTimer: (timer: ReturnType<typeof setInterval> | undefined) => void;
  collaborationSetLocation: (location: {
    path: string;
    label: string;
    collection?: string;
    entryId?: string;
    fieldName?: string;
    locale?: string;
    documentSession?: string;
    workspace?: string;
    activityKind?: string;
    threadId?: string;
    status: "online" | "editing";
  }) => void;
  getDocumentSessionForField: (field: { name: string }) => string;
  getCurrentPresenceActivity: () => { workspace?: string; activityKind?: string; threadId?: string; fieldLabel?: string };
  getLocationSignature: () => string;
  setLocationSignature: (signature: string) => void;
  getGetLocaleLabel: () => (code: string) => string;
  getEntryCollaborators: () => Array<{ status?: string; name?: string | null }>;
  setSoftWarningBy: (user: { status?: string; name?: string | null } | null) => void;
  getShellStorageKey: () => string;
  getWorkspacePrefsLoaded: () => boolean;
  setWorkspacePrefsLoaded: (loaded: boolean) => void;
  getLeftRailOpen: () => boolean;
  setLeftRailOpen: (open: boolean) => void;
  getRightRailOpen: () => boolean;
  setRightRailOpen: (open: boolean) => void;
  getPreviewOpen: () => boolean;
  setPreviewOpen: (open: boolean) => void;
  getReviewSurfaceOpen: () => boolean;
  setReviewSurfaceOpen: (open: boolean) => void;
  getReviewLayout: () => EntryEditorReviewLayout;
  setReviewLayout: (layout: EntryEditorReviewLayout) => void;
  getWorkspacePreset: () => EntryEditorWorkspacePreset;
  getDocumentEditingMode: () => EntryEditorDocumentEditingMode;
  setDocumentEditingMode: (mode: EntryEditorDocumentEditingMode) => void;
  getCanUseSourceMode: () => boolean;
  getPreviewEnabled: () => boolean;
  getPreviewMode: () => string;
  getLocalStorage: () => Storage | null;
  getDocumentSessionSaveTimers: () => Map<string, ReturnType<typeof setTimeout>>;
  getDocumentSessionSavePromises: () => Map<string, Promise<DocumentSessionStateMaps[keyof DocumentSessionStateMaps] | null> | Promise<unknown>>;
  destroyAllDocumentRuntimeSessions: () => void;
  getDocumentRuntimeUsesFallback: (fieldName: string) => boolean;
  getDocumentRuntimeSessions: () => Map<string, DocumentCollabSession>;
  getDocumentRuntimeUnsubs: () => Map<string, () => void>;
  setDocumentRuntimeState: (state: Record<string, DocumentCollabSessionSnapshot | null>) => void;
  getDocumentRuntimeState: () => Record<string, DocumentCollabSessionSnapshot | null>;
  collaborationLatestDocumentStateNotice: (sessionKey: string) => { version: number } | null;
  getDocumentSessionStates: () => Record<string, { version: number } | null>;
  getDocumentSessionLoadTokens: () => Record<string, string>;
  documentSessionMaps: () => DocumentSessionStateMaps;
  withDocumentSessionLoadToken: (maps: DocumentSessionStateMaps, fieldName: string, token: string) => DocumentSessionStateMaps;
  loadDocumentSession: (field: { name: string; localized?: boolean }) => Promise<void>;
  createDocumentRuntimeSession: (field: { name: string; localized?: boolean }, sessionKey: string) => {
    session: DocumentCollabSession;
    unsubscribe: () => void;
  } | null;
};

export function createEntryEditorShellController(options: ShellControllerOptions) {
  function applyWorkspacePreset(nextPreset: EntryEditorWorkspacePreset) {
    const normalizedPreset = normalizeEntryEditorWorkspacePreset(nextPreset, options.getEditorDefaultWorkspace());
    const allowedPresets = options.availableWorkspacePresetValues();
    const resolvedPreset = allowedPresets.includes(normalizedPreset)
      ? normalizedPreset
      : options.getEditorDefaultWorkspace();
    const chromeState = buildEntryEditorWorkspaceChromeState({
      preset: resolvedPreset,
      previewEnabled: options.getPreviewEnabled(),
    });
    options.setWorkspacePreset(chromeState.preset);
    options.setLeftRailOpen(chromeState.leftRailOpen);
    options.setRightRailOpen(chromeState.rightRailOpen);
    options.setPreviewOpen(chromeState.previewOpen);
    options.setReviewSurfaceOpen(chromeState.reviewSurfaceOpen);
    options.setReviewLayout(chromeState.reviewLayout);
  }

  async function loadRuntimeStatus(requestedSpace: string) {
    options.setSchedulerStatusLoading(true);
    try {
      const res = await systemApi.runtime();
      options.setRuntimeStatus(res.runtime);
    } catch {
      options.setRuntimeStatus(null);
    } finally {
      options.setSchedulerStatusLoading(false);
      if (options.getSpaceSlug() !== requestedSpace) {
        options.setRuntimeRequestedSpace("");
      }
    }
  }

  async function load(requestKey: string) {
    const spaceSlug = options.getSpaceSlug();
    if (!spaceSlug) return;
    options.setLoading(true);
    try {
      const [colRes, spaceRes, extRes] = await Promise.all([
        spacesApi.getCollection(spaceSlug, options.getCollectionName()),
        spacesApi.get(spaceSlug),
        extensionsApi.list(spaceSlug),
      ]);

      options.setCollection(colRes.collection);
      const enabledExtensions = (extRes.extensions ?? []).filter((item) => item.installed && item.enabled);
      options.setExtensionFieldTypes(enabledExtensions.flatMap((item) => item.field_types ?? []));
      options.setExtensionBlockTypes(enabledExtensions.flatMap((item) => item.block_types ?? []));

      const settings = (spaceRes.space.site ?? {}) as Partial<SiteSettings>;
      options.setLocalizationEnabled(settings.localization?.enabled ?? false);
      options.setAvailableLocales(settings.localization?.locales ?? []);
      options.setDefaultLocale(settings.localization?.default_locale ?? "en");
      options.setCollaborationSettings((settings.collaboration ?? {}) as Record<string, unknown>);

      const locationRequests = readEntryEditorLocationRequests();
      const nextLocalizationActive = Boolean(colRes.collection.schema?.localized && (settings.localization?.enabled ?? false));
      if (!nextLocalizationActive && locationRequests.translationCompareLocale) {
        clearEntryEditorTranslationCompareRequest();
      }

      if (!options.getIsNew()) {
        const entryRes = await contentApi.get(spaceSlug, options.getCollectionName(), options.getEntryId());
        options.setEntry(entryRes.entry);
        const loadedState = buildLoadedEntryEditorState({
          entry: entryRes.entry,
          defaultLocale: settings.localization?.default_locale ?? "en",
          formatDateTimeLocal: options.formatDateTimeLocal,
          editorSnapshot: options.editorSnapshot,
        }) as LoadedEditorState;
        options.setFormData(loadedState.formData);
        options.setStatus(loadedState.status);
        options.setCommentMode(loadedState.commentMode);
        options.setScheduledAt(loadedState.scheduledAt);
        options.setCurrentLocale(loadedState.currentLocale);
        options.setReviewState(loadedState.reviewState);
        options.syncLeaseStateFromEntry(entryRes.entry);
        options.applyDocumentSessionMaps(emptyDocumentSessionStateMaps());
        options.setLastSavedData(loadedState.lastSavedData);

        if (nextLocalizationActive) {
          try {
            const transRes = await contentApi.listTranslations(spaceSlug, options.getCollectionName(), options.getEntryId());
            options.setTranslations(transRes.translations ?? []);
          } catch {
            options.setTranslations(entryRes.entry.translations ?? []);
          }
          await options.maybeOpenRequestedTranslationCompare(locationRequests.translationCompareLocale);
        }
        await options.maybeOpenRequestedCollaborationFocus(locationRequests.collaboration);
        await options.maybeOpenRequestedReviewFocus(locationRequests.review);
      } else {
        const newState = buildNewEntryEditorState({
          collection: colRes.collection,
          defaultLocale: settings.localization?.default_locale ?? "en",
          editorSnapshot: options.editorSnapshot,
        }) as NewEditorState;
        options.setFormData(newState.formData);
        options.setStatus(newState.status);
        options.setCommentMode(newState.commentMode);
        options.setScheduledAt(newState.scheduledAt);
        options.setCurrentLocale(newState.currentLocale);
        options.setEntry(null);
        options.setReviewState(newState.reviewState);
        options.setCurrentLease(null);
        options.setLeaseBlockedBy(null);
        options.applyDocumentSessionMaps(emptyDocumentSessionStateMaps());
        options.setLastSavedData(newState.lastSavedData);
      }

      options.setSourceDrafts({});
      options.setSourceLiveDrafts({});
      options.setSourceErrors({});
      options.setSourceLiveDrift({});
    } catch {
      toast.error("Failed to load");
    } finally {
      options.setLoading(false);
      const currentKey = options.getSpaceSlug() && options.getCollectionName()
        ? `${options.getSpaceSlug()}:${options.getCollectionName()}:${options.getEntryId()}`
        : "";
      if (options.getLoadRequestedKey() === requestKey && currentKey !== requestKey) {
        options.setLoadRequestedKey("");
      }
    }
  }

  async function loadReviewState(targetEntryId: string) {
    const spaceSlug = options.getSpaceSlug();
    if (!spaceSlug || !targetEntryId) {
      options.setReviewState(null);
      return;
    }
    try {
      const res = await contentApi.getReviewState(spaceSlug, options.getCollectionName(), targetEntryId);
      options.setReviewState(res.review_state);
    } catch {
      options.setReviewState(null);
    }
  }

  async function loadReviewParticipants() {
    const spaceSlug = options.getSpaceSlug();
    if (!spaceSlug || (!options.getCanReviewEntries() && !options.getCanApproveEntries())) {
      return [];
    }
    try {
      const res = await contentApi.listReviewParticipants(spaceSlug, options.getCollectionName());
      return res.reviewers ?? [];
    } catch {
      return [];
    }
  }

  async function acquireLease(force: boolean) {
    const spaceSlug = options.getSpaceSlug();
    if (!spaceSlug || options.getIsNew() || !options.getEntryId()) return;
    try {
      const { lease } = await collaborationApi.acquireLease(
        spaceSlug,
        options.getCollectionName(),
        options.getEntryId(),
        force,
      );
      options.setCurrentLease(lease);
      options.setLeaseBlockedBy(null);
      options.collaborationSetLocation({
        path: `/content/${options.getCollectionName()}/${options.getEntryId()}`,
        label: options.getEntryTitle() ? `Editing: ${options.getEntryTitle()}` : "Editing entry",
        collection: options.getCollectionName(),
        entryId: options.getEntryId(),
        status: "editing",
      });
    } catch (err) {
      if (err instanceof ApiError && err.status === 409) {
        options.setLeaseBlockedBy(((err.data as { conflict?: { lease?: EntryLease } }).conflict?.lease ?? null));
        options.setCurrentLease(null);
        return;
      }
      throw err;
    }
  }

  async function inspectLease() {
    const spaceSlug = options.getSpaceSlug();
    if (!spaceSlug || options.getIsNew() || !options.getEntryId()) return;
    if (options.getEffectiveEntryLockingMode() === "soft_warning") {
      options.setCurrentLease(null);
      options.setLeaseBlockedBy(null);
      return;
    }
    try {
      const { lease } = await collaborationApi.getLease(
        spaceSlug,
        options.getCollectionName(),
        options.getEntryId(),
      );
      options.setCurrentLease(lease?.is_current ? lease : null);
      options.setLeaseBlockedBy(lease && !lease.is_current ? lease : null);
      if (!lease) {
        await acquireLease(false);
      }
    } catch {
      options.setCurrentLease(null);
      options.setLeaseBlockedBy(null);
    }
  }

  function stopLeaseRenewal() {
    const timer = options.getLeaseRenewTimer();
    if (timer) {
      clearInterval(timer);
      options.setLeaseRenewTimer(undefined);
    }
  }

  function startLeaseRenewal() {
    stopLeaseRenewal();
    if (options.getIsNew() || !options.getEntryId() || options.getEffectiveEntryLockingMode() === "soft_warning") return;
    const timer = setInterval(async () => {
      const spaceSlug = options.getSpaceSlug();
      const lease = options.getCurrentLease();
      if (!spaceSlug || !lease) return;
      try {
        const { lease: renewedLease } = await collaborationApi.renewLease(
          spaceSlug,
          options.getCollectionName(),
          options.getEntryId(),
        );
        options.setCurrentLease(renewedLease);
      } catch (err) {
        if (err instanceof ApiError && err.status === 409) {
          options.setLeaseBlockedBy(((err.data as { conflict?: { lease?: EntryLease } }).conflict?.lease ?? null));
          options.setCurrentLease(null);
          toast.error("Your editing lease was taken over. Reload to continue.");
        }
      }
    }, 45000);
    options.setLeaseRenewTimer(timer);
  }

  async function releaseLease() {
    const spaceSlug = options.getSpaceSlug();
    if (!spaceSlug || options.getIsNew() || !options.getEntryId()) return;
    try {
      await collaborationApi.releaseLease(spaceSlug, options.getCollectionName(), options.getEntryId());
    } catch {
      // best effort
    }
  }

  async function takeoverEditing() {
    if (!options.getCanOverrideLocks()) {
      toast.error("Lock override access is required to take over editing");
      return;
    }
    try {
      await acquireLease(true);
      toast.success("You now have the editing lock");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to take over editing");
    }
  }

  function syncActivePresenceField(activeFieldName: string): string {
    const fields = options.getDocumentFields();
    if (fields.length === 0) {
      return "";
    }
    if (!fields.some((field) => field.name === activeFieldName)) {
      return fields[0]?.name ?? "";
    }
    return activeFieldName;
  }

  function maybeQueueFallbackDocumentSessionLoad() {
    const entry = options.getEntry();
    const field = options.getActivePresenceDocumentField();
    if (!entry || options.getIsNew() || !options.getDocumentCollaborationRealtimeEnabled()) {
      options.applyDocumentSessionMaps({
        ...options.documentSessionMaps(),
        loadTokens: {},
      });
      return;
    }
    if (!field) return;
    if (!options.getDocumentRuntimeUsesFallback(field.name)) return;
    const sessionKey = options.getDocumentSessionForField(field);
    if (!sessionKey) return;
    const currentState = options.getDocumentSessionStates()[field.name];
    const remoteNotice = options.collaborationLatestDocumentStateNotice(sessionKey);
    const needsInitialLoad = !currentState;
    const needsRemoteRefresh = Boolean(remoteNotice && (!currentState || remoteNotice.version > currentState.version));
    if (!needsInitialLoad && !needsRemoteRefresh) return;
    const token = needsRemoteRefresh ? `${sessionKey}:${remoteNotice?.version ?? 0}` : `${sessionKey}:initial`;
    if (options.getDocumentSessionLoadTokens()[field.name] === token) return;
    options.applyDocumentSessionMaps(
      options.withDocumentSessionLoadToken(options.documentSessionMaps(), field.name, token),
    );
    void options.loadDocumentSession(field);
  }

  function syncDocumentRuntimeSessions() {
    const realtimeEnabled = Boolean(
      options.getSpaceSlug() &&
      options.getEntry()?.id &&
      !options.getIsNew() &&
      options.getDocumentCollaborationRealtimeEnabled() &&
      options.getDocumentCollaborationCrdtEnabled(),
    );
    if (!realtimeEnabled) {
      options.destroyAllDocumentRuntimeSessions();
      return;
    }

    const activeFieldNames = new Set(options.getDocumentFields().map((field) => field.name));
    for (const [fieldName] of options.getDocumentRuntimeSessions()) {
      if (!activeFieldNames.has(fieldName)) {
        const unsubscribe = options.getDocumentRuntimeUnsubs().get(fieldName);
        if (unsubscribe) {
          unsubscribe();
          options.getDocumentRuntimeUnsubs().delete(fieldName);
        }
        const session = options.getDocumentRuntimeSessions().get(fieldName);
        if (session) {
          session.destroy();
          options.getDocumentRuntimeSessions().delete(fieldName);
        }
        options.setDocumentRuntimeState({
          ...options.getDocumentRuntimeState(),
          [fieldName]: null,
        });
      }
    }

    for (const field of options.getDocumentFields()) {
      const expectedSessionKey = options.getDocumentSessionForField(field);
      const current = options.getDocumentRuntimeSessions().get(field.name);
      if (current && current.sessionKey === expectedSessionKey) {
        continue;
      }
      if (current) {
        const unsubscribe = options.getDocumentRuntimeUnsubs().get(field.name);
        if (unsubscribe) {
          unsubscribe();
          options.getDocumentRuntimeUnsubs().delete(field.name);
        }
        current.destroy();
        options.getDocumentRuntimeSessions().delete(field.name);
      }
      const created = options.createDocumentRuntimeSession(field, expectedSessionKey);
      if (!created) continue;
      options.getDocumentRuntimeSessions().set(field.name, created.session);
      options.getDocumentRuntimeUnsubs().set(field.name, created.unsubscribe);
    }
  }

  function syncCollaborationLocation() {
    const entry = options.getEntry();
    if (!entry || options.getIsNew()) return;
    const activeDocumentField = options.getActivePresenceDocumentField();
    const activeDocumentLocale = activeDocumentField ? options.getDocumentFieldLocale(activeDocumentField) : "";
    const documentSession = activeDocumentField ? options.getDocumentSessionForField(activeDocumentField) : "";
    const presenceActivity = options.getCurrentPresenceActivity();
    const title =
      typeof entry.data?.title === "string" && entry.data.title.trim()
        ? entry.data.title
        : typeof entry.data?.name === "string" && entry.data.name.trim()
          ? entry.data.name
          : "Editing entry";
    const labelParts = [
      presenceActivity.activityKind === "review_thread"
        ? `Reviewing: ${title}`
        : presenceActivity.activityKind === "compare_field"
          ? `Comparing: ${title}`
          : `Editing: ${title}`,
    ];
    if (presenceActivity.fieldLabel) {
      labelParts.push(presenceActivity.fieldLabel);
      if (activeDocumentLocale) {
        labelParts.push(options.getGetLocaleLabel()(activeDocumentLocale));
      }
    }
    const currentLease = options.getCurrentLease();
    const nextSignature = [
      options.getCollectionName(),
      entry.id,
      title,
      currentLease?.session_id ?? "",
      activeDocumentField?.name ?? "",
      activeDocumentLocale,
      documentSession,
      presenceActivity.workspace,
      presenceActivity.activityKind,
      presenceActivity.threadId,
      currentLease?.is_current ? "editing" : options.getEffectiveEntryLockingMode() === "soft_warning" ? "editing" : "online",
    ].join(":");
    if (options.getLocationSignature() === nextSignature) return;
    options.setLocationSignature(nextSignature);
    options.collaborationSetLocation({
      path: `/content/${options.getCollectionName()}/${entry.id}`,
      label: labelParts.join(" · "),
      collection: options.getCollectionName(),
      entryId: entry.id,
      fieldName: activeDocumentField?.name,
      locale: activeDocumentLocale || undefined,
      documentSession: documentSession || undefined,
      workspace: presenceActivity.workspace,
      activityKind: presenceActivity.activityKind,
      threadId: presenceActivity.threadId || undefined,
      status: currentLease?.is_current || options.getEffectiveEntryLockingMode() === "soft_warning" ? "editing" : "online",
    });
  }

  function syncLeaseFromCollaboration(lease: EntryLease | null) {
    if (!lease) return { currentLease: null, leaseBlockedBy: null, leaseBootstrapKey: "" };
    if (lease.is_current) {
      return {
        currentLease: lease,
        leaseBlockedBy: null,
        leaseBootstrapKey: `${options.getSpaceSlug()}:${options.getCollectionName()}:${options.getEntryId()}`,
      };
    }
    return {
      currentLease: null,
      leaseBlockedBy: lease,
      leaseBootstrapKey: options.getLeaseBootstrapKey(),
    };
  }

  function syncSoftWarning() {
    if (options.getEffectiveEntryLockingMode() !== "soft_warning") {
      options.setSoftWarningBy(null);
      return;
    }
    const warning = options.getEntryCollaborators().find((user) => user.status === "editing") ?? null;
    options.setSoftWarningBy(warning);
  }

  function loadWorkspacePrefs() {
    const storage = options.getLocalStorage();
    const shellStorageKey = options.getShellStorageKey();
    if (!options.getShellStorageKey() || !storage || options.getWorkspacePrefsLoaded()) return;
    options.setWorkspacePrefsLoaded(true);
    const raw = storage.getItem(shellStorageKey);
    if (!raw) {
      applyWorkspacePreset(options.getEditorDefaultWorkspace());
      return;
    }
    try {
      const parsed = JSON.parse(raw) as Partial<{
        schemaVersion: number;
        workspacePreset: EntryEditorWorkspacePreset;
        leftRailOpen: boolean;
        rightRailOpen: boolean;
        previewOpen: boolean;
        reviewSurfaceOpen: boolean;
        reviewLayout: EntryEditorReviewLayout;
        documentEditingMode: EntryEditorDocumentEditingMode;
      }>;
      applyWorkspacePreset(parsed.workspacePreset ?? options.getEditorDefaultWorkspace());
      if (typeof parsed.leftRailOpen === "boolean") options.setLeftRailOpen(parsed.leftRailOpen);
      if (typeof parsed.rightRailOpen === "boolean") options.setRightRailOpen(parsed.rightRailOpen);
      if (typeof parsed.previewOpen === "boolean") options.setPreviewOpen(parsed.previewOpen);
      if (typeof parsed.reviewSurfaceOpen === "boolean") options.setReviewSurfaceOpen(parsed.reviewSurfaceOpen);
      if (parsed.reviewLayout === "side-by-side" || parsed.reviewLayout === "stacked") {
        options.setReviewLayout(parsed.reviewLayout);
      }
      if ((parsed.documentEditingMode === "visual" || parsed.documentEditingMode === "source") &&
        (parsed.documentEditingMode !== "source" || options.getCanUseSourceMode())) {
        options.setDocumentEditingMode(parsed.documentEditingMode);
      }
    } catch {
      applyWorkspacePreset(options.getEditorDefaultWorkspace());
    }
  }

  function persistWorkspacePrefs() {
    const storage = options.getLocalStorage();
    const shellStorageKey = options.getShellStorageKey();
    if (!options.getWorkspacePrefsLoaded() || !shellStorageKey || !storage) return;
    storage.setItem(
      shellStorageKey,
      JSON.stringify({
        schemaVersion: 2,
        workspacePreset: options.getWorkspacePreset(),
        leftRailOpen: options.getLeftRailOpen(),
        rightRailOpen: options.getRightRailOpen(),
        previewOpen: options.getPreviewOpen(),
        reviewSurfaceOpen: options.getReviewSurfaceOpen(),
        reviewLayout: options.getReviewLayout(),
        documentEditingMode: options.getDocumentEditingMode(),
      }),
    );
  }

  function enforceWorkspaceAvailability() {
    if (!options.availableWorkspacePresetValues().includes(options.getWorkspacePreset())) {
      applyWorkspacePreset(options.getEditorDefaultWorkspace());
    }
  }

  function enforceVisualModeWhenSourceDisabled() {
    if (!options.getCanUseSourceMode() && options.getDocumentEditingMode() !== "visual") {
      options.setDocumentEditingMode("visual");
    }
  }

  function maybeOpenPreviewByPolicy() {
    if (!options.getPreviewEnabled()) {
      options.setPreviewOpen(false);
      return;
    }
    if (!options.getWorkspacePrefsLoaded()) return;
    const storage = options.getLocalStorage();
    const shellStorageKey = options.getShellStorageKey();
    if ((options.getPreviewMode() === "split" || options.getPreviewMode() === "inline")
      && storage && shellStorageKey && storage.getItem(shellStorageKey) === null) {
      options.setPreviewOpen(true);
    }
  }

  function cleanupOnDestroy() {
    stopLeaseRenewal();
    for (const timer of options.getDocumentSessionSaveTimers().values()) {
      clearTimeout(timer);
    }
    options.getDocumentSessionSaveTimers().clear();
    options.getDocumentSessionSavePromises().clear();
    options.destroyAllDocumentRuntimeSessions();
    if (!options.getIsNew() && options.getEntryId()) {
      void releaseLease();
    }
    options.collaborationSetLocation({
      path: `/content/${options.getCollectionName()}`,
      label: `${options.getCollectionName()} collection`,
      collection: options.getCollectionName(),
      status: "online",
    });
  }

  return {
    applyWorkspacePreset,
    loadRuntimeStatus,
    load,
    loadReviewState,
    loadReviewParticipants,
    inspectLease,
    acquireLease,
    startLeaseRenewal,
    stopLeaseRenewal,
    releaseLease,
    takeoverEditing,
    syncActivePresenceField,
    maybeQueueFallbackDocumentSessionLoad,
    syncDocumentRuntimeSessions,
    syncCollaborationLocation,
    syncLeaseFromCollaboration,
    syncSoftWarning,
    loadWorkspacePrefs,
    persistWorkspacePrefs,
    enforceWorkspaceAvailability,
    enforceVisualModeWhenSourceDisabled,
    maybeOpenPreviewByPolicy,
    cleanupOnDestroy,
  };
}
