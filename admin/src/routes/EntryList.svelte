<script lang="ts">
  import { tick } from "svelte";
  import { app } from "$lib/stores/app.svelte";
  import { auth } from "$lib/stores/auth.svelte";
  import { collaboration } from "$lib/stores/collaboration.svelte";
  import { navigate } from "$lib/router";
  import { toast } from "$lib/stores/toast.svelte";
  import { ApiError } from "$lib/api/client";
  import type { ExtensionBlockType } from "$lib/api/extensions";
  import { extensionsApi } from "$lib/api/extensions";
  import {
    contentApi,
    type Entry,
    type EntryContributionState,
    type EntryEditingState,
    type EntryReviewState,
    type ListEntriesParams,
    type ReviewParticipant,
    type ReviewThreadTargetSummary,
  } from "$lib/api/content";
  import type { PresenceUser } from "$lib/api/collaboration";
  import {
    collaborationActivityLabel,
    collaborationActivityMode,
    collaborationEntryHref,
    leadCollaborator,
  } from "$lib/collaboration/presence";
  import {
    canCreateCollectionEntries,
    canDeleteCollectionEntries,
    canUpdateCollectionEntries,
  } from "$lib/access";
  import { spacesApi, type Collection, type CollectionField, type SiteSettings } from "$lib/api/spaces";
  import { documentExtensionCompatibilitySummary } from "$lib/editor/document-compatibility";
  import {
    contributionMergeSummaryLabel,
    workflowAgingLabel,
    workflowAgingTone,
    workflowGovernanceHeadline,
  } from "$lib/components/entries/entry-editor-governance-utils";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import * as Table from "$lib/components/ui/table";
  import * as Select from "$lib/components/ui/select";
  import * as DropdownMenu from "$lib/components/ui/dropdown-menu";
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
  import * as Sheet from "$lib/components/ui/sheet";
  import {
    Plus,
    Search,
    LayoutGrid,
    List,
    Table2,
    MoreHorizontal,
    Pencil,
    Trash2,
    ArrowUpDown,
    ChevronLeft,
    ChevronRight,
    FileText,
    Loader2,
    Globe,
    Check,
    AlertCircle,
    Filter,
    X,
    Columns3,
    Calendar,
    GripVertical,
    Save,
    Bookmark,
    Eye,
    Settings,
    RefreshCw,
    Sparkles,
    Rocket,
    Lock,
    Languages,
  } from "@lucide/svelte";
  import * as Dialog from "$lib/components/ui/dialog";
  import * as Switch from "$lib/components/ui/switch";

  let { collectionName = "" }: { collectionName: string } = $props();

  type ViewMode = "table" | "list" | "grid" | "kanban" | "calendar";
  type ReviewQueueFilter =
    | "all"
    | "needs_my_approval"
    | "requested_by_me"
    | "awaiting_other_approvals"
    | "blocked_by_open_threads"
    | "pending_suggestions"
    | "applied_suggestions"
    | "needs_my_changes"
    | "ready_to_publish"
    | "overdue_review"
    | "escalated_review";
  type ContributionQueueFilter =
    | "all"
    | "needs_triage"
    | "submitted_by_me"
    | "rejected_for_me"
    | "stale_triage"
    | "escalated_triage";
  type EditingQueueFilter =
    | "all"
    | "active"
    | "editing_by_me"
    | "locked_by_others"
    | "shared_drafts"
    | "recovery_recommended";
  type TranslationQueueFilter =
    | "all"
    | "missing_locales"
    | "unpublished_translations"
    | "fully_translated";

  let collection = $state<Collection | null>(null);
  let extensionBlockTypes = $state<ExtensionBlockType[]>([]);
  let entries: Entry[] = $state([]);
  let total = $state(0);
  let loading = $state(true);
  let viewMode: ViewMode = $state("table");
  let searchQuery = $state("");
  let searchTimeout: ReturnType<typeof setTimeout> | undefined;
  let currentStatus = $state("all");
  let currentContributionState = $state<"all" | EntryContributionState["status"]>("all");
  let currentReviewState = $state<"all" | EntryReviewState["status"]>("all");
  let currentReviewAssignee = $state<"all" | "me">("all");
  let currentReviewQueue = $state<ReviewQueueFilter>("all");
  let currentContributionQueue = $state<ContributionQueueFilter>("all");
  let currentEditingQueue = $state<EditingQueueFilter>("all");
  let currentTranslationQueue = $state<TranslationQueueFilter>("all");
  let sortField = $state("");
  let sortOrder: "asc" | "desc" = $state("desc");
  let page = $state(1);
  let limit = $state(20);
  let reviewQueueSummaryLoading = $state(false);
  let reviewQueueSummary = $state<Record<Exclude<ReviewQueueFilter, "all">, number>>({
    needs_my_approval: 0,
    requested_by_me: 0,
    awaiting_other_approvals: 0,
    blocked_by_open_threads: 0,
    pending_suggestions: 0,
    applied_suggestions: 0,
    needs_my_changes: 0,
    ready_to_publish: 0,
    overdue_review: 0,
    escalated_review: 0,
  });
  let contributionQueueSummaryLoading = $state(false);
  let contributionQueueSummary = $state<Record<Exclude<ContributionQueueFilter, "all">, number>>({
    needs_triage: 0,
    submitted_by_me: 0,
    rejected_for_me: 0,
    stale_triage: 0,
    escalated_triage: 0,
  });
  let editingQueueSummaryLoading = $state(false);
  let editingQueueSummary = $state<Record<Exclude<EditingQueueFilter, "all">, number>>({
    active: 0,
    editing_by_me: 0,
    locked_by_others: 0,
    shared_drafts: 0,
    recovery_recommended: 0,
  });
  let translationQueueSummaryLoading = $state(false);
  let translationQueueSummary = $state<Record<Exclude<TranslationQueueFilter, "all">, number>>({
    missing_locales: 0,
    unpublished_translations: 0,
    fully_translated: 0,
  });

  // Delete confirmation
  let deleteTarget: Entry | null = $state(null);
  let showDeleteDialog = $state(false);
  let deleting = $state(false);

  // Field filters
  let fieldFilters = $state<Record<string, string>>({});
  let showFiltersPanel = $state(false);
  let showWorkflowInsights = $state(false);

  // Bulk selection
  let selectedIds: Set<string> = $state(new Set());
  let bulkDeleting = $state(false);
  let bulkPublishing = $state(false);
  let bulkScheduling = $state(false);
  let bulkUnscheduling = $state(false);
  let showReviewDecisionDialog = $state(false);
  let showContributionDecisionDialog = $state(false);
  let pendingReviewEntries = $state<Entry[]>([]);
  let pendingReviewStatus = $state<EntryReviewState["status"] | null>(null);
  let pendingContributionEntries = $state<Entry[]>([]);
  let pendingContributionStatus = $state<EntryContributionState["status"] | null>(null);
  let reviewDecisionNote = $state("");
  let contributionDecisionNote = $state("");
  let contributionStateMutating = $state(false);
  let showScheduleDialog = $state(false);
  let pendingScheduleEntries = $state<Entry[]>([]);
  let scheduleAt = $state("");
  let reviewParticipants = $state<ReviewParticipant[]>([]);
  let reviewParticipantsLoading = $state(false);
  let reviewAssigneesMutating = $state(false);
  let showReviewerDialog = $state(false);
  let pendingReviewerEntries = $state<Entry[]>([]);
  let selectedReviewerIds = $state<string[]>([]);

  // Localization
  let localizationEnabled = $state(false);
  let availableLocales = $state<{ code: string; label: string; direction?: "ltr" | "rtl" }[]>([]);
  let defaultLocale = $state("en");
  let activeLocale = $state("");
  let collectionLocalized = $derived(collection?.schema?.localized ?? false);
  let localizationActive = $derived(
    localizationEnabled && collectionLocalized && availableLocales.length > 1,
  );
  let selectedCount = $derived(selectedIds.size);
  let selectedEntries = $derived(entries.filter((entry) => selectedIds.has(entry.id)));
  let hasActiveFilters = $derived(
    currentStatus !== "all" ||
    currentContributionState !== "all" ||
    currentReviewState !== "all" ||
    currentReviewAssignee !== "all" ||
    currentReviewQueue !== "all" ||
    currentContributionQueue !== "all" ||
    currentEditingQueue !== "all" ||
    currentTranslationQueue !== "all" ||
    searchQuery.trim() !== "" ||
    Object.keys(fieldFilters).length > 0 ||
    (localizationActive && activeLocale !== defaultLocale),
  );

  let totalPages = $derived(Math.ceil(total / limit));
  let canReviewEntries = $derived(Boolean(app.currentSpace?.capabilities?.review_entries));
  let canApproveEntries = $derived(Boolean(app.currentSpace?.capabilities?.approve_entries));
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
  let canPublishEntries = $derived(Boolean(app.currentSpace?.capabilities?.publish_entries));
  let canScheduleEntries = $derived(Boolean(app.currentSpace?.capabilities?.schedule_entries));
  let canOverrideLocks = $derived(Boolean(app.currentSpace?.capabilities?.override_locks));
  let canSendLive = $derived(canPublishEntries || canScheduleEntries);
  let canManageReviewAssignments = $derived(canReviewEntries || canApproveEntries);
  let localizedRichFields = $derived(
    (collection?.schema?.fields ?? []).filter((field) =>
      (field.type === "document" || field.type === "blocks") && field.localized,
    ),
  );
  let contributionMode = $derived(collection?.settings?.editor?.contribution_mode ?? "closed");
  let contributionEnabled = $derived(contributionMode !== "closed");
  let canStartContribution = $derived(contributionEnabled && canSubmitContributions);
  let canStartEntryFlow = $derived(canCreateEntries || canStartContribution);
  let reviewPolicyRequired = $derived(collection?.settings?.editor?.review_policy === "required");
  let selfApprovalPolicy = $derived(collection?.settings?.editor?.self_approval_policy ?? "allow");
  let reviewAssignmentPolicy = $derived(collection?.settings?.editor?.review_assignment_policy ?? "optional");
  let requiredApprovals = $derived(collection?.settings?.editor?.required_approvals ?? 1);
  let translationCompletionPolicy = $derived(
    collection?.settings?.editor?.translation_completion_policy ?? "optional",
  );
  let currentRoleName = $derived((app.currentSpace?.role ?? "").trim().toLowerCase());

  let schemaFields = $derived<CollectionField[]>(
    collection?.schema?.fields ?? [],
  );

  let filterableFields = $derived(
    schemaFields.filter(
      (f) =>
        f.type === "text" ||
        f.type === "boolean" ||
        f.type === "number" ||
        f.type === "date",
    ),
  );

  let titleField = $derived(
    schemaFields.find(
      (f) => f.name === "title" || f.name === "name",
    )?.name ?? schemaFields[0]?.name,
  );

  let visibleFields = $derived(schemaFields.slice(0, 4));
  let entryTableScroller = $state<HTMLDivElement | null>(null);
  let entryTableElement = $state<HTMLTableElement | null>(null);
  let entryTableMeasureHeaderRow = $state<HTMLTableRowElement | null>(null);
  let entryTableColumnWidths = $state<number[]>([]);
  let entryTableScrollLeft = $state(0);
  let entryTableStatusColumnIndex = $derived(visibleFields.length + 1);
  let entryTableViewsColumnIndex = $derived(visibleFields.length + 2);
  let entryTableTranslationsColumnIndex = $derived(localizationActive ? visibleFields.length + 3 : -1);
  let entryTableUpdatedColumnIndex = $derived(visibleFields.length + (localizationActive ? 4 : 3));
  let entryTableActionsColumnIndex = $derived(visibleFields.length + (localizationActive ? 5 : 4));

  $effect(() => {
    if (viewMode !== "table") return;
    visibleFields.length;
    localizationActive;
    entries.length;

    const table = entryTableElement;
    const measureRow = entryTableMeasureHeaderRow;
    if (!table || !measureRow) return;

    let cancelled = false;

    const syncWidths = () => {
      if (cancelled) return;
      entryTableColumnWidths = Array.from(measureRow.querySelectorAll("th")).map((cell) =>
        Math.ceil(cell.getBoundingClientRect().width),
      );
    };

    void tick().then(syncWidths);

    if (typeof ResizeObserver === "undefined") {
      return () => {
        cancelled = true;
      };
    }

    const observer = new ResizeObserver(() => syncWidths());
    observer.observe(table);

    return () => {
      cancelled = true;
      observer.disconnect();
    };
  });

  let collectionStatuses = $derived([
    { value: "all", label: "All" },
    { value: "draft", label: "Draft" },
    { value: "scheduled", label: "Scheduled" },
    { value: "published", label: "Published" },
    { value: "archived", label: "Archived" },
    ...((collection?.settings?.additional_statuses ?? []).map((status) => ({
      value: status.value,
      label: status.label,
    }))),
  ]);

  const REVIEW_STATE_OPTIONS = [
    { value: "all", label: "All reviews" },
    { value: "drafting", label: "Drafting" },
    { value: "in_review", label: "In review" },
    { value: "approved", label: "Approved" },
    { value: "changes_requested", label: "Changes requested" },
  ] as const;
  const CONTRIBUTION_STATE_OPTIONS = [
    { value: "all", label: "All contributions" },
    { value: "proposed", label: "Proposed" },
    { value: "accepted", label: "Accepted" },
    { value: "rejected", label: "Rejected" },
  ] as const;
  const REVIEW_ASSIGNEE_OPTIONS = [
    { value: "all", label: "All reviewers" },
    { value: "me", label: "Assigned to me" },
  ] as const;
  let contributionQueueOptions = $derived.by(() => {
    const options: Array<{ value: ContributionQueueFilter; label: string }> = [
      { value: "all", label: "All contribution queues" },
    ];
    if (contributionEnabled && canManageContributions) {
      options.push({ value: "needs_triage", label: "Needs triage" });
      options.push({ value: "stale_triage", label: "Stale triage" });
      options.push({ value: "escalated_triage", label: "Escalated triage" });
    }
    if (contributionEnabled && (canSubmitContributions || canManageContributions)) {
      options.push({ value: "submitted_by_me", label: "Submitted by me" });
      options.push({ value: "rejected_for_me", label: "Rejected for me" });
    }
    return options;
  });
  let translationQueueOptions = $derived.by(() => {
    if (!localizationActive) {
      return [{ value: "all", label: "All translation states" }] as Array<{ value: TranslationQueueFilter; label: string }>;
    }
    return [
      { value: "all", label: "All translation states" },
      { value: "missing_locales", label: "Missing locales" },
      { value: "unpublished_translations", label: "Unpublished translations" },
      { value: "fully_translated", label: "Fully translated" },
    ] as Array<{ value: TranslationQueueFilter; label: string }>;
  });
  let editingQueueOptions = $derived.by(() => {
    const options: Array<{ value: EditingQueueFilter; label: string }> = [
      { value: "all", label: "All editing states" },
      { value: "active", label: "Active edits" },
      { value: "shared_drafts", label: "Shared drafts" },
      { value: "recovery_recommended", label: "Recovery candidates" },
    ];
    if (auth.user?.id) {
      options.push({ value: "editing_by_me", label: "Editing by me" });
      options.push({ value: "locked_by_others", label: "Locked by others" });
    }
    return options;
  });
  let reviewQueueOptions = $derived.by(() => {
    const options: Array<{ value: ReviewQueueFilter; label: string }> = [
      { value: "all", label: "All queues" },
    ];
    if (canApproveEntries) {
      options.push({ value: "needs_my_approval", label: "Needs your approval" });
      options.push({ value: "awaiting_other_approvals", label: "Awaiting others" });
    }
    if (canReviewEntries) {
      options.push({ value: "requested_by_me", label: "Requested by me" });
      options.push({ value: "blocked_by_open_threads", label: "Blocked by open threads" });
      options.push({ value: "pending_suggestions", label: "Pending suggestions" });
      options.push({ value: "applied_suggestions", label: "Applied suggestions" });
      options.push({ value: "overdue_review", label: "Overdue review" });
      options.push({ value: "escalated_review", label: "Escalated review" });
    }
    if (canUpdateEntries) {
      options.push({ value: "needs_my_changes", label: "Needs your changes" });
    }
    if (canSendLive) {
      options.push({
        value: "ready_to_publish",
        label: canPublishEntries && canScheduleEntries
          ? "Ready for live"
          : canScheduleEntries && !canPublishEntries
            ? "Ready to schedule"
            : "Ready to publish",
      });
    }
    return options;
  });
  let reviewQueueCards = $derived.by(() => {
    const cards: Array<{
      key: Exclude<ReviewQueueFilter, "all">;
      label: string;
      description: string;
      count: number;
      tone: "default" | "secondary" | "outline";
      icon: typeof Check;
    }> = [];
    if (canApproveEntries) {
      cards.push({
        key: "needs_my_approval",
        label: "Needs your approval",
        description: "Entries you can approve right now",
        count: reviewQueueSummary.needs_my_approval,
        tone: "default",
        icon: Check,
      });
      cards.push({
        key: "awaiting_other_approvals",
        label: "Awaiting others",
        description: "Entries you've already approved that still need reviewers",
        count: reviewQueueSummary.awaiting_other_approvals,
        tone: "outline",
        icon: Loader2,
      });
    }
    if (canReviewEntries) {
      cards.push({
        key: "requested_by_me",
        label: "Requested by me",
        description: "Reviews you kicked off that are still in flight",
        count: reviewQueueSummary.requested_by_me,
        tone: "secondary",
        icon: Bookmark,
      });
      cards.push({
        key: "blocked_by_open_threads",
        label: "Blocked by open threads",
        description: "Entries stalled behind unresolved review feedback",
        count: reviewQueueSummary.blocked_by_open_threads,
        tone: "secondary",
        icon: AlertCircle,
      });
      cards.push({
        key: "pending_suggestions",
        label: "Pending suggestions",
        description: "Open suggestions that still need to be applied or reviewed in the draft",
        count: reviewQueueSummary.pending_suggestions,
        tone: "secondary",
        icon: Sparkles,
      });
      cards.push({
        key: "applied_suggestions",
        label: "Applied suggestions",
        description: "Open suggestions already applied in drafts but still awaiting review closure",
        count: reviewQueueSummary.applied_suggestions,
        tone: "outline",
        icon: Sparkles,
      });
      cards.push({
        key: "overdue_review",
        label: "Overdue review",
        description: "Reviews or requested changes that have slipped past the workflow target",
        count: reviewQueueSummary.overdue_review,
        tone: "secondary",
        icon: AlertCircle,
      });
      cards.push({
        key: "escalated_review",
        label: "Escalated review",
        description: "Reviews that have aged past the escalation window and need active follow-up",
        count: reviewQueueSummary.escalated_review,
        tone: "outline",
        icon: AlertCircle,
      });
    }
    if (canUpdateEntries) {
      cards.push({
        key: "needs_my_changes",
        label: "Needs your changes",
        description: "Entries returned to you with requested changes",
        count: reviewQueueSummary.needs_my_changes,
        tone: "secondary",
        icon: Pencil,
      });
    }
    if (canSendLive) {
      cards.push({
        key: "ready_to_publish",
        label: canPublishEntries && canScheduleEntries
          ? "Ready for live"
          : canScheduleEntries && !canPublishEntries
            ? "Ready to schedule"
            : "Ready to publish",
        description: translationCompletionPolicy === "optional"
          ? canPublishEntries && canScheduleEntries
            ? "Approved entries with no open review blockers, ready to publish or schedule"
            : canScheduleEntries && !canPublishEntries
              ? "Approved entries with no open review blockers, ready to schedule"
              : "Approved entries with no open review blockers"
          : canPublishEntries && canScheduleEntries
            ? "Entries that satisfy review, contribution, and locale completion gates for live release"
            : canScheduleEntries && !canPublishEntries
              ? "Entries that satisfy review, contribution, and locale completion gates for scheduling"
              : "Entries that satisfy review, contribution, and locale completion gates",
        count: reviewQueueSummary.ready_to_publish,
        tone: "default",
        icon: Rocket,
      });
    }
    return cards;
  });
  let contributionQueueCards = $derived.by(() => {
    const cards: Array<{
      key: Exclude<ContributionQueueFilter, "all">;
      label: string;
      description: string;
      count: number;
      tone: "default" | "secondary" | "outline";
      icon: typeof Check;
    }> = [];
    if (!contributionEnabled) return cards;
    if (canManageContributions) {
      cards.push({
        key: "needs_triage",
        label: "Needs triage",
        description: "Incoming proposals that still need an accept or reject decision",
        count: contributionQueueSummary.needs_triage,
        tone: "default",
        icon: Sparkles,
      });
    }
    if (canSubmitContributions || canManageContributions) {
      cards.push({
        key: "submitted_by_me",
        label: "Submitted by me",
        description: "Contributions you have in flight",
        count: contributionQueueSummary.submitted_by_me,
        tone: "secondary",
        icon: Bookmark,
      });
      cards.push({
        key: "rejected_for_me",
        label: "Rejected for me",
        description: "Contributions returned with rejection notes for another pass",
        count: contributionQueueSummary.rejected_for_me,
        tone: "outline",
        icon: AlertCircle,
      });
      if (canManageContributions) {
        cards.push({
          key: "stale_triage",
          label: "Stale triage",
          description: "Proposals that are drifting past the triage target",
          count: contributionQueueSummary.stale_triage,
          tone: "secondary",
          icon: AlertCircle,
        });
        cards.push({
          key: "escalated_triage",
          label: "Escalated triage",
          description: "Proposals that have crossed the escalation window and need a decision now",
          count: contributionQueueSummary.escalated_triage,
          tone: "outline",
          icon: AlertCircle,
        });
      }
    }
    return cards;
  });
  let collaborationCards = $derived.by(() => {
    const cards: Array<{
      key: Exclude<EditingQueueFilter, "all">;
      label: string;
      description: string;
      count: number;
      tone: "default" | "secondary" | "outline";
      icon: typeof Lock;
    }> = [
      {
        key: "active",
        label: "Active edits",
        description: "Entries in this collection with a live editing lease",
        count: editingQueueSummary.active,
        tone: "secondary",
        icon: Pencil,
      },
      {
        key: "shared_drafts",
        label: "Shared drafts",
        description: "Entries with persisted collaborative draft state",
        count: editingQueueSummary.shared_drafts,
        tone: "default",
        icon: Sparkles,
      },
      {
        key: "recovery_recommended",
        label: "Recovery candidates",
        description: "Entries where persisted shared drafts should be inspected against current CRDT health",
        count: editingQueueSummary.recovery_recommended,
        tone: "outline",
        icon: RefreshCw,
      },
    ];
    if (auth.user?.id) {
      cards.push({
        key: "locked_by_others",
        label: "Locked by others",
        description: "Entries currently blocked by another editor",
        count: editingQueueSummary.locked_by_others,
        tone: "outline",
        icon: Lock,
      });
      cards.push({
        key: "editing_by_me",
        label: "Your sessions",
        description: "Entries where you currently hold the active lease",
        count: editingQueueSummary.editing_by_me,
        tone: "default",
        icon: Bookmark,
      });
    }
    return cards;
  });
  let documentSessionCards = $derived.by(() => {
    const sessions = collaboration.sessionsForCollection(collectionName);
    const mySessions = sessions.filter((session) => session.users.some((user) => user.id === auth.user?.id));
    const reviewSessions = sessions.filter((session) => collaborationActivityMode(leadCollaborator(session.users) ?? session.users[0]) === "review");
    const compareSessions = sessions.filter((session) => collaborationActivityMode(leadCollaborator(session.users) ?? session.users[0]) === "compare");
    const sourceSessions = sessions.filter((session) => collaborationActivityMode(leadCollaborator(session.users) ?? session.users[0]) === "source");
    const multiEditorSessions = sessions.filter((session) => session.shared || session.users.length > 1);
    return [
      {
        label: "Live document sessions",
        description: "Active document-field sessions in this collection right now",
        count: sessions.length,
        filter: "all",
      },
      {
        label: "Your doc sessions",
        description: "Document sessions you are currently in",
        count: mySessions.length,
        filter: "all",
      },
      {
        label: "Review sessions",
        description: "Active review-thread and review-field collaboration right now",
        count: reviewSessions.length,
        filter: "review",
      },
      {
        label: "Compare sessions",
        description: "Collaborators actively reviewing diffs in this collection",
        count: compareSessions.length,
        filter: "compare",
      },
      {
        label: "Source sessions",
        description: "Editors currently working in source mode",
        count: sourceSessions.length,
        filter: "source",
      },
      {
        label: "Shared sessions",
        description: "Document sessions with more than one active editor",
        count: multiEditorSessions.length,
        filter: "shared",
      },
    ];
  });
  let translationQueueCards = $derived.by(() => {
    if (!localizationActive) return [];
    return [
      {
        key: "missing_locales" as const,
        label: "Missing locales",
        description: "Entries that still need one or more translations created",
        count: translationQueueSummary.missing_locales,
        tone: "outline" as const,
        icon: Languages,
      },
      {
        key: "unpublished_translations" as const,
        label: "Unpublished translations",
        description: "Entries with translation work still in draft or review",
        count: translationQueueSummary.unpublished_translations,
        tone: "secondary" as const,
        icon: Globe,
      },
      {
        key: "fully_translated" as const,
        label: "Fully translated",
        description: "Entries published across every configured locale",
        count: translationQueueSummary.fully_translated,
        tone: "default" as const,
        icon: Check,
      },
    ];
  });

  const STATUS_OPTIONS = $derived(collectionStatuses);
  let statusLabel = $derived(
    collectionStatuses.find((status) => status.value === currentStatus)?.label ?? currentStatus,
  );
  let rangeStart = $derived(total === 0 ? 0 : (page - 1) * limit + 1);
  let rangeEnd = $derived(Math.min(total, page * limit));

  $effect(() => {
    if (app.currentSpace && collectionName) {
      loadCollection();
    }
  });

  // Reload entries when filters change
  $effect(() => {
    if (collection && app.currentSpace) {
      // Access reactive deps
      void currentStatus;
      void currentContributionState;
      void currentReviewState;
      void currentReviewAssignee;
      void currentReviewQueue;
      void currentContributionQueue;
      void currentEditingQueue;
      void sortField;
      void sortOrder;
      void page;
      loadEntries();
    }
  });

  $effect(() => {
    if (!reviewQueueOptions.some((option) => option.value === currentReviewQueue)) {
      currentReviewQueue = "all";
    }
  });

  $effect(() => {
    if (!contributionQueueOptions.some((option) => option.value === currentContributionQueue)) {
      currentContributionQueue = "all";
    }
  });

  $effect(() => {
    if (!editingQueueOptions.some((option) => option.value === currentEditingQueue)) {
      currentEditingQueue = "all";
    }
  });

  $effect(() => {
    if (!translationQueueOptions.some((option) => option.value === currentTranslationQueue)) {
      currentTranslationQueue = "all";
    }
  });

  async function loadCollection() {
    try {
      const [colRes, spaceRes, extRes] = await Promise.all([
        spacesApi.getCollection(app.currentSpace!.slug, collectionName),
        spacesApi.get(app.currentSpace!.slug),
        extensionsApi.list(app.currentSpace!.slug).catch(() => ({ extensions: [] })),
      ]);
      collection = colRes.collection;
      extensionBlockTypes = (extRes.extensions ?? [])
        .filter((item) => item.installed && item.enabled)
        .flatMap((item) => item.block_types ?? []);

      const settings = (spaceRes.space.site ?? {}) as Partial<SiteSettings>;
      localizationEnabled = settings.localization?.enabled ?? false;
      availableLocales = settings.localization?.locales ?? [];
      defaultLocale = settings.localization?.default_locale ?? "en";
      activeLocale = defaultLocale;
    } catch {
      toast.error("Failed to load collection");
    }
  }

  async function loadEntries() {
    if (!app.currentSpace) return;
    loading = true;
    try {
      const params: ListEntriesParams = { page, limit };
      if (currentStatus !== "all") params.status = currentStatus;
      if (currentContributionState !== "all") params.contribution_state = currentContributionState;
      if (currentReviewState !== "all") params.review_state = currentReviewState;
      if (currentReviewAssignee !== "all") params.review_assignee = currentReviewAssignee;
      if (currentReviewQueue !== "all") params.review_queue = currentReviewQueue;
      if (currentContributionQueue !== "all") params.contribution_queue = currentContributionQueue;
      if (currentEditingQueue !== "all") params.editing_queue = currentEditingQueue;
      if (currentTranslationQueue !== "all") params.translation_queue = currentTranslationQueue;
      if (sortField) {
        params.sort = sortField;
        params.order = sortOrder;
      }
      if (searchQuery) params.search = searchQuery;
      if (localizationActive && activeLocale) {
        params.locale = activeLocale;
      }
      if (Object.keys(fieldFilters).length > 0) {
        params.fieldFilters = fieldFilters;
      }

      const res = await contentApi.list(
        app.currentSpace.slug,
        collectionName,
        params,
      );
      entries = res.entries ?? [];
      total = res.total ?? 0;
    } catch {
      toast.error("Failed to load entries");
    } finally {
      loading = false;
      await Promise.all([
        loadReviewQueueSummary(),
        loadContributionQueueSummary(),
        loadEditingQueueSummary(),
        loadTranslationQueueSummary(),
      ]);
    }
  }

  async function loadReviewQueueSummary() {
    if (!app.currentSpace || (!canReviewEntries && !canApproveEntries && !canUpdateEntries && !canSendLive)) return;
    reviewQueueSummaryLoading = true;
    try {
      const baseParams: ListEntriesParams = { page: 1, limit: 1 };
      if (localizationActive && activeLocale) {
        baseParams.locale = activeLocale;
      }
      const queues: Array<Exclude<ReviewQueueFilter, "all">> = [];
      if (canApproveEntries) {
        queues.push("needs_my_approval", "awaiting_other_approvals");
      }
      if (canReviewEntries) {
        queues.push("requested_by_me", "blocked_by_open_threads", "pending_suggestions", "applied_suggestions", "overdue_review", "escalated_review");
      }
      if (canUpdateEntries) {
        queues.push("needs_my_changes");
      }
      if (canSendLive) {
        queues.push("ready_to_publish");
      }
      const responses = await Promise.all(
        queues.map((queue) =>
          contentApi.list(app.currentSpace!.slug, collectionName, {
            ...baseParams,
            review_queue: queue,
          }).then((res) => [queue, res.total] as const),
        ),
      );
      const nextSummary: Record<Exclude<ReviewQueueFilter, "all">, number> = {
        needs_my_approval: 0,
        requested_by_me: 0,
        awaiting_other_approvals: 0,
        blocked_by_open_threads: 0,
        pending_suggestions: 0,
        applied_suggestions: 0,
        needs_my_changes: 0,
        ready_to_publish: 0,
        overdue_review: 0,
        escalated_review: 0,
      };
      for (const [queue, summaryTotal] of responses) {
        nextSummary[queue] = summaryTotal;
      }
      reviewQueueSummary = nextSummary;
    } catch {
      // Leave the last known summary in place if refresh fails.
    } finally {
      reviewQueueSummaryLoading = false;
    }
  }

  async function loadContributionQueueSummary() {
    if (!app.currentSpace || !contributionEnabled || (!canSubmitContributions && !canManageContributions)) return;
    contributionQueueSummaryLoading = true;
    try {
      const baseParams: ListEntriesParams = { page: 1, limit: 1 };
      if (localizationActive && activeLocale) {
        baseParams.locale = activeLocale;
      }
      const queues: Array<Exclude<ContributionQueueFilter, "all">> = [];
      if (canManageContributions) {
        queues.push("needs_triage", "stale_triage", "escalated_triage");
      }
      if (canSubmitContributions || canManageContributions) {
        queues.push("submitted_by_me", "rejected_for_me");
      }
      const responses = await Promise.all(
        queues.map((queue) =>
          contentApi.list(app.currentSpace!.slug, collectionName, {
            ...baseParams,
            contribution_queue: queue,
          }).then((res) => [queue, res.total] as const),
        ),
      );
      const nextSummary: Record<Exclude<ContributionQueueFilter, "all">, number> = {
        needs_triage: 0,
        submitted_by_me: 0,
        rejected_for_me: 0,
        stale_triage: 0,
        escalated_triage: 0,
      };
      for (const [queue, summaryTotal] of responses) {
        nextSummary[queue] = summaryTotal;
      }
      contributionQueueSummary = nextSummary;
    } catch {
      // Keep the last known summary if refresh fails.
    } finally {
      contributionQueueSummaryLoading = false;
    }
  }

  async function loadEditingQueueSummary() {
    if (!app.currentSpace) return;
    editingQueueSummaryLoading = true;
    try {
      const baseParams: ListEntriesParams = { page: 1, limit: 1 };
      if (localizationActive && activeLocale) {
        baseParams.locale = activeLocale;
      }
      const queues = editingQueueOptions
        .filter((option) => option.value !== "all")
        .map((option) => option.value) as Array<Exclude<EditingQueueFilter, "all">>;
      const responses = await Promise.all(
        queues.map((queue) =>
          contentApi.list(app.currentSpace!.slug, collectionName, {
            ...baseParams,
            editing_queue: queue,
          }).then((res) => [queue, res.total] as const),
        ),
      );
      const nextSummary: Record<Exclude<EditingQueueFilter, "all">, number> = {
        active: 0,
        editing_by_me: 0,
        locked_by_others: 0,
        shared_drafts: 0,
        recovery_recommended: 0,
      };
      for (const [queue, summaryTotal] of responses) {
        nextSummary[queue] = summaryTotal;
      }
      editingQueueSummary = nextSummary;
    } catch {
      // Keep the last known summary if refresh fails.
    } finally {
      editingQueueSummaryLoading = false;
    }
  }

  async function loadTranslationQueueSummary() {
    if (!app.currentSpace || !localizationActive) return;
    translationQueueSummaryLoading = true;
    try {
      const baseParams: ListEntriesParams = { page: 1, limit: 1 };
      if (activeLocale) {
        baseParams.locale = activeLocale;
      }
      const queues: Array<Exclude<TranslationQueueFilter, "all">> = [
        "missing_locales",
        "unpublished_translations",
        "fully_translated",
      ];
      const responses = await Promise.all(
        queues.map((queue) =>
          contentApi.list(app.currentSpace!.slug, collectionName, {
            ...baseParams,
            translation_queue: queue,
          }).then((res) => [queue, res.total] as const),
        ),
      );
      const nextSummary: Record<Exclude<TranslationQueueFilter, "all">, number> = {
        missing_locales: 0,
        unpublished_translations: 0,
        fully_translated: 0,
      };
      for (const [queue, summaryTotal] of responses) {
        nextSummary[queue] = summaryTotal;
      }
      translationQueueSummary = nextSummary;
    } catch {
      // Keep the last known summary if refresh fails.
    } finally {
      translationQueueSummaryLoading = false;
    }
  }

  function applyReviewQueue(queue: Exclude<ReviewQueueFilter, "all">) {
    currentReviewQueue = queue;
    page = 1;
    loadEntries();
  }

  function applyContributionQueue(queue: Exclude<ContributionQueueFilter, "all">) {
    currentContributionQueue = queue;
    page = 1;
    loadEntries();
  }

  function applyEditingQueue(queue: Exclude<EditingQueueFilter, "all">) {
    currentEditingQueue = queue;
    page = 1;
    loadEntries();
  }

  function applyTranslationQueue(queue: Exclude<TranslationQueueFilter, "all">) {
    currentTranslationQueue = queue;
    page = 1;
    loadEntries();
  }

  function handleSearch(value: string) {
    searchQuery = value;
    clearTimeout(searchTimeout);
    searchTimeout = setTimeout(() => {
      page = 1;
      loadEntries();
    }, 300);
  }

  function toggleSort(field: string) {
    if (sortField === field) {
      sortOrder = sortOrder === "asc" ? "desc" : "asc";
    } else {
      sortField = field;
      sortOrder = "asc";
    }
  }

  function toggleSelect(id: string) {
    const next = new Set(selectedIds);
    if (next.has(id)) next.delete(id);
    else next.add(id);
    selectedIds = next;
  }

  function toggleSelectAll() {
    if (selectedIds.size === entries.length) {
      selectedIds = new Set();
    } else {
      selectedIds = new Set(entries.map((e) => e.id));
    }
  }

  function syncEntryTableScroll(event: Event) {
    entryTableScrollLeft = (event.currentTarget as HTMLDivElement).scrollLeft;
  }

  function entryTableColumnStyle(index: number) {
    const width = entryTableColumnWidths[index];
    if (!width) return undefined;
    return `width: ${width}px; min-width: ${width}px; max-width: ${width}px;`;
  }

  function getEntryTitle(entry: Entry): string {
    if (titleField && entry.data[titleField]) {
      return String(entry.data[titleField]);
    }
    return entry.slug || entry.id.slice(0, 8);
  }

  function getFieldValue(entry: Entry, fieldName: string): string {
    const val = entry.data[fieldName];
    if (val === null || val === undefined) return "—";
    if (typeof val === "boolean") return val ? "Yes" : "No";
    if (typeof val === "object") return JSON.stringify(val).slice(0, 50);
    return String(val).slice(0, 80);
  }

  function statusVariant(
    status: string,
  ): "default" | "secondary" | "destructive" | "outline" {
    switch (status) {
      case "published":
        return "default";
      case "draft":
        return "secondary";
      case "archived":
        return "outline";
      default:
        return "secondary";
    }
  }

  function resolvedContributionState(entry: Entry): EntryContributionState["status"] | null {
    return entry.contribution_state?.status ?? (contributionEnabled ? "accepted" : null);
  }

  function contributionStateLabel(entry: Entry): string | null {
    switch (resolvedContributionState(entry)) {
      case "proposed":
        return "Proposed";
      case "rejected":
        return "Rejected";
      case "accepted":
        return contributionEnabled ? "Accepted" : null;
      default:
        return null;
    }
  }

  function contributionStateVariant(
    state: EntryContributionState["status"] | null,
  ): "default" | "secondary" | "destructive" | "outline" {
    switch (state) {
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

  function contributionDecisionSummary(entry: Entry): string | null {
    const latestDecision = entry.contribution_state?.decisions?.[0] ?? null;
    if (latestDecision) {
      const actor = latestDecision.actor_name?.trim() || "Contributor manager";
      const mergeDetail = latestDecision.merge ? contributionMergeSummaryLabel(latestDecision.merge) : "";
      const detail = latestDecision.note?.trim() || [contributionDecisionActionLabel(latestDecision.to_status), mergeDetail].filter(Boolean).join(" · ");
      return `${actor}: ${detail}`;
    }
    const state = entry.contribution_state;
    if (!state) return null;
    if (state.status === "rejected" && state.decision_note?.trim()) {
      const actor = state.decided_by_name?.trim() || "Contributor manager";
      return `${actor}: ${state.decision_note.trim()}`;
    }
    if (state.status === "proposed" && state.submitted_at) {
      const actor = state.submitted_by_name?.trim() || "Contributor";
      return `${actor}: Submitted ${new Date(state.submitted_at).toLocaleDateString()}`;
    }
    return null;
  }

  function resolvedReviewState(entry: Entry): EntryReviewState["status"] {
    if (entry.review_state?.status) return entry.review_state.status;
    if (entry.status === "published" || entry.status === "scheduled" || entry.published_at) return "approved";
    return "drafting";
  }

  function reviewStateLabel(entry: Entry): string {
    switch (resolvedReviewState(entry)) {
      case "in_review":
        return "In review";
      case "approved":
        return "Approved";
      case "changes_requested":
        return "Changes requested";
      default:
        return "Drafting";
    }
  }

  function reviewStateVariant(
    state: EntryReviewState["status"],
  ): "default" | "secondary" | "destructive" | "outline" {
    switch (state) {
      case "approved":
        return "default";
      case "in_review":
        return "outline";
      case "changes_requested":
        return "destructive";
      default:
        return "secondary";
    }
  }

  function workflowGovernanceLabel(entry: Entry): string | null {
    if (!entry.workflow_governance || entry.workflow_governance.highest_status === "idle") return null;
    return workflowGovernanceHeadline(entry.workflow_governance);
  }

  function workflowGovernanceVariant(entry: Entry): "default" | "secondary" | "destructive" | "outline" {
    return workflowAgingTone(entry.workflow_governance?.review_aging ?? entry.workflow_governance?.contribution_aging ?? null);
  }

  function workflowGovernanceDetail(entry: Entry): string | null {
    if (entry.workflow_governance?.review_aging) {
      return `Review: ${workflowAgingLabel(entry.workflow_governance.review_aging)}`;
    }
    if (entry.workflow_governance?.contribution_aging) {
      return `Contribution: ${workflowAgingLabel(entry.workflow_governance.contribution_aging)}`;
    }
    return null;
  }

  function reviewStateOptionLabel(value: EntryReviewState["status"]): string {
    return REVIEW_STATE_OPTIONS.find((option) => option.value === value)?.label ?? value;
  }

  function reviewDecisionActionLabel(value: EntryReviewState["status"] | null): string {
    switch (value) {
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

  function latestReviewDecision(entry: Entry) {
    return (entry.review_state?.decisions ?? [])[0] ?? null;
  }

  function latestReviewDecisionSummary(entry: Entry): string | null {
    const decision = latestReviewDecision(entry);
    if (!decision) return null;
    const actor = decision.actor_name?.trim() || "Reviewer";
    const detail = decision.note?.trim() || reviewDecisionActionLabel(decision.to_status);
    return `${actor}: ${detail}`;
  }

  function reviewDecisionNoteRequired(value: EntryReviewState["status"] | null): boolean {
    return value === "changes_requested";
  }

  function isSystemRole(role: string): boolean {
    return ["owner", "admin", "editor", "author", "viewer"].includes(role);
  }

  function canEditEntry(entry: Entry): boolean {
    if (!canUpdateEntries) {
      return Boolean(auth.user?.id) &&
        canSubmitContributions &&
        entry.created_by === auth.user?.id &&
        (resolvedContributionState(entry) === "proposed" || resolvedContributionState(entry) === "rejected");
    }
    if (!isSystemRole(currentRoleName)) return true;
    if (currentRoleName === "owner" || currentRoleName === "admin" || currentRoleName === "editor") {
      return true;
    }
    if (currentRoleName === "author" && Boolean(auth.user?.id) && entry.created_by === auth.user?.id) {
      return true;
    }
    return Boolean(auth.user?.id) &&
      canSubmitContributions &&
      entry.created_by === auth.user?.id &&
      (resolvedContributionState(entry) === "proposed" || resolvedContributionState(entry) === "rejected");
  }

  function editingStateForEntry(entry: Entry): EntryEditingState | null {
    return entry.editing_state ?? null;
  }

  type EntryDocumentSession = {
    key: string;
    field_name: string;
    field_label: string;
    locale?: string;
    locale_label: string;
    lead_user: PresenceUser | null;
    users: PresenceUser[];
  };

  type EntryDocumentCollabFieldState = NonNullable<Entry["document_collaboration"]>["document_fields"][number];
  type EntrySharedDraftState = NonNullable<Entry["document_collaboration"]>["field_states"][number];

  function fieldDefinition(fieldName: string): CollectionField | null {
    return schemaFields.find((field) => field.name === fieldName) ?? null;
  }

  function sessionLocaleLabel(locale?: string): string {
    if (!locale?.trim()) return "Shared";
    return availableLocales.find((item) => item.code === locale)?.label ?? locale.toUpperCase();
  }

  function entryDocumentSessions(entry: Entry): EntryDocumentSession[] {
    return collaboration.sessionsForEntry(collectionName, entry.id)
      .filter((session) => session.field_name?.trim())
      .map((session) => ({
        key: session.key,
        field_name: session.field_name!,
        field_label: fieldDefinition(session.field_name!)?.label ?? session.field_name!,
        locale: session.locale?.trim() || undefined,
        locale_label: sessionLocaleLabel(session.locale),
        lead_user: leadCollaborator(session.users),
        users: session.users,
      }));
  }

  function primaryDocumentSession(entry: Entry): EntryDocumentSession | null {
    return entryDocumentSessions(entry)[0] ?? null;
  }

  function entryDocumentSessionLabel(entry: Entry): string | null {
    const session = primaryDocumentSession(entry);
    if (!session) return null;
    const editorCount = session.users.length;
    const modeLabel = session.lead_user ? collaborationActivityLabel(session.lead_user) : "Editing";
    return `${session.field_label} · ${session.locale_label} · ${modeLabel} · ${editorCount} active`;
  }

  function entryDocumentSessionHint(entry: Entry): string | null {
    const session = primaryDocumentSession(entry);
    if (!session) return null;
    const lead = session.lead_user?.name ?? session.users[0]?.name ?? "A collaborator";
    const leadAction = (session.lead_user ? collaborationActivityLabel(session.lead_user) : "Editing").toLowerCase();
    if (session.users.length === 1) {
      return `${lead} is ${leadAction} in ${session.field_label} · ${session.locale_label}.`;
    }
    return `${lead} and ${session.users.length - 1} other collaborator${session.users.length - 1 === 1 ? "" : "s"} are ${leadAction} in ${session.field_label} · ${session.locale_label}.`;
  }

  function openDocumentSession(entry: Entry, session: EntryDocumentSession | null = primaryDocumentSession(entry)) {
    if (!session) {
      navigate(`/content/${collectionName}/${entry.id}`);
      return;
    }
    navigate(collaborationEntryHref(collectionName, entry.id, session.lead_user ?? session.users[0]));
  }

  function entrySharedDraftStates(entry: Entry): EntrySharedDraftState[] {
    return entry.document_collaboration?.field_states ?? [];
  }

  function entryDocumentCollabFields(entry: Entry): EntryDocumentCollabFieldState[] {
    return entry.document_collaboration?.document_fields ?? [];
  }

  function primarySharedDraftState(entry: Entry): EntrySharedDraftState | null {
    return entrySharedDraftStates(entry)[0] ?? null;
  }

  function primaryDivergedSharedDraftState(entry: Entry): EntrySharedDraftState | null {
    return entrySharedDraftStates(entry).find((state) => state.diverged_from_entry) ?? primarySharedDraftState(entry);
  }

  function sharedDraftScopeLabel(state: EntrySharedDraftState): string {
    const fieldLabel = fieldDefinition(state.field_name)?.label ?? state.field_name;
    const labels = [fieldLabel];
    if (state.locale?.trim()) {
      labels.push(sessionLocaleLabel(state.locale));
    } else if (state.shared) {
      labels.push("Shared");
    }
    return labels.join(" · ");
  }

  function recoveryScopeLabel(field: EntryDocumentCollabFieldState): string {
    const fieldLabel = fieldDefinition(field.field_name)?.label ?? field.field_name;
    const labels = [fieldLabel];
    if (field.locale?.trim()) {
      labels.push(sessionLocaleLabel(field.locale));
    } else if (!field.localizable) {
      labels.push("Shared");
    }
    return labels.join(" · ");
  }

  function recoveryCandidateFields(entry: Entry, recommendedOnly = false): EntryDocumentCollabFieldState[] {
    const fields = entryDocumentCollabFields(entry)
      .filter((field) => recommendedOnly ? field.recovery_recommended : field.recovery_available);
    return [...fields].sort((left, right) => {
      if (Boolean(right.recovery_recommended) !== Boolean(left.recovery_recommended)) {
        return Number(Boolean(right.recovery_recommended)) - Number(Boolean(left.recovery_recommended));
      }
      const rightUpdatedAt = new Date(right.persisted_state_updated_at ?? 0).getTime();
      const leftUpdatedAt = new Date(left.persisted_state_updated_at ?? 0).getTime();
      return rightUpdatedAt - leftUpdatedAt;
    });
  }

  function primaryRecoveryField(entry: Entry): EntryDocumentCollabFieldState | null {
    return recoveryCandidateFields(entry, true)[0]
      ?? recoveryCandidateFields(entry)[0]
      ?? null;
  }

  function recoveryBadgeLabel(entry: Entry): string | null {
    const recommendedCount = recoveryCandidateFields(entry, true).length;
    if (recommendedCount > 0) {
      return recommendedCount === 1 ? "Recovery recommended" : `${recommendedCount} recovery candidates`;
    }
    const availableCount = recoveryCandidateFields(entry).length;
    if (availableCount > 0) {
      return availableCount === 1 ? "Recovery available" : `${availableCount} recovery options`;
    }
    return null;
  }

  function recoveryHint(entry: Entry): string | null {
    const field = primaryRecoveryField(entry);
    if (!field) return null;
    const scope = recoveryScopeLabel(field);
    const message = field.recovery_message?.trim();
    if (message) {
      return `${scope}: ${message}`;
    }
    return `${scope} has persisted shared draft state that may be safer to inspect before continuing.`;
  }

  function sharedDraftBadgeLabel(entry: Entry): string | null {
    const collab = entry.document_collaboration;
    if (!collab || collab.persisted_state_count === 0) return null;
    if (collab.diverged_field_count > 0) {
      return collab.diverged_field_count === 1 ? "1 shared change" : `${collab.diverged_field_count} shared changes`;
    }
    return collab.persisted_state_count === 1 ? "1 shared draft" : `${collab.persisted_state_count} shared drafts`;
  }

  function sharedDraftHint(entry: Entry): string | null {
    const state = primaryDivergedSharedDraftState(entry);
    if (!state) return null;
    const scope = sharedDraftScopeLabel(state);
    const actor = state.updated_by_name?.trim() || "another collaborator";
    if (state.diverged_from_entry) {
      return `${scope} has collaborative draft changes ahead of the saved entry from ${actor}.`;
    }
    return `${scope} has a saved collaborative draft snapshot from ${actor}.`;
  }

  function openSharedDraft(entry: Entry, state: EntrySharedDraftState | null = primaryDivergedSharedDraftState(entry)) {
    if (!state) {
      navigate(`/content/${collectionName}/${entry.id}`);
      return;
    }
    const query = new URLSearchParams();
    query.set("collab_field", state.field_name);
    if (state.locale?.trim()) {
      query.set("collab_locale", state.locale);
    }
    navigate(`/content/${collectionName}/${entry.id}?${query.toString()}`);
  }

  function openRecoveryContext(entry: Entry, field: EntryDocumentCollabFieldState | null = primaryRecoveryField(entry)) {
    if (!field) {
      openSharedDraft(entry);
      return;
    }
    const query = new URLSearchParams();
    query.set("collab_field", field.field_name);
    query.set("collab_open", "1");
    query.set("inspect_shared_draft", "1");
    if (field.locale?.trim()) {
      query.set("collab_locale", field.locale);
    }
    navigate(`/content/${collectionName}/${entry.id}?${query.toString()}`);
  }

  function openPrimaryCollaborationContext(entry: Entry) {
    const session = primaryDocumentSession(entry);
    if (session) {
      openDocumentSession(entry, session);
      return;
    }
    if (primaryRecoveryField(entry)) {
      openRecoveryContext(entry);
      return;
    }
    openSharedDraft(entry);
  }

  function entryLockedByOther(entry: Entry): EntryEditingState | null {
    const editingState = editingStateForEntry(entry);
    if (!editingState?.active || !editingState.blocked_by_other) return null;
    return editingState;
  }

  function entryEditingByCurrentUser(entry: Entry): boolean {
    return Boolean(editingStateForEntry(entry)?.current_user);
  }

  function entryMutationBlockedByLease(entry: Entry): boolean {
    return Boolean(entryLockedByOther(entry));
  }

  function leaseStatusLabel(entry: Entry): string | null {
    const blocker = entryLockedByOther(entry);
    if (blocker) return `Locked by ${blocker.user_name?.trim() || "another editor"}`;
    if (entryEditingByCurrentUser(entry)) return "Editing now";
    return null;
  }

  function leaseStatusHint(entry: Entry): string | null {
    const blocker = entryLockedByOther(entry);
    if (blocker) {
      return canOverrideLocks
        ? "Open the editor to take over this lease before making workflow changes."
        : "Another editor is active here. Open the entry to coordinate before changing workflow state."
    }
    if (entryEditingByCurrentUser(entry)) {
      return "You currently hold the active editing lease for this entry."
    }
    return null;
  }

  function canManageContribution(entry: Entry): boolean {
    return contributionEnabled && canManageContributions && Boolean(entry.contribution_state);
  }

  function canAcceptContribution(entry: Entry): boolean {
    return canApplyContributionStateTransition("accepted", entry);
  }

  function canRejectContribution(entry: Entry): boolean {
    return canApplyContributionStateTransition("rejected", entry);
  }

  function canDeleteEntryAction(entry: Entry): boolean {
    if (!canDeleteEntries) return false;
    if (!isSystemRole(currentRoleName)) return true;
    if (currentRoleName === "owner" || currentRoleName === "admin" || currentRoleName === "editor") {
      return true;
    }
    return currentRoleName === "author" && Boolean(auth.user?.id) && entry.created_by === auth.user?.id;
  }

  function selfApprovalBlocked(entry: Entry): boolean {
    return selfApprovalPolicy === "disallow" && Boolean(auth.user?.id) && entry.updated_by === auth.user?.id;
  }

  function assignedReviewerRequired(): boolean {
    return reviewAssignmentPolicy === "required";
  }

  function currentUserAssignedReviewer(entry: Entry): boolean {
    return Boolean(auth.user?.id) && (entry.review_state?.assignees ?? []).some((assignee) => assignee.user_id === auth.user?.id);
  }

  function approvalCapableAssignedReviewers(entry: Entry): number {
    return (entry.review_state?.assignees ?? []).filter((assignee) => assignee.can_approve).length;
  }

  function approvalProgress(entry: Entry): string | null {
    const needed = entry.review_state?.required_approvals ?? requiredApprovals;
    if (needed <= 1 && !(entry.review_state?.approval_count && resolvedReviewState(entry) === "in_review")) {
      return null;
    }
    const current = entry.review_state?.approval_count ?? 0;
    return `${current}/${needed}`;
  }

  function reviewAssigneeCount(entry: Entry): number {
    return entry.review_state?.assignees?.length ?? 0;
  }

  function reviewAssigneeSummary(entry: Entry): string | null {
    const count = reviewAssigneeCount(entry);
    if (count === 0) return null;
    return count === 1 ? "1 reviewer" : `${count} reviewers`;
  }

  function openThreadTargets(entry: Entry): ReviewThreadTargetSummary[] {
    return entry.review_state?.open_thread_targets ?? [];
  }

  function reviewTargetFieldLabel(fieldName: string): string {
    const field = schemaFields.find((item) => item.name === fieldName);
    return field?.label || fieldName;
  }

  function reviewThreadTargetLabel(target: ReviewThreadTargetSummary): string {
    const scope = target.field_name ? reviewTargetFieldLabel(target.field_name) : "Entry feedback";
    const suffixParts = [
      target.count > 1 ? String(target.count) : "",
      target.anchored_count ? (target.anchored_count === 1 ? "1 anchored" : `${target.anchored_count} anchored`) : "",
      target.suggested_count ? (target.suggested_count === 1 ? "1 pending suggestion" : `${target.suggested_count} pending suggestions`) : "",
      target.applied_suggestion_count ? (target.applied_suggestion_count === 1 ? "1 applied suggestion" : `${target.applied_suggestion_count} applied suggestions`) : "",
    ].filter(Boolean);
    return suffixParts.length > 0 ? `${scope} (${suffixParts.join(", ")})` : scope;
  }

  function reviewThreadTargetSummary(entry: Entry): string | null {
    const targets = openThreadTargets(entry);
    if (targets.length === 0) return null;
    const labels = targets.slice(0, 2).map(reviewThreadTargetLabel);
    const remainder = targets.length - labels.length;
    return remainder > 0 ? `${labels.join(", ")} +${remainder} more` : labels.join(", ");
  }

  function entryHasLiveBaseline(entry: Entry): boolean {
    return Boolean(entry.published_at || entry.status === "published" || entry.status === "scheduled");
  }

  function canResumeRequestedChanges(entry: Entry): boolean {
    return resolvedReviewState(entry) === "changes_requested";
  }

  function canOpenReviewBlockers(entry: Entry): boolean {
    return (entry.review_state?.open_thread_count ?? 0) > 0;
  }

  function canCompareBlockedField(entry: Entry): boolean {
    return entryHasLiveBaseline(entry) && Boolean(firstOpenReviewField(entry));
  }

  function reviewRecoveryActionLabel(entry: Entry): string | null {
    if ((firstOpenReviewTarget(entry)?.suggested_count ?? 0) > 0) return "Open next suggestion";
    if ((firstOpenReviewTarget(entry)?.applied_suggestion_count ?? 0) > 0) return "Resolve applied suggestion";
    if (canResumeRequestedChanges(entry)) return "Resume requested changes";
    if (canOpenReviewBlockers(entry)) return "Open review blockers";
    if (entryHasLiveBaseline(entry)) return "Compare draft to live";
    return null;
  }

  function blockedCompareLabel(entry: Entry): string | null {
    const fieldName = firstOpenReviewField(entry);
    if (!fieldName || !entryHasLiveBaseline(entry)) return null;
    return `Compare blocker: ${reviewTargetFieldLabel(fieldName)}`;
  }

  function reviewFilterForEntry(entry: Entry): "" | "pending_suggestions" | "applied_suggestions" {
    if (currentReviewQueue === "pending_suggestions") return "pending_suggestions";
    if (currentReviewQueue === "applied_suggestions") return "applied_suggestions";
    const target = firstOpenReviewTarget(entry);
    if ((target?.suggested_count ?? 0) > 0) return "pending_suggestions";
    if ((target?.applied_suggestion_count ?? 0) > 0) return "applied_suggestions";
    return "";
  }

  function openPrimaryReviewRecovery(entry: Entry) {
    if ((firstOpenReviewTarget(entry)?.suggested_count ?? 0) > 0) {
      openBlockedReview(entry);
      return;
    }
    if ((firstOpenReviewTarget(entry)?.applied_suggestion_count ?? 0) > 0) {
      openBlockedReview(entry);
      return;
    }
    if (canResumeRequestedChanges(entry)) {
      resumeRequestedChanges(entry);
      return;
    }
    if (canOpenReviewBlockers(entry)) {
      openBlockedReview(entry);
      return;
    }
    if (entryHasLiveBaseline(entry)) {
      openDraftLiveCompare(entry);
    }
  }

  function firstOpenReviewField(entry: Entry): string | null {
    return openThreadTargets(entry).find((target) => (target.field_name ?? "").trim())?.field_name ?? null;
  }

  function firstOpenReviewTarget(entry: Entry): ReviewThreadTargetSummary | null {
    return openThreadTargets(entry).find((target) => (target.field_name ?? "").trim()) ?? openThreadTargets(entry)[0] ?? null;
  }

  function openBlockedReview(entry: Entry) {
    const params = new URLSearchParams();
    const target = firstOpenReviewTarget(entry);
    const reviewFilter = reviewFilterForEntry(entry);
    if (target?.thread_id) {
      params.set("review_thread", target.thread_id);
    }
    if (target?.field_name) {
      params.set("review_field", target.field_name);
      if (target.anchor_from && target.anchor_to) {
        params.set("review_anchor_from", String(target.anchor_from));
        params.set("review_anchor_to", String(target.anchor_to));
      }
    } else {
      params.set("open_review", "1");
    }
    if (reviewFilter) {
      params.set("review_filter", reviewFilter);
    }
    const suffix = params.toString();
    navigate(`/content/${collectionName}/${entry.id}${suffix ? `?${suffix}` : ""}`);
  }

  function openDraftLiveCompare(entry: Entry) {
    navigate(`/content/${collectionName}/${entry.id}?review_compare=live`);
  }

  function openBlockedFieldCompare(entry: Entry) {
    const fieldName = firstOpenReviewField(entry);
    if (!fieldName) {
      openDraftLiveCompare(entry);
      return;
    }
    const params = new URLSearchParams();
    const target = firstOpenReviewTarget(entry);
    const reviewFilter = reviewFilterForEntry(entry);
    params.set("review_compare", "live");
    params.set("compare_field", fieldName);
    if (target?.thread_id) {
      params.set("review_thread", target.thread_id);
    }
    if (reviewFilter) {
      params.set("review_filter", reviewFilter);
    }
    navigate(`/content/${collectionName}/${entry.id}?${params.toString()}`);
  }

  function resumeRequestedChanges(entry: Entry) {
    const params = new URLSearchParams();
    const target = firstOpenReviewTarget(entry);
    const reviewFilter = reviewFilterForEntry(entry);
    if (target?.thread_id) {
      params.set("review_thread", target.thread_id);
    }
    const fieldName = firstOpenReviewField(entry);
    if (fieldName) {
      params.set("review_field", fieldName);
    } else {
      params.set("open_review", "1");
    }
    if (entry.published_at || entry.status === "published" || entry.status === "scheduled") {
      params.set("review_compare", "live");
    }
    if (reviewFilter) {
      params.set("review_filter", reviewFilter);
    }
    navigate(`/content/${collectionName}/${entry.id}?${params.toString()}`);
  }

  function reviewTargetSummaryFromTargets(targets: ReviewThreadTargetSummary[] | undefined): string {
    const labels = (targets ?? [])
      .slice(0, 2)
      .map((target) => reviewThreadTargetLabel(target));
    const remaining = Math.max((targets ?? []).length - labels.length, 0);
    return remaining > 0 ? `${labels.join(", ")} +${remaining} more` : labels.join(", ");
  }

  function liveActionErrorMessage(err: unknown, fallback: string): string {
    if (!(err instanceof ApiError) || !err.data || typeof err.data !== "object") {
      return err instanceof Error ? err.message : fallback;
    }
    const payload = err.data as {
      code?: string;
      error?: string;
      conflict?: {
        open_thread_count?: number;
        open_thread_targets?: ReviewThreadTargetSummary[];
      };
    };
    if (payload.code === "open_review_threads") {
      const count = payload.conflict?.open_thread_count ?? 0;
      const summary = reviewTargetSummaryFromTargets(payload.conflict?.open_thread_targets);
      if (summary) {
        return count === 1
          ? `Resolve the remaining open review thread in ${summary} before sending this entry live.`
          : `Resolve ${count} open review threads across ${summary} before sending these entries live.`;
      }
      return count === 1
        ? "Resolve the remaining open review thread before sending this entry live."
        : count > 1
          ? `Resolve ${count} open review threads before sending these entries live.`
          : "Resolve open review threads before sending these entries live.";
    }
    return typeof payload.error === "string" && payload.error.trim() ? payload.error : err.message;
  }

  function sharedReviewerIds(entriesToAssign: Entry[]): string[] {
    if (entriesToAssign.length === 0) return [];
    const [firstEntry, ...restEntries] = entriesToAssign;
    const shared = new Set((firstEntry.review_state?.assignees ?? []).map((assignee) => assignee.user_id));
    for (const entry of restEntries) {
      const reviewerIDs = new Set((entry.review_state?.assignees ?? []).map((assignee) => assignee.user_id));
      for (const reviewerID of Array.from(shared)) {
        if (!reviewerIDs.has(reviewerID)) {
          shared.delete(reviewerID);
        }
      }
    }
    return Array.from(shared);
  }

  function selectedApproverCount(): number {
    const approverIds = new Set(
      reviewParticipants
        .filter((reviewer) => reviewer.can_approve)
        .map((reviewer) => reviewer.user_id),
    );
    return selectedReviewerIds.filter((reviewerId) => approverIds.has(reviewerId)).length;
  }

  function liveStateLabel(entry: Entry): string {
    if (entry.status === "published") return "Live";
    if (entry.status === "scheduled") return "Scheduled";
    if (entry.published_at) return "Changes not live";
    return "Draft only";
  }

  function contributionReadyForLive(entry: Entry): boolean {
    return !contributionEnabled || resolvedContributionState(entry) === "accepted";
  }

  function reviewReadyForLive(entry: Entry): boolean {
    if (!reviewPolicyRequired) return true;
    return resolvedReviewState(entry) === "approved" && (entry.review_state?.open_thread_count ?? 0) === 0;
  }

  function nonLiveTranslationCount(entry: Entry): number {
    let count = entry.status !== "published" && entry.status !== "scheduled" ? 1 : 0;
    count += (entry.translations ?? []).filter((translation) => translation.status !== "published" && translation.status !== "scheduled").length;
    return count;
  }

  function translationReadyForLive(entry: Entry): boolean {
    if (!localizationActive) return true;
    switch (translationCompletionPolicy) {
      case "require_all_locales_present":
        return (entry.missing_locales?.length ?? 0) === 0;
      case "require_all_locales_live":
        return (entry.missing_locales?.length ?? 0) === 0 && nonLiveTranslationCount(entry) === 0;
      default:
        return true;
    }
  }

  function liveReady(entry: Entry): boolean {
    return contributionReadyForLive(entry) && reviewReadyForLive(entry) && translationReadyForLive(entry);
  }

  function isReadyToPublish(entry: Entry): boolean {
    return (
      liveReady(entry) &&
      entry.status !== "published" &&
      entry.status !== "scheduled"
    );
  }

  function liveReadinessLabel(entry: Entry): string {
    if (entry.status === "published") return "Already live";
    if (entry.status === "scheduled") return "Already scheduled";
    if (contributionEnabled && resolvedContributionState(entry) === "rejected") {
      return "Rejected contribution";
    }
    if (isReadyToPublish(entry)) {
      return canPublishEntries && canScheduleEntries
        ? "Ready for live"
        : canScheduleEntries && !canPublishEntries
          ? "Ready to schedule"
          : "Ready to publish";
    }
    if (contributionEnabled && resolvedContributionState(entry) === "proposed") {
      return "Needs contribution acceptance";
    }
    if (translationCompletionPolicy === "require_all_locales_present" && (entry.missing_locales?.length ?? 0) > 0) {
      const missing = entry.missing_locales?.length ?? 0;
      return missing === 1 ? "Add 1 missing locale" : `Add ${missing} missing locales`;
    }
    if (translationCompletionPolicy === "require_all_locales_live") {
      const missing = entry.missing_locales?.length ?? 0;
      if (missing > 0) {
        return missing === 1 ? "Add 1 missing locale" : `Add ${missing} missing locales`;
      }
      const nonLive = nonLiveTranslationCount(entry);
      if (nonLive > 0) {
        return nonLive === 1 ? "1 locale still not live" : `${nonLive} locales still not live`;
      }
    }
    if (!reviewPolicyRequired) {
      return "Draft only";
    }
    if (resolvedReviewState(entry) === "in_review" && (entry.review_state?.approval_count ?? 0) < (entry.review_state?.required_approvals ?? requiredApprovals)) {
      const remaining = Math.max((entry.review_state?.required_approvals ?? requiredApprovals) - (entry.review_state?.approval_count ?? 0), 0);
      return remaining === 1 ? "Needs 1 more approval" : `Needs ${remaining} more approvals`;
    }
    if (resolvedReviewState(entry) !== "approved") {
      return "Needs approval";
    }
    const openThreads = entry.review_state?.open_thread_count ?? 0;
    if (openThreads > 0) {
      const targets = reviewThreadTargetSummary(entry);
      if (targets) {
        return openThreads === 1 ? `Resolve open thread in ${targets}` : `Resolve open threads in ${targets}`;
      }
      return openThreads === 1 ? "Resolve 1 open thread" : `Resolve ${openThreads} open threads`;
    }
    return "Draft only";
  }

  function liveReadinessVariant(entry: Entry): "default" | "secondary" | "destructive" | "outline" {
    if (isReadyToPublish(entry)) return "default";
    if (contributionEnabled && resolvedContributionState(entry) === "rejected") return "destructive";
    if ((reviewPolicyRequired && !reviewReadyForLive(entry)) || !contributionReadyForLive(entry) || !translationReadyForLive(entry)) return "outline";
    return "secondary";
  }

  function translatedLocaleCount(entry: Entry): number {
    const locales = new Set((entry.translations ?? []).map((translation) => translation.locale));
    if (entry.locale) {
      locales.add(entry.locale);
    }
    return locales.size;
  }

  function publishedTranslationCount(entry: Entry): number {
    let count = entry.status === "published" ? 1 : 0;
    count += (entry.translations ?? []).filter((translation) => translation.status === "published").length;
    return count;
  }

  function draftTranslationCount(entry: Entry): number {
    let count = entry.status !== "published" && entry.status !== "scheduled" ? 1 : 0;
    count += (entry.translations ?? []).filter((translation) => translation.status !== "published" && translation.status !== "scheduled").length;
    return count;
  }

  function translationCoverageTarget(): number {
    return localizationActive ? availableLocales.length : 1;
  }

  function translationCoverageLabel(entry: Entry): string {
    const published = publishedTranslationCount(entry);
    const total = translationCoverageTarget();
    return `${published}/${total} published`;
  }

  function translationHealthSummary(entry: Entry): string {
    const missing = entry.missing_locales?.length ?? 0;
    const nonLive = draftTranslationCount(entry);
    if (missing > 0 && nonLive > 0) {
      return `${missing} missing, ${nonLive} not live`;
    }
    if (missing > 0) {
      return missing === 1 ? "1 locale missing" : `${missing} locales missing`;
    }
    if (nonLive > 0) {
      return nonLive === 1 ? "1 locale not live" : `${nonLive} locales not live`;
    }
    return "All locales live or scheduled";
  }

  function translationHealthVariant(entry: Entry): "default" | "secondary" | "outline" {
    const missing = entry.missing_locales?.length ?? 0;
    const nonLive = draftTranslationCount(entry);
    if (missing === 0 && nonLive === 0) return "default";
    if (missing > 0) return "outline";
    return "secondary";
  }

  function firstMissingLocale(entry: Entry): string | null {
    return entry.missing_locales?.[0] ?? null;
  }

  function localizedDocumentCompatibilitySummary(entry: Entry): string | null {
    if (!localizedRichFields.length) return null;
    const parts: string[] = [];
    for (const field of localizedRichFields) {
      const summary = documentExtensionCompatibilitySummary(entry.data?.[field.name], extensionBlockTypes, "localization");
      if (summary) {
        parts.push(`${field.label || field.name}: ${summary}`);
      }
    }
    return parts.length ? parts.join(" • ") : null;
  }

  function firstDraftTranslation(entry: Entry): { entry_id: string; locale: string } | null {
    return (entry.translations ?? []).find((translation) => translation.status !== "published" && translation.status !== "scheduled") ?? null;
  }

  function baseLocaleTranslation(entry: Entry): { entry_id: string; locale: string; status: string } | null {
    const baseLocale = entry.default_locale || defaultLocale;
    if (!localizationActive || !baseLocale || entry.locale === baseLocale) {
      return null;
    }
    return (entry.translations ?? []).find((translation) => translation.locale === baseLocale) ?? null;
  }

  function openBaseLocaleEntry(entry: Entry) {
    const baseTranslation = baseLocaleTranslation(entry);
    if (!baseTranslation) return;
    navigate(`/content/${collectionName}/${baseTranslation.entry_id}`);
  }

  function compareToBaseLocale(entry: Entry) {
    const baseTranslation = baseLocaleTranslation(entry);
    if (!baseTranslation) return;
    navigate(`/content/${collectionName}/${entry.id}?compare_locale=${baseTranslation.locale}`);
  }

  async function createNextTranslation(entry: Entry) {
    if (!app.currentSpace || !canCreateEntries) return;
    const locale = firstMissingLocale(entry);
    if (!locale) return;
    try {
      const res = await contentApi.createTranslation(app.currentSpace.slug, collectionName, {
        source_entry_id: entry.id,
        locale,
        status: "draft",
      });
      toast.success(`Created ${locale} translation`);
      navigate(`/content/${collectionName}/${res.entry.id}`);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to create translation");
    }
  }

  function canQuickPublish(entry: Entry): boolean {
    return canPublishEntries && isReadyToPublish(entry) && !entryMutationBlockedByLease(entry);
  }

  function canQuickSchedule(entry: Entry): boolean {
    return canScheduleEntries && isReadyToPublish(entry) && !entryMutationBlockedByLease(entry);
  }

  function canUnschedule(entry: Entry): boolean {
    return canScheduleEntries && entry.status === "scheduled" && !entryMutationBlockedByLease(entry);
  }

  let selectedDeleteCount = $derived(
    selectedEntries.filter((entry) => canDeleteEntryAction(entry) && !entryMutationBlockedByLease(entry)).length,
  );

  let selectedReadyToPublishCount = $derived(
    selectedEntries.filter((entry) => canQuickPublish(entry)).length,
  );
  let selectedReadyToScheduleCount = $derived(
    selectedEntries.filter((entry) => canQuickSchedule(entry)).length,
  );
  let selectedScheduledCount = $derived(
    selectedEntries.filter((entry) => canUnschedule(entry)).length,
  );
  let selectedRequestReviewCount = $derived(
    selectedEntries.filter((entry) => canApplyReviewStateTransition("in_review", entry)).length,
  );
  let selectedApproveCount = $derived(
    selectedEntries.filter((entry) => canApplyReviewStateTransition("approved", entry)).length,
  );
  let selectedRequestChangesCount = $derived(
    selectedEntries.filter((entry) => canApplyReviewStateTransition("changes_requested", entry)).length,
  );
  let selectedResumeChangesCount = $derived(
    selectedEntries.filter((entry) => canResumeRequestedChanges(entry)).length,
  );
  let selectedOpenBlockersCount = $derived(
    selectedEntries.filter((entry) => canOpenReviewBlockers(entry)).length,
  );
  let selectedPendingSuggestionCount = $derived(
    selectedEntries.filter((entry) => (firstOpenReviewTarget(entry)?.suggested_count ?? 0) > 0).length,
  );
  let selectedBlockedCompareCount = $derived(
    selectedEntries.filter((entry) => canCompareBlockedField(entry)).length,
  );
  let selectedDraftLiveCompareCount = $derived(
    selectedEntries.filter((entry) => entryHasLiveBaseline(entry)).length,
  );
  let selectedMoveToDraftingCount = $derived(
    selectedEntries.filter((entry) => canApplyReviewStateTransition("drafting", entry)).length,
  );
  let selectedAcceptContributionCount = $derived(
    selectedEntries.filter((entry) => canAcceptContribution(entry)).length,
  );
  let selectedRejectContributionCount = $derived(
    selectedEntries.filter((entry) => canRejectContribution(entry)).length,
  );
  let selectedReviewAssignmentCount = $derived(
    canManageReviewAssignments
      ? selectedEntries.filter((entry) => !entryMutationBlockedByLease(entry)).length
      : 0,
  );
  let selectedLeaseBlockedCount = $derived(
    selectedEntries.filter((entry) => entryMutationBlockedByLease(entry)).length,
  );
  let reviewRecoveryContextActive = $derived(
    currentReviewQueue === "needs_my_changes" ||
    currentReviewQueue === "blocked_by_open_threads" ||
    currentReviewQueue === "pending_suggestions" ||
    currentReviewQueue === "applied_suggestions" ||
    currentReviewQueue === "requested_by_me" ||
    currentReviewState === "changes_requested" ||
    currentReviewState === "in_review",
  );
  let nextVisiblePendingSuggestionEntry = $derived(
    entries.find((entry) => (firstOpenReviewTarget(entry)?.suggested_count ?? 0) > 0) ?? null,
  );
  let nextVisibleResumeEntry = $derived(
    entries.find((entry) => canResumeRequestedChanges(entry)) ?? null,
  );
  let nextVisibleBlockedEntry = $derived(
    entries.find((entry) => !canResumeRequestedChanges(entry) && canOpenReviewBlockers(entry)) ?? null,
  );
  let nextVisibleBlockedCompareEntry = $derived(
    entries.find((entry) => canCompareBlockedField(entry)) ?? null,
  );
  let nextVisibleCompareEntry = $derived(
    entries.find((entry) =>
      !canResumeRequestedChanges(entry) &&
      !canOpenReviewBlockers(entry) &&
      entryHasLiveBaseline(entry)
    ) ?? null,
  );
  let showReviewRecoveryStrip = $derived(
    reviewRecoveryContextActive && Boolean(nextVisiblePendingSuggestionEntry || nextVisibleResumeEntry || nextVisibleBlockedEntry || nextVisibleCompareEntry),
  );

  function openFirstSelectedRecoveryEntry(mode: "pending_suggestion" | "resume" | "blockers" | "blocked_compare" | "compare") {
    const matcher =
      mode === "pending_suggestion"
        ? ((entry: Entry) => (firstOpenReviewTarget(entry)?.suggested_count ?? 0) > 0)
        : mode === "resume"
        ? canResumeRequestedChanges
        : mode === "blockers"
          ? canOpenReviewBlockers
          : mode === "blocked_compare"
            ? canCompareBlockedField
          : entryHasLiveBaseline;
    const matchCount = selectedEntries.filter((entry) => matcher(entry)).length;
    const firstEntry = selectedEntries.find((entry) => matcher(entry)) ?? null;
    if (!firstEntry) return;
    if (matchCount > 1) {
      toast.success(`Opening the first of ${matchCount} matching entries.`);
    }
    if (mode === "pending_suggestion") {
      openBlockedReview(firstEntry);
      return;
    }
    if (mode === "resume") {
      resumeRequestedChanges(firstEntry);
      return;
    }
    if (mode === "blockers") {
      openBlockedReview(firstEntry);
      return;
    }
    if (mode === "blocked_compare") {
      openBlockedFieldCompare(firstEntry);
      return;
    }
    openDraftLiveCompare(firstEntry);
  }

  function formatDate(dateStr: string): string {
    return new Date(dateStr).toLocaleDateString(undefined, {
      month: "short",
      day: "numeric",
      year: "numeric",
    });
  }

  // Prototype: mock view counts per entry (seeded from entry id hash)
  function getViewCount(entry: Entry): number {
    let hash = 0;
    const id = entry.id;
    for (let i = 0; i < id.length; i++) {
      hash = ((hash << 5) - hash + id.charCodeAt(i)) | 0;
    }
    return Math.abs(hash) % 5000;
  }

  function formatViewCount(n: number): string {
    if (n >= 1000) return (n / 1000).toFixed(1).replace(/\.0$/, "") + "k";
    return String(n);
  }

  function updateFieldFilter(fieldName: string, value: string) {
    if (value.trim() === "") {
      const next = { ...fieldFilters };
      delete next[fieldName];
      fieldFilters = next;
    } else {
      fieldFilters = { ...fieldFilters, [fieldName]: value };
    }
    page = 1;
    loadEntries();
  }

  async function deleteEntry(entry: Entry) {
    if (!app.currentSpace || !canDeleteEntryAction(entry)) return;
    if (entryMutationBlockedByLease(entry)) {
      toast.error(leaseStatusHint(entry) ?? "Another editor currently holds the editing lock.");
      return;
    }
    deleting = true;
    try {
      await contentApi.delete(app.currentSpace.slug, collectionName, entry.id);
      toast.success("Entry deleted");
      showDeleteDialog = false;
      deleteTarget = null;
      await loadEntries();
    } catch {
      toast.error("Failed to delete entry");
    } finally {
      deleting = false;
    }
  }

  async function bulkDelete() {
    if (!app.currentSpace || selectedIds.size === 0) return;
    const deletableEntries = selectedEntries.filter((entry) => canDeleteEntryAction(entry) && !entryMutationBlockedByLease(entry));
    if (deletableEntries.length === 0) return;
    bulkDeleting = true;
    try {
      const promises = deletableEntries.map((entry) =>
        contentApi.delete(app.currentSpace!.slug, collectionName, entry.id),
      );
      await Promise.all(promises);
      toast.success(deletableEntries.length === 1 ? "1 entry deleted" : `${deletableEntries.length} entries deleted`);
      if (selectedEntries.length > deletableEntries.length) {
        toast.error("Some selected entries were skipped because another editor currently holds the lock.");
      }
      selectedIds = new Set();
      await loadEntries();
    } catch {
      toast.error("Some entries failed to delete");
    } finally {
      bulkDeleting = false;
    }
  }

  async function quickPublishEntry(entry: Entry) {
    if (!app.currentSpace || !canQuickPublish(entry)) return;
    if (entryMutationBlockedByLease(entry)) {
      toast.error(leaseStatusHint(entry) ?? "Another editor currently holds the editing lock.");
      return;
    }
    try {
      await contentApi.patch(app.currentSpace.slug, collectionName, entry.id, { status: "published" });
      toast.success("Entry published");
      await loadEntries();
    } catch (err) {
      toast.error(liveActionErrorMessage(err, "Failed to publish entry"));
    }
  }

  async function bulkPublishSelected() {
    if (!app.currentSpace || !canPublishEntries) return;
    const publishableEntries = selectedEntries.filter((entry) => canQuickPublish(entry));
    if (publishableEntries.length === 0) return;
    bulkPublishing = true;
    try {
      await Promise.all(
        publishableEntries.map((entry) =>
          contentApi.patch(app.currentSpace!.slug, collectionName, entry.id, { status: "published" }),
        ),
      );
      toast.success(
        publishableEntries.length === 1
          ? "1 entry published"
          : `${publishableEntries.length} entries published`,
      );
      if (selectedEntries.length > publishableEntries.length) {
        toast.error("Some selected entries were skipped because they are locked or not ready for live workflow changes.");
      }
      selectedIds = new Set();
      await loadEntries();
    } catch (err) {
      toast.error(liveActionErrorMessage(err, "Failed to publish selected entries"));
    } finally {
      bulkPublishing = false;
    }
  }

  function defaultScheduleInputValue(): string {
    const now = new Date();
    now.setMinutes(now.getMinutes() + 60);
    now.setSeconds(0, 0);
    const timezoneOffset = now.getTimezoneOffset();
    const local = new Date(now.getTime() - timezoneOffset * 60_000);
    return local.toISOString().slice(0, 16);
  }

  function serializedScheduleAt(value: string): string | null {
    if (!value) return null;
    const parsed = new Date(value);
    if (Number.isNaN(parsed.getTime())) return null;
    return parsed.toISOString();
  }

  function openScheduleDialog(entriesToSchedule: Entry[]) {
    if (entriesToSchedule.length === 0) return;
    pendingScheduleEntries = entriesToSchedule;
    scheduleAt = defaultScheduleInputValue();
    showScheduleDialog = true;
  }

  async function submitScheduleEntries() {
    if (!app.currentSpace || pendingScheduleEntries.length === 0) return;
    const normalizedScheduledAt = serializedScheduleAt(scheduleAt);
    if (!normalizedScheduledAt) {
      toast.error("Choose a valid schedule time first");
      return;
    }
    bulkScheduling = true;
    try {
      const eligibleEntries = pendingScheduleEntries.filter((entry) => !entryMutationBlockedByLease(entry));
      if (eligibleEntries.length === 0) {
        toast.error("These entries are currently locked by another editor. Open the entry to coordinate or take over the lock first.");
        return;
      }
      const results = await Promise.allSettled(
        eligibleEntries.map((entry) =>
          contentApi.schedule(
            app.currentSpace!.slug,
            collectionName,
            entry.id,
            normalizedScheduledAt,
            entry.current_version,
          ).then((res) => ({ entry, saved: res.entry })),
        ),
      );
      let successCount = 0;
      let firstError: unknown = null;
      for (const result of results) {
        if (result.status === "fulfilled") {
          successCount += 1;
          Object.assign(result.value.entry, result.value.saved);
        } else if (!firstError) {
          firstError = result.reason;
        }
      }
      if (successCount > 0) {
        toast.success(
          successCount === 1
            ? "Entry scheduled for publishing"
            : `${successCount} entries scheduled for publishing`,
        );
        if (pendingScheduleEntries.length > eligibleEntries.length) {
          toast.error("Some selected entries were skipped because another editor currently holds the lock.");
        }
      }
      if (firstError) {
        toast.error(liveActionErrorMessage(firstError, successCount > 0 ? "Some entries failed to schedule" : "Failed to schedule entries"));
      }
      if (successCount > 0) {
        if (pendingScheduleEntries.length > 1) {
          selectedIds = new Set();
        }
        await loadEntries();
      }
    } finally {
      bulkScheduling = false;
      showScheduleDialog = false;
      pendingScheduleEntries = [];
      scheduleAt = "";
    }
  }

  async function unscheduleEntries(entriesToUnschedule: Entry[]) {
    if (!app.currentSpace || entriesToUnschedule.length === 0) return;
    const eligibleEntries = entriesToUnschedule.filter((entry) => !entryMutationBlockedByLease(entry));
    if (eligibleEntries.length === 0) {
      toast.error("These entries are currently locked by another editor. Open the entry to coordinate or take over the lock first.");
      return;
    }
    bulkUnscheduling = true;
    try {
      const results = await Promise.allSettled(
        eligibleEntries.map((entry) =>
          contentApi.patch(app.currentSpace!.slug, collectionName, entry.id, {
            status: "draft",
            scheduled_at: null,
            expected_version: entry.current_version,
          }).then((res) => ({ entry, saved: res.entry })),
        ),
      );
      let successCount = 0;
      let firstError: unknown = null;
      for (const result of results) {
        if (result.status === "fulfilled") {
          successCount += 1;
          Object.assign(result.value.entry, result.value.saved);
        } else if (!firstError) {
          firstError = result.reason;
        }
      }
      if (successCount > 0) {
        toast.success(
          successCount === 1
            ? "Schedule cleared"
            : `Cleared schedules for ${successCount} entries`,
        );
        if (entriesToUnschedule.length > eligibleEntries.length) {
          toast.error("Some selected entries were skipped because another editor currently holds the lock.");
        }
      }
      if (firstError) {
        toast.error(firstError instanceof Error ? firstError.message : successCount > 0 ? "Some schedules failed to clear" : "Failed to clear schedule");
      }
      if (successCount > 0) {
        if (entriesToUnschedule.length > 1) {
          selectedIds = new Set();
        }
        await loadEntries();
      }
    } finally {
      bulkUnscheduling = false;
    }
  }

  async function ensureReviewParticipantsLoaded() {
    if (!app.currentSpace || reviewParticipantsLoading || reviewParticipants.length > 0 || !canManageReviewAssignments) return;
    reviewParticipantsLoading = true;
    try {
      const res = await contentApi.listReviewParticipants(app.currentSpace.slug, collectionName);
      reviewParticipants = res.reviewers ?? [];
    } catch {
      reviewParticipants = [];
      toast.error("Failed to load reviewers");
    } finally {
      reviewParticipantsLoading = false;
    }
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

  function openReviewerDialog(entriesToAssign: Entry[]) {
    if (!canManageReviewAssignments || entriesToAssign.length === 0) return;
    const eligibleEntries = entriesToAssign.filter((entry) => !entryMutationBlockedByLease(entry));
    if (eligibleEntries.length === 0) {
      toast.error("These entries are currently locked by another editor. Open the entry to coordinate or take over the lock first.");
      return;
    }
    if (eligibleEntries.length < entriesToAssign.length) {
      toast.error("Some selected entries were skipped because another editor currently holds the lock.");
    }
    pendingReviewerEntries = eligibleEntries;
    selectedReviewerIds = sharedReviewerIds(eligibleEntries);
    showReviewerDialog = true;
    void ensureReviewParticipantsLoaded();
  }

  async function saveReviewAssignees() {
    if (!app.currentSpace || pendingReviewerEntries.length === 0) return;
    reviewAssigneesMutating = true;
    try {
      const eligibleEntries = pendingReviewerEntries.filter((entry) => !entryMutationBlockedByLease(entry));
      if (eligibleEntries.length === 0) {
        toast.error("These entries are currently locked by another editor. Open the entry to coordinate or take over the lock first.");
        return;
      }
      const results = await Promise.allSettled(
        eligibleEntries.map((entry) =>
          contentApi.updateReviewAssignees(
            app.currentSpace!.slug,
            collectionName,
            entry.id,
            { user_ids: selectedReviewerIds },
          ).then((res) => ({ entry, reviewState: res.review_state })),
        ),
      );
      let successCount = 0;
      let reopenedApprovalCount = 0;
      let firstError: unknown = null;
      for (const result of results) {
        if (result.status === "fulfilled") {
          successCount += 1;
          const previousStatus = result.value.entry.review_state?.status;
          result.value.entry.review_state = result.value.reviewState;
          if (previousStatus === "approved" && result.value.reviewState.status !== "approved") {
            reopenedApprovalCount += 1;
          }
        } else if (!firstError) {
          firstError = result.reason;
        }
      }
      if (successCount > 0) {
        toast.success(
          successCount === 1
            ? "Reviewers updated"
            : `Reviewers updated for ${successCount} entries`,
        );
        if (pendingReviewerEntries.length > eligibleEntries.length) {
          toast.error("Some selected entries were skipped because another editor currently holds the lock.");
        }
        if (reopenedApprovalCount > 0) {
          toast.info(
            reopenedApprovalCount === 1
              ? "One approval was reopened because assigned approvers changed."
              : `${reopenedApprovalCount} approvals were reopened because assigned approvers changed.`,
          );
        }
      }
      if (firstError) {
        toast.error(firstError instanceof Error ? firstError.message : successCount > 0 ? "Some reviewer updates failed" : "Failed to update reviewers");
      }
      if (successCount > 0) {
        if (pendingReviewerEntries.length > 1) {
          selectedIds = new Set();
        }
        await loadEntries();
      }
    } finally {
      reviewAssigneesMutating = false;
      showReviewerDialog = false;
      pendingReviewerEntries = [];
      selectedReviewerIds = [];
    }
  }

  // --- Kanban View ---
  let kanbanGroupField = $state("status");

  let kanbanGroupOptions = $derived.by(() => {
    if (kanbanGroupField === "status") {
      return collectionStatuses
        .filter((status) => status.value !== "all")
        .map((status) => status.value);
    }
    if (kanbanGroupField === "review_state") {
      return REVIEW_STATE_OPTIONS
        .filter((state) => state.value !== "all")
        .map((state) => state.value);
    }
    if (kanbanGroupField === "contribution_state") {
      return CONTRIBUTION_STATE_OPTIONS
        .filter((state) => state.value !== "all")
        .map((state) => state.value);
    }
    const field = schemaFields.find((f) => f.name === kanbanGroupField);
    if (field?.type === "select" && Array.isArray(field.options)) {
      return field.options.map(String);
    }
    return [];
  });

  let kanbanGroupableFields = $derived(
    [
      { name: "status", label: "Status" },
      ...(canReviewEntries || canApproveEntries ? [{ name: "review_state", label: "Review state" }] : []),
      ...(contributionEnabled ? [{ name: "contribution_state", label: "Contribution state" }] : []),
      ...schemaFields.filter((f) => f.type === "select" && Array.isArray(f.options)).map((f) => ({ name: f.name, label: f.label || f.name })),
    ],
  );

  let kanbanColumns = $derived.by(() => {
    const cols: Record<string, Entry[]> = {};
    for (const opt of kanbanGroupOptions) {
      cols[opt] = [];
    }
    for (const entry of entries) {
      const val =
        kanbanGroupField === "status"
          ? entry.status
          : kanbanGroupField === "review_state"
            ? resolvedReviewState(entry)
            : kanbanGroupField === "contribution_state"
              ? (resolvedContributionState(entry) ?? "accepted")
            : String(entry.data[kanbanGroupField] ?? "");
      if (cols[val]) {
        cols[val].push(entry);
      } else {
        if (!cols["_other"]) cols["_other"] = [];
        cols["_other"].push(entry);
      }
    }
    return cols;
  });

  let draggingEntry = $state<Entry | null>(null);
  let dragOverColumn = $state<string | null>(null);

  function handleKanbanDragStart(entry: Entry) {
    draggingEntry = entry;
  }

  function handleKanbanDragOver(e: DragEvent, column: string) {
    e.preventDefault();
    dragOverColumn = column;
  }

  async function handleKanbanDrop(column: string) {
    if (!draggingEntry || !app.currentSpace) return;
    const entry = draggingEntry;
    draggingEntry = null;
    dragOverColumn = null;

    // Update entry status/field
    if (kanbanGroupField === "status") {
      const nextStatus = column as Entry["status"];
      if (entry.status === nextStatus) return;
      if (entryMutationBlockedByLease(entry)) {
        toast.error(leaseStatusHint(entry) ?? "Another editor currently holds the editing lock.");
        return;
      }
      try {
        await contentApi.patch(app.currentSpace.slug, collectionName, entry.id, { status: nextStatus });
        entry.status = nextStatus;
        toast.success(`Moved to ${nextStatus}`);
        await loadEntries();
      } catch {
        toast.error("Failed to update entry");
      }
    } else if (kanbanGroupField === "review_state") {
      if (!canApplyReviewStateTransition(column as EntryReviewState["status"], entry)) return;
      if (resolvedReviewState(entry) === column) return;
      openReviewDecisionDialog(entry, column as EntryReviewState["status"]);
    } else if (kanbanGroupField === "contribution_state") {
      if (!canApplyContributionStateTransition(column as EntryContributionState["status"], entry)) return;
      if (resolvedContributionState(entry) === column) return;
      openContributionDecisionDialog(entry, column as EntryContributionState["status"]);
    } else {
      const currentVal = String(entry.data[kanbanGroupField] ?? "");
      if (currentVal === column) return;
      if (entryMutationBlockedByLease(entry)) {
        toast.error(leaseStatusHint(entry) ?? "Another editor currently holds the editing lock.");
        return;
      }
      try {
        await contentApi.patch(app.currentSpace.slug, collectionName, entry.id, {
          data: { ...entry.data, [kanbanGroupField]: column },
        });
        toast.success(`Moved to ${column}`);
        await loadEntries();
      } catch {
        toast.error("Failed to update entry");
      }
    }
  }

  function canApplyReviewStateTransition(nextStatus: EntryReviewState["status"], entry?: Entry): boolean {
    if (entry && entryMutationBlockedByLease(entry)) return false;
    switch (nextStatus) {
      case "in_review":
        if (entry && assignedReviewerRequired() && (entry.review_state?.assignees?.length ?? 0) === 0) return false;
        if (entry && assignedReviewerRequired() && approvalCapableAssignedReviewers(entry) < (entry.review_state?.required_approvals ?? requiredApprovals)) return false;
        return canReviewEntries;
      case "drafting":
        return canReviewEntries;
      case "approved":
        if (entry && selfApprovalBlocked(entry)) return false;
        if (entry?.review_state?.current_user_approved) return false;
        if (entry && assignedReviewerRequired() && !currentUserAssignedReviewer(entry)) return false;
        return canApproveEntries;
      case "changes_requested":
        if (entry && assignedReviewerRequired() && !currentUserAssignedReviewer(entry)) return false;
        return canApproveEntries;
      default:
        return false;
    }
  }

  function canApplyContributionStateTransition(nextStatus: EntryContributionState["status"], entry?: Entry): boolean {
    if (!entry || !canManageContribution(entry)) return false;
    if (entryMutationBlockedByLease(entry)) return false;
    const currentState = resolvedContributionState(entry);
    if (!currentState || currentState === nextStatus) return false;
    switch (nextStatus) {
      case "accepted":
        return currentState === "proposed" || currentState === "rejected";
      case "rejected":
        return currentState === "proposed";
      case "proposed":
        return currentState === "accepted" || currentState === "rejected";
      default:
        return false;
    }
  }

  async function submitReviewDecision(entriesToUpdate: Entry[], nextStatus: EntryReviewState["status"]) {
    if (!app.currentSpace || entriesToUpdate.length === 0) return;
    try {
      const results = await Promise.allSettled(
        entriesToUpdate.map((entry) =>
          contentApi.updateReviewState(
            app.currentSpace!.slug,
            collectionName,
            entry.id,
            { status: nextStatus, note: reviewDecisionNote.trim() || undefined },
          ).then((res) => ({ entry, reviewState: res.review_state })),
        ),
      );
      let successCount = 0;
      let partialApprovalCount = 0;
      let firstError: unknown = null;
      let firstSuccessfulReviewState: EntryReviewState | null = null;
      for (const result of results) {
        if (result.status === "fulfilled") {
          successCount += 1;
          result.value.entry.review_state = result.value.reviewState;
          if (!firstSuccessfulReviewState) {
            firstSuccessfulReviewState = result.value.reviewState;
          }
          if (nextStatus === "approved" && result.value.reviewState.status !== "approved") {
            partialApprovalCount += 1;
          }
        } else if (!firstError) {
          firstError = result.reason;
        }
      }
      if (successCount > 0) {
        if (nextStatus === "in_review") {
          toast.success(successCount === 1 ? "Review requested" : `Review requested for ${successCount} entries`);
        } else if (nextStatus === "approved") {
          if (successCount === 1) {
            toast.success(
              partialApprovalCount > 0 && firstSuccessfulReviewState
                ? `Approval recorded (${firstSuccessfulReviewState.approval_count}/${firstSuccessfulReviewState.required_approvals})`
                : "Entry approved",
            );
          } else if (partialApprovalCount > 0) {
            toast.success(`Recorded approvals for ${successCount} entries`);
          } else {
            toast.success(`Approved ${successCount} entries`);
          }
        } else if (nextStatus === "changes_requested") {
          toast.success(successCount === 1 ? "Changes requested" : `Requested changes for ${successCount} entries`);
        } else {
          toast.success(successCount === 1 ? "Moved back to drafting" : `Moved ${successCount} entries back to drafting`);
        }
      }
      if (firstError) {
        if (firstError instanceof ApiError && firstError.data && typeof firstError.data === "object" && "code" in firstError.data && firstError.data.code === "review_approvers_required") {
          toast.error("Assign enough approval-capable reviewers before moving these entries into review.");
        } else if (firstError instanceof Error) {
          toast.error(firstError.message);
        } else {
          toast.error(successCount > 0 ? "Some review actions failed" : "Failed to update review state");
        }
      }
      if (successCount > 0) {
        if (pendingReviewEntries.length > 1) {
          selectedIds = new Set();
        }
        await loadEntries();
      }
    } finally {
      showReviewDecisionDialog = false;
      pendingReviewEntries = [];
      pendingReviewStatus = null;
      reviewDecisionNote = "";
    }
  }

  function openReviewDecisionDialog(entry: Entry, nextStatus: EntryReviewState["status"]) {
    pendingReviewEntries = [entry];
    pendingReviewStatus = nextStatus;
    reviewDecisionNote = "";
    showReviewDecisionDialog = true;
  }

  function openBulkReviewDecisionDialog(nextStatus: EntryReviewState["status"]) {
    const eligibleEntries = selectedEntries.filter((entry) => canApplyReviewStateTransition(nextStatus, entry));
    if (eligibleEntries.length === 0) return;
    pendingReviewEntries = eligibleEntries;
    pendingReviewStatus = nextStatus;
    reviewDecisionNote = "";
    showReviewDecisionDialog = true;
  }

  async function confirmReviewDecision() {
    if (pendingReviewEntries.length === 0 || !pendingReviewStatus) return;
    await submitReviewDecision(pendingReviewEntries, pendingReviewStatus);
  }

  function contributionDecisionActionLabel(value: EntryContributionState["status"] | null): string {
    switch (value) {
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

  function contributionDecisionDescription(value: EntryContributionState["status"] | null): string {
    switch (value) {
      case "accepted":
        return "Accept this contribution so it can move through the normal editorial workflow.";
      case "rejected":
        return "Explain why this contribution is being rejected. This note is required.";
      case "proposed":
        return "Move this contribution back into the inbox for another pass.";
      default:
        return "Update the contribution inbox state.";
    }
  }

  function contributionDecisionNoteRequired(value: EntryContributionState["status"] | null): boolean {
    return value === "rejected";
  }

  function openContributionDecisionDialog(entry: Entry, nextStatus: EntryContributionState["status"]) {
    pendingContributionEntries = [entry];
    pendingContributionStatus = nextStatus;
    contributionDecisionNote = "";
    showContributionDecisionDialog = true;
  }

  function openBulkContributionDecisionDialog(nextStatus: EntryContributionState["status"]) {
    const eligibleEntries = selectedEntries.filter((entry) =>
      nextStatus === "accepted" ? canAcceptContribution(entry) : nextStatus === "rejected" ? canRejectContribution(entry) : false,
    );
    if (eligibleEntries.length === 0) return;
    pendingContributionEntries = eligibleEntries;
    pendingContributionStatus = nextStatus;
    contributionDecisionNote = "";
    showContributionDecisionDialog = true;
  }

  async function confirmContributionDecision() {
    if (!app.currentSpace || pendingContributionEntries.length === 0 || !pendingContributionStatus) return;
    const nextStatus = pendingContributionStatus;
    contributionStateMutating = true;
    try {
      const results = await Promise.allSettled(
        pendingContributionEntries.map((entry) =>
          contentApi.updateContributionState(
            app.currentSpace!.slug,
            collectionName,
            entry.id,
            { status: nextStatus, note: contributionDecisionNote.trim() || undefined },
          ).then((res) => ({ entry, contributionState: res.contribution_state })),
        ),
      );

      let successCount = 0;
      let firstError: unknown = null;
      for (const result of results) {
        if (result.status === "fulfilled") {
          successCount += 1;
          result.value.entry.contribution_state = result.value.contributionState;
        } else if (!firstError) {
          firstError = result.reason;
        }
      }

      if (successCount > 0) {
        toast.success(
          nextStatus === "accepted"
            ? successCount === 1 ? "Contribution accepted" : `Accepted ${successCount} contributions`
            : successCount === 1 ? "Contribution rejected" : `Rejected ${successCount} contributions`,
        );
        if (pendingContributionEntries.length > 1) {
          selectedIds = new Set();
        }
        await loadEntries();
      }
      if (firstError) {
        toast.error(firstError instanceof Error ? firstError.message : "Failed to update contribution state");
      }
    } finally {
      contributionStateMutating = false;
      showContributionDecisionDialog = false;
      pendingContributionEntries = [];
      pendingContributionStatus = null;
      contributionDecisionNote = "";
    }
  }

  // --- Calendar View ---
  let calendarDate = $state(new Date());
  let calendarMonth = $derived(calendarDate.getMonth());
  let calendarYear = $derived(calendarDate.getFullYear());

  let calendarDateField = $state("");

  // Auto-select a date field
  $effect(() => {
    if (!calendarDateField && schemaFields.length > 0) {
      const dateField = schemaFields.find((f) => f.type === "date");
      calendarDateField = dateField?.name ?? "created_at";
    }
  });

  let dateFields = $derived([
    { name: "created_at", label: "Created" },
    { name: "updated_at", label: "Updated" },
    ...schemaFields
      .filter((f) => f.type === "date")
      .map((f) => ({ name: f.name, label: f.label || f.name })),
  ]);

  let calendarDays = $derived.by(() => {
    const firstDay = new Date(calendarYear, calendarMonth, 1);
    const lastDay = new Date(calendarYear, calendarMonth + 1, 0);
    const startOffset = firstDay.getDay(); // 0=Sun
    const totalDays = lastDay.getDate();

    const days: { date: number; month: number; year: number; entries: Entry[]; isCurrentMonth: boolean }[] = [];

    // Previous month padding
    const prevMonth = new Date(calendarYear, calendarMonth, 0);
    for (let i = startOffset - 1; i >= 0; i--) {
      days.push({
        date: prevMonth.getDate() - i,
        month: calendarMonth - 1,
        year: calendarYear,
        entries: [],
        isCurrentMonth: false,
      });
    }

    // Current month
    for (let d = 1; d <= totalDays; d++) {
      const dayEntries = entries.filter((e) => {
        const dateVal = calendarDateField === "created_at" || calendarDateField === "updated_at"
          ? e[calendarDateField as keyof Entry]
          : e.data[calendarDateField];
        if (!dateVal) return false;
        const entryDate = new Date(String(dateVal));
        return entryDate.getDate() === d && entryDate.getMonth() === calendarMonth && entryDate.getFullYear() === calendarYear;
      });
      days.push({ date: d, month: calendarMonth, year: calendarYear, entries: dayEntries, isCurrentMonth: true });
    }

    // Next month padding
    const remaining = 42 - days.length;
    for (let d = 1; d <= remaining; d++) {
      days.push({ date: d, month: calendarMonth + 1, year: calendarYear, entries: [], isCurrentMonth: false });
    }

    return days;
  });

  function prevMonth() {
    calendarDate = new Date(calendarYear, calendarMonth - 1, 1);
  }

  function nextMonth() {
    calendarDate = new Date(calendarYear, calendarMonth + 1, 1);
  }

  function goToToday() {
    calendarDate = new Date();
  }

  let calendarMonthLabel = $derived(
    calendarDate.toLocaleDateString("en-US", { month: "long", year: "numeric" }),
  );

  let today = $derived.by(() => {
    const now = new Date();
    return { date: now.getDate(), month: now.getMonth(), year: now.getFullYear() };
  });

  // --- View persistence ---
  $effect(() => {
    const saved = localStorage.getItem(`dhi-view-${collectionName}`);
    if (saved && ["table", "list", "grid", "kanban", "calendar"].includes(saved)) {
      viewMode = saved as ViewMode;
    }
  });

  $effect(() => {
    localStorage.setItem(`dhi-view-${collectionName}`, viewMode);
  });

  // --- Saved filter presets ---
  interface FilterPreset {
    name: string;
    status: string;
    contributionState?: "all" | EntryContributionState["status"];
    contributionQueue?: ContributionQueueFilter;
    editingQueue?: EditingQueueFilter;
    translationQueue?: TranslationQueueFilter;
    reviewState?: "all" | EntryReviewState["status"];
    reviewAssignee?: "all" | "me";
    reviewQueue?: ReviewQueueFilter;
    searchQuery: string;
    activeLocale: string;
    fieldFilters: Record<string, string>;
    sortField: string;
    sortOrder: "asc" | "desc";
    viewMode: ViewMode;
  }

  let savedPresets = $state<FilterPreset[]>([]);
  let showSavePreset = $state(false);
  let presetName = $state("");

  // Load presets from localStorage
  $effect(() => {
    const stored = localStorage.getItem(`dhi-presets-${collectionName}`);
    if (stored) {
      try { savedPresets = JSON.parse(stored); } catch { /* ignore */ }
    }
  });

  function savePreset() {
    if (!presetName.trim()) return;
    const preset: FilterPreset = {
      name: presetName.trim(),
      status: currentStatus,
      contributionState: currentContributionState,
      contributionQueue: currentContributionQueue,
      editingQueue: currentEditingQueue,
      translationQueue: currentTranslationQueue,
      reviewState: currentReviewState,
      reviewAssignee: currentReviewAssignee,
      reviewQueue: currentReviewQueue,
      searchQuery,
      activeLocale,
      fieldFilters: { ...fieldFilters },
      sortField,
      sortOrder,
      viewMode,
    };
    const nextPresets = [
      ...savedPresets.filter((item) => item.name !== preset.name),
      preset,
    ];
    savedPresets = nextPresets;
    localStorage.setItem(`dhi-presets-${collectionName}`, JSON.stringify(nextPresets));
    showSavePreset = false;
    presetName = "";
    toast.success("Filter preset saved");
  }

  function applyPreset(preset: FilterPreset) {
    currentStatus = preset.status;
    currentContributionState = preset.contributionState ?? "all";
    currentContributionQueue = preset.contributionQueue ?? "all";
    currentEditingQueue = preset.editingQueue ?? "all";
    currentTranslationQueue = preset.translationQueue ?? "all";
    currentReviewState = preset.reviewState ?? "all";
    currentReviewAssignee = preset.reviewAssignee ?? "all";
    currentReviewQueue = preset.reviewQueue ?? "all";
    searchQuery = preset.searchQuery;
    activeLocale = preset.activeLocale || defaultLocale;
    fieldFilters = { ...preset.fieldFilters };
    sortField = preset.sortField;
    sortOrder = preset.sortOrder;
    viewMode = preset.viewMode ?? "table";
    page = 1;
    loadEntries();
    toast.info(`Applied preset: ${preset.name}`);
  }

  function deletePreset(name: string) {
    const nextPresets = savedPresets.filter((p) => p.name !== name);
    savedPresets = nextPresets;
    localStorage.setItem(`dhi-presets-${collectionName}`, JSON.stringify(nextPresets));
  }

  // --- View configuration per collection ---
  interface ViewConfig {
    defaultView: ViewMode;
    enabledViews: Record<ViewMode, boolean>;
  }

  let showViewConfig = $state(false);
  let viewConfig = $state<ViewConfig>({
    defaultView: "table",
    enabledViews: { table: true, list: true, grid: true, kanban: true, calendar: true },
  });

  // Load view config from localStorage
  $effect(() => {
    const stored = localStorage.getItem(`dhi-viewconfig-${collectionName}`);
    if (stored) {
      try {
        viewConfig = JSON.parse(stored);
      } catch { /* ignore */ }
    }
  });

  function saveViewConfig() {
    localStorage.setItem(`dhi-viewconfig-${collectionName}`, JSON.stringify(viewConfig));
    // If current view is disabled, switch to default
    if (!viewConfig.enabledViews[viewMode]) {
      viewMode = viewConfig.defaultView;
    }
    showViewConfig = false;
    toast.success("View settings saved");
  }

  let enabledViewModes = $derived(
    (["table", "list", "grid", "kanban", "calendar"] as ViewMode[]).filter(
      (v) => viewConfig.enabledViews[v],
    ),
  );

  const VIEW_MODE_LABELS: Record<ViewMode, string> = {
    table: "Table",
    list: "List",
    grid: "Grid",
    kanban: "Kanban",
    calendar: "Calendar",
  };

  type ActiveFilterChip = {
    key:
      | "search"
      | "status"
      | "contribution_state"
      | "review_state"
      | "review_assignee"
      | "review_queue"
      | "contribution_queue"
      | "editing_queue"
      | "translation_queue"
      | "field_filters"
      | "locale";
    label: string;
    icon: typeof Search;
  };

  type WorkflowHighlight = {
    key: string;
    label: string;
    helper: string;
    count: number;
    tone: "default" | "secondary" | "outline";
    icon: typeof Check;
    onSelect: () => void;
  };

  let activeFieldFilterCount = $derived(Object.keys(fieldFilters).length);
  let advancedFilterCount = $derived(
    Number(currentContributionState !== "all") +
    Number(currentReviewState !== "all") +
    Number(currentReviewAssignee !== "all") +
    Number(currentReviewQueue !== "all") +
    Number(currentContributionQueue !== "all") +
    Number(currentEditingQueue !== "all") +
    Number(currentTranslationQueue !== "all") +
    activeFieldFilterCount +
    Number(localizationActive && activeLocale !== defaultLocale),
  );
  let activeFilterChips = $derived.by(() => {
    const chips: ActiveFilterChip[] = [];
    if (searchQuery.trim()) {
      chips.push({ key: "search", label: `Search: ${searchQuery.trim()}`, icon: Search });
    }
    if (currentStatus !== "all") {
      chips.push({
        key: "status",
        label: collectionStatuses.find((status) => status.value === currentStatus)?.label ?? currentStatus,
        icon: FileText,
      });
    }
    if (currentContributionState !== "all") {
      chips.push({
        key: "contribution_state",
        label: CONTRIBUTION_STATE_OPTIONS.find((option) => option.value === currentContributionState)?.label ?? currentContributionState,
        icon: Sparkles,
      });
    }
    if (currentReviewState !== "all") {
      chips.push({
        key: "review_state",
        label: REVIEW_STATE_OPTIONS.find((option) => option.value === currentReviewState)?.label ?? currentReviewState,
        icon: Check,
      });
    }
    if (currentReviewAssignee !== "all") {
      chips.push({ key: "review_assignee", label: "Assigned to me", icon: Bookmark });
    }
    if (currentReviewQueue !== "all") {
      chips.push({
        key: "review_queue",
        label: reviewQueueOptions.find((option) => option.value === currentReviewQueue)?.label ?? currentReviewQueue,
        icon: AlertCircle,
      });
    }
    if (currentContributionQueue !== "all") {
      chips.push({
        key: "contribution_queue",
        label: contributionQueueOptions.find((option) => option.value === currentContributionQueue)?.label ?? currentContributionQueue,
        icon: Sparkles,
      });
    }
    if (currentEditingQueue !== "all") {
      chips.push({
        key: "editing_queue",
        label: editingQueueOptions.find((option) => option.value === currentEditingQueue)?.label ?? currentEditingQueue,
        icon: Lock,
      });
    }
    if (currentTranslationQueue !== "all") {
      chips.push({
        key: "translation_queue",
        label: translationQueueOptions.find((option) => option.value === currentTranslationQueue)?.label ?? currentTranslationQueue,
        icon: Globe,
      });
    }
    if (activeFieldFilterCount > 0) {
      chips.push({
        key: "field_filters",
        label: `${activeFieldFilterCount} field ${activeFieldFilterCount === 1 ? "filter" : "filters"}`,
        icon: Filter,
      });
    }
    if (localizationActive && activeLocale !== defaultLocale) {
      chips.push({
        key: "locale",
        label: availableLocales.find((locale) => locale.code === activeLocale)?.label ?? activeLocale,
        icon: Languages,
      });
    }
    return chips;
  });
  let workflowHighlights = $derived.by(() => {
    const highlights: WorkflowHighlight[] = [];
    if (canApproveEntries && reviewQueueSummary.needs_my_approval > 0) {
      highlights.push({
        key: "needs_my_approval",
        label: "Needs your approval",
        helper: "Reviews currently waiting on you",
        count: reviewQueueSummary.needs_my_approval,
        tone: "default",
        icon: Check,
        onSelect: () => applyReviewQueue("needs_my_approval"),
      });
    }
    if (canUpdateEntries && reviewQueueSummary.needs_my_changes > 0) {
      highlights.push({
        key: "needs_my_changes",
        label: "Needs your changes",
        helper: "Drafts returned for another pass",
        count: reviewQueueSummary.needs_my_changes,
        tone: "secondary",
        icon: Pencil,
        onSelect: () => applyReviewQueue("needs_my_changes"),
      });
    }
    if (canManageContributions && contributionQueueSummary.needs_triage > 0) {
      highlights.push({
        key: "needs_triage",
        label: "Needs triage",
        helper: "Incoming contributions awaiting a decision",
        count: contributionQueueSummary.needs_triage,
        tone: "default",
        icon: Sparkles,
        onSelect: () => applyContributionQueue("needs_triage"),
      });
    }
    if (reviewQueueSummary.overdue_review > 0) {
      highlights.push({
        key: "overdue_review",
        label: "Overdue review",
        helper: "Items slipping past the workflow target",
        count: reviewQueueSummary.overdue_review,
        tone: "secondary",
        icon: AlertCircle,
        onSelect: () => applyReviewQueue("overdue_review"),
      });
    }
    if (reviewQueueSummary.escalated_review > 0) {
      highlights.push({
        key: "escalated_review",
        label: "Escalated review",
        helper: "Needs active follow-up now",
        count: reviewQueueSummary.escalated_review,
        tone: "outline",
        icon: AlertCircle,
        onSelect: () => applyReviewQueue("escalated_review"),
      });
    }
    if (highlights.length === 0 && canSendLive && reviewQueueSummary.ready_to_publish > 0) {
      highlights.push({
        key: "ready_to_publish",
        label: canPublishEntries && canScheduleEntries
          ? "Ready for live"
          : canScheduleEntries && !canPublishEntries
            ? "Ready to schedule"
            : "Ready to publish",
        helper: "Approved work that can move forward now",
        count: reviewQueueSummary.ready_to_publish,
        tone: "default",
        icon: Rocket,
        onSelect: () => applyReviewQueue("ready_to_publish"),
      });
    }
    return highlights.slice(0, 4);
  });
  let workflowInsightsCount = $derived(
    reviewQueueCards.filter((card) => card.count > 0).length +
    contributionQueueCards.filter((card) => card.count > 0).length +
    collaborationCards.filter((card) => card.count > 0).length +
    documentSessionCards.filter((card) => card.count > 0).length +
    translationQueueCards.filter((card) => card.count > 0).length,
  );

  function clearActiveFilter(key: ActiveFilterChip["key"]) {
    switch (key) {
      case "search":
        searchQuery = "";
        break;
      case "status":
        currentStatus = "all";
        break;
      case "contribution_state":
        currentContributionState = "all";
        break;
      case "review_state":
        currentReviewState = "all";
        break;
      case "review_assignee":
        currentReviewAssignee = "all";
        break;
      case "review_queue":
        currentReviewQueue = "all";
        break;
      case "contribution_queue":
        currentContributionQueue = "all";
        break;
      case "editing_queue":
        currentEditingQueue = "all";
        break;
      case "translation_queue":
        currentTranslationQueue = "all";
        break;
      case "field_filters":
        fieldFilters = {};
        break;
      case "locale":
        if (localizationActive) {
          activeLocale = defaultLocale;
        }
        break;
    }
    page = 1;
    loadEntries();
  }

  function resetAllFilters() {
    searchQuery = "";
    currentStatus = "all";
    currentContributionState = "all";
    currentReviewState = "all";
    currentReviewAssignee = "all";
    currentReviewQueue = "all";
    currentContributionQueue = "all";
    currentEditingQueue = "all";
    currentTranslationQueue = "all";
    fieldFilters = {};
    if (localizationActive) {
      activeLocale = defaultLocale;
    }
    page = 1;
    loadEntries();
  }
</script>

<div class="space-y-6">
  <!-- Header -->
  <div class="flex items-center justify-between">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight">
        {collection?.label || collectionName}
      </h1>
      <p class="text-sm text-muted-foreground">
        {total} {total === 1 ? "entry" : "entries"}
      </p>
    </div>
    {#if canStartEntryFlow}
      <Button
        onclick={() => navigate(`/content/${collectionName}/new`)}
      >
        <Plus class="mr-2 size-4" />
        {canCreateEntries ? "New entry" : "Submit contribution"}
      </Button>
    {/if}
  </div>

  {#if workflowHighlights.length > 0}
    <div class="rounded-xl border bg-muted/20 px-4 py-4">
      <div class="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
        <div class="min-w-0">
          <p class="text-sm font-semibold">Start with what needs attention</p>
          <p class="mt-1 text-sm text-muted-foreground">
            Keep the entries front and center, with only the hottest workflow queues surfaced up top.
          </p>
        </div>
        <div class="flex flex-wrap gap-2">
          {#each workflowHighlights as item}
            <button
              class="inline-flex items-center gap-2 rounded-full border bg-background px-3 py-2 text-sm font-medium transition-colors hover:bg-muted/50"
              title={item.helper}
              onclick={item.onSelect}
            >
              <item.icon class="size-3.5" />
              <span>{item.label}</span>
              <Badge variant={item.tone}>{item.count}</Badge>
            </button>
          {/each}
        </div>
      </div>
    </div>
  {/if}

  <div class="rounded-xl border bg-background px-3 py-3">
    <div class="flex flex-col gap-3 xl:flex-row xl:items-center xl:justify-between">
      <div class="flex min-w-0 flex-1 flex-col gap-3 lg:flex-row lg:items-center">
        <div class="relative w-full lg:max-w-sm">
          <Search
            class="absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
          />
          <Input
            placeholder="Search entries..."
            class="pl-9"
            value={searchQuery}
            oninput={(e) => handleSearch(e.currentTarget.value)}
          />
        </div>

        <div class="min-w-0 overflow-x-auto">
          <div class="flex w-max rounded-lg border p-1">
            {#each STATUS_OPTIONS as opt}
              <button
                class="rounded-md px-3 py-1 text-sm transition-colors {currentStatus ===
                opt.value
                  ? 'bg-primary text-primary-foreground'
                  : 'text-muted-foreground hover:text-foreground'}"
                onclick={() => {
                  currentStatus = opt.value;
                  page = 1;
                }}
              >
                {opt.label}
              </button>
            {/each}
          </div>
        </div>
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <div class="flex items-center gap-1">
          <div class="flex rounded-lg border p-1">
            {#if viewConfig.enabledViews.table}
              <button
                class="rounded-md p-1.5 transition-colors {viewMode === 'table'
                  ? 'bg-muted'
                  : 'text-muted-foreground hover:text-foreground'}"
                onclick={() => (viewMode = "table")}
                aria-label="Table view"
              >
                <Table2 class="size-4" />
              </button>
            {/if}
            {#if viewConfig.enabledViews.list}
              <button
                class="rounded-md p-1.5 transition-colors {viewMode === 'list'
                  ? 'bg-muted'
                  : 'text-muted-foreground hover:text-foreground'}"
                onclick={() => (viewMode = "list")}
                aria-label="List view"
              >
                <List class="size-4" />
              </button>
            {/if}
            {#if viewConfig.enabledViews.grid}
              <button
                class="rounded-md p-1.5 transition-colors {viewMode === 'grid'
                  ? 'bg-muted'
                  : 'text-muted-foreground hover:text-foreground'}"
                onclick={() => (viewMode = "grid")}
                aria-label="Grid view"
              >
                <LayoutGrid class="size-4" />
              </button>
            {/if}
            {#if viewConfig.enabledViews.kanban}
              <button
                class="rounded-md p-1.5 transition-colors {viewMode === 'kanban'
                  ? 'bg-muted'
                  : 'text-muted-foreground hover:text-foreground'}"
                onclick={() => (viewMode = "kanban")}
                aria-label="Kanban view"
              >
                <Columns3 class="size-4" />
              </button>
            {/if}
            {#if viewConfig.enabledViews.calendar}
              <button
                class="rounded-md p-1.5 transition-colors {viewMode === 'calendar'
                  ? 'bg-muted'
                  : 'text-muted-foreground hover:text-foreground'}"
                onclick={() => (viewMode = "calendar")}
                aria-label="Calendar view"
              >
                <Calendar class="size-4" />
              </button>
            {/if}
          </div>
          <button
            class="rounded-md p-1.5 text-muted-foreground hover:text-foreground"
            onclick={() => (showViewConfig = true)}
            aria-label="View settings"
          >
            <Settings class="size-4" />
          </button>
        </div>

        <Button
          variant={advancedFilterCount > 0 ? "default" : "outline"}
          size="sm"
          onclick={() => (showFiltersPanel = true)}
        >
          <Filter class="mr-1.5 size-3.5" />
          Filters
          {#if advancedFilterCount > 0}
            <Badge variant="secondary" class="ml-1.5 text-[10px]">
              {advancedFilterCount}
            </Badge>
          {/if}
        </Button>

        {#if savedPresets.length > 0 || hasActiveFilters}
          <DropdownMenu.Root>
            <DropdownMenu.Trigger>
              <Button variant="outline" size="sm">
                <Bookmark class="mr-1.5 size-3.5" />
                Presets
              </Button>
            </DropdownMenu.Trigger>
            <DropdownMenu.Content align="end">
              {#each savedPresets as preset}
                <DropdownMenu.Item onclick={() => applyPreset(preset)}>
                  <span class="flex-1">{preset.name}</span>
                  <button
                    class="ml-2 text-muted-foreground hover:text-destructive"
                    onclick={(e) => { e.stopPropagation(); deletePreset(preset.name); }}
                  >
                    <X class="size-3" />
                  </button>
                </DropdownMenu.Item>
              {/each}
              {#if savedPresets.length > 0}
                <DropdownMenu.Separator />
              {/if}
              {#if showSavePreset}
                <div class="flex items-center gap-1 px-2 py-1">
                  <Input
                    placeholder="Preset name"
                    bind:value={presetName}
                    class="h-7 text-xs"
                    autofocus
                    onkeydown={(e) => { if (e.key === "Enter") savePreset(); }}
                  />
                  <Button size="sm" class="h-7 px-2" onclick={savePreset}>
                    <Save class="size-3" />
                  </Button>
                </div>
              {:else}
                <DropdownMenu.Item onclick={() => (showSavePreset = true)}>
                  <Plus class="size-4" />
                  <span>Save current view</span>
                </DropdownMenu.Item>
              {/if}
            </DropdownMenu.Content>
          </DropdownMenu.Root>
        {/if}
      </div>
    </div>
  </div>

  <div class="flex flex-wrap items-center justify-between gap-3 rounded-lg border bg-muted/15 px-4 py-3">
    <div class="flex flex-wrap items-center gap-2 text-sm">
      <span class="font-medium">
        Showing {rangeStart}-{rangeEnd} of {total}
      </span>
      <span class="text-muted-foreground">
        in {statusLabel}
      </span>
      {#if loading}
        <Badge variant="secondary" class="gap-1">
          <Loader2 class="size-3 animate-spin" />
          Refreshing
        </Badge>
      {/if}
    </div>
    <div class="flex flex-wrap items-center gap-2">
      <Button
        variant={showWorkflowInsights ? "default" : "outline"}
        size="sm"
        onclick={() => (showWorkflowInsights = !showWorkflowInsights)}
      >
        <Columns3 class="mr-1.5 size-3.5" />
        {showWorkflowInsights ? "Hide insights" : "Workflow insights"}
        {#if workflowInsightsCount > 0}
          <Badge variant="secondary" class="ml-1.5 text-[10px]">
            {workflowInsightsCount}
          </Badge>
        {/if}
      </Button>
      <span class="text-xs text-muted-foreground">Per page</span>
      <Select.Root
        type="single"
        value={String(limit)}
        onValueChange={(value) => {
          if (value) {
            limit = Number(value);
            page = 1;
          }
        }}
      >
        <Select.Trigger class="h-8 w-20 text-xs">
          {limit}
        </Select.Trigger>
        <Select.Content>
          {#each [20, 40, 80] as size}
            <Select.Item value={String(size)}>{size}</Select.Item>
          {/each}
        </Select.Content>
      </Select.Root>
      <Button variant="outline" size="sm" onclick={loadEntries} disabled={loading}>
        <RefreshCw class="mr-1.5 size-3.5" />
        Refresh
      </Button>
    </div>
  </div>

  {#if activeFilterChips.length > 0}
    <div class="flex flex-wrap items-center gap-2 rounded-lg border bg-muted/10 px-3 py-3">
      <span class="text-xs font-medium uppercase tracking-wide text-muted-foreground">
        Active filters
      </span>
      {#each activeFilterChips as chip}
        <button
          class="inline-flex items-center gap-1.5 rounded-full border bg-background px-2.5 py-1 text-xs font-medium transition-colors hover:bg-muted/40"
          onclick={() => clearActiveFilter(chip.key)}
        >
          <chip.icon class="size-3" />
          <span>{chip.label}</span>
          <X class="size-3 text-muted-foreground" />
        </button>
      {/each}
      <Button variant="ghost" size="sm" class="h-7 px-2 text-xs" onclick={resetAllFilters}>
        Reset all
      </Button>
    </div>
  {/if}

  {#if showReviewRecoveryStrip}
    <div class="rounded-lg border bg-muted/20 px-4 py-4">
      <div class="flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
        <div class="min-w-0">
          <div class="flex flex-wrap items-center gap-2">
            <Badge variant="secondary">Review recovery</Badge>
            {#if currentReviewQueue === "needs_my_changes"}
              <Badge variant="outline">Needs your changes</Badge>
            {:else if currentReviewQueue === "blocked_by_open_threads"}
              <Badge variant="outline">Blocked by open threads</Badge>
            {:else if currentReviewQueue === "pending_suggestions"}
              <Badge variant="outline">Pending suggestions</Badge>
            {:else if currentReviewQueue === "applied_suggestions"}
              <Badge variant="outline">Applied suggestions</Badge>
            {:else if currentReviewState === "changes_requested"}
              <Badge variant="outline">Changes requested</Badge>
            {/if}
          </div>
          <p class="mt-2 text-sm font-medium">
            Continue the next draft that still needs reviewer follow-up.
          </p>
          <p class="mt-1 text-sm text-muted-foreground">
            Jump straight into returned drafts, unresolved blockers, or live comparison without digging through row menus.
          </p>
        </div>
        <div class="flex flex-wrap gap-2">
          {#if nextVisiblePendingSuggestionEntry}
            <Button
              variant="outline"
              size="sm"
              onclick={() => openBlockedReview(nextVisiblePendingSuggestionEntry!)}
            >
              <Sparkles class="mr-2 size-3.5" />
              Open next suggestion
            </Button>
          {/if}
          {#if nextVisibleResumeEntry}
            <Button
              variant="outline"
              size="sm"
              onclick={() => resumeRequestedChanges(nextVisibleResumeEntry!)}
            >
              <Pencil class="mr-2 size-3.5" />
              Resume next draft
            </Button>
          {/if}
          {#if nextVisibleBlockedEntry}
            <Button
              variant="outline"
              size="sm"
              onclick={() => openBlockedReview(nextVisibleBlockedEntry!)}
            >
              <AlertCircle class="mr-2 size-3.5" />
              Open next blocker
            </Button>
          {/if}
          {#if nextVisibleBlockedCompareEntry}
            <Button
              variant="outline"
              size="sm"
              onclick={() => openBlockedFieldCompare(nextVisibleBlockedCompareEntry!)}
            >
              <Columns3 class="mr-2 size-3.5" />
              Compare blocker to live
            </Button>
          {/if}
          {#if nextVisibleCompareEntry}
            <Button
              variant="outline"
              size="sm"
              onclick={() => openDraftLiveCompare(nextVisibleCompareEntry!)}
            >
              <Columns3 class="mr-2 size-3.5" />
              Compare next draft
            </Button>
          {/if}
        </div>
      </div>
    </div>
  {/if}

  {#if showWorkflowInsights}
    <div class="space-y-5 rounded-xl border bg-muted/10 p-4">
      <div class="flex flex-col gap-1 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <p class="text-sm font-semibold">Workflow insights</p>
          <p class="text-sm text-muted-foreground">
            Review queues, collaboration signals, and translation health live here instead of taking over the first screen.
          </p>
        </div>
        {#if workflowInsightsCount === 0}
          <Badge variant="outline">No active signals right now</Badge>
        {/if}
      </div>

      {#if reviewQueueCards.some((card) => card.count > 0 || currentReviewQueue === card.key)}
        <div class="space-y-3">
          <div>
            <p class="text-sm font-medium">Review queues</p>
            <p class="text-sm text-muted-foreground">Approvals, blockers, and review recovery shortcuts.</p>
          </div>
          <div class="grid gap-3 md:grid-cols-2 xl:grid-cols-4">
            {#each reviewQueueCards.filter((card) => card.count > 0 || currentReviewQueue === card.key) as card}
              <button
                class="rounded-lg border bg-background p-4 text-left transition-colors hover:bg-muted/40 {currentReviewQueue === card.key ? 'border-primary bg-primary/5' : ''}"
                onclick={() => applyReviewQueue(card.key)}
              >
                <div class="flex items-start justify-between gap-3">
                  <div>
                    <p class="text-sm font-medium">{card.label}</p>
                    <p class="mt-1 text-xs leading-5 text-muted-foreground">{card.description}</p>
                  </div>
                  <Badge variant={card.tone}>
                    <card.icon class="mr-1 size-3" />
                    {reviewQueueSummaryLoading ? "…" : card.count}
                  </Badge>
                </div>
              </button>
            {/each}
          </div>
        </div>
      {/if}

      {#if contributionQueueCards.some((card) => card.count > 0 || currentContributionQueue === card.key)}
        <div class="space-y-3">
          <div>
            <p class="text-sm font-medium">Contribution queues</p>
            <p class="text-sm text-muted-foreground">Incoming proposals and triage backlog.</p>
          </div>
          <div class="grid gap-3 md:grid-cols-2 xl:grid-cols-3">
            {#each contributionQueueCards.filter((card) => card.count > 0 || currentContributionQueue === card.key) as card}
              <button
                class="rounded-lg border bg-background p-4 text-left transition-colors hover:bg-muted/40 {currentContributionQueue === card.key ? 'border-primary bg-primary/5' : ''}"
                onclick={() => applyContributionQueue(card.key)}
              >
                <div class="flex items-start justify-between gap-3">
                  <div>
                    <p class="text-sm font-medium">{card.label}</p>
                    <p class="mt-1 text-xs leading-5 text-muted-foreground">{card.description}</p>
                  </div>
                  <Badge variant={card.tone}>
                    <card.icon class="mr-1 size-3" />
                    {contributionQueueSummaryLoading ? "…" : card.count}
                  </Badge>
                </div>
              </button>
            {/each}
          </div>
        </div>
      {/if}

      {#if collaborationCards.some((card) => card.count > 0 || currentEditingQueue === card.key)}
        <div class="space-y-3">
          <div>
            <p class="text-sm font-medium">Editing and collaboration</p>
            <p class="text-sm text-muted-foreground">Shared drafts, active leases, and recovery signals.</p>
          </div>
          <div class="grid gap-3 md:grid-cols-2 xl:grid-cols-3">
            {#each collaborationCards.filter((card) => card.count > 0 || currentEditingQueue === card.key) as card}
              <button
                class="rounded-lg border bg-background p-4 text-left transition-colors hover:bg-muted/40 {currentEditingQueue === card.key ? 'border-primary bg-primary/5' : ''}"
                onclick={() => applyEditingQueue(card.key)}
              >
                <div class="flex items-start justify-between gap-3">
                  <div>
                    <p class="text-sm font-medium">{card.label}</p>
                    <p class="mt-1 text-xs leading-5 text-muted-foreground">{card.description}</p>
                  </div>
                  <Badge variant={card.tone}>
                    <card.icon class="mr-1 size-3" />
                    {editingQueueSummaryLoading ? "…" : card.count}
                  </Badge>
                </div>
              </button>
            {/each}
          </div>
        </div>
      {/if}

      {#if documentSessionCards.some((card) => card.count > 0)}
        <div class="space-y-3">
          <div>
            <p class="text-sm font-medium">Live document sessions</p>
            <p class="text-sm text-muted-foreground">Jump into active collaboration when it matters.</p>
          </div>
          <div class="grid gap-3 md:grid-cols-2 xl:grid-cols-3 2xl:grid-cols-6">
            {#each documentSessionCards.filter((card) => card.count > 0) as card}
              <button
                class="rounded-lg border bg-background p-4 text-left transition-colors hover:bg-muted/40"
                onclick={() =>
                  navigate(
                    `/collaboration?session_collection=${encodeURIComponent(collectionName)}${card.filter !== "all" ? `&session_filter=${encodeURIComponent(card.filter)}` : ""}`,
                  )}
              >
                <div class="flex items-start justify-between gap-3">
                  <div>
                    <p class="text-sm font-medium">{card.label}</p>
                    <p class="mt-1 text-xs leading-5 text-muted-foreground">{card.description}</p>
                  </div>
                  <Badge variant="outline">{card.count}</Badge>
                </div>
              </button>
            {/each}
          </div>
        </div>
      {/if}

      {#if translationQueueCards.some((card) => card.count > 0 || currentTranslationQueue === card.key)}
        <div class="space-y-3">
          <div>
            <p class="text-sm font-medium">Translation coverage</p>
            <p class="text-sm text-muted-foreground">Locale progress and publishing readiness.</p>
          </div>
          <div class="grid gap-3 md:grid-cols-2 xl:grid-cols-3">
            {#each translationQueueCards.filter((card) => card.count > 0 || currentTranslationQueue === card.key) as card}
              <button
                class="rounded-lg border bg-background p-4 text-left transition-colors hover:bg-muted/40 {currentTranslationQueue === card.key ? 'border-primary bg-primary/5' : ''}"
                onclick={() => applyTranslationQueue(card.key)}
              >
                <div class="flex items-start justify-between gap-3">
                  <div>
                    <p class="text-sm font-medium">{card.label}</p>
                    <p class="mt-1 text-xs leading-5 text-muted-foreground">{card.description}</p>
                  </div>
                  <Badge variant={card.tone}>
                    <card.icon class="mr-1 size-3" />
                    {translationQueueSummaryLoading ? "…" : card.count}
                  </Badge>
                </div>
              </button>
            {/each}
          </div>
        </div>
      {/if}
    </div>
  {/if}

  <Sheet.Root open={showFiltersPanel} onOpenChange={(open) => (showFiltersPanel = open)}>
    <Sheet.Content side="right" class="w-full max-w-[96vw] p-0 sm:max-w-2xl">
      <Sheet.Header class="border-b px-5 py-4 text-left">
        <Sheet.Title>Filters</Sheet.Title>
        <Sheet.Description>
          Advanced workflow, review, localization, and field-level filters live here so the entry list can stay the main event.
        </Sheet.Description>
      </Sheet.Header>

      <div class="space-y-6 px-5 py-5">
        <div class="grid gap-4 sm:grid-cols-2">
          <div class="space-y-2">
            <p class="text-xs font-medium uppercase tracking-wide text-muted-foreground">Contribution state</p>
            <Select.Root
              type="single"
              value={currentContributionState}
              onValueChange={(value) => {
                if (value) {
                  currentContributionState = value as "all" | EntryContributionState["status"];
                  page = 1;
                  loadEntries();
                }
              }}
            >
              <Select.Trigger class="h-10 w-full">
                {CONTRIBUTION_STATE_OPTIONS.find((option) => option.value === currentContributionState)?.label ?? "All contributions"}
              </Select.Trigger>
              <Select.Content>
                {#each CONTRIBUTION_STATE_OPTIONS as option}
                  <Select.Item value={option.value}>{option.label}</Select.Item>
                {/each}
              </Select.Content>
            </Select.Root>
          </div>

          <div class="space-y-2">
            <p class="text-xs font-medium uppercase tracking-wide text-muted-foreground">Review state</p>
            <Select.Root
              type="single"
              value={currentReviewState}
              onValueChange={(value) => {
                if (value) {
                  currentReviewState = value as "all" | EntryReviewState["status"];
                  page = 1;
                  loadEntries();
                }
              }}
            >
              <Select.Trigger class="h-10 w-full">
                {REVIEW_STATE_OPTIONS.find((option) => option.value === currentReviewState)?.label ?? "All reviews"}
              </Select.Trigger>
              <Select.Content>
                {#each REVIEW_STATE_OPTIONS as option}
                  <Select.Item value={option.value}>{option.label}</Select.Item>
                {/each}
              </Select.Content>
            </Select.Root>
          </div>

          <div class="space-y-2">
            <p class="text-xs font-medium uppercase tracking-wide text-muted-foreground">Review assignee</p>
            <Select.Root
              type="single"
              value={currentReviewAssignee}
              onValueChange={(value) => {
                if (value) {
                  currentReviewAssignee = value as "all" | "me";
                  page = 1;
                  loadEntries();
                }
              }}
            >
              <Select.Trigger class="h-10 w-full">
                {REVIEW_ASSIGNEE_OPTIONS.find((option) => option.value === currentReviewAssignee)?.label ?? "All reviewers"}
              </Select.Trigger>
              <Select.Content>
                {#each REVIEW_ASSIGNEE_OPTIONS as option}
                  <Select.Item value={option.value}>{option.label}</Select.Item>
                {/each}
              </Select.Content>
            </Select.Root>
          </div>

          {#if reviewQueueOptions.length > 1}
            <div class="space-y-2">
              <p class="text-xs font-medium uppercase tracking-wide text-muted-foreground">Review queue</p>
              <Select.Root
                type="single"
                value={currentReviewQueue}
                onValueChange={(value) => {
                  if (value) {
                    currentReviewQueue = value as ReviewQueueFilter;
                    page = 1;
                    loadEntries();
                  }
                }}
              >
                <Select.Trigger class="h-10 w-full">
                  {reviewQueueOptions.find((option) => option.value === currentReviewQueue)?.label ?? "All queues"}
                </Select.Trigger>
                <Select.Content>
                  {#each reviewQueueOptions as option}
                    <Select.Item value={option.value}>{option.label}</Select.Item>
                  {/each}
                </Select.Content>
              </Select.Root>
            </div>
          {/if}

          {#if contributionQueueOptions.length > 1}
            <div class="space-y-2">
              <p class="text-xs font-medium uppercase tracking-wide text-muted-foreground">Contribution queue</p>
              <Select.Root
                type="single"
                value={currentContributionQueue}
                onValueChange={(value) => {
                  if (value) {
                    currentContributionQueue = value as ContributionQueueFilter;
                    page = 1;
                    loadEntries();
                  }
                }}
              >
                <Select.Trigger class="h-10 w-full">
                  {contributionQueueOptions.find((option) => option.value === currentContributionQueue)?.label ?? "All contribution queues"}
                </Select.Trigger>
                <Select.Content>
                  {#each contributionQueueOptions as option}
                    <Select.Item value={option.value}>{option.label}</Select.Item>
                  {/each}
                </Select.Content>
              </Select.Root>
            </div>
          {/if}

          {#if editingQueueOptions.length > 1}
            <div class="space-y-2">
              <p class="text-xs font-medium uppercase tracking-wide text-muted-foreground">Editing queue</p>
              <Select.Root
                type="single"
                value={currentEditingQueue}
                onValueChange={(value) => {
                  if (value) {
                    currentEditingQueue = value as EditingQueueFilter;
                    page = 1;
                    loadEntries();
                  }
                }}
              >
                <Select.Trigger class="h-10 w-full">
                  {editingQueueOptions.find((option) => option.value === currentEditingQueue)?.label ?? "All editing states"}
                </Select.Trigger>
                <Select.Content>
                  {#each editingQueueOptions as option}
                    <Select.Item value={option.value}>{option.label}</Select.Item>
                  {/each}
                </Select.Content>
              </Select.Root>
            </div>
          {/if}

          {#if translationQueueOptions.length > 1}
            <div class="space-y-2">
              <p class="text-xs font-medium uppercase tracking-wide text-muted-foreground">Translation queue</p>
              <Select.Root
                type="single"
                value={currentTranslationQueue}
                onValueChange={(value) => {
                  if (value) {
                    currentTranslationQueue = value as TranslationQueueFilter;
                    page = 1;
                    loadEntries();
                  }
                }}
              >
                <Select.Trigger class="h-10 w-full">
                  {translationQueueOptions.find((option) => option.value === currentTranslationQueue)?.label ?? "All translation states"}
                </Select.Trigger>
                <Select.Content>
                  {#each translationQueueOptions as option}
                    <Select.Item value={option.value}>{option.label}</Select.Item>
                  {/each}
                </Select.Content>
              </Select.Root>
            </div>
          {/if}

          {#if localizationActive}
            <div class="space-y-2">
              <p class="text-xs font-medium uppercase tracking-wide text-muted-foreground">Locale</p>
              <Select.Root
                type="single"
                value={activeLocale}
                onValueChange={(v) => {
                  if (v) {
                    activeLocale = v;
                    page = 1;
                    loadEntries();
                  }
                }}
              >
                <Select.Trigger class="h-10 w-full">
                  {availableLocales.find((locale) => locale.code === activeLocale)?.label ?? activeLocale}
                </Select.Trigger>
                <Select.Content>
                  {#each availableLocales as locale}
                    <Select.Item value={locale.code}>
                      {locale.label}
                      <span class="ml-1 text-muted-foreground">({locale.code})</span>
                    </Select.Item>
                  {/each}
                </Select.Content>
              </Select.Root>
            </div>
          {/if}
        </div>

        {#if filterableFields.length > 0}
          <div class="space-y-3">
            <div>
              <p class="text-sm font-medium">Field filters</p>
              <p class="text-sm text-muted-foreground">
                Narrow the list by exact values for common fields without adding extra clutter to the main toolbar.
              </p>
            </div>
            <div class="grid gap-3 sm:grid-cols-2">
              {#each filterableFields as field}
                <div class="space-y-2 rounded-lg border bg-background p-3">
                  <p class="text-xs font-medium uppercase tracking-wide text-muted-foreground">
                    {field.label || field.name}
                  </p>
                  {#if field.type === "text"}
                    <Input
                      class="h-10"
                      placeholder="Exact match"
                      value={fieldFilters[field.name] ?? ""}
                      oninput={(event) =>
                        updateFieldFilter(
                          field.name,
                          (event.currentTarget as HTMLInputElement).value,
                        )}
                    />
                  {:else if field.type === "number"}
                    <Input
                      class="h-10"
                      type="number"
                      placeholder="Exact value"
                      value={fieldFilters[field.name] ?? ""}
                      oninput={(event) =>
                        updateFieldFilter(
                          field.name,
                          (event.currentTarget as HTMLInputElement).value,
                        )}
                    />
                  {:else if field.type === "date"}
                    <Input
                      class="h-10"
                      type="date"
                      value={fieldFilters[field.name] ?? ""}
                      oninput={(event) =>
                        updateFieldFilter(
                          field.name,
                          (event.currentTarget as HTMLInputElement).value,
                        )}
                    />
                  {:else if field.type === "boolean"}
                    <Select.Root
                      type="single"
                      value={fieldFilters[field.name] ?? ""}
                      onValueChange={(v) => {
                        if (v === "__all__") {
                          updateFieldFilter(field.name, "");
                        } else if (v) {
                          updateFieldFilter(field.name, v);
                        }
                      }}
                    >
                      <Select.Trigger class="h-10 w-full">
                        {fieldFilters[field.name] === "true" ? "Yes" : fieldFilters[field.name] === "false" ? "No" : "All"}
                      </Select.Trigger>
                      <Select.Content>
                        <Select.Item value="__all__">All</Select.Item>
                        <Select.Item value="true">Yes</Select.Item>
                        <Select.Item value="false">No</Select.Item>
                      </Select.Content>
                    </Select.Root>
                  {/if}
                </div>
              {/each}
            </div>
          </div>
        {/if}
      </div>

      <div class="flex flex-wrap items-center justify-between gap-3 border-t px-5 py-4">
        <div class="flex flex-wrap items-center gap-2">
          {#if hasActiveFilters}
            <Button variant="ghost" size="sm" onclick={resetAllFilters}>
              <X class="mr-1.5 size-3.5" />
              Reset all
            </Button>
          {/if}
        </div>
        <Button variant="outline" size="sm" onclick={() => (showFiltersPanel = false)}>
          Done
        </Button>
      </div>
    </Sheet.Content>
  </Sheet.Root>

  <!-- Bulk actions bar -->
  {#if selectedCount > 0}
    <div
      class="admin-sticky-offset sticky z-30 flex flex-wrap items-center gap-3 rounded-lg border bg-background/95 px-4 py-2 shadow-sm backdrop-blur"
    >
      <span class="text-sm font-medium">
        {selectedCount} selected
      </span>
      {#if selectedLeaseBlockedCount > 0}
        <Badge variant="outline" class="gap-1">
          <Lock class="size-3" />
          {selectedLeaseBlockedCount} locked by another editor
        </Badge>
      {/if}
      {#if selectedResumeChangesCount > 0}
        <Button
          variant="outline"
          size="sm"
          onclick={() => openFirstSelectedRecoveryEntry("resume")}
          disabled={bulkDeleting || bulkPublishing || bulkScheduling || bulkUnscheduling || reviewAssigneesMutating || contributionStateMutating || showReviewDecisionDialog}
        >
          <Pencil class="mr-1 size-3.5" />
          {selectedResumeChangesCount === selectedCount
            ? `Resume changes (${selectedResumeChangesCount})`
            : `Resume first (${selectedResumeChangesCount})`}
        </Button>
      {/if}
      {#if selectedPendingSuggestionCount > 0}
        <Button
          variant="outline"
          size="sm"
          onclick={() => openFirstSelectedRecoveryEntry("pending_suggestion")}
          disabled={bulkDeleting || bulkPublishing || bulkScheduling || bulkUnscheduling || reviewAssigneesMutating || contributionStateMutating || showReviewDecisionDialog}
        >
          <Sparkles class="mr-1 size-3.5" />
          {selectedPendingSuggestionCount === selectedCount
            ? `Open suggestions (${selectedPendingSuggestionCount})`
            : `Suggestion first (${selectedPendingSuggestionCount})`}
        </Button>
      {/if}
      {#if selectedOpenBlockersCount > 0}
        <Button
          variant="outline"
          size="sm"
          onclick={() => openFirstSelectedRecoveryEntry("blockers")}
          disabled={bulkDeleting || bulkPublishing || bulkScheduling || bulkUnscheduling || reviewAssigneesMutating || contributionStateMutating || showReviewDecisionDialog}
        >
          <AlertCircle class="mr-1 size-3.5" />
          {selectedOpenBlockersCount === selectedCount
            ? `Open blockers (${selectedOpenBlockersCount})`
            : `Blockers first (${selectedOpenBlockersCount})`}
        </Button>
      {/if}
      {#if selectedBlockedCompareCount > 0}
        <Button
          variant="outline"
          size="sm"
          onclick={() => openFirstSelectedRecoveryEntry("blocked_compare")}
          disabled={bulkDeleting || bulkPublishing || bulkScheduling || bulkUnscheduling || reviewAssigneesMutating || contributionStateMutating || showReviewDecisionDialog}
        >
          <Columns3 class="mr-1 size-3.5" />
          {selectedBlockedCompareCount === selectedCount
            ? `Compare blockers (${selectedBlockedCompareCount})`
            : `Compare blocker (${selectedBlockedCompareCount})`}
        </Button>
      {/if}
      {#if selectedDraftLiveCompareCount > 0}
        <Button
          variant="outline"
          size="sm"
          onclick={() => openFirstSelectedRecoveryEntry("compare")}
          disabled={bulkDeleting || bulkPublishing || bulkScheduling || bulkUnscheduling || reviewAssigneesMutating || contributionStateMutating || showReviewDecisionDialog}
        >
          <Columns3 class="mr-1 size-3.5" />
          {selectedDraftLiveCompareCount === selectedCount
            ? `Compare live (${selectedDraftLiveCompareCount})`
            : `Compare first (${selectedDraftLiveCompareCount})`}
        </Button>
      {/if}
      {#if canReviewEntries && selectedRequestReviewCount > 0}
        <Button
          variant="outline"
          size="sm"
          onclick={() => openBulkReviewDecisionDialog("in_review")}
          disabled={bulkDeleting || bulkPublishing || reviewAssigneesMutating}
        >
          <Check class="mr-1 size-3.5" />
          {selectedRequestReviewCount === selectedCount
            ? `Request review (${selectedRequestReviewCount})`
            : `Review-ready (${selectedRequestReviewCount})`}
        </Button>
      {/if}
      {#if canApproveEntries && selectedApproveCount > 0}
        <Button
          variant="outline"
          size="sm"
          onclick={() => openBulkReviewDecisionDialog("approved")}
          disabled={bulkDeleting || bulkPublishing || reviewAssigneesMutating}
        >
          <Check class="mr-1 size-3.5" />
          {selectedApproveCount === selectedCount
            ? `Approve (${selectedApproveCount})`
            : `Approve ready (${selectedApproveCount})`}
        </Button>
      {/if}
      {#if canApproveEntries && selectedRequestChangesCount > 0}
        <Button
          variant="outline"
          size="sm"
          onclick={() => openBulkReviewDecisionDialog("changes_requested")}
          disabled={bulkDeleting || bulkPublishing || reviewAssigneesMutating}
        >
          <AlertCircle class="mr-1 size-3.5" />
          {selectedRequestChangesCount === selectedCount
            ? `Request changes (${selectedRequestChangesCount})`
            : `Changes-ready (${selectedRequestChangesCount})`}
        </Button>
      {/if}
      {#if canReviewEntries && selectedMoveToDraftingCount > 0}
        <Button
          variant="outline"
          size="sm"
          onclick={() => openBulkReviewDecisionDialog("drafting")}
          disabled={bulkDeleting || bulkPublishing || reviewAssigneesMutating}
        >
          <RefreshCw class="mr-1 size-3.5" />
          {selectedMoveToDraftingCount === selectedCount
            ? `Move to drafting (${selectedMoveToDraftingCount})`
            : `Draft-ready (${selectedMoveToDraftingCount})`}
        </Button>
      {/if}
      {#if canManageContributions && selectedAcceptContributionCount > 0}
        <Button
          variant="outline"
          size="sm"
          onclick={() => openBulkContributionDecisionDialog("accepted")}
          disabled={bulkDeleting || bulkPublishing || bulkScheduling || bulkUnscheduling || reviewAssigneesMutating || contributionStateMutating}
        >
          <Sparkles class="mr-1 size-3.5" />
          {selectedAcceptContributionCount === selectedCount
            ? `Accept contributions (${selectedAcceptContributionCount})`
            : `Accept ready (${selectedAcceptContributionCount})`}
        </Button>
      {/if}
      {#if canManageContributions && selectedRejectContributionCount > 0}
        <Button
          variant="outline"
          size="sm"
          onclick={() => openBulkContributionDecisionDialog("rejected")}
          disabled={bulkDeleting || bulkPublishing || bulkScheduling || bulkUnscheduling || reviewAssigneesMutating || contributionStateMutating}
        >
          <AlertCircle class="mr-1 size-3.5" />
          {selectedRejectContributionCount === selectedCount
            ? `Reject contributions (${selectedRejectContributionCount})`
            : `Reject ready (${selectedRejectContributionCount})`}
        </Button>
      {/if}
      {#if canPublishEntries && selectedReadyToPublishCount > 0}
        <Button
          variant="default"
          size="sm"
          onclick={bulkPublishSelected}
          disabled={bulkPublishing || bulkScheduling || bulkUnscheduling || reviewAssigneesMutating}
        >
          <Rocket class="mr-1 size-3.5" />
          {bulkPublishing
            ? "Publishing..."
            : selectedReadyToPublishCount === selectedCount
              ? `Publish selected (${selectedReadyToPublishCount})`
              : `Publish ready (${selectedReadyToPublishCount})`}
        </Button>
      {/if}
      {#if canScheduleEntries && selectedReadyToScheduleCount > 0}
        <Button
          variant="outline"
          size="sm"
          onclick={() => openScheduleDialog(selectedEntries.filter((entry) => canQuickSchedule(entry)))}
          disabled={bulkPublishing || bulkScheduling || bulkUnscheduling || reviewAssigneesMutating || showReviewDecisionDialog}
        >
          <Calendar class="mr-1 size-3.5" />
          {bulkScheduling
            ? "Scheduling..."
            : selectedReadyToScheduleCount === selectedCount
              ? `Schedule selected (${selectedReadyToScheduleCount})`
              : `Schedule ready (${selectedReadyToScheduleCount})`}
        </Button>
      {/if}
      {#if canScheduleEntries && selectedScheduledCount > 0}
        <Button
          variant="outline"
          size="sm"
          onclick={() => void unscheduleEntries(selectedEntries.filter((entry) => canUnschedule(entry)))}
          disabled={bulkPublishing || bulkScheduling || bulkUnscheduling || reviewAssigneesMutating || showReviewDecisionDialog}
        >
          <RefreshCw class="mr-1 size-3.5" />
          {bulkUnscheduling
            ? "Clearing..."
            : selectedScheduledCount === selectedCount
              ? `Clear schedule (${selectedScheduledCount})`
              : `Clear ready (${selectedScheduledCount})`}
        </Button>
      {/if}
      {#if canManageReviewAssignments && selectedReviewAssignmentCount > 0}
        <Button
          variant="outline"
          size="sm"
          onclick={() => openReviewerDialog(selectedEntries)}
          disabled={bulkDeleting || bulkPublishing || showReviewDecisionDialog || reviewAssigneesMutating}
        >
          <Settings class="mr-1 size-3.5" />
          {selectedReviewAssignmentCount === selectedCount
            ? `Assign reviewers (${selectedReviewAssignmentCount})`
            : `Reviewer-ready (${selectedReviewAssignmentCount})`}
        </Button>
      {/if}
      {#if selectedDeleteCount > 0}
        <Button
          variant="destructive"
          size="sm"
          onclick={bulkDelete}
          disabled={bulkDeleting || bulkPublishing || bulkScheduling || bulkUnscheduling || reviewAssigneesMutating}
        >
          {bulkDeleting
            ? "Deleting..."
            : selectedDeleteCount === selectedCount
              ? `Delete selected (${selectedDeleteCount})`
              : `Delete ready (${selectedDeleteCount})`}
        </Button>
      {/if}
      <Button
        variant="ghost"
        size="sm"
        onclick={() => (selectedIds = new Set())}
        disabled={bulkPublishing || bulkScheduling || bulkUnscheduling || showReviewDecisionDialog || reviewAssigneesMutating}
      >
        Clear
      </Button>
    </div>
  {/if}

  <!-- Content -->
  {#if loading && entries.length === 0}
    <div class="flex items-center justify-center py-16">
      <Loader2 class="size-6 animate-spin text-muted-foreground" />
    </div>
  {:else if entries.length === 0}
    <div
      class="flex flex-col items-center justify-center rounded-lg border border-dashed py-16"
    >
      <FileText class="mb-4 size-12 text-muted-foreground/50" />
      <h2 class="mb-1 text-lg font-semibold">No entries yet</h2>
      <p class="mb-6 max-w-sm text-center text-sm text-muted-foreground">
        {#if hasActiveFilters}
          No entries match your current filters.
        {:else}
          {canCreateEntries ? "Create your first entry in this collection." : canStartContribution ? "Submit the first contribution to this collection." : "No entries are available yet."}
        {/if}
      </p>
      {#if !hasActiveFilters}
        {#if canStartEntryFlow}
          <Button onclick={() => navigate(`/content/${collectionName}/new`)}>
            <Plus class="mr-2 size-4" />
            {canCreateEntries ? "Create entry" : "Submit contribution"}
          </Button>
        {:else}
          <p class="text-sm text-muted-foreground">
            Your role can browse this collection, but cannot create entries or submit contributions here.
          </p>
        {/if}
      {:else}
        <Button variant="outline" onclick={resetAllFilters}>
          <Sparkles class="mr-2 size-4" />
          Clear filters
        </Button>
      {/if}
    </div>
  {:else if viewMode === "table"}
    <!-- Table view -->
    <div class="rounded-lg border bg-card">
      <div class="admin-sticky-offset sticky z-20 mb-[-2.75rem] overflow-hidden rounded-t-[inherit] bg-card/95 backdrop-blur">
        <table
          class="w-max min-w-full border-collapse caption-bottom text-sm"
          style={`transform: translateX(-${entryTableScrollLeft}px);`}
        >
          <thead>
            <tr>
              <th
                class="text-foreground h-11 w-10 whitespace-nowrap border-b bg-card/95 px-3 py-3 text-left align-middle font-medium"
                style={entryTableColumnStyle(0)}
              >
                <input
                  type="checkbox"
                  checked={selectedIds.size === entries.length &&
                    entries.length > 0}
                  onchange={toggleSelectAll}
                  class="rounded"
                />
              </th>
              {#each visibleFields as field, index}
                <th
                  class="text-foreground h-11 whitespace-nowrap border-b bg-card/95 px-3 py-3 text-left align-middle font-medium"
                  style={entryTableColumnStyle(index + 1)}
                >
                  <button
                    class="flex items-center gap-1 hover:text-foreground"
                    onclick={() => toggleSort(field.name)}
                  >
                    {field.label || field.name}
                    <ArrowUpDown class="size-3" />
                  </button>
                </th>
              {/each}
              <th
                class="text-foreground h-11 whitespace-nowrap border-b bg-card/95 px-3 py-3 text-left align-middle font-medium"
                style={entryTableColumnStyle(entryTableStatusColumnIndex)}
              >
                Status
              </th>
              <th
                class="text-foreground h-11 w-16 whitespace-nowrap border-b bg-card/95 px-3 py-3 text-right align-middle font-medium"
                style={entryTableColumnStyle(entryTableViewsColumnIndex)}
              >
                Views
              </th>
              {#if localizationActive}
                <th
                  class="text-foreground h-11 whitespace-nowrap border-b bg-card/95 px-3 py-3 text-left align-middle font-medium"
                  style={entryTableColumnStyle(entryTableTranslationsColumnIndex)}
                >
                  Translations
                </th>
              {/if}
              <th
                class="text-foreground h-11 whitespace-nowrap border-b bg-card/95 px-3 py-3 text-left align-middle font-medium"
                style={entryTableColumnStyle(entryTableUpdatedColumnIndex)}
              >
                Updated
              </th>
              <th
                class="text-foreground h-11 w-10 whitespace-nowrap border-b bg-card/95 px-3 py-3 text-left align-middle font-medium"
                style={entryTableColumnStyle(entryTableActionsColumnIndex)}
              ></th>
            </tr>
          </thead>
        </table>
      </div>
      <div
        bind:this={entryTableScroller}
        class="overflow-x-auto rounded-[inherit] bg-card"
        onscroll={syncEntryTableScroll}
      >
        <Table.Root bind:ref={entryTableElement}>
          <thead class="pointer-events-none select-none opacity-0" aria-hidden="true">
            <tr bind:this={entryTableMeasureHeaderRow}>
              <th class="h-11 w-10 whitespace-nowrap px-3 py-3 text-left align-middle font-medium">
                <input
                  type="checkbox"
                  checked={selectedIds.size === entries.length &&
                    entries.length > 0}
                  onchange={toggleSelectAll}
                  class="rounded"
                />
              </th>
              {#each visibleFields as field}
                <th class="h-11 whitespace-nowrap px-3 py-3 text-left align-middle font-medium">
                  <button class="flex items-center gap-1">
                    {field.label || field.name}
                    <ArrowUpDown class="size-3" />
                  </button>
                </th>
              {/each}
              <th class="h-11 whitespace-nowrap px-3 py-3 text-left align-middle font-medium">
                Status
              </th>
              <th class="h-11 w-16 whitespace-nowrap px-3 py-3 text-right align-middle font-medium">
                Views
              </th>
              {#if localizationActive}
                <th class="h-11 whitespace-nowrap px-3 py-3 text-left align-middle font-medium">
                  Translations
                </th>
              {/if}
              <th class="h-11 whitespace-nowrap px-3 py-3 text-left align-middle font-medium">
                Updated
              </th>
              <th class="h-11 w-10 whitespace-nowrap px-3 py-3 text-left align-middle font-medium"></th>
            </tr>
          </thead>
          <Table.Body>
            {#each entries as entry (entry.id)}
              <Table.Row
                class="cursor-pointer"
                onclick={() =>
                  navigate(`/content/${collectionName}/${entry.id}`)}
              >
                <Table.Cell onclick={(e) => e.stopPropagation()}>
                  <input
                    type="checkbox"
                    checked={selectedIds.has(entry.id)}
                    onchange={() => toggleSelect(entry.id)}
                    class="rounded"
                  />
                </Table.Cell>
                {#each visibleFields as field}
                  <Table.Cell class="max-w-[200px] truncate">
                    {getFieldValue(entry, field.name)}
                  </Table.Cell>
                {/each}
                <Table.Cell>
                  <div class="flex flex-wrap items-center gap-1">
                    <Badge variant={statusVariant(entry.status)}>
                      {entry.status}
                    </Badge>
                    {#if contributionStateLabel(entry)}
                      <Badge variant={contributionStateVariant(resolvedContributionState(entry))} class="text-[10px]">
                        {contributionStateLabel(entry)}
                      </Badge>
                    {/if}
                    <Badge variant={reviewStateVariant(resolvedReviewState(entry))} class="text-[10px]">
                      {reviewStateLabel(entry)}
                    </Badge>
                    {#if (entry.review_state?.open_thread_count ?? 0) > 0}
                      <Badge variant="secondary" class="text-[10px]">
                        {entry.review_state?.open_thread_count} open thread{entry.review_state?.open_thread_count === 1 ? "" : "s"}
                      </Badge>
                    {/if}
                    {#if approvalProgress(entry)}
                      <Badge variant="outline" class="text-[10px]">
                        {approvalProgress(entry)}
                      </Badge>
                    {/if}
                    {#if workflowGovernanceLabel(entry)}
                      <Badge variant={workflowGovernanceVariant(entry)} class="text-[10px]">
                        {workflowGovernanceLabel(entry)}
                      </Badge>
                    {/if}
                    {#if reviewAssigneeSummary(entry)}
                      <Badge variant="outline" class="text-[10px]">
                        {reviewAssigneeSummary(entry)}
                      </Badge>
                    {/if}
                    {#if leaseStatusLabel(entry)}
                      <Badge variant={entryMutationBlockedByLease(entry) ? "outline" : "secondary"} class="text-[10px]">
                        {leaseStatusLabel(entry)}
                      </Badge>
                    {/if}
                    {#if entryDocumentSessionLabel(entry)}
                      <Badge variant="outline" class="text-[10px]">
                        {entryDocumentSessionLabel(entry)}
                      </Badge>
                    {/if}
                    {#if sharedDraftBadgeLabel(entry)}
                      <Badge variant={entry.document_collaboration?.diverged_field_count ? "default" : "outline"} class="text-[10px]">
                        {sharedDraftBadgeLabel(entry)}
                      </Badge>
                    {/if}
                    {#if recoveryBadgeLabel(entry)}
                      <Badge variant={recoveryCandidateFields(entry, true).length > 0 ? "secondary" : "outline"} class="text-[10px]">
                        {recoveryBadgeLabel(entry)}
                      </Badge>
                    {/if}
                    <Badge variant="outline" class="text-[10px]">
                      {liveStateLabel(entry)}
                    </Badge>
                    <Badge variant={liveReadinessVariant(entry)} class="text-[10px]">
                      {liveReadinessLabel(entry)}
                    </Badge>
                  </div>
                  {#if latestReviewDecisionSummary(entry)}
                    <p class="mt-1 max-w-[320px] truncate text-[11px] text-muted-foreground">
                      {latestReviewDecisionSummary(entry)}
                    </p>
                  {:else if contributionDecisionSummary(entry)}
                    <p class="mt-1 max-w-[320px] truncate text-[11px] text-muted-foreground">
                      {contributionDecisionSummary(entry)}
                    </p>
                  {:else if !isReadyToPublish(entry)}
                    <p class="mt-1 max-w-[320px] truncate text-[11px] text-muted-foreground">
                      {liveReadinessLabel(entry)}
                    </p>
                  {:else if leaseStatusHint(entry)}
                    <p class="mt-1 max-w-[320px] truncate text-[11px] text-muted-foreground">
                      {leaseStatusHint(entry)}
                    </p>
                  {:else if entryDocumentSessionHint(entry)}
                    <p class="mt-1 max-w-[320px] truncate text-[11px] text-muted-foreground">
                      {entryDocumentSessionHint(entry)}
                    </p>
                  {:else if recoveryHint(entry)}
                    <p class="mt-1 max-w-[320px] truncate text-[11px] text-muted-foreground">
                      {recoveryHint(entry)}
                    </p>
                  {:else if sharedDraftHint(entry)}
                    <p class="mt-1 max-w-[320px] truncate text-[11px] text-muted-foreground">
                      {sharedDraftHint(entry)}
                    </p>
                  {/if}
                  {#if reviewThreadTargetSummary(entry)}
                    <p class="mt-1 max-w-[320px] truncate text-[11px] text-muted-foreground">
                      Review blockers: {reviewThreadTargetSummary(entry)}
                    </p>
                  {/if}
                  {#if blockedCompareLabel(entry)}
                    <p class="mt-1 max-w-[320px] truncate text-[11px] font-medium text-foreground/80">
                      {blockedCompareLabel(entry)}
                    </p>
                  {/if}
                  {#if reviewRecoveryActionLabel(entry)}
                    <div class="mt-2">
                      <Button
                        variant="ghost"
                        size="sm"
                        class="h-7 px-2 text-xs"
                        onclick={(event) => {
                          event.stopPropagation();
                          openPrimaryReviewRecovery(entry);
                        }}
                      >
                        {#if canResumeRequestedChanges(entry)}
                          <Pencil class="mr-1.5 size-3.5" />
                        {:else if canOpenReviewBlockers(entry)}
                          <AlertCircle class="mr-1.5 size-3.5" />
                        {:else}
                          <Columns3 class="mr-1.5 size-3.5" />
                        {/if}
                        {reviewRecoveryActionLabel(entry)}
                      </Button>
                    </div>
                  {/if}
                </Table.Cell>
                <Table.Cell class="text-right">
                  <span class="flex items-center justify-end gap-1 text-xs text-muted-foreground">
                    <Eye class="size-3" />
                    {formatViewCount(getViewCount(entry))}
                  </span>
                </Table.Cell>
                {#if localizationActive}
                  <Table.Cell>
                    {@const visibleTranslations = entry.translations ?? []}
                    <div class="space-y-1">
                      <div class="flex items-center gap-1">
                        {#each visibleTranslations.slice(0, 3) as t}
                          <Badge
                            variant={t.status === "published" ? "default" : "secondary"}
                            class="text-[9px]"
                          >
                            {t.locale}
                          </Badge>
                        {/each}
                        {#if visibleTranslations.length > 3}
                          <span class="text-[10px] text-muted-foreground">
                            +{visibleTranslations.length - 3}
                          </span>
                        {/if}
                      </div>
                    <div class="flex flex-wrap items-center gap-1">
                      <Badge variant={translationHealthVariant(entry)} class="text-[9px]">
                        {translationCoverageLabel(entry)}
                      </Badge>
                      <span class="text-[10px] text-muted-foreground">{translationHealthSummary(entry)}</span>
                    </div>
                    {#if localizedDocumentCompatibilitySummary(entry)}
                      <p class="text-[10px] leading-5 text-amber-700">
                        Extension compatibility: {localizedDocumentCompatibilitySummary(entry)}
                      </p>
                    {/if}
                  </div>
                </Table.Cell>
              {/if}
              <Table.Cell class="text-muted-foreground">
                {formatDate(entry.updated_at)}
              </Table.Cell>
              <Table.Cell onclick={(e) => e.stopPropagation()}>
                <DropdownMenu.Root>
                  <DropdownMenu.Trigger>
                    <Button variant="ghost" size="sm" class="size-8 p-0">
                      <MoreHorizontal class="size-4" />
                    </Button>
                  </DropdownMenu.Trigger>
                  <DropdownMenu.Content align="end">
                    <DropdownMenu.Item
                      onclick={() =>
                        navigate(
                          `/content/${collectionName}/${entry.id}`,
                        )}
                    >
                      <Pencil class="size-4" />
                      <span>{canEditEntry(entry) ? "Edit" : "Open"}</span>
                    </DropdownMenu.Item>
                    {#if primaryDocumentSession(entry) || primarySharedDraftState(entry) || primaryRecoveryField(entry)}
                      <DropdownMenu.Item onclick={() => openPrimaryCollaborationContext(entry)}>
                        <Sparkles class="size-4" />
                        <span>
                          {#if primaryDocumentSession(entry)}
                            Open active collaboration context
                          {:else if primaryRecoveryField(entry)}
                            Inspect recommended recovery draft
                          {:else if primaryDivergedSharedDraftState(entry)?.diverged_from_entry}
                            Open diverged shared draft
                          {:else}
                            Open shared draft context
                          {/if}
                        </span>
                      </DropdownMenu.Item>
                    {/if}
                    {#if primaryRecoveryField(entry)}
                      <DropdownMenu.Item onclick={() => openRecoveryContext(entry)}>
                        <RefreshCw class="size-4" />
                        <span>Inspect persisted draft recovery</span>
                      </DropdownMenu.Item>
                    {/if}
                    {#if canQuickPublish(entry)}
                      <DropdownMenu.Item onclick={() => void quickPublishEntry(entry)}>
                        <Rocket class="size-4" />
                        <span>Publish now</span>
                      </DropdownMenu.Item>
                    {/if}
                    {#if canQuickSchedule(entry)}
                      <DropdownMenu.Item onclick={() => openScheduleDialog([entry])}>
                        <Calendar class="size-4" />
                        <span>Schedule…</span>
                      </DropdownMenu.Item>
                    {/if}
                    {#if canUnschedule(entry)}
                      <DropdownMenu.Item onclick={() => void unscheduleEntries([entry])}>
                        <RefreshCw class="size-4" />
                        <span>Clear schedule</span>
                      </DropdownMenu.Item>
                    {/if}
                    {#if localizationActive}
                      <DropdownMenu.Separator />
                      {#if baseLocaleTranslation(entry)}
                        <DropdownMenu.Item onclick={() => openBaseLocaleEntry(entry)}>
                          <Globe class="size-4" />
                          <span>Open base locale</span>
                        </DropdownMenu.Item>
                        <DropdownMenu.Item onclick={() => compareToBaseLocale(entry)}>
                          <Columns3 class="size-4" />
                          <span>Compare to base locale</span>
                        </DropdownMenu.Item>
                      {/if}
                      {#if firstDraftTranslation(entry)}
                        <DropdownMenu.Item
                          onclick={() => navigate(`/content/${collectionName}/${firstDraftTranslation(entry)?.entry_id}`)}
                        >
                          <Languages class="size-4" />
                          <span>Open draft translation</span>
                        </DropdownMenu.Item>
                      {/if}
                      {#if canCreateEntries && firstMissingLocale(entry)}
                        <DropdownMenu.Item onclick={() => void createNextTranslation(entry)}>
                          <Plus class="size-4" />
                          <span>Create {firstMissingLocale(entry)} translation</span>
                        </DropdownMenu.Item>
                      {/if}
                    {/if}
                    {#if canReviewEntries || canApproveEntries}
                      <DropdownMenu.Separator />
                      {#if resolvedReviewState(entry) === "changes_requested"}
                        <DropdownMenu.Item onclick={() => resumeRequestedChanges(entry)}>
                          <Pencil class="size-4" />
                          <span>Resume requested changes</span>
                        </DropdownMenu.Item>
                      {/if}
                      {#if (entry.review_state?.open_thread_count ?? 0) > 0}
                        <DropdownMenu.Item onclick={() => openBlockedReview(entry)}>
                          <AlertCircle class="size-4" />
                          <span>Open review blockers</span>
                        </DropdownMenu.Item>
                      {/if}
                      {#if canCompareBlockedField(entry)}
                        <DropdownMenu.Item onclick={() => openBlockedFieldCompare(entry)}>
                          <Columns3 class="size-4" />
                          <span>Compare blocker to live</span>
                        </DropdownMenu.Item>
                      {/if}
                      {#if entry.published_at || entry.status === "published" || entry.status === "scheduled"}
                        <DropdownMenu.Item onclick={() => openDraftLiveCompare(entry)}>
                          <Columns3 class="size-4" />
                          <span>Compare draft to live</span>
                        </DropdownMenu.Item>
                      {/if}
                      {#if canManageReviewAssignments}
                        <DropdownMenu.Item onclick={() => openReviewerDialog([entry])}>
                          <Settings class="size-4" />
                          <span>Manage reviewers</span>
                        </DropdownMenu.Item>
                      {/if}
                      {#if canReviewEntries && (resolvedReviewState(entry) === "drafting" || resolvedReviewState(entry) === "changes_requested")}
                        <DropdownMenu.Item
                          onclick={() => openReviewDecisionDialog(entry, "in_review")}
                          disabled={!canApplyReviewStateTransition("in_review", entry)}
                        >
                          <Check class="size-4" />
                          <span>Request review</span>
                        </DropdownMenu.Item>
                      {/if}
                      {#if canApproveEntries && resolvedReviewState(entry) === "in_review"}
                        <DropdownMenu.Item
                          onclick={() => openReviewDecisionDialog(entry, "approved")}
                          disabled={!canApplyReviewStateTransition("approved", entry)}
                        >
                          <Check class="size-4" />
                          <span>{entry.review_state?.current_user_approved ? "Approval recorded" : "Approve"}</span>
                        </DropdownMenu.Item>
                        <DropdownMenu.Item
                          onclick={() => openReviewDecisionDialog(entry, "changes_requested")}
                          disabled={!canApplyReviewStateTransition("changes_requested", entry)}
                        >
                          <AlertCircle class="size-4" />
                          <span>Request changes</span>
                        </DropdownMenu.Item>
                      {/if}
                      {#if canReviewEntries && resolvedReviewState(entry) === "in_review"}
                        <DropdownMenu.Item onclick={() => openReviewDecisionDialog(entry, "drafting")}>
                          <RefreshCw class="size-4" />
                          <span>Move to drafting</span>
                        </DropdownMenu.Item>
                      {/if}
                    {/if}
                    {#if contributionEnabled && canManageContributions}
                      <DropdownMenu.Separator />
                      {#if canApplyContributionStateTransition("proposed", entry)}
                        <DropdownMenu.Item onclick={() => openContributionDecisionDialog(entry, "proposed")}>
                          <RefreshCw class="size-4" />
                          <span>Move to proposed</span>
                        </DropdownMenu.Item>
                      {/if}
                      {#if canAcceptContribution(entry)}
                        <DropdownMenu.Item onclick={() => openContributionDecisionDialog(entry, "accepted")}>
                          <Sparkles class="size-4" />
                          <span>Accept contribution</span>
                        </DropdownMenu.Item>
                      {/if}
                      {#if canRejectContribution(entry)}
                        <DropdownMenu.Item onclick={() => openContributionDecisionDialog(entry, "rejected")}>
                          <AlertCircle class="size-4" />
                          <span>Reject contribution</span>
                        </DropdownMenu.Item>
                      {/if}
                    {/if}
                    <DropdownMenu.Separator />
                    <DropdownMenu.Item
                      class="text-destructive"
                      disabled={!canDeleteEntryAction(entry) || entryMutationBlockedByLease(entry)}
                      onclick={() => {
                        if (!canDeleteEntryAction(entry) || entryMutationBlockedByLease(entry)) return;
                        deleteTarget = entry;
                        showDeleteDialog = true;
                      }}
                    >
                      <Trash2 class="size-4" />
                      <span>Delete</span>
                    </DropdownMenu.Item>
                  </DropdownMenu.Content>
                </DropdownMenu.Root>
              </Table.Cell>
            </Table.Row>
          {/each}
        </Table.Body>
      </Table.Root>
      </div>
      {#if loading}
        <div class="flex items-center justify-center border-t bg-background/80 px-4 py-3 text-sm text-muted-foreground">
          <Loader2 class="mr-2 size-4 animate-spin" />
          Refreshing entries...
        </div>
      {/if}
    </div>
  {:else if viewMode === "list"}
    <!-- List view -->
    <div class="space-y-2">
      {#each entries as entry (entry.id)}
        <button
          class="flex w-full items-center gap-4 rounded-lg border px-4 py-3 text-left transition-colors hover:bg-muted/50"
          onclick={() =>
            navigate(`/content/${collectionName}/${entry.id}`)}
        >
          <div class="min-w-0 flex-1">
            <p class="font-medium">{getEntryTitle(entry)}</p>
            <p class="truncate text-sm text-muted-foreground">
              {entry.slug || "No slug"} · Updated {formatDate(entry.updated_at)}
            </p>
          </div>
          <span class="flex items-center gap-1 text-xs text-muted-foreground">
            <Eye class="size-3" />
            {formatViewCount(getViewCount(entry))}
          </span>
          {#if localizationActive && entry.translations && entry.translations.length > 0}
            <div class="flex items-center gap-1">
              {#each entry.translations.slice(0, 3) as t}
                <Badge
                  variant={t.status === "published" ? "default" : "secondary"}
                  class="text-[9px]"
                >
                  {t.locale}
                </Badge>
              {/each}
            </div>
          {/if}
          {#if localizationActive}
            <div class="min-w-[120px] text-right">
              <Badge variant={translationHealthVariant(entry)} class="text-[9px]">
                {translationCoverageLabel(entry)}
              </Badge>
              <p class="mt-1 text-[10px] text-muted-foreground">{translationHealthSummary(entry)}</p>
              {#if localizedDocumentCompatibilitySummary(entry)}
                <p class="mt-1 text-[10px] leading-5 text-amber-700">{localizedDocumentCompatibilitySummary(entry)}</p>
              {/if}
            </div>
          {/if}
          <div class="flex items-center gap-1">
            <Badge variant={statusVariant(entry.status)}>
              {entry.status}
            </Badge>
            {#if contributionStateLabel(entry)}
              <Badge variant={contributionStateVariant(resolvedContributionState(entry))} class="text-[10px]">
                {contributionStateLabel(entry)}
              </Badge>
            {/if}
            <Badge variant={reviewStateVariant(resolvedReviewState(entry))} class="text-[10px]">
              {reviewStateLabel(entry)}
            </Badge>
            {#if (entry.review_state?.open_thread_count ?? 0) > 0}
              <Badge variant="secondary" class="text-[10px]">
                {entry.review_state?.open_thread_count} open thread{entry.review_state?.open_thread_count === 1 ? "" : "s"}
              </Badge>
            {/if}
            {#if approvalProgress(entry)}
              <Badge variant="outline" class="text-[10px]">
                {approvalProgress(entry)}
              </Badge>
            {/if}
            {#if workflowGovernanceLabel(entry)}
              <Badge variant={workflowGovernanceVariant(entry)} class="text-[10px]">
                {workflowGovernanceLabel(entry)}
              </Badge>
            {/if}
            {#if reviewAssigneeSummary(entry)}
              <Badge variant="outline" class="text-[10px]">
                {reviewAssigneeSummary(entry)}
              </Badge>
            {/if}
            {#if leaseStatusLabel(entry)}
              <Badge variant={entryMutationBlockedByLease(entry) ? "outline" : "secondary"} class="text-[10px]">
                {leaseStatusLabel(entry)}
              </Badge>
            {/if}
            {#if entryDocumentSessionLabel(entry)}
              <Badge variant="outline" class="text-[10px]">
                {entryDocumentSessionLabel(entry)}
              </Badge>
            {/if}
            {#if sharedDraftBadgeLabel(entry)}
              <Badge variant={entry.document_collaboration?.diverged_field_count ? "default" : "outline"} class="text-[10px]">
                {sharedDraftBadgeLabel(entry)}
              </Badge>
            {/if}
            {#if recoveryBadgeLabel(entry)}
              <Badge variant={recoveryCandidateFields(entry, true).length > 0 ? "secondary" : "outline"} class="text-[10px]">
                {recoveryBadgeLabel(entry)}
              </Badge>
            {/if}
            <Badge variant="outline" class="text-[10px]">
              {liveStateLabel(entry)}
            </Badge>
            <Badge variant={liveReadinessVariant(entry)} class="text-[10px]">
              {liveReadinessLabel(entry)}
            </Badge>
          </div>
          {#if latestReviewDecisionSummary(entry)}
            <p class="max-w-[240px] truncate text-xs text-muted-foreground">
              {latestReviewDecisionSummary(entry)}
            </p>
          {:else if contributionDecisionSummary(entry)}
            <p class="max-w-[240px] truncate text-xs text-muted-foreground">
              {contributionDecisionSummary(entry)}
            </p>
          {:else if !isReadyToPublish(entry)}
            <p class="max-w-[240px] truncate text-xs text-muted-foreground">
              {liveReadinessLabel(entry)}
            </p>
          {:else if leaseStatusHint(entry)}
            <p class="max-w-[240px] truncate text-xs text-muted-foreground">
              {leaseStatusHint(entry)}
            </p>
          {:else if entryDocumentSessionHint(entry)}
            <p class="max-w-[240px] truncate text-xs text-muted-foreground">
              {entryDocumentSessionHint(entry)}
            </p>
          {:else if recoveryHint(entry)}
            <p class="max-w-[240px] truncate text-xs text-muted-foreground">
              {recoveryHint(entry)}
            </p>
          {:else if sharedDraftHint(entry)}
            <p class="max-w-[240px] truncate text-xs text-muted-foreground">
              {sharedDraftHint(entry)}
            </p>
          {/if}
          {#if reviewThreadTargetSummary(entry)}
            <p class="max-w-[240px] truncate text-xs text-muted-foreground">
              Review blockers: {reviewThreadTargetSummary(entry)}
            </p>
          {/if}
          {#if blockedCompareLabel(entry)}
            <p class="max-w-[240px] truncate text-xs font-medium text-foreground/80">
              {blockedCompareLabel(entry)}
            </p>
          {/if}
          {#if reviewRecoveryActionLabel(entry)}
            <p class="max-w-[240px] truncate text-xs font-medium text-foreground/80">
              Next: {reviewRecoveryActionLabel(entry)}
            </p>
          {/if}
        </button>
      {/each}
      {#if loading}
        <div class="flex items-center justify-center py-3 text-sm text-muted-foreground">
          <Loader2 class="mr-2 size-4 animate-spin" />
          Refreshing entries...
        </div>
      {/if}
    </div>
  {:else if viewMode === "grid"}
    <!-- Grid view -->
    <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
      {#each entries as entry (entry.id)}
        <button
          class="rounded-lg border p-4 text-left transition-colors hover:bg-muted/50"
          onclick={() =>
            navigate(`/content/${collectionName}/${entry.id}`)}
        >
          <p class="mb-2 font-medium">{getEntryTitle(entry)}</p>
          <div class="space-y-1">
            {#each visibleFields.slice(0, 2) as field}
              <p class="truncate text-xs text-muted-foreground">
                <span class="font-medium">{field.label}:</span>
                {getFieldValue(entry, field.name)}
              </p>
            {/each}
          </div>
          <div class="mt-3 flex items-center justify-between">
            <div class="flex items-center gap-1">
              <Badge variant={statusVariant(entry.status)}>
                {entry.status}
              </Badge>
              {#if contributionStateLabel(entry)}
                <Badge variant={contributionStateVariant(resolvedContributionState(entry))} class="text-[10px]">
                  {contributionStateLabel(entry)}
                </Badge>
              {/if}
              <Badge variant={reviewStateVariant(resolvedReviewState(entry))} class="text-[10px]">
                {reviewStateLabel(entry)}
              </Badge>
              {#if (entry.review_state?.open_thread_count ?? 0) > 0}
                <Badge variant="secondary" class="text-[10px]">
                  {entry.review_state?.open_thread_count} open thread{entry.review_state?.open_thread_count === 1 ? "" : "s"}
                </Badge>
              {/if}
              {#if approvalProgress(entry)}
                <Badge variant="outline" class="text-[10px]">
                  {approvalProgress(entry)}
                </Badge>
              {/if}
              {#if workflowGovernanceLabel(entry)}
                <Badge variant={workflowGovernanceVariant(entry)} class="text-[10px]">
                  {workflowGovernanceLabel(entry)}
                </Badge>
              {/if}
              {#if reviewAssigneeSummary(entry)}
                <Badge variant="outline" class="text-[10px]">
                  {reviewAssigneeSummary(entry)}
                </Badge>
              {/if}
              {#if leaseStatusLabel(entry)}
                <Badge variant={entryMutationBlockedByLease(entry) ? "outline" : "secondary"} class="text-[10px]">
                  {leaseStatusLabel(entry)}
                </Badge>
              {/if}
              {#if entryDocumentSessionLabel(entry)}
                <Badge variant="outline" class="text-[10px]">
                  {entryDocumentSessionLabel(entry)}
                </Badge>
              {/if}
              {#if sharedDraftBadgeLabel(entry)}
                <Badge variant={entry.document_collaboration?.diverged_field_count ? "default" : "outline"} class="text-[10px]">
                  {sharedDraftBadgeLabel(entry)}
                </Badge>
              {/if}
              {#if recoveryBadgeLabel(entry)}
                <Badge variant={recoveryCandidateFields(entry, true).length > 0 ? "secondary" : "outline"} class="text-[10px]">
                  {recoveryBadgeLabel(entry)}
                </Badge>
              {/if}
              <Badge variant="outline" class="text-[10px]">
                {liveStateLabel(entry)}
              </Badge>
              <Badge variant={liveReadinessVariant(entry)} class="text-[10px]">
                {liveReadinessLabel(entry)}
              </Badge>
            </div>
            <div class="flex items-center gap-3">
              {#if localizationActive}
                <div class="text-right">
                  <Badge variant={translationHealthVariant(entry)} class="text-[9px]">
                    {translationCoverageLabel(entry)}
                  </Badge>
                  <p class="mt-1 text-[10px] text-muted-foreground">{translationHealthSummary(entry)}</p>
                  {#if localizedDocumentCompatibilitySummary(entry)}
                    <p class="mt-1 max-w-[240px] text-[10px] leading-5 text-amber-700">{localizedDocumentCompatibilitySummary(entry)}</p>
                  {/if}
                </div>
              {/if}
              <span class="flex items-center gap-1 text-xs text-muted-foreground">
                <Eye class="size-3" />
                {formatViewCount(getViewCount(entry))}
              </span>
              <span class="text-xs text-muted-foreground">
                {formatDate(entry.updated_at)}
              </span>
            </div>
          </div>
          {#if latestReviewDecisionSummary(entry)}
            <p class="mt-2 truncate text-xs text-muted-foreground">
              {latestReviewDecisionSummary(entry)}
            </p>
          {:else if contributionDecisionSummary(entry)}
            <p class="mt-2 truncate text-xs text-muted-foreground">
              {contributionDecisionSummary(entry)}
            </p>
          {:else if !isReadyToPublish(entry)}
            <p class="mt-2 truncate text-xs text-muted-foreground">
              {liveReadinessLabel(entry)}
            </p>
          {:else if leaseStatusHint(entry)}
            <p class="mt-2 truncate text-xs text-muted-foreground">
              {leaseStatusHint(entry)}
            </p>
          {:else if entryDocumentSessionHint(entry)}
            <p class="mt-2 truncate text-xs text-muted-foreground">
              {entryDocumentSessionHint(entry)}
            </p>
          {:else if recoveryHint(entry)}
            <p class="mt-2 truncate text-xs text-muted-foreground">
              {recoveryHint(entry)}
            </p>
          {:else if sharedDraftHint(entry)}
            <p class="mt-2 truncate text-xs text-muted-foreground">
              {sharedDraftHint(entry)}
            </p>
          {/if}
          {#if reviewThreadTargetSummary(entry)}
            <p class="mt-2 truncate text-xs text-muted-foreground">
              Review blockers: {reviewThreadTargetSummary(entry)}
            </p>
          {/if}
          {#if blockedCompareLabel(entry)}
            <p class="mt-2 truncate text-xs font-medium text-foreground/80">
              {blockedCompareLabel(entry)}
            </p>
          {/if}
          {#if reviewRecoveryActionLabel(entry)}
            <p class="mt-2 truncate text-xs font-medium text-foreground/80">
              Next: {reviewRecoveryActionLabel(entry)}
            </p>
          {/if}
        </button>
      {/each}
    </div>
  {:else if viewMode === "kanban"}
    <!-- Kanban view -->
    <div class="space-y-3">
      <div class="flex flex-wrap items-center gap-2">
        {#if kanbanGroupableFields.length > 1}
        <div class="flex items-center gap-2">
          <span class="text-xs text-muted-foreground">Group by:</span>
          <Select.Root type="single" value={kanbanGroupField} onValueChange={(v) => { if (v) kanbanGroupField = v; }}>
            <Select.Trigger class="h-7 w-32 text-xs">
              {kanbanGroupableFields.find((f) => f.name === kanbanGroupField)?.label ?? kanbanGroupField}
            </Select.Trigger>
            <Select.Content>
              {#each kanbanGroupableFields as field}
                <Select.Item value={field.name}>{field.label}</Select.Item>
              {/each}
            </Select.Content>
          </Select.Root>
        </div>
        {/if}
        {#if loading}
          <span class="flex items-center gap-1.5 text-xs text-muted-foreground">
            <Loader2 class="size-3.5 animate-spin" />
            Refreshing board
          </span>
        {/if}
      </div>

      <div class="flex gap-4 overflow-x-auto pb-4">
        {#each Object.entries(kanbanColumns) as [column, columnEntries]}
          <!-- svelte-ignore a11y_no_static_element_interactions -->
          <div
            class="flex w-72 shrink-0 flex-col rounded-lg border bg-muted/30 {dragOverColumn === column ? 'ring-2 ring-primary' : ''}"
            ondragover={(e) => handleKanbanDragOver(e, column)}
            ondragleave={() => (dragOverColumn = null)}
            ondrop={() => handleKanbanDrop(column)}
          >
            <!-- Column header -->
            <div class="flex items-center justify-between border-b px-3 py-2">
              <div class="flex items-center gap-2">
                <Badge
                  variant={
                    kanbanGroupField === "review_state" && column !== "_other"
                      ? reviewStateVariant(column as EntryReviewState["status"])
                      : kanbanGroupField === "contribution_state" && column !== "_other"
                        ? contributionStateVariant(column as EntryContributionState["status"])
                      : column === "published"
                        ? "default"
                        : column === "archived"
                          ? "outline"
                          : "secondary"
                  }
                  class="text-[10px]"
                >
                  {column === "_other"
                    ? "Other"
                    : kanbanGroupField === "review_state"
                      ? reviewStateOptionLabel(column as EntryReviewState["status"])
                      : kanbanGroupField === "contribution_state"
                        ? CONTRIBUTION_STATE_OPTIONS.find((state) => state.value === column)?.label ?? column
                      : column}
                </Badge>
                <span class="text-xs text-muted-foreground">{columnEntries.length}</span>
              </div>
              {#if canStartEntryFlow}
                <Button
                  variant="ghost"
                  size="sm"
                  class="size-6 p-0"
                  onclick={() => navigate(`/content/${collectionName}/new`)}
                >
                  <Plus class="size-3" />
                </Button>
              {/if}
            </div>

            <!-- Cards -->
            <div class="flex-1 space-y-2 p-2" style="min-height: 100px;">
              {#each columnEntries as entry (entry.id)}
                <!-- svelte-ignore a11y_no_static_element_interactions -->
                <div
                  class="cursor-grab rounded-md border bg-background p-3 shadow-sm transition-shadow hover:shadow-md active:cursor-grabbing"
                  draggable="true"
                  ondragstart={() => handleKanbanDragStart(entry)}
                  ondragend={() => { draggingEntry = null; dragOverColumn = null; }}
                >
                  <button
                    class="w-full text-left"
                    onclick={() => navigate(`/content/${collectionName}/${entry.id}`)}
                  >
                    <p class="text-sm font-medium">{getEntryTitle(entry)}</p>
                    {#if visibleFields[1]}
                      <p class="mt-1 truncate text-xs text-muted-foreground">
                        {getFieldValue(entry, visibleFields[1].name)}
                      </p>
                    {/if}
                    <div class="mt-2 flex items-center justify-between text-[10px] text-muted-foreground">
                      <span>{formatDate(entry.updated_at)}</span>
                      <div class="flex items-center gap-1">
                        {#if kanbanGroupField !== "status"}
                          <Badge variant={statusVariant(entry.status)} class="text-[9px]">{entry.status}</Badge>
                        {/if}
                        {#if kanbanGroupField !== "contribution_state" && contributionStateLabel(entry)}
                          <Badge variant={contributionStateVariant(resolvedContributionState(entry))} class="text-[9px]">
                            {contributionStateLabel(entry)}
                          </Badge>
                        {/if}
                        {#if kanbanGroupField !== "review_state"}
                          <Badge variant={reviewStateVariant(resolvedReviewState(entry))} class="text-[9px]">
                            {reviewStateLabel(entry)}
                          </Badge>
                        {/if}
                        {#if (entry.review_state?.open_thread_count ?? 0) > 0}
                          <Badge variant="secondary" class="text-[9px]">
                            {entry.review_state?.open_thread_count} thread{entry.review_state?.open_thread_count === 1 ? "" : "s"}
                          </Badge>
                        {/if}
                        {#if approvalProgress(entry)}
                          <Badge variant="outline" class="text-[9px]">
                            {approvalProgress(entry)}
                          </Badge>
                        {/if}
                        {#if workflowGovernanceLabel(entry)}
                          <Badge variant={workflowGovernanceVariant(entry)} class="text-[9px]">
                            {workflowGovernanceLabel(entry)}
                          </Badge>
                        {/if}
                        {#if reviewAssigneeSummary(entry)}
                          <Badge variant="outline" class="text-[9px]">
                            {reviewAssigneeSummary(entry)}
                          </Badge>
                        {/if}
                        {#if leaseStatusLabel(entry)}
                          <Badge variant={entryMutationBlockedByLease(entry) ? "outline" : "secondary"} class="text-[9px]">
                            {leaseStatusLabel(entry)}
                          </Badge>
                        {/if}
                        {#if entryDocumentSessionLabel(entry)}
                          <Badge variant="outline" class="text-[9px]">
                            {entryDocumentSessionLabel(entry)}
                          </Badge>
                        {/if}
                        {#if sharedDraftBadgeLabel(entry)}
                          <Badge variant={entry.document_collaboration?.diverged_field_count ? "default" : "outline"} class="text-[9px]">
                            {sharedDraftBadgeLabel(entry)}
                          </Badge>
                        {/if}
                        {#if recoveryBadgeLabel(entry)}
                          <Badge variant={recoveryCandidateFields(entry, true).length > 0 ? "secondary" : "outline"} class="text-[9px]">
                            {recoveryBadgeLabel(entry)}
                          </Badge>
                        {/if}
                        <Badge variant={liveReadinessVariant(entry)} class="text-[9px]">
                          {liveReadinessLabel(entry)}
                        </Badge>
                        {#if localizationActive}
                          <Badge variant={translationHealthVariant(entry)} class="text-[9px]">
                            {translationCoverageLabel(entry)}
                          </Badge>
                        {/if}
                      </div>
                    </div>
                    {#if latestReviewDecisionSummary(entry)}
                      <p class="mt-2 truncate text-[10px] text-muted-foreground">
                        {latestReviewDecisionSummary(entry)}
                      </p>
                    {:else if contributionDecisionSummary(entry)}
                      <p class="mt-2 truncate text-[10px] text-muted-foreground">
                        {contributionDecisionSummary(entry)}
                      </p>
                    {:else if leaseStatusHint(entry)}
                      <p class="mt-2 truncate text-[10px] text-muted-foreground">
                        {leaseStatusHint(entry)}
                      </p>
                    {:else if entryDocumentSessionHint(entry)}
                      <p class="mt-2 truncate text-[10px] text-muted-foreground">
                        {entryDocumentSessionHint(entry)}
                      </p>
                    {:else if recoveryHint(entry)}
                      <p class="mt-2 truncate text-[10px] text-muted-foreground">
                        {recoveryHint(entry)}
                      </p>
                    {:else if sharedDraftHint(entry)}
                      <p class="mt-2 truncate text-[10px] text-muted-foreground">
                        {sharedDraftHint(entry)}
                      </p>
                    {:else if localizationActive}
                      <p class="mt-2 truncate text-[10px] text-muted-foreground">
                        {translationHealthSummary(entry)}
                      </p>
                      {#if localizedDocumentCompatibilitySummary(entry)}
                        <p class="mt-2 truncate text-[10px] text-amber-700">
                          {localizedDocumentCompatibilitySummary(entry)}
                        </p>
                      {/if}
                    {/if}
                    {#if reviewThreadTargetSummary(entry)}
                      <p class="mt-2 truncate text-[10px] text-muted-foreground">
                        Review blockers: {reviewThreadTargetSummary(entry)}
                      </p>
                    {/if}
                    {#if blockedCompareLabel(entry)}
                      <p class="mt-2 truncate text-[10px] font-medium text-foreground/80">
                        {blockedCompareLabel(entry)}
                      </p>
                    {/if}
                    {#if reviewRecoveryActionLabel(entry)}
                      <p class="mt-2 truncate text-[10px] font-medium text-foreground/80">
                        Next: {reviewRecoveryActionLabel(entry)}
                      </p>
                    {/if}
                  </button>
                </div>
              {/each}
              {#if columnEntries.length === 0}
                <div class="flex items-center justify-center py-6 text-xs text-muted-foreground">
                  Drop entries here
                </div>
              {/if}
            </div>
          </div>
        {/each}
      </div>
    </div>
  {:else if viewMode === "calendar"}
    <!-- Calendar view -->
    <div class="space-y-3">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="flex items-center gap-2">
          <Button variant="outline" size="sm" onclick={prevMonth}>
            <ChevronLeft class="size-4" />
          </Button>
          <h3 class="min-w-[160px] text-center text-sm font-semibold">{calendarMonthLabel}</h3>
          <Button variant="outline" size="sm" onclick={nextMonth}>
            <ChevronRight class="size-4" />
          </Button>
          <Button variant="ghost" size="sm" onclick={goToToday}>Today</Button>
        </div>
        <div class="flex items-center gap-2">
          <span class="text-xs text-muted-foreground">Date field:</span>
          <Select.Root type="single" value={calendarDateField} onValueChange={(v) => { if (v) calendarDateField = v; }}>
            <Select.Trigger class="h-7 w-32 text-xs">
              {dateFields.find((f) => f.name === calendarDateField)?.label ?? calendarDateField}
            </Select.Trigger>
            <Select.Content>
              {#each dateFields as field}
                <Select.Item value={field.name}>{field.label}</Select.Item>
              {/each}
            </Select.Content>
          </Select.Root>
        </div>
      </div>

      <div class="rounded-lg border">
        <!-- Day names header -->
        <div class="grid grid-cols-7 border-b">
          {#each ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"] as day}
            <div class="px-2 py-1.5 text-center text-xs font-medium text-muted-foreground">
              {day}
            </div>
          {/each}
        </div>

        <!-- Calendar grid -->
        <div class="grid grid-cols-7">
          {#each calendarDays as day, i}
            <div
              class="min-h-[90px] border-b border-r p-1 {!day.isCurrentMonth ? 'bg-muted/30' : ''} {day.date === today.date && day.month === today.month && day.year === today.year ? 'bg-primary/5' : ''} {i % 7 === 6 ? 'border-r-0' : ''}"
            >
              <div class="flex items-center justify-between px-1">
                <span class="text-xs {!day.isCurrentMonth ? 'text-muted-foreground/50' : day.date === today.date && day.month === today.month ? 'font-bold text-primary' : 'text-muted-foreground'}">
                  {day.date}
                </span>
                {#if day.isCurrentMonth && canStartEntryFlow}
                  <button
                    class="rounded p-0.5 text-muted-foreground/30 hover:text-primary"
                    onclick={() => navigate(`/content/${collectionName}/new`)}
                    title={canCreateEntries ? "Create entry on this date" : "Submit contribution"}
                  >
                    <Plus class="size-3" />
                  </button>
                {/if}
              </div>
              <div class="mt-0.5 space-y-0.5">
                {#each day.entries.slice(0, 3) as entry}
                  <button
                    class="flex w-full items-center gap-1 truncate rounded px-1 py-0.5 text-left text-[10px] transition-colors hover:bg-accent {entry.status === 'published' ? 'bg-primary/10 text-primary' : entry.status === 'draft' ? 'bg-muted text-muted-foreground' : 'bg-muted/50 text-muted-foreground/70'} {entryMutationBlockedByLease(entry) ? 'ring-1 ring-amber-300 dark:ring-amber-700' : entryEditingByCurrentUser(entry) ? 'ring-1 ring-sky-300 dark:ring-sky-700' : ''}"
                    onclick={() => navigate(`/content/${collectionName}/${entry.id}`)}
                    title={entryDocumentSessionHint(entry) ?? leaseStatusHint(entry) ?? getEntryTitle(entry)}
                  >
                    {#if entryMutationBlockedByLease(entry)}
                      <Lock class="size-2.5 shrink-0" />
                    {:else if entryEditingByCurrentUser(entry)}
                      <Pencil class="size-2.5 shrink-0" />
                    {/if}
                    <span class="truncate">{getEntryTitle(entry)}</span>
                  </button>
                {/each}
                {#if day.entries.length > 3}
                  <span class="px-1 text-[10px] text-muted-foreground">
                    +{day.entries.length - 3} more
                  </span>
                {/if}
              </div>
            </div>
          {/each}
        </div>
      </div>
      {#if loading}
        <div class="flex items-center gap-1.5 text-xs text-muted-foreground">
          <Loader2 class="size-3.5 animate-spin" />
          Refreshing calendar
        </div>
      {/if}
    </div>
  {/if}

  <!-- Pagination -->
  {#if totalPages > 1}
    <div class="flex items-center justify-between">
      <p class="text-sm text-muted-foreground">
        Page {page} of {totalPages}
      </p>
      <div class="flex gap-2">
        <Button
          variant="outline"
          size="sm"
          disabled={page <= 1}
          onclick={() => page--}
        >
          <ChevronLeft class="mr-1 size-4" />
          Previous
        </Button>
        <Button
          variant="outline"
          size="sm"
          disabled={page >= totalPages}
          onclick={() => page++}
        >
          Next
          <ChevronRight class="ml-1 size-4" />
        </Button>
      </div>
    </div>
  {/if}
</div>

<Dialog.Root bind:open={showReviewDecisionDialog}>
  <Dialog.Content class="sm:max-w-lg">
    <Dialog.Header>
      <Dialog.Title>{reviewDecisionActionLabel(pendingReviewStatus)}</Dialog.Title>
      <Dialog.Description>
        {pendingReviewEntries.length > 1
          ? `Apply this review action to ${pendingReviewEntries.length} selected entries with one shared note.`
          : "Add optional context for this review action so the list workflow carries the same history as the editor."}
      </Dialog.Description>
    </Dialog.Header>
    <div class="space-y-3">
      {#if pendingReviewEntries.length === 1}
        <div class="rounded-md border bg-muted/40 px-3 py-2 text-sm">
          <p class="font-medium text-foreground">{getEntryTitle(pendingReviewEntries[0])}</p>
          <p class="text-xs text-muted-foreground">
            {pendingReviewEntries[0].slug || pendingReviewEntries[0].id}
          </p>
        </div>
      {:else if pendingReviewEntries.length > 1}
        <div class="rounded-md border bg-muted/40 px-3 py-2 text-sm">
          <p class="font-medium text-foreground">{pendingReviewEntries.length} entries selected</p>
          <p class="mt-1 text-xs text-muted-foreground">
            {pendingReviewEntries.slice(0, 3).map((entry) => getEntryTitle(entry)).join(", ")}
            {pendingReviewEntries.length > 3 ? ` +${pendingReviewEntries.length - 3} more` : ""}
          </p>
        </div>
      {/if}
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
      {#if reviewDecisionNoteRequired(pendingReviewStatus)}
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
          pendingReviewEntries = [];
          pendingReviewStatus = null;
          reviewDecisionNote = "";
        }}
      >
        Cancel
      </Button>
      <Button
        onclick={() => void confirmReviewDecision()}
        disabled={pendingReviewEntries.length === 0 || !pendingReviewStatus || (reviewDecisionNoteRequired(pendingReviewStatus) && !reviewDecisionNote.trim())}
      >
        {reviewDecisionActionLabel(pendingReviewStatus)}
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

<Dialog.Root bind:open={showScheduleDialog}>
  <Dialog.Content class="sm:max-w-lg">
    <Dialog.Header>
      <Dialog.Title>Schedule Publishing</Dialog.Title>
      <Dialog.Description>
        {pendingScheduleEntries.length > 1
          ? `Schedule ${pendingScheduleEntries.length} selected entries with one shared publish time.`
          : "Choose when this entry should go live."}
      </Dialog.Description>
    </Dialog.Header>
    <div class="space-y-3">
      {#if pendingScheduleEntries.length === 1}
        <div class="rounded-md border bg-muted/40 px-3 py-2 text-sm">
          <p class="font-medium text-foreground">{getEntryTitle(pendingScheduleEntries[0])}</p>
          <p class="text-xs text-muted-foreground">
            {pendingScheduleEntries[0].slug || pendingScheduleEntries[0].id}
          </p>
        </div>
      {:else if pendingScheduleEntries.length > 1}
        <div class="rounded-md border bg-muted/40 px-3 py-2 text-sm">
          <p class="font-medium text-foreground">{pendingScheduleEntries.length} entries selected</p>
          <p class="mt-1 text-xs text-muted-foreground">
            Scheduling uses the same timestamp for every selected entry.
          </p>
        </div>
      {/if}
      <label class="space-y-2">
        <span class="text-sm font-medium">Publish at</span>
        <Input type="datetime-local" bind:value={scheduleAt} />
      </label>
      <p class="text-xs text-muted-foreground">
        Entries must already be approved and free of open review blockers before they can be scheduled.
      </p>
    </div>
    <Dialog.Footer>
      <Button
        variant="outline"
        onclick={() => {
          showScheduleDialog = false;
          pendingScheduleEntries = [];
          scheduleAt = "";
        }}
        disabled={bulkScheduling}
      >
        Cancel
      </Button>
      <Button onclick={() => void submitScheduleEntries()} disabled={bulkScheduling || !scheduleAt}>
        {#if bulkScheduling}
          <Loader2 class="mr-2 size-4 animate-spin" />
        {/if}
        Schedule
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

<Dialog.Root bind:open={showReviewerDialog}>
  <Dialog.Content class="sm:max-w-lg">
    <Dialog.Header>
      <Dialog.Title>Assign Reviewers</Dialog.Title>
      <Dialog.Description>
        {pendingReviewerEntries.length > 1
          ? `Replace reviewers across ${pendingReviewerEntries.length} selected entries with one shared assignment set.`
          : "Choose who should own review for this entry."}
      </Dialog.Description>
    </Dialog.Header>
    <div class="space-y-3">
      {#if pendingReviewerEntries.length === 1}
        <div class="rounded-md border bg-muted/40 px-3 py-2 text-sm">
          <p class="font-medium text-foreground">{getEntryTitle(pendingReviewerEntries[0])}</p>
          <p class="text-xs text-muted-foreground">
            {pendingReviewerEntries[0].slug || pendingReviewerEntries[0].id}
          </p>
        </div>
      {:else if pendingReviewerEntries.length > 1}
        <div class="rounded-md border bg-muted/40 px-3 py-2 text-sm">
          <p class="font-medium text-foreground">{pendingReviewerEntries.length} entries selected</p>
          <p class="mt-1 text-xs text-muted-foreground">
            Saving replaces reviewer assignments on all selected entries.
          </p>
        </div>
      {/if}
      {#if reviewAssignmentPolicy === "required"}
        <div class="rounded-md border border-amber-200 bg-amber-50 px-3 py-2 text-xs text-amber-900 dark:border-amber-900/60 dark:bg-amber-950/40 dark:text-amber-200">
          This collection requires assigned reviewers before entries can move into review.
          {#if selectedApproverCount() < requiredApprovals}
            Select at least {requiredApprovals} approval-capable reviewer{requiredApprovals === 1 ? "" : "s"} to satisfy the approval threshold.
          {/if}
        </div>
      {/if}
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
              <input
                type="checkbox"
                class="mt-1 rounded border-input"
                checked={selectedReviewerIds.includes(reviewer.user_id)}
                onchange={(event) => toggleReviewerSelection(reviewer.user_id, event.currentTarget.checked)}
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
    </div>
    <Dialog.Footer>
      <Button
        variant="outline"
        onclick={() => {
          showReviewerDialog = false;
          pendingReviewerEntries = [];
          selectedReviewerIds = [];
        }}
        disabled={reviewAssigneesMutating}
      >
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

<Dialog.Root bind:open={showContributionDecisionDialog}>
  <Dialog.Content class="sm:max-w-lg">
    <Dialog.Header>
      <Dialog.Title>{contributionDecisionActionLabel(pendingContributionStatus)}</Dialog.Title>
      <Dialog.Description>
        {contributionDecisionDescription(pendingContributionStatus)}
      </Dialog.Description>
    </Dialog.Header>
    <div class="space-y-3">
      {#if pendingContributionEntries.length === 1}
        <div class="rounded-md border bg-muted/40 px-3 py-2 text-sm">
          <p class="font-medium text-foreground">{getEntryTitle(pendingContributionEntries[0])}</p>
          <p class="text-xs text-muted-foreground">
            {pendingContributionEntries[0].slug || pendingContributionEntries[0].id}
          </p>
        </div>
      {:else if pendingContributionEntries.length > 1}
        <div class="rounded-md border bg-muted/40 px-3 py-2 text-sm">
          <p class="font-medium text-foreground">{pendingContributionEntries.length} entries selected</p>
          <p class="mt-1 text-xs text-muted-foreground">
            This decision will be applied to every selected contribution.
          </p>
        </div>
      {/if}
      <label class="space-y-2">
        <span class="text-sm font-medium">
          Note{contributionDecisionNoteRequired(pendingContributionStatus) ? " (required)" : " (optional)"}
        </span>
        <textarea
          class="min-h-[120px] w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
          bind:value={contributionDecisionNote}
          placeholder={pendingContributionStatus === "rejected" ? "Explain what needs to change before this can be accepted." : "Add optional context for the contribution inbox."}
        ></textarea>
      </label>
    </div>
    <Dialog.Footer>
      <Button
        variant="outline"
        onclick={() => {
          showContributionDecisionDialog = false;
          pendingContributionEntries = [];
          pendingContributionStatus = null;
          contributionDecisionNote = "";
        }}
        disabled={contributionStateMutating}
      >
        Cancel
      </Button>
      <Button
        onclick={() => void confirmContributionDecision()}
        disabled={contributionStateMutating || !pendingContributionStatus || (contributionDecisionNoteRequired(pendingContributionStatus) && !contributionDecisionNote.trim())}
      >
        {#if contributionStateMutating}
          <Loader2 class="mr-2 size-4 animate-spin" />
        {/if}
        {contributionDecisionActionLabel(pendingContributionStatus)}
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

<!-- Delete confirmation dialog -->
<AlertDialog.Root bind:open={showDeleteDialog}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>Delete entry</AlertDialog.Title>
      <AlertDialog.Description>
        Are you sure you want to delete "{deleteTarget
          ? getEntryTitle(deleteTarget)
          : ""}"? This action cannot be undone.
      </AlertDialog.Description>
    </AlertDialog.Header>
    <AlertDialog.Footer>
      <AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
      <AlertDialog.Action
        variant="destructive"
        onclick={() => deleteTarget && deleteEntry(deleteTarget)}
        disabled={deleting}
      >
        {deleting ? "Deleting..." : "Delete"}
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>

<!-- View Configuration Dialog -->
<Dialog.Root bind:open={showViewConfig}>
  <Dialog.Content class="sm:max-w-md">
    <Dialog.Header>
      <Dialog.Title>View Settings</Dialog.Title>
      <Dialog.Description>
        Configure available views and the default view for this collection.
      </Dialog.Description>
    </Dialog.Header>

    <div class="space-y-4">
      <!-- Default view -->
      <div class="space-y-2">
        <span class="text-sm font-medium">Default view</span>
        <Select.Root type="single" value={viewConfig.defaultView} onValueChange={(v) => { if (v) viewConfig.defaultView = v as ViewMode; }}>
          <Select.Trigger>
            {VIEW_MODE_LABELS[viewConfig.defaultView]}
          </Select.Trigger>
          <Select.Content>
            {#each (["table", "list", "grid", "kanban", "calendar"] as ViewMode[]) as mode}
              <Select.Item value={mode} disabled={!viewConfig.enabledViews[mode]}>
                {VIEW_MODE_LABELS[mode]}
              </Select.Item>
            {/each}
          </Select.Content>
        </Select.Root>
      </div>

      <!-- Available views -->
      <div class="space-y-3">
        <span class="text-sm font-medium">Available views</span>
        {#each (["table", "list", "grid", "kanban", "calendar"] as ViewMode[]) as mode}
          <div class="flex items-center justify-between">
            <label for="vc-{mode}" class="text-sm">{VIEW_MODE_LABELS[mode]}</label>
            <Switch.Root
              id="vc-{mode}"
              checked={viewConfig.enabledViews[mode]}
              onCheckedChange={(checked) => {
                viewConfig.enabledViews[mode] = checked;
                // Ensure at least one view is enabled
                const anyEnabled = Object.values(viewConfig.enabledViews).some(Boolean);
                if (!anyEnabled) viewConfig.enabledViews[mode] = true;
                // If disabling the default view, pick a new default
                if (!viewConfig.enabledViews[viewConfig.defaultView]) {
                  const first = (["table", "list", "grid", "kanban", "calendar"] as ViewMode[]).find((v) => viewConfig.enabledViews[v]);
                  if (first) viewConfig.defaultView = first;
                }
              }}
              disabled={viewConfig.defaultView === mode}
            />
          </div>
        {/each}
        <p class="text-xs text-muted-foreground">
          The default view cannot be disabled.
        </p>
      </div>
    </div>

    <Dialog.Footer>
      <Button variant="outline" onclick={() => (showViewConfig = false)}>Cancel</Button>
      <Button onclick={saveViewConfig}>Save</Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>
