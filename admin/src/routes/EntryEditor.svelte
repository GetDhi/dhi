<script lang="ts">
  import { onDestroy, untrack } from "svelte";
  import { app } from "$lib/stores/app.svelte";
  import { auth } from "$lib/stores/auth.svelte";
  import { collaboration } from "$lib/stores/collaboration.svelte";
  import { navigate } from "$lib/router";
  import { toast } from "$lib/stores/toast.svelte";
  import { ApiError } from "$lib/api/client";
  import {
    extensionsApi,
    type ExtensionBlockType,
    type ExtensionFieldType,
    type ExtensionSettingField,
  } from "$lib/api/extensions";
  import {
    canCreateCollectionEntries,
    canDeleteCollectionEntries,
    canUpdateCollectionEntries,
  } from "$lib/access";
  import {
    collaborationApi,
    type DocumentSessionState,
    type EntryLease,
    type PresenceUser,
    type SaveConflictError,
  } from "$lib/api/collaboration";
  import {
    contentApi,
    type Entry,
    type EntryContributionState,
    type EntryReviewState,
    type ReviewParticipant,
    type ReviewThreadAnchor,
    type ReviewThreadTargetSummary,
    type ReviewThread,
    type TranslationInfo,
  } from "$lib/api/content";
  import { systemApi, type RuntimeStatus } from "$lib/api/system";
  import {
    spacesApi,
    type Collection,
    type CollectionField,
    type CollectionSchema,
    type SiteSettings,
  } from "$lib/api/spaces";
  import type { CollectionScope, FieldAccessLevel } from "$lib/api/permissions";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import { Checkbox } from "$lib/components/ui/checkbox";
  import { Switch } from "$lib/components/ui/switch";
  import * as Select from "$lib/components/ui/select";
  import * as Card from "$lib/components/ui/card";
  import * as Dialog from "$lib/components/ui/dialog";
  import * as DropdownMenu from "$lib/components/ui/dropdown-menu";
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
  import { Separator } from "$lib/components/ui/separator";
  import DocumentEditor from "$lib/components/editor/DocumentEditor.svelte";
  import {
    documentOutline,
    documentSummary,
    documentToHtml,
    documentToBlocks,
    normalizeDocumentValue,
  } from "$lib/editor/document-schema";
  import {
    ArrowLeft,
    Save,
    Trash2,
    MoreHorizontal,
    Loader2,
    Globe,
    Languages,
    Plus,
    Check,
    AlertCircle,
    Sparkles,
    Columns2,
    GripVertical,
    MessageSquareText,
    X,
    PanelLeftClose,
    PanelRightClose,
    Maximize2,
    Minimize2,
    PencilLine,
    PanelLeft,
  } from "@lucide/svelte";
  import AssetPicker from "$lib/components/media/AssetPicker.svelte";
  import RelationPicker from "$lib/components/entries/RelationPicker.svelte";
  import VersionHistory from "$lib/components/entries/VersionHistory.svelte";
  import EntryCompareSurface from "$lib/components/entries/EntryCompareSurface.svelte";
  import EntryPreviewSurface from "$lib/components/entries/EntryPreviewSurface.svelte";
  import ReviewThreadsPanel from "$lib/components/entries/ReviewThreadsPanel.svelte";
  import { collaborationActivityLabel as collaboratorActivityLabel } from "$lib/collaboration/presence";
  import {
    DocumentCollabSession,
    type DocumentCollabSessionSnapshot,
  } from "$lib/collaboration/document-collab";
  import { Copy, Calendar, Users, Lock, Eye } from "@lucide/svelte";
  import * as Avatar from "$lib/components/ui/avatar";
  import type { EntryVersion } from "$lib/api/content";

  let {
    collectionName = "",
    entryId = "",
  }: { collectionName: string; entryId: string } = $props();

  let isNew = $derived(entryId === "new");

  let collection = $state<Collection | null>(null);
  let entry = $state<Entry | null>(null);
  let formData: Record<string, unknown> = $state({});
  let status: string = $state("draft");
  let commentMode = $state<"inherit" | "disabled" | "open" | "closed">("inherit");
  let loading = $state(true);
  let saving = $state(false);
  let showDeleteDialog = $state(false);
  let deleting = $state(false);
  let assetPickerOpen = $state(false);
  let assetPickerField = $state("");
  let relationPickerOpen = $state(false);
  let relationPickerField = $state("");
  let relationPickerTarget = $state("");
  let scheduledAt = $state("");
  let duplicating = $state(false);
  let autosaveTimer: ReturnType<typeof setTimeout> | undefined;
  let lastSavedData = $state("");
  let autosaving = $state(false);
  let runtimeStatus = $state<RuntimeStatus | null>(null);
  let schedulerStatusLoading = $state(false);
  let extensionFieldTypes = $state<ExtensionFieldType[]>([]);
  let extensionBlockTypes = $state<ExtensionBlockType[]>([]);

  // Localization state
  let localizationEnabled = $state(false);
  let availableLocales = $state<{ code: string; label: string; direction?: "ltr" | "rtl" }[]>([]);
  let defaultLocale = $state("en");
  let translations = $state<TranslationInfo[]>([]);
  let currentLocale = $state("");
  let showTranslateDialog = $state(false);
  let translateTargetLocale = $state("");
  let translateCopySource = $state(true);
  let creatingTranslation = $state(false);
  let currentLease = $state<EntryLease | null>(null);
  let leaseBlockedBy = $state<EntryLease | null>(null);
  let softWarningBy = $state<PresenceUser | null>(null);
  let activeDocumentPresenceField = $state("");
  let staleConflict = $state<SaveConflictError | null>(null);
  let showTakeoverConfirm = $state(false);
  let leaseRenewTimer: ReturnType<typeof setInterval> | undefined;

  let showSideBySide = $state(false);
  let sideBySideLocale = $state("");
  let loadingSideBySide = $state(false);
  let reviewSurfaceOpen = $state(false);
  let reviewLayout = $state<"side-by-side" | "stacked">("side-by-side");
  let reviewLoading = $state(false);
  let reviewFields = $state<CollectionField[]>([]);
  let reviewLeftVersion = $state<EntryVersion | null>(null);
  let reviewRightVersion = $state<EntryVersion | null>(null);
  let reviewLeftLabel = $state("Earlier");
  let reviewRightLabel = $state("Later");
  let reviewCompareMode = $state<"versions" | "draft_live" | "translation" | "">("");
  let reviewStaticCompareSnapshot = $state<EntryVersion | null>(null);
  let reviewDraftCompareSide = $state<"left" | "right" | "">("");
  let reviewDraftCompareLabel = $state("");
  let documentEditingMode = $state<"visual" | "source">("visual");
  let sourceDrafts = $state<Record<string, string>>({});
  let sourceLiveDrafts = $state<Record<string, string>>({});
  let sourceErrors = $state<Record<string, string>>({});
  let sourceLiveDrift = $state<Record<string, boolean>>({});
  let liveCompareLoading = $state(false);
  let reviewState = $state<EntryReviewState | null>(null);
  let contributionStateMutating = $state(false);
  let reviewStateLoading = $state(false);
  let reviewStateMutating = $state(false);
  let reviewParticipants = $state<ReviewParticipant[]>([]);
  let reviewParticipantsLoading = $state(false);
  let reviewAssigneesMutating = $state(false);
  let reviewThreads = $state<ReviewThread[]>([]);
  let focusedReviewThreadId = $state("");
  let reviewThreadFilterHint = $state<"all" | "pending_suggestions" | "applied_suggestions" | "comments">("all");
  let documentReviewSelections = $state<Record<string, { field_name: string; locale?: string; anchor: ReviewThreadAnchor } | null>>({});
  let documentReviewFocus = $state<Record<string, { from: number; to: number; requestKey: string } | null>>({});
  let documentSuggestionApplications = $state<Record<string, { threadId: string; resolveAfterApply?: boolean; from: number; to: number; text: string; expectedQuote?: string; requestKey: string } | null>>({});
  let selectedReviewField = $state("");
  let compareFocusedField = $state("");
  let highlightedField = $state("");
  let showReviewerDialog = $state(false);
  let showReviewDecisionDialog = $state(false);
  let showContributionDecisionDialog = $state(false);
  let showSharedDraftResetDialog = $state(false);
  let pendingContributionDecision = $state<EntryContributionState["status"] | null>(null);
  let contributionDecisionNote = $state("");
  let pendingReviewDecision = $state<EntryReviewState["status"] | null>(null);
  let reviewDecisionNote = $state("");
  let selectedReviewerIds = $state<string[]>([]);
  let sharedDraftResetTargetField = $state<CollectionField | null>(null);
  let sharedDraftResetSubmitting = $state(false);
  let reviewThreadReloadNonce = $state(0);
  let reviewerDirectoryKey = $state("");
  let loadRequestedKey = $state("");
  let runtimeRequestedSpace = $state("");
  let leaseBootstrapKey = $state("");
  let locationSignature = $state("");
  let documentSessionStates = $state<Record<string, DocumentSessionState | null>>({});
  let documentSessionPendingStates = $state<Record<string, DocumentSessionState | null>>({});
  let documentSessionLoading = $state<Record<string, boolean>>({});
  let documentSessionSaving = $state<Record<string, boolean>>({});
  let documentSessionSyncErrors = $state<Record<string, string>>({});
  let documentSessionSyncedSnapshots = $state<Record<string, string>>({});
  let documentSessionLoadTokens = $state<Record<string, string>>({});
  let documentCollabRuntimeState = $state<Record<string, DocumentCollabSessionSnapshot | null>>({});
  let fieldHighlightTimer: ReturnType<typeof setTimeout> | undefined;
  const documentSessionSaveTimers = new Map<string, ReturnType<typeof setTimeout>>();
  const documentSessionSavePromises = new Map<string, Promise<DocumentSessionState | null>>();
  const documentCollabRuntimeSessions = new Map<string, DocumentCollabSession>();
  const documentCollabRuntimeUnsubs = new Map<string, () => void>();
  let collaborationSettings = $state<SiteSettings["collaboration"]>({
    realtime_enabled: true,
    presence_enabled: true,
    activity_feed_enabled: true,
    entry_locking_mode: "lease_takeover",
    lease_timeout_seconds: 300,
    idle_timeout_seconds: 60,
  });

  // RTL locales
  const RTL_LOCALES = new Set(["ar", "he", "fa", "ur"]);
  const WORKSPACE_PRESETS = [
    { value: "write", label: "Write", description: "Focused canvas with lighter chrome" },
    { value: "collaborate", label: "Collaborate", description: "Presence, comments, and navigation open" },
    { value: "structured", label: "Structured", description: "Metadata-forward form editing" },
    { value: "review", label: "Review", description: "Version history and compare tools visible" },
    { value: "fullscreen", label: "Fullscreen", description: "Minimal distractions across the viewport" },
  ] as const;
  type WorkspacePreset = (typeof WORKSPACE_PRESETS)[number]["value"];

  let workspacePreset = $state<WorkspacePreset>("write");
  let leftRailOpen = $state(true);
  let rightRailOpen = $state(true);
  let previewOpen = $state(true);
  let workspacePrefsLoaded = $state(false);

  let fields = $derived<CollectionField[]>(collection?.schema?.fields ?? []);
  let currentRoleName = $derived((app.currentSpace?.role ?? "").trim().toLowerCase());
  let currentCollectionScope = $derived<CollectionScope | null>(
    app.currentSpace?.current_role_scopes?.find((scope) => scope.collection === collectionName) ?? null,
  );
  let editorPolicy = $derived(collection?.settings?.editor ?? {
    workflow_profile: "editorial",
    default_workspace: "write",
    allowed_workspaces: ["write", "collaborate", "structured", "review", "fullscreen"],
    source_modes: ["visual"],
    preview_mode: "split",
    locking_policy: "lease_takeover",
    review_policy: "optional",
    self_approval_policy: "allow",
    review_assignment_policy: "optional",
    required_approvals: 1,
    contribution_mode: "closed",
    translation_completion_policy: "optional",
    node_whitelist: [],
  });
  let availableWorkspacePresets = $derived(
    WORKSPACE_PRESETS.filter((preset) => editorPolicy.allowed_workspaces.includes(preset.value)),
  );
  let effectiveEntryLockingMode = $derived(
    (editorPolicy.locking_policy ?? "inherit") === "inherit"
      ? collaborationSettings.entry_locking_mode
      : (editorPolicy.locking_policy ?? "inherit"),
  );
  let visibleFields = $derived(
    fields.filter((field) => fieldAccessLevel(field) !== "hidden"),
  );
  let writableFields = $derived(
    visibleFields.filter((field) => fieldAccessLevel(field) === "write"),
  );
  let documentFields = $derived(visibleFields.filter((field) => field.type === "document" || field.type === "blocks"));
  let primaryDocumentField = $derived(documentFields[0] ?? null);
  let activePresenceDocumentField = $derived.by(() =>
    documentFields.find((field) => field.name === activeDocumentPresenceField) ?? primaryDocumentField ?? null,
  );
  let editorOutline = $derived(primaryDocumentField ? documentOutline(formData[primaryDocumentField.name]) : []);
  let editorSummary = $derived(primaryDocumentField ? documentSummary(formData[primaryDocumentField.name]) : "No document content yet");
  let collectionLocalized = $derived(collection?.schema?.localized ?? false);
  let localizationActive = $derived(
    localizationEnabled && collectionLocalized && availableLocales.length > 1,
  );
  let localizedFields = $derived(visibleFields.filter((f) => f.localized));
  let sharedFields = $derived(visibleFields.filter((f) => !f.localized));
  let compareableTranslations = $derived(
    translations.filter((translation) => translation.locale !== currentLocale),
  );
  let baseLocaleTranslation = $derived.by(() => {
    if (!entry) return null;
    if ((currentLocale || entry.locale) === defaultLocale) {
      return {
        entry_id: entry.id,
        locale: defaultLocale,
        status: status,
        slug: entry.slug,
      } satisfies TranslationInfo;
    }
    return translations.find((translation) => translation.locale === defaultLocale) ?? null;
  });
  let availableStatuses = $derived([
    { value: "draft", label: "Draft" },
    { value: "scheduled", label: "Scheduled" },
    { value: "published", label: "Published" },
    { value: "archived", label: "Archived" },
    ...((collection?.settings?.additional_statuses ?? []).map((item) => ({
      value: item.value,
      label: item.label,
    }))),
  ]);
  let missingLocales = $derived(
    availableLocales
      .filter((l) => l.code !== defaultLocale)
      .filter((l) => !translations.some((t) => t.locale === l.code)),
  );
  let translationCompletionPolicy = $derived(editorPolicy.translation_completion_policy ?? "optional");
  let publishedTranslationCount = $derived.by(() => {
    let count = entry?.status === "published" ? 1 : 0;
    count += translations.filter((translation) => translation.status === "published").length;
    return count;
  });
  let nonLiveTranslationCount = $derived.by(() => {
    let count = entry && entry.status !== "published" && entry.status !== "scheduled" ? 1 : 0;
    count += translations.filter((translation) => translation.status !== "published" && translation.status !== "scheduled").length;
    return count;
  });
  let translationTargetCount = $derived(localizationActive ? availableLocales.length : 1);
  let firstDraftTranslation = $derived.by(() =>
    translations.find((translation) => translation.status !== "published" && translation.status !== "scheduled") ?? null,
  );
  let firstMissingTranslationLocale = $derived(missingLocales[0]?.code ?? "");
  let translationProgressLabel = $derived(`${publishedTranslationCount}/${translationTargetCount} published`);
  let entryCollaborators = $derived.by(() => {
    if (isNew || !entry) return [] as PresenceUser[];
    return collaboration.usersForEntry(collectionName, entry.id, auth.user?.id);
  });
  let documentCollaboration = $derived(entry?.document_collaboration ?? null);
  let documentCollaborationSessions = $derived(documentCollaboration?.field_sessions ?? []);
  let documentCollaborationFieldStates = $derived(documentCollaboration?.field_states ?? []);
  let documentCollaborationModesLabel = $derived.by(() => {
    const modes = documentCollaboration?.supported_modes ?? [];
    if (modes.length === 0) return "No live document modes available";
    return modes.map((mode) => mode.replace(/_/g, " ")).join(" · ");
  });
  let activeDocumentSessionState = $derived.by(() => {
    if (!activePresenceDocumentField) return null;
    return documentSessionStates[activePresenceDocumentField.name] ?? null;
  });
  let activeDocumentRuntimeState = $derived.by(() => {
    if (!activePresenceDocumentField) return null;
    return documentRuntimeStateForField(activePresenceDocumentField.name);
  });
  let activeDocumentPendingState = $derived.by(() => {
    if (!activePresenceDocumentField) return null;
    if (!documentRuntimeUsesFallback(activePresenceDocumentField.name)) return null;
    return documentSessionPendingStates[activePresenceDocumentField.name] ?? null;
  });
  let translationReadyForLive = $derived.by(() => {
    if (!localizationActive) return true;
    switch (translationCompletionPolicy) {
      case "require_all_locales_present":
        return missingLocales.length === 0;
      case "require_all_locales_live":
        return missingLocales.length === 0 && nonLiveTranslationCount === 0;
      default:
        return true;
    }
  });
  let translationHealthMessage = $derived.by(() => {
    if (!localizationActive) return "";
    const missing = missingLocales.length;
    const drafts = nonLiveTranslationCount;
    if (missing === 0 && drafts === 0) {
      return "Every configured locale is already live or scheduled.";
    }
    if (missing > 0 && drafts > 0) {
      return `${missing} locale${missing === 1 ? "" : "s"} missing and ${drafts} locale${drafts === 1 ? "" : "s"} still not live.`;
    }
    if (missing > 0) {
      return `${missing} locale${missing === 1 ? "" : "s"} still need translation coverage.`;
    }
    return `${drafts} locale${drafts === 1 ? "" : "s"} still need publishing or scheduling.`;
  });
  let shellStorageKey = $derived(
    app.currentSpace?.slug && collectionName
      ? `dhi:editor-shell:${app.currentSpace.slug}:${collectionName}`
      : "",
  );
  let shellContainerClass = $derived(
    workspacePreset === "write"
      ? "max-w-[1720px]"
      : workspacePreset === "fullscreen"
        ? "max-w-[1880px]"
        : "max-w-[1800px]",
  );
  let canUseSourceMode = $derived(editorPolicy.source_modes.includes("source"));
  let previewEnabled = $derived(editorPolicy.preview_mode !== "none");
  let splitPreviewOpen = $derived(previewEnabled && previewOpen && editorPolicy.preview_mode === "split");
  let inlinePreviewOpen = $derived(previewEnabled && previewOpen && editorPolicy.preview_mode === "inline");
  let canvasWidthClass = $derived(
    splitPreviewOpen
      ? "w-full max-w-none"
      : workspacePreset === "write"
      ? "mx-auto w-full max-w-4xl"
      : workspacePreset === "structured"
        ? "w-full max-w-6xl"
        : "w-full max-w-5xl",
  );
  let previewModeLabel = $derived(
    editorPolicy.preview_mode === "split"
      ? "Split preview"
      : editorPolicy.preview_mode === "inline"
        ? "Inline preview"
        : "Preview disabled",
  );
  let editorGridClass = $derived.by(() => {
    if (workspacePreset === "fullscreen") {
      return splitPreviewOpen
        ? "lg:grid-cols-[minmax(0,1fr)_minmax(360px,0.78fr)]"
        : "lg:grid-cols-[minmax(0,1fr)]";
    }
    if (leftRailOpen && splitPreviewOpen && rightRailOpen) {
      return "lg:grid-cols-[260px_minmax(0,1fr)_minmax(360px,0.78fr)_320px]";
    }
    if (leftRailOpen && splitPreviewOpen) {
      return "lg:grid-cols-[260px_minmax(0,1fr)_minmax(360px,0.78fr)]";
    }
    if (splitPreviewOpen && rightRailOpen) {
      return "lg:grid-cols-[minmax(0,1fr)_minmax(360px,0.78fr)_320px]";
    }
    if (splitPreviewOpen) {
      return "lg:grid-cols-[minmax(0,1fr)_minmax(360px,0.78fr)]";
    }
    if (leftRailOpen && rightRailOpen) {
      return "lg:grid-cols-[260px_minmax(0,1fr)_320px]";
    }
    if (leftRailOpen || rightRailOpen) {
      return "lg:grid-cols-[260px_minmax(0,1fr)]";
    }
    return "lg:grid-cols-[minmax(0,1fr)]";
  });
  let canReviewEntries = $derived(Boolean(app.currentSpace?.capabilities?.review_entries));
  let canResolveReviewThreads = $derived(Boolean(app.currentSpace?.capabilities?.resolve_reviews));
  let canApproveEntries = $derived(Boolean(app.currentSpace?.capabilities?.approve_entries));
  let canOverrideLocks = $derived(Boolean(app.currentSpace?.capabilities?.override_locks));
  let canSubmitContributions = $derived(Boolean(app.currentSpace?.capabilities?.submit_contributions));
  let canManageContributions = $derived(Boolean(app.currentSpace?.capabilities?.manage_contributions));
  let canCreateEntries = $derived(
    canCreateCollectionEntries(app.currentSpace?.capabilities, collectionName, app.currentSpace?.current_role_scopes),
  );
  let canUpdateEntries = $derived(
    canUpdateCollectionEntries(app.currentSpace?.capabilities, collectionName, app.currentSpace?.current_role_scopes),
  );
  let canDeleteEntries = $derived(
    canDeleteCollectionEntries(app.currentSpace?.capabilities, collectionName, app.currentSpace?.current_role_scopes),
  );
  let currentUserOwnsEntry = $derived(Boolean(auth.user?.id) && entry?.created_by === auth.user?.id);
  let contributionEnabled = $derived(editorPolicy.contribution_mode !== "closed");
  let contributionStatus = $derived<EntryContributionState["status"] | null>(entry?.contribution_state?.status ?? (contributionEnabled && !isNew ? "accepted" : null));
  let canStartContribution = $derived(contributionEnabled && canSubmitContributions);
  let canManageCurrentContribution = $derived(Boolean(entry?.contribution_state) && contributionEnabled && canManageContributions);
  let reviewPolicyRequired = $derived(editorPolicy.review_policy === "required");
  let reviewAssignmentRequired = $derived(editorPolicy.review_assignment_policy === "required");
  let canEditCurrentEntry = $derived.by(() => {
    if (isNew) {
      return canCreateEntries || canStartContribution;
    }
    if (!canUpdateEntries) {
      return Boolean(entry) &&
        Boolean(auth.user?.id) &&
        canSubmitContributions &&
        entry?.created_by === auth.user?.id &&
        (contributionStatus === "proposed" || contributionStatus === "rejected");
    }
    if (!isSystemRole(currentRoleName)) {
      return true;
    }
    if (currentRoleName === "owner" || currentRoleName === "admin" || currentRoleName === "editor") {
      return true;
    }
    return currentRoleName === "author" && currentUserOwnsEntry;
  });
  let canDeleteCurrentEntry = $derived.by(() => {
    if (isNew || !entry || !canDeleteEntries) {
      return false;
    }
    if (!isSystemRole(currentRoleName)) {
      return true;
    }
    if (currentRoleName === "owner" || currentRoleName === "admin" || currentRoleName === "editor") {
      return true;
    }
    return currentRoleName === "author" && currentUserOwnsEntry;
  });
  let selfApprovalBlocked = $derived(
    editorPolicy.self_approval_policy === "disallow" &&
    Boolean(entry) &&
    Boolean(auth.user?.id) &&
    entry?.updated_by === auth.user?.id,
  );
  let currentUserAssignedReviewer = $derived(
    Boolean(auth.user?.id) &&
    (reviewState?.assignees ?? []).some((assignee) => assignee.user_id === auth.user?.id),
  );
  let approvalCapableReviewerCount = $derived(
    (reviewState?.assignees ?? []).filter((assignee) => assignee.can_approve).length,
  );
  let openReviewThreadCount = $derived(reviewState?.open_thread_count ?? 0);
  let openReviewTargets = $derived(reviewState?.open_thread_targets ?? []);
  let requiredApprovalCount = $derived(reviewState?.required_approvals ?? editorPolicy.required_approvals ?? 1);
  let approvalCount = $derived(reviewState?.approval_count ?? 0);
  let currentUserApprovedReview = $derived(Boolean(reviewState?.current_user_approved));
  let remainingApprovals = $derived(Math.max(requiredApprovalCount - approvalCount, 0));
  let approvalProgressLabel = $derived(`${approvalCount} / ${requiredApprovalCount}`);
  let reviewReadyForLive = $derived(
    (!reviewPolicyRequired || (reviewState?.status === "approved" && openReviewThreadCount === 0)) &&
    (!contributionEnabled || contributionStatus === "accepted") &&
    translationReadyForLive,
  );
  let reviewGateMessage = $derived.by(() => {
    if (contributionEnabled && contributionStatus && contributionStatus !== "accepted") {
      return contributionStatus === "rejected"
        ? "Live publishing stays locked until this rejected contribution is reworked and accepted."
        : "Live publishing stays locked until this contribution is accepted into the editorial workflow.";
    }
    if (translationCompletionPolicy === "require_all_locales_present" && missingLocales.length > 0) {
      return missingLocales.length === 1
        ? "Live publishing stays locked until the remaining locale is created."
        : `Live publishing stays locked until ${missingLocales.length} missing locales are created.`;
    }
    if (translationCompletionPolicy === "require_all_locales_live") {
      if (missingLocales.length > 0) {
        return missingLocales.length === 1
          ? "Live publishing stays locked until the remaining locale is created."
          : `Live publishing stays locked until ${missingLocales.length} missing locales are created.`;
      }
      if (nonLiveTranslationCount > 0) {
        return nonLiveTranslationCount === 1
          ? "Live publishing stays locked until the remaining locale is published or scheduled."
          : `Live publishing stays locked until ${nonLiveTranslationCount} locales are published or scheduled.`;
      }
    }
    if (!reviewPolicyRequired) return "";
    if (reviewState?.status === "in_review" && remainingApprovals > 0) {
      return remainingApprovals === 1
        ? "Live publishing stays locked until one more approval is recorded."
        : `Live publishing stays locked until ${remainingApprovals} more approvals are recorded.`;
    }
    if (reviewState?.status !== "approved") {
      return "Live publishing stays locked until an approver marks this draft as approved.";
    }
    if (openReviewThreadCount > 0) {
      const summary = reviewBlockerSummary();
      if (summary) {
        return openReviewThreadCount === 1
          ? `Live publishing stays locked until the remaining open review thread is resolved in ${summary}.`
          : `Live publishing stays locked until ${openReviewThreadCount} open review threads are resolved across ${summary}.`;
      }
      return openReviewThreadCount === 1
        ? "Live publishing stays locked until the remaining open review thread is resolved."
        : `Live publishing stays locked until ${openReviewThreadCount} open review threads are resolved.`;
    }
    return "";
  });
  let contributionStateLabel = $derived.by(() => {
    switch (contributionStatus) {
      case "proposed":
        return "Proposed";
      case "rejected":
        return "Rejected";
      case "accepted":
        return contributionEnabled ? "Accepted" : "Closed";
      default:
        return "Closed";
    }
  });
  let contributionStateVariant = $derived.by((): "default" | "secondary" | "destructive" | "outline" => {
    switch (contributionStatus) {
      case "accepted":
        return "default";
      case "rejected":
        return "destructive";
      case "proposed":
        return "outline";
      default:
        return "secondary";
    }
  });
  let reviewThreadsByField = $derived.by(() => {
    const grouped = new Map<string, ReviewThread[]>();
    for (const thread of reviewThreads) {
      const key = thread.field_name?.trim() ?? "";
      const existing = grouped.get(key);
      if (existing) {
        existing.push(thread);
      } else {
        grouped.set(key, [thread]);
      }
    }
    return grouped;
  });
  let activeReviewSelection = $derived.by(() => {
    if (!selectedReviewField) return null;
    const selection = documentReviewSelections[selectedReviewField];
    if (!selection) return null;
    const field = visibleFields.find((item) => item.name === selectedReviewField);
    if (field?.localized) {
      const selectionLocale = selection.locale?.trim() ?? "";
      if (selectionLocale && selectionLocale !== currentLocale) {
        return null;
      }
    }
    return selection;
  });
  let reviewFocusFields = $derived.by(() =>
    [...visibleFields].sort((left, right) => {
      const openDiff = fieldOpenThreadCount(right.name) - fieldOpenThreadCount(left.name);
      if (openDiff !== 0) return openDiff;
      const resolvedDiff = fieldResolvedThreadCount(right.name) - fieldResolvedThreadCount(left.name);
      if (resolvedDiff !== 0) return resolvedDiff;
      return (left.label || left.name).localeCompare(right.label || right.name);
    }),
  );
  let reviewStateLabel = $derived.by(() => {
    switch (reviewState?.status) {
      case "in_review":
        return "In review";
      case "approved":
        return "Approved";
      case "changes_requested":
        return "Changes requested";
      default:
        return "Drafting";
    }
  });
  let reviewStateVariant = $derived.by((): "default" | "secondary" | "outline" => {
    switch (reviewState?.status) {
      case "approved":
        return "default";
      case "in_review":
        return "outline";
      case "changes_requested":
        return "secondary";
      default:
        return "secondary";
    }
  });

  function inferredEntryTitle(target: Entry): string {
    const title = target.data?.title;
    if (typeof title === "string" && title.trim()) return title.trim();
    const name = target.data?.name;
    if (typeof name === "string" && name.trim()) return name.trim();
    return target.slug || target.id;
  }

  function entryLeaseFromEditingState(target: Entry | null): EntryLease | null {
    const editingState = target?.editing_state;
    if (!target || !editingState?.active) return null;
    const fallbackTime = new Date().toISOString();
    return {
      space_id: target.space_id,
      collection_name: collectionName,
      entry_id: target.id,
      entry_title: inferredEntryTitle(target),
      slug: target.slug,
      user_id: editingState.user_id ?? "",
      user_name: editingState.user_name ?? "Another editor",
      user_email: editingState.user_email ?? "",
      session_id: "",
      acquired_at: editingState.acquired_at ?? fallbackTime,
      renewed_at: editingState.renewed_at ?? editingState.acquired_at ?? fallbackTime,
      expires_at: editingState.expires_at ?? editingState.renewed_at ?? editingState.acquired_at ?? fallbackTime,
      is_current: editingState.current_user,
    };
  }

  function syncLeaseStateFromEntry(target: Entry | null) {
    if (effectiveEntryLockingMode === "soft_warning") {
      currentLease = null;
      leaseBlockedBy = null;
      return;
    }
    const editingState = target?.editing_state;
    if (!target || !editingState?.active) {
      currentLease = null;
      leaseBlockedBy = null;
      return;
    }
    if (editingState.blocked_by_other) {
      leaseBlockedBy = entryLeaseFromEditingState(target);
      if (currentLease?.entry_id === target.id) {
        currentLease = null;
      }
      return;
    }
    leaseBlockedBy = null;
  }

  function syncWorkflowStateFromEntry(target: Entry | null) {
    reviewState = target?.review_state ?? null;
  }

  $effect(() => {
    shellStorageKey;
    workspacePrefsLoaded = false;
  });

  $effect(() => {
    const spaceSlug = app.currentSpace?.slug ?? "";
    if (!spaceSlug || !collectionName || (!canReviewEntries && !canApproveEntries)) {
      reviewerDirectoryKey = "";
      reviewParticipants = [];
      return;
    }
    const nextKey = `${spaceSlug}:${collectionName}`;
    if (reviewerDirectoryKey === nextKey) return;
    reviewerDirectoryKey = nextKey;
    untrack(() => {
      void loadReviewParticipants();
    });
  });

  $effect(() => {
    const spaceSlug = app.currentSpace?.slug ?? "";
    if (!spaceSlug || !collectionName) {
      loadRequestedKey = "";
      return;
    }
    const nextKey = `${spaceSlug}:${collectionName}:${entryId}`;
    if (loadRequestedKey === nextKey) return;
    loadRequestedKey = nextKey;
    untrack(() => {
      void load(nextKey);
    });
  });

  $effect(() => {
    const spaceSlug = app.currentSpace?.slug ?? "";
    if (!spaceSlug) {
      runtimeRequestedSpace = "";
      return;
    }
    if (runtimeRequestedSpace === spaceSlug) return;
    runtimeRequestedSpace = spaceSlug;
    untrack(() => {
      void loadRuntimeStatus(spaceSlug);
    });
  });

  $effect(() => {
    const spaceSlug = app.currentSpace?.slug ?? "";
    if (!spaceSlug || isNew || !entryId || loading || !entry) {
      leaseBootstrapKey = "";
      return;
    }
    if (effectiveEntryLockingMode === "soft_warning") {
      leaseBootstrapKey = `${spaceSlug}:${collectionName}:${entryId}:soft_warning`;
      currentLease = null;
      leaseBlockedBy = null;
      return;
    }
    const nextKey = `${spaceSlug}:${collectionName}:${entryId}`;
    if (leaseBootstrapKey === nextKey) return;
    leaseBootstrapKey = nextKey;
    untrack(() => {
      void inspectLease();
    });
  });

  $effect(() => {
    if (!currentLease || !currentLease.is_current || effectiveEntryLockingMode === "soft_warning") {
      stopLeaseRenewal();
      return;
    }
    startLeaseRenewal();
    return () => {
      stopLeaseRenewal();
    };
  });

  $effect(() => {
    if (documentFields.length === 0) {
      activeDocumentPresenceField = "";
      return;
    }
    if (!documentFields.some((field) => field.name === activeDocumentPresenceField)) {
      activeDocumentPresenceField = documentFields[0]?.name ?? "";
    }
  });

  $effect(() => {
    if (!entry || isNew || !documentCollaboration?.realtime_enabled) {
      documentSessionLoadTokens = {};
      return;
    }
    const field = activePresenceDocumentField;
    if (!field) return;
    if (!documentRuntimeUsesFallback(field.name)) return;
    const sessionKey = documentSessionForField(field);
    if (!sessionKey) return;
    const currentState = documentSessionStates[field.name];
    const remoteNotice = collaboration.latestDocumentStateNotice(sessionKey);
    const needsInitialLoad = !currentState;
    const needsRemoteRefresh = Boolean(remoteNotice && (!currentState || remoteNotice.version > currentState.version));
    if (!needsInitialLoad && !needsRemoteRefresh) return;
    const token = needsRemoteRefresh ? `${sessionKey}:${remoteNotice?.version ?? 0}` : `${sessionKey}:initial`;
    if (documentSessionLoadTokens[field.name] === token) return;
    documentSessionLoadTokens = {
      ...documentSessionLoadTokens,
      [field.name]: token,
    };
    untrack(() => {
      void loadDocumentSession(field);
    });
  });

  $effect(() => {
    const realtimeEnabled = Boolean(
      app.currentSpace?.slug &&
      entry?.id &&
      !isNew &&
      documentCollaboration?.realtime_enabled &&
      documentCollaboration?.crdt_enabled,
    );
    if (!realtimeEnabled) {
      destroyAllDocumentRuntimeSessions();
      return;
    }

    const activeFieldNames = new Set(documentFields.map((field) => field.name));
    for (const [fieldName] of documentCollabRuntimeSessions) {
      if (!activeFieldNames.has(fieldName)) {
        destroyDocumentRuntimeSession(fieldName);
      }
    }

    for (const field of documentFields) {
      const expectedSessionKey = documentSessionForField(field);
      const current = documentCollabRuntimeSessions.get(field.name);
      if (current && current.sessionKey === expectedSessionKey) {
        continue;
      }
      if (current) {
        destroyDocumentRuntimeSession(field.name);
      }

      const userName = auth.user?.name?.trim() || auth.user?.email?.trim() || "Collaborator";
      const activeEntry = entry;
      if (!activeEntry) {
        continue;
      }
      const session = new DocumentCollabSession({
        spaceSlug: app.currentSpace!.slug,
        collection: collectionName,
        entryId: activeEntry.id,
        fieldName: field.name,
        locale: documentFieldLocale(field) || undefined,
        sessionKey: expectedSessionKey,
        user: {
          name: userName,
          color: collaborationUserColor(auth.user?.email || auth.user?.id || userName),
        },
      });
      documentCollabRuntimeSessions.set(field.name, session);
      documentCollabRuntimeUnsubs.set(
        field.name,
        session.subscribe((snapshot) => {
          documentCollabRuntimeState = {
            ...documentCollabRuntimeState,
            [field.name]: snapshot,
          };
        }),
      );
    }
  });

  $effect(() => {
    if (!entry || isNew) return;
    const activeEntry = entry;
    const title =
      typeof activeEntry.data?.title === "string" && activeEntry.data.title.trim()
        ? activeEntry.data.title
        : typeof activeEntry.data?.name === "string" && activeEntry.data.name.trim()
          ? activeEntry.data.name
          : "Editing entry";
    const activeDocumentField = activePresenceDocumentField;
    const activeDocumentLocale = activeDocumentField ? documentFieldLocale(activeDocumentField) : "";
    const documentSession = activeDocumentField ? documentSessionForField(activeDocumentField) : "";
    const presenceActivity = currentPresenceActivity();
    const locationLabelParts = [
      presenceActivity.activityKind === "review_thread"
        ? `Reviewing: ${title}`
        : presenceActivity.activityKind === "compare_field"
          ? `Comparing: ${title}`
          : `Editing: ${title}`,
    ];
    if (presenceActivity.fieldLabel) {
      locationLabelParts.push(presenceActivity.fieldLabel);
      if (activeDocumentLocale) {
        locationLabelParts.push(getLocaleLabel(activeDocumentLocale));
      }
    }
    const nextSignature = [
      collectionName,
      entry.id,
      title,
      currentLease?.session_id ?? "",
      activeDocumentField?.name ?? "",
      activeDocumentLocale,
      documentSession,
      presenceActivity.workspace,
      presenceActivity.activityKind,
      presenceActivity.threadId,
      currentLease?.is_current ? "editing" : effectiveEntryLockingMode === "soft_warning" ? "editing" : "online",
    ].join(":");
    if (locationSignature === nextSignature) return;
    locationSignature = nextSignature;
    untrack(() => {
      collaboration.setLocation({
        path: `/content/${collectionName}/${activeEntry.id}`,
        label: locationLabelParts.join(" · "),
        collection: collectionName,
        entryId: activeEntry.id,
        fieldName: activeDocumentField?.name,
        locale: activeDocumentLocale || undefined,
        documentSession: documentSession || undefined,
        workspace: presenceActivity.workspace,
        activityKind: presenceActivity.activityKind,
        threadId: presenceActivity.threadId || undefined,
        status: currentLease?.is_current || effectiveEntryLockingMode === "soft_warning" ? "editing" : "online",
      });
    });
  });

  $effect(() => {
    const lease = collaboration.leases.find((item) => item.entry_id === entryId);
    if (!lease) {
      if (leaseBlockedBy?.entry_id === entryId) {
        leaseBlockedBy = null;
      }
      return;
    }
    if (lease.is_current) {
      currentLease = lease;
      leaseBlockedBy = null;
      leaseBootstrapKey = `${app.currentSpace?.slug ?? ""}:${collectionName}:${entryId}`;
      return;
    }
    leaseBlockedBy = lease;
    if (currentLease && currentLease.entry_id === lease.entry_id && currentLease.session_id !== lease.session_id) {
      currentLease = null;
    }
  });

  $effect(() => {
    if (effectiveEntryLockingMode !== "soft_warning") {
      softWarningBy = null;
      return;
    }
    const warning = entryCollaborators.find((user) => user.status === "editing");
    softWarningBy = warning ?? null;
  });

  $effect(() => {
    if (!collection || !shellStorageKey || typeof localStorage === "undefined" || workspacePrefsLoaded) return;
    workspacePrefsLoaded = true;
    const raw = localStorage.getItem(shellStorageKey);
    if (!raw) {
      applyWorkspacePreset(editorPolicy.default_workspace as WorkspacePreset);
      return;
    }
    try {
      const parsed = JSON.parse(raw) as Partial<{
        workspacePreset: WorkspacePreset;
        leftRailOpen: boolean;
        rightRailOpen: boolean;
        previewOpen: boolean;
        reviewLayout: "side-by-side" | "stacked";
      }>;
      applyWorkspacePreset((parsed.workspacePreset ?? editorPolicy.default_workspace) as WorkspacePreset);
      if (typeof parsed.leftRailOpen === "boolean") leftRailOpen = parsed.leftRailOpen;
      if (typeof parsed.rightRailOpen === "boolean") rightRailOpen = parsed.rightRailOpen;
      if (typeof parsed.previewOpen === "boolean") previewOpen = parsed.previewOpen;
      if (parsed.reviewLayout === "side-by-side" || parsed.reviewLayout === "stacked") {
        reviewLayout = parsed.reviewLayout;
      }
    } catch {
      applyWorkspacePreset(editorPolicy.default_workspace as WorkspacePreset);
    }
  });

  $effect(() => {
    if (!availableWorkspacePresets.some((preset) => preset.value === workspacePreset)) {
      applyWorkspacePreset(editorPolicy.default_workspace as WorkspacePreset);
    }
  });

  $effect(() => {
    if (!canUseSourceMode && documentEditingMode !== "visual") {
      documentEditingMode = "visual";
    }
  });

  $effect(() => {
    if (!previewEnabled) {
      previewOpen = false;
      return;
    }
    if (!workspacePrefsLoaded) return;
    if (editorPolicy.preview_mode === "split" || editorPolicy.preview_mode === "inline") {
      if (typeof localStorage !== "undefined" && shellStorageKey && localStorage.getItem(shellStorageKey) === null) {
        previewOpen = true;
      }
    }
  });

  $effect(() => {
    if (!workspacePrefsLoaded || !shellStorageKey || typeof localStorage === "undefined") return;
    localStorage.setItem(
      shellStorageKey,
      JSON.stringify({
        workspacePreset,
        leftRailOpen,
        rightRailOpen,
        previewOpen,
        reviewLayout,
      }),
    );
  });

  onDestroy(() => {
    if (fieldHighlightTimer) {
      clearTimeout(fieldHighlightTimer);
    }
    stopLeaseRenewal();
    for (const timer of documentSessionSaveTimers.values()) {
      clearTimeout(timer);
    }
    documentSessionSaveTimers.clear();
    documentSessionSavePromises.clear();
    destroyAllDocumentRuntimeSessions();
    if (!isNew && entryId) {
      void releaseLease();
    }
    untrack(() => {
      collaboration.setLocation({
        path: `/content/${collectionName}`,
        label: `${collectionName} collection`,
        collection: collectionName,
        entryId: undefined,
        fieldName: undefined,
        locale: undefined,
        documentSession: undefined,
        workspace: undefined,
        activityKind: undefined,
        threadId: undefined,
        status: "online",
      });
    });
  });

  async function loadRuntimeStatus(requestedSpace: string) {
    schedulerStatusLoading = true;
    try {
      const res = await systemApi.runtime();
      runtimeStatus = res.runtime;
    } catch {
      runtimeStatus = null;
    } finally {
      schedulerStatusLoading = false;
      if (app.currentSpace?.slug !== requestedSpace) {
        runtimeRequestedSpace = "";
      }
    }
  }

  async function load(requestKey: string) {
    loading = true;
    try {
      const [colRes, spaceRes, extRes] = await Promise.all([
        spacesApi.getCollection(app.currentSpace!.slug, collectionName),
        spacesApi.get(app.currentSpace!.slug),
        extensionsApi.list(app.currentSpace!.slug),
      ]);
      collection = colRes.collection;
      const enabledExtensions = (extRes.extensions ?? []).filter((item) => item.installed && item.enabled);
      extensionFieldTypes = enabledExtensions.flatMap((item) => item.field_types ?? []);
      extensionBlockTypes = enabledExtensions.flatMap((item) => item.block_types ?? []);

      // Load localization settings
      const settings = (spaceRes.space.site ?? {}) as Partial<SiteSettings>;
      localizationEnabled = settings.localization?.enabled ?? false;
      availableLocales = settings.localization?.locales ?? [];
      defaultLocale = settings.localization?.default_locale ?? "en";
      collaborationSettings = settings.collaboration ?? collaborationSettings;
      if (!localizationActive && readTranslationCompareLocaleFromUrl()) {
        clearTranslationCompareLocaleFromUrl();
      }

      if (!isNew) {
        const entryRes = await contentApi.get(
          app.currentSpace!.slug,
          collectionName,
          entryId,
        );
        entry = entryRes.entry;
        formData = { ...entryRes.entry.data };
        status = entryRes.entry.status;
        commentMode = entryRes.entry.comment_mode ?? "inherit";
        scheduledAt = formatDateTimeLocal(entryRes.entry.scheduled_at);
        currentLocale = entryRes.entry.locale || defaultLocale;
        syncWorkflowStateFromEntry(entryRes.entry);
        syncLeaseStateFromEntry(entryRes.entry);
        documentSessionStates = {};
        documentSessionPendingStates = {};
        documentSessionLoading = {};
        documentSessionSaving = {};
        documentSessionSyncErrors = {};
        documentSessionSyncedSnapshots = {};
        documentSessionLoadTokens = {};
        lastSavedData = editorSnapshot(
          formData,
          status,
          commentMode,
          entryRes.entry.scheduled_at,
          currentLocale,
        );

        // Load translations for this entry
        if (localizationActive) {
          try {
            const transRes = await contentApi.listTranslations(
              app.currentSpace!.slug,
              collectionName,
              entryId,
            );
            translations = transRes.translations ?? [];
          } catch {
            translations = entry.translations ?? [];
          }
          await maybeOpenRequestedTranslationCompare();
        }
        await maybeOpenRequestedCollaborationFocus();
        await maybeOpenRequestedReviewFocus();
      } else {
        // Initialize defaults from schema
        formData = {};
        for (const field of colRes.collection.schema?.fields ?? []) {
          if (field.default !== undefined) {
            formData[field.name] = field.default;
          } else if (field.type === "boolean") {
            formData[field.name] = false;
          } else if (field.type === "blocks") {
            formData[field.name] = [];
          } else {
            formData[field.name] = "";
          }
        }
        status = "draft";
        commentMode = "inherit";
        scheduledAt = "";
        currentLocale = defaultLocale;
        entry = null;
        reviewState = null;
        currentLease = null;
        leaseBlockedBy = null;
        documentSessionStates = {};
        documentSessionPendingStates = {};
        documentSessionLoading = {};
        documentSessionSaving = {};
        documentSessionSyncErrors = {};
        documentSessionSyncedSnapshots = {};
        documentSessionLoadTokens = {};
        lastSavedData = editorSnapshot(
          formData,
          status,
          commentMode,
          "",
          currentLocale,
        );
      }
      sourceDrafts = {};
      sourceLiveDrafts = {};
      sourceErrors = {};
      sourceLiveDrift = {};
    } catch {
      toast.error("Failed to load");
    } finally {
      loading = false;
      const currentKey = app.currentSpace?.slug && collectionName
        ? `${app.currentSpace.slug}:${collectionName}:${entryId}`
        : "";
      if (loadRequestedKey === requestKey && currentKey !== requestKey) {
        loadRequestedKey = "";
      }
    }
  }

  async function loadReviewState(targetEntryId: string) {
    if (!app.currentSpace || !targetEntryId) {
      reviewState = null;
      return;
    }
    reviewStateLoading = true;
    try {
      const res = await contentApi.getReviewState(
        app.currentSpace.slug,
        collectionName,
        targetEntryId,
      );
      reviewState = res.review_state;
    } catch {
      reviewState = null;
    } finally {
      reviewStateLoading = false;
    }
  }

  async function loadReviewParticipants() {
    if (!app.currentSpace || (!canReviewEntries && !canApproveEntries)) {
      reviewParticipants = [];
      return;
    }
    reviewParticipantsLoading = true;
    try {
      const res = await contentApi.listReviewParticipants(app.currentSpace.slug, collectionName);
      reviewParticipants = res.reviewers ?? [];
    } catch {
      reviewParticipants = [];
    } finally {
      reviewParticipantsLoading = false;
    }
  }

  async function inspectLease() {
    if (!app.currentSpace || isNew || !entryId) return;
    if (effectiveEntryLockingMode === "soft_warning") {
      currentLease = null;
      leaseBlockedBy = null;
      return;
    }
    try {
      const { lease } = await collaborationApi.getLease(
        app.currentSpace.slug,
        collectionName,
        entryId,
      );
      currentLease = lease?.is_current ? lease : null;
      leaseBlockedBy = lease && !lease.is_current ? lease : null;
      if (!lease) {
        await acquireLease(false);
      }
    } catch {
      currentLease = null;
      leaseBlockedBy = null;
    }
  }

  async function acquireLease(force: boolean) {
    if (!app.currentSpace || isNew || !entryId) return;
    try {
      const { lease } = await collaborationApi.acquireLease(
        app.currentSpace.slug,
        collectionName,
        entryId,
        force,
      );
      currentLease = lease;
      leaseBlockedBy = null;
      collaboration.setLocation({
        path: `/content/${collectionName}/${entryId}`,
        label: entryTitle() ? `Editing: ${entryTitle()}` : "Editing entry",
        collection: collectionName,
        entryId,
        status: "editing",
      });
    } catch (err) {
      if (err instanceof ApiError && err.status === 409) {
        leaseBlockedBy = ((err.data as { conflict?: { lease?: EntryLease } }).conflict?.lease ?? null);
        currentLease = null;
        return;
      }
      throw err;
    }
  }

  function startLeaseRenewal() {
    stopLeaseRenewal();
    if (isNew || !entryId || effectiveEntryLockingMode === "soft_warning") return;
    leaseRenewTimer = setInterval(async () => {
      if (!app.currentSpace || !currentLease) return;
      try {
        const { lease } = await collaborationApi.renewLease(
          app.currentSpace.slug,
          collectionName,
          entryId,
        );
        currentLease = lease;
      } catch (err) {
        if (err instanceof ApiError && err.status === 409) {
          leaseBlockedBy = ((err.data as { conflict?: { lease?: EntryLease } }).conflict?.lease ?? null);
          currentLease = null;
          toast.error("Your editing lease was taken over. Reload to continue.");
        }
      }
    }, 45000);
  }

  function stopLeaseRenewal() {
    if (leaseRenewTimer) {
      clearInterval(leaseRenewTimer);
      leaseRenewTimer = undefined;
    }
  }

  async function releaseLease() {
    if (!app.currentSpace || isNew || !entryId) return;
    try {
      await collaborationApi.releaseLease(app.currentSpace.slug, collectionName, entryId);
    } catch {
      // Best effort on route changes and unload.
    }
  }

  async function takeoverEditing() {
    if (!canOverrideLocks) {
      toast.error("Lock override access is required to take over editing");
      return;
    }
    try {
      await acquireLease(true);
      showTakeoverConfirm = false;
      toast.success("You now have the editing lock");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to take over editing");
    }
  }

  function entryTitle(): string {
    if (!entry) return "";
    const title = entry.data?.title;
    if (typeof title === "string" && title.trim()) return title.trim();
    const name = entry.data?.name;
    if (typeof name === "string" && name.trim()) return name.trim();
    return "";
  }

  function applyWorkspacePreset(nextPreset: WorkspacePreset) {
    if (!availableWorkspacePresets.some((preset) => preset.value === nextPreset)) {
      nextPreset = (editorPolicy.default_workspace as WorkspacePreset) || "write";
    }
    workspacePreset = nextPreset;
    switch (nextPreset) {
      case "write":
        leftRailOpen = false;
        rightRailOpen = true;
        break;
      case "collaborate":
      case "review":
        leftRailOpen = true;
        rightRailOpen = true;
        break;
      case "structured":
        leftRailOpen = true;
        rightRailOpen = true;
        break;
      case "fullscreen":
        leftRailOpen = false;
        rightRailOpen = false;
        break;
    }
  }

  function isDocumentField(field: CollectionField): boolean {
    return field.type === "document" || field.type === "blocks";
  }

  function editorAllowedBlocks(field: CollectionField): string[] | undefined {
    if (Array.isArray(field.allowed_blocks) && field.allowed_blocks.length > 0) {
      return field.allowed_blocks;
    }
    if (Array.isArray(editorPolicy.node_whitelist) && editorPolicy.node_whitelist.length > 0) {
      return editorPolicy.node_whitelist;
    }
    return undefined;
  }

  function syncSourceDraft(fieldName: string, value: unknown) {
    const nextDraft = JSON.stringify(normalizeDocumentValue(value), null, 2);
    const previousLiveDraft = sourceLiveDrafts[fieldName];
    const currentLocalDraft = sourceDrafts[fieldName];
    const preserveLocalSourceDraft =
      documentEditingMode === "source"
      && typeof currentLocalDraft === "string"
      && typeof previousLiveDraft === "string"
      && currentLocalDraft !== previousLiveDraft;
    sourceLiveDrafts = {
      ...sourceLiveDrafts,
      [fieldName]: nextDraft,
    };
    if (preserveLocalSourceDraft) {
      sourceLiveDrift = {
        ...sourceLiveDrift,
        [fieldName]: currentLocalDraft !== nextDraft,
      };
      return;
    }
    sourceDrafts = {
      ...sourceDrafts,
      [fieldName]: nextDraft,
    };
    if (sourceLiveDrift[fieldName]) {
      const nextDrift = { ...sourceLiveDrift };
      delete nextDrift[fieldName];
      sourceLiveDrift = nextDrift;
    }
    if (sourceErrors[fieldName]) {
      const nextErrors = { ...sourceErrors };
      delete nextErrors[fieldName];
      sourceErrors = nextErrors;
    }
  }

  function setDocumentField(field: CollectionField, value: unknown, options?: { skipSharedDraftSave?: boolean }) {
    if (fieldAccessLevel(field) !== "write") return;
    const normalized = normalizeDocumentValue(value);
    const stored = field.type === "blocks" ? documentToBlocks(normalized) : normalized;
    setField(field.name, stored);
    if (!options?.skipSharedDraftSave) {
      queueDocumentSessionSave(field, stored);
    }
  }

  function updateDocumentReviewSelection(field: CollectionField, anchor: ReviewThreadAnchor | null) {
    touchDocumentPresenceField(field.name);
    const locale = field.localized ? currentLocale || defaultLocale : "";
    documentReviewSelections = {
      ...documentReviewSelections,
      [field.name]: anchor ? { field_name: field.name, locale: locale || undefined, anchor } : null,
    };
  }

  function clearDocumentReviewSelection(fieldName: string) {
    documentReviewSelections = {
      ...documentReviewSelections,
      [fieldName]: null,
    };
  }

  function focusReviewThread(thread: ReviewThread) {
    focusedReviewThreadId = thread.id;
    const nextFilter = thread.suggested_text?.trim()
      ? (thread.suggestion_applied_at ? "applied_suggestions" : "pending_suggestions")
      : "comments";
    reviewThreadFilterHint = nextFilter;
    if (!thread.field_name) {
      clearFieldReviewFocus();
      reviewThreadFilterHint = nextFilter;
      focusedReviewThreadId = thread.id;
      rightRailOpen = true;
      return;
    }
    focusComparedField(thread.field_name, "review");
    touchDocumentPresenceField(thread.field_name);
    reviewThreadFilterHint = nextFilter;
    if (thread.anchor) {
      if (documentEditingMode !== "visual") {
        setDocumentEditingMode("visual");
      }
      documentReviewFocus = {
        ...documentReviewFocus,
        [thread.field_name]: {
          from: thread.anchor.from,
          to: thread.anchor.to,
          requestKey: `${thread.id}:${thread.updated_at}`,
        },
      };
    }
  }

  function canApplyReviewSuggestion(thread: ReviewThread): boolean {
    if (!thread.field_name || !thread.anchor || !thread.suggested_text?.trim() || thread.status !== "open" || Boolean(thread.suggestion_applied_at)) return false;
    const field = visibleFields.find((item) => item.name === thread.field_name);
    if (!field || fieldAccessLevel(field) !== "write" || !isDocumentField(field)) return false;
    if (field.localized) {
      const locale = thread.locale?.trim();
      if (locale && locale !== currentLocale) return false;
    }
    return true;
  }

  function applyReviewSuggestion(thread: ReviewThread, resolveAfterApply = false) {
    if (!thread.field_name || !thread.anchor || !thread.suggested_text?.trim()) return;
    if (!canApplyReviewSuggestion(thread)) {
      toast.error("You cannot apply this suggestion in the current editing context.");
      return;
    }
    focusReviewThread(thread);
    if (documentEditingMode !== "visual") {
      setDocumentEditingMode("visual");
    }
    documentSuggestionApplications = {
      ...documentSuggestionApplications,
      [thread.field_name]: {
        threadId: thread.id,
        resolveAfterApply,
        from: thread.anchor.from,
        to: thread.anchor.to,
        text: thread.suggested_text,
        expectedQuote: thread.anchor.quote,
        requestKey: `${thread.id}:${thread.updated_at}:suggestion`,
      },
    };
  }

  function nextApplicableSuggestionThreadForField(fieldName: string): ReviewThread | null {
    return openSuggestionThreads.find((thread) => thread.field_name === fieldName) ?? null;
  }

  function reviewThreadById(threadId: string): ReviewThread | null {
    return reviewThreads.find((thread) => thread.id === threadId) ?? null;
  }

  function applyReviewSuggestionById(threadId: string, resolveAfterApply = false) {
    const thread = reviewThreadById(threadId);
    if (!thread) {
      toast.error("The selected review thread could not be found.");
      return;
    }
    applyReviewSuggestion(thread, resolveAfterApply);
  }

  function applyNextSuggestionForField(fieldName: string, resolveAfterApply = false) {
    const thread = nextApplicableSuggestionThreadForField(fieldName);
    if (!thread) {
      toast.error("No applicable open suggestions are available for this field.");
      return;
    }
    applyReviewSuggestion(thread, resolveAfterApply);
  }

  function applyNextReviewSuggestion() {
    if (!nextApplicableSuggestionThread) {
      toast.error("No applicable open suggestions are available in this editor context.");
      return;
    }
    applyReviewSuggestion(nextApplicableSuggestionThread);
  }

  function applyAndResolveReviewSuggestion(thread: ReviewThread) {
    applyReviewSuggestion(thread, true);
  }

  function handleDocumentReviewAnchorClick(fieldName: string, threadId: string) {
    touchDocumentPresenceField(fieldName);
    const thread = reviewThreadById(threadId);
    if (thread?.field_name === fieldName) {
      focusReviewThread(thread);
      return;
    }
    openFieldReview(fieldName);
  }

  function handleSuggestionApplyResult(fieldName: string, result: { requestKey: string; success: boolean; message?: string }) {
    const pendingApplication = documentSuggestionApplications[fieldName] ?? null;
    documentSuggestionApplications = {
      ...documentSuggestionApplications,
      [fieldName]: null,
    };
    if (!result.success) {
      toast.error(result.message ?? "Failed to apply suggestion.");
      return;
    }
    if (!app.currentSpace || !entryId || !pendingApplication?.threadId) {
      toast.success("Suggestion applied to the draft. Save when you’re ready.");
      return;
    }
    void persistAppliedSuggestion(pendingApplication.threadId, Boolean(pendingApplication.resolveAfterApply));
  }

  async function persistAppliedSuggestion(threadId: string, resolveAfterApply = false) {
    if (!app.currentSpace || !entryId) return;
    try {
      const res = await contentApi.updateReviewThread(
        app.currentSpace.slug,
        collectionName,
        entryId,
        threadId,
        {
          suggestion_applied: true,
          ...(resolveAfterApply ? { status: "resolved" as const } : {}),
        },
      );
      reviewThreads = reviewThreads.map((thread) => (thread.id === threadId ? res.thread : thread));
      reviewThreadReloadNonce += 1;
      if (!isNew && entryId) {
        void loadReviewState(entryId);
      }
      toast.success(resolveAfterApply ? "Suggestion applied and thread resolved. Save when you’re ready." : "Suggestion applied to the draft. Save when you’re ready.");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Suggestion was applied locally, but review state could not be updated.");
      reviewThreadReloadNonce += 1;
    }
  }

  function setDocumentEditingMode(nextMode: "visual" | "source") {
    if (nextMode === "source" && documentEditingMode !== "source") {
      const nextDrafts = { ...sourceDrafts };
      const nextLiveDrafts = { ...sourceLiveDrafts };
      for (const field of documentFields) {
        const normalized = JSON.stringify(normalizeDocumentValue(formData[field.name]), null, 2);
        nextDrafts[field.name] = normalized;
        nextLiveDrafts[field.name] = normalized;
      }
      sourceDrafts = nextDrafts;
      sourceLiveDrafts = nextLiveDrafts;
      sourceErrors = {};
      sourceLiveDrift = {};
    }
    documentEditingMode = nextMode;
  }

  function updateSourceDraft(field: CollectionField, raw: string) {
    const fieldName = field.name;
    sourceDrafts = {
      ...sourceDrafts,
      [fieldName]: raw,
    };
    try {
      JSON.parse(raw);
      if (sourceErrors[fieldName]) {
        const nextErrors = { ...sourceErrors };
        delete nextErrors[fieldName];
        sourceErrors = nextErrors;
      }
    } catch (err) {
      sourceErrors = {
        ...sourceErrors,
        [fieldName]: err instanceof Error ? err.message : "Invalid JSON",
      };
    }
  }

  function sourceLiveDraftValue(field: CollectionField): string {
    return sourceLiveDrafts[field.name] ?? JSON.stringify(normalizeDocumentValue(formData[field.name]), null, 2);
  }

  function sourceDraftValue(field: CollectionField): string {
    return sourceDrafts[field.name] ?? sourceLiveDraftValue(field);
  }

  function sourceDraftDirty(field: CollectionField): boolean {
    return sourceDraftValue(field) !== sourceLiveDraftValue(field);
  }

  function sourceDraftReadyToCommit(field: CollectionField): boolean {
    return fieldAccessLevel(field) === "write" && sourceDraftDirty(field) && !sourceErrors[field.name];
  }

  function sourceDraftNeedsRecovery(field: CollectionField): boolean {
    return Boolean(sourceLiveDrift[field.name]);
  }

  function resetSourceDraftToLive(field: CollectionField) {
    const nextDraft = sourceLiveDraftValue(field);
    sourceDrafts = {
      ...sourceDrafts,
      [field.name]: nextDraft,
    };
    if (sourceErrors[field.name]) {
      const nextErrors = { ...sourceErrors };
      delete nextErrors[field.name];
      sourceErrors = nextErrors;
    }
    if (sourceLiveDrift[field.name]) {
      const nextDrift = { ...sourceLiveDrift };
      delete nextDrift[field.name];
      sourceLiveDrift = nextDrift;
    }
  }

  function commitSourceDraft(field: CollectionField, options?: { silent?: boolean }) {
    if (fieldAccessLevel(field) !== "write") return;
    const raw = sourceDraftValue(field);
    try {
      const parsed = JSON.parse(raw);
      setDocumentField(field, parsed);
      const normalized = JSON.stringify(normalizeDocumentValue(parsed), null, 2);
      sourceDrafts = {
        ...sourceDrafts,
        [field.name]: normalized,
      };
      sourceLiveDrafts = {
        ...sourceLiveDrafts,
        [field.name]: normalized,
      };
      if (sourceErrors[field.name]) {
        const nextErrors = { ...sourceErrors };
        delete nextErrors[field.name];
        sourceErrors = nextErrors;
      }
      if (sourceLiveDrift[field.name]) {
        const nextDrift = { ...sourceLiveDrift };
        delete nextDrift[field.name];
        sourceLiveDrift = nextDrift;
      }
      if (!options?.silent) {
        toast.success(`Committed ${field.label} source changes to the live draft.`);
      }
    } catch (err) {
      sourceErrors = {
        ...sourceErrors,
        [field.name]: err instanceof Error ? err.message : "Invalid JSON",
      };
      if (!options?.silent) {
        toast.error(`Fix the JSON in ${field.label} before committing it to the live draft.`);
      }
    }
  }

  function writableSourceFields(): CollectionField[] {
    return documentFields.filter((field) => fieldAccessLevel(field) === "write");
  }

  function readySourceFields(): CollectionField[] {
    return writableSourceFields().filter((field) => sourceDraftReadyToCommit(field));
  }

  function invalidSourceFields(): CollectionField[] {
    return writableSourceFields().filter((field) => Boolean(sourceErrors[field.name]));
  }

  function driftedSourceFields(): CollectionField[] {
    return writableSourceFields().filter((field) => sourceDraftNeedsRecovery(field));
  }

  function commitReadySourceDrafts() {
    const fields = readySourceFields();
    if (fields.length === 0) {
      toast.error("No valid source changes are ready to commit.");
      return;
    }
    for (const field of fields) {
      commitSourceDraft(field, { silent: true });
    }
    toast.success(`Committed ${fields.length} source document ${fields.length === 1 ? "field" : "fields"} to the live draft.`);
  }

  function resetAllSourceDraftsToLive() {
    const fields = writableSourceFields().filter((field) => sourceDraftDirty(field) || Boolean(sourceErrors[field.name]) || sourceDraftNeedsRecovery(field));
    if (fields.length === 0) {
      toast.success("Source workspace is already aligned with the live draft.");
      return;
    }
    for (const field of fields) {
      resetSourceDraftToLive(field);
    }
    toast.success("Reset local source edits back to the current live draft.");
  }

  async function openVersionCompare(leftVersion: number, rightVersion: number) {
    if (!app.currentSpace) return;
    reviewLoading = true;
    reviewSurfaceOpen = true;
    compareFocusedField = preferredCompareField();
    reviewFields = [...visibleFields];
    try {
      const [left, right] = await Promise.all([
        contentApi.getVersion(app.currentSpace.slug, collectionName, entryId, leftVersion),
        contentApi.getVersion(app.currentSpace.slug, collectionName, entryId, rightVersion),
      ]);
      reviewLeftVersion = left.version;
      reviewRightVersion = right.version;
      reviewLeftLabel = `v${left.version}`;
      reviewRightLabel = `v${right.version}`;
      reviewCompareMode = "versions";
      reviewStaticCompareSnapshot = null;
      reviewDraftCompareSide = "";
      reviewDraftCompareLabel = "";
      if (workspacePreset !== "review") {
        applyWorkspacePreset("review");
      }
    } catch {
      toast.error("Failed to load versions for review");
      reviewSurfaceOpen = false;
    } finally {
      reviewLoading = false;
    }
  }

  function currentDraftReviewSnapshot(): EntryVersion | null {
    if (!entry) return null;
    return {
      id: `draft-${entry.id}`,
      entry_id: entry.id,
      version: entry.current_version,
      translation_key: entry.translation_key,
      data: { ...formData },
      status,
      locale: currentLocale || entry.locale,
      slug: typeof formData.slug === "string" ? formData.slug : entry.slug,
      comment_mode: commentMode,
      scheduled_at: serializedScheduledAt(),
      published_at: entry.published_at,
      created_by: entry.updated_by,
      created_at: entry.updated_at,
    };
  }

  function syncLiveCompareSnapshot() {
    if (reviewCompareMode === "" || reviewDraftCompareSide === "") return;
    const draftSnapshot = currentDraftReviewSnapshot();
    if (!draftSnapshot) return;
    if (reviewCompareMode === "draft_live") {
      if (!reviewStaticCompareSnapshot) return;
      reviewLeftVersion = reviewDraftCompareSide === "left" ? draftSnapshot : reviewStaticCompareSnapshot;
      reviewRightVersion = reviewDraftCompareSide === "right" ? draftSnapshot : reviewStaticCompareSnapshot;
      reviewLeftLabel = reviewDraftCompareSide === "left" ? reviewDraftCompareLabel : `Live v${reviewStaticCompareSnapshot.version}`;
      reviewRightLabel = reviewDraftCompareSide === "right" ? reviewDraftCompareLabel : `Live v${reviewStaticCompareSnapshot.version}`;
      return;
    }
    if (reviewCompareMode === "translation") {
      if (!reviewStaticCompareSnapshot) return;
      reviewLeftVersion = reviewDraftCompareSide === "left" ? draftSnapshot : reviewStaticCompareSnapshot;
      reviewRightVersion = reviewDraftCompareSide === "right" ? draftSnapshot : reviewStaticCompareSnapshot;
      reviewLeftLabel = reviewDraftCompareSide === "left"
        ? reviewDraftCompareLabel
        : `${getLocaleLabel(reviewStaticCompareSnapshot.locale)} · ${translationStatusLabel(reviewStaticCompareSnapshot.status)}`;
      reviewRightLabel = reviewDraftCompareSide === "right"
        ? reviewDraftCompareLabel
        : `${getLocaleLabel(reviewStaticCompareSnapshot.locale)} · ${translationStatusLabel(reviewStaticCompareSnapshot.status)}`;
    }
  }

  async function openDraftToLiveCompare(focusFieldName = "") {
    if (!app.currentSpace || isNew || !entry) return;
    const draftSnapshot = currentDraftReviewSnapshot();
    if (!draftSnapshot) return;
    liveCompareLoading = true;
    reviewLoading = true;
    reviewSurfaceOpen = true;
    compareFocusedField = preferredCompareField(focusFieldName);
    reviewFields = [...visibleFields];
    try {
      const res = await contentApi.getLiveVersion(app.currentSpace.slug, collectionName, entryId);
      reviewCompareMode = "draft_live";
      reviewStaticCompareSnapshot = res.version;
      reviewDraftCompareSide = "right";
      reviewDraftCompareLabel = "Current draft";
      reviewLeftVersion = res.version;
      reviewRightVersion = draftSnapshot;
      reviewLeftLabel = `Live v${res.version.version}`;
      reviewRightLabel = "Current draft";
      if (workspacePreset !== "review") {
        applyWorkspacePreset("review");
      }
    } catch {
      toast.error("Failed to load the live baseline for comparison");
      reviewSurfaceOpen = false;
    } finally {
      liveCompareLoading = false;
      reviewLoading = false;
    }
  }

  function translationStatusLabel(statusValue: string): string {
    switch (statusValue) {
      case "published":
        return "Published";
      case "scheduled":
        return "Scheduled";
      case "draft":
        return "Draft";
      case "archived":
        return "Archived";
      default:
        return statusValue || "Draft";
    }
  }

  function entryToReviewSnapshot(source: Entry): EntryVersion {
    return {
      id: `translation-${source.id}`,
      entry_id: source.id,
      version: source.current_version,
      translation_key: source.translation_key,
      data: { ...source.data },
      status: source.status,
      locale: source.locale,
      slug: source.slug,
      comment_mode: source.comment_mode,
      scheduled_at: source.scheduled_at,
      published_at: source.published_at,
      created_by: source.updated_by,
      created_at: source.updated_at,
    };
  }

  function readTranslationCompareLocaleFromUrl(): string {
    if (typeof window === "undefined") return "";
    return (new URLSearchParams(window.location.search).get("compare_locale") ?? "").trim().toLowerCase();
  }

  function readRequestedReviewFieldFromUrl(): string {
    if (typeof window === "undefined") return "";
    return (new URLSearchParams(window.location.search).get("review_field") ?? "").trim();
  }

  function readRequestedCollaborationFieldFromUrl(): string {
    if (typeof window === "undefined") return "";
    return (new URLSearchParams(window.location.search).get("collab_field") ?? "").trim();
  }

  function readRequestedCollaborationLocaleFromUrl(): string {
    if (typeof window === "undefined") return "";
    return (new URLSearchParams(window.location.search).get("collab_locale") ?? "").trim().toLowerCase();
  }

  function readRequestedCollaborationOpenFromUrl(): boolean {
    if (typeof window === "undefined") return false;
    const value = (new URLSearchParams(window.location.search).get("collab_open") ?? "").trim().toLowerCase();
    return value === "1" || value === "true" || value === "yes";
  }

  function readRequestedCollaborationInspectPersistedDraftFromUrl(): boolean {
    if (typeof window === "undefined") return false;
    const value = (new URLSearchParams(window.location.search).get("inspect_shared_draft") ?? "").trim().toLowerCase();
    return value === "1" || value === "true" || value === "yes";
  }

  function readRequestedCollaborationModeFromUrl(): "write" | "source" | "review" | "compare" | "" {
    if (typeof window === "undefined") return "";
    const value = (new URLSearchParams(window.location.search).get("collab_mode") ?? "").trim().toLowerCase();
    if (value === "write" || value === "source" || value === "review" || value === "compare") {
      return value;
    }
    return "";
  }

  function readRequestedReviewThreadFromUrl(): string {
    if (typeof window === "undefined") return "";
    return (new URLSearchParams(window.location.search).get("review_thread") ?? "").trim();
  }

  function readRequestedReviewFilterFromUrl(): "all" | "pending_suggestions" | "applied_suggestions" | "comments" {
    if (typeof window === "undefined") return "all";
    const value = (new URLSearchParams(window.location.search).get("review_filter") ?? "").trim().toLowerCase();
    if (value === "pending_suggestions" || value === "applied_suggestions" || value === "comments") {
      return value;
    }
    return "all";
  }

  function readRequestedReviewOpenFromUrl(): boolean {
    if (typeof window === "undefined") return false;
    const value = (new URLSearchParams(window.location.search).get("open_review") ?? "").trim().toLowerCase();
    return value === "1" || value === "true" || value === "yes";
  }

  function readRequestedReviewCompareFromUrl(): boolean {
    if (typeof window === "undefined") return false;
    const value = (new URLSearchParams(window.location.search).get("review_compare") ?? "").trim().toLowerCase();
    return value === "live";
  }

  function readRequestedCompareFieldFromUrl(): string {
    if (typeof window === "undefined") return "";
    return (new URLSearchParams(window.location.search).get("compare_field") ?? "").trim();
  }

  function readRequestedReviewAnchorFromUrl(): { from: number; to: number } | null {
    if (typeof window === "undefined") return null;
    const params = new URLSearchParams(window.location.search);
    const from = Number(params.get("review_anchor_from") ?? "");
    const to = Number(params.get("review_anchor_to") ?? "");
    if (!Number.isInteger(from) || !Number.isInteger(to) || from < 1 || to <= from) return null;
    return { from, to };
  }

  function clearTranslationCompareLocaleFromUrl() {
    if (typeof window === "undefined") return;
    const url = new URL(window.location.href);
    url.searchParams.delete("compare_locale");
    window.history.replaceState({}, "", `${url.pathname}${url.search}${url.hash}`);
  }

  function clearRequestedReviewParamsFromUrl() {
    if (typeof window === "undefined") return;
    const url = new URL(window.location.href);
    url.searchParams.delete("review_field");
    url.searchParams.delete("review_thread");
    url.searchParams.delete("review_filter");
    url.searchParams.delete("open_review");
    url.searchParams.delete("review_compare");
    url.searchParams.delete("compare_field");
    url.searchParams.delete("review_anchor_from");
    url.searchParams.delete("review_anchor_to");
    window.history.replaceState({}, "", `${url.pathname}${url.search}${url.hash}`);
  }

  function clearRequestedCollaborationParamsFromUrl() {
    if (typeof window === "undefined") return;
    const url = new URL(window.location.href);
    url.searchParams.delete("collab_field");
    url.searchParams.delete("collab_locale");
    url.searchParams.delete("collab_open");
    url.searchParams.delete("collab_mode");
    url.searchParams.delete("inspect_shared_draft");
    window.history.replaceState({}, "", `${url.pathname}${url.search}${url.hash}`);
  }

  async function maybeOpenRequestedCollaborationFocus() {
    const fieldName = readRequestedCollaborationFieldFromUrl();
    const requestedLocale = readRequestedCollaborationLocaleFromUrl();
    const shouldOpen = readRequestedCollaborationOpenFromUrl();
    const shouldInspectPersistedDraft = readRequestedCollaborationInspectPersistedDraftFromUrl();
    const mode = readRequestedCollaborationModeFromUrl();
    if (!fieldName && !shouldOpen && !shouldInspectPersistedDraft && !mode) return;
    clearRequestedCollaborationParamsFromUrl();
    const field = visibleFields.find((item) => item.name === fieldName);
    if (!field) return;
    const activeLocaleCode = (currentLocale || entry?.locale || "").trim().toLowerCase();
    if (requestedLocale && field.localized && requestedLocale !== activeLocaleCode) {
      return;
    }
    touchDocumentPresenceField(field.name);
    if (mode === "source") {
      if (documentEditingMode !== "source") {
        setDocumentEditingMode("source");
      }
      focusComparedField(field.name);
    } else {
      if (documentEditingMode !== "visual") {
        setDocumentEditingMode("visual");
      }
      focusComparedField(field.name, mode === "review" ? "review" : "focus");
    }
    if (shouldOpen && workspacePreset === "fullscreen") {
      applyWorkspacePreset(mode === "review" || mode === "compare" ? "review" : "collaborate");
    }
    if (shouldInspectPersistedDraft) {
      await inspectPersistedSharedDraft(field);
    }
  }

  async function openTranslationCompare(locale: string) {
    if (!app.currentSpace || !entry || !localizationActive) return;
    if (!locale || locale === currentLocale) return;

    const currentSnapshot = currentDraftReviewSnapshot();
    if (!currentSnapshot) return;

    const targetTranslation = compareableTranslations.find((translation) => translation.locale === locale);
    if (!targetTranslation) {
      toast.error(`No ${getLocaleLabel(locale)} translation is available to compare yet.`);
      return;
    }

    loadingSideBySide = true;
    reviewLoading = true;
    reviewSurfaceOpen = true;
    compareFocusedField = preferredCompareField();
    showSideBySide = false;
    reviewFields = [...localizedFields];

    try {
      const res = await contentApi.get(
        app.currentSpace.slug,
        collectionName,
        targetTranslation.entry_id,
      );
      const targetSnapshot = entryToReviewSnapshot(res.entry);
      const compareToBaseLocale = locale === defaultLocale && currentSnapshot.locale !== defaultLocale;
      reviewCompareMode = "translation";
      reviewStaticCompareSnapshot = targetSnapshot;
      reviewDraftCompareSide = compareToBaseLocale ? "right" : "left";
      reviewDraftCompareLabel = `${getLocaleLabel(currentSnapshot.locale)} · Current draft`;
      reviewLeftVersion = compareToBaseLocale ? targetSnapshot : currentSnapshot;
      reviewRightVersion = compareToBaseLocale ? currentSnapshot : targetSnapshot;
      reviewLeftLabel = compareToBaseLocale
        ? `${getLocaleLabel(targetSnapshot.locale)} · ${translationStatusLabel(targetSnapshot.status)}`
        : `${getLocaleLabel(currentSnapshot.locale)} · Current draft`;
      reviewRightLabel = compareToBaseLocale
        ? `${getLocaleLabel(currentSnapshot.locale)} · Current draft`
        : `${getLocaleLabel(targetSnapshot.locale)} · ${translationStatusLabel(targetSnapshot.status)}`;
      if (workspacePreset !== "review") {
        applyWorkspacePreset("review");
      }
    } catch {
      toast.error("Failed to load the selected translation for comparison");
      reviewSurfaceOpen = false;
    } finally {
      loadingSideBySide = false;
      reviewLoading = false;
    }
  }

  async function maybeOpenRequestedTranslationCompare() {
    const locale = readTranslationCompareLocaleFromUrl();
    if (!locale) return;
    clearTranslationCompareLocaleFromUrl();
    if (!localizationActive || locale === currentLocale) return;
    await openTranslationCompare(locale);
  }

  $effect(() => {
    if (!reviewSurfaceOpen) return;
    if (reviewCompareMode !== "draft_live" && reviewCompareMode !== "translation") return;
    syncLiveCompareSnapshot();
  });

  async function maybeOpenRequestedReviewFocus() {
    const fieldName = readRequestedReviewFieldFromUrl();
    const threadId = readRequestedReviewThreadFromUrl();
    const reviewFilter = readRequestedReviewFilterFromUrl();
    const openReview = readRequestedReviewOpenFromUrl();
    const openCompare = readRequestedReviewCompareFromUrl();
    const compareFieldName = readRequestedCompareFieldFromUrl();
    const reviewAnchor = readRequestedReviewAnchorFromUrl();
    if (!fieldName && !threadId && !openReview && !openCompare && !compareFieldName && !reviewAnchor) return;
    clearRequestedReviewParamsFromUrl();
    if (openCompare && hasLiveBaseline) {
      await openDraftToLiveCompare(compareFieldName || fieldName);
    }
    if (fieldName) {
      const field = visibleFields.find((item) => item.name === fieldName);
      if (field) {
        focusComparedField(fieldName, "review");
        reviewThreadFilterHint = reviewFilter;
        if (reviewAnchor) {
          if (documentEditingMode !== "visual") {
            setDocumentEditingMode("visual");
          }
          documentReviewFocus = {
            ...documentReviewFocus,
            [fieldName]: {
              from: reviewAnchor.from,
              to: reviewAnchor.to,
              requestKey: `url:${fieldName}:${reviewAnchor.from}:${reviewAnchor.to}`,
            },
          };
        }
        if (threadId) {
          focusedReviewThreadId = threadId;
          rightRailOpen = true;
        }
        return;
      }
    }
    if (threadId && !isNew) {
      focusedReviewThreadId = threadId;
      reviewThreadFilterHint = reviewFilter;
      rightRailOpen = true;
      if (workspacePreset === "fullscreen") {
        applyWorkspacePreset("collaborate");
      }
    }
    if (openReview && !isNew) {
      reviewThreadFilterHint = reviewFilter;
      rightRailOpen = true;
      if (workspacePreset === "fullscreen") {
        applyWorkspacePreset("collaborate");
      }
    }
  }

  async function updateEntryReviewState(nextStatus: EntryReviewState["status"]) {
    if (!app.currentSpace || isNew || !entry) return;
    reviewStateMutating = true;
    try {
      const res = await contentApi.updateReviewState(
        app.currentSpace.slug,
        collectionName,
        entry.id,
        { status: nextStatus, note: reviewDecisionNote.trim() || undefined },
      );
      reviewState = res.review_state;
      toast.success(
        nextStatus === "in_review"
          ? "Review requested"
          : nextStatus === "approved"
            ? res.review_state.status === "approved"
              ? "Entry approved"
              : `Approval recorded (${res.review_state.approval_count}/${res.review_state.required_approvals})`
            : nextStatus === "changes_requested"
              ? "Changes requested"
              : "Review state reset",
      );
      if (nextStatus === "in_review" && workspacePreset !== "review") {
        applyWorkspacePreset("review");
      }
      showReviewDecisionDialog = false;
      pendingReviewDecision = null;
      reviewDecisionNote = "";
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to update review state");
    } finally {
      reviewStateMutating = false;
    }
  }

  async function updateEntryContributionState(nextStatus: EntryContributionState["status"]) {
    if (!app.currentSpace || isNew || !entry) return;
    contributionStateMutating = true;
    try {
      const res = await contentApi.updateContributionState(
        app.currentSpace.slug,
        collectionName,
        entry.id,
        { status: nextStatus, note: contributionDecisionNote.trim() || undefined },
      );
      entry = {
        ...entry,
        contribution_state: res.contribution_state,
      };
      toast.success(
        nextStatus === "accepted"
          ? "Contribution accepted"
          : nextStatus === "rejected"
            ? "Contribution rejected"
            : "Contribution moved back to proposed",
      );
      showContributionDecisionDialog = false;
      pendingContributionDecision = null;
      contributionDecisionNote = "";
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to update contribution state");
    } finally {
      contributionStateMutating = false;
    }
  }

  function openReviewDecisionDialog(nextStatus: EntryReviewState["status"]) {
    pendingReviewDecision = nextStatus;
    reviewDecisionNote = "";
    showReviewDecisionDialog = true;
  }

  function reviewDecisionLabel(status: EntryReviewState["status"] | null): string {
    switch (status) {
      case "in_review":
        return "Request review";
      case "approved":
        return "Approve";
      case "changes_requested":
        return "Request changes";
      case "drafting":
        return "Move to drafting";
      default:
        return "Update review state";
    }
  }

  function reviewDecisionDescription(status: EntryReviewState["status"] | null): string {
    switch (status) {
      case "in_review":
        return "Add optional context for reviewers before moving this draft into review.";
      case "approved":
        return "Record an optional approval note to explain what changed or what was validated.";
      case "changes_requested":
        return "Leave a clear review note so the author knows what needs to change next. This note is required.";
      case "drafting":
        return "Add optional context about why this entry is moving back to drafting.";
      default:
        return "Add an optional note for the review timeline.";
    }
  }

  function reviewDecisionNoteRequired(status: EntryReviewState["status"] | null): boolean {
    return status === "changes_requested";
  }

  function openContributionDecisionDialog(nextStatus: EntryContributionState["status"]) {
    pendingContributionDecision = nextStatus;
    contributionDecisionNote = "";
    showContributionDecisionDialog = true;
  }

  function contributionDecisionLabel(status: EntryContributionState["status"] | null): string {
    switch (status) {
      case "accepted":
        return "Accept contribution";
      case "rejected":
        return "Reject contribution";
      case "proposed":
        return "Move back to proposed";
      default:
        return "Update contribution";
    }
  }

  function contributionDecisionDescription(status: EntryContributionState["status"] | null): string {
    switch (status) {
      case "accepted":
        return "Accept this contribution so it can continue through the normal editorial workflow.";
      case "rejected":
        return "Leave a clear note explaining what needs to change before this contribution can be accepted.";
      case "proposed":
        return "Move this contribution back into the inbox for another pass.";
      default:
        return "Update the contribution inbox state.";
    }
  }

  function contributionDecisionNoteRequired(status: EntryContributionState["status"] | null): boolean {
    return status === "rejected";
  }

  function contributionDecisionBadge(status: EntryContributionState["status"]): "default" | "secondary" | "destructive" | "outline" {
    switch (status) {
      case "accepted":
        return "default";
      case "rejected":
        return "destructive";
      case "proposed":
        return "outline";
      default:
        return "secondary";
    }
  }

  function contributionDecisionTimelineLabel(status: EntryContributionState["status"]): string {
    switch (status) {
      case "accepted":
        return "Accepted";
      case "rejected":
        return "Rejected";
      default:
        return "Moved to proposed";
    }
  }

  function reviewDecisionBadge(status: EntryReviewState["status"]): "default" | "secondary" | "outline" {
    switch (status) {
      case "approved":
        return "default";
      case "in_review":
        return "outline";
      case "changes_requested":
        return "secondary";
      default:
        return "secondary";
    }
  }

  function reviewDecisionTimelineLabel(status: EntryReviewState["status"]): string {
    switch (status) {
      case "in_review":
        return "Review requested";
      case "approved":
        return "Approved";
      case "changes_requested":
        return "Changes requested";
      default:
        return "Moved to drafting";
    }
  }

  let latestChangesRequestedDecision = $derived.by(() =>
    (reviewState?.decisions ?? []).find(
      (decision) => decision.to_status === "changes_requested" && Boolean(decision.note?.trim()),
    ) ?? null,
  );
  let latestRejectedContributionDecision = $derived.by(() =>
    (entry?.contribution_state?.decisions ?? []).find(
      (decision) => decision.to_status === "rejected" && Boolean(decision.note?.trim()),
    ) ?? null,
  );
  let openSuggestionThreads = $derived.by(() =>
    reviewThreads.filter((thread) =>
      thread.status === "open"
      && Boolean(thread.suggested_text?.trim())
      && canApplyReviewSuggestion(thread),
    ),
  );
  let suggestionBlockerCount = $derived(
    openReviewTargets.reduce((count, target) => count + (target.suggested_count ?? 0), 0),
  );
  let appliedSuggestionBlockerCount = $derived(
    openReviewTargets.reduce((count, target) => count + (target.applied_suggestion_count ?? 0), 0),
  );
  let nextApplicableSuggestionThread = $derived.by(() => {
    if (openSuggestionThreads.length === 0) return null;
    return openSuggestionThreads.find((thread) => {
      if (!thread.field_name) return false;
      const field = visibleFields.find((item) => item.name === thread.field_name) ?? null;
      return threadAppliesToCurrentLocale(thread, field);
    }) ?? openSuggestionThreads[0];
  });
  let emphasizedCompareFields = $derived.by(() =>
    Array.from(
      new Set(
        openReviewTargets
          .map((target) => target.field_name?.trim() ?? "")
          .filter(Boolean),
      ),
    ),
  );

  function firstVisibleBlockingCompareField(): string {
    return emphasizedCompareFields.find((fieldName) => visibleFields.some((field) => field.name === fieldName)) ?? "";
  }

  function preferredCompareField(focusFieldName = ""): string {
    if (focusFieldName && visibleFields.some((field) => field.name === focusFieldName)) {
      return focusFieldName;
    }
    if (compareFocusedField && visibleFields.some((field) => field.name === compareFocusedField)) {
      return compareFocusedField;
    }
    if (selectedReviewField && visibleFields.some((field) => field.name === selectedReviewField)) {
      return selectedReviewField;
    }
    return firstVisibleBlockingCompareField();
  }

  function focusFirstCompareBlocker(mode: "focus" | "review" = "focus") {
    const fieldName = firstVisibleBlockingCompareField();
    if (!fieldName) return;
    focusComparedField(fieldName, mode);
  }

  function openFocusedCompareReview() {
    if (compareFocusedField && emphasizedCompareFields.includes(compareFocusedField)) {
      focusComparedField(compareFocusedField, "review");
      return;
    }
    focusFirstCompareBlocker("review");
  }

  function openFocusedReviewThread() {
    const focusedThread = focusedReviewThreadId
      ? reviewThreads.find((thread) => thread.id === focusedReviewThreadId)
      : null;
    if (!focusedThread) {
      openFocusedCompareReview();
      return;
    }
    focusReviewThread(focusedThread);
  }

  function reviewRecoverySummaryLabel(): string {
    if (openReviewTargets.length > 0) {
      const summary = reviewBlockerSummary();
      const blockerMessage = summary
        ? `Resolve feedback in ${summary} before the next approval or live step.`
        : "Resolve the remaining review blockers before the next approval or live step.";
      if (appliedSuggestionBlockerCount > 0) {
        return `${blockerMessage} ${appliedSuggestionBlockerCount} suggestion${appliedSuggestionBlockerCount === 1 ? " is" : "s are"} already applied in the draft.`;
      }
      return blockerMessage;
    }
    if (reviewState?.status === "changes_requested") {
      return latestChangesRequestedDecision?.note?.trim()
        ?? "Work through the requested changes and send the draft back for review when it is ready.";
    }
    if (hasLiveBaseline) {
      return "Compare the working draft against the live baseline before requesting review or sending it live.";
    }
    return "Continue the next review step for this draft.";
  }

  function openReviewerDialog() {
    selectedReviewerIds = (reviewState?.assignees ?? []).map((assignee) => assignee.user_id);
    showReviewerDialog = true;
  }

  function toggleReviewerSelection(userId: string, checked: boolean) {
    const next = new Set(selectedReviewerIds);
    if (checked) {
      next.add(userId);
    } else {
      next.delete(userId);
    }
    selectedReviewerIds = Array.from(next);
  }

  async function saveReviewAssignees() {
    if (!app.currentSpace || isNew || !entry) return;
    reviewAssigneesMutating = true;
    try {
      const res = await contentApi.updateReviewAssignees(
        app.currentSpace.slug,
        collectionName,
        entry.id,
        { user_ids: selectedReviewerIds },
      );
      const previousStatus = reviewState?.status;
      reviewState = res.review_state ?? {
        ...(reviewState ?? {
          entry_id: entry.id,
          space_id: entry.space_id,
          collection_id: entry.collection_id,
          status: "drafting",
          open_thread_count: 0,
          approval_count: 0,
          required_approvals: requiredApprovalCount,
          current_user_approved: false,
          approvals: [],
          decisions: [],
          assignees: [],
          updated_at: new Date().toISOString(),
        }),
        assignees: res.assignees ?? [],
      };
      if (previousStatus === "approved" && reviewState.status !== "approved") {
        toast.info("Reviewers updated. Approval was reopened because the assigned approvers changed.");
      } else if (reviewState) {
        toast.success("Reviewers updated");
      }
      showReviewerDialog = false;
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to update reviewers");
    } finally {
      reviewAssigneesMutating = false;
    }
  }

  function applySavedEntry(saved: Entry) {
    entry = saved;
    formData = { ...saved.data };
    status = saved.status;
    commentMode = saved.comment_mode ?? "inherit";
    currentLocale = saved.locale || currentLocale;
    scheduledAt = formatDateTimeLocal(saved.scheduled_at);
    syncWorkflowStateFromEntry(saved);
    syncLeaseStateFromEntry(saved);
    lastSavedData = editorSnapshot(
      saved.data,
      saved.status,
      saved.comment_mode ?? "inherit",
      saved.scheduled_at,
      saved.locale,
    );
    staleConflict = null;
    sourceDrafts = {};
    sourceLiveDrafts = {};
    sourceErrors = {};
    sourceLiveDrift = {};
  }

  function documentSessionStateForField(fieldName: string): DocumentSessionState | null {
    return documentSessionStates[fieldName] ?? null;
  }

  function pendingDocumentSessionStateForField(fieldName: string): DocumentSessionState | null {
    return documentSessionPendingStates[fieldName] ?? null;
  }

  function documentSessionSyncing(fieldName: string): boolean {
    return Boolean(documentSessionSaving[fieldName]);
  }

  function documentSessionLoadingField(fieldName: string): boolean {
    return Boolean(documentSessionLoading[fieldName]);
  }

  function documentSessionSyncError(fieldName: string): string {
    return documentSessionSyncErrors[fieldName] ?? "";
  }

  function documentValueSnapshot(value: unknown): string {
    return JSON.stringify(normalizeDocumentValue(value));
  }

  function documentFieldSnapshot(fieldName: string): string {
    return documentValueSnapshot(formData[fieldName]);
  }

  function entryDocumentFieldSnapshot(fieldName: string): string {
    return documentValueSnapshot(entry?.data?.[fieldName]);
  }

  function documentSessionUpdatedLabel(state: DocumentSessionState | null): string {
    if (!state) return "";
    const who = state.updated_by_name?.trim() || "another collaborator";
    return `Shared draft v${state.version} updated by ${who} on ${new Date(state.updated_at).toLocaleString()}`;
  }

  function documentCollaborationStateForField(fieldName: string): (typeof documentCollaborationFieldStates)[number] | null {
    return documentCollaborationFieldStates.find((state) => state.field_name === fieldName) ?? null;
  }

  function documentSessionHasUnsyncedLocalChanges(fieldName: string): boolean {
    const base = documentSessionSyncedSnapshots[fieldName];
    if (!base) return false;
    return documentFieldSnapshot(fieldName) !== base;
  }

  function syncDocumentCollaborationFieldState(field: CollectionField, state: DocumentSessionState | null) {
    if (!entry?.document_collaboration) return;
    const locale = documentFieldLocale(field) || "";
    const currentStates = entry.document_collaboration.field_states ?? [];
    const nextStates = currentStates.filter((item) => item.field_name !== field.name || (item.locale ?? "") !== locale);
    if (state) {
      const normalizedSnapshot = JSON.stringify(normalizeDocumentValue(state.document));
      nextStates.unshift({
        key: state.key,
        field_name: field.name,
        locale,
        shared: !locale,
        version: state.version,
        updated_by: state.updated_by,
        updated_by_name: state.updated_by_name,
        updated_at: state.updated_at,
        diverged_from_entry: normalizedSnapshot !== entryDocumentFieldSnapshot(field.name),
      });
    }
    nextStates.sort((left, right) => new Date(right.updated_at).getTime() - new Date(left.updated_at).getTime());
    entry = {
      ...entry,
      document_collaboration: {
        ...entry.document_collaboration,
        field_states: nextStates,
        persisted_state_count: nextStates.length,
        diverged_field_count: nextStates.filter((item) => item.diverged_from_entry).length,
      },
    };
  }

  function applyDocumentSessionState(field: CollectionField, state: DocumentSessionState) {
    const normalized = normalizeDocumentValue(state.document);
    const stored = field.type === "blocks" ? documentToBlocks(normalized) : normalized;
    formData = { ...formData, [field.name]: stored };
    syncSourceDraft(field.name, stored);
    documentSessionStates = {
      ...documentSessionStates,
      [field.name]: state,
    };
    documentSessionPendingStates = {
      ...documentSessionPendingStates,
      [field.name]: null,
    };
    documentSessionSyncedSnapshots = {
      ...documentSessionSyncedSnapshots,
      [field.name]: JSON.stringify(normalizeDocumentValue(stored)),
    };
    if (documentSessionSyncErrors[field.name]) {
      const nextErrors = { ...documentSessionSyncErrors };
      delete nextErrors[field.name];
      documentSessionSyncErrors = nextErrors;
    }
    syncDocumentCollaborationFieldState(field, state);
  }

  function requestSharedDraftReset(field: CollectionField) {
    sharedDraftResetTargetField = field;
    showSharedDraftResetDialog = true;
  }

  async function loadDocumentSession(field: CollectionField) {
    if (!app.currentSpace || isNew || !entry || !documentCollaboration?.realtime_enabled) return;
    const fieldName = field.name;
    documentSessionLoading = {
      ...documentSessionLoading,
      [fieldName]: true,
    };
    try {
      const res = await collaborationApi.getDocumentSession(
        app.currentSpace.slug,
        collectionName,
        entry.id,
        fieldName,
        documentFieldLocale(field) || undefined,
      );
      const state = res.state;
      if (!state) {
        documentSessionStates = {
          ...documentSessionStates,
          [fieldName]: null,
        };
        documentSessionPendingStates = {
          ...documentSessionPendingStates,
          [fieldName]: null,
        };
        return;
      }
      const currentSnapshot = documentFieldSnapshot(fieldName);
      const entrySnapshot = entryDocumentFieldSnapshot(fieldName);
      const previousSyncedSnapshot = documentSessionSyncedSnapshots[fieldName] ?? entrySnapshot;
      const nextSnapshot = JSON.stringify(normalizeDocumentValue(state.document));
      const currentState = documentSessionStates[fieldName];
      const isNewer = !currentState || state.version > currentState.version || state.updated_at !== currentState.updated_at;
      const canApplyDirectly =
        currentSnapshot === nextSnapshot ||
        currentSnapshot === entrySnapshot ||
        currentSnapshot === previousSyncedSnapshot;

      if (canApplyDirectly) {
        applyDocumentSessionState(field, state);
      } else if (isNewer && currentSnapshot !== nextSnapshot) {
        documentSessionStates = {
          ...documentSessionStates,
          [fieldName]: state,
        };
        documentSessionPendingStates = {
          ...documentSessionPendingStates,
          [fieldName]: state,
        };
      }
    } catch (err) {
      documentSessionSyncErrors = {
        ...documentSessionSyncErrors,
        [fieldName]: err instanceof Error ? err.message : "Failed to load shared draft state.",
      };
    } finally {
      documentSessionLoading = {
        ...documentSessionLoading,
        [fieldName]: false,
      };
    }
  }

  function queueDocumentSessionSave(field: CollectionField, value: unknown) {
    if (!app.currentSpace || isNew || !entry || !documentCollaboration?.realtime_enabled) return;
    const fieldName = field.name;
    const nextSnapshot = documentValueSnapshot(value);
    const currentState = documentSessionStates[fieldName];
    if (documentSessionSyncedSnapshots[fieldName] === nextSnapshot && currentState) {
      return;
    }
    const existingTimer = documentSessionSaveTimers.get(field.name);
    if (existingTimer) {
      clearTimeout(existingTimer);
    }
    const timer = setTimeout(() => {
      documentSessionSaveTimers.delete(field.name);
      const promise = saveDocumentSession(field, value).finally(() => {
        documentSessionSavePromises.delete(field.name);
      });
      documentSessionSavePromises.set(field.name, promise);
      void promise;
    }, 1200);
    documentSessionSaveTimers.set(field.name, timer);
  }

  async function saveDocumentSession(field: CollectionField, value: unknown): Promise<DocumentSessionState | null> {
    if (!app.currentSpace || isNew || !entry || !documentCollaboration?.realtime_enabled) return null;
    const fieldName = field.name;
    const nextSnapshot = documentValueSnapshot(value);
    const existingState = documentSessionStates[fieldName] ?? null;
    if (documentSessionSyncedSnapshots[fieldName] === nextSnapshot && existingState) {
      return existingState;
    }
    documentSessionSaving = {
      ...documentSessionSaving,
      [fieldName]: true,
    };
    try {
      const res = await collaborationApi.saveDocumentSession(
        app.currentSpace.slug,
        collectionName,
        entry.id,
        fieldName,
        value,
        documentFieldLocale(field) || undefined,
      );
      const state = res.state;
      documentSessionStates = {
        ...documentSessionStates,
        [fieldName]: state,
      };
      documentSessionPendingStates = {
        ...documentSessionPendingStates,
        [fieldName]: null,
      };
      documentSessionSyncedSnapshots = {
        ...documentSessionSyncedSnapshots,
        [fieldName]: nextSnapshot,
      };
      if (documentSessionSyncErrors[fieldName]) {
        const nextErrors = { ...documentSessionSyncErrors };
        delete nextErrors[fieldName];
        documentSessionSyncErrors = nextErrors;
      }
      syncDocumentCollaborationFieldState(field, state);
      documentSessionLoadTokens = {
        ...documentSessionLoadTokens,
        [fieldName]: `${state.key}:${state.version}`,
      };
      return state;
    } catch (err) {
      documentSessionSyncErrors = {
        ...documentSessionSyncErrors,
        [fieldName]: err instanceof Error ? err.message : "Failed to sync shared draft state.",
      };
      return null;
    } finally {
      documentSessionSaving = {
        ...documentSessionSaving,
        [fieldName]: false,
      };
    }
  }

  async function flushDocumentSessionMaterialization(
    fieldsToFlush: CollectionField[] = documentFields.filter((field) => fieldAccessLevel(field) === "write"),
  ): Promise<void> {
    if (!fieldsToFlush.length) return;
    const tasks: Promise<unknown>[] = [];
    for (const field of fieldsToFlush) {
      const pendingTimer = documentSessionSaveTimers.get(field.name);
      if (pendingTimer) {
        clearTimeout(pendingTimer);
        documentSessionSaveTimers.delete(field.name);
        const promise = saveDocumentSession(field, formData[field.name]).finally(() => {
          documentSessionSavePromises.delete(field.name);
        });
        documentSessionSavePromises.set(field.name, promise);
      }
      const existing = documentSessionSavePromises.get(field.name);
      if (existing) {
        tasks.push(existing);
        continue;
      }
      const nextSnapshot = documentFieldSnapshot(field.name);
      const existingState = documentSessionStates[field.name] ?? null;
      if (documentSessionSyncedSnapshots[field.name] === nextSnapshot && existingState) {
        continue;
      }
      const promise = saveDocumentSession(field, formData[field.name]).finally(() => {
        documentSessionSavePromises.delete(field.name);
      });
      documentSessionSavePromises.set(field.name, promise);
      tasks.push(promise);
    }
    if (tasks.length > 0) {
      await Promise.allSettled(tasks);
    }
  }

  async function confirmSharedDraftReset() {
    const field = sharedDraftResetTargetField;
    if (!field || !entry || !documentCollaboration?.realtime_enabled) return;
    const fallbackValue = field.type === "blocks"
      ? documentToBlocks(normalizeDocumentValue(undefined))
      : normalizeDocumentValue(undefined);
    const savedValue = typeof entry.data?.[field.name] === "undefined" ? fallbackValue : entry.data[field.name];
    sharedDraftResetSubmitting = true;
    try {
      formData = {
        ...formData,
        [field.name]: savedValue,
      };
      syncSourceDraft(field.name, savedValue);
      documentSessionPendingStates = {
        ...documentSessionPendingStates,
        [field.name]: null,
      };
      const savedState = await saveDocumentSession(field, savedValue);
      if (!savedState) {
        throw new Error("Failed to reset shared draft");
      }
      toast.success(`Reset shared draft for ${field.label} to the saved entry`);
      showSharedDraftResetDialog = false;
      sharedDraftResetTargetField = null;
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to reset shared draft");
    } finally {
      sharedDraftResetSubmitting = false;
    }
  }

  function acceptRemoteDocumentSession(field: CollectionField) {
    const pending = pendingDocumentSessionStateForField(field.name);
    if (!pending) return;
    applyDocumentSessionState(field, pending);
  }

  function dismissRemoteDocumentSession(fieldName: string) {
    const pending = pendingDocumentSessionStateForField(fieldName);
    if (!pending) return;
    documentSessionStates = {
      ...documentSessionStates,
      [fieldName]: pending,
    };
    documentSessionPendingStates = {
      ...documentSessionPendingStates,
      [fieldName]: null,
    };
  }

  function editorSnapshot(
    data: Record<string, unknown>,
    entryStatus: string,
    entryCommentMode: "inherit" | "disabled" | "open" | "closed",
    entryScheduledAt: string | null | undefined,
    entryLocale: string,
  ) {
    let normalizedScheduledAt: string | null = null;
    if (entryScheduledAt) {
      const parsed = new Date(entryScheduledAt);
      if (!Number.isNaN(parsed.getTime())) {
        normalizedScheduledAt = parsed.toISOString();
      }
    }
    return JSON.stringify({
      data: writableEntryData(data),
      status: entryStatus,
      comment_mode: entryCommentMode,
      scheduled_at: normalizedScheduledAt,
      locale: entryLocale,
    });
  }

  function formatDateTimeLocal(value: string | null | undefined): string {
    if (!value) return "";
    const parsed = new Date(value);
    if (Number.isNaN(parsed.getTime())) return "";
    const local = new Date(parsed.getTime() - parsed.getTimezoneOffset() * 60_000);
    return local.toISOString().slice(0, 16);
  }

  function serializedScheduledAt(): string | null {
    if (!scheduledAt) return null;
    const parsed = new Date(scheduledAt);
    if (Number.isNaN(parsed.getTime())) return null;
    return parsed.toISOString();
  }

  function handleSaveError(err: unknown, fallback = "Save failed") {
    if (err instanceof ApiError && err.status === 409) {
      const data = err.data as {
        code?: string;
        conflict?: SaveConflictError & {
          lease?: EntryLease;
          review_state?: EntryReviewState["status"];
          open_thread_count?: number;
          open_thread_targets?: ReviewThreadTargetSummary[];
          policy?: string;
          missing_locales?: string[];
          non_live_locales?: string[];
        };
      };
      if (data.code === "stale_version" && data.conflict) {
        staleConflict = data.conflict;
        if (data.conflict.lease) {
          leaseBlockedBy = data.conflict.lease;
        }
        toast.error("This entry changed on the server. Reload before saving again.");
        return;
      }
      if (data.code === "lease_conflict") {
        leaseBlockedBy = data.conflict?.lease ?? null;
        currentLease = null;
        toast.error("Another user is actively editing this entry.");
        return;
      }
      if (data.code === "review_required") {
        if (reviewState && data.conflict?.review_state) {
          reviewState = {
            ...reviewState,
            status: data.conflict.review_state,
          };
        }
        toast.error("This collection requires an approved review before content can go live.");
        return;
      }
      if (data.code === "translation_completion_required") {
        const missing = data.conflict?.missing_locales?.length ?? 0;
        const nonLive = data.conflict?.non_live_locales?.length ?? 0;
        if (missing > 0 && nonLive > 0) {
          toast.error(
            `This collection requires complete locale coverage before going live: ${missing} missing and ${nonLive} not yet live.`,
          );
          return;
        }
        if (missing > 0) {
          toast.error(
            missing === 1
              ? "This collection requires the remaining locale to be created before going live."
              : `This collection requires ${missing} missing locales to be created before going live.`,
          );
          return;
        }
        if (nonLive > 0) {
          toast.error(
            nonLive === 1
              ? "This collection requires the remaining locale to be published or scheduled before going live."
              : `This collection requires ${nonLive} locales to be published or scheduled before going live.`,
          );
          return;
        }
        toast.error("This collection requires complete locale coverage before content can go live.");
        return;
      }
      if (data.code === "review_assignees_required") {
        toast.error("Assign at least one reviewer before moving this entry into review.");
        return;
      }
      if (data.code === "review_approvers_required") {
        toast.error("Assign enough approval-capable reviewers before moving this entry into review.");
        return;
      }
      if (data.code === "review_assignment_required") {
        toast.error("Only assigned reviewers can approve or request changes for this entry.");
        return;
      }
      if (data.code === "open_review_threads") {
        if (reviewState && typeof data.conflict?.open_thread_count === "number") {
          reviewState = {
            ...reviewState,
            open_thread_count: data.conflict.open_thread_count,
            open_thread_targets: data.conflict.open_thread_targets ?? reviewState.open_thread_targets,
          };
        }
        const blocker = (data.conflict?.open_thread_targets ?? []).find((target) => target.field_name?.trim());
        rightRailOpen = true;
        if (workspacePreset === "fullscreen") {
          applyWorkspacePreset("collaborate");
        }
        if (blocker?.field_name) {
          focusComparedField(blocker.field_name, "review");
        }
        if (blocker?.thread_id) {
          focusedReviewThreadId = blocker.thread_id;
        }
        if ((blocker?.suggested_count ?? 0) > 0) {
          reviewThreadFilterHint = "pending_suggestions";
        } else if ((blocker?.applied_suggestion_count ?? 0) > 0) {
          reviewThreadFilterHint = "applied_suggestions";
        } else {
          reviewThreadFilterHint = "comments";
        }
        const count = data.conflict?.open_thread_count ?? 0;
        const summary = reviewTargetSummaryFromTargets(data.conflict?.open_thread_targets);
        toast.error(
          summary
            ? count === 1
              ? `Resolve the remaining open review thread in ${summary} before approving or sending this entry live.`
              : `Resolve ${count} open review threads across ${summary} before approving or sending this entry live.`
            : count === 1
              ? "Resolve the remaining open review thread before approving or sending this entry live."
              : count > 1
                ? `Resolve ${count} open review threads before approving or sending this entry live.`
                : "Resolve all open review threads before approving or sending this entry live.",
        );
        return;
      }
    }
    toast.error(err instanceof Error ? err.message : fallback);
  }

  async function reloadFromServer() {
    staleConflict = null;
    const requestKey = app.currentSpace?.slug && collectionName
      ? `${app.currentSpace.slug}:${collectionName}:${entryId}`
      : "";
    if (!requestKey) return;
    loadRequestedKey = requestKey;
    await load(requestKey);
    await inspectLease();
  }

  function setField(name: string, value: unknown) {
    const field = fields.find((item) => item.name === name);
    if (field && fieldAccessLevel(field) !== "write") return;
    formData = { ...formData, [name]: value };
  }

  function roleMatches(allowedRoles: string[] | undefined): boolean {
    if (!allowedRoles || allowedRoles.length === 0) return true;
    if (!currentRoleName) return true;
    return allowedRoles.some((role) => role.trim().toLowerCase() === currentRoleName);
  }

  function isSystemRole(role: string): boolean {
    return ["owner", "admin", "editor", "author", "viewer"].includes(role);
  }

  function scopedFieldAccess(fieldName: string): FieldAccessLevel {
    const scoped = currentCollectionScope?.field_access?.[fieldName];
    if (scoped === "hidden" || scoped === "read" || scoped === "write") {
      return scoped;
    }
    return "write";
  }

  function fieldAccessLevel(field: CollectionField): FieldAccessLevel {
    const scopeLevel = scopedFieldAccess(field.name);
    if (scopeLevel === "hidden") {
      return "hidden";
    }
    if (!roleMatches(field.read_roles)) {
      return "hidden";
    }
    if (scopeLevel === "read") {
      return "read";
    }
    if (!roleMatches(field.write_roles)) {
      return "read";
    }
    return "write";
  }

  function fieldReadOnly(field: CollectionField): boolean {
    return fieldAccessLevel(field) !== "write";
  }

  function fieldAccessLabel(field: CollectionField): string | null {
    const access = fieldAccessLevel(field);
    return access === "read" ? "Read only" : null;
  }

  function fieldAccessVariant(field: CollectionField): "outline" | "secondary" {
    return fieldAccessLevel(field) === "read" ? "outline" : "secondary";
  }

  function writableEntryData(data: Record<string, unknown>): Record<string, unknown> {
    const next: Record<string, unknown> = {};
    for (const field of writableFields) {
      if (field.name in data) {
        next[field.name] = data[field.name];
      }
    }
    return next;
  }

  function fieldJsonValue(field: CollectionField): string {
    const value = formData[field.name];
    if (typeof value === "string") {
      return value;
    }
    return JSON.stringify(value ?? null, null, 2);
  }

  function documentFieldHtml(field: CollectionField): string {
    return documentToHtml(formData[field.name]);
  }

  function extensionFieldDefinition(fieldType: string): ExtensionFieldType | undefined {
    return extensionFieldTypes.find((item) => item.key === fieldType);
  }

  function customFieldInputKind(field: CollectionField): string | null {
    const definition = extensionFieldDefinition(field.type);
    if (!definition) return null;
    return definition.admin_ui || definition.base_type;
  }

  function customFieldPlaceholder(field: CollectionField): string {
    return extensionFieldDefinition(field.type)?.placeholder || field.label;
  }

  function customFieldNumberLimit(field: CollectionField): number {
    const raw = field.config?.max;
    return typeof raw === "number" && raw > 0 ? raw : 5;
  }

  function customFieldConfigFields(field: CollectionField): ExtensionSettingField[] {
    return extensionFieldDefinition(field.type)?.config_fields ?? [];
  }

  function relationAllowsMultiple(field: CollectionField): boolean {
    return field.cardinality === "one_to_many" || field.cardinality === "many_to_many";
  }

  function relationValues(field: CollectionField): string[] {
    const value = formData[field.name];
    if (Array.isArray(value)) {
      return value.map(String).filter(Boolean);
    }
    if (typeof value === "string" && value.trim() !== "") {
      return [value];
    }
    return [];
  }

  function blockFieldToHtml(value: unknown): string {
    if (typeof value === "string") return value;
    if (!Array.isArray(value)) return "";
    return serializeBlocksToHtml(value);
  }

  function htmlToBlockField(html: string): Array<Record<string, unknown>> {
    const doc = new DOMParser().parseFromString(html || "", "text/html");
    return parseBlocksFromRoot(doc.body);
  }

  function serializeBlocksToHtml(value: unknown): string {
    if (!Array.isArray(value)) return "";

    return value
      .map((rawBlock) => serializeSingleBlock(rawBlock))
      .join("");
  }

  function serializeSingleBlock(rawBlock: unknown): string {
    if (!rawBlock || typeof rawBlock !== "object") return "";
    const block = rawBlock as {
      type?: string;
      data?: Record<string, unknown>;
    };
    const data = block.data ?? {};

    switch (block.type) {
      case "heading": {
        const level = Math.min(
          6,
          Math.max(1, Number(data.level) || 2),
        );
        return `<h${level}>${escapeHtml(String(data.text ?? ""))}</h${level}>`;
      }
      case "quote": {
        const text = `<p>${escapeHtml(String(data.text ?? ""))}</p>`;
        const citation = String(data.citation ?? "").trim();
        return `<blockquote>${text}${citation ? `<footer>${escapeHtml(citation)}</footer>` : ""}</blockquote>`;
      }
      case "code":
        return `<pre><code>${escapeHtml(String(data.code ?? ""))}</code></pre>`;
      case "list": {
        const style = String(data.style ?? "unordered");
        const items = Array.isArray(data.items) ? data.items : [];
        const checked = Array.isArray(data.checked) ? data.checked : [];
        if (style === "checklist") {
          const listItems = items
            .map((item, index) => {
              const isChecked = checked[index] ? "true" : "false";
              const checkedAttr = checked[index] ? " checked" : "";
              return `<li data-type="taskItem" data-checked="${isChecked}"><label contenteditable="false"><input type="checkbox"${checkedAttr}><span></span></label><div><p>${escapeHtml(String(item ?? ""))}</p></div></li>`;
            })
            .join("");
          return `<ul data-type="taskList">${listItems}</ul>`;
        }
        const tag = style === "ordered" ? "ol" : "ul";
        const listItems = items
          .map((item) => `<li>${escapeHtml(String(item ?? ""))}</li>`)
          .join("");
        return `<${tag}>${listItems}</${tag}>`;
      }
      case "divider":
        return "<hr>";
      case "table": {
        const rows = Array.isArray(data.rows) ? data.rows : [];
        const hasHeader = Boolean(data.has_header);
        const headerRow = hasHeader && Array.isArray(rows[0]) ? rows[0] : [];
        const bodyRows = hasHeader ? rows.slice(1) : rows;
        const thead = headerRow.length > 0
          ? `<thead><tr>${headerRow.map((cell) => `<th>${escapeHtml(String(cell ?? ""))}</th>`).join("")}</tr></thead>`
          : "";
        const tbody = `<tbody>${bodyRows
          .map((row) =>
            Array.isArray(row)
              ? `<tr>${row.map((cell) => `<td>${escapeHtml(String(cell ?? ""))}</td>`).join("")}</tr>`
              : "",
          )
          .join("")}</tbody>`;
        return `<table>${thead}${tbody}</table>`;
      }
      case "grid": {
        const rawColumns = Array.isArray(data.columns) ? data.columns : [];
        const columns = rawColumns.length >= 2 ? rawColumns : [[], []];
        const cells = columns.map((column, index) => {
          const content = serializeBlocksToHtml(column);
          const fallback = content.trim() ? content : "<p></p>";
          return `<td data-grid-column="${index}">${fallback}</td>`;
        }).join("");
        return `<table data-block-type="grid" data-grid-columns="${columns.length}"><tbody><tr>${cells}</tr></tbody></table>`;
      }
      case "image": {
        const assetId = String(data.asset_id ?? "").trim();
        const caption = String(data.caption ?? "").trim();
        const image = `<img src="/uploads/${escapeHtml(assetId)}" data-asset-id="${escapeHtml(assetId)}" alt="${escapeHtml(String(data.alt ?? ""))}">`;
        return `<figure>${image}${caption ? `<figcaption>${escapeHtml(caption)}</figcaption>` : ""}</figure>`;
      }
      case "callout": {
        const tone = escapeHtml(String(data.tone ?? "info"));
        const title = escapeHtml(String(data.title ?? ""));
        const body = escapeHtml(String(data.body ?? ""));
        return `<aside data-extension-block="callout" data-tone="${tone}">${title ? `<strong>${title}</strong>` : ""}<p>${body}</p></aside>`;
      }
      case "button": {
        const label = escapeHtml(String(data.label ?? "Learn more"));
        const target = escapeHtml(String(data.url ?? "/"));
        const variant = escapeHtml(String(data.variant ?? "primary"));
        return `<p><a data-extension-block="button" data-variant="${variant}" href="${target}">${label}</a></p>`;
      }
      default:
        return `<p>${escapeHtml(String(data.text ?? ""))}</p>`;
    }
  }

  function parseBlocksFromRoot(root: ParentNode): Array<Record<string, unknown>> {
    const blocks: Array<Record<string, unknown>> = [];

    for (const child of Array.from(root.children)) {
      const tag = child.tagName.toLowerCase();

      if (/^h[1-6]$/.test(tag)) {
        blocks.push({
          type: "heading",
          data: {
            text: child.textContent?.trim() ?? "",
            level: Number(tag.slice(1)),
          },
        });
        continue;
      }

      if (tag === "blockquote") {
        blocks.push({
          type: "quote",
          data: {
            text:
              child.querySelector("p")?.textContent?.trim() ??
              child.textContent?.trim() ??
              "",
            citation:
              child.querySelector("footer")?.textContent?.trim() ?? "",
          },
        });
        continue;
      }

      if (tag === "pre") {
        const code = child.querySelector("code");
        blocks.push({
          type: "code",
          data: {
            code: code?.textContent ?? child.textContent ?? "",
            language: "",
          },
        });
        continue;
      }

      if (tag === "ul" || tag === "ol") {
        const listItems = [...child.querySelectorAll(":scope > li")];
        const checklist = child.getAttribute("data-type") === "taskList" ||
          listItems.some((item) => item.getAttribute("data-checked") !== null);
        const items = listItems.map((item) =>
          checklist
            ? item.querySelector("div")?.textContent?.trim() ??
              item.textContent?.trim() ??
              ""
            : item.textContent?.trim() ?? "",
        ).filter(Boolean);
        if (items.length > 0) {
          blocks.push({
            type: "list",
            data: {
              style: checklist ? "checklist" : tag === "ol" ? "ordered" : "unordered",
              items,
              checked: checklist
                ? listItems.map((item) =>
                    item.getAttribute("data-checked") === "true"
                  )
                : undefined,
            },
          });
        }
        continue;
      }

      if (tag === "hr") {
        blocks.push({
          type: "divider",
          data: {},
        });
        continue;
      }

      if (tag === "table" && child.getAttribute("data-block-type") === "grid") {
        const cells = [...child.querySelectorAll(":scope > tbody > tr > td, :scope > tr > td")];
        blocks.push({
          type: "grid",
          data: {
            columns: cells.map((cell) => parseBlocksFromRoot(cell)),
          },
        });
        continue;
      }

      if (tag === "table") {
        const rows = [...child.querySelectorAll("tr")]
          .map((row) =>
            [...row.querySelectorAll("th, td")]
              .map((cell) => cell.textContent?.trim() ?? ""),
          )
          .filter((row) => row.length > 0);
        if (rows.length > 0) {
          blocks.push({
            type: "table",
            data: {
              rows,
              has_header: child.querySelector("thead") !== null,
            },
          });
        }
        continue;
      }

      if (tag === "figure") {
        const img = child.querySelector("img");
        if (img) {
          blocks.push({
            type: "image",
            data: {
              asset_id:
                img.getAttribute("data-asset-id") ||
                img.getAttribute("src")?.split("/").filter(Boolean).at(-1) ||
                "",
              alt: img.getAttribute("alt") ?? "",
              caption:
                child.querySelector("figcaption")?.textContent?.trim() ??
                "",
            },
          });
        }
        continue;
      }

      if (tag === "aside" && child.getAttribute("data-extension-block") === "callout") {
        blocks.push({
          type: "callout",
          data: {
            tone: child.getAttribute("data-tone") ?? "info",
            title: child.querySelector("strong")?.textContent?.trim() ?? "",
            body: child.querySelector("p")?.textContent?.trim() ?? child.textContent?.trim() ?? "",
          },
        });
        continue;
      }

      if (tag === "p") {
        const action = child.querySelector('a[data-extension-block="button"]');
        if (action) {
          blocks.push({
            type: "button",
            data: {
              label: action.textContent?.trim() ?? "",
              url: action.getAttribute("href") ?? "",
              variant: action.getAttribute("data-variant") ?? "primary",
            },
          });
          continue;
        }
      }

      const text = child.textContent?.trim() ?? "";
      if (text) {
        blocks.push({ type: "paragraph", data: { text } });
      }
    }

    return blocks;
  }

  function escapeHtml(value: string): string {
    return value
      .replaceAll("&", "&amp;")
      .replaceAll("<", "&lt;")
      .replaceAll(">", "&gt;")
      .replaceAll('"', "&quot;");
  }

  function generateSlug(source: string): string {
    return source
      .toLowerCase()
      .trim()
      .replace(/[^a-z0-9]+/g, "-")
      .replace(/^-|-$/g, "");
  }

  // Auto-fill slug fields when title changes
  $effect(() => {
    const titleField = fields.find((f) => f.name === "title" || f.name === "name");
    if (!titleField) return;
    const titleValue = String(formData[titleField.name] ?? "").trim();
    if (!titleValue) return;
    let nextData: Record<string, unknown> | null = null;
    for (const field of fields) {
      if (field.type !== "slug") continue;
      if (fieldAccessLevel(field) !== "write") continue;
      const currentSlug = formData[field.name];
      if (!currentSlug || currentSlug === "") {
        nextData = nextData ?? { ...formData };
        nextData[field.name] = generateSlug(titleValue);
      }
    }
    if (nextData) {
      formData = nextData;
    }
  });

  // Autosave: debounced draft save after 3 seconds of inactivity
  $effect(() => {
    if (isNew || !entry || saving || loading || !currentLease || staleConflict) return;
    const currentData = editorSnapshot(
      formData,
      status,
      commentMode,
      scheduledAt || null,
      currentLocale,
    );
    if (currentData === lastSavedData) return;

    clearTimeout(autosaveTimer);
    autosaveTimer = setTimeout(() => {
      autoSave(currentData);
    }, 3000);

    return () => clearTimeout(autosaveTimer);
  });

  async function autoSave(dataSnapshot: string) {
    if (!app.currentSpace || isNew || saving || autosaving || !entry || !currentLease) return;
    autosaving = true;
    try {
      await flushDocumentSessionMaterialization();
      const res = await contentApi.patch(
        app.currentSpace.slug,
        collectionName,
        entryId,
        {
          data: JSON.parse(dataSnapshot).data,
          status: JSON.parse(dataSnapshot).status,
          comment_mode: JSON.parse(dataSnapshot).comment_mode,
          scheduled_at: JSON.parse(dataSnapshot).scheduled_at,
          expected_version: entry.current_version,
        },
      );
      applySavedEntry(res.entry);
    } catch (err) {
      handleSaveError(err, "Autosave failed");
    } finally {
      autosaving = false;
    }
  }

  async function handleSave() {
    if (!app.currentSpace) return;
    if (!canEditCurrentEntry) {
      toast.error("Your role cannot save changes for this entry.");
      return;
    }
    saving = true;
    try {
      await flushDocumentSessionMaterialization();
      const payload = {
        data: writableEntryData(formData),
        status,
        comment_mode: commentMode,
        scheduled_at: serializedScheduledAt(),
      };
      if (isNew) {
        const res = await contentApi.create(
          app.currentSpace.slug,
          collectionName,
          payload,
        );
        toast.success("Entry created");
        navigate(`/content/${collectionName}/${res.entry.id}`);
      } else {
        const res = await contentApi.update(
          app.currentSpace.slug,
          collectionName,
          entryId,
          { ...payload, expected_version: entry?.current_version },
        );
        applySavedEntry(res.entry);
        toast.success("Entry saved");
      }
      lastSavedData = editorSnapshot(
        formData,
        status,
        commentMode,
        scheduledAt || null,
        currentLocale,
      );
    } catch (err) {
      handleSaveError(err);
    } finally {
      saving = false;
    }
  }

  async function handleDelete() {
    if (!app.currentSpace || !entry) return;
    if (!canDeleteCurrentEntry) {
      toast.error("Your role cannot delete this entry.");
      return;
    }
    deleting = true;
    try {
      await contentApi.delete(
        app.currentSpace.slug,
        collectionName,
        entry.id,
      );
      toast.success("Entry deleted");
      navigate(`/content/${collectionName}`);
    } catch {
      toast.error("Failed to delete");
    } finally {
      deleting = false;
    }
  }

  async function changeStatus(newStatus: string) {
    if (!app.currentSpace || isNew || !entry) return;
    if (!canEditCurrentEntry) {
      toast.error("Your role cannot update this entry.");
      return;
    }
    if ((newStatus === "published" || newStatus === "scheduled") && !reviewReadyForLive) {
      toast.error("This collection requires an approved review before content can go live.");
      return;
    }
    try {
      const res = await contentApi.patch(
        app.currentSpace.slug,
        collectionName,
        entryId,
        {
          status: newStatus,
          comment_mode: commentMode,
          scheduled_at: newStatus === "scheduled" ? serializedScheduledAt() : null,
          expected_version: entry.current_version,
        },
      );
      applySavedEntry(res.entry);
      toast.success(`Status changed to ${newStatus}`);
    } catch (err) {
      handleSaveError(err, "Failed to change status");
    }
  }

  async function handleDuplicate() {
    if (!app.currentSpace || !entry) return;
    if (!canCreateEntries) {
      toast.error("Your role cannot create entries in this collection.");
      return;
    }
    duplicating = true;
    try {
      const res = await contentApi.create(
        app.currentSpace.slug,
        collectionName,
        { data: writableEntryData(formData), status: "draft", comment_mode: commentMode, scheduled_at: null },
      );
      toast.success("Entry duplicated");
      navigate(`/content/${collectionName}/${res.entry.id}`);
    } catch {
      toast.error("Failed to duplicate entry");
    } finally {
      duplicating = false;
    }
  }

  async function createTranslation() {
    if (!app.currentSpace || !entry || !translateTargetLocale) return;
    creatingTranslation = true;
    try {
      const res = await contentApi.createTranslation(
        app.currentSpace.slug,
        collectionName,
        {
          source_entry_id: entry.id,
          locale: translateTargetLocale,
          status: "draft",
        },
      );
      toast.success(`Translation created for ${translateTargetLocale}`);
      showTranslateDialog = false;
      translateTargetLocale = "";
      // Navigate to the new translation entry
      navigate(`/content/${collectionName}/${res.entry.id}`);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to create translation");
    } finally {
      creatingTranslation = false;
    }
  }

  function promptCreateTranslation(locale: string) {
    translateTargetLocale = locale;
    showTranslateDialog = true;
  }

  function getLocaleLabel(code: string): string {
    return availableLocales.find((l) => l.code === code)?.label ?? code;
  }

  function localeDirection(code: string): "ltr" | "rtl" {
    return availableLocales.find((l) => l.code === code)?.direction ?? (RTL_LOCALES.has(code) ? "rtl" : "ltr");
  }

  function fieldInputDirection(field: CollectionField): "ltr" | "rtl" {
    if (field.localized && localizationActive) {
      return localeDirection(currentLocale || defaultLocale);
    }
    return "ltr";
  }

  function fieldScopeLabel(field: CollectionField): string {
    if (!collectionLocalized) return "Shared";
    return field.localized ? "Localized" : "Shared";
  }

  function fieldScopeVariant(field: CollectionField): "default" | "secondary" | "outline" {
    if (!collectionLocalized) return "outline";
    return field.localized ? "default" : "secondary";
  }

  function fieldDefinition(fieldName: string): CollectionField | null {
    return visibleFields.find((field) => field.name === fieldName) ?? null;
  }

  function documentFieldLocale(field: CollectionField): string {
    if (!field.localized) return "";
    return (currentLocale || entry?.locale || defaultLocale).trim();
  }

  function collaborationUserColor(seed: string): string {
    const palette = ["#2563eb", "#059669", "#dc2626", "#7c3aed", "#ea580c", "#0891b2", "#4f46e5", "#db2777"];
    let hash = 0;
    for (let index = 0; index < seed.length; index += 1) {
      hash = ((hash << 5) - hash + seed.charCodeAt(index)) | 0;
    }
    return palette[Math.abs(hash) % palette.length] ?? palette[0];
  }

  function documentFieldBootstrap(fieldName: string) {
    return entry?.document_collaboration?.document_fields?.find((item) => item.field_name === fieldName) ?? null;
  }

  function documentCollabFieldHealthTone(fieldName: string): "outline" | "secondary" | "default" {
    switch (documentFieldBootstrap(fieldName)?.health_status) {
      case "healthy":
        return "default";
      case "stale":
      case "degraded":
        return "secondary";
      default:
        return "outline";
    }
  }

  function documentCollabFieldHealthLabel(fieldName: string): string {
    switch (documentFieldBootstrap(fieldName)?.health_status) {
      case "healthy":
        return "Healthy";
      case "pending":
        return "Pending checkpoint";
      case "stale":
        return "Stale checkpoint";
      case "degraded":
        return "Degraded";
      case "disabled":
        return "Disabled";
      default:
        return "Idle";
    }
  }

  function documentFieldRecoveryAvailable(fieldName: string): boolean {
    return Boolean(documentFieldBootstrap(fieldName)?.recovery_available);
  }

  function documentFieldRecoveryRecommended(fieldName: string): boolean {
    return Boolean(documentFieldBootstrap(fieldName)?.recovery_recommended);
  }

  function documentFieldRecoveryMessage(fieldName: string): string {
    return documentFieldBootstrap(fieldName)?.recovery_message?.trim() ?? "";
  }

  async function inspectPersistedSharedDraft(field: CollectionField) {
    await loadDocumentSession(field);
    const pending = pendingDocumentSessionStateForField(field.name);
    const current = documentSessionStateForField(field.name);
    if (pending || current) {
      toast.success(`Loaded persisted shared draft state for ${field.label}.`);
      return;
    }
    toast.error(`No persisted shared draft state is available for ${field.label}.`);
  }

  function documentCollabSessionsForField(fieldName: string) {
    const field = fieldDefinition(fieldName);
    const locale = field ? documentFieldLocale(field) : "";
    return documentCollaborationSessions
      .filter((session) => session.field_name === fieldName && (session.locale ?? "") === (locale || ""))
      .sort((left, right) => new Date(right.last_seen).getTime() - new Date(left.last_seen).getTime());
  }

  function documentCollabSessionScopeLabel(session: (typeof documentCollaborationSessions)[number]): string {
    const labels: string[] = [];
    const field = fieldDefinition(session.field_name);
    labels.push(field?.label ?? session.field_name);
    if (session.locale?.trim()) {
      labels.push(getLocaleLabel(session.locale));
    } else if (session.shared) {
      labels.push("Shared");
    }
    return labels.join(" · ");
  }

  function documentCollabSessionActivityLabel(session: (typeof documentCollaborationSessions)[number]): string {
    switch ((session.activity_kind ?? "").trim()) {
      case "review_thread":
        return "Reviewing thread";
      case "review_field":
        return "Reviewing field";
      case "compare_field":
        return "Comparing";
      case "source_field":
        return "Editing source";
      default:
        return "Writing";
    }
  }

  function documentCollabFieldStateScopeLabel(state: (typeof documentCollaborationFieldStates)[number]): string {
    const field = fieldDefinition(state.field_name);
    const labels = [field?.label ?? state.field_name];
    if (state.locale?.trim()) {
      labels.push(getLocaleLabel(state.locale));
    } else if (state.shared) {
      labels.push("Shared");
    }
    return labels.join(" · ");
  }

  function documentCollabFieldStateLabel(state: (typeof documentCollaborationFieldStates)[number]): string {
    const actor = state.updated_by_name?.trim() || "another collaborator";
    return `Shared draft v${state.version} · ${actor}`;
  }

  function openDocumentCollabFieldState(fieldName: string) {
    focusComparedField(fieldName, "focus");
    rightRailOpen = true;
  }

  function documentSessionForField(field: CollectionField | null): string {
    if (!field || !entry?.id) return "";
    const bootstrap = documentFieldBootstrap(field.name);
    if (bootstrap) return bootstrap.session_key;
    const locale = documentFieldLocale(field);
    return `${entry.id}:${field.name}:${locale || "shared"}`;
  }

  function documentRuntimeSession(field: CollectionField): DocumentCollabSession | null {
    return documentCollabRuntimeSessions.get(field.name) ?? null;
  }

  function documentRuntimeStateForField(fieldName: string): DocumentCollabSessionSnapshot | null {
    return documentCollabRuntimeState[fieldName] ?? null;
  }

  function documentRuntimeUsesFallback(fieldName: string): boolean {
    const state = documentRuntimeStateForField(fieldName);
    if (!documentCollaboration?.crdt_enabled) return true;
    if (!state) return true;
    return state.status === "degraded";
  }

  function documentRuntimeRecoveredLocally(fieldName: string): boolean {
    return Boolean(documentRuntimeStateForField(fieldName)?.localRecoveryRestored);
  }

  function documentRuntimeStatusLabel(fieldName: string): string {
    const state = documentRuntimeStateForField(fieldName);
    switch (state?.status) {
      case "active":
        return state.localRecoveryRestored ? "CRDT live + local recovery" : "CRDT live";
      case "connecting":
        return "Connecting live draft";
      case "reconnecting":
        return "Reconnecting live draft";
      case "degraded":
        return state.online ? "Fallback draft mode" : "Offline recovery mode";
      case "disabled":
        return "Session expired";
      default:
        return "";
    }
  }

  function documentRuntimeStatusTone(fieldName: string): "outline" | "secondary" | "default" {
    const state = documentRuntimeStateForField(fieldName);
    switch (state?.status) {
      case "active":
        return "default";
      case "degraded":
      case "disabled":
        return "secondary";
      default:
        return "outline";
    }
  }

  function documentRuntimeStatusMessage(fieldName: string): string {
    const state = documentRuntimeStateForField(fieldName);
    if (!state) return "Live document runtime is preparing for this field.";
    if (state.reason?.trim()) return state.reason;
    switch (state.status) {
      case "active":
        return state.localRecoveryRestored
          ? "This field restored a local CRDT recovery snapshot and is now back on the live shared draft."
          : state.writable
          ? "This field is connected to the live CRDT draft. Changes sync immediately with collaborators."
          : "This field is connected to the live CRDT draft in read-only mode.";
      case "connecting":
        return "Connecting this field to the live CRDT draft.";
      case "reconnecting":
        return state.localRecoveryRestored
          ? "Reconnecting to the live CRDT draft with a locally recovered copy of the draft. Shared-draft fallback remains available while we recover."
          : "Reconnecting to the live CRDT draft. Shared-draft fallback remains available while we recover.";
      case "degraded":
        return state.online
          ? "Realtime CRDT sync is unavailable right now. This field is using the persisted shared-draft fallback."
          : "Browser is offline. This field is relying on local CRDT recovery until connectivity returns.";
      case "disabled":
        return "Your admin session expired for live collaboration. Reauthenticate to resume CRDT editing; persisted fallback state remains available for recovery.";
      default:
        return "Live document collaboration is currently unavailable.";
    }
  }

  function destroyDocumentRuntimeSession(fieldName: string) {
    const unsubscribe = documentCollabRuntimeUnsubs.get(fieldName);
    if (unsubscribe) {
      unsubscribe();
      documentCollabRuntimeUnsubs.delete(fieldName);
    }
    const session = documentCollabRuntimeSessions.get(fieldName);
    if (session) {
      session.destroy();
      documentCollabRuntimeSessions.delete(fieldName);
    }
    documentCollabRuntimeState = {
      ...documentCollabRuntimeState,
      [fieldName]: null,
    };
  }

  function destroyAllDocumentRuntimeSessions() {
    for (const fieldName of [...documentCollabRuntimeSessions.keys()]) {
      destroyDocumentRuntimeSession(fieldName);
    }
  }

  function touchDocumentPresenceField(fieldName: string) {
    if (!documentFields.some((field) => field.name === fieldName)) return;
    activeDocumentPresenceField = fieldName;
  }

  function documentFieldCollaborators(fieldName: string): PresenceUser[] {
    const field = fieldDefinition(fieldName);
    if (!field || !entry?.id) return [];
    const sessions = collaboration.sessionsForField(
      collectionName,
      entry.id,
      fieldName,
      documentFieldLocale(field) || undefined,
    );
    if (sessions.length > 0) {
      return sessions
        .flatMap((session) => session.users)
        .filter((user, index, items) => user.id !== auth.user?.id && items.findIndex((candidate) => candidate.id === user.id) === index)
        .sort((left, right) => new Date(right.last_seen).getTime() - new Date(left.last_seen).getTime());
    }
    return entryCollaborators.filter((user) =>
      user.field_name === fieldName && (user.locale?.trim() ?? "") === documentFieldLocale(field),
    );
  }

  function documentFieldIsActiveSession(fieldName: string): boolean {
    return activePresenceDocumentField?.name === fieldName;
  }

  function activeDocumentSessionCollaborators(): PresenceUser[] {
    if (!activePresenceDocumentField) return [];
    return documentFieldCollaborators(activePresenceDocumentField.name);
  }

  function selectedReviewFieldCollaborators(): PresenceUser[] {
    if (!selectedReviewField) return [];
    return documentFieldCollaborators(selectedReviewField);
  }

  function focusedReviewThreadCollaborators(): PresenceUser[] {
    if (!focusedReviewThreadId) return [];
    if (!entry?.id) return [];
    const threadSessions = collaboration.sessionsForThread(collectionName, entry.id, focusedReviewThreadId);
    if (threadSessions.length > 0) {
      return threadSessions
        .flatMap((session) => session.users)
        .filter((user, index, items) => user.id !== auth.user?.id && items.findIndex((candidate) => candidate.id === user.id) === index)
        .sort((left, right) => new Date(right.last_seen).getTime() - new Date(left.last_seen).getTime());
    }
    const thread = reviewThreadById(focusedReviewThreadId);
    if (!thread?.field_name) return [];
    return documentFieldCollaborators(thread.field_name);
  }

  function compareFieldCollaborators(): PresenceUser[] {
    if (!compareFocusedField) return [];
    return documentFieldCollaborators(compareFocusedField);
  }

  function collaboratorInitials(user: PresenceUser): string {
    return user.name.split(" ").map((part) => part[0] ?? "").join("").slice(0, 2).toUpperCase();
  }

  function collaboratorScopeLabel(user: PresenceUser): string {
    const labels: string[] = [];
    if (user.field_name?.trim()) {
      labels.push(fieldDefinition(user.field_name)?.label ?? user.field_name);
    }
    if (user.locale?.trim()) {
      labels.push(getLocaleLabel(user.locale));
    } else if (user.document_session?.trim()) {
      labels.push("Shared");
    }
    return labels.join(" · ");
  }

  function collaboratorCountByActivity(users: PresenceUser[], activityKind: string): number {
    return users.filter((user) => (user.activity_kind ?? "").trim() === activityKind).length;
  }

  function documentFieldCoordinationHint(fieldName: string): string | null {
    const collaborators = documentFieldCollaborators(fieldName);
    const reviewing = collaboratorCountByActivity(collaborators, "review_thread") + collaboratorCountByActivity(collaborators, "review_field");
    const comparing = collaboratorCountByActivity(collaborators, "compare_field");
    const sourceEditing = collaboratorCountByActivity(collaborators, "source_field");
    if (reviewing > 0) {
      return reviewing === 1
        ? "Someone is actively reviewing this document field right now."
        : `${reviewing} collaborators are actively reviewing this document field right now.`;
    }
    if (comparing > 0) {
      return comparing === 1
        ? "Someone is comparing draft changes for this field right now."
        : `${comparing} collaborators are comparing draft changes for this field right now.`;
    }
    if (sourceEditing > 0) {
      return sourceEditing === 1
        ? "Someone is editing this field in source mode right now."
        : `${sourceEditing} collaborators are editing this field in source mode right now.`;
    }
    return null;
  }

  function activeDocumentSessionCoordinationHint(): string | null {
    const collaborators = activeDocumentSessionCollaborators();
    const reviewing = collaboratorCountByActivity(collaborators, "review_thread") + collaboratorCountByActivity(collaborators, "review_field");
    const comparing = collaboratorCountByActivity(collaborators, "compare_field");
    const sourceEditing = collaboratorCountByActivity(collaborators, "source_field");
    if (reviewing > 0) {
      return reviewing === 1
        ? "A collaborator is reviewing feedback in this same document session."
        : `${reviewing} collaborators are reviewing feedback in this same document session.`;
    }
    if (comparing > 0) {
      return comparing === 1
        ? "A collaborator is comparing changes on this document session."
        : `${comparing} collaborators are comparing changes on this document session.`;
    }
    if (sourceEditing > 0) {
      return sourceEditing === 1
        ? "A collaborator is editing this document in source mode."
        : `${sourceEditing} collaborators are editing this document in source mode.`;
    }
    return null;
  }

  function currentPresenceActivity() {
    const activeDocumentField = activePresenceDocumentField;
    if (reviewSurfaceOpen && focusedReviewThreadId && activeDocumentField) {
      return {
        workspace: "review",
        activityKind: "review_thread",
        threadId: focusedReviewThreadId,
        fieldLabel: activeDocumentField.label,
      };
    }
    if (reviewSurfaceOpen && compareFocusedField && activeDocumentField?.name === compareFocusedField) {
      return {
        workspace: "review",
        activityKind: "compare_field",
        threadId: "",
        fieldLabel: activeDocumentField.label,
      };
    }
    if (selectedReviewField && activeDocumentField?.name === selectedReviewField) {
      return {
        workspace: workspacePreset,
        activityKind: "review_field",
        threadId: "",
        fieldLabel: activeDocumentField.label,
      };
    }
    if (activeDocumentField) {
      return {
        workspace: workspacePreset,
        activityKind: documentEditingMode === "source" ? "source_field" : "write_field",
        threadId: "",
        fieldLabel: activeDocumentField.label,
      };
    }
    return {
      workspace: workspacePreset,
      activityKind: "entry",
      threadId: "",
      fieldLabel: "",
    };
  }

  function threadAppliesToCurrentLocale(thread: ReviewThread, field: CollectionField | null): boolean {
    if (!field?.localized) return true;
    const locale = thread.locale?.trim();
    if (!locale) return true;
    return locale === currentLocale;
  }

  function fieldReviewThreads(fieldName: string): ReviewThread[] {
    const field = fieldDefinition(fieldName);
    return (reviewThreadsByField.get(fieldName) ?? []).filter((thread) => threadAppliesToCurrentLocale(thread, field));
  }

  function reviewTargetFieldLabel(fieldName: string): string {
    return fieldDefinition(fieldName)?.label || fieldName;
  }

  function reviewTargetScopeLabel(target: NonNullable<EntryReviewState["open_thread_targets"]>[number]): string {
    if (target.field_name?.trim()) {
      return reviewTargetFieldLabel(target.field_name);
    }
    return "Entry feedback";
  }

  function reviewTargetMatchesCurrentLocale(target: NonNullable<EntryReviewState["open_thread_targets"]>[number]): boolean {
    const locale = target.locale?.trim();
    if (!locale) return true;
    return locale === currentLocale;
  }

  function reviewTargetLocaleLabel(target: NonNullable<EntryReviewState["open_thread_targets"]>[number]): string {
    const locale = target.locale?.trim();
    if (!locale) return "Shared";
    return getLocaleLabel(locale);
  }

  function reviewBlockerSummary(): string {
    const labels = openReviewTargets
      .slice(0, 2)
      .map((target) => reviewTargetScopeLabel(target));
    const remaining = openReviewTargets.length - labels.length;
    return remaining > 0 ? `${labels.join(", ")} +${remaining} more` : labels.join(", ");
  }

  function primaryReviewBlocker() {
    return openReviewTargets.find((target) => reviewTargetMatchesCurrentLocale(target)) ?? openReviewTargets[0] ?? null;
  }

  function reviewTargetAnchorLabel(target: NonNullable<EntryReviewState["open_thread_targets"]>[number]): string | null {
    if (!target.anchored_count) return null;
    return target.anchored_count === 1 ? "1 anchored blocker" : `${target.anchored_count} anchored blockers`;
  }

  function reviewTargetSuggestionLabel(target: NonNullable<EntryReviewState["open_thread_targets"]>[number]): string | null {
    const labels: string[] = [];
    if (target.suggested_count) {
      labels.push(target.suggested_count === 1 ? "1 pending suggestion" : `${target.suggested_count} pending suggestions`);
    }
    if (target.applied_suggestion_count) {
      labels.push(target.applied_suggestion_count === 1 ? "1 applied suggestion" : `${target.applied_suggestion_count} applied suggestions`);
    }
    return labels.length > 0 ? labels.join(" · ") : null;
  }

  function reviewTargetAnchorQuote(target: NonNullable<EntryReviewState["open_thread_targets"]>[number]): string {
    return target.anchor_quote?.trim() ?? "";
  }

  function reviewTargetSummaryFromTargets(targets: ReviewThreadTargetSummary[] | undefined): string {
    const labels = (targets ?? [])
      .slice(0, 2)
      .map((target) => {
        const labels = [reviewTargetAnchorLabel(target), reviewTargetSuggestionLabel(target)].filter(Boolean);
        return labels.length > 0 ? `${reviewTargetScopeLabel(target)} · ${labels.join(" · ")}` : reviewTargetScopeLabel(target);
      });
    const remaining = Math.max((targets ?? []).length - labels.length, 0);
    return remaining > 0 ? `${labels.join(", ")} +${remaining} more` : labels.join(", ");
  }

  function focusReviewTarget(target: NonNullable<EntryReviewState["open_thread_targets"]>[number]) {
    const nextFilter = (target.suggested_count ?? 0) > 0
      ? "pending_suggestions"
      : (target.applied_suggestion_count ?? 0) > 0
        ? "applied_suggestions"
        : "comments";
    reviewThreadFilterHint = nextFilter;
    if (target.field_name?.trim()) {
      focusComparedField(target.field_name, "review");
      reviewThreadFilterHint = nextFilter;
      if (target.anchor_from && target.anchor_to) {
        if (documentEditingMode !== "visual") {
          setDocumentEditingMode("visual");
        }
        documentReviewFocus = {
          ...documentReviewFocus,
          [target.field_name]: {
            from: target.anchor_from,
            to: target.anchor_to,
            requestKey: `blocker:${target.field_name}:${target.anchor_from}:${target.anchor_to}:${target.locale ?? ""}`,
          },
        };
      }
      return;
    }
    selectedReviewField = "";
    reviewThreadFilterHint = nextFilter;
    rightRailOpen = true;
    if (workspacePreset === "fullscreen") {
      applyWorkspacePreset("collaborate");
    }
  }

  function fieldOpenThreadCount(fieldName: string): number {
    return fieldReviewThreads(fieldName).filter((thread) => thread.status === "open").length;
  }

  function fieldAnchoredOpenThreads(fieldName: string): ReviewThread[] {
    return fieldReviewThreads(fieldName)
      .filter((thread) => thread.status === "open" && Boolean(thread.anchor))
      .sort((left, right) => {
        const suggestionDiff = Number(Boolean(right.suggested_text?.trim())) - Number(Boolean(left.suggested_text?.trim()));
        if (suggestionDiff !== 0) return suggestionDiff;
        const appliedDiff = Number(Boolean(left.suggestion_applied_at)) - Number(Boolean(right.suggestion_applied_at));
        if (appliedDiff !== 0) return appliedDiff;
        return new Date(right.updated_at).getTime() - new Date(left.updated_at).getTime();
      });
  }

  function fieldAnchoredOpenThreadCount(fieldName: string): number {
    return fieldAnchoredOpenThreads(fieldName).length;
  }

  function fieldPendingSuggestionCount(fieldName: string): number {
    return fieldAnchoredOpenThreads(fieldName).filter((thread) => Boolean(thread.suggested_text?.trim()) && !thread.suggestion_applied_at).length;
  }

  function fieldAppliedSuggestionCount(fieldName: string): number {
    return fieldAnchoredOpenThreads(fieldName).filter((thread) => Boolean(thread.suggested_text?.trim()) && Boolean(thread.suggestion_applied_at)).length;
  }

  function fieldReviewAnchors(fieldName: string) {
    return fieldAnchoredOpenThreads(fieldName)
      .filter((thread) => thread.anchor)
      .map((thread) => ({
        id: thread.id,
        from: thread.anchor!.from,
        to: thread.anchor!.to,
        status: thread.status as "open" | "resolved",
        suggestionState: (thread.suggested_text?.trim()
          ? (thread.suggestion_applied_at ? "applied" : "pending")
          : undefined) as "pending" | "applied" | undefined,
        active: Boolean(
          documentReviewFocus[fieldName]
          && documentReviewFocus[fieldName]?.from === thread.anchor!.from
          && documentReviewFocus[fieldName]?.to === thread.anchor!.to,
        ),
        quote: thread.anchor?.quote,
      }));
  }

  function activeAnchoredReviewThread(fieldName: string): ReviewThread | null {
    const threads = fieldAnchoredOpenThreads(fieldName);
    if (threads.length === 0) return null;
    const focus = documentReviewFocus[fieldName];
    if (!focus) return threads[0];
    return threads.find((thread) =>
      thread.anchor
      && thread.anchor.from === focus.from
      && thread.anchor.to === focus.to,
    ) ?? threads[0];
  }

  function activeAnchoredReviewThreadIndex(fieldName: string): number {
    const activeThread = activeAnchoredReviewThread(fieldName);
    if (!activeThread) return -1;
    return fieldAnchoredOpenThreads(fieldName).findIndex((thread) => thread.id === activeThread.id);
  }

  function moveFieldReviewAnchor(fieldName: string, offset: -1 | 1) {
    const threads = fieldAnchoredOpenThreads(fieldName);
    if (threads.length === 0) return;
    const currentIndex = activeAnchoredReviewThreadIndex(fieldName);
    const nextIndex = currentIndex < 0
      ? 0
      : (currentIndex + offset + threads.length) % threads.length;
    focusReviewThread(threads[nextIndex]);
  }

  function fieldAnchoredThreadLabel(thread: ReviewThread): string {
    if (thread.suggested_text?.trim()) {
      return thread.suggestion_applied_at ? "Applied suggestion" : "Pending suggestion";
    }
    return "Comment";
  }

  function nextAnchoredReviewThread(fieldName: string): ReviewThread | null {
    return activeAnchoredReviewThread(fieldName);
  }

  function fieldResolvedThreadCount(fieldName: string): number {
    return fieldReviewThreads(fieldName).filter((thread) => thread.status === "resolved").length;
  }

  function generalOpenThreadCount(): number {
    return (reviewThreadsByField.get("") ?? []).filter((thread) => thread.status === "open" && !thread.locale?.trim()).length;
  }

  function openFieldReview(fieldName: string) {
    touchDocumentPresenceField(fieldName);
    selectedReviewField = fieldName;
    focusedReviewThreadId = "";
    reviewThreadFilterHint = "all";
    compareFocusedField = fieldName;
    rightRailOpen = true;
    if (workspacePreset === "fullscreen") {
      applyWorkspacePreset("collaborate");
    }
  }

  function highlightField(fieldName: string) {
    highlightedField = fieldName;
    if (fieldHighlightTimer) {
      clearTimeout(fieldHighlightTimer);
    }
    fieldHighlightTimer = setTimeout(() => {
      if (highlightedField === fieldName) {
        highlightedField = "";
      }
    }, 2200);
  }

  function focusComparedField(fieldName: string, mode: "focus" | "review" = "focus") {
    touchDocumentPresenceField(fieldName);
    compareFocusedField = fieldName;
    highlightField(fieldName);
    if (mode === "review") {
      openFieldReview(fieldName);
    }
    requestAnimationFrame(() => {
      document.getElementById(`field-section-${fieldName}`)?.scrollIntoView({
        behavior: "smooth",
        block: "center",
      });
    });
  }

  function clearFieldReviewFocus() {
    selectedReviewField = "";
    focusedReviewThreadId = "";
    reviewThreadFilterHint = "all";
  }

  $effect(() => {
    if (!selectedReviewField) return;
    if (!visibleFields.some((field) => field.name === selectedReviewField)) {
      selectedReviewField = "";
    }
  });

  $effect(() => {
    if (compareFocusedField && !visibleFields.some((field) => field.name === compareFocusedField)) {
      compareFocusedField = "";
    }
    if (highlightedField && !visibleFields.some((field) => field.name === highlightedField)) {
      highlightedField = "";
    }
  });

  function getTranslationStatus(locale: string): "translated" | "draft" | "missing" {
    const t = translations.find((t) => t.locale === locale);
    if (!t) return "missing";
    return t.status === "published" || t.status === "scheduled" ? "translated" : "draft";
  }

  async function loadSideBySideEntry(locale: string) {
    sideBySideLocale = locale;
  }

  async function handleSchedule() {
    if (!app.currentSpace || isNew || !scheduledAt || !entry) return;
    if (!canEditCurrentEntry) {
      toast.error("Your role cannot update this entry.");
      return;
    }
    if (!reviewReadyForLive) {
      toast.error("This collection requires an approved review before content can be scheduled.");
      return;
    }
    const normalizedScheduledAt = serializedScheduledAt();
    if (!normalizedScheduledAt) {
      toast.error("Choose a valid schedule time first");
      return;
    }
    try {
      const res = await contentApi.schedule(
        app.currentSpace.slug,
        collectionName,
        entryId,
        normalizedScheduledAt,
        entry.current_version,
      );
      applySavedEntry(res.entry);
      toast.success("Entry scheduled for publishing");
    } catch (err) {
      handleSaveError(err, "Failed to schedule entry");
    }
  }

  let liveState = $derived.by(() => {
    if (!entry) return status === "published" ? "Live" : "Draft only";
    if (entry.status === "published") return "Live";
    if (entry.status === "scheduled") return "Scheduled";
    if (entry.published_at) return "Changes not live";
    return "Draft only";
  });
  let hasLiveBaseline = $derived(Boolean(entry?.published_at || entry?.status === "published"));
</script>

<div class={`mx-auto flex w-full flex-col gap-6 px-4 pb-8 pt-4 ${shellContainerClass}`}>
  <!-- Editing conflict banner -->
  {#if leaseBlockedBy}
    <div class="flex items-center gap-3 rounded-lg border border-amber-300 bg-amber-50 px-4 py-3 dark:border-amber-700 dark:bg-amber-950/30">
      <Avatar.Root class="size-7">
        <Avatar.Fallback class="text-xs">{leaseBlockedBy.user_name.split(" ").map((n) => n[0]).join("")}</Avatar.Fallback>
      </Avatar.Root>
      <div class="flex-1">
        <p class="text-sm font-medium text-amber-800 dark:text-amber-300">
          {leaseBlockedBy.user_name} is currently editing this entry
        </p>
        <p class="text-xs text-amber-600 dark:text-amber-400">
          Started editing {new Date(leaseBlockedBy.acquired_at).toLocaleTimeString()}. Your changes may conflict.
        </p>
      </div>
      {#if canOverrideLocks}
        <Button
          variant="outline"
          size="sm"
          class="border-amber-400 text-amber-700 hover:bg-amber-100 dark:text-amber-300"
          onclick={() => (showTakeoverConfirm = true)}
        >
          <Lock class="mr-1.5 size-3" />
          Take over
        </Button>
      {:else}
        <div class="text-right">
          <p class="text-xs font-medium text-amber-800 dark:text-amber-300">Locked for active editing</p>
          <p class="text-[11px] text-amber-600 dark:text-amber-400">
            Ask a lock manager to override this session if needed.
          </p>
        </div>
      {/if}
    </div>
  {/if}

  {#if !leaseBlockedBy && softWarningBy}
    <div class="flex items-center gap-3 rounded-lg border border-sky-300 bg-sky-50 px-4 py-3 dark:border-sky-700 dark:bg-sky-950/30">
      <Avatar.Root class="size-7">
        <Avatar.Fallback class="text-xs">{softWarningBy.name.split(" ").map((n) => n[0]).join("")}</Avatar.Fallback>
      </Avatar.Root>
      <div class="flex-1">
        <p class="text-sm font-medium text-sky-800 dark:text-sky-300">
          {softWarningBy.name} is also editing this entry
        </p>
        <p class="text-xs text-sky-600 dark:text-sky-400">
          Soft warning mode allows concurrent editing. Save conflicts will still be blocked if the server version changes.
        </p>
      </div>
    </div>
  {/if}

  {#if staleConflict}
    <div class="flex items-center gap-3 rounded-lg border border-destructive/40 bg-destructive/5 px-4 py-3">
      <AlertCircle class="size-4 text-destructive" />
      <div class="flex-1">
        <p class="text-sm font-medium">This entry changed on the server</p>
        <p class="text-xs text-muted-foreground">
          A newer version is available. Reload this entry before saving again.
        </p>
      </div>
      <Button variant="outline" size="sm" onclick={reloadFromServer}>
        Reload
      </Button>
    </div>
  {/if}

  <div class="rounded-xl border bg-card/80 p-4 shadow-sm backdrop-blur-sm">
    <div class="flex flex-wrap items-start gap-4">
      <div class="flex min-w-0 flex-1 items-start gap-3">
        <Button
          variant="ghost"
          size="sm"
          class="mt-0.5"
          onclick={() => navigate(`/content/${collectionName}`)}
        >
          <ArrowLeft class="size-4" />
        </Button>
        <div class="min-w-0 flex-1">
          <div class="flex flex-wrap items-center gap-2">
            <Badge variant="outline">{collection?.label ?? collectionName}</Badge>
            {#if !isNew && entry}
              <Badge variant="secondary">v{entry.current_version}</Badge>
            {/if}
            <Badge variant="outline">{liveState}</Badge>
            {#if !isNew && reviewState}
              <Badge variant={reviewStateVariant}>{reviewStateLabel}</Badge>
            {/if}
          </div>
          <h1 class="mt-2 text-2xl font-semibold tracking-tight">
            {#if loading}
              Loading...
            {:else if isNew}
              New {collection?.label ?? collectionName} entry
            {:else if entryTitle()}
              {entryTitle()}
            {:else}
              Untitled entry
            {/if}
          </h1>
          <p class="mt-2 max-w-3xl text-sm text-muted-foreground">
            {editorSummary}
          </p>
        </div>
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <Button
          variant="outline"
          size="sm"
          onclick={() => (leftRailOpen = !leftRailOpen)}
        >
          {#if leftRailOpen}
            <PanelLeftClose class="mr-2 size-4" />
            Hide Left Rail
          {:else}
            <PanelLeft class="mr-2 size-4" />
            Show Left Rail
          {/if}
        </Button>
        <Button
          variant="outline"
          size="sm"
          onclick={() => (rightRailOpen = !rightRailOpen)}
        >
          {#if rightRailOpen}
            <PanelRightClose class="mr-2 size-4" />
            Hide Inspector
          {:else}
            <PanelRightClose class="mr-2 size-4 rotate-180" />
            Show Inspector
          {/if}
        </Button>
        <Button
          variant="outline"
          size="sm"
          onclick={() => applyWorkspacePreset(workspacePreset === "fullscreen" ? "write" : "fullscreen")}
        >
          {#if workspacePreset === "fullscreen"}
            <Minimize2 class="mr-2 size-4" />
            Exit Fullscreen
          {:else}
            <Maximize2 class="mr-2 size-4" />
            Fullscreen
          {/if}
        </Button>
      </div>
    </div>

    <div class="mt-4 flex flex-wrap items-center gap-2">
      {#each availableWorkspacePresets as preset}
        <Button
          variant={workspacePreset === preset.value ? "default" : "outline"}
          size="sm"
          onclick={() => applyWorkspacePreset(preset.value)}
        >
          {#if preset.value === "write"}
            <PencilLine class="mr-2 size-4" />
          {:else if preset.value === "collaborate"}
            <Users class="mr-2 size-4" />
          {:else if preset.value === "structured"}
            <Columns2 class="mr-2 size-4" />
          {:else if preset.value === "review"}
            <Copy class="mr-2 size-4" />
          {:else}
            <Maximize2 class="mr-2 size-4" />
          {/if}
          {preset.label}
        </Button>
      {/each}
      {#if canUseSourceMode}
        <Separator orientation="vertical" class="hidden h-8 md:block" />
        <Button
          variant={documentEditingMode === "visual" ? "default" : "outline"}
          size="sm"
          onclick={() => setDocumentEditingMode("visual")}
        >
          Visual
        </Button>
      <Button
        variant={documentEditingMode === "source" ? "default" : "outline"}
        size="sm"
        onclick={() => setDocumentEditingMode("source")}
      >
        Source
      </Button>
      {#if documentEditingMode === "source"}
        <div class="flex flex-wrap items-center gap-2 rounded-md border bg-muted/20 px-3 py-2 text-xs">
          <p class="font-medium text-foreground">Source workspace</p>
          {#if readySourceFields().length > 0}
            <Badge variant="outline">{readySourceFields().length} ready to commit</Badge>
          {/if}
          {#if invalidSourceFields().length > 0}
            <Badge variant="secondary">{invalidSourceFields().length} invalid</Badge>
          {/if}
          {#if driftedSourceFields().length > 0}
            <Badge variant="outline">{driftedSourceFields().length} drifted from live</Badge>
          {/if}
          <div class="flex flex-wrap items-center gap-2">
            <Button
              variant="outline"
              size="sm"
              onclick={commitReadySourceDrafts}
              disabled={readySourceFields().length === 0}
            >
              <Save class="mr-2 size-3.5" />
              Commit ready JSON
            </Button>
            <Button
              variant="outline"
              size="sm"
              onclick={resetAllSourceDraftsToLive}
              disabled={readySourceFields().length === 0 && invalidSourceFields().length === 0 && driftedSourceFields().length === 0}
            >
              <X class="mr-2 size-3.5" />
              Reset to live draft
            </Button>
          </div>
        </div>
      {/if}
    {/if}
      {#if previewEnabled}
        <Separator orientation="vertical" class="hidden h-8 md:block" />
        <Button
          variant={previewOpen ? "default" : "outline"}
          size="sm"
          onclick={() => (previewOpen = !previewOpen)}
        >
          <Eye class="mr-2 size-4" />
          {previewOpen ? `Hide ${previewModeLabel}` : `Show ${previewModeLabel}`}
        </Button>
      {/if}
      {#if reviewLeftVersion && reviewRightVersion}
        <Separator orientation="vertical" class="hidden h-8 md:block" />
        <Button
          variant="outline"
          size="sm"
          onclick={() => (reviewSurfaceOpen = !reviewSurfaceOpen)}
        >
          <Columns2 class="mr-2 size-4" />
          {reviewSurfaceOpen ? "Hide Review" : "Show Review"}
        </Button>
      {/if}
      {#if hasLiveBaseline && !isNew}
        <Button
          variant="outline"
          size="sm"
          onclick={() => void openDraftToLiveCompare()}
          disabled={liveCompareLoading}
        >
          {#if liveCompareLoading}
            <Loader2 class="mr-2 size-4 animate-spin" />
          {:else}
            <Copy class="mr-2 size-4" />
          {/if}
          Compare Draft to Live
        </Button>
      {/if}
    </div>

    {#if documentEditingMode === "source" && (readySourceFields().length > 0 || invalidSourceFields().length > 0 || driftedSourceFields().length > 0)}
      <div class="mt-4 rounded-md border bg-muted/20 px-4 py-3">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div>
            <div class="flex flex-wrap items-center gap-2">
              <p class="text-sm font-medium text-foreground">Source recovery</p>
              {#if readySourceFields().length > 0}
                <Badge variant="outline">{readySourceFields().length} ready</Badge>
              {/if}
              {#if invalidSourceFields().length > 0}
                <Badge variant="secondary">{invalidSourceFields().length} invalid</Badge>
              {/if}
              {#if driftedSourceFields().length > 0}
                <Badge variant="outline">{driftedSourceFields().length} drifted</Badge>
              {/if}
            </div>
            <p class="mt-1 text-xs leading-5 text-muted-foreground">
              Local source buffers stay separate from the live CRDT draft until you commit them. Review and compare continue to follow the live draft.
            </p>
          </div>
          <div class="flex flex-wrap items-center gap-2">
            <Button
              variant="outline"
              size="sm"
              onclick={commitReadySourceDrafts}
              disabled={readySourceFields().length === 0}
            >
              <Save class="mr-2 size-3.5" />
              Commit ready JSON
            </Button>
            <Button
              variant="outline"
              size="sm"
              onclick={resetAllSourceDraftsToLive}
              disabled={readySourceFields().length === 0 && invalidSourceFields().length === 0 && driftedSourceFields().length === 0}
            >
              <X class="mr-2 size-3.5" />
              Reset to live draft
            </Button>
          </div>
        </div>
      </div>
    {/if}

    <div class="mt-4 flex flex-wrap items-center gap-2">
      {#if currentLease}
        <Badge variant="outline" class="gap-1.5 border-emerald-300 bg-emerald-50 text-emerald-700 dark:bg-emerald-950/30 dark:text-emerald-400">
          <Lock class="size-3" />
          You are editing
        </Badge>
      {/if}
      {#if leaseBlockedBy}
        <Badge variant="outline" class="gap-1.5 border-amber-300 bg-amber-50 text-amber-700 dark:bg-amber-950/30 dark:text-amber-400">
          <Lock class="size-3" />
          {leaseBlockedBy.user_name} is editing
        </Badge>
      {/if}
      {#if !leaseBlockedBy && softWarningBy}
        <Badge variant="outline" class="gap-1.5 border-sky-300 bg-sky-50 text-sky-700 dark:bg-sky-950/30 dark:text-sky-400">
          <Users class="size-3" />
          {softWarningBy.name} is also editing
        </Badge>
      {/if}
      {#if autosaving}
        <span class="flex items-center gap-1.5 text-xs text-muted-foreground">
          <Loader2 class="size-3 animate-spin" />
          Saving...
        </span>
      {:else if !isNew && lastSavedData && lastSavedData !== editorSnapshot(formData, status, commentMode, scheduledAt || null, currentLocale)}
        <span class="text-xs text-muted-foreground">Unsaved changes</span>
      {/if}
      {#if contributionEnabled && contributionStatus}
        <Badge variant={contributionStateVariant} class="gap-1.5">
          <Sparkles class="size-3" />
          {contributionStateLabel}
        </Badge>
      {/if}
      {#if !isNew}
        <DropdownMenu.Root>
          <DropdownMenu.Trigger>
            <Button variant="outline" size="sm">
              <MoreHorizontal class="size-4" />
            </Button>
          </DropdownMenu.Trigger>
          <DropdownMenu.Content align="end">
            <DropdownMenu.Item
              onclick={handleDuplicate}
              disabled={duplicating || !canCreateEntries}
            >
              <Copy class="size-4" />
              <span>{duplicating ? "Duplicating..." : "Duplicate"}</span>
            </DropdownMenu.Item>
            <DropdownMenu.Separator />
            <DropdownMenu.Item
              class="text-destructive"
              disabled={!canDeleteCurrentEntry}
              onclick={() => (showDeleteDialog = true)}
            >
              <Trash2 class="size-4" />
              <span>Delete entry</span>
            </DropdownMenu.Item>
          </DropdownMenu.Content>
        </DropdownMenu.Root>
      {/if}
      <Button onclick={handleSave} disabled={!canEditCurrentEntry || saving || !!leaseBlockedBy || !!staleConflict}>
        {#if saving}
          <Loader2 class="mr-2 size-4 animate-spin" />
          Saving...
        {:else}
          <Save class="mr-2 size-4" />
          {isNew ? (canCreateEntries ? "Create" : "Submit contribution") : contributionEnabled && !canManageContributions ? "Save contribution" : "Save"}
        {/if}
      </Button>
    </div>

    {#if reviewState?.status === "changes_requested" || openReviewTargets.length > 0 || hasLiveBaseline}
      <div class="mt-4 rounded-lg border bg-muted/20 p-4">
        <div class="flex flex-col gap-4 xl:flex-row xl:items-center xl:justify-between">
          <div class="min-w-0">
            <div class="flex flex-wrap items-center gap-2">
              <Badge variant="secondary">Review recovery</Badge>
              {#if reviewState?.status === "changes_requested"}
                <Badge variant="outline">Changes requested</Badge>
              {/if}
              {#if openReviewTargets.length > 0}
                <Badge variant="outline">
                  {openReviewThreadCount} blocker{openReviewThreadCount === 1 ? "" : "s"}
                </Badge>
              {/if}
              {#if suggestionBlockerCount > 0}
                <Badge variant="outline">
                  {suggestionBlockerCount} suggestion{suggestionBlockerCount === 1 ? "" : "s"}
                </Badge>
              {/if}
              {#if appliedSuggestionBlockerCount > 0}
                <Badge variant="outline">
                  {appliedSuggestionBlockerCount} applied suggestion{appliedSuggestionBlockerCount === 1 ? "" : "s"}
                </Badge>
              {/if}
            </div>
            <p class="mt-2 text-sm font-medium">
              Work through feedback without leaving the main editor shell.
            </p>
            <p class="mt-1 text-sm leading-6 text-muted-foreground">
              {reviewRecoverySummaryLabel()}
            </p>
            {#if reviewState?.status === "changes_requested" && latestChangesRequestedDecision?.note}
              <p class="mt-2 line-clamp-2 text-sm text-muted-foreground">
                <span class="font-medium text-foreground">Latest requested changes:</span>
                <span class="ml-1">{latestChangesRequestedDecision.note}</span>
              </p>
            {/if}
          </div>
          <div class="flex flex-wrap gap-2">
            {#if primaryReviewBlocker()}
              <Button
                variant="outline"
                size="sm"
                onclick={() => focusReviewTarget(primaryReviewBlocker()!)}
              >
                <AlertCircle class="mr-2 size-3.5" />
                Open next blocker
              </Button>
            {:else if openReviewThreadCount > 0}
              <Button
                variant="outline"
                size="sm"
                onclick={() => focusReviewTarget({ count: openReviewThreadCount })}
              >
                <AlertCircle class="mr-2 size-3.5" />
                Open review blockers
              </Button>
            {/if}
            {#if nextApplicableSuggestionThread}
              {#if canResolveReviewThreads}
                <Button
                  variant="outline"
                  size="sm"
                  onclick={() => applyAndResolveReviewSuggestion(nextApplicableSuggestionThread)}
                >
                  <Check class="mr-2 size-3.5" />
                  Apply + resolve
                </Button>
              {/if}
              <Button
                variant="outline"
                size="sm"
                onclick={applyNextReviewSuggestion}
              >
                <Sparkles class="mr-2 size-3.5" />
                Apply next suggestion
              </Button>
            {/if}
            {#if hasLiveBaseline}
              {#if primaryReviewBlocker()?.field_name}
                <Button
                  variant="outline"
                  size="sm"
                  onclick={() => void openDraftToLiveCompare(primaryReviewBlocker()!.field_name!)}
                  disabled={liveCompareLoading}
                >
                  {#if liveCompareLoading}
                    <Loader2 class="mr-2 size-3.5 animate-spin" />
                  {:else}
                    <Columns2 class="mr-2 size-3.5" />
                  {/if}
                  Compare blocker to live
                </Button>
              {/if}
              <Button
                variant="outline"
                size="sm"
                onclick={() => void openDraftToLiveCompare()}
                disabled={liveCompareLoading}
              >
                {#if liveCompareLoading}
                  <Loader2 class="mr-2 size-3.5 animate-spin" />
                {:else}
                  <Copy class="mr-2 size-3.5" />
                {/if}
                Compare draft to live
              </Button>
            {/if}
            {#if canReviewEntries && reviewState?.status === "changes_requested" && openReviewThreadCount === 0}
              <Button
                size="sm"
                onclick={() => openReviewDecisionDialog("in_review")}
                disabled={reviewStateMutating || (reviewAssignmentRequired && ((reviewState?.assignees?.length ?? 0) === 0 || approvalCapableReviewerCount < requiredApprovalCount))}
              >
                <Check class="mr-2 size-3.5" />
                Request review again
              </Button>
            {/if}
          </div>
        </div>
      </div>
    {/if}
  </div>

  <!-- Locale switcher tab bar -->
  {#if !loading && !isNew && localizationActive}
    <div class="flex items-center gap-2 overflow-x-auto rounded-lg border bg-muted/30 p-1">
      <Globe class="ml-2 size-4 shrink-0 text-muted-foreground" />
      {#each availableLocales as locale}
        {#if locale.code === currentLocale}
          <div class="flex items-center gap-1.5 rounded-md bg-background px-3 py-1.5 text-sm font-medium shadow-sm">
            <span>{locale.label}</span>
            <code class="text-[10px] text-muted-foreground">{locale.code}</code>
            {#if locale.code === defaultLocale}
              <Badge variant="default" class="ml-1 text-[9px]">Default</Badge>
            {/if}
            {#if RTL_LOCALES.has(locale.code)}
              <Badge variant="outline" class="text-[9px]">RTL</Badge>
            {/if}
          </div>
        {:else}
          {@const tStatus = getTranslationStatus(locale.code)}
          {@const translation = translations.find((t) => t.locale === locale.code)}
          <button
            class="flex items-center gap-1.5 rounded-md px-3 py-1.5 text-sm text-muted-foreground transition-colors hover:bg-background hover:text-foreground"
            onclick={() => {
              if (translation) {
                navigate(`/content/${collectionName}/${translation.entry_id}`);
              } else {
                translateTargetLocale = locale.code;
                showTranslateDialog = true;
              }
            }}
          >
            <span>{locale.label}</span>
            <code class="text-[10px]">{locale.code}</code>
            {#if tStatus === "translated"}
              <Check class="size-3 text-green-500" />
            {:else if tStatus === "draft"}
              <Badge variant="secondary" class="text-[9px]">draft</Badge>
            {:else}
              <AlertCircle class="size-3 text-orange-400" />
            {/if}
          </button>
        {/if}
      {/each}
      <div class="ml-auto flex shrink-0 items-center gap-1">
        {#if compareableTranslations.length > 0}
          <Button
            variant="ghost"
            size="sm"
            class="h-7 text-xs"
            onclick={() => {
              const translated = compareableTranslations;
              if (translated.length > 0) {
                showSideBySide = true;
                sideBySideLocale = baseLocaleTranslation?.locale && baseLocaleTranslation.locale !== currentLocale
                  ? baseLocaleTranslation.locale
                  : translated[0].locale;
              }
            }}
          >
            <Columns2 class="mr-1 size-3" />
            Compare
          </Button>
        {/if}
        {#if missingLocales.length > 0}
          <Button
            variant="ghost"
            size="sm"
            class="h-7 text-xs"
            onclick={() => (showTranslateDialog = true)}
          >
            <Plus class="mr-1 size-3" />
            Translate
          </Button>
        {/if}
      </div>
    </div>
  {/if}

  {#if loading}
    <div class="flex items-center justify-center py-16">
      <Loader2 class="size-6 animate-spin text-muted-foreground" />
    </div>
  {:else}
    {#if reviewSurfaceOpen}
      <Card.Root>
        <Card.Header>
          <div class="flex flex-wrap items-center justify-between gap-3">
            <div>
              <Card.Title>Review Surface</Card.Title>
              <Card.Description>
                {reviewCompareMode === "draft_live"
                  ? "Compare the live baseline against the current shared draft. The draft side stays in sync while you keep editing."
                  : reviewCompareMode === "translation"
                    ? "Compare the current shared draft against another locale without leaving the editor."
                    : "Compare saved versions inside the editor workspace."}
              </Card.Description>
              {#if emphasizedCompareFields.length > 0}
                <div class="mt-2 flex flex-wrap items-center gap-2">
                  <Badge variant="secondary">
                    {emphasizedCompareFields.length} blocking field{emphasizedCompareFields.length === 1 ? "" : "s"}
                  </Badge>
                  {#if compareFocusedField && emphasizedCompareFields.includes(compareFocusedField)}
                    <Badge variant="outline">Focused blocker</Badge>
                  {/if}
                  {#if focusedReviewThreadId}
                    <Badge variant="outline">Focused thread</Badge>
                  {/if}
                  {#if reviewCompareMode === "draft_live" || reviewCompareMode === "translation"}
                    <Badge variant="outline">Live draft sync</Badge>
                  {/if}
                </div>
              {/if}
            </div>
            <div class="flex flex-wrap items-center gap-2">
              {#if emphasizedCompareFields.length > 0}
                <Button
                  variant="outline"
                  size="sm"
                  onclick={() => focusFirstCompareBlocker("focus")}
                >
                  <AlertCircle class="mr-2 size-3.5" />
                  Focus first blocker
                </Button>
                <Button
                  variant="outline"
                  size="sm"
                  onclick={openFocusedCompareReview}
                >
                  <Copy class="mr-2 size-3.5" />
                  Open blocker review
                </Button>
              {/if}
              {#if focusedReviewThreadId}
                <Button
                  variant="outline"
                  size="sm"
                  onclick={openFocusedReviewThread}
                >
                  <MessageSquareText class="mr-2 size-3.5" />
                  Open focused thread
                </Button>
              {/if}
              <Button
                variant={reviewLayout === "side-by-side" ? "default" : "outline"}
                size="sm"
                onclick={() => (reviewLayout = "side-by-side")}
              >
                Side by Side
              </Button>
              <Button
                variant={reviewLayout === "stacked" ? "default" : "outline"}
                size="sm"
                onclick={() => (reviewLayout = "stacked")}
              >
                Stacked
              </Button>
            </div>
          </div>
        </Card.Header>
        <Card.Content>
          {#if reviewLoading || !reviewLeftVersion || !reviewRightVersion}
            <div class="flex items-center justify-center py-12">
              <Loader2 class="size-5 animate-spin text-muted-foreground" />
            </div>
          {:else}
            <EntryCompareSurface
              fields={reviewFields.length > 0 ? reviewFields : visibleFields}
              leftVersion={reviewLeftVersion}
              rightVersion={reviewRightVersion}
              layout={reviewLayout}
              leftLabel={reviewLeftLabel}
              rightLabel={reviewRightLabel}
              selectedFieldName={compareFocusedField}
              focusedThreadId={focusedReviewThreadId}
              selectedFieldCollaborators={compareFieldCollaborators()}
              focusedThreadCollaborators={focusedReviewThreadCollaborators()}
              reviewThreads={reviewThreads}
              emphasizedFieldNames={emphasizedCompareFields}
              emphasizedTargets={openReviewTargets}
              onselectfield={(fieldName) => (compareFocusedField = fieldName)}
              onopenfield={(fieldName) => focusComparedField(fieldName, "focus")}
              onreviewfield={(fieldName) => focusComparedField(fieldName, "review")}
              onapplynextsuggestion={(fieldName) => applyNextSuggestionForField(fieldName)}
              onapplynextsuggestionandresolve={(fieldName) => applyNextSuggestionForField(fieldName, true)}
              onapplythreadsuggestion={(threadId) => applyReviewSuggestionById(threadId)}
              onapplythreadsuggestionandresolve={(threadId) => applyReviewSuggestionById(threadId, true)}
              onopenthread={(threadId) => {
                focusedReviewThreadId = threadId;
                openFocusedReviewThread();
              }}
            />
          {/if}
        </Card.Content>
      </Card.Root>
    {/if}

    <div class={`grid items-start gap-6 ${editorGridClass}`}>
      {#if leftRailOpen && workspacePreset !== "fullscreen"}
        <div class="flex min-h-0 flex-col gap-4">
          <Card.Root>
            <Card.Header>
              <Card.Title class="text-sm">Workspace</Card.Title>
              <Card.Description>
                {availableWorkspacePresets.find((preset) => preset.value === workspacePreset)?.description}
              </Card.Description>
            </Card.Header>
            <Card.Content class="flex flex-col gap-3">
              <div class="rounded-lg border bg-muted/30 p-3">
                <p class="text-xs font-medium text-muted-foreground">Document summary</p>
                <p class="mt-2 text-sm leading-6">{editorSummary}</p>
              </div>
              <div class="rounded-lg border bg-muted/20 p-3">
                <p class="text-xs font-medium text-muted-foreground">Current locale</p>
                <p class="mt-2 text-sm font-medium">{getLocaleLabel(currentLocale || defaultLocale)}</p>
                {#if collectionLocalized}
                  <p class="mt-1 text-xs text-muted-foreground">
                    {localizationActive ? "Localized fields follow the active locale." : "Localization is configured but not fully active for editing."}
                  </p>
                {/if}
              </div>
            </Card.Content>
          </Card.Root>

          {#if editorOutline.length > 0}
            <Card.Root>
              <Card.Header>
                <Card.Title class="text-sm">Outline</Card.Title>
              </Card.Header>
              <Card.Content class="flex flex-col gap-2">
                {#each editorOutline as heading}
                  <button
                    class="rounded-md px-3 py-2 text-left text-sm transition-colors hover:bg-accent"
                    style={`padding-inline-start: ${Math.max(0.75, heading.level * 0.75)}rem;`}
                  >
                    {heading.text}
                  </button>
                {/each}
              </Card.Content>
            </Card.Root>
          {/if}

          {#if localizationActive}
            <Card.Root>
              <Card.Header>
                <Card.Title class="text-sm">Translations</Card.Title>
              </Card.Header>
              <Card.Content class="flex flex-col gap-2">
                {#each availableLocales as locale}
                  {@const translation = translations.find((item) => item.locale === locale.code)}
                  <button
                    class={`flex items-center justify-between rounded-md border px-3 py-2 text-left text-sm transition-colors hover:bg-accent ${locale.code === currentLocale ? "border-primary bg-primary/5" : ""}`}
                    onclick={() => {
                      if (locale.code === currentLocale) return;
                      if (translation) {
                        navigate(`/content/${collectionName}/${translation.entry_id}`);
                      } else {
                        translateTargetLocale = locale.code;
                        showTranslateDialog = true;
                      }
                    }}
                  >
                    <span>{locale.label}</span>
                    <span class="text-xs text-muted-foreground">
                      {locale.code === currentLocale ? "Current" : translation ? translation.status : "Missing"}
                    </span>
                  </button>
                {/each}
              </Card.Content>
            </Card.Root>
          {/if}
        </div>
      {/if}

      <!-- Main fields -->
      <div class={`min-w-0 ${canvasWidthClass}`}>
        <Card.Root>
          <Card.Content class="space-y-5 pt-6">
            {#if localizationActive}
              <div class="rounded-lg border bg-muted/20 p-3 text-xs text-muted-foreground">
                You are editing the <span class="font-medium text-foreground">{getLocaleLabel(currentLocale)}</span> translation.
                Localized fields can vary by language. Shared fields stay synchronized from the default locale.
              </div>
            {:else if collectionLocalized}
              <div class="rounded-lg border border-dashed p-3 text-xs text-muted-foreground">
                This collection preserves localization settings, but space-level localization is currently inactive. Entries are operating in single-language mode until localization is re-enabled.
              </div>
            {/if}
            {#each visibleFields as field}
              {@const readOnly = fieldReadOnly(field)}
              <div
                id={`field-section-${field.name}`}
                class={`scroll-mt-28 space-y-2 rounded-xl border border-transparent p-3 transition-colors ${compareFocusedField === field.name || highlightedField === field.name ? "border-primary/50 bg-primary/5 ring-1 ring-primary/20" : ""}`}
              >
                <div class="flex flex-wrap items-start justify-between gap-3">
                  <label for="field-{field.name}" class="text-sm font-medium">
                    <span class="mr-2">{field.label || field.name}</span>
                    {#if field.required}
                      <span class="text-destructive">*</span>
                    {/if}
                    <Badge variant={fieldScopeVariant(field)} class="ml-2 text-[10px]">
                      {fieldScopeLabel(field)}
                    </Badge>
                    {#if fieldAccessLabel(field)}
                      <Badge variant={fieldAccessVariant(field)} class="ml-2 text-[10px]">
                        {fieldAccessLabel(field)}
                      </Badge>
                    {/if}
                    {#if compareFocusedField === field.name}
                      <Badge variant="default" class="ml-2 text-[10px]">
                        In review diff
                      </Badge>
                    {/if}
                  </label>
                  <div class="flex flex-wrap items-center gap-2">
                    {#if fieldOpenThreadCount(field.name) > 0}
                      <Badge variant="secondary" class="text-[10px]">
                        {fieldOpenThreadCount(field.name)} open
                      </Badge>
                    {/if}
                    {#if fieldResolvedThreadCount(field.name) > 0}
                      <Badge variant="outline" class="text-[10px]">
                        {fieldResolvedThreadCount(field.name)} resolved
                      </Badge>
                    {/if}
                    {#if (canReviewEntries || canApproveEntries) && !isNew}
                      <Button
                        variant={selectedReviewField === field.name ? "default" : "outline"}
                        size="sm"
                        class="h-7 px-2 text-[11px]"
                        onclick={() => openFieldReview(field.name)}
                      >
                        <Copy class="mr-1 size-3" />
                        Review
                      </Button>
                    {/if}
                  </div>
                </div>
                {#if localizationActive && field.localized}
                  <p class="text-xs text-muted-foreground">
                    Changes to this field apply only to the {getLocaleLabel(currentLocale)} translation.
                  </p>
                {:else if localizationActive}
                  <p class="text-xs text-muted-foreground">
                    This field is shared across translations and follows the default locale.
                  </p>
                {/if}
                {#if fieldReadOnly(field)}
                  <p class="text-xs text-muted-foreground">
                    Your role can review this field but cannot edit it.
                  </p>
                {/if}

                {#if field.type === "text" || field.type === "email" || field.type === "url" || field.type === "slug"}
                  <Input
                    id="field-{field.name}"
                    type={field.type === "email"
                      ? "email"
                      : field.type === "url"
                        ? "url"
                        : "text"}
                    value={String(formData[field.name] ?? "")}
                    oninput={(e) =>
                      setField(field.name, e.currentTarget.value)}
                    placeholder={field.label}
                    required={field.required}
                    disabled={readOnly}
                    dir={fieldInputDirection(field)}
                    class={fieldInputDirection(field) === "rtl" ? "text-right" : ""}
                  />
                  {#if field.type === "slug"}
                    <p class="text-xs text-muted-foreground">
                      Auto-generated from title. Edit to customize.
                    </p>
                  {/if}
                {:else if isDocumentField(field)}
                  <div dir={fieldInputDirection(field)}>
                    {#if canUseSourceMode && documentEditingMode === "source"}
                      <div class="space-y-3">
                        <div class="rounded-md border bg-muted/20 px-3 py-3 text-xs">
                          <div class="flex flex-wrap items-start justify-between gap-3">
                            <div class="space-y-2">
                              <div class="flex flex-wrap items-center gap-2">
                                <p class="font-medium text-foreground">Source draft workspace</p>
                                {#if sourceDraftReadyToCommit(field)}
                                  <Badge variant="outline">Ready to commit</Badge>
                                {:else if sourceErrors[field.name]}
                                  <Badge variant="secondary">Invalid JSON</Badge>
                                {:else if sourceDraftNeedsRecovery(field)}
                                  <Badge variant="outline">Live draft moved</Badge>
                                {:else}
                                  <Badge variant="outline">In sync with live draft</Badge>
                                {/if}
                              </div>
                              <p class="leading-5 text-muted-foreground">
                                {#if readOnly}
                                  Inspect the canonical document JSON for this field.
                                {:else if sourceErrors[field.name]}
                                  Your JSON is local-only until it becomes valid. The live draft keeps syncing in the background.
                                {:else if sourceDraftNeedsRecovery(field)}
                                  The live draft changed while you were editing source locally. Review the newest draft, then commit or reset this buffer.
                                {:else if sourceDraftReadyToCommit(field)}
                                  This valid JSON is local-only until you commit it into the live draft.
                                {:else if documentRuntimeSession(field)}
                                  This source view stays attached to the live CRDT draft while you work.
                                {:else}
                                  This source view is currently using the persisted shared-draft fallback.
                                {/if}
                              </p>
                            </div>
                            <div class="flex flex-wrap items-center gap-2">
                              {#if !readOnly}
                                <Button
                                  variant="outline"
                                  size="sm"
                                  onclick={() => commitSourceDraft(field)}
                                  disabled={!sourceDraftReadyToCommit(field)}
                                >
                                  <Save class="mr-2 size-3.5" />
                                  Commit JSON
                                </Button>
                                <Button
                                  variant="outline"
                                  size="sm"
                                  onclick={() => resetSourceDraftToLive(field)}
                                  disabled={!sourceDraftDirty(field) && !sourceErrors[field.name] && !sourceDraftNeedsRecovery(field)}
                                >
                                  <X class="mr-2 size-3.5" />
                                  Reset to live
                                </Button>
                              {/if}
                              <Button
                                variant="outline"
                                size="sm"
                                onclick={() => openFieldReview(field.name)}
                              >
                                <MessageSquareText class="mr-2 size-3.5" />
                                Open review
                              </Button>
                              {#if hasLiveBaseline}
                                <Button
                                  variant="outline"
                                  size="sm"
                                  onclick={() => void openDraftToLiveCompare(field.name)}
                                  disabled={liveCompareLoading}
                                >
                                  <Copy class="mr-2 size-3.5" />
                                  Compare to live
                                </Button>
                              {/if}
                            </div>
                          </div>
                          <div class="mt-3 flex flex-wrap items-center gap-2">
                            {#if sourceDraftDirty(field)}
                              <Badge variant="outline">Local buffer diverged</Badge>
                            {/if}
                            {#if sourceDraftNeedsRecovery(field)}
                              <Badge variant="secondary">Refresh recommended</Badge>
                            {/if}
                            {#if documentRuntimeSession(field)}
                              <Badge variant={documentRuntimeStatusTone(field.name)}>
                                {documentRuntimeStatusLabel(field.name)}
                              </Badge>
                            {/if}
                            {#if documentRuntimeRecoveredLocally(field.name)}
                              <Badge variant="secondary">Local recovery restored</Badge>
                            {/if}
                            {#if fieldAnchoredOpenThreads(field.name).length > 0}
                              <Badge variant="outline">
                                {fieldAnchoredOpenThreads(field.name).length} anchored review thread{fieldAnchoredOpenThreads(field.name).length === 1 ? "" : "s"}
                              </Badge>
                            {/if}
                          </div>
                        </div>
                        {#if documentRuntimeSession(field)}
                          <div class={`rounded-md border px-3 py-3 text-xs ${documentRuntimeStateForField(field.name)?.status === "degraded" ? "border-amber-300/60 bg-amber-50 text-amber-950" : "bg-muted/20 text-muted-foreground"}`}>
                            <div class="flex flex-wrap items-center gap-2">
                              <p class="font-medium text-foreground">Live document runtime</p>
                              <Badge variant={documentRuntimeStatusTone(field.name)}>
                                {documentRuntimeStatusLabel(field.name)}
                              </Badge>
                              {#if documentCollaboration?.transport}
                                <Badge variant="outline">{documentCollaboration.transport}</Badge>
                              {/if}
                            </div>
                            <p class="mt-2 leading-5">{documentRuntimeStatusMessage(field.name)}</p>
                          </div>
                        {/if}
                        <textarea
                          id="field-{field.name}"
                          class={`min-h-[420px] w-full rounded-md border bg-background px-3 py-3 font-mono text-sm leading-6 shadow-sm focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring ${sourceErrors[field.name] ? "border-destructive focus-visible:ring-destructive" : "border-input"}`}
                          value={sourceDraftValue(field)}
                          oninput={(event) => updateSourceDraft(field, event.currentTarget.value)}
                          spellcheck="false"
                          dir="ltr"
                          disabled={readOnly}
                        ></textarea>
                        <div class="flex flex-wrap items-start justify-between gap-3 text-xs">
                          <p class="text-muted-foreground">
                            {#if readOnly}
                              Inspect the canonical document JSON for this field.
                            {:else if sourceErrors[field.name]}
                              Invalid JSON stays local until you fix it. It will not overwrite the live draft.
                            {:else if sourceDraftReadyToCommit(field)}
                              This JSON is valid and ready to commit into the live draft.
                            {:else if documentRuntimeSession(field)}
                              Edit canonical JSON locally, then commit it into the live CRDT draft when you’re ready.
                            {:else}
                              Edit canonical JSON locally, then commit it into the persisted shared-draft fallback when you’re ready.
                            {/if}
                          </p>
                          {#if sourceErrors[field.name]}
                            <p class="font-medium text-destructive">
                              {sourceErrors[field.name]}
                            </p>
                          {:else}
                            <p class="text-muted-foreground">
                              {readOnly ? "Read only" : sourceDraftDirty(field) ? "Local changes pending" : "Live draft in sync"}
                            </p>
                          {/if}
                        </div>
                        {#if documentRuntimeSession(field)}
                          <div class="hidden" aria-hidden="true">
                            <DocumentEditor
                              value={normalizeDocumentValue(formData[field.name])}
                              onchange={(value, origin) => {
                                touchDocumentPresenceField(field.name);
                                setDocumentField(field, value, { skipSharedDraftSave: origin === "remote" });
                                syncSourceDraft(field.name, value);
                              }}
                              onselectionchange={(selection) => {
                                touchDocumentPresenceField(field.name);
                                updateDocumentReviewSelection(field, selection);
                              }}
                              onapplyresult={(result) => handleSuggestionApplyResult(field.name, result)}
                              onreviewanchorclick={(threadId) => handleDocumentReviewAnchorClick(field.name, threadId)}
                              placeholder="Start writing, or type / for commands..."
                              customBlocks={extensionBlockTypes}
                              allowedBlocks={editorAllowedBlocks(field)}
                              focusSelection={documentReviewFocus[field.name] ?? null}
                              applySelectionReplacement={documentSuggestionApplications[field.name] ?? null}
                              reviewAnchors={fieldReviewAnchors(field.name)}
                              collaborationSession={documentRuntimeSession(field)}
                            />
                          </div>
                        {/if}
                      </div>
                    {:else if readOnly}
                      <div class="editor-document min-h-[320px] rounded-xl border bg-background px-6 py-6">
                        {@html documentFieldHtml(field)}
                      </div>
                    {:else}
                      {#if documentFieldCollaborators(field.name).length > 0 || documentFieldIsActiveSession(field.name)}
                        <div class="mb-3 rounded-md border bg-muted/20 px-3 py-3 text-xs text-muted-foreground">
                          <div class="flex flex-col gap-3 md:flex-row md:items-start md:justify-between">
                            <div>
                              <div class="flex flex-wrap items-center gap-2">
                                <p class="text-sm font-medium text-foreground">Live collaboration</p>
                                <Badge variant={documentFieldIsActiveSession(field.name) ? "default" : "outline"}>
                                  {documentFieldIsActiveSession(field.name) ? "Active session" : "Observed session"}
                                </Badge>
                                <Badge variant="outline">
                                  {documentFieldLocale(field) ? getLocaleLabel(documentFieldLocale(field)) : "Shared"}
                                </Badge>
                              </div>
                              <p class="mt-1 leading-5">
                                {#if documentFieldCollaborators(field.name).length === 0}
                                  You are the only active editor in this document session right now.
                                {:else}
                                  {documentFieldCollaborators(field.name)[0].name}
                                  {#if documentFieldCollaborators(field.name).length > 1}
                                    {" "}and {documentFieldCollaborators(field.name).length - 1} other collaborator{documentFieldCollaborators(field.name).length - 1 === 1 ? "" : "s"}
                                  {/if}
                                  {" "}are active in this document session.
                                {/if}
                              </p>
                              {#if documentFieldCoordinationHint(field.name)}
                                <p class="mt-2 text-[11px] text-foreground/80">{documentFieldCoordinationHint(field.name)}</p>
                              {/if}
                            </div>
                            <div class="flex flex-wrap items-center gap-2">
                              {#if documentSessionStateForField(field.name)}
                                <Badge variant="outline">
                                  Shared draft v{documentSessionStateForField(field.name)?.version}
                                </Badge>
                              {/if}
                              {#if documentSessionLoadingField(field.name)}
                                <Badge variant="outline">Loading shared draft</Badge>
                              {/if}
                              {#if documentSessionSyncing(field.name)}
                                <Badge variant="secondary">Syncing draft</Badge>
                              {/if}
                              {#if documentSessionHasUnsyncedLocalChanges(field.name)}
                                <Badge variant="outline">Local draft ahead</Badge>
                              {/if}
                              {#if pendingDocumentSessionStateForField(field.name)}
                                <Badge variant="secondary">Remote update waiting</Badge>
                              {/if}
                              {#if documentFieldIsActiveSession(field.name)}
                                <Badge variant="outline">Broadcasting</Badge>
                              {/if}
                              {#if documentRuntimeStatusLabel(field.name)}
                                <Badge variant={documentRuntimeStatusTone(field.name)}>
                                  {documentRuntimeStatusLabel(field.name)}
                                </Badge>
                              {/if}
                              <Badge variant="outline">
                                {documentFieldCollaborators(field.name).length + 1} in session
                              </Badge>
                              {#if collaboratorCountByActivity(documentFieldCollaborators(field.name), "review_thread") + collaboratorCountByActivity(documentFieldCollaborators(field.name), "review_field") > 0}
                                <Badge variant="secondary">
                                  {collaboratorCountByActivity(documentFieldCollaborators(field.name), "review_thread") + collaboratorCountByActivity(documentFieldCollaborators(field.name), "review_field")} reviewing
                                </Badge>
                              {/if}
                              {#if collaboratorCountByActivity(documentFieldCollaborators(field.name), "compare_field") > 0}
                                <Badge variant="outline">
                                  {collaboratorCountByActivity(documentFieldCollaborators(field.name), "compare_field")} comparing
                                </Badge>
                              {/if}
                              {#if collaboratorCountByActivity(documentFieldCollaborators(field.name), "source_field") > 0}
                                <Badge variant="outline">
                                  {collaboratorCountByActivity(documentFieldCollaborators(field.name), "source_field")} in source
                                </Badge>
                              {/if}
                            </div>
                          </div>
                          {#if documentFieldCollaborators(field.name).length > 0}
                            <div class="mt-3 flex flex-wrap items-center gap-2">
                              {#each documentFieldCollaborators(field.name).slice(0, 4) as collaborator}
                                <div class="flex items-center gap-2 rounded-full border bg-background px-2.5 py-1">
                                  <Avatar.Root class="size-5">
                                    <Avatar.Fallback class="text-[10px]">{collaboratorInitials(collaborator)}</Avatar.Fallback>
                                  </Avatar.Root>
                                  <span class="font-medium text-foreground">{collaborator.name}</span>
                                  {#if collaboratorScopeLabel(collaborator)}
                                    <span>{collaboratorScopeLabel(collaborator)}</span>
                                  {/if}
                                  <span>{collaboratorActivityLabel(collaborator)}</span>
                                </div>
                              {/each}
                              {#if documentFieldCollaborators(field.name).length > 4}
                                <Badge variant="outline">
                                  +{documentFieldCollaborators(field.name).length - 4} more
                                </Badge>
                              {/if}
                            </div>
                          {/if}
                          {#if documentSessionStateForField(field.name)}
                            <p class="mt-3 text-[11px] text-foreground/80">
                              {documentSessionUpdatedLabel(documentSessionStateForField(field.name))}
                            </p>
                            <div class="mt-2 flex flex-wrap items-center gap-2">
                              {#if documentCollaborationStateForField(field.name)?.diverged_from_entry}
                                <Badge variant="secondary" class="text-[10px]">Ahead of saved entry</Badge>
                              {/if}
                              {#if documentSessionHasUnsyncedLocalChanges(field.name)}
                                <Badge variant="outline" class="text-[10px]">Local draft differs</Badge>
                              {/if}
                              {#if documentFieldRecoveryAvailable(field.name)}
                                <Badge variant={documentFieldRecoveryRecommended(field.name) ? "secondary" : "outline"} class="text-[10px]">
                                  {documentFieldRecoveryRecommended(field.name) ? "Recovery recommended" : "Recovery available"}
                                </Badge>
                              {/if}
                              <Button
                                size="sm"
                                variant="ghost"
                                class="h-7 px-2 text-xs"
                                onclick={() => requestSharedDraftReset(field)}
                                disabled={!canEditCurrentEntry || documentSessionSyncing(field.name)}
                              >
                                Reset to saved entry
                              </Button>
                              {#if documentFieldRecoveryAvailable(field.name) && documentRuntimeUsesFallback(field.name)}
                                <Button
                                  size="sm"
                                  variant="ghost"
                                  class="h-7 px-2 text-xs"
                                  onclick={() => void inspectPersistedSharedDraft(field)}
                                  disabled={documentSessionLoadingField(field.name)}
                                >
                                  Inspect persisted draft
                                </Button>
                              {/if}
                            </div>
                          {/if}
                          {#if documentFieldRecoveryAvailable(field.name) && !pendingDocumentSessionStateForField(field.name)}
                            <div class="mt-3 rounded-md border border-dashed bg-background px-3 py-3">
                              <p class="font-medium text-foreground">
                                {documentFieldRecoveryRecommended(field.name) ? "Shared draft recovery is recommended for this field." : "Shared draft recovery is available for this field."}
                              </p>
                              <p class="mt-1 text-[11px] leading-5 text-muted-foreground">
                                {documentFieldRecoveryMessage(field.name)}
                              </p>
                              <div class="mt-3 flex flex-wrap items-center gap-2">
                                <Button
                                  size="sm"
                                  variant="outline"
                                  onclick={() => void inspectPersistedSharedDraft(field)}
                                  disabled={documentSessionLoadingField(field.name)}
                                >
                                  {#if documentSessionLoadingField(field.name)}
                                    <Loader2 class="mr-2 size-3.5 animate-spin" />
                                  {/if}
                                  Check persisted draft
                                </Button>
                                {#if hasLiveBaseline}
                                  <Button
                                    size="sm"
                                    variant="ghost"
                                    onclick={() => void openDraftToLiveCompare(field.name)}
                                    disabled={liveCompareLoading}
                                  >
                                    Compare to live
                                  </Button>
                                {/if}
                              </div>
                            </div>
                          {/if}
                          {#if pendingDocumentSessionStateForField(field.name) && documentRuntimeUsesFallback(field.name)}
                            <div class="mt-3 rounded-md border border-dashed bg-background px-3 py-3">
                              <p class="font-medium text-foreground">A newer shared draft is available for this field.</p>
                              <p class="mt-1 text-[11px] leading-5">
                                {documentSessionUpdatedLabel(pendingDocumentSessionStateForField(field.name))}
                              </p>
                              <div class="mt-3 flex flex-wrap items-center gap-2">
                                <Button size="sm" variant="outline" onclick={() => acceptRemoteDocumentSession(field)}>
                                  Load shared draft
                                </Button>
                                <Button size="sm" variant="ghost" onclick={() => dismissRemoteDocumentSession(field.name)}>
                                  Keep local draft
                                </Button>
                                <Button
                                  size="sm"
                                  variant="ghost"
                                  onclick={() => requestSharedDraftReset(field)}
                                  disabled={!canEditCurrentEntry || documentSessionSyncing(field.name)}
                                >
                                  Reset to saved entry
                                </Button>
                              </div>
                            </div>
                          {/if}
                          {#if documentSessionSyncError(field.name)}
                            <p class="mt-3 text-[11px] text-destructive">
                              {documentSessionSyncError(field.name)}
                            </p>
                          {/if}
                        </div>
                      {/if}
                      {#if fieldAnchoredOpenThreadCount(field.name) > 0}
                        <div class="mb-3 rounded-md border bg-muted/20 px-3 py-3 text-xs text-muted-foreground">
                          <div class="flex flex-wrap items-center justify-between gap-3">
                            <div class="flex flex-wrap items-center gap-2">
                              <Badge variant="secondary">
                                {fieldAnchoredOpenThreadCount(field.name)} anchored thread{fieldAnchoredOpenThreadCount(field.name) === 1 ? "" : "s"}
                              </Badge>
                              {#if fieldPendingSuggestionCount(field.name) > 0}
                                <Badge variant="outline">
                                  {fieldPendingSuggestionCount(field.name)} pending suggestion{fieldPendingSuggestionCount(field.name) === 1 ? "" : "s"}
                                </Badge>
                              {/if}
                              {#if fieldAppliedSuggestionCount(field.name) > 0}
                                <Badge variant="outline">
                                  {fieldAppliedSuggestionCount(field.name)} applied suggestion{fieldAppliedSuggestionCount(field.name) === 1 ? "" : "s"}
                                </Badge>
                              {/if}
                            </div>
                            {#if nextAnchoredReviewThread(field.name)}
                              <div class="flex flex-wrap items-center gap-2">
                                {#if fieldAnchoredOpenThreadCount(field.name) > 1}
                                  <Button
                                    size="sm"
                                    variant="outline"
                                    onclick={() => moveFieldReviewAnchor(field.name, -1)}
                                  >
                                    Prev anchor
                                  </Button>
                                  <Button
                                    size="sm"
                                    variant="outline"
                                    onclick={() => moveFieldReviewAnchor(field.name, 1)}
                                  >
                                    Next anchor
                                  </Button>
                                {/if}
                                <Button
                                  size="sm"
                                  variant="outline"
                                  onclick={() => focusReviewThread(nextAnchoredReviewThread(field.name)!)}
                                >
                                  Jump to active anchor
                                </Button>
                              </div>
                            {/if}
                          </div>
                          {#if nextAnchoredReviewThread(field.name)}
                            <div class="mt-3 flex flex-wrap items-center gap-2">
                              <Badge variant="outline">
                                Anchor {activeAnchoredReviewThreadIndex(field.name) + 1} of {fieldAnchoredOpenThreadCount(field.name)}
                              </Badge>
                              <Badge variant="outline">
                                {fieldAnchoredThreadLabel(nextAnchoredReviewThread(field.name)!)}
                              </Badge>
                              {#if nextAnchoredReviewThread(field.name)?.suggested_text?.trim() && !nextAnchoredReviewThread(field.name)?.suggestion_applied_at && canApplyReviewSuggestion(nextAnchoredReviewThread(field.name)!)}
                                <Button
                                  size="sm"
                                  variant="outline"
                                  onclick={() => applyReviewSuggestion(nextAnchoredReviewThread(field.name)!)}
                                >
                                  Apply next suggestion
                                </Button>
                              {/if}
                              {#if nextAnchoredReviewThread(field.name)?.suggested_text?.trim() && !nextAnchoredReviewThread(field.name)?.suggestion_applied_at && canResolveReviewThreads && canApplyReviewSuggestion(nextAnchoredReviewThread(field.name)!)}
                                <Button
                                  size="sm"
                                  variant="outline"
                                  onclick={() => applyAndResolveReviewSuggestion(nextAnchoredReviewThread(field.name)!)}
                                >
                                  Apply + resolve
                                </Button>
                              {/if}
                              <Button
                                size="sm"
                                variant="outline"
                                onclick={() => openFieldReview(field.name)}
                              >
                                Open field review
                              </Button>
                            </div>
                            {#if nextAnchoredReviewThread(field.name)?.anchor?.quote}
                              <p class="mt-3 line-clamp-2 whitespace-pre-wrap text-[11px] leading-5 text-foreground/80">
                                "{nextAnchoredReviewThread(field.name)?.anchor?.quote}"
                              </p>
                            {/if}
                            {#if nextAnchoredReviewThread(field.name)?.suggested_text?.trim()}
                              <div class="mt-3 rounded-md border border-dashed bg-background px-3 py-3 text-xs text-muted-foreground">
                                <div class="flex flex-wrap items-center gap-2">
                                  <p class="font-medium text-foreground">Suggested replacement</p>
                                  <Badge
                                    variant={nextAnchoredReviewThread(field.name)?.suggestion_applied_at ? "secondary" : "outline"}>
                                    {fieldAnchoredThreadLabel(nextAnchoredReviewThread(field.name)!)}
                                  </Badge>
                                </div>
                                <p class="mt-2 whitespace-pre-wrap text-sm text-foreground">
                                  {nextAnchoredReviewThread(field.name)?.suggested_text}
                                </p>
                                {#if nextAnchoredReviewThread(field.name)?.suggestion_applied_at}
                                  <p class="mt-2 text-[11px] text-muted-foreground">
                                    This suggestion is already applied in the current draft but still belongs to an open review thread.
                                  </p>
                                {/if}
                              </div>
                            {/if}
                          {/if}
                          {#if fieldAnchoredOpenThreads(field.name).length > 1}
                            <div class="mt-3 grid gap-2">
                              {#each fieldAnchoredOpenThreads(field.name).slice(0, 3) as thread}
                                <button
                                  type="button"
                                  class={`rounded-md border px-3 py-2 text-left transition-colors ${nextAnchoredReviewThread(field.name)?.id === thread.id ? "border-primary/40 bg-primary/5" : "bg-background hover:bg-muted/40"}`}
                                  onclick={() => focusReviewThread(thread)}
                                >
                                  <div class="flex flex-wrap items-center gap-2">
                                    <p class="font-medium text-foreground">{fieldAnchoredThreadLabel(thread)}</p>
                                    {#if thread.suggested_text?.trim() && thread.suggestion_applied_at}
                                      <Badge variant="outline">Applied</Badge>
                                    {/if}
                                  </div>
                                  {#if thread.anchor?.quote}
                                    <p class="mt-1 line-clamp-2 whitespace-pre-wrap text-[11px] leading-5 text-muted-foreground">
                                      "{thread.anchor.quote}"
                                    </p>
                                  {/if}
                                </button>
                              {/each}
                              {#if fieldAnchoredOpenThreads(field.name).length > 3}
                                <p class="text-[11px] text-muted-foreground">
                                  +{fieldAnchoredOpenThreads(field.name).length - 3} more anchored thread{fieldAnchoredOpenThreads(field.name).length - 3 === 1 ? "" : "s"} in field review
                                </p>
                              {/if}
                            </div>
                          {/if}
                        </div>
                      {/if}
                      {#if documentReviewSelections[field.name]?.anchor}
                        <div class="mb-3 flex items-center justify-between gap-3 rounded-md border bg-muted/20 px-3 py-2 text-xs text-muted-foreground">
                          <div>
                            <p class="font-medium text-foreground">Selected text ready for review</p>
                            <p class="line-clamp-2 whitespace-pre-wrap">"{documentReviewSelections[field.name]?.anchor.quote}"</p>
                          </div>
                          <Button
                            size="sm"
                            variant="outline"
                            onclick={() => openFieldReview(field.name)}
                          >
                            Review selection
                          </Button>
                        </div>
                      {/if}
                      <DocumentEditor
                        value={normalizeDocumentValue(formData[field.name])}
                        onchange={(value, origin) => {
                          touchDocumentPresenceField(field.name);
                          setDocumentField(field, value, { skipSharedDraftSave: origin === "remote" });
                          syncSourceDraft(field.name, value);
                        }}
                        onselectionchange={(selection) => {
                          touchDocumentPresenceField(field.name);
                          updateDocumentReviewSelection(field, selection);
                        }}
                        onapplyresult={(result) => handleSuggestionApplyResult(field.name, result)}
                        onreviewanchorclick={(threadId) => handleDocumentReviewAnchorClick(field.name, threadId)}
                        placeholder="Start writing, or type / for commands..."
                        customBlocks={extensionBlockTypes}
                        allowedBlocks={editorAllowedBlocks(field)}
                        focusSelection={documentReviewFocus[field.name] ?? null}
                        applySelectionReplacement={documentSuggestionApplications[field.name] ?? null}
                        reviewAnchors={fieldReviewAnchors(field.name)}
                        collaborationSession={documentRuntimeSession(field)}
                      />
                    {/if}
                  </div>
                {:else if field.type === "number"}
                  <Input
                    id="field-{field.name}"
                    type="number"
                    value={String(formData[field.name] ?? "")}
                    oninput={(e) =>
                      setField(
                        field.name,
                        e.currentTarget.value === ""
                          ? ""
                          : Number(e.currentTarget.value),
                      )}
                    placeholder={field.label}
                    required={field.required}
                    disabled={readOnly}
                    dir={fieldInputDirection(field)}
                    class={fieldInputDirection(field) === "rtl" ? "text-right" : ""}
                  />
                {:else if field.type === "boolean"}
                  <div class="flex items-center gap-3">
                    <Switch
                      checked={Boolean(formData[field.name])}
                      onCheckedChange={(v) => setField(field.name, v)}
                      disabled={readOnly}
                    />
                    <span class="text-sm text-muted-foreground">
                      {formData[field.name] ? "Yes" : "No"}
                    </span>
                  </div>
                {:else if field.type === "datetime"}
                  <Input
                    id="field-{field.name}"
                    type="datetime-local"
                    value={String(formData[field.name] ?? "")}
                    oninput={(e) =>
                      setField(field.name, e.currentTarget.value)}
                    required={field.required}
                    disabled={readOnly}
                    dir={fieldInputDirection(field)}
                    class={fieldInputDirection(field) === "rtl" ? "text-right" : ""}
                  />
                {:else if field.type === "select"}
                  <Select.Root
                    type="single"
                    value={String(formData[field.name] ?? "")}
                    onValueChange={(v) => setField(field.name, v)}
                  >
                    <Select.Trigger class="w-full" disabled={readOnly}>
                      {String(formData[field.name] || `Select ${field.label}`)}
                    </Select.Trigger>
                    <Select.Content>
                      {#if Array.isArray(field.options)}
                        {#each field.options as opt}
                          <Select.Item value={String(opt)}>
                            {String(opt)}
                          </Select.Item>
                        {/each}
                      {/if}
                    </Select.Content>
                  </Select.Root>
                {:else if field.type === "json"}
                  <textarea
                    id="field-{field.name}"
                    class="flex min-h-[120px] w-full rounded-md border border-input bg-transparent px-3 py-2 font-mono text-sm placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
                    dir={fieldInputDirection(field)}
                    value={fieldJsonValue(field)}
                    oninput={(e) => {
                      try {
                        setField(
                          field.name,
                          JSON.parse(e.currentTarget.value),
                        );
                      } catch {
                        setField(field.name, e.currentTarget.value);
                      }
                    }}
                    placeholder={'{"key": "value"}'}
                    disabled={readOnly}
                  ></textarea>
                {:else if field.type === "relation"}
                  <!-- Linked entry cards -->
                  {@const ids = relationValues(field)}
                  {#if ids.length > 0}
                    {#if ids.length > 0 && ids[0]}
                      <div class="space-y-1.5">
                        {#each ids as relId, ri}
                          <div class="flex items-center gap-2 rounded-md border bg-muted/30 px-3 py-1.5">
                            <GripVertical class={`size-3.5 shrink-0 text-muted-foreground ${readOnly ? "cursor-default opacity-60" : "cursor-grab"}`} />
                            <span class="flex-1 truncate font-mono text-xs">{relId}</span>
                            <Button
                              variant="ghost"
                              size="sm"
                              class="size-6 p-0 text-muted-foreground hover:text-destructive"
                              onclick={() => {
                                if (relationAllowsMultiple(field)) {
                                  const next = ids.filter((_, i) => i !== ri);
                                  setField(field.name, next);
                                } else {
                                  setField(field.name, "");
                                }
                              }}
                              disabled={readOnly}
                            >
                              <X class="size-3" />
                            </Button>
                          </div>
                        {/each}
                      </div>
                    {/if}
                  {/if}
                  <Button
                    variant="outline"
                    size="sm"
                    type="button"
                    class="w-full"
                    onclick={() => {
                      relationPickerField = field.name;
                      relationPickerTarget = field.target ?? "";
                      relationPickerOpen = true;
                    }}
                    disabled={readOnly}
                  >
                    <Plus class="mr-1.5 size-3.5" />
                    {ids.length > 0
                      ? relationAllowsMultiple(field)
                        ? "Manage selection"
                        : "Change selection"
                      : relationAllowsMultiple(field)
                        ? "Select entries"
                        : "Select entry"}
                  </Button>
                  {#if !field.target}
                    <p class="text-xs text-muted-foreground">
                      No target collection configured for this relation field.
                    </p>
                  {:else}
                    <p class="text-xs text-muted-foreground">
                      {field.cardinality
                        ? field.cardinality.replace(/_/g, " ")
                        : "many to one"} relation
                    </p>
                  {/if}
                {:else if field.type === "asset"}
                  <div class="flex items-center gap-2">
                    <Input
                      id="field-{field.name}"
                      value={String(formData[field.name] ?? "")}
                      oninput={(e) =>
                        setField(field.name, e.currentTarget.value)}
                      placeholder="Select or enter asset ID"
                      disabled={readOnly}
                      class={`flex-1 ${fieldInputDirection(field) === "rtl" ? "text-right" : ""}`}
                      dir={fieldInputDirection(field)}
                    />
                    <Button
                      variant="outline"
                      size="sm"
                      type="button"
                      onclick={() => {
                        assetPickerField = field.name;
                        assetPickerOpen = true;
                      }}
                      disabled={readOnly}
                    >
                      Browse
                    </Button>
                  </div>
                {:else if field.type === "multiselect"}
                  <Input
                    id="field-{field.name}"
                    value={Array.isArray(formData[field.name])
                      ? (formData[field.name] as string[]).join(", ")
                      : String(formData[field.name] ?? "")}
                    oninput={(e) =>
                      setField(
                        field.name,
                        e.currentTarget.value
                          .split(",")
                          .map((s) => s.trim())
                          .filter(Boolean),
                      )}
                    placeholder="Comma-separated values"
                    disabled={readOnly}
                    dir={fieldInputDirection(field)}
                    class={fieldInputDirection(field) === "rtl" ? "text-right" : ""}
                  />
                {:else if customFieldInputKind(field) === "color"}
                  <div class="flex items-center gap-3">
                    <input
                      id="field-{field.name}"
                      type="color"
                      class="size-10 rounded-md border border-input bg-background p-1"
                      value={String(formData[field.name] || "#000000")}
                      oninput={(e) => setField(field.name, e.currentTarget.value)}
                      disabled={readOnly}
                    />
                    <Input
                      value={String(formData[field.name] ?? "")}
                      oninput={(e) => setField(field.name, e.currentTarget.value)}
                      placeholder={customFieldPlaceholder(field)}
                      disabled={readOnly}
                      class="flex-1 font-mono"
                    />
                  </div>
                {:else if customFieldInputKind(field) === "rating"}
                  <Select.Root
                    type="single"
                    value={String(formData[field.name] ?? "")}
                    onValueChange={(value) => setField(field.name, value ? Number(value) : "")}
                  >
                    <Select.Trigger class="w-full" disabled={readOnly}>
                      {formData[field.name] ? `${formData[field.name]} / ${customFieldNumberLimit(field)}` : `Select ${field.label}`}
                    </Select.Trigger>
                    <Select.Content>
                      {#each Array.from({ length: customFieldNumberLimit(field) }, (_, index) => index + 1) as rating}
                        <Select.Item value={String(rating)}>
                          {rating} / {customFieldNumberLimit(field)}
                        </Select.Item>
                      {/each}
                    </Select.Content>
                  </Select.Root>
                {:else if customFieldInputKind(field) === "code"}
                  <textarea
                    id="field-{field.name}"
                    rows="8"
                    class="w-full rounded-md border border-input bg-background px-3 py-2 font-mono text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                    placeholder={customFieldPlaceholder(field)}
                    value={String(formData[field.name] ?? "")}
                    oninput={(e) => setField(field.name, e.currentTarget.value)}
                    disabled={readOnly}
                  ></textarea>
                  {#if customFieldConfigFields(field).find((item) => item.key === "language_hint")}
                    <p class="text-xs text-muted-foreground">
                      Language hint: {String(field.config?.language_hint || "not set")}
                    </p>
                  {/if}
                {:else if customFieldInputKind(field) === "textarea"}
                  <textarea
                    id="field-{field.name}"
                    rows="6"
                    class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                    placeholder={customFieldPlaceholder(field)}
                    value={String(formData[field.name] ?? "")}
                    oninput={(e) => setField(field.name, e.currentTarget.value)}
                    disabled={readOnly}
                  ></textarea>
                {:else}
                  <Input
                    id="field-{field.name}"
                    value={String(formData[field.name] ?? "")}
                    oninput={(e) =>
                      setField(field.name, e.currentTarget.value)}
                    placeholder={field.label}
                    disabled={readOnly}
                    dir={fieldInputDirection(field)}
                    class={fieldInputDirection(field) === "rtl" ? "text-right" : ""}
                  />
                {/if}
              </div>
            {/each}

            {#if visibleFields.length === 0}
              <p class="py-8 text-center text-sm text-muted-foreground">
                {#if fields.length === 0}
                  This collection has no fields. Add fields in the
                  <button
                    class="text-primary underline"
                    onclick={() =>
                      navigate(`/settings/collections/${collectionName}`)}
                  >
                    schema builder
                  </button>.
                {:else}
                  No editable or readable fields are available for your role in this collection.
                {/if}
              </p>
            {/if}
          </Card.Content>
        </Card.Root>

        {#if inlinePreviewOpen}
          <div class="mt-6">
            <EntryPreviewSurface
              fields={visibleFields}
              data={formData}
              status={status}
              slug={typeof formData.slug === "string" ? formData.slug : entry?.slug || ""}
              locale={currentLocale || entry?.locale || defaultLocale}
              {defaultLocale}
              {liveState}
              collectionLabel={collection?.label ?? collectionName}
            />
          </div>
        {/if}
      </div>

      {#if splitPreviewOpen}
        <div class="min-w-0">
          <EntryPreviewSurface
            fields={visibleFields}
            data={formData}
            status={status}
            slug={typeof formData.slug === "string" ? formData.slug : entry?.slug || ""}
            locale={currentLocale || entry?.locale || defaultLocale}
            {defaultLocale}
            {liveState}
            collectionLabel={collection?.label ?? collectionName}
          />
        </div>
      {/if}

      {#if rightRailOpen && workspacePreset !== "fullscreen"}
      <!-- Sidebar -->
      <div class="space-y-4">
        <Card.Root>
          <Card.Header>
            <Card.Title class="text-sm">Status</Card.Title>
          </Card.Header>
          <Card.Content class="space-y-3">
            <div class="flex items-center gap-2">
              <Badge variant={status === "published" ? "default" : "secondary"}>
                {status}
              </Badge>
              <Badge variant="outline">
                {liveState}
              </Badge>
              {#if previewEnabled}
                <Badge variant="outline">
                  {previewModeLabel}
                </Badge>
              {/if}
            </div>
            {#if entry?.published_at}
              <p class="text-xs text-muted-foreground">
                Live since {new Date(entry.published_at).toLocaleString()}
              </p>
            {:else if status !== "published"}
              <p class="text-xs text-muted-foreground">
                This entry is not currently live on the site.
              </p>
            {/if}
            {#if !isNew}
              <Separator />
              <div class="flex flex-col gap-2">
                {#each availableStatuses.filter((item) => item.value !== status && item.value !== "scheduled") as statusOption}
                  <Button
                    size="sm"
                    variant="outline"
                    class="w-full"
                    onclick={() => changeStatus(statusOption.value)}
                    disabled={!canEditCurrentEntry || ((statusOption.value === "published" || statusOption.value === "scheduled") && !reviewReadyForLive)}
                  >
                    {statusOption.label}
                  </Button>
                {/each}
                {#if !reviewReadyForLive && reviewGateMessage}
                  <p class="text-[11px] leading-5 text-muted-foreground">
                    {reviewGateMessage}
                  </p>
                {/if}
              </div>
            {/if}
          </Card.Content>
        </Card.Root>

        <Card.Root>
          <Card.Header>
            <Card.Title class="text-sm">Live Collaboration</Card.Title>
          </Card.Header>
          <Card.Content class="space-y-3 text-xs text-muted-foreground">
            {#if documentCollaboration}
              <div class="rounded-md border bg-muted/20 px-3 py-3">
                <div class="flex flex-wrap items-center gap-2">
                  <p class="font-medium text-foreground">Document collaboration</p>
                  <Badge variant={documentCollaboration.enabled ? "default" : "outline"}>
                    {documentCollaboration.enabled ? "Enabled" : "Unavailable"}
                  </Badge>
                  {#if documentCollaboration.crdt_enabled}
                    <Badge variant="default">CRDT</Badge>
                  {/if}
                  {#if documentCollaboration.transport}
                    <Badge variant="outline">{documentCollaboration.transport}</Badge>
                  {/if}
                  <Badge variant={documentCollaboration.realtime_enabled ? "secondary" : "outline"}>
                    {documentCollaboration.realtime_enabled ? "Realtime on" : "Realtime off"}
                  </Badge>
                  <Badge variant={documentCollaboration.presence_enabled ? "secondary" : "outline"}>
                    {documentCollaboration.presence_enabled ? "Presence on" : "Presence off"}
                  </Badge>
                </div>
                <p class="mt-2 leading-5">
                  {documentCollaboration.document_fields.length} document field{documentCollaboration.document_fields.length === 1 ? "" : "s"} ready for shared editing.
                  {#if documentCollaboration.active_session_count > 0}
                    {" "}{documentCollaboration.active_session_count} live session{documentCollaboration.active_session_count === 1 ? "" : "s"} currently observed.
                  {/if}
                </p>
                <p class="mt-2 text-[11px] text-foreground/80">{documentCollaborationModesLabel}</p>
                <p class="mt-2 text-[11px] leading-5 text-foreground/80">
                  {documentCollaboration.crdt_enabled
                    ? documentCollaboration.fallback_available
                      ? "Eligible document fields use the live CRDT runtime first and fall back to persisted shared drafts if realtime transport degrades."
                      : "Eligible document fields use the live CRDT runtime for shared editing."
                    : "Document collaboration currently relies on persisted shared drafts and presence."}
                </p>
                <div class="mt-3 flex flex-wrap items-center gap-2">
                  <Badge variant="outline">
                    {documentCollaboration.document_fields.length} field{documentCollaboration.document_fields.length === 1 ? "" : "s"}
                  </Badge>
                  <Badge variant="outline">
                    {documentCollaboration.active_session_count} active session{documentCollaboration.active_session_count === 1 ? "" : "s"}
                  </Badge>
                  {#if documentCollaboration.persisted_state_count > 0}
                    <Badge variant="outline">
                      {documentCollaboration.persisted_state_count} shared draft{documentCollaboration.persisted_state_count === 1 ? "" : "s"}
                    </Badge>
                  {/if}
                  {#if documentCollaboration.diverged_field_count > 0}
                    <Badge variant="secondary">
                      {documentCollaboration.diverged_field_count} ahead of saved entry
                    </Badge>
                  {/if}
                  {#if documentCollaboration.shared_session_count > 0}
                    <Badge variant="outline">
                      {documentCollaboration.shared_session_count} shared session{documentCollaboration.shared_session_count === 1 ? "" : "s"}
                    </Badge>
                  {/if}
                  {#if documentCollaboration.healthy_field_count > 0}
                    <Badge variant="default">
                      {documentCollaboration.healthy_field_count} healthy
                    </Badge>
                  {/if}
                  {#if documentCollaboration.pending_field_count > 0}
                    <Badge variant="outline">
                      {documentCollaboration.pending_field_count} pending checkpoint
                    </Badge>
                  {/if}
                  {#if documentCollaboration.stale_field_count > 0}
                    <Badge variant="secondary">
                      {documentCollaboration.stale_field_count} stale
                    </Badge>
                  {/if}
                  {#if documentCollaboration.degraded_field_count > 0}
                    <Badge variant="secondary">
                      {documentCollaboration.degraded_field_count} degraded
                    </Badge>
                  {/if}
                </div>
                {#if documentCollaboration.document_fields.length > 0}
                  <div class="mt-3 space-y-2">
                    <p class="font-medium text-foreground">CRDT field health</p>
                    {#each documentCollaboration.document_fields.slice(0, 4) as field}
                      <div class="rounded-md border bg-background px-3 py-2">
                        <div class="flex flex-wrap items-center justify-between gap-2">
                          <p class="font-medium text-foreground">
                            {fieldDefinition(field.field_name)?.label ?? field.field_name}
                            {#if field.locale?.trim()}
                              · {getLocaleLabel(field.locale)}
                            {:else if !field.localizable}
                              · Shared
                            {/if}
                          </p>
                          <div class="flex flex-wrap items-center gap-2">
                            <Badge variant={documentCollabFieldHealthTone(field.field_name)}>
                              {documentCollabFieldHealthLabel(field.field_name)}
                            </Badge>
                            {#if field.has_active_session}
                              <Badge variant="outline">
                                {field.participant_count ?? 0} active
                              </Badge>
                            {/if}
                          </div>
                        </div>
                        {#if field.health_message}
                          <p class="mt-1 text-[11px] text-muted-foreground">{field.health_message}</p>
                        {/if}
                        <div class="mt-2 flex flex-wrap items-center gap-2">
                          {#if field.checkpoint_updated_at}
                            <Badge variant="outline" class="text-[10px]">
                              Checkpoint {field.checkpoint_last_seq ?? 0}
                            </Badge>
                          {/if}
                          {#if field.persisted_state_updated_at}
                            <Badge variant="outline" class="text-[10px]">
                              Shared draft v{field.persisted_state_version ?? 0}
                            </Badge>
                          {/if}
                          {#if field.recovery_available}
                            <Badge variant={field.recovery_recommended ? "secondary" : "outline"} class="text-[10px]">
                              {field.recovery_recommended ? "Recovery recommended" : "Recovery available"}
                            </Badge>
                          {/if}
                          {#if documentRuntimeRecoveredLocally(field.field_name)}
                            <Badge variant="secondary" class="text-[10px]">
                              Local recovery restored
                            </Badge>
                          {/if}
                          {#if field.last_activity_at}
                            <Badge variant="outline" class="text-[10px]">
                              Active {new Date(field.last_activity_at).toLocaleTimeString()}
                            </Badge>
                          {/if}
                        </div>
                        {#if field.recovery_message}
                          <p class="mt-2 text-[11px] text-muted-foreground">{field.recovery_message}</p>
                        {/if}
                      </div>
                    {/each}
                    {#if documentCollaboration.document_fields.length > 4}
                      <p class="text-[11px]">
                        +{documentCollaboration.document_fields.length - 4} more document field{documentCollaboration.document_fields.length - 4 === 1 ? "" : "s"} with CRDT health details.
                      </p>
                    {/if}
                  </div>
                {/if}
                {#if documentCollaborationSessions.length > 0}
                  <div class="mt-3 space-y-2">
                    {#each documentCollaborationSessions.slice(0, 4) as session}
                      <div class="rounded-md border bg-background px-3 py-2">
                        <div class="flex flex-wrap items-center justify-between gap-2">
                          <p class="font-medium text-foreground">{documentCollabSessionScopeLabel(session)}</p>
                          <Badge variant="outline">
                            {session.participant_count} active
                          </Badge>
                        </div>
                        <p class="mt-1 text-[11px]">
                          {documentCollabSessionActivityLabel(session)}
                          {#if session.workspace?.trim()}
                            {" "}· {session.workspace}
                          {/if}
                        </p>
                      </div>
                    {/each}
                    {#if documentCollaborationSessions.length > 4}
                      <p class="text-[11px]">
                        +{documentCollaborationSessions.length - 4} more live document session{documentCollaborationSessions.length - 4 === 1 ? "" : "s"} on this entry.
                      </p>
                    {/if}
                  </div>
                {/if}
                {#if documentCollaborationFieldStates.length > 0}
                  <div class="mt-3 space-y-2">
                    <p class="font-medium text-foreground">Shared draft states</p>
                    {#each documentCollaborationFieldStates.slice(0, 4) as state}
                      <button
                        type="button"
                        class="w-full rounded-md border bg-background px-3 py-2 text-left transition-colors hover:bg-muted/40"
                        onclick={() => openDocumentCollabFieldState(state.field_name)}
                      >
                        <div class="flex flex-wrap items-center justify-between gap-2">
                          <p class="font-medium text-foreground">{documentCollabFieldStateScopeLabel(state)}</p>
                          <div class="flex flex-wrap items-center gap-2">
                            <Badge variant="outline">v{state.version}</Badge>
                            {#if state.diverged_from_entry}
                              <Badge variant="secondary">Ahead of saved</Badge>
                            {/if}
                          </div>
                        </div>
                        <p class="mt-1 text-[11px] text-muted-foreground">
                          {documentCollabFieldStateLabel(state)} · {new Date(state.updated_at).toLocaleString()}
                        </p>
                      </button>
                    {/each}
                    {#if documentCollaborationFieldStates.length > 4}
                      <p class="text-[11px]">
                        +{documentCollaborationFieldStates.length - 4} more shared draft state{documentCollaborationFieldStates.length - 4 === 1 ? "" : "s"} on this entry.
                      </p>
                    {/if}
                  </div>
                {/if}
              </div>
            {/if}
            <div class="flex items-center justify-between gap-3">
              <span>Entry presence</span>
              <Badge variant="outline">
                {entryCollaborators.length + 1} active
              </Badge>
            </div>
            {#if activePresenceDocumentField}
              <div class="rounded-md border bg-muted/20 px-3 py-3">
                <div class="flex flex-wrap items-center gap-2">
                  <p class="font-medium text-foreground">Current document session</p>
                  <Badge variant="secondary">{activePresenceDocumentField.label}</Badge>
                  <Badge variant="outline">
                    {documentFieldLocale(activePresenceDocumentField)
                      ? getLocaleLabel(documentFieldLocale(activePresenceDocumentField))
                      : "Shared"}
                  </Badge>
                </div>
                <p class="mt-2 leading-5">
                  {#if activeDocumentSessionCollaborators().length === 0}
                    You’re alone in this document session right now.
                  {:else}
                    {activeDocumentSessionCollaborators()[0].name}
                    {#if activeDocumentSessionCollaborators().length > 1}
                      {" "}and {activeDocumentSessionCollaborators().length - 1} other collaborator{activeDocumentSessionCollaborators().length - 1 === 1 ? "" : "s"}
                    {/if}
                    {" "}are here with you.
                  {/if}
                </p>
                {#if activeDocumentSessionCoordinationHint()}
                  <p class="mt-2 text-[11px] text-foreground/80">{activeDocumentSessionCoordinationHint()}</p>
                {/if}
                <div class="mt-3 flex flex-wrap items-center gap-2">
                  {#if activeDocumentRuntimeState}
                    <Badge variant={documentRuntimeStatusTone(activePresenceDocumentField.name)}>
                      {documentRuntimeStatusLabel(activePresenceDocumentField.name)}
                    </Badge>
                  {/if}
                  {#if documentRuntimeRecoveredLocally(activePresenceDocumentField.name)}
                    <Badge variant="secondary">
                      Local recovery restored
                    </Badge>
                  {/if}
                  {#if documentFieldBootstrap(activePresenceDocumentField.name)}
                    <Badge variant={documentCollabFieldHealthTone(activePresenceDocumentField.name)}>
                      {documentCollabFieldHealthLabel(activePresenceDocumentField.name)}
                    </Badge>
                  {/if}
                  {#if activeDocumentSessionState}
                    <Badge variant="outline">
                      Shared draft v{activeDocumentSessionState.version}
                    </Badge>
                  {/if}
                  {#if activeDocumentPendingState}
                    <Badge variant="secondary">Remote update waiting</Badge>
                  {/if}
                  {#if documentCollabSessionsForField(activePresenceDocumentField.name).length > 0}
                    <Badge variant="outline">
                      {documentCollabSessionsForField(activePresenceDocumentField.name).length} live session{documentCollabSessionsForField(activePresenceDocumentField.name).length === 1 ? "" : "s"}
                    </Badge>
                  {/if}
                  {#if collaboratorCountByActivity(activeDocumentSessionCollaborators(), "review_thread") + collaboratorCountByActivity(activeDocumentSessionCollaborators(), "review_field") > 0}
                    <Badge variant="secondary">
                      {collaboratorCountByActivity(activeDocumentSessionCollaborators(), "review_thread") + collaboratorCountByActivity(activeDocumentSessionCollaborators(), "review_field")} reviewing
                    </Badge>
                  {/if}
                  {#if collaboratorCountByActivity(activeDocumentSessionCollaborators(), "compare_field") > 0}
                    <Badge variant="outline">
                      {collaboratorCountByActivity(activeDocumentSessionCollaborators(), "compare_field")} comparing
                    </Badge>
                  {/if}
                  {#if collaboratorCountByActivity(activeDocumentSessionCollaborators(), "source_field") > 0}
                    <Badge variant="outline">
                      {collaboratorCountByActivity(activeDocumentSessionCollaborators(), "source_field")} in source
                    </Badge>
                  {/if}
                  {#if documentFieldBootstrap(activePresenceDocumentField.name)?.checkpoint_updated_at}
                    <Badge variant="outline">
                      Checkpoint {documentFieldBootstrap(activePresenceDocumentField.name)?.checkpoint_last_seq ?? 0}
                    </Badge>
                  {/if}
                  {#if documentFieldRecoveryAvailable(activePresenceDocumentField.name)}
                    <Badge variant={documentFieldRecoveryRecommended(activePresenceDocumentField.name) ? "secondary" : "outline"}>
                      {documentFieldRecoveryRecommended(activePresenceDocumentField.name) ? "Recovery recommended" : "Recovery available"}
                    </Badge>
                  {/if}
                </div>
                {#if documentFieldBootstrap(activePresenceDocumentField.name)?.health_message}
                  <p class="mt-2 text-[11px] text-foreground/80">
                    {documentFieldBootstrap(activePresenceDocumentField.name)?.health_message}
                  </p>
                {/if}
                {#if documentFieldRecoveryMessage(activePresenceDocumentField.name)}
                  <p class="mt-2 text-[11px] text-foreground/80">
                    {documentFieldRecoveryMessage(activePresenceDocumentField.name)}
                  </p>
                {/if}
                {#if activeDocumentSessionState}
                  <p class="mt-3 text-[11px] text-foreground/80">
                    {documentSessionUpdatedLabel(activeDocumentSessionState)}
                  </p>
                  {#if activePresenceDocumentField}
                    <p class="mt-2 text-[11px] leading-5 text-foreground/80">
                      {documentRuntimeStatusMessage(activePresenceDocumentField.name)}
                    </p>
                  {/if}
                  <div class="mt-2 flex flex-wrap items-center gap-2">
                    {#if activePresenceDocumentField && documentCollaborationStateForField(activePresenceDocumentField.name)?.diverged_from_entry}
                      <Badge variant="secondary">Ahead of saved entry</Badge>
                    {/if}
                    {#if activePresenceDocumentField && documentSessionHasUnsyncedLocalChanges(activePresenceDocumentField.name)}
                      <Badge variant="outline">Local draft differs</Badge>
                    {/if}
                    {#if activePresenceDocumentField}
                      <Button
                        size="sm"
                        variant="ghost"
                        class="h-7 px-2 text-xs"
                        onclick={() => requestSharedDraftReset(activePresenceDocumentField!)}
                        disabled={!canEditCurrentEntry || documentSessionSyncing(activePresenceDocumentField.name)}
                      >
                        Reset to saved entry
                      </Button>
                      {#if documentFieldRecoveryAvailable(activePresenceDocumentField.name) && documentRuntimeUsesFallback(activePresenceDocumentField.name)}
                        <Button
                          size="sm"
                          variant="ghost"
                          class="h-7 px-2 text-xs"
                          onclick={() => void inspectPersistedSharedDraft(activePresenceDocumentField!)}
                          disabled={documentSessionLoadingField(activePresenceDocumentField.name)}
                        >
                          Inspect persisted draft
                        </Button>
                      {/if}
                    {/if}
                  </div>
                {/if}
                {#if activePresenceDocumentField && documentFieldRecoveryAvailable(activePresenceDocumentField.name) && !activeDocumentPendingState}
                  <div class="mt-3 rounded-md border border-dashed bg-background px-3 py-3">
                    <p class="font-medium text-foreground">
                      {documentFieldRecoveryRecommended(activePresenceDocumentField.name) ? "Persisted shared draft recovery is recommended here." : "Persisted shared draft recovery is available here."}
                    </p>
                    <p class="mt-1 text-[11px] leading-5 text-muted-foreground">
                      {documentFieldRecoveryMessage(activePresenceDocumentField.name)}
                    </p>
                    <div class="mt-3 flex flex-wrap items-center gap-2">
                      <Button
                        size="sm"
                        variant="outline"
                        onclick={() => void inspectPersistedSharedDraft(activePresenceDocumentField!)}
                        disabled={documentSessionLoadingField(activePresenceDocumentField.name)}
                      >
                        {#if documentSessionLoadingField(activePresenceDocumentField.name)}
                          <Loader2 class="mr-2 size-3.5 animate-spin" />
                        {/if}
                        Check persisted draft
                      </Button>
                      {#if hasLiveBaseline}
                        <Button
                          size="sm"
                          variant="ghost"
                          onclick={() => void openDraftToLiveCompare(activePresenceDocumentField!.name)}
                          disabled={liveCompareLoading}
                        >
                          Compare to live
                        </Button>
                      {/if}
                    </div>
                  </div>
                {/if}
                {#if activeDocumentPendingState && activePresenceDocumentField}
                  <div class="mt-3 rounded-md border border-dashed bg-background px-3 py-3">
                    <p class="font-medium text-foreground">A newer shared draft is waiting for this session.</p>
                    <div class="mt-3 flex flex-wrap items-center gap-2">
                      <Button size="sm" variant="outline" onclick={() => acceptRemoteDocumentSession(activePresenceDocumentField!)}>
                        Load shared draft
                      </Button>
                      <Button size="sm" variant="ghost" onclick={() => dismissRemoteDocumentSession(activePresenceDocumentField!.name)}>
                        Keep local draft
                      </Button>
                      <Button
                        size="sm"
                        variant="ghost"
                        onclick={() => requestSharedDraftReset(activePresenceDocumentField!)}
                        disabled={!canEditCurrentEntry || documentSessionSyncing(activePresenceDocumentField.name)}
                      >
                        Reset to saved entry
                      </Button>
                    </div>
                  </div>
                {/if}
              </div>
            {/if}
            {#if entryCollaborators.length === 0}
              <p>You’re the only active editor on this entry right now.</p>
            {:else}
              <div class="space-y-2">
                {#each entryCollaborators.slice(0, 4) as collaborator}
                  <div class="flex items-center gap-2 rounded-md border bg-background px-3 py-2">
                    <Avatar.Root class="size-6">
                      <Avatar.Fallback class="text-[10px]">{collaboratorInitials(collaborator)}</Avatar.Fallback>
                    </Avatar.Root>
                    <div class="min-w-0 flex-1">
                      <p class="truncate font-medium text-foreground">{collaborator.name}</p>
                      <p class="truncate text-[11px]">
                        {collaboratorActivityLabel(collaborator)} · {collaboratorScopeLabel(collaborator) || collaborator.location_label}
                      </p>
                    </div>
                  </div>
                {/each}
                {#if entryCollaborators.length > 4}
                  <p>+{entryCollaborators.length - 4} more active collaborator{entryCollaborators.length - 4 === 1 ? "" : "s"} on this entry.</p>
                {/if}
              </div>
            {/if}
          </Card.Content>
        </Card.Root>

        <Card.Root>
          <Card.Header>
            <Card.Title class="text-sm">Comments</Card.Title>
          </Card.Header>
          <Card.Content class="space-y-3">
            <div class="space-y-2">
              <span class="text-xs font-medium text-muted-foreground">
                Entry comment mode
              </span>
              <Select.Root
                type="single"
                value={commentMode}
                onValueChange={(value) => {
                  if (value) {
                    commentMode = value as "inherit" | "disabled" | "open" | "closed";
                  }
                }}
              >
                <Select.Trigger class="w-full" disabled={!canEditCurrentEntry}>
                  {commentMode === "inherit"
                    ? "Inherit collection policy"
                    : commentMode === "disabled"
                      ? "Disabled"
                      : commentMode === "open"
                        ? "Force open"
                        : "Closed"}
                </Select.Trigger>
                <Select.Content>
                  <Select.Item value="inherit">Inherit collection policy</Select.Item>
                  <Select.Item value="disabled">Disabled</Select.Item>
                  <Select.Item value="open">Force open</Select.Item>
                  <Select.Item value="closed">Closed</Select.Item>
                </Select.Content>
              </Select.Root>
            </div>
            <p class="text-xs text-muted-foreground">
              Inherit follows the space and collection policy. Disabled hides comments for this entry. Force open turns the thread and form on. Closed keeps existing discussion visible but stops new comments.
            </p>
          </Card.Content>
        </Card.Root>

        {#if !isNew && entry}
          {#if contributionEnabled}
            <Card.Root>
              <Card.Header>
                <Card.Title class="text-sm">Contribution</Card.Title>
              </Card.Header>
              <Card.Content class="space-y-3 text-xs text-muted-foreground">
                <div class="flex items-center justify-between gap-3">
                  <span>Inbox mode</span>
                  <Badge variant="outline">{editorPolicy.contribution_mode}</Badge>
                </div>
                <div class="flex items-center justify-between gap-3">
                  <span>Contribution state</span>
                  <Badge variant={contributionStateVariant}>{contributionStateLabel}</Badge>
                </div>
                {#if entry.contribution_state?.submitted_at}
                  <div class="flex justify-between gap-3">
                    <span>Submitted</span>
                    <span>{new Date(entry.contribution_state.submitted_at).toLocaleDateString()}</span>
                  </div>
                {/if}
                {#if entry.contribution_state?.submitted_by_name}
                  <div class="flex justify-between gap-3">
                    <span>Contributor</span>
                    <span class="truncate">{entry.contribution_state.submitted_by_name}</span>
                  </div>
                {/if}
                {#if entry.contribution_state?.decided_at}
                  <div class="flex justify-between gap-3">
                    <span>Decided</span>
                    <span>{new Date(entry.contribution_state.decided_at).toLocaleDateString()}</span>
                  </div>
                {/if}
                {#if entry.contribution_state?.decision_note}
                  <div class="rounded-md border bg-muted/40 p-3 leading-5">
                    {entry.contribution_state.decision_note}
                  </div>
                {/if}
                {#if (entry.contribution_state?.decisions?.length ?? 0) > 0}
                  <div class="flex flex-col gap-2">
                    <span class="text-[11px] font-medium uppercase tracking-wide text-muted-foreground">
                      Contribution timeline
                    </span>
                    <div class="flex max-h-72 flex-col gap-2 overflow-y-auto pr-1">
                      {#each entry.contribution_state?.decisions ?? [] as decision}
                        <div class="rounded-md border px-3 py-2 text-[11px]">
                          <div class="flex items-start justify-between gap-3">
                            <div class="min-w-0">
                              <div class="flex flex-wrap items-center gap-2">
                                <Badge variant={contributionDecisionBadge(decision.to_status)} class="text-[10px]">
                                  {contributionDecisionTimelineLabel(decision.to_status)}
                                </Badge>
                                <span class="truncate font-medium text-foreground">
                                  {decision.actor_name || decision.actor_user_id}
                                </span>
                              </div>
                              {#if decision.note}
                                <p class="mt-2 whitespace-pre-wrap leading-5 text-muted-foreground">
                                  {decision.note}
                                </p>
                              {/if}
                            </div>
                            <div class="shrink-0 text-right text-[10px] text-muted-foreground">
                              <p>{new Date(decision.created_at).toLocaleDateString()}</p>
                              <p>{new Date(decision.created_at).toLocaleTimeString([], { hour: "numeric", minute: "2-digit" })}</p>
                            </div>
                          </div>
                        </div>
                      {/each}
                    </div>
                  </div>
                {/if}
                {#if contributionStatus !== "accepted" && latestRejectedContributionDecision}
                  <div class="rounded-md border border-orange-500/20 bg-orange-500/5 p-2 text-[11px] leading-5 text-muted-foreground">
                    <span class="font-medium text-foreground">Latest rejection feedback:</span>
                    <span class="ml-1">{latestRejectedContributionDecision.note}</span>
                  </div>
                {/if}
                {#if canManageCurrentContribution}
                  <div class="flex flex-col gap-2">
                    {#if contributionStatus !== "proposed"}
                      <Button
                        variant="ghost"
                        size="sm"
                        class="w-full"
                        onclick={() => openContributionDecisionDialog("proposed")}
                        disabled={contributionStateMutating}
                      >
                        Move back to proposed
                      </Button>
                    {/if}
                    {#if contributionStatus !== "accepted"}
                      <Button
                        size="sm"
                        class="w-full"
                        onclick={() => openContributionDecisionDialog("accepted")}
                        disabled={contributionStateMutating}
                      >
                        Accept contribution
                      </Button>
                    {/if}
                    {#if contributionStatus === "proposed"}
                      <Button
                        variant="outline"
                        size="sm"
                        class="w-full"
                        onclick={() => openContributionDecisionDialog("rejected")}
                        disabled={contributionStateMutating}
                      >
                        Reject contribution
                      </Button>
                    {/if}
                  </div>
                {/if}
              </Card.Content>
            </Card.Root>
          {/if}

          <!-- Schedule -->
          <Card.Root>
            <Card.Header>
              <Card.Title class="text-sm">Schedule</Card.Title>
            </Card.Header>
            <Card.Content class="space-y-3">
              {#if schedulerStatusLoading}
                <p class="text-xs text-muted-foreground">
                  Checking automatic publishing status...
                </p>
              {:else if runtimeStatus?.scheduled_publishing.enabled}
                <div class="rounded-md border border-green-500/20 bg-green-500/5 p-2 text-xs text-muted-foreground">
                  Automatic publishing is active. Due entries are checked every {runtimeStatus.scheduled_publishing.poll_interval}.
                </div>
              {:else}
                <div class="rounded-md border border-amber-500/20 bg-amber-500/5 p-2 text-xs text-muted-foreground">
                  Automatic publishing status could not be confirmed. Scheduled entries may need operator attention.
                </div>
              {/if}
              {#if entry.scheduled_at}
                <p class="text-xs text-muted-foreground">
                  Scheduled for {new Date(entry.scheduled_at).toLocaleString()}
                </p>
              {/if}
              <div class="flex items-center gap-2">
                <Input
                  type="datetime-local"
                  bind:value={scheduledAt}
                  class="flex-1 text-xs"
                  disabled={!canEditCurrentEntry}
                />
                <Button
                  variant="outline"
                  size="sm"
                  onclick={handleSchedule}
                  disabled={!canEditCurrentEntry || !scheduledAt || !reviewReadyForLive}
                >
                  <Calendar class="size-4" />
                </Button>
              </div>
              {#if !reviewReadyForLive && reviewGateMessage}
                <p class="text-[11px] leading-5 text-muted-foreground">
                  {reviewGateMessage}
                </p>
              {/if}
            </Card.Content>
          </Card.Root>

          <!-- Workflow -->
          <Card.Root>
            <Card.Header>
              <Card.Title class="text-sm">Workflow</Card.Title>
            </Card.Header>
            <Card.Content class="space-y-2 text-xs text-muted-foreground">
              <div class="flex items-center justify-between gap-3">
                <span>Review state</span>
                <div class="flex items-center gap-2">
                  {#if reviewStateLoading}
                    <Loader2 class="size-3 animate-spin" />
                  {:else}
                    <Badge variant={reviewStateVariant}>{reviewStateLabel}</Badge>
                  {/if}
                </div>
              </div>
              <div class="flex justify-between">
                <span>Workflow profile</span>
                <span class="capitalize">{editorPolicy.workflow_profile}</span>
              </div>
              <div class="flex justify-between">
                <span>Locking</span>
                <span>{effectiveEntryLockingMode === "lease_takeover" ? "Lease takeover" : effectiveEntryLockingMode === "soft_warning" ? "Soft warning" : "Hard lock"}</span>
              </div>
              <div class="flex justify-between">
                <span>Review policy</span>
                <span>{reviewPolicyRequired ? "Required" : "Optional"}</span>
              </div>
              <div class="flex justify-between">
                <span>Self approval</span>
                <span>{editorPolicy.self_approval_policy === "disallow" ? "Disallowed" : "Allowed"}</span>
              </div>
              <div class="flex justify-between">
                <span>Reviewer assignment</span>
                <span>{reviewAssignmentRequired ? "Required" : "Optional"}</span>
              </div>
              <div class="flex justify-between">
                <span>Locale completion</span>
                <span>
                  {translationCompletionPolicy === "require_all_locales_live"
                    ? "All locales live"
                    : translationCompletionPolicy === "require_all_locales_present"
                      ? "All locales present"
                      : "Optional"}
                </span>
              </div>
              <div class="flex justify-between">
                <span>Assigned reviewers</span>
                <span>{reviewState?.assignees?.length ?? 0}</span>
              </div>
              <div class="flex justify-between">
                <span>Can approve</span>
                <span>{approvalCapableReviewerCount}</span>
              </div>
              <div class="flex justify-between">
                <span>Approvals</span>
                <span>{approvalProgressLabel}</span>
              </div>
              <div class="flex justify-between">
                <span>Open threads</span>
                <span>{openReviewThreadCount}</span>
              </div>
              <div class="flex justify-between">
                <span>Live state</span>
                <span>{liveState}</span>
              </div>
              <div class="flex justify-between">
                <span>Live baseline</span>
                <span>{hasLiveBaseline ? "Available" : "None"}</span>
              </div>
              <div class="flex justify-between">
                <span>Current status</span>
                <span>{status}</span>
              </div>
              <div class="flex justify-between">
                <span>Published at</span>
                <span>{entry.published_at ? new Date(entry.published_at).toLocaleDateString() : "—"}</span>
              </div>
              <div class="flex justify-between">
                <span>Scheduled at</span>
                <span>{entry.scheduled_at ? new Date(entry.scheduled_at).toLocaleDateString() : "—"}</span>
              </div>
              <Separator />
              <div class="flex justify-between">
                <span>ID</span>
                <span class="font-mono">{entry.id.slice(0, 12)}</span>
              </div>
              <div class="flex justify-between">
                <span>Slug</span>
                <span>{entry.slug || "—"}</span>
              </div>
              <div class="flex justify-between">
                <span>Version</span>
                <span>{entry.current_version}</span>
              </div>
              <div class="flex justify-between">
                <span>Created</span>
                <span>
                  {new Date(entry.created_at).toLocaleDateString()}
                </span>
              </div>
              <div class="flex justify-between">
                <span>Updated</span>
                <span>
                  {new Date(entry.updated_at).toLocaleDateString()}
                </span>
              </div>
              {#if reviewState?.requested_at}
                <div class="flex justify-between">
                  <span>Requested</span>
                  <span>{new Date(reviewState.requested_at).toLocaleDateString()}</span>
                </div>
              {/if}
              {#if reviewState?.approved_at}
                <div class="flex justify-between">
                  <span>Approved</span>
                  <span>{new Date(reviewState.approved_at).toLocaleDateString()}</span>
                </div>
              {/if}
              <Separator />
              {#if (reviewState?.assignees?.length ?? 0) > 0}
                <div class="flex flex-col gap-2">
                  <span class="text-[11px] font-medium uppercase tracking-wide text-muted-foreground">
                    Reviewers
                  </span>
                  <div class="flex flex-wrap gap-1.5">
                    {#each reviewState?.assignees ?? [] as assignee}
                      <Badge variant={assignee.is_current ? "default" : "outline"}>
                        {assignee.name || assignee.email || assignee.user_id}
                      </Badge>
                    {/each}
                  </div>
                </div>
              {/if}
              {#if (reviewState?.approvals?.length ?? 0) > 0}
                <div class="flex flex-col gap-2">
                  <span class="text-[11px] font-medium uppercase tracking-wide text-muted-foreground">
                    Approvals
                  </span>
                  <div class="flex flex-col gap-1.5">
                    {#each reviewState?.approvals ?? [] as approval}
                      <div class="flex items-center justify-between gap-3 rounded-md border px-2 py-1.5 text-[11px]">
                        <div class="min-w-0">
                          <p class="truncate font-medium text-foreground">
                            {approval.name || approval.email || approval.user_id}
                          </p>
                          <p class="truncate text-muted-foreground">
                            {approval.role || "Reviewer"}
                          </p>
                        </div>
                        <div class="shrink-0 text-right text-muted-foreground">
                          {#if approval.is_current}
                            <p>You</p>
                          {/if}
                          <p>{new Date(approval.approved_at).toLocaleDateString()}</p>
                        </div>
                      </div>
                    {/each}
                  </div>
                </div>
              {/if}
              <div class="flex flex-col gap-2">
                {#if (canReviewEntries || canApproveEntries) && !isNew}
                  <Button
                    variant="outline"
                    size="sm"
                    class="w-full"
                    onclick={openReviewerDialog}
                    disabled={reviewParticipantsLoading || reviewAssigneesMutating}
                  >
                    Manage reviewers
                  </Button>
                {/if}
                {#if canReviewEntries && (reviewState?.status === "drafting" || reviewState?.status === "changes_requested" || !reviewState)}
                  <Button
                    variant="outline"
                    size="sm"
                    class="w-full"
                    onclick={() => openReviewDecisionDialog("in_review")}
                    disabled={reviewStateMutating || (reviewAssignmentRequired && ((reviewState?.assignees?.length ?? 0) === 0 || approvalCapableReviewerCount < requiredApprovalCount))}
                  >
                    Request review
                  </Button>
                {/if}
                {#if canApproveEntries && reviewState?.status === "in_review"}
                  <Button
                    size="sm"
                    class="w-full"
                    onclick={() => openReviewDecisionDialog("approved")}
                    disabled={reviewStateMutating || openReviewThreadCount > 0 || selfApprovalBlocked || currentUserApprovedReview || (reviewAssignmentRequired && !currentUserAssignedReviewer)}
                  >
                    {currentUserApprovedReview ? "Approval recorded" : "Approve"}
                  </Button>
                  <Button
                    variant="outline"
                    size="sm"
                    class="w-full"
                    onclick={() => openReviewDecisionDialog("changes_requested")}
                    disabled={reviewStateMutating || (reviewAssignmentRequired && !currentUserAssignedReviewer)}
                  >
                    Request changes
                  </Button>
                {/if}
                {#if canReviewEntries && reviewState?.status === "in_review"}
                  <Button
                    variant="ghost"
                    size="sm"
                    class="w-full"
                    onclick={() => openReviewDecisionDialog("drafting")}
                    disabled={reviewStateMutating}
                  >
                    Move back to drafting
                  </Button>
                {/if}
              </div>
              {#if (reviewState?.decisions?.length ?? 0) > 0}
                <div class="flex flex-col gap-2">
                  <span class="text-[11px] font-medium uppercase tracking-wide text-muted-foreground">
                    Review timeline
                  </span>
                  <div class="flex max-h-72 flex-col gap-2 overflow-y-auto pr-1">
                    {#each reviewState?.decisions ?? [] as decision}
                      <div class="rounded-md border px-3 py-2 text-[11px]">
                        <div class="flex items-start justify-between gap-3">
                          <div class="min-w-0">
                            <div class="flex flex-wrap items-center gap-2">
                              <Badge variant={reviewDecisionBadge(decision.to_status)} class="text-[10px]">
                                {reviewDecisionTimelineLabel(decision.to_status)}
                              </Badge>
                              <span class="truncate font-medium text-foreground">
                                {decision.actor_name || decision.actor_user_id}
                              </span>
                            </div>
                            {#if decision.note}
                              <p class="mt-2 whitespace-pre-wrap leading-5 text-muted-foreground">
                                {decision.note}
                              </p>
                            {/if}
                          </div>
                          <div class="shrink-0 text-right text-[10px] text-muted-foreground">
                            <p>{new Date(decision.created_at).toLocaleDateString()}</p>
                            <p>{new Date(decision.created_at).toLocaleTimeString([], { hour: "numeric", minute: "2-digit" })}</p>
                          </div>
                        </div>
                      </div>
                    {/each}
                  </div>
                </div>
              {/if}
              {#if reviewState?.status === "changes_requested" && latestChangesRequestedDecision}
                <div class="rounded-md border border-orange-500/20 bg-orange-500/5 p-2 text-[11px] leading-5 text-muted-foreground">
                  <span class="font-medium text-foreground">Latest requested changes:</span>
                  <span class="ml-1">{latestChangesRequestedDecision.note}</span>
                </div>
              {/if}
              {#if openReviewTargets.length > 0}
                <div class="rounded-md border border-amber-500/20 bg-amber-500/5 p-3">
                  <div class="flex items-center justify-between gap-3">
                    <div>
                      <p class="text-[11px] font-medium uppercase tracking-wide text-muted-foreground">
                        Review blockers
                      </p>
                      <p class="mt-1 text-[11px] leading-5 text-muted-foreground">
                        Resolve these threads before approval or live actions can continue.
                      </p>
                    </div>
                    <Badge variant="secondary">
                      {openReviewThreadCount} open
                    </Badge>
                  </div>
                  <div class="mt-3 flex flex-col gap-2">
                    {#each openReviewTargets as target}
                      <button
                        class={`flex items-start justify-between gap-3 rounded-md border px-3 py-2 text-left transition-colors hover:bg-background/70 ${reviewTargetMatchesCurrentLocale(target) ? "border-primary/30 bg-background/70" : "bg-background/40"}`}
                        onclick={() => focusReviewTarget(target)}
                      >
                        <div class="min-w-0">
                          <div class="flex flex-wrap items-center gap-2">
                            <span class="text-sm font-medium text-foreground">
                              {reviewTargetScopeLabel(target)}
                            </span>
                            <Badge variant={reviewTargetMatchesCurrentLocale(target) ? "default" : "outline"} class="text-[10px]">
                              {reviewTargetLocaleLabel(target)}
                            </Badge>
                            {#if reviewTargetAnchorLabel(target)}
                              <Badge variant="outline" class="text-[10px]">
                                {reviewTargetAnchorLabel(target)}
                              </Badge>
                            {/if}
                            {#if reviewTargetSuggestionLabel(target)}
                              <Badge variant="outline" class="text-[10px]">
                                {reviewTargetSuggestionLabel(target)}
                              </Badge>
                            {/if}
                          </div>
                          <p class="mt-1 text-[11px] leading-5 text-muted-foreground">
                            {target.count === 1 ? "1 open thread" : `${target.count} open threads`}
                          </p>
                          {#if reviewTargetAnchorQuote(target)}
                            <p class="mt-2 line-clamp-2 whitespace-pre-wrap text-[11px] leading-5 text-foreground/80">
                              "{reviewTargetAnchorQuote(target)}"
                            </p>
                          {/if}
                        </div>
                        <Badge variant="outline" class="shrink-0 text-[10px]">
                          Open
                        </Badge>
                      </button>
                    {/each}
                  </div>
                </div>
              {/if}
              {#if reviewGateMessage}
                <div class="rounded-md border border-amber-500/20 bg-amber-500/5 p-2 text-[11px] leading-5 text-muted-foreground">
                  {reviewGateMessage}
                </div>
              {/if}
              {#if selfApprovalBlocked && canApproveEntries && reviewState?.status === "in_review"}
                <div class="rounded-md border border-amber-500/20 bg-amber-500/5 p-2 text-[11px] leading-5 text-muted-foreground">
                  This collection disallows self-approval. Another reviewer must approve the latest changes before this entry can move forward.
                </div>
              {/if}
              {#if reviewAssignmentRequired && (reviewState?.status === "drafting" || reviewState?.status === "changes_requested") && (reviewState?.assignees?.length ?? 0) === 0}
                <div class="rounded-md border border-amber-500/20 bg-amber-500/5 p-2 text-[11px] leading-5 text-muted-foreground">
                  This collection requires reviewer assignment before the entry can move into review.
                </div>
              {/if}
              {#if reviewAssignmentRequired && requiredApprovalCount > 1 && (reviewState?.status === "drafting" || reviewState?.status === "changes_requested") && approvalCapableReviewerCount < requiredApprovalCount}
                <div class="rounded-md border border-amber-500/20 bg-amber-500/5 p-2 text-[11px] leading-5 text-muted-foreground">
                  This collection requires {requiredApprovalCount} approvals, but only {approvalCapableReviewerCount} assigned reviewer{approvalCapableReviewerCount === 1 ? "" : "s"} can approve. Assign more approvers before requesting review.
                </div>
              {/if}
              {#if reviewAssignmentRequired && canApproveEntries && reviewState?.status === "in_review" && !currentUserAssignedReviewer}
                <div class="rounded-md border border-amber-500/20 bg-amber-500/5 p-2 text-[11px] leading-5 text-muted-foreground">
                  Only assigned reviewers can approve or request changes for this entry.
                </div>
              {/if}
              {#if canApproveEntries && reviewState?.status === "in_review" && currentUserApprovedReview}
                <div class="rounded-md border border-sky-500/20 bg-sky-500/5 p-2 text-[11px] leading-5 text-muted-foreground">
                  Your approval has been recorded. This entry will move to approved once it reaches {requiredApprovalCount} total approval{requiredApprovalCount === 1 ? "" : "s"}.
                </div>
              {/if}
              {#if reviewState?.status === "changes_requested" || openReviewTargets.length > 0 || (hasLiveBaseline && canReviewEntries)}
                <div class="rounded-md border bg-muted/20 p-3">
                  <div class="flex items-center justify-between gap-3">
                    <div>
                      <p class="text-[11px] font-medium uppercase tracking-wide text-muted-foreground">
                        Review recovery
                      </p>
                      <p class="mt-1 text-[11px] leading-5 text-muted-foreground">
                        Work through the requested feedback, compare against live content, and send the draft back for review when it is ready.
                      </p>
                    </div>
                    {#if reviewState?.status === "changes_requested"}
                      <Badge variant="secondary">Changes requested</Badge>
                    {/if}
                  </div>
                  {#if appliedSuggestionBlockerCount > 0}
                    <div class="mt-3 rounded-md border border-sky-500/20 bg-sky-500/5 p-2 text-[11px] leading-5 text-muted-foreground">
                      {appliedSuggestionBlockerCount} suggestion{appliedSuggestionBlockerCount === 1 ? "" : "s"} already applied to the draft still belong to open review threads. Resolve or revisit them here before sending the entry forward.
                    </div>
                  {/if}
                  <div class="mt-3 grid gap-2">
                    {#if primaryReviewBlocker()}
                      <Button
                        variant="outline"
                        size="sm"
                        class="w-full justify-start"
                        onclick={() => focusReviewTarget(primaryReviewBlocker()!)}
                      >
                        <AlertCircle class="mr-2 size-3.5" />
                        Open next blocker: {reviewTargetScopeLabel(primaryReviewBlocker()!)}
                      </Button>
                    {:else if openReviewThreadCount > 0}
                      <Button
                        variant="outline"
                        size="sm"
                        class="w-full justify-start"
                        onclick={() => focusReviewTarget({ count: openReviewThreadCount })}
                      >
                        <AlertCircle class="mr-2 size-3.5" />
                        Open review blockers
                      </Button>
                    {/if}
                    {#if nextApplicableSuggestionThread}
                      {#if canResolveReviewThreads}
                        <Button
                          variant="outline"
                          size="sm"
                          class="w-full justify-start"
                          onclick={() => applyAndResolveReviewSuggestion(nextApplicableSuggestionThread)}
                        >
                          <Check class="mr-2 size-3.5" />
                          Apply + resolve
                        </Button>
                      {/if}
                      <Button
                        variant="outline"
                        size="sm"
                        class="w-full justify-start"
                        onclick={applyNextReviewSuggestion}
                      >
                        <Sparkles class="mr-2 size-3.5" />
                        Apply next suggestion
                      </Button>
                    {/if}
                    {#if hasLiveBaseline}
                      <Button
                        variant="outline"
                        size="sm"
                        class="w-full justify-start"
                        onclick={() => void openDraftToLiveCompare()}
                        disabled={liveCompareLoading}
                      >
                        {#if liveCompareLoading}
                          <Loader2 class="mr-2 size-3.5 animate-spin" />
                        {:else}
                          <Copy class="mr-2 size-3.5" />
                        {/if}
                        Compare current draft to live
                      </Button>
                    {/if}
                    {#if canReviewEntries && reviewState?.status === "changes_requested" && openReviewThreadCount === 0}
                      <Button
                        size="sm"
                        class="w-full justify-start"
                        onclick={() => openReviewDecisionDialog("in_review")}
                        disabled={reviewStateMutating || (reviewAssignmentRequired && ((reviewState?.assignees?.length ?? 0) === 0 || approvalCapableReviewerCount < requiredApprovalCount))}
                      >
                        <Check class="mr-2 size-3.5" />
                        Request review again
                      </Button>
                    {/if}
                  </div>
                </div>
              {/if}
              {#if reviewState?.status === "in_review" && requiredApprovalCount > 1}
                <div class="rounded-md border border-border/60 bg-muted/40 p-2 text-[11px] leading-5 text-muted-foreground">
                  Approval progress: {approvalProgressLabel}
                  {#if remainingApprovals > 0}
                    . {remainingApprovals === 1 ? "One more approval is still required." : `${remainingApprovals} more approvals are still required.`}
                  {/if}
                </div>
              {/if}
              {#if hasLiveBaseline}
                <Separator />
                <Button
                  variant="outline"
                  size="sm"
                  class="w-full"
                  onclick={() => void openDraftToLiveCompare()}
                  disabled={liveCompareLoading}
                >
                  {#if liveCompareLoading}
                    <Loader2 class="mr-2 size-3 animate-spin" />
                  {:else}
                    <Copy class="mr-2 size-3" />
                  {/if}
                  Compare draft to live
                </Button>
              {/if}
            </Card.Content>
          </Card.Root>

          <Card.Root>
            <Card.Header>
              <Card.Title class="text-sm">Review Focus</Card.Title>
              <Card.Description>
                Jump between field-specific review conversations without leaving the editor canvas.
              </Card.Description>
            </Card.Header>
            <Card.Content class="space-y-3">
              <div class="flex flex-wrap items-center gap-2">
                <Button
                  variant={selectedReviewField === "" ? "default" : "outline"}
                  size="sm"
                  onclick={clearFieldReviewFocus}
                >
                  Entry feedback
                </Button>
                {#if generalOpenThreadCount() > 0}
                  <Badge variant="secondary">{generalOpenThreadCount()} open</Badge>
                {/if}
              </div>
              <div class="flex max-h-44 flex-wrap gap-2 overflow-y-auto pr-1">
              {#each reviewFocusFields as field}
                <Button
                  variant={selectedReviewField === field.name ? "default" : "outline"}
                  size="sm"
                    class="h-7 text-[11px]"
                    onclick={() => openFieldReview(field.name)}
                  >
                    {field.label || field.name}
                    {#if fieldOpenThreadCount(field.name) > 0}
                      <Badge variant="secondary" class="ml-2 text-[10px]">
                        {fieldOpenThreadCount(field.name)}
                      </Badge>
                    {/if}
                  </Button>
                {/each}
              </div>
            </Card.Content>
          </Card.Root>

          <ReviewThreadsPanel
            {collectionName}
            entryId={isNew ? "" : entryId}
            fields={visibleFields}
            activeLocale={currentLocale}
            disabled={isNew}
            reloadKey={reviewThreadReloadNonce}
            reviewPolicy={editorPolicy.review_policy}
            focusedFieldName={selectedReviewField}
            focusedThreadId={focusedReviewThreadId}
            entryCollaborators={entryCollaborators}
            focusedFieldCollaborators={selectedReviewFieldCollaborators()}
            focusedThreadCollaborators={focusedReviewThreadCollaborators()}
            preferredThreadFilter={reviewThreadFilterHint}
            selectionAnchor={activeReviewSelection}
            onclearselectionanchor={() => {
              if (selectedReviewField) {
                clearDocumentReviewSelection(selectedReviewField);
              }
            }}
            onthreadfocus={focusReviewThread}
            canapplysuggestion={canApplyReviewSuggestion}
            onapplysuggestion={applyReviewSuggestion}
            onapplyandresolve={applyAndResolveReviewSuggestion}
            onthreadschange={() => {
              if (!isNew && entryId) {
                void loadReviewState(entryId);
              }
            }}
            onthreadsloaded={(threads) => {
              reviewThreads = threads;
            }}
          />

          <!-- Translation status -->
          {#if localizationActive}
            <Card.Root>
              <Card.Header>
                <Card.Title class="flex items-center gap-2 text-sm">
                  <Languages class="size-4" />
                  Translations
                </Card.Title>
              </Card.Header>
              <Card.Content class="space-y-2">
                <div class="flex items-center gap-2 text-xs text-muted-foreground">
                  <span>Current:</span>
                  <Badge variant="outline">{getLocaleLabel(currentLocale)}</Badge>
                </div>
                <div class="rounded-md border bg-muted/30 p-3">
                  <div class="flex flex-wrap items-center gap-2">
                    <Badge variant={missingLocales.length === 0 && nonLiveTranslationCount === 0 ? "default" : "outline"}>
                      {translationProgressLabel}
                    </Badge>
                    {#if missingLocales.length > 0}
                      <Badge variant="outline">{missingLocales.length} missing</Badge>
                    {/if}
                    {#if nonLiveTranslationCount > 0}
                      <Badge variant="secondary">{nonLiveTranslationCount} not live</Badge>
                    {/if}
                    {#if translationCompletionPolicy !== "optional"}
                      <Badge variant={translationReadyForLive ? "default" : "outline"}>
                        {translationCompletionPolicy === "require_all_locales_live" ? "Live gate" : "Coverage gate"}
                      </Badge>
                    {/if}
                  </div>
                  <p class="mt-2 text-[11px] leading-5 text-muted-foreground">
                    {translationHealthMessage}
                  </p>
                </div>
                <div class="rounded-md border bg-muted/20 p-3 text-[11px] leading-5 text-muted-foreground">
                  <div class="flex flex-wrap items-center gap-2">
                    <span class="font-medium text-foreground">Field scope</span>
                    <Badge variant="default">{localizedFields.length} localized</Badge>
                    <Badge variant="secondary">{sharedFields.length} shared</Badge>
                  </div>
                  <p class="mt-2">
                    Shared fields always follow the {getLocaleLabel(defaultLocale)} locale. Translation compare focuses on localized fields so reviewers can spot real language drift quickly.
                  </p>
                </div>
                {#if currentLocale !== defaultLocale && baseLocaleTranslation}
                  <div class="rounded-md border bg-muted/20 p-3 text-[11px] leading-5 text-muted-foreground">
                    <div class="flex flex-wrap items-center gap-2">
                      <span class="font-medium text-foreground">Base locale</span>
                      <Badge variant="outline">{getLocaleLabel(defaultLocale)}</Badge>
                      <Badge variant={baseLocaleTranslation.status === "published" || baseLocaleTranslation.status === "scheduled" ? "default" : "secondary"}>
                        {translationStatusLabel(baseLocaleTranslation.status)}
                      </Badge>
                    </div>
                    <p class="mt-2">
                      Open or compare against the base locale before requesting review or sending this translation live.
                    </p>
                    <div class="mt-3 grid gap-2">
                      <Button
                        variant="outline"
                        size="sm"
                        class="w-full text-xs"
                        onclick={() => void openTranslationCompare(defaultLocale)}
                        disabled={loadingSideBySide}
                      >
                        <Columns2 class="mr-1 size-3" />
                        Compare with base locale
                      </Button>
                      <Button
                        variant="ghost"
                        size="sm"
                        class="w-full text-xs"
                        onclick={() => navigate(`/content/${collectionName}/${baseLocaleTranslation.entry_id}`)}
                      >
                        <Globe class="mr-1 size-3" />
                        Open base locale
                      </Button>
                    </div>
                  </div>
                {/if}
                <Separator />
                <div class="space-y-1.5">
                  {#each availableLocales.filter((l) => l.code !== currentLocale) as locale}
                    {@const tStatus = getTranslationStatus(locale.code)}
                    {@const translation = translations.find((t) => t.locale === locale.code)}
                    <div class="flex items-center justify-between text-xs">
                      <span class="flex items-center gap-1.5">
                        {locale.label}
                        <code class="text-[10px] text-muted-foreground">{locale.code}</code>
                      </span>
                      {#if tStatus === "translated"}
                        <Badge variant="default" class="text-[9px]">
                          <Check class="mr-0.5 size-2.5" />
                          Live
                        </Badge>
                      {:else if tStatus === "draft"}
                        <button
                          class="cursor-pointer"
                          onclick={() => {
                            if (translation) navigate(`/content/${collectionName}/${translation.entry_id}`);
                          }}
                        >
                          <Badge variant="secondary" class="text-[9px]">Draft</Badge>
                        </button>
                      {:else}
                        <button
                          class="cursor-pointer"
                          onclick={() => {
                            promptCreateTranslation(locale.code);
                          }}
                        >
                          <Badge variant="outline" class="text-[9px] text-orange-500">
                            <AlertCircle class="mr-0.5 size-2.5" />
                            Missing
                          </Badge>
                        </button>
                      {/if}
                    </div>
                  {/each}
                </div>
                {#if missingLocales.length > 0}
                  <Separator />
                  <div class="grid gap-2">
                    <Button
                      variant="outline"
                      size="sm"
                      class="w-full text-xs"
                      onclick={() => promptCreateTranslation(firstMissingTranslationLocale || missingLocales[0]?.code || "")}
                    >
                      <Plus class="mr-1 size-3" />
                      {firstMissingTranslationLocale ? `Create ${firstMissingTranslationLocale} translation` : "Create translation"}
                    </Button>
                    {#if firstDraftTranslation}
                      <Button
                        variant="ghost"
                        size="sm"
                        class="w-full text-xs"
                        onclick={() => navigate(`/content/${collectionName}/${firstDraftTranslation.entry_id}`)}
                      >
                        <Languages class="mr-1 size-3" />
                        Open draft translation
                      </Button>
                    {/if}
                  </div>
                {:else if firstDraftTranslation}
                  <Separator />
                  <Button
                    variant="outline"
                    size="sm"
                    class="w-full text-xs"
                    onclick={() => navigate(`/content/${collectionName}/${firstDraftTranslation.entry_id}`)}
                  >
                    <Languages class="mr-1 size-3" />
                    Open draft translation
                  </Button>
                {/if}
                {#if compareableTranslations.length > 0}
                  <Separator />
                  <Button
                    variant="outline"
                    size="sm"
                    class="w-full text-xs"
                    onclick={() => {
                      showSideBySide = true;
                      sideBySideLocale = baseLocaleTranslation?.locale && baseLocaleTranslation.locale !== currentLocale
                        ? baseLocaleTranslation.locale
                        : compareableTranslations[0]?.locale ?? "";
                    }}
                  >
                    <Columns2 class="mr-1 size-3" />
                    Compare with another locale
                  </Button>
                {/if}
              </Card.Content>
            </Card.Root>
          {/if}

          <!-- Version history -->
          <VersionHistory
            {collectionName}
            {entryId}
            currentVersion={entry.current_version}
            onrestored={() => void reloadFromServer()}
            oncompare={({ leftVersion, rightVersion }) => void openVersionCompare(leftVersion, rightVersion)}
          />
        {/if}
      </div>
      {/if}
    </div>
  {/if}
</div>

<!-- Delete dialog -->
<AlertDialog.Root bind:open={showDeleteDialog}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>Delete entry</AlertDialog.Title>
      <AlertDialog.Description>
        This action cannot be undone. The entry will be permanently deleted.
      </AlertDialog.Description>
    </AlertDialog.Header>
    <AlertDialog.Footer>
      <AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
      <AlertDialog.Action
        variant="destructive"
        onclick={handleDelete}
        disabled={deleting}
      >
        {deleting ? "Deleting..." : "Delete"}
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>

<AlertDialog.Root bind:open={showSharedDraftResetDialog}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>Reset shared draft</AlertDialog.Title>
      <AlertDialog.Description>
        {#if sharedDraftResetTargetField}
          This will replace the current collaborative draft for <span class="font-medium text-foreground">{sharedDraftResetTargetField.label}</span> with the last saved entry content and update your local field to match.
        {:else}
          This will replace the current collaborative draft with the last saved entry content.
        {/if}
      </AlertDialog.Description>
    </AlertDialog.Header>
    <AlertDialog.Footer>
      <AlertDialog.Cancel
        onclick={() => {
          showSharedDraftResetDialog = false;
          sharedDraftResetTargetField = null;
        }}
      >
        Cancel
      </AlertDialog.Cancel>
      <AlertDialog.Action
        variant="destructive"
        onclick={confirmSharedDraftReset}
        disabled={sharedDraftResetSubmitting}
      >
        {sharedDraftResetSubmitting ? "Resetting..." : "Reset shared draft"}
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>

<!-- Asset picker -->
<AssetPicker
  bind:open={assetPickerOpen}
  onselect={(asset) => {
    setField(assetPickerField, asset.id);
    assetPickerOpen = false;
  }}
/>

<!-- Relation picker -->
{#if relationPickerTarget}
  <RelationPicker
    bind:open={relationPickerOpen}
    targetCollection={relationPickerTarget}
    selected={(() => {
      const field = fields.find((item) => item.name === relationPickerField);
      if (!field) return [];
      return relationValues(field);
    })()}
    multiple={(() => {
      const field = fields.find((item) => item.name === relationPickerField);
      return field ? relationAllowsMultiple(field) : false;
    })()}
    onchange={(ids) => {
      const field = fields.find((item) => item.name === relationPickerField);
      if (!field) return;
      setField(relationPickerField, relationAllowsMultiple(field) ? ids : (ids[0] ?? ""));
    }}
  />
{/if}

<!-- Create Translation dialog -->
<Dialog.Root bind:open={showTranslateDialog}>
  <Dialog.Content class="sm:max-w-md">
    <Dialog.Header>
      <Dialog.Title>Create translation</Dialog.Title>
      <Dialog.Description>
        Create a new translation for this entry
      </Dialog.Description>
    </Dialog.Header>
    <div class="space-y-4">
      <div class="space-y-2">
        <label for="translate-locale" class="text-sm font-medium">
          Target language
        </label>
        <Select.Root
          type="single"
          value={translateTargetLocale}
          onValueChange={(v) => {
            if (v) translateTargetLocale = v;
          }}
        >
          <Select.Trigger class="w-full">
            {translateTargetLocale
              ? getLocaleLabel(translateTargetLocale)
              : "Select language"}
          </Select.Trigger>
          <Select.Content>
            {#each missingLocales as locale}
              <Select.Item value={locale.code}>
                {locale.label}
                <span class="ml-1 text-muted-foreground">({locale.code})</span>
              </Select.Item>
            {/each}
          </Select.Content>
        </Select.Root>
      </div>

      <label class="flex items-center justify-between">
        <div>
          <p class="text-sm font-medium">Copy source content</p>
          <p class="text-xs text-muted-foreground">
            Pre-fill the translation with the current entry's content
          </p>
        </div>
        <Switch
          checked={translateCopySource}
          onCheckedChange={(v) => (translateCopySource = v)}
        />
      </label>

      {#if translateTargetLocale && RTL_LOCALES.has(translateTargetLocale)}
        <div class="rounded-lg border border-orange-200 bg-orange-50 p-3 dark:border-orange-900 dark:bg-orange-950/30">
          <p class="text-xs text-orange-700 dark:text-orange-300">
            <Languages class="mb-0.5 mr-1 inline size-3" />
            {getLocaleLabel(translateTargetLocale)} uses right-to-left (RTL) text direction.
            The editor will adapt accordingly.
          </p>
        </div>
      {/if}
    </div>
    <Dialog.Footer>
      <Button
        variant="outline"
        onclick={() => (showTranslateDialog = false)}
      >
        Cancel
      </Button>
      <Button
        onclick={createTranslation}
        disabled={!translateTargetLocale || creatingTranslation}
      >
        {#if creatingTranslation}
          <Loader2 class="mr-2 size-4 animate-spin" />
          Creating...
        {:else}
          <Globe class="mr-2 size-4" />
          Create translation
        {/if}
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

<Dialog.Root bind:open={showContributionDecisionDialog}>
  <Dialog.Content class="sm:max-w-lg">
    <Dialog.Header>
      <Dialog.Title>{contributionDecisionLabel(pendingContributionDecision)}</Dialog.Title>
      <Dialog.Description>
        {contributionDecisionDescription(pendingContributionDecision)}
      </Dialog.Description>
    </Dialog.Header>
    <div class="space-y-3">
      <label class="space-y-2">
        <span class="text-sm font-medium">Contribution note</span>
        <textarea
          class="min-h-28 w-full rounded-md border bg-background px-3 py-2 text-sm outline-none ring-offset-background placeholder:text-muted-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
          bind:value={contributionDecisionNote}
          maxlength="2000"
          placeholder="Add context for this contribution decision"
        ></textarea>
      </label>
      <p class="text-xs text-muted-foreground">
        {contributionDecisionNote.trim().length}/2000 characters
      </p>
      {#if contributionDecisionNoteRequired(pendingContributionDecision)}
        <p class="text-xs text-orange-600 dark:text-orange-400">
          A contribution note is required when rejecting a contribution.
        </p>
      {/if}
    </div>
    <Dialog.Footer>
      <Button
        variant="outline"
        onclick={() => {
          showContributionDecisionDialog = false;
          pendingContributionDecision = null;
          contributionDecisionNote = "";
        }}
        disabled={contributionStateMutating}
      >
        Cancel
      </Button>
      <Button
        onclick={() => pendingContributionDecision && void updateEntryContributionState(pendingContributionDecision)}
        disabled={contributionStateMutating || !pendingContributionDecision || (contributionDecisionNoteRequired(pendingContributionDecision) && !contributionDecisionNote.trim())}
      >
        {#if contributionStateMutating}
          <Loader2 class="mr-2 size-4 animate-spin" />
        {/if}
        {contributionDecisionLabel(pendingContributionDecision)}
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

<Dialog.Root bind:open={showReviewDecisionDialog}>
  <Dialog.Content class="sm:max-w-lg">
    <Dialog.Header>
      <Dialog.Title>{reviewDecisionLabel(pendingReviewDecision)}</Dialog.Title>
      <Dialog.Description>
        {reviewDecisionDescription(pendingReviewDecision)}
      </Dialog.Description>
    </Dialog.Header>
    <div class="space-y-3">
      <label class="space-y-2">
        <span class="text-sm font-medium">Review note</span>
        <textarea
          class="min-h-28 w-full rounded-md border bg-background px-3 py-2 text-sm outline-none ring-offset-background placeholder:text-muted-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
          bind:value={reviewDecisionNote}
          maxlength="2000"
          placeholder="Add context for this review decision"
        ></textarea>
      </label>
      <p class="text-xs text-muted-foreground">
        {reviewDecisionNote.trim().length}/2000 characters
      </p>
      {#if reviewDecisionNoteRequired(pendingReviewDecision)}
        <p class="text-xs text-orange-600 dark:text-orange-400">
          A review note is required when requesting changes.
        </p>
      {/if}
    </div>
    <Dialog.Footer>
      <Button
        variant="outline"
        onclick={() => {
          showReviewDecisionDialog = false;
          pendingReviewDecision = null;
          reviewDecisionNote = "";
        }}
        disabled={reviewStateMutating}
      >
        Cancel
      </Button>
      <Button
        onclick={() => pendingReviewDecision && void updateEntryReviewState(pendingReviewDecision)}
        disabled={reviewStateMutating || !pendingReviewDecision || (reviewDecisionNoteRequired(pendingReviewDecision) && !reviewDecisionNote.trim())}
      >
        {#if reviewStateMutating}
          <Loader2 class="mr-2 size-4 animate-spin" />
        {/if}
        {reviewDecisionLabel(pendingReviewDecision)}
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

<Dialog.Root bind:open={showReviewerDialog}>
  <Dialog.Content class="sm:max-w-lg">
    <Dialog.Header>
      <Dialog.Title>Reviewers</Dialog.Title>
      <Dialog.Description>
        Assign people who should own review for this entry.
      </Dialog.Description>
    </Dialog.Header>
    <div class="max-h-[55vh] space-y-3 overflow-y-auto">
      {#if reviewParticipantsLoading}
        <div class="flex items-center justify-center py-8">
          <Loader2 class="size-4 animate-spin text-muted-foreground" />
        </div>
      {:else if reviewParticipants.length === 0}
        <div class="rounded-lg border border-dashed p-4 text-sm text-muted-foreground">
          No eligible reviewers are available for this collection yet.
        </div>
      {:else}
        {#each reviewParticipants as reviewer}
          <label class="flex items-start gap-3 rounded-lg border p-3">
            <Checkbox
              checked={selectedReviewerIds.includes(reviewer.user_id)}
              onCheckedChange={(checked) => toggleReviewerSelection(reviewer.user_id, Boolean(checked))}
            />
            <div class="min-w-0 flex-1">
              <div class="flex flex-wrap items-center gap-2">
                <p class="truncate text-sm font-medium">
                  {reviewer.name || reviewer.email || reviewer.user_id}
                </p>
                {#if reviewer.is_current}
                  <Badge variant="secondary">You</Badge>
                {/if}
                {#if reviewer.can_approve}
                  <Badge variant="default">Can approve</Badge>
                {:else if reviewer.can_review}
                  <Badge variant="outline">Can review</Badge>
                {/if}
              </div>
              <p class="text-xs text-muted-foreground">
                {reviewer.email} • {reviewer.role}
              </p>
            </div>
          </label>
        {/each}
      {/if}
    </div>
    <Dialog.Footer>
      <Button variant="outline" onclick={() => (showReviewerDialog = false)} disabled={reviewAssigneesMutating}>
        Cancel
      </Button>
      <Button onclick={() => void saveReviewAssignees()} disabled={reviewAssigneesMutating || reviewParticipantsLoading}>
        {#if reviewAssigneesMutating}
          <Loader2 class="mr-2 size-4 animate-spin" />
        {/if}
        Save reviewers
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

<!-- Translation comparison picker -->
<Dialog.Root bind:open={showSideBySide}>
  <Dialog.Content class="max-h-[calc(100vh-2rem)] overflow-y-auto sm:max-w-2xl">
    <Dialog.Header>
      <Dialog.Title>Compare translations</Dialog.Title>
      <Dialog.Description>
        Choose another locale to compare against the current draft. The compare surface will focus on localized fields.
      </Dialog.Description>
    </Dialog.Header>
    <div class="space-y-4">
      <div class="rounded-lg border bg-muted/30 p-3 text-sm">
        <div class="flex flex-wrap items-center gap-2">
          <span class="font-medium">Current draft</span>
          <Badge variant="default">{getLocaleLabel(currentLocale)}</Badge>
          <Badge variant="outline">{localizedFields.length} localized fields</Badge>
        </div>
      </div>

      <div class="space-y-2">
        <span class="text-xs font-medium uppercase tracking-wide text-muted-foreground">Compare against</span>
        <div>
          <Select.Root
            type="single"
            value={sideBySideLocale}
            onValueChange={(v) => {
              if (v) {
                sideBySideLocale = v;
              }
            }}
          >
            <Select.Trigger class="w-full">
              {sideBySideLocale ? getLocaleLabel(sideBySideLocale) : "Select locale"}
            </Select.Trigger>
            <Select.Content>
              {#each compareableTranslations as t}
                <Select.Item value={t.locale}>
                  {getLocaleLabel(t.locale)}
                  <span class="ml-1 text-muted-foreground">({t.locale})</span>
                </Select.Item>
              {/each}
            </Select.Content>
          </Select.Root>
        </div>
      </div>

      {#if !localizationActive}
        <p class="py-8 text-center text-sm text-muted-foreground">
          Localization is not active for this collection right now. Re-enable it at the space and collection levels to compare translations here.
        </p>
      {:else if localizedFields.length === 0}
        <p class="py-8 text-center text-sm text-muted-foreground">
          No localizable fields defined. Mark fields as "Localizable" in the schema builder.
        </p>
      {:else if compareableTranslations.length === 0}
        <p class="py-8 text-center text-sm text-muted-foreground">
          There are no other translations available yet for comparison.
        </p>
      {:else}
        <div class="space-y-2">
          {#each compareableTranslations as translation}
            <button
              type="button"
              class={`flex w-full items-center justify-between rounded-lg border px-3 py-2 text-left transition-colors hover:bg-muted/30 ${sideBySideLocale === translation.locale ? "border-primary bg-primary/5" : ""}`}
              onclick={() => {
                sideBySideLocale = translation.locale;
              }}
            >
              <span class="flex items-center gap-2">
                <span class="font-medium">{getLocaleLabel(translation.locale)}</span>
                <code class="text-[10px] text-muted-foreground">{translation.locale}</code>
              </span>
              <Badge variant={translation.status === "published" || translation.status === "scheduled" ? "default" : "secondary"}>
                {translationStatusLabel(translation.status)}
              </Badge>
            </button>
          {/each}
        </div>
      {/if}
    </div>
    <Dialog.Footer>
      <Button variant="outline" onclick={() => (showSideBySide = false)}>
        Close
      </Button>
      {#if sideBySideLocale}
        {@const translation = compareableTranslations.find((t) => t.locale === sideBySideLocale)}
        {#if translation}
          <Button
            onclick={() => void openTranslationCompare(sideBySideLocale)}
            disabled={loadingSideBySide}
          >
            {#if loadingSideBySide}
              <Loader2 class="mr-2 size-3 animate-spin" />
            {:else}
              <Columns2 class="mr-2 size-3" />
            {/if}
            Compare with {getLocaleLabel(sideBySideLocale)}
          </Button>
        {/if}
      {/if}
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

<!-- Takeover Confirmation Dialog -->
<AlertDialog.Root bind:open={showTakeoverConfirm}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>Take over editing?</AlertDialog.Title>
      <AlertDialog.Description>
        {leaseBlockedBy?.user_name ?? "Another user"} is currently editing this entry. Taking over will lock them out and they may lose unsaved changes.
      </AlertDialog.Description>
    </AlertDialog.Header>
    <AlertDialog.Footer>
      <AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
      <AlertDialog.Action onclick={takeoverEditing} disabled={!canOverrideLocks}>
        Take over
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>
