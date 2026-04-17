<script lang="ts">
  import { tick } from "svelte";
  import { app } from "$lib/stores/app.svelte";
  import { auth } from "$lib/stores/auth.svelte";
  import { authApi } from "$lib/api/auth";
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
    type EntryRelationDisplayItem,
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
  import {
    spacesApi,
    type Collection,
    type CollectionField,
    type CollectionCalendarViewSettings,
    type CollectionKanbanViewSettings,
    type CollectionLayoutViewSettings,
    type CollectionListViewSettings,
    type CollectionTableViewSettings,
    type SiteSettings,
    type UserCollectionViewPreference,
  } from "$lib/api/spaces";
  import { documentExtensionCompatibilitySummary } from "$lib/editor/document-compatibility";
  import {
    contributionMergeSummaryLabel,
    workflowAgingTone,
  } from "$lib/components/entries/entry-editor-governance-utils";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import * as Table from "$lib/components/ui/table";
  import * as Select from "$lib/components/ui/select";
  import * as DropdownMenu from "$lib/components/ui/dropdown-menu";
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
  import * as Sheet from "$lib/components/ui/sheet";
  import * as Tooltip from "$lib/components/ui/tooltip";
  import TooltipText from "$lib/components/tooltip-text.svelte";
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
    Pin,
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
  import * as Tabs from "$lib/components/ui/tabs";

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
  type MetaColumnKey =
    | "id"
    | "slug"
    | "status"
    | "created"
    | "scheduled"
    | "published"
    | "live"
    | "contribution"
    | "review"
    | "language"
    | "translations"
    | "activity"
    | "views"
    | "updated";
  type TableColumnKey = "title" | `field:${string}` | MetaColumnKey;
  type TableColumnKind = "title" | "field" | "meta";
  type TableDensity = "compact" | "default" | "comfortable";
  type LayoutSettingsTab = "general" | "table" | "list" | "grid" | "kanban" | "calendar";
  type DateFieldKey = "created" | "updated" | "scheduled" | "published" | `field:${string}`;
  type KanbanGroupKey = "status" | "review_state" | "contribution_state" | `field:${string}`;
  type TableColumnDefinition = {
    key: TableColumnKey;
    label: string;
    kind: TableColumnKind;
    description?: string;
    field?: CollectionField;
    available: boolean;
    defaultVisible: boolean;
    alwaysVisible?: boolean;
  };
  const ALL_VIEW_MODES: ViewMode[] = ["table", "list", "grid", "kanban", "calendar"];

  let collection = $state<Collection | null>(null);
  let extensionBlockTypes = $state<ExtensionBlockType[]>([]);
  let userViewPreference = $state<UserCollectionViewPreference | null>(null);
  let hasUserViewOverride = $state(false);
  let loadingViewPreference = $state(false);
  let savingGlobalTableDensity = $state(false);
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
  let showCreateTranslationDialog = $state(false);
  let pendingTranslationEntry = $state<Entry | null>(null);
  let pendingTranslationLocale = $state("");
  let creatingTranslation = $state(false);
  let showViewConfig = $state(false);
  let savingCollectionViewConfig = $state(false);
  let viewSettingsTab = $state("personal");
  let personalLayoutTab = $state<LayoutSettingsTab>("general");
  let collectionLayoutTab = $state<LayoutSettingsTab>("general");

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
  let canManageCollectionDefaults = $derived(Boolean(app.currentSpace?.capabilities?.manage_collections));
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
  let collectionHasAdditionalStatuses = $derived((collection?.settings?.additional_statuses?.length ?? 0) > 0);
  let formManagedCollection = $derived(Boolean(collection?.settings?.form?.managed));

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

  let metaColumnDefinitions = $derived<TableColumnDefinition[]>([
    {
      key: "id",
      label: "ID",
      kind: "meta",
      description: "The entry ID",
      available: true,
      defaultVisible: false,
    },
    {
      key: "slug",
      label: "Slug",
      kind: "meta",
      description: "The entry slug",
      available: true,
      defaultVisible: false,
    },
    {
      key: "status",
      label: "Status",
      kind: "meta",
      description: "The saved status for this entry",
      available: true,
      defaultVisible: true,
    },
    {
      key: "created",
      label: "Created",
      kind: "meta",
      description: "When this entry was created",
      available: true,
      defaultVisible: false,
    },
    {
      key: "scheduled",
      label: "Scheduled",
      kind: "meta",
      description: "When this entry is scheduled to go live",
      available: true,
      defaultVisible: false,
    },
    {
      key: "published",
      label: "Published",
      kind: "meta",
      description: "When this entry most recently went live",
      available: true,
      defaultVisible: false,
    },
    {
      key: "live",
      label: "Live",
      kind: "meta",
      description: "Whether this entry is live, scheduled, or still offline",
      available: canSendLive && !formManagedCollection,
      defaultVisible: false,
    },
    {
      key: "contribution",
      label: "Contribution",
      kind: "meta",
      description: "Contribution inbox state for community-submitted changes",
      available: contributionEnabled,
      defaultVisible: false,
    },
    {
      key: "review",
      label: "Review",
      kind: "meta",
      description: "Editorial review progress and blockers",
      available: canReviewEntries || canApproveEntries || reviewPolicyRequired,
      defaultVisible: false,
    },
    {
      key: "language",
      label: "Language",
      kind: "meta",
      description: "The locale for this entry",
      available: localizationActive,
      defaultVisible: false,
    },
    {
      key: "translations",
      label: "Translations",
      kind: "meta",
      description: "How many locales are live and whether any are missing",
      available: localizationActive,
      defaultVisible: false,
    },
    {
      key: "activity",
      label: "Activity",
      kind: "meta",
      description: "Who is editing now or whether shared drafts need attention",
      available: true,
      defaultVisible: false,
    },
    {
      key: "views",
      label: "Views",
      kind: "meta",
      description: "Estimated page views for this entry",
      available: true,
      defaultVisible: false,
    },
    {
      key: "updated",
      label: "Updated",
      kind: "meta",
      description: "When this entry was last updated",
      available: true,
      defaultVisible: true,
    },
  ]);
  let automaticPrimaryField = $derived(resolveAutomaticPrimaryField(schemaFields));
  let normalizedCollectionViewSettings = $derived(
    normalizeCollectionViewSettingsLocal(collection?.settings?.list_view, schemaFields, metaColumnDefinitions),
  );
  let normalizedUserViewPreference = $derived(
    normalizeUserViewPreferenceLocal(userViewPreference, schemaFields, metaColumnDefinitions),
  );
  let resolvedPrimaryField = $derived(
    resolveConfiguredPrimaryField(
      normalizedUserViewPreference.general.primary_field
        || normalizedCollectionViewSettings.general.primary_field,
      schemaFields,
    ) ?? automaticPrimaryField,
  );
  let automaticPrimaryFieldLabel = $derived(
    automaticPrimaryField
      ? (fieldDefinition(automaticPrimaryField)?.label || humanizeFieldName(automaticPrimaryField))
      : "Entry",
  );
  let titleColumnLabel = $derived(
    resolvedPrimaryField
      ? (fieldDefinition(resolvedPrimaryField)?.label || humanizeFieldName(resolvedPrimaryField))
      : "Entry",
  );
  let secondaryPreviewField = $derived(resolveSecondaryPreviewField(schemaFields, resolvedPrimaryField));
  let allTableColumnDefinitions = $derived(
    buildTableColumnDefinitions(resolvedPrimaryField, titleColumnLabel, schemaFields, metaColumnDefinitions),
  );
  let configurableViewFields = $derived(
    allTableColumnDefinitions.filter((definition) => definition.key !== "title"),
  );
  let collectionViewDraft = $state<CollectionListViewSettings>(defaultCollectionListViewSettings());
  let collectionDefaultTableColumnDefinitions = $derived(
    buildTableColumnDefinitions(
      resolveConfiguredPrimaryField(collectionViewDraft.general?.primary_field ?? "", schemaFields) ?? automaticPrimaryField,
      resolveConfiguredPrimaryField(collectionViewDraft.general?.primary_field ?? "", schemaFields)
        ? (fieldDefinition(resolveConfiguredPrimaryField(collectionViewDraft.general?.primary_field ?? "", schemaFields)!)?.label
          || humanizeFieldName(resolveConfiguredPrimaryField(collectionViewDraft.general?.primary_field ?? "", schemaFields)!))
        : automaticPrimaryFieldLabel,
      schemaFields,
      metaColumnDefinitions,
    ),
  );
  let enabledViewModes = $derived(resolveEnabledViewModes(normalizedCollectionViewSettings.general.enabled_views));
  let visibleTableColumnKeys = $derived(
    resolveVisibleTableColumnKeys(normalizedCollectionViewSettings, normalizedUserViewPreference, allTableColumnDefinitions),
  );
  let visibleTableColumns = $derived.by(() => {
    const definitionByKey = new Map(allTableColumnDefinitions.map((definition) => [definition.key, definition] as const));
    return visibleTableColumnKeys
      .map((key) => definitionByKey.get(key))
      .filter((definition): definition is TableColumnDefinition => Boolean(definition));
  });
  let renderedTableColumns = $derived.by(() => {
    const pinned = new Set(resolvedPinnedTableColumnKeys);
    const pinnedColumns = visibleTableColumns.filter((column) => pinned.has(column.key));
    const unpinnedColumns = visibleTableColumns.filter((column) => !pinned.has(column.key));
    return [...pinnedColumns, ...unpinnedColumns];
  });
  let globalTableDensity = $derived(
    normalizeTableDensity(auth.user?.preferences?.admin?.table_density) || "default",
  );
  let resolvedTableDensity = $derived(resolveTableDensity(normalizedUserViewPreference, globalTableDensity));
  let resolvedPinnedTableColumnKeys = $derived(
    resolvePinnedTableColumnKeys(
      normalizedCollectionViewSettings,
      normalizedUserViewPreference,
      allTableColumnDefinitions,
      visibleTableColumnKeys,
    ),
  );
  let resolvedTableColumnWidthMap = $derived(
    resolveTableColumnWidthMap(normalizedCollectionViewSettings, normalizedUserViewPreference, allTableColumnDefinitions),
  );
  let activeTableColumnWidthMap = $derived.by(() => ({
    ...resolvedTableColumnWidthMap,
    ...tableColumnWidthDrafts,
  }));
  let personalTableSettingsColumns = $derived(
    orderedTableSettingsColumns(allTableColumnDefinitions, visibleTableColumnKeys),
  );
  let collectionTableSettingsColumns = $derived(
    orderedTableSettingsColumns(
      collectionDefaultTableColumnDefinitions,
      normalizeVisibleTableColumnKeys(
        (collectionViewDraft.table?.visible_columns ?? defaultVisibleTableColumnKeys(collectionDefaultTableColumnDefinitions)) as TableColumnKey[],
        collectionDefaultTableColumnDefinitions,
      ),
    ),
  );
  let resolvedListSecondaryField = $derived(
    resolveSecondaryFieldForView("list", normalizedCollectionViewSettings, normalizedUserViewPreference, schemaFields, resolvedPrimaryField),
  );
  let resolvedListVisibleFields = $derived(
    resolveViewVisibleFields("list", normalizedCollectionViewSettings, normalizedUserViewPreference, allTableColumnDefinitions),
  );
  let resolvedGridSecondaryField = $derived(
    resolveSecondaryFieldForView("grid", normalizedCollectionViewSettings, normalizedUserViewPreference, schemaFields, resolvedPrimaryField),
  );
  let resolvedGridVisibleFields = $derived(
    resolveViewVisibleFields("grid", normalizedCollectionViewSettings, normalizedUserViewPreference, allTableColumnDefinitions),
  );
  let resolvedKanbanSecondaryField = $derived(
    resolveSecondaryFieldForView("kanban", normalizedCollectionViewSettings, normalizedUserViewPreference, schemaFields, resolvedPrimaryField),
  );
  let resolvedKanbanVisibleFields = $derived(
    resolveViewVisibleFields("kanban", normalizedCollectionViewSettings, normalizedUserViewPreference, allTableColumnDefinitions),
  );
  let resolvedKanbanGroupField = $derived(
    resolveKanbanGroupField(normalizedCollectionViewSettings, normalizedUserViewPreference, schemaFields),
  );
  let resolvedKanbanDateField = $derived(
    resolveCalendarOrKanbanDateField("kanban", normalizedCollectionViewSettings, normalizedUserViewPreference, schemaFields),
  );
  let resolvedCalendarDateField = $derived(
    resolveCalendarOrKanbanDateField("calendar", normalizedCollectionViewSettings, normalizedUserViewPreference, schemaFields),
  );
  let entryTableScroller = $state<HTMLDivElement | null>(null);
  let entryTableElement = $state<HTMLTableElement | null>(null);
  let entryTableMeasureHeaderRow = $state<HTMLTableRowElement | null>(null);
  let entryTableColumnWidths = $state<number[]>([]);
  let tableColumnWidthDrafts = $state<Record<string, number>>({});
  let activeTableResize = $state<{ columnKey: TableColumnKey; startX: number; startWidth: number } | null>(null);
  let draggingTableSettingsColumn = $state<{ mode: "personal" | "collection"; columnKey: TableColumnKey } | null>(null);
  let tableSettingsOrderPreview = $state<{ personal: TableColumnKey[] | null; collection: TableColumnKey[] | null }>({
    personal: null,
    collection: null,
  });
  let entryTableScrollLeft = $state(0);
  let entryTableActionsColumnIndex = $derived(renderedTableColumns.length + 1);

  $effect(() => {
    if (viewMode !== "table") return;
    renderedTableColumns.length;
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

  $effect(() => {
    if (!activeTableResize) return;

    const handlePointerMove = (event: MouseEvent) => {
      if (!activeTableResize) return;
      const nextWidth = Math.min(720, Math.max(96, Math.round(activeTableResize.startWidth + (event.clientX - activeTableResize.startX))));
      tableColumnWidthDrafts = {
        ...tableColumnWidthDrafts,
        [activeTableResize.columnKey]: nextWidth,
      };
    };

    const handlePointerUp = () => {
      if (!activeTableResize) return;
      const { columnKey } = activeTableResize;
      const nextWidth = tableColumnWidthDrafts[columnKey];
      activeTableResize = null;
      if (!nextWidth) return;
      void updateUserViewPreference((draft) => {
        draft.table = {
          ...(draft.table ?? {}),
          column_widths: {
            ...(draft.table?.column_widths ?? {}),
            [columnKey]: nextWidth,
          },
        };
      });
    };

    window.addEventListener("mousemove", handlePointerMove);
    window.addEventListener("mouseup", handlePointerUp);
    return () => {
      window.removeEventListener("mousemove", handlePointerMove);
      window.removeEventListener("mouseup", handlePointerUp);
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

  const VIEW_MODE_LABELS: Record<ViewMode, string> = {
    table: "Table",
    list: "List",
    grid: "Grid",
    kanban: "Kanban",
    calendar: "Calendar",
  };

  function humanizeFieldName(fieldName: string): string {
    return fieldName
      .replace(/[_-]+/g, " ")
      .replace(/\s+/g, " ")
      .trim()
      .replace(/\b\w/g, (match) => match.toUpperCase());
  }

  function resolveConfiguredPrimaryField(
    configured: string,
    fields: CollectionField[],
  ): string | null {
    if (!configured.trim()) return null;
    return fields.find((field) => field.name === configured)?.name ?? null;
  }

  function resolveAutomaticPrimaryField(fields: CollectionField[]): string {
    if (fields.length === 0) return "";

    const priorityNames = ["title", "name", "headline", "subject", "label"];
    for (const candidate of priorityNames) {
      const match = fields.find((field) => field.name === candidate);
      if (match) return match.name;
    }

    const priorityTypes = new Set(["text", "textarea", "slug", "select", "email", "url", "date"]);
    const preferred = fields.find((field) => priorityTypes.has(field.type));
    if (preferred) return preferred.name;

    const fallback = fields.find((field) =>
      field.type !== "document" &&
      field.type !== "blocks" &&
      field.type !== "relation" &&
      field.type !== "image" &&
      field.type !== "file"
    );
    return fallback?.name ?? fields[0]?.name ?? "";
  }

  function resolveSecondaryPreviewField(fields: CollectionField[], currentPrimaryField: string): string {
    const candidates = fields.filter((field) => field.name !== currentPrimaryField);
    if (candidates.length === 0) return "";

    const priorityNames = ["summary", "subtitle", "excerpt", "description", "category"];
    for (const candidate of priorityNames) {
      const match = candidates.find((field) => field.name === candidate);
      if (match) return match.name;
    }

    const priorityTypes = new Set(["text", "textarea", "slug", "select", "date"]);
    const preferred = candidates.find((field) => priorityTypes.has(field.type));
    return preferred?.name ?? candidates[0]?.name ?? "";
  }

  function buildTableColumnDefinitions(
    currentPrimaryField: string,
    primaryLabel: string,
    fields: CollectionField[],
    metaDefinitions: TableColumnDefinition[],
  ): TableColumnDefinition[] {
    const primaryColumn: TableColumnDefinition = {
      key: "title",
      label: primaryLabel || "Entry",
      kind: "title",
      description: "Primary field shown for each entry",
      available: true,
      defaultVisible: true,
      alwaysVisible: true,
    };

    const fieldColumns: TableColumnDefinition[] = fields
      .filter((field) => field.name !== currentPrimaryField)
      .map((field) => ({
        key: `field:${field.name}`,
        label: field.label || humanizeFieldName(field.name),
        kind: "field",
        description: `Field from this collection`,
        field,
        available: true,
        defaultVisible: false,
      }));

    return [
      primaryColumn,
      ...fieldColumns,
      ...metaDefinitions.filter((definition) => definition.available),
    ];
  }

  function defaultCollectionListViewSettings(): CollectionListViewSettings {
    return {
      general: {
        primary_field: "",
        default_view: "table",
        enabled_views: [...ALL_VIEW_MODES],
      },
      table: {
        visible_columns: [],
        pinned_columns: [],
        column_widths: {},
        density: "default",
      },
      list: {
        secondary_field: "",
        visible_fields: ["status", "updated"],
      },
      grid: {
        secondary_field: "",
        visible_fields: ["status", "updated"],
      },
      kanban: {
        secondary_field: "",
        visible_fields: ["status", "activity"],
        group_by: "status",
        date_field: "updated",
      },
      calendar: {
        date_field: "created",
      },
    };
  }

  function defaultUserViewPreference(): UserCollectionViewPreference {
    return {
      general: {
        primary_field: "",
        preferred_view: "",
      },
      table: {},
      list: {},
      grid: {},
      kanban: {},
      calendar: {},
    };
  }

  function cloneViewPreference<T>(value: T): T {
    return JSON.parse(JSON.stringify(value)) as T;
  }

  function viewPreferenceInput(value: UserCollectionViewPreference): UserCollectionViewPreference {
    return {
      general: value.general ? { ...value.general } : undefined,
      table: value.table
        ? {
            ...value.table,
            visible_columns: value.table.visible_columns ? [...value.table.visible_columns] : undefined,
            pinned_columns: value.table.pinned_columns ? [...value.table.pinned_columns] : undefined,
            column_widths: value.table.column_widths ? { ...value.table.column_widths } : undefined,
          }
        : undefined,
      list: value.list ? { ...value.list, visible_fields: value.list.visible_fields ? [...value.list.visible_fields] : undefined } : undefined,
      grid: value.grid ? { ...value.grid, visible_fields: value.grid.visible_fields ? [...value.grid.visible_fields] : undefined } : undefined,
      kanban: value.kanban
        ? { ...value.kanban, visible_fields: value.kanban.visible_fields ? [...value.kanban.visible_fields] : undefined }
        : undefined,
      calendar: value.calendar ? { ...value.calendar } : undefined,
      visible_columns: value.visible_columns ? [...value.visible_columns] : undefined,
      preferred_view: value.preferred_view,
    };
  }

  function resolveEnabledViewModes(modes: ViewMode[]): ViewMode[] {
    const unique = Array.from(new Set(modes.filter((mode) => ALL_VIEW_MODES.includes(mode))));
    return unique.length > 0 ? unique : ["table"];
  }

  function defaultVisibleTableColumnKeys(definitions: TableColumnDefinition[]): TableColumnKey[] {
    return definitions
      .filter((definition) => definition.alwaysVisible || definition.defaultVisible)
      .map((definition) => definition.key);
  }

  function normalizeVisibleTableColumnKeys(
    keys: TableColumnKey[],
    definitions: TableColumnDefinition[],
  ): TableColumnKey[] {
    const allowed = new Set(definitions.map((definition) => definition.key));
    const seen = new Set<TableColumnKey>();
    const normalized: TableColumnKey[] = [];
    const alwaysVisible = definitions.filter((definition) => definition.alwaysVisible).map((definition) => definition.key);
    for (const key of alwaysVisible) {
      if (!seen.has(key)) {
        seen.add(key);
        normalized.push(key);
      }
    }
    for (const key of keys) {
      if (!allowed.has(key) || seen.has(key)) continue;
      seen.add(key);
      normalized.push(key);
    }
    if (!normalized.includes("title")) {
      normalized.unshift("title");
    }
    return normalized;
  }

  function normalizeViewFieldKeys(
    keys: TableColumnKey[],
    definitions: TableColumnDefinition[],
  ): TableColumnKey[] {
    const allowed = new Set(definitions.map((definition) => definition.key));
    const seen = new Set<TableColumnKey>();
    return keys.filter((key) => {
      if (key === "title" || !allowed.has(key) || seen.has(key)) return false;
      seen.add(key);
      return true;
    });
  }

  function normalizeTableDensity(value: string | undefined | null): TableDensity | "" {
    if (value === "compact" || value === "default" || value === "comfortable") {
      return value;
    }
    return "";
  }

  function normalizePinnedTableColumnKeys(
    keys: TableColumnKey[],
    definitions: TableColumnDefinition[],
  ): TableColumnKey[] {
    const allowed = new Set(definitions.map((definition) => definition.key));
    const seen = new Set<TableColumnKey>();
    return keys.filter((key) => {
      if (!allowed.has(key) || seen.has(key)) return false;
      seen.add(key);
      return true;
    });
  }

  function normalizeTableColumnWidthMap(
    widths: Record<string, number> | undefined,
    definitions: TableColumnDefinition[],
  ): Record<string, number> | undefined {
    if (!widths) return undefined;
    const allowed = new Set(definitions.map((definition) => definition.key));
    const normalized: Record<string, number> = {};
    for (const [rawKey, rawWidth] of Object.entries(widths)) {
      const key = rawKey as TableColumnKey;
      if (!allowed.has(key)) continue;
      const width = Math.round(Number(rawWidth));
      if (!Number.isFinite(width)) continue;
      normalized[key] = Math.min(720, Math.max(96, width));
    }
    return normalized;
  }

  function orderedTableSettingsColumns(
    definitions: TableColumnDefinition[],
    visibleKeys: TableColumnKey[],
  ): TableColumnDefinition[] {
    const visibleSet = new Set(visibleKeys);
    const definitionByKey = new Map(definitions.map((definition) => [definition.key, definition] as const));
    const visible = visibleKeys
      .map((key) => definitionByKey.get(key))
      .filter((definition): definition is TableColumnDefinition => Boolean(definition));
    const hidden = definitions.filter((definition) => !visibleSet.has(definition.key));
    return [...visible, ...hidden];
  }

  function tableSettingsColumnsForMode(mode: "personal" | "collection"): TableColumnDefinition[] {
    const definitions = mode === "personal" ? allTableColumnDefinitions : collectionDefaultTableColumnDefinitions;
    const previewKeys = mode === "personal" ? tableSettingsOrderPreview.personal : tableSettingsOrderPreview.collection;
    if (previewKeys?.length) {
      const definitionByKey = new Map(definitions.map((definition) => [definition.key, definition] as const));
      return previewKeys
        .map((key) => definitionByKey.get(key))
        .filter((definition): definition is TableColumnDefinition => Boolean(definition));
    }
    return mode === "personal" ? personalTableSettingsColumns : collectionTableSettingsColumns;
  }

  function defaultVisibleViewFieldKeys(view: "list" | "grid" | "kanban"): TableColumnKey[] {
    const defaults = defaultCollectionListViewSettings();
    if (view === "list") return (defaults.list?.visible_fields ?? []) as TableColumnKey[];
    if (view === "grid") return (defaults.grid?.visible_fields ?? []) as TableColumnKey[];
    return (defaults.kanban?.visible_fields ?? []) as TableColumnKey[];
  }

  function hasConfiguredFieldSelection(value: string[] | undefined | null): value is string[] {
    return Array.isArray(value);
  }

  function normalizeSecondaryField(fieldName: string, fields: CollectionField[]): string {
    return resolveConfiguredPrimaryField(fieldName, fields) ?? "";
  }

  function normalizeDateFieldKey(fieldKey: string, fields: CollectionField[]): DateFieldKey | "" {
    const value = fieldKey.trim();
    if (!value) return "";
    if (value === "created" || value === "updated" || value === "scheduled" || value === "published") {
      return value;
    }
    if (value.startsWith("field:")) {
      const name = normalizeSecondaryField(value.slice(6), fields);
      const field = fields.find((item) => item.name === name);
      if (field?.type === "date") {
        return `field:${name}`;
      }
    }
    return "";
  }

  function normalizeKanbanGroupField(fieldKey: string, fields: CollectionField[]): KanbanGroupKey {
    const value = fieldKey.trim();
    if (value === "review_state" || value === "contribution_state") return value;
    if (value.startsWith("field:")) {
      const name = normalizeSecondaryField(value.slice(6), fields);
      const field = fields.find((item) => item.name === name);
      if (field?.type === "select") {
        return `field:${name}`;
      }
    }
    return "status";
  }

  function availableDateFieldKeys(fields: CollectionField[]): DateFieldKey[] {
    return [
      "created",
      "updated",
      "scheduled",
      "published",
      ...fields
        .filter((field) => field.type === "date")
        .map((field) => `field:${field.name}` as DateFieldKey),
    ];
  }

  function dateFieldFallback(fields: CollectionField[]): DateFieldKey {
    return availableDateFieldKeys(fields)[0] ?? "created";
  }

  function normalizeCollectionViewSettingsLocal(
    input: CollectionListViewSettings | null | undefined,
    fields: CollectionField[],
    metaDefinitions: TableColumnDefinition[],
  ): CollectionListViewSettings {
    const defaults = defaultCollectionListViewSettings();
    const settings = cloneViewPreference(input ?? defaults);
    const general = {
      ...defaults.general,
      ...settings.general,
      primary_field: settings.general?.primary_field ?? settings.primary_field ?? "",
      default_view: settings.general?.default_view ?? settings.default_view ?? defaults.general?.default_view,
      enabled_views: settings.general?.enabled_views?.length
        ? settings.general.enabled_views
        : (settings.enabled_views ?? defaults.general?.enabled_views),
    };
    const normalizedPrimaryField = normalizeSecondaryField(general.primary_field ?? "", fields);
    const primaryForDefinitions = normalizedPrimaryField || resolveAutomaticPrimaryField(fields);
    const primaryLabel = primaryForDefinitions
      ? (fields.find((field) => field.name === primaryForDefinitions)?.label || humanizeFieldName(primaryForDefinitions))
      : "Entry";
    const definitions = buildTableColumnDefinitions(primaryForDefinitions, primaryLabel, fields, metaDefinitions);
    const normalizedEnabledViews = resolveEnabledViewModes((general.enabled_views ?? []) as ViewMode[]);
    const normalizedDefaultView = normalizedEnabledViews.includes((general.default_view as ViewMode) ?? "table")
      ? (general.default_view as ViewMode)
      : (normalizedEnabledViews[0] ?? "table");

    const normalizedTableColumns = Array.isArray(settings.table?.visible_columns)
      ? normalizeVisibleTableColumnKeys(settings.table.visible_columns as TableColumnKey[], definitions)
      : Array.isArray(settings.visible_columns)
        ? normalizeVisibleTableColumnKeys(settings.visible_columns as TableColumnKey[], definitions)
        : defaultVisibleTableColumnKeys(definitions);
    const normalizedPinnedColumns = Array.isArray(settings.table?.pinned_columns)
      ? normalizePinnedTableColumnKeys(settings.table.pinned_columns as TableColumnKey[], definitions)
      : (defaults.table?.pinned_columns ?? []) as TableColumnKey[];
    const normalizedColumnWidths = normalizeTableColumnWidthMap(settings.table?.column_widths, definitions)
      ?? defaults.table?.column_widths
      ?? {};
    const normalizedDensity = normalizeTableDensity(settings.table?.density)
      || defaults.table?.density
      || "default";
    const normalizedListVisibleFields = hasConfiguredFieldSelection(settings.list?.visible_fields)
      ? normalizeViewFieldKeys(settings.list.visible_fields as TableColumnKey[], definitions)
      : normalizeViewFieldKeys(defaults.list?.visible_fields as TableColumnKey[], definitions);
    const normalizedGridVisibleFields = hasConfiguredFieldSelection(settings.grid?.visible_fields)
      ? normalizeViewFieldKeys(settings.grid.visible_fields as TableColumnKey[], definitions)
      : normalizeViewFieldKeys(defaults.grid?.visible_fields as TableColumnKey[], definitions);
    const normalizedKanbanVisibleFields = hasConfiguredFieldSelection(settings.kanban?.visible_fields)
      ? normalizeViewFieldKeys(settings.kanban.visible_fields as TableColumnKey[], definitions)
      : normalizeViewFieldKeys(defaults.kanban?.visible_fields as TableColumnKey[], definitions);

    return {
      general: {
        primary_field: normalizedPrimaryField,
        default_view: normalizedDefaultView,
        enabled_views: normalizedEnabledViews,
      },
      table: {
        visible_columns: normalizedTableColumns as string[],
        pinned_columns: normalizedPinnedColumns as string[],
        column_widths: normalizedColumnWidths,
        density: normalizedDensity,
      },
      list: {
        secondary_field: normalizeSecondaryField(settings.list?.secondary_field ?? "", fields),
        visible_fields: normalizedListVisibleFields as string[],
      },
      grid: {
        secondary_field: normalizeSecondaryField(settings.grid?.secondary_field ?? "", fields),
        visible_fields: normalizedGridVisibleFields as string[],
      },
      kanban: {
        secondary_field: normalizeSecondaryField(settings.kanban?.secondary_field ?? "", fields),
        visible_fields: normalizedKanbanVisibleFields as string[],
        group_by: normalizeKanbanGroupField(settings.kanban?.group_by ?? defaults.kanban?.group_by ?? "status", fields),
        date_field: normalizeDateFieldKey(settings.kanban?.date_field ?? "", fields)
          || (defaults.kanban?.date_field as DateFieldKey),
      },
      calendar: {
        date_field: normalizeDateFieldKey(settings.calendar?.date_field ?? "", fields) || dateFieldFallback(fields),
      },
    }
  }

  function normalizeUserViewPreferenceLocal(
    input: UserCollectionViewPreference | null | undefined,
    fields: CollectionField[],
    metaDefinitions: TableColumnDefinition[],
  ): UserCollectionViewPreference {
    const defaults = defaultUserViewPreference();
    const settings = cloneViewPreference(input ?? defaults);
    const general = {
      ...defaults.general,
      ...settings.general,
      primary_field: settings.general?.primary_field ?? "",
      preferred_view: settings.general?.preferred_view ?? settings.preferred_view ?? "",
    };
    const normalizedPrimaryField = normalizeSecondaryField(general.primary_field ?? "", fields);
    const primaryForDefinitions = normalizedPrimaryField || resolveAutomaticPrimaryField(fields);
    const primaryLabel = primaryForDefinitions
      ? (fields.find((field) => field.name === primaryForDefinitions)?.label || humanizeFieldName(primaryForDefinitions))
      : "Entry";
    const definitions = buildTableColumnDefinitions(primaryForDefinitions, primaryLabel, fields, metaDefinitions);
    const preferredView = ALL_VIEW_MODES.includes(general.preferred_view as ViewMode)
      ? general.preferred_view as ViewMode
      : "";

    const normalizedTableColumns = Array.isArray(settings.table?.visible_columns)
      ? normalizeVisibleTableColumnKeys(settings.table.visible_columns as TableColumnKey[], definitions)
      : Array.isArray(settings.visible_columns)
        ? normalizeVisibleTableColumnKeys(settings.visible_columns as TableColumnKey[], definitions)
        : undefined;
    const normalizedPinnedColumns = Array.isArray(settings.table?.pinned_columns)
      ? normalizePinnedTableColumnKeys(settings.table.pinned_columns as TableColumnKey[], definitions)
      : undefined;
    const normalizedColumnWidths = normalizeTableColumnWidthMap(settings.table?.column_widths, definitions);
    const normalizedDensity = normalizeTableDensity(settings.table?.density);
    const normalizedListVisibleFields = hasConfiguredFieldSelection(settings.list?.visible_fields)
      ? normalizeViewFieldKeys(settings.list.visible_fields as TableColumnKey[], definitions)
      : undefined;
    const normalizedGridVisibleFields = hasConfiguredFieldSelection(settings.grid?.visible_fields)
      ? normalizeViewFieldKeys(settings.grid.visible_fields as TableColumnKey[], definitions)
      : undefined;
    const normalizedKanbanVisibleFields = hasConfiguredFieldSelection(settings.kanban?.visible_fields)
      ? normalizeViewFieldKeys(settings.kanban.visible_fields as TableColumnKey[], definitions)
      : undefined;

    return {
      ...settings,
      general: {
        primary_field: normalizedPrimaryField,
        preferred_view: preferredView,
      },
      table: {
        ...(normalizedTableColumns !== undefined
          ? { visible_columns: normalizedTableColumns as string[] }
          : {}),
        ...(normalizedPinnedColumns !== undefined
          ? { pinned_columns: normalizedPinnedColumns as string[] }
          : {}),
        ...(normalizedColumnWidths !== undefined
          ? { column_widths: normalizedColumnWidths }
          : {}),
        ...(normalizedDensity
          ? { density: normalizedDensity }
          : {}),
      },
      list: {
        secondary_field: normalizeSecondaryField(settings.list?.secondary_field ?? "", fields),
        ...(normalizedListVisibleFields !== undefined
          ? { visible_fields: normalizedListVisibleFields as string[] }
          : {}),
      },
      grid: {
        secondary_field: normalizeSecondaryField(settings.grid?.secondary_field ?? "", fields),
        ...(normalizedGridVisibleFields !== undefined
          ? { visible_fields: normalizedGridVisibleFields as string[] }
          : {}),
      },
      kanban: {
        secondary_field: normalizeSecondaryField(settings.kanban?.secondary_field ?? "", fields),
        ...(normalizedKanbanVisibleFields !== undefined
          ? { visible_fields: normalizedKanbanVisibleFields as string[] }
          : {}),
        group_by: settings.kanban?.group_by ? normalizeKanbanGroupField(settings.kanban.group_by, fields) : "",
        date_field: normalizeDateFieldKey(settings.kanban?.date_field ?? "", fields),
      },
      calendar: {
        date_field: normalizeDateFieldKey(settings.calendar?.date_field ?? "", fields),
      },
      ...(normalizedTableColumns !== undefined
        ? { visible_columns: normalizedTableColumns as string[] }
        : {}),
      preferred_view: preferredView,
    };
  }

  function resolveVisibleTableColumnKeys(
    collectionSettings: CollectionListViewSettings,
    userSettings: UserCollectionViewPreference,
    definitions: TableColumnDefinition[],
  ): TableColumnKey[] {
    const userColumns = (userSettings.table?.visible_columns ?? []) as TableColumnKey[];
    if (userColumns.length > 0) {
      return normalizeVisibleTableColumnKeys(userColumns, definitions);
    }
    const collectionColumns = (collectionSettings.table?.visible_columns ?? []) as TableColumnKey[];
    if (collectionColumns.length > 0) {
      return normalizeVisibleTableColumnKeys(collectionColumns, definitions);
    }
    return defaultVisibleTableColumnKeys(definitions);
  }

  function resolvePinnedTableColumnKeys(
    collectionSettings: CollectionListViewSettings,
    userSettings: UserCollectionViewPreference,
    definitions: TableColumnDefinition[],
    visibleKeys: TableColumnKey[],
  ): TableColumnKey[] {
    const visibleSet = new Set(visibleKeys);
    const userPinned = userSettings.table?.pinned_columns;
    if (Array.isArray(userPinned)) {
      return normalizePinnedTableColumnKeys(userPinned as TableColumnKey[], definitions).filter((key) => visibleSet.has(key));
    }
    const collectionPinned = collectionSettings.table?.pinned_columns;
    if (Array.isArray(collectionPinned)) {
      return normalizePinnedTableColumnKeys(collectionPinned as TableColumnKey[], definitions).filter((key) => visibleSet.has(key));
    }
    return [];
  }

  function resolveTableColumnWidthMap(
    collectionSettings: CollectionListViewSettings,
    userSettings: UserCollectionViewPreference,
    definitions: TableColumnDefinition[],
  ): Record<string, number> {
    return {
      ...(normalizeTableColumnWidthMap(collectionSettings.table?.column_widths, definitions) ?? {}),
      ...(normalizeTableColumnWidthMap(userSettings.table?.column_widths, definitions) ?? {}),
    };
  }

  function resolveTableDensity(
    userSettings: UserCollectionViewPreference,
    globalDensity: TableDensity,
  ): TableDensity {
    return normalizeTableDensity(userSettings.table?.density)
      || globalDensity
      || "default";
  }

  function resolveSecondaryFieldForView(
    view: "list" | "grid" | "kanban",
    collectionSettings: CollectionListViewSettings,
    userSettings: UserCollectionViewPreference,
    fields: CollectionField[],
    currentPrimaryField: string,
  ): string {
    const userField =
      view === "list" ? userSettings.list?.secondary_field
      : view === "grid" ? userSettings.grid?.secondary_field
      : userSettings.kanban?.secondary_field;
    const collectionField =
      view === "list" ? collectionSettings.list?.secondary_field
      : view === "grid" ? collectionSettings.grid?.secondary_field
      : collectionSettings.kanban?.secondary_field;
    return normalizeSecondaryField(userField ?? "", fields)
      || normalizeSecondaryField(collectionField ?? "", fields)
      || resolveSecondaryPreviewField(fields, currentPrimaryField);
  }

  function resolveViewVisibleFields(
    view: "list" | "grid" | "kanban",
    collectionSettings: CollectionListViewSettings,
    userSettings: UserCollectionViewPreference,
    definitions: TableColumnDefinition[],
  ): TableColumnKey[] {
    const userFields =
      view === "list" ? userSettings.list?.visible_fields
      : view === "grid" ? userSettings.grid?.visible_fields
      : userSettings.kanban?.visible_fields;
    if (hasConfiguredFieldSelection(userFields)) {
      return normalizeViewFieldKeys(userFields as TableColumnKey[], definitions);
    }
    const collectionFields =
      view === "list" ? collectionSettings.list?.visible_fields
      : view === "grid" ? collectionSettings.grid?.visible_fields
      : collectionSettings.kanban?.visible_fields;
    if (hasConfiguredFieldSelection(collectionFields)) {
      return normalizeViewFieldKeys(collectionFields as TableColumnKey[], definitions);
    }
    return normalizeViewFieldKeys(defaultVisibleViewFieldKeys(view), definitions);
  }

  function availableLayoutTabs(mode: "personal" | "collection"): LayoutSettingsTab[] {
    const viewTabs = mode === "personal"
      ? enabledViewModes
      : resolveEnabledViewModes((collectionViewDraft.general?.enabled_views ?? [...ALL_VIEW_MODES]) as ViewMode[]);
    return ["general", ...viewTabs] as LayoutSettingsTab[];
  }

  function layoutSettingsTabLabel(tab: LayoutSettingsTab): string {
    return tab === "general" ? "General" : VIEW_MODE_LABELS[tab];
  }

  function resolveKanbanGroupField(
    collectionSettings: CollectionListViewSettings,
    userSettings: UserCollectionViewPreference,
    fields: CollectionField[],
  ): KanbanGroupKey {
    return normalizeKanbanGroupField(
      userSettings.kanban?.group_by
        || collectionSettings.kanban?.group_by
        || "status",
      fields,
    );
  }

  function resolveCalendarOrKanbanDateField(
    view: "kanban" | "calendar",
    collectionSettings: CollectionListViewSettings,
    userSettings: UserCollectionViewPreference,
    fields: CollectionField[],
  ): DateFieldKey {
    const userField = view === "kanban" ? userSettings.kanban?.date_field : userSettings.calendar?.date_field;
    const collectionField = view === "kanban" ? collectionSettings.kanban?.date_field : collectionSettings.calendar?.date_field;
    return normalizeDateFieldKey(userField ?? "", fields)
      || normalizeDateFieldKey(collectionField ?? "", fields)
      || dateFieldFallback(fields);
  }

  async function persistUserViewPreference(nextPreference: UserCollectionViewPreference) {
    if (!app.currentSpace || !collection) return;
    const normalized = normalizeUserViewPreferenceLocal(nextPreference, schemaFields, metaColumnDefinitions);
    try {
      const res = await spacesApi.updateCollectionViewPreference(
        app.currentSpace.slug,
        collection.name,
        viewPreferenceInput(normalized),
      );
      userViewPreference = res.preference ?? null;
      hasUserViewOverride = true;
      if (!activeTableResize) {
        tableColumnWidthDrafts = {};
      }
      return res.preference ?? normalized;
    } catch (err) {
      if (!activeTableResize) {
        tableColumnWidthDrafts = {};
      }
      toast.error(err instanceof Error ? err.message : "Failed to save your view preferences");
      throw err;
    }
  }

  async function updateUserViewPreference(mutator: (draft: UserCollectionViewPreference) => void) {
    const previousPreference = userViewPreference ? cloneViewPreference(userViewPreference) : null;
    const previousHasOverride = hasUserViewOverride;
    const draft = cloneViewPreference(normalizedUserViewPreference);
    mutator(draft);
    const normalized = normalizeUserViewPreferenceLocal(draft, schemaFields, metaColumnDefinitions);
    userViewPreference = normalized;
    hasUserViewOverride = true;
    try {
      await persistUserViewPreference(normalized);
    } catch {
      userViewPreference = previousPreference;
      hasUserViewOverride = previousHasOverride;
    }
  }

  async function loadUserViewPreference() {
    if (!app.currentSpace || !collection) return;
    loadingViewPreference = true;
    try {
      const res = await spacesApi.getCollectionViewPreference(app.currentSpace.slug, collection.name);
      userViewPreference = res.preference ?? null;
      hasUserViewOverride = Boolean(res.preference?.updated_at);
      const preferredView = (res.preference?.general?.preferred_view ?? res.preference?.preferred_view ?? "") as ViewMode | "";
      viewMode = preferredView && enabledViewModes.includes(preferredView)
        ? preferredView
        : ((normalizedCollectionViewSettings.general.default_view as ViewMode) ?? "table");
    } catch {
      userViewPreference = null;
      hasUserViewOverride = false;
      viewMode = (normalizedCollectionViewSettings.general.default_view as ViewMode) ?? "table";
    } finally {
      loadingViewPreference = false;
    }
  }

  function initializeCollectionViewDrafts(nextCollection: Collection) {
    collectionViewDraft = normalizeCollectionViewSettingsLocal(
      nextCollection.settings?.list_view,
      nextCollection.schema?.fields ?? [],
      metaColumnDefinitions,
    );
  }

  async function resetUserViewPreference() {
    if (!app.currentSpace || !collection) return;
    try {
      await spacesApi.clearCollectionViewPreference(app.currentSpace.slug, collection.name);
      userViewPreference = null;
      hasUserViewOverride = false;
      tableColumnWidthDrafts = {};
      viewMode = (normalizedCollectionViewSettings.general.default_view as ViewMode) ?? "table";
      toast.success("Your view was reset");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to reset your view");
    }
  }

  function closeViewConfig() {
    if (collection) {
      initializeCollectionViewDrafts(collection);
    }
    viewSettingsTab = "personal";
    personalLayoutTab = "general";
    collectionLayoutTab = "general";
    tableColumnWidthDrafts = {};
    showViewConfig = false;
  }

  function updateCollectionDraft(mutator: (draft: CollectionListViewSettings) => void) {
    const draft = cloneViewPreference(collectionViewDraft);
    mutator(draft);
    collectionViewDraft = normalizeCollectionViewSettingsLocal(draft, schemaFields, metaColumnDefinitions);
  }

  function currentTableOrderForMode(mode: "personal" | "collection"): TableColumnKey[] {
    if (mode === "personal") {
      return visibleTableColumnKeys;
    }
    return normalizeVisibleTableColumnKeys(
      (collectionViewDraft.table?.visible_columns ?? defaultVisibleTableColumnKeys(collectionDefaultTableColumnDefinitions)) as TableColumnKey[],
      collectionDefaultTableColumnDefinitions,
    );
  }

  function currentPinnedColumnsForMode(mode: "personal" | "collection"): TableColumnKey[] {
    if (mode === "personal") {
      return resolvedPinnedTableColumnKeys;
    }
    return normalizePinnedTableColumnKeys(
      (collectionViewDraft.table?.pinned_columns ?? []) as TableColumnKey[],
      collectionDefaultTableColumnDefinitions,
    );
  }

  function currentTableDensityForMode(mode: "personal" | "collection"): TableDensity {
    if (mode === "personal") {
      return resolvedTableDensity;
    }
    return normalizeTableDensity(collectionViewDraft.table?.density) || "default";
  }

  function currentPersonalTableDensityOverride(): TableDensity | "" {
    return normalizeTableDensity(normalizedUserViewPreference.table?.density);
  }

  async function setGlobalTableDensity(density: TableDensity) {
    if (!auth.user || savingGlobalTableDensity) return;
    const previousUser = { ...auth.user, preferences: auth.user.preferences ? { ...auth.user.preferences, admin: { ...(auth.user.preferences.admin ?? {}) } } : undefined };
    auth.setUser({
      ...auth.user,
      preferences: {
        ...(auth.user.preferences ?? {}),
        admin: {
          ...(auth.user.preferences?.admin ?? {}),
          table_density: density,
        },
      },
    });
    savingGlobalTableDensity = true;
    try {
      const { user } = await authApi.updateProfile({
        preferences: {
          admin: {
            table_density: density,
          },
        },
      });
      auth.setUser(user);
    } catch (err) {
      auth.setUser(previousUser);
      toast.error(err instanceof Error ? err.message : "Failed to save admin table density");
    } finally {
      savingGlobalTableDensity = false;
    }
  }

  function setPersonalTableDensityOverride(density: TableDensity | "") {
    void updateUserViewPreference((draft) => {
      const nextTable = { ...(draft.table ?? {}) };
      if (density) nextTable.density = density;
      else delete nextTable.density;
      draft.table = nextTable;
    });
  }

  function currentTableColumnWidthForMode(mode: "personal" | "collection", column: TableColumnDefinition): number {
    if (mode === "personal") {
      return activeTableColumnWidthMap[column.key] ?? tableColumnBaseWidth(column);
    }
    return (collectionViewDraft.table?.column_widths?.[column.key] ?? tableColumnBaseWidth(column));
  }

  function hasExplicitTableColumnWidthForMode(mode: "personal" | "collection", columnKey: TableColumnKey): boolean {
    if (mode === "personal") {
      return typeof normalizedUserViewPreference.table?.column_widths?.[columnKey] === "number";
    }
    return typeof collectionViewDraft.table?.column_widths?.[columnKey] === "number";
  }

  function beginTableSettingsDrag(mode: "personal" | "collection", columnKey: TableColumnKey, event: DragEvent) {
    draggingTableSettingsColumn = { mode, columnKey };
    tableSettingsOrderPreview = {
      ...tableSettingsOrderPreview,
      [mode]: tableSettingsColumnsForMode(mode).map((column) => column.key),
    };
    event.dataTransfer?.setData("text/plain", columnKey);
    if (event.dataTransfer) {
      event.dataTransfer.effectAllowed = "move";
      const row = (event.currentTarget as HTMLElement | null)?.closest("[data-table-settings-row]") as HTMLElement | null;
      if (row) {
        event.dataTransfer.setDragImage(row, 24, 24);
      }
    }
  }

  function allowTableSettingsDrop(
    mode: "personal" | "collection",
    columnKey: TableColumnKey,
    event: DragEvent,
  ) {
    if (!draggingTableSettingsColumn || draggingTableSettingsColumn.mode !== mode) return;
    if (draggingTableSettingsColumn.columnKey === columnKey) return;
    event.preventDefault();
    if (event.dataTransfer) {
      event.dataTransfer.dropEffect = "move";
    }
    previewTableSettingsDrop(mode, columnKey);
  }

  function previewTableSettingsDrop(mode: "personal" | "collection", targetKey: TableColumnKey) {
    if (!draggingTableSettingsColumn || draggingTableSettingsColumn.mode !== mode) return;
    const draggedKey = draggingTableSettingsColumn.columnKey;
    if (draggedKey === targetKey || draggedKey === "title" || targetKey === "title") return;
    const preview = (mode === "personal" ? tableSettingsOrderPreview.personal : tableSettingsOrderPreview.collection)
      ?? tableSettingsColumnsForMode(mode).map((column) => column.key);
    const draggedIndex = preview.indexOf(draggedKey);
    const targetIndex = preview.indexOf(targetKey);
    if (draggedIndex === -1 || targetIndex === -1 || draggedIndex === targetIndex) return;
    const next = [...preview];
    next.splice(draggedIndex, 1);
    next.splice(targetIndex, 0, draggedKey);
    tableSettingsOrderPreview = {
      ...tableSettingsOrderPreview,
      [mode]: next,
    };
  }

  function dropTableSettingsColumn(
    mode: "personal" | "collection",
    targetKey: TableColumnKey,
    event: DragEvent,
  ) {
    if (!draggingTableSettingsColumn || draggingTableSettingsColumn.mode !== mode) return;
    event.preventDefault();
    previewTableSettingsDrop(mode, targetKey);
    draggingTableSettingsColumn = null;
    persistTableSettingsOrder(mode);
  }

  function persistTableSettingsOrder(mode: "personal" | "collection") {
    const preview = mode === "personal" ? tableSettingsOrderPreview.personal : tableSettingsOrderPreview.collection;
    if (!preview?.length) {
      tableSettingsOrderPreview = { ...tableSettingsOrderPreview, [mode]: null };
      return;
    }
    const currentVisibleOrder = currentTableOrderForMode(mode);
    const currentVisible = new Set(currentVisibleOrder);
    const reorderedVisible = preview.filter((key) => currentVisible.has(key));
    if (
      reorderedVisible.length === currentVisibleOrder.length
      && reorderedVisible.every((key, index) => key === currentVisibleOrder[index])
    ) {
      tableSettingsOrderPreview = { ...tableSettingsOrderPreview, [mode]: null };
      return;
    }
    if (mode === "personal") {
      void updateUserViewPreference((draft) => {
        draft.table = {
          ...(draft.table ?? {}),
          visible_columns: normalizeVisibleTableColumnKeys(reorderedVisible, allTableColumnDefinitions),
        };
      });
      tableSettingsOrderPreview = { ...tableSettingsOrderPreview, personal: null };
      return;
    }
    updateCollectionDraft((draft) => {
      draft.table = {
        ...(draft.table ?? {}),
        visible_columns: normalizeVisibleTableColumnKeys(reorderedVisible, collectionDefaultTableColumnDefinitions),
      };
    });
    tableSettingsOrderPreview = { ...tableSettingsOrderPreview, collection: null };
  }

  function endTableSettingsDrag() {
    const dragging = draggingTableSettingsColumn;
    draggingTableSettingsColumn = null;
    if (dragging) {
      persistTableSettingsOrder(dragging.mode);
      return;
    }
    tableSettingsOrderPreview = { personal: null, collection: null };
  }

  function togglePinnedTableColumn(mode: "personal" | "collection", columnKey: TableColumnKey, checked: boolean) {
    const definitions = mode === "personal" ? allTableColumnDefinitions : collectionDefaultTableColumnDefinitions;
    const current = new Set(currentPinnedColumnsForMode(mode));
    if (checked) current.add(columnKey);
    else current.delete(columnKey);
    const normalized = normalizePinnedTableColumnKeys(Array.from(current), definitions);
    if (mode === "personal") {
      void updateUserViewPreference((draft) => {
        draft.table = { ...(draft.table ?? {}), pinned_columns: normalized };
      });
      return;
    }
    updateCollectionDraft((draft) => {
      draft.table = { ...(draft.table ?? {}), pinned_columns: normalized };
    });
  }

  function setTableDensity(mode: "personal" | "collection", density: TableDensity) {
    if (mode === "personal") {
      setPersonalTableDensityOverride(density);
      return;
    }
    updateCollectionDraft((draft) => {
      draft.table = { ...(draft.table ?? {}), density };
    });
  }

  function setTableColumnWidth(mode: "personal" | "collection", columnKey: TableColumnKey, rawValue: string) {
    const parsed = Math.round(Number(rawValue));
    if (!Number.isFinite(parsed)) return;
    const width = Math.min(720, Math.max(96, parsed));
    if (mode === "personal") {
      tableColumnWidthDrafts = { ...tableColumnWidthDrafts, [columnKey]: width };
      void updateUserViewPreference((draft) => {
        draft.table = {
          ...(draft.table ?? {}),
          column_widths: {
            ...(draft.table?.column_widths ?? {}),
            [columnKey]: width,
          },
        };
      });
      return;
    }
    updateCollectionDraft((draft) => {
      draft.table = {
        ...(draft.table ?? {}),
        column_widths: {
          ...(draft.table?.column_widths ?? {}),
          [columnKey]: width,
        },
      };
    });
  }

  function clearTableColumnWidth(mode: "personal" | "collection", columnKey: TableColumnKey) {
    if (mode === "personal") {
      const nextDrafts = { ...tableColumnWidthDrafts };
      delete nextDrafts[columnKey];
      tableColumnWidthDrafts = nextDrafts;
      void updateUserViewPreference((draft) => {
        const nextWidths = { ...(draft.table?.column_widths ?? {}) };
        delete nextWidths[columnKey];
        draft.table = {
          ...(draft.table ?? {}),
          column_widths: nextWidths,
        };
      });
      return;
    }
    updateCollectionDraft((draft) => {
      const nextWidths = { ...(draft.table?.column_widths ?? {}) };
      delete nextWidths[columnKey];
      draft.table = {
        ...(draft.table ?? {}),
        column_widths: nextWidths,
      };
    });
  }

  function resetUserTableColumnWidths() {
    tableColumnWidthDrafts = {};
    entryTableColumnWidths = [];
    void updateUserViewPreference((draft) => {
      draft.table = { ...(draft.table ?? {}), column_widths: {} };
    });
  }

  function resetCollectionTableColumnWidths() {
    updateCollectionDraft((draft) => {
      draft.table = { ...(draft.table ?? {}), column_widths: {} };
    });
  }

  function toggleCollectionDefaultColumn(columnKey: TableColumnKey, checked: boolean) {
    const current = new Set((collectionViewDraft.table?.visible_columns ?? []) as TableColumnKey[]);
    if (checked) current.add(columnKey);
    else current.delete(columnKey);
    updateCollectionDraft((draft) => {
      draft.table = {
        ...(draft.table ?? {}),
        visible_columns: normalizeVisibleTableColumnKeys(Array.from(current), collectionDefaultTableColumnDefinitions),
      };
    });
  }

  function toggleCollectionVisibleFields(view: "list" | "grid" | "kanban", columnKey: TableColumnKey, checked: boolean) {
    const source =
      view === "list" ? (collectionViewDraft.list?.visible_fields ?? []) as TableColumnKey[]
      : view === "grid" ? (collectionViewDraft.grid?.visible_fields ?? []) as TableColumnKey[]
      : (collectionViewDraft.kanban?.visible_fields ?? []) as TableColumnKey[];
    const current = new Set(source);
    if (checked) current.add(columnKey);
    else current.delete(columnKey);
    const normalized = normalizeViewFieldKeys(Array.from(current), collectionDefaultTableColumnDefinitions);
    updateCollectionDraft((draft) => {
      if (view === "list") draft.list = { ...(draft.list ?? {}), visible_fields: normalized };
      else if (view === "grid") draft.grid = { ...(draft.grid ?? {}), visible_fields: normalized };
      else draft.kanban = { ...(draft.kanban ?? {}), visible_fields: normalized };
    });
  }

  function setCollectionPrimaryField(nextField: string) {
    updateCollectionDraft((draft) => {
      draft.general = { ...(draft.general ?? {}), primary_field: nextField };
    });
  }

  function setCollectionDefaultView(nextView: ViewMode) {
    updateCollectionDraft((draft) => {
      draft.general = { ...(draft.general ?? {}), default_view: nextView };
    });
  }

  function toggleCollectionEnabledView(mode: ViewMode, checked: boolean) {
    const current = new Set((collectionViewDraft.general?.enabled_views ?? [...ALL_VIEW_MODES]) as ViewMode[]);
    if (checked) current.add(mode);
    else current.delete(mode);
    const normalized = resolveEnabledViewModes(Array.from(current));
    updateCollectionDraft((draft) => {
      draft.general = {
        ...(draft.general ?? {}),
        enabled_views: normalized,
        default_view: normalized.includes((draft.general?.default_view as ViewMode) ?? "table")
          ? draft.general?.default_view
          : (normalized[0] ?? "table"),
      };
    });
  }

  function setCollectionSecondaryField(view: "list" | "grid" | "kanban", nextField: string) {
    updateCollectionDraft((draft) => {
      if (view === "list") draft.list = { ...(draft.list ?? {}), secondary_field: nextField };
      else if (view === "grid") draft.grid = { ...(draft.grid ?? {}), secondary_field: nextField };
      else draft.kanban = { ...(draft.kanban ?? {}), secondary_field: nextField };
    });
  }

  function setCollectionKanbanGroupField(nextField: KanbanGroupKey) {
    updateCollectionDraft((draft) => {
      draft.kanban = { ...(draft.kanban ?? {}), group_by: nextField };
    });
  }

  function setCollectionDateField(view: "kanban" | "calendar", nextField: DateFieldKey) {
    updateCollectionDraft((draft) => {
      if (view === "kanban") draft.kanban = { ...(draft.kanban ?? {}), date_field: nextField };
      else draft.calendar = { ...(draft.calendar ?? {}), date_field: nextField };
    });
  }

  function setViewMode(nextView: ViewMode, persist = true) {
    if (!enabledViewModes.includes(nextView) || viewMode === nextView) return;
    viewMode = nextView;
    if (persist) {
      void updateUserViewPreference((draft) => {
        draft.general = { ...(draft.general ?? {}), preferred_view: nextView };
      });
    }
  }

  function toggleTableColumn(columnKey: TableColumnKey, checked: boolean) {
    const current = new Set(visibleTableColumnKeys);
    if (checked) current.add(columnKey);
    else current.delete(columnKey);
    void updateUserViewPreference((draft) => {
      draft.table = {
        ...(draft.table ?? {}),
        visible_columns: normalizeVisibleTableColumnKeys(Array.from(current), allTableColumnDefinitions),
      };
    });
  }

  function tableColumnBaseWidth(column: TableColumnDefinition): number {
    if (column.key === "title") return 280;
    if (column.kind === "field") return 220;
    switch (column.key) {
      case "id":
        return 160;
      case "slug":
        return 190;
      case "status":
      case "language":
      case "views":
        return 130;
      case "created":
      case "scheduled":
      case "published":
      case "updated":
        return 150;
      default:
        return 220;
    }
  }

  function tableColumnConfiguredWidth(column: TableColumnDefinition): number | undefined {
    return activeTableColumnWidthMap[column.key];
  }

  function tableMeasureColumnStyle(column: TableColumnDefinition): string {
    const width = tableColumnConfiguredWidth(column);
    if (width) {
      return `width: ${width}px; min-width: ${width}px; max-width: ${width}px;`;
    }
    return `min-width: ${tableColumnBaseWidth(column)}px;`;
  }

  function entryTableColumnWidthAt(index: number, column?: TableColumnDefinition): number {
    if (index === 0) return 40;
    if (index === entryTableActionsColumnIndex) return 44;
    const configured = column ? tableColumnConfiguredWidth(column) : undefined;
    if (configured) return configured;
    const measured = entryTableColumnWidths[index];
    if (measured) return measured;
    return column ? tableColumnBaseWidth(column) : 140;
  }

  function entryTableResolvedColumnStyle(index: number, column?: TableColumnDefinition): string {
    const width = entryTableColumnWidthAt(index, column);
    return `width: ${width}px; min-width: ${width}px; max-width: ${width}px;`;
  }

  function pinnedLeftOffset(columnIndex: number): number {
    let offset = entryTableColumnWidthAt(0);
    for (let index = 0; index < columnIndex; index += 1) {
      const previousColumn = renderedTableColumns[index];
      if (!previousColumn || !resolvedPinnedTableColumnKeys.includes(previousColumn.key)) continue;
      offset += entryTableColumnWidthAt(index + 1, previousColumn);
    }
    return offset;
  }

  function isLastPinnedColumn(columnIndex: number): boolean {
    const column = renderedTableColumns[columnIndex];
    if (!column || !resolvedPinnedTableColumnKeys.includes(column.key)) return false;
    return !renderedTableColumns.slice(columnIndex + 1).some((item) => resolvedPinnedTableColumnKeys.includes(item.key));
  }

  function tablePinnedCellClass(position: "selection" | "column" | "actions", columnIndex?: number, header = false): string {
    const base = header ? "bg-card/95" : "bg-card";
    if (position === "selection") {
      return `sticky left-0 ${base} z-20`;
    }
    if (position === "actions") {
      return `sticky right-0 ${base} z-20 shadow-[-8px_0_12px_-12px_rgba(15,23,42,0.45)]`;
    }
    if (columnIndex === undefined || !resolvedPinnedTableColumnKeys.includes(renderedTableColumns[columnIndex]?.key ?? "")) {
      return "";
    }
    return `sticky ${base} ${header ? "z-20" : "z-10"} ${isLastPinnedColumn(columnIndex) ? "shadow-[8px_0_12px_-12px_rgba(15,23,42,0.45)]" : ""}`;
  }

  function tablePinnedCellStyle(position: "selection" | "column" | "actions", columnIndex?: number): string | undefined {
    if (position === "selection") return "left: 0px;";
    if (position === "actions") return "right: 0px;";
    if (columnIndex === undefined || !resolvedPinnedTableColumnKeys.includes(renderedTableColumns[columnIndex]?.key ?? "")) {
      return undefined;
    }
    return `left: ${pinnedLeftOffset(columnIndex)}px;`;
  }

  function tablePinnedHeaderCompensation(position: "selection" | "column" | "actions", columnIndex?: number): string | undefined {
    if (position === "column") {
      if (columnIndex === undefined || !resolvedPinnedTableColumnKeys.includes(renderedTableColumns[columnIndex]?.key ?? "")) {
        return undefined;
      }
    }
    return `transform: translateX(${entryTableScrollLeft}px);`;
  }

  function tableHeaderDensityClass(): string {
    switch (resolvedTableDensity) {
      case "compact":
        return "h-10 px-2.5 py-2 text-xs";
      case "comfortable":
        return "h-12 px-4 py-3.5 text-sm";
      default:
        return "h-11 px-3 py-3 text-sm";
    }
  }

  function tableBodyDensityClass(): string {
    switch (resolvedTableDensity) {
      case "compact":
        return "px-2.5 py-2 text-xs";
      case "comfortable":
        return "px-4 py-4 text-sm";
      default:
        return "px-3 py-3 text-sm";
    }
  }

  function tableSecondaryTextClass(): string {
    switch (resolvedTableDensity) {
      case "compact":
        return "text-[10px]";
      case "comfortable":
        return "text-xs";
      default:
        return "text-[11px]";
    }
  }

  function tableCellOverflowClass(column: TableColumnDefinition): string {
    if (column.key === "title") return "min-w-0 max-w-full";
    if (column.kind === "field") return "min-w-0 max-w-full";
    return "min-w-0 max-w-full";
  }

  function joinInlineStyles(...styles: Array<string | undefined>): string | undefined {
    const parts = styles.filter(Boolean);
    return parts.length > 0 ? parts.join(" ") : undefined;
  }

  function beginTableColumnResize(event: MouseEvent, column: TableColumnDefinition, index: number) {
    event.preventDefault();
    event.stopPropagation();
    activeTableResize = {
      columnKey: column.key,
      startX: event.clientX,
      startWidth: entryTableColumnWidthAt(index + 1, column),
    };
  }

  function updateUserVisibleFields(
    view: "list" | "grid" | "kanban",
    columnKey: TableColumnKey,
    checked: boolean,
  ) {
    const current =
      view === "list" ? new Set(resolvedListVisibleFields)
      : view === "grid" ? new Set(resolvedGridVisibleFields)
      : new Set(resolvedKanbanVisibleFields);
    if (checked) current.add(columnKey);
    else current.delete(columnKey);
    const normalized = normalizeViewFieldKeys(Array.from(current), allTableColumnDefinitions);
    void updateUserViewPreference((draft) => {
      if (view === "list") {
        draft.list = { ...(draft.list ?? {}), visible_fields: normalized };
      } else if (view === "grid") {
        draft.grid = { ...(draft.grid ?? {}), visible_fields: normalized };
      } else {
        draft.kanban = { ...(draft.kanban ?? {}), visible_fields: normalized };
      }
    });
  }

  function setUserSecondaryField(view: "list" | "grid" | "kanban", nextField: string) {
    void updateUserViewPreference((draft) => {
      if (view === "list") {
        draft.list = { ...(draft.list ?? {}), secondary_field: nextField };
      } else if (view === "grid") {
        draft.grid = { ...(draft.grid ?? {}), secondary_field: nextField };
      } else {
        draft.kanban = { ...(draft.kanban ?? {}), secondary_field: nextField };
      }
    });
  }

  function setUserPrimaryField(nextField: string) {
    void updateUserViewPreference((draft) => {
      draft.general = { ...(draft.general ?? {}), primary_field: nextField };
    });
  }

  function setUserKanbanGroupField(nextField: KanbanGroupKey) {
    void updateUserViewPreference((draft) => {
      draft.kanban = { ...(draft.kanban ?? {}), group_by: nextField };
    });
  }

  function setUserKanbanDateField(nextField: DateFieldKey) {
    void updateUserViewPreference((draft) => {
      draft.kanban = { ...(draft.kanban ?? {}), date_field: nextField };
    });
  }

  function setUserCalendarDateField(nextField: DateFieldKey) {
    void updateUserViewPreference((draft) => {
      draft.calendar = { ...(draft.calendar ?? {}), date_field: nextField };
    });
  }

  function resetCollectionViewDefaults() {
    collectionViewDraft = defaultCollectionListViewSettings();
  }

  async function saveCollectionViewSettings() {
    if (!app.currentSpace || !collection || !canManageCollectionDefaults) return;
    savingCollectionViewConfig = true;
    try {
      const normalized = normalizeCollectionViewSettingsLocal(collectionViewDraft, schemaFields, metaColumnDefinitions);
      const res = await spacesApi.updateCollectionListView(app.currentSpace.slug, collection.name, normalized);
      collection = res.collection;
      await tick();
      initializeCollectionViewDrafts(res.collection);
      viewMode = enabledViewModes.includes(viewMode)
        ? viewMode
        : ((normalizedCollectionViewSettings.general.default_view as ViewMode) ?? "table");
      showViewConfig = false;
      toast.success("Collection view defaults saved");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to save collection defaults");
    } finally {
      savingCollectionViewConfig = false;
    }
  }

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

  $effect(() => {
    if (!enabledViewModes.includes(viewMode)) {
      viewMode = enabledViewModes[0] ?? "table";
    }
  });

  $effect(() => {
    const personalTabs = availableLayoutTabs("personal");
    if (!personalTabs.includes(personalLayoutTab)) {
      personalLayoutTab = "general";
    }
    const collectionTabs = availableLayoutTabs("collection");
    if (!collectionTabs.includes(collectionLayoutTab)) {
      collectionLayoutTab = "general";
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
      await tick();
      initializeCollectionViewDrafts(colRes.collection);
      await loadUserViewPreference();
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

  function getEntryTitle(entry: Entry): string {
    if (resolvedPrimaryField) {
      const value = getFieldValue(entry, resolvedPrimaryField);
      if (value !== "—" && value.trim()) {
        return value;
      }
    }
    return entry.slug || entry.id.slice(0, 8);
  }

  function truncateDisplayText(value: string, maxLength: number): string {
    const normalized = value.trim();
    if (normalized.length <= maxLength) return normalized;
    if (maxLength <= 3) return normalized.slice(0, maxLength);
    return `${normalized.slice(0, maxLength - 3)}...`;
  }

  function rawRelationIDs(value: unknown): string[] {
    if (Array.isArray(value)) {
      return value
        .map((item) => String(item).trim())
        .filter(Boolean);
    }
    if (typeof value === "string" && value.trim()) {
      return [value.trim()];
    }
    return [];
  }

  function relationDisplayItems(entry: Entry, fieldName: string): EntryRelationDisplayItem[] {
    const hydrated = entry.relation_display?.[fieldName];
    if (hydrated?.length) return hydrated;
    return rawRelationIDs(entry.data[fieldName]).map((entryId) => ({
      entry_id: entryId,
      label: entryId,
    }));
  }

  function relationDisplayTitle(entry: Entry, fieldName: string): string | null {
    const items = relationDisplayItems(entry, fieldName);
    if (items.length === 0) return null;
    return items
      .map((item) => item.label?.trim() || item.slug?.trim() || item.entry_id)
      .filter(Boolean)
      .join(", ");
  }

  function relationDisplaySummary(entry: Entry, fieldName: string): string {
    const items = relationDisplayItems(entry, fieldName);
    if (items.length === 0) return "—";

    const visibleCount = items.length > 1 ? Math.min(items.length, 2) : 1;
    const perItemLimit = visibleCount > 1 ? 18 : 40;
    const labels = items
      .slice(0, visibleCount)
      .map((item) => truncateDisplayText(item.label?.trim() || item.slug?.trim() || item.entry_id, perItemLimit))
      .filter(Boolean);
    const overflow = items.length - visibleCount;
    return overflow > 0 ? `${labels.join(", ")} +${overflow}` : labels.join(", ");
  }

  function fieldDisplayTitle(entry: Entry, fieldName: string): string | null {
    const field = fieldDefinition(fieldName);
    if (field?.type === "relation") {
      return relationDisplayTitle(entry, fieldName);
    }
    const value = entry.data[fieldName];
    if (value === null || value === undefined) return null;
    if (typeof value === "object") return JSON.stringify(value);
    return String(value);
  }

  function getFieldValue(entry: Entry, fieldName: string): string {
    const field = fieldDefinition(fieldName);
    if (field?.type === "relation") {
      return relationDisplaySummary(entry, fieldName);
    }
    const val = entry.data[fieldName];
    if (val === null || val === undefined) return "—";
    if (typeof val === "boolean") return val ? "Yes" : "No";
    if (typeof val === "object") return JSON.stringify(val).slice(0, 50);
    return String(val).slice(0, 80);
  }

  function sortFieldForColumn(column: TableColumnDefinition): string {
    if (column.kind === "title") {
      return resolvedPrimaryField || "";
    }
    if (column.kind === "field") {
      return column.field?.name ?? "";
    }
    switch (column.key) {
      case "id":
        return "id";
      case "slug":
        return "slug";
      case "status":
        return "status";
      case "created":
        return "created_at";
      case "scheduled":
        return "scheduled_at";
      case "published":
        return "published_at";
      case "updated":
        return "updated_at";
      default:
        return "";
    }
  }

  function systemColumnValue(entry: Entry, columnKey: MetaColumnKey): string {
    switch (columnKey) {
      case "id":
        return entry.id;
      case "slug":
        return entry.slug || "—";
      case "created":
        return entry.created_at ? formatDate(entry.created_at) : "—";
      case "scheduled":
        return entry.scheduled_at ? formatDate(entry.scheduled_at) : "—";
      case "published":
        return entry.published_at ? formatDate(entry.published_at) : "—";
      default:
        return "—";
    }
  }

  function columnDefinitionByKey(columnKey: TableColumnKey): TableColumnDefinition | null {
    return allTableColumnDefinitions.find((definition) => definition.key === columnKey) ?? null;
  }

  function dateFieldLabel(fieldKey: DateFieldKey): string {
    return dateFields.find((field) => field.name === fieldKey)?.label ?? fieldKey;
  }

  function dateFieldValue(entry: Entry, fieldKey: DateFieldKey): string | null {
    const rawValue =
      fieldKey === "created" ? entry.created_at
      : fieldKey === "updated" ? entry.updated_at
      : fieldKey === "scheduled" ? entry.scheduled_at
      : fieldKey === "published" ? entry.published_at
      : entry.data[fieldKey.slice(6)];
    if (!rawValue) return null;
    return formatDate(String(rawValue));
  }

  function columnTextValue(entry: Entry, columnKey: TableColumnKey): string | null {
    if (columnKey === "title") {
      return getEntryTitle(entry);
    }
    if (columnKey.startsWith("field:")) {
      const value = getFieldValue(entry, columnKey.slice(6));
      return value === "—" ? null : value;
    }
    switch (columnKey) {
      case "id":
      case "slug":
      case "created":
      case "scheduled":
      case "published":
        return systemColumnValue(entry, columnKey);
      case "status":
        return collectionStatusLabel(entry.status);
      case "live":
        return liveStateDetail(entry) ?? liveStateLabel(entry);
      case "contribution":
        return contributionStateLabel(entry) ?? null;
      case "review": {
        const detail = reviewColumnDetail(entry);
        return detail ? `${reviewStateLabel(entry)} · ${detail}` : reviewStateLabel(entry);
      }
      case "language":
        return sessionLocaleLabel(entry.locale);
      case "translations":
        return localizationActive ? `${translationCoverageLabel(entry)} · ${translationHealthSummary(entry)}` : null;
      case "activity":
        return activityLabel(entry);
      case "views":
        return formatViewCount(getViewCount(entry));
      case "updated":
        return formatDate(entry.updated_at);
      default:
        return null;
    }
  }

  function columnTextLine(entry: Entry, columnKey: TableColumnKey): string | null {
    const value = columnTextValue(entry, columnKey);
    if (!value) return null;
    const label = columnDefinitionByKey(columnKey)?.label ?? humanizeFieldName(String(columnKey));
    return `${label}: ${value}`;
  }

  function columnBadgeVariant(entry: Entry, columnKey: TableColumnKey): "default" | "secondary" | "destructive" | "outline" {
    if (columnKey.startsWith("field:")) return "outline";
    switch (columnKey) {
      case "status":
        return statusVariant(entry.status);
      case "live":
        return liveStateVariant(entry);
      case "contribution":
        return contributionStateVariant(resolvedContributionState(entry));
      case "review":
        return reviewStateVariant(resolvedReviewState(entry));
      case "translations":
        return translationHealthVariant(entry);
      case "activity":
        return entryMutationBlockedByLease(entry) ? "outline" : "secondary";
      default:
        return "outline";
    }
  }

  function shouldShowKanbanFieldAsBadge(columnKey: TableColumnKey): boolean {
    return [
      "status",
      "live",
      "contribution",
      "translations",
      "activity",
      "language",
    ].includes(columnKey);
  }

  function collectionStatusLabel(status: string): string {
    return collectionStatuses.find((item) => item.value === status)?.label ?? status;
  }

  function statusVariant(
    status: string,
  ): "default" | "secondary" | "destructive" | "outline" {
    switch (status) {
      case "published":
        return "default";
      case "scheduled":
        return "outline";
      case "draft":
        return "secondary";
      case "archived":
        return "outline";
      default:
        return "secondary";
    }
  }

  function titleColumnSecondary(entry: Entry): string {
    if (entry.slug?.trim()) return entry.slug;
    return entry.id.slice(0, 8);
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

  function contributionColumnDetail(entry: Entry): string | null {
    return contributionDecisionSummary(entry);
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

  function reviewColumnDetail(entry: Entry): string | null {
    const parts: string[] = [];
    const approvals = approvalProgress(entry);
    if (approvals) {
      parts.push(`${approvals} approvals`);
    }
    const openThreads = entry.review_state?.open_thread_count ?? 0;
    if (openThreads > 0) {
      parts.push(openThreads === 1 ? "1 thread open" : `${openThreads} threads open`);
    } else if (reviewAssigneeSummary(entry)) {
      parts.push(reviewAssigneeSummary(entry)!);
    }
    return parts.length > 0 ? parts.join(" · ") : null;
  }

  function workflowGovernanceVariant(entry: Entry): "default" | "secondary" | "destructive" | "outline" {
    return workflowAgingTone(entry.workflow_governance?.review_aging ?? entry.workflow_governance?.contribution_aging ?? null);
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

  function activityLabel(entry: Entry): string | null {
    return leaseStatusLabel(entry)
      ?? entryDocumentSessionLabel(entry)
      ?? sharedDraftBadgeLabel(entry)
      ?? recoveryBadgeLabel(entry);
  }

  function activityDetail(entry: Entry): string | null {
    return leaseStatusHint(entry)
      ?? entryDocumentSessionHint(entry)
      ?? sharedDraftHint(entry)
      ?? recoveryHint(entry);
  }

  function calendarEntryPreviewSummary(entry: Entry): string | null {
    return activityDetail(entry)
      ?? liveStateDetail(entry)
      ?? translationHealthSummary(entry)
      ?? titleColumnSecondary(entry)
      ?? null;
  }

  function tooltipBadgeClass(variant: "default" | "secondary" | "destructive" | "outline" | "ghost" | "link"): string {
    switch (variant) {
      case "outline":
        return "border-background/35 text-background";
      case "secondary":
        return "bg-background/15 text-background";
      default:
        return "";
    }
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
    if (entry.status === "archived") return "Archived";
    if (entry.published_at) return "Has changes";
    return "Not live";
  }

  function liveStateDetail(entry: Entry): string | null {
    if (entry.status === "scheduled" && entry.scheduled_at) {
      return `Scheduled ${formatDate(entry.scheduled_at)}`;
    }
    if (entry.status === "published" && entry.published_at) {
      return `Published ${formatDate(entry.published_at)}`;
    }
    if (entry.status === "archived" && entry.published_at) {
      return "Removed from the live site";
    }
    if (entry.published_at) {
      return "Published version exists";
    }
    return null;
  }

  function liveStateVariant(entry: Entry): "default" | "secondary" | "outline" {
    if (entry.status === "published") return "default";
    if (entry.status === "scheduled") return "outline";
    if (entry.status === "archived" || entry.published_at) return "outline";
    return "secondary";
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
    if (entry.status === "archived") return "Archived";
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
      return "Ready when you are";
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
    return "Ready when you are";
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
    let count = entry.status === "published" || entry.status === "scheduled" ? 1 : 0;
    count += (entry.translations ?? []).filter((translation) => translation.status === "published" || translation.status === "scheduled").length;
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
    return `${published}/${total} live`;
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

  function languageColumnDetail(entry: Entry): string | null {
    const baseLocale = entry.default_locale || defaultLocale;
    if (entry.locale === baseLocale) {
      return "Default language";
    }
    return `Based on ${sessionLocaleLabel(baseLocale)}`;
  }

  function missingLocales(entry: Entry): string[] {
    return entry.missing_locales ?? [];
  }

  function firstMissingLocale(entry: Entry): string | null {
    return missingLocales(entry)[0] ?? null;
  }

  function missingLocaleCount(entry: Entry): number {
    return missingLocales(entry).length;
  }

  function localeActionLabel(entry: Entry): string | null {
    const missing = missingLocales(entry);
    if (missing.length === 0) return null;
    if (missing.length === 1) {
      return `Create ${sessionLocaleLabel(missing[0])} translation`;
    }
    return "Create translation…";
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

  type KanbanSignal = {
    label: string;
    variant: "default" | "secondary" | "destructive" | "outline";
  };

  function hasMeaningfulValue(value: string | null): value is string {
    return Boolean(value && value !== "—" && value.trim());
  }

  function kanbanSecondaryText(entry: Entry): string | null {
    if (resolvedKanbanSecondaryField) {
      const value = getFieldValue(entry, resolvedKanbanSecondaryField);
      if (hasMeaningfulValue(value)) {
        return value;
      }
    }
    if (entry.slug?.trim()) return entry.slug;
    return null;
  }

  function kanbanReviewSignal(entry: Entry): KanbanSignal | null {
    const openThreads = entry.review_state?.open_thread_count ?? 0;
    if (openThreads > 0) {
      return {
        label: openThreads === 1 ? "1 thread" : `${openThreads} threads`,
        variant: "outline",
      };
    }
    const approvals = approvalProgress(entry);
    if (resolvedReviewState(entry) === "in_review" && approvals) {
      return {
        label: approvals,
        variant: "outline",
      };
    }
    if (resolvedReviewState(entry) !== "approved") {
      return {
        label: reviewStateLabel(entry),
        variant: reviewStateVariant(resolvedReviewState(entry)),
      };
    }
    return null;
  }

  function kanbanLiveSignal(entry: Entry): KanbanSignal | null {
    if (entry.status === "scheduled") {
      return { label: "Scheduled", variant: "outline" };
    }
    if (entry.status === "archived") {
      return { label: "Archived", variant: "outline" };
    }
    if (entry.published_at && entry.status !== "published") {
      return { label: "Has changes", variant: "outline" };
    }
    return null;
  }

  function kanbanBadgeSignals(entry: Entry): KanbanSignal[] {
    const signals: KanbanSignal[] = [];
    for (const fieldKey of resolvedKanbanVisibleFields) {
      if (fieldKey === "status" && resolvedKanbanGroupField === "status") continue;
      if (fieldKey === "review" && resolvedKanbanGroupField === "review_state") continue;
      if (fieldKey === "contribution" && resolvedKanbanGroupField === "contribution_state") continue;
      if (fieldKey === "review") continue;
      if (fieldKey === "status" && resolvedKanbanGroupField === "review_state") continue;
      const value = columnTextValue(entry, fieldKey);
      if (!value || !shouldShowKanbanFieldAsBadge(fieldKey)) continue;
      if (fieldKey === "live" && resolvedKanbanGroupField === "status" && (value === "Scheduled" || value === "Archived")) {
        continue;
      }
      signals.push({
        label: value,
        variant: columnBadgeVariant(entry, fieldKey),
      });
      if (signals.length >= 2) break;
    }
    return signals;
  }

  function kanbanStatusLine(entry: Entry): string | null {
    if (resolvedKanbanGroupField !== "review_state") return null;
    if (!resolvedKanbanVisibleFields.includes("status")) return null;
    return columnTextLine(entry, "status");
  }

  function kanbanReviewLine(entry: Entry): string | null {
    if (resolvedKanbanGroupField === "review_state") return null;
    if (!resolvedKanbanVisibleFields.includes("review")) return null;
    return columnTextLine(entry, "review");
  }

  function kanbanSupportingDetail(entry: Entry): string | null {
    for (const fieldKey of resolvedKanbanVisibleFields) {
      if (fieldKey === "status" && resolvedKanbanGroupField === "status") continue;
      if (fieldKey === "review" && resolvedKanbanGroupField === "review_state") continue;
      if (fieldKey === "contribution" && resolvedKanbanGroupField === "contribution_state") continue;
      if (fieldKey === "review") continue;
      if (fieldKey === "status" && resolvedKanbanGroupField === "review_state") continue;
      if (shouldShowKanbanFieldAsBadge(fieldKey)) continue;
      const line = columnTextLine(entry, fieldKey);
      if (line) return line;
    }
    return null;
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

  async function createTranslationForLocale(entry: Entry, locale: string) {
    if (!app.currentSpace || !canCreateEntries) return;
    if (!locale.trim()) return;
    try {
      creatingTranslation = true;
      const res = await contentApi.createTranslation(app.currentSpace.slug, collectionName, {
        source_entry_id: entry.id,
        locale,
        status: "draft",
      });
      toast.success(`Created ${sessionLocaleLabel(locale)} translation`);
      showCreateTranslationDialog = false;
      pendingTranslationEntry = null;
      pendingTranslationLocale = "";
      navigate(`/content/${collectionName}/${res.entry.id}`);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to create translation");
    } finally {
      creatingTranslation = false;
    }
  }

  async function createNextTranslation(entry: Entry) {
    const locale = firstMissingLocale(entry);
    if (!locale) return;
    await createTranslationForLocale(entry, locale);
  }

  function openCreateTranslationDialog(entry: Entry) {
    const missing = missingLocales(entry);
    if (!canCreateEntries || missing.length === 0) return;
    if (missing.length === 1) {
      void createTranslationForLocale(entry, missing[0]);
      return;
    }
    pendingTranslationEntry = entry;
    pendingTranslationLocale = missing[0] ?? "";
    showCreateTranslationDialog = true;
  }

  function closeCreateTranslationDialog() {
    if (creatingTranslation) return;
    showCreateTranslationDialog = false;
    pendingTranslationEntry = null;
    pendingTranslationLocale = "";
  }

  async function confirmCreateTranslation() {
    if (!pendingTranslationEntry || !pendingTranslationLocale) return;
    await createTranslationForLocale(pendingTranslationEntry, pendingTranslationLocale);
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
  let kanbanGroupOptions = $derived.by(() => {
    if (resolvedKanbanGroupField === "status") {
      return collectionStatuses
        .filter((status) => status.value !== "all")
        .map((status) => status.value);
    }
    if (resolvedKanbanGroupField === "review_state") {
      return REVIEW_STATE_OPTIONS
        .filter((state) => state.value !== "all")
        .map((state) => state.value);
    }
    if (resolvedKanbanGroupField === "contribution_state") {
      return CONTRIBUTION_STATE_OPTIONS
        .filter((state) => state.value !== "all")
        .map((state) => state.value);
    }
    const fieldName = resolvedKanbanGroupField.startsWith("field:") ? resolvedKanbanGroupField.slice(6) : "";
    const field = schemaFields.find((f) => f.name === fieldName);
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
      ...schemaFields
        .filter((f) => f.type === "select" && Array.isArray(f.options))
        .map((f) => ({ name: `field:${f.name}`, label: f.label || f.name })),
    ],
  );

  let kanbanColumns = $derived.by(() => {
    const cols: Record<string, Entry[]> = {};
    for (const opt of kanbanGroupOptions) {
      cols[opt] = [];
    }
    for (const entry of entries) {
      const val =
        resolvedKanbanGroupField === "status"
          ? entry.status
          : resolvedKanbanGroupField === "review_state"
            ? resolvedReviewState(entry)
            : resolvedKanbanGroupField === "contribution_state"
              ? (resolvedContributionState(entry) ?? "accepted")
            : String(entry.data[resolvedKanbanGroupField.slice(6)] ?? "");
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
    if (resolvedKanbanGroupField === "status") {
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
    } else if (resolvedKanbanGroupField === "review_state") {
      if (!canApplyReviewStateTransition(column as EntryReviewState["status"], entry)) return;
      if (resolvedReviewState(entry) === column) return;
      openReviewDecisionDialog(entry, column as EntryReviewState["status"]);
    } else if (resolvedKanbanGroupField === "contribution_state") {
      if (!canApplyContributionStateTransition(column as EntryContributionState["status"], entry)) return;
      if (resolvedContributionState(entry) === column) return;
      openContributionDecisionDialog(entry, column as EntryContributionState["status"]);
    } else {
      const fieldName = resolvedKanbanGroupField.slice(6);
      const currentVal = String(entry.data[fieldName] ?? "");
      if (currentVal === column) return;
      if (entryMutationBlockedByLease(entry)) {
        toast.error(leaseStatusHint(entry) ?? "Another editor currently holds the editing lock.");
        return;
      }
      try {
        await contentApi.patch(app.currentSpace.slug, collectionName, entry.id, {
          data: { ...entry.data, [fieldName]: column },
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
        return "Reopen contribution";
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
        return "Reopen this contribution so it returns to the inbox for another pass.";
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
            : nextStatus === "rejected"
              ? successCount === 1 ? "Contribution rejected" : `Rejected ${successCount} contributions`
              : successCount === 1 ? "Contribution reopened" : `Reopened ${successCount} contributions`,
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

  let dateFields = $derived([
    { name: "created", label: "Created" },
    { name: "updated", label: "Updated" },
    { name: "scheduled", label: "Scheduled" },
    { name: "published", label: "Published" },
    ...schemaFields
      .filter((f) => f.type === "date")
      .map((f) => ({ name: `field:${f.name}`, label: f.label || f.name })),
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
        const dateVal =
          resolvedCalendarDateField === "created" ? e.created_at
          : resolvedCalendarDateField === "updated" ? e.updated_at
          : resolvedCalendarDateField === "scheduled" ? e.scheduled_at
          : resolvedCalendarDateField === "published" ? e.published_at
          : e.data[resolvedCalendarDateField.slice(6)];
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
    const nextView = preset.viewMode ?? collectionDefaultViewMode();
    viewMode = enabledViewModes.includes(nextView) ? nextView : (enabledViewModes[0] ?? "table");
    page = 1;
    loadEntries();
    toast.info(`Applied preset: ${preset.name}`);
  }

  function deletePreset(name: string) {
    const nextPresets = savedPresets.filter((p) => p.name !== name);
    savedPresets = nextPresets;
    localStorage.setItem(`dhi-presets-${collectionName}`, JSON.stringify(nextPresets));
  }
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
            <Tooltip.Root>
              <Tooltip.Trigger>
                {#snippet child({ props })}
                  <button
                    {...props}
                    class="inline-flex items-center gap-2 rounded-full border bg-background px-3 py-2 text-sm font-medium transition-colors hover:bg-muted/50"
                    onclick={item.onSelect}
                  >
                    <item.icon class="size-3.5" />
                    <span>{item.label}</span>
                    <Badge variant={item.tone}>{item.count}</Badge>
                  </button>
                {/snippet}
              </Tooltip.Trigger>
              <Tooltip.Content>{item.helper}</Tooltip.Content>
            </Tooltip.Root>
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
            {#if enabledViewModes.includes("table")}
              <button
                class="rounded-md p-1.5 transition-colors {viewMode === 'table'
                  ? 'bg-muted'
                  : 'text-muted-foreground hover:text-foreground'}"
                onclick={() => setViewMode("table")}
                aria-label="Table view"
              >
                <Table2 class="size-4" />
              </button>
            {/if}
            {#if enabledViewModes.includes("list")}
              <button
                class="rounded-md p-1.5 transition-colors {viewMode === 'list'
                  ? 'bg-muted'
                  : 'text-muted-foreground hover:text-foreground'}"
                onclick={() => setViewMode("list")}
                aria-label="List view"
              >
                <List class="size-4" />
              </button>
            {/if}
            {#if enabledViewModes.includes("grid")}
              <button
                class="rounded-md p-1.5 transition-colors {viewMode === 'grid'
                  ? 'bg-muted'
                  : 'text-muted-foreground hover:text-foreground'}"
                onclick={() => setViewMode("grid")}
                aria-label="Grid view"
              >
                <LayoutGrid class="size-4" />
              </button>
            {/if}
            {#if enabledViewModes.includes("kanban")}
              <button
                class="rounded-md p-1.5 transition-colors {viewMode === 'kanban'
                  ? 'bg-muted'
                  : 'text-muted-foreground hover:text-foreground'}"
                onclick={() => setViewMode("kanban")}
                aria-label="Kanban view"
              >
                <Columns3 class="size-4" />
              </button>
            {/if}
            {#if enabledViewModes.includes("calendar")}
              <button
                class="rounded-md p-1.5 transition-colors {viewMode === 'calendar'
                  ? 'bg-muted'
                  : 'text-muted-foreground hover:text-foreground'}"
                onclick={() => setViewMode("calendar")}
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
                class={`text-foreground ${tableHeaderDensityClass()} ${tablePinnedCellClass("selection", undefined, true)} relative w-10 whitespace-nowrap border-r border-b border-border/40 text-left align-middle font-medium`}
                style={joinInlineStyles(
                  entryTableResolvedColumnStyle(0),
                  tablePinnedCellStyle("selection"),
                  tablePinnedHeaderCompensation("selection"),
                )}
              >
                <input
                  type="checkbox"
                  checked={selectedIds.size === entries.length &&
                    entries.length > 0}
                  onchange={toggleSelectAll}
                  class="rounded"
                />
              </th>
              {#each renderedTableColumns as column, index}
                <th
                  class={`text-foreground ${tableHeaderDensityClass()} ${tablePinnedCellClass("column", index, true)} relative whitespace-nowrap border-r border-b border-border/40 text-left align-middle font-medium`}
                  style={joinInlineStyles(
                    entryTableResolvedColumnStyle(index + 1, column),
                    tablePinnedCellStyle("column", index),
                    tablePinnedHeaderCompensation("column", index),
                  )}
                >
                  {#if sortFieldForColumn(column)}
                    <button
                      class="flex max-w-full items-center gap-1 overflow-hidden text-left hover:text-foreground"
                      onclick={() => toggleSort(sortFieldForColumn(column))}
                    >
                      <span class="truncate">{column.label}</span>
                      <ArrowUpDown class="size-3" />
                    </button>
                  {:else}
                    <span class="block truncate">{column.label}</span>
                  {/if}
                  <Tooltip.Root>
                    <Tooltip.Trigger>
                      {#snippet child({ props })}
                        <button
                          {...props}
                          type="button"
                          class="absolute inset-y-0 right-0 z-30 w-2 cursor-col-resize select-none"
                          aria-label={`Resize ${column.label} column`}
                          onmousedown={(event) => beginTableColumnResize(event, column, index)}
                        ></button>
                      {/snippet}
                    </Tooltip.Trigger>
                    <Tooltip.Content side="top">Drag to resize</Tooltip.Content>
                  </Tooltip.Root>
                </th>
              {/each}
              <th
                class={`text-foreground ${tableHeaderDensityClass()} ${tablePinnedCellClass("actions", undefined, true)} relative w-10 whitespace-nowrap border-b text-left align-middle font-medium`}
                style={joinInlineStyles(
                  entryTableResolvedColumnStyle(entryTableActionsColumnIndex),
                  tablePinnedCellStyle("actions"),
                  tablePinnedHeaderCompensation("actions"),
                )}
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
              <th class={`w-10 whitespace-nowrap text-left align-middle font-medium ${tableHeaderDensityClass()}`} style={entryTableResolvedColumnStyle(0)}>
                <input
                  type="checkbox"
                  checked={selectedIds.size === entries.length &&
                    entries.length > 0}
                  onchange={toggleSelectAll}
                  class="rounded"
                />
              </th>
              {#each renderedTableColumns as column, index}
                <th class={`whitespace-nowrap text-left align-middle font-medium ${tableHeaderDensityClass()}`} style={tableMeasureColumnStyle(column)}>
                  {#if sortFieldForColumn(column)}
                    <button class="flex items-center gap-1">
                      {column.label}
                      <ArrowUpDown class="size-3" />
                    </button>
                  {:else}
                    {column.label}
                  {/if}
                </th>
              {/each}
              <th class={`w-10 whitespace-nowrap text-left align-middle font-medium ${tableHeaderDensityClass()}`} style={entryTableResolvedColumnStyle(entryTableActionsColumnIndex)}></th>
            </tr>
          </thead>
          <Table.Body>
            {#each entries as entry (entry.id)}
              <Table.Row
                class={`cursor-pointer ${resolvedTableDensity === "compact" ? "leading-tight" : resolvedTableDensity === "comfortable" ? "leading-relaxed" : ""}`}
                onclick={() =>
                  navigate(`/content/${collectionName}/${entry.id}`)}
              >
                <Table.Cell
                  class={`${tableBodyDensityClass()} ${tablePinnedCellClass("selection")} overflow-hidden`}
                  style={joinInlineStyles(entryTableResolvedColumnStyle(0), tablePinnedCellStyle("selection"))}
                  onclick={(e) => e.stopPropagation()}
                >
                  <input
                    type="checkbox"
                    checked={selectedIds.has(entry.id)}
                    onchange={() => toggleSelect(entry.id)}
                    class="rounded"
                  />
                </Table.Cell>
                {#each renderedTableColumns as column, index}
                  <Table.Cell
                    class={`${tableBodyDensityClass()} ${tablePinnedCellClass("column", index)} ${tableCellOverflowClass(column)} overflow-hidden`}
                    style={joinInlineStyles(entryTableResolvedColumnStyle(index + 1, column), tablePinnedCellStyle("column", index))}
                  >
                    {#if column.key === "title"}
                      <div class="min-w-0 max-w-full">
                        <p class="truncate font-medium text-foreground">{getEntryTitle(entry)}</p>
                        <p class={`truncate text-muted-foreground ${tableSecondaryTextClass()}`}>{titleColumnSecondary(entry)}</p>
                      </div>
                    {:else if column.kind === "field"}
                      <span class="block overflow-hidden text-ellipsis whitespace-nowrap">
                        {getFieldValue(entry, column.field!.name)}
                      </span>
                    {:else if column.key === "id"}
                      <span class="block overflow-hidden text-ellipsis whitespace-nowrap font-mono text-xs text-muted-foreground">{systemColumnValue(entry, "id")}</span>
                    {:else if column.key === "slug"}
                      <span class="block overflow-hidden text-ellipsis whitespace-nowrap text-muted-foreground">{systemColumnValue(entry, "slug")}</span>
                    {:else if column.key === "status"}
                      <Badge variant={statusVariant(entry.status)}>
                        {collectionStatusLabel(entry.status)}
                      </Badge>
                    {:else if column.key === "created"}
                      <span class="block overflow-hidden text-ellipsis whitespace-nowrap text-muted-foreground">{systemColumnValue(entry, "created")}</span>
                    {:else if column.key === "scheduled"}
                      <span class="block overflow-hidden text-ellipsis whitespace-nowrap text-muted-foreground">{systemColumnValue(entry, "scheduled")}</span>
                    {:else if column.key === "published"}
                      <span class="block overflow-hidden text-ellipsis whitespace-nowrap text-muted-foreground">{systemColumnValue(entry, "published")}</span>
                    {:else if column.key === "live"}
                      <div class="min-w-0 max-w-full space-y-1">
                        <Badge variant={liveStateVariant(entry)} class="text-[10px]">
                          {liveStateLabel(entry)}
                        </Badge>
                        {#if liveReadinessLabel(entry) !== "Already live" && liveReadinessLabel(entry) !== "Already scheduled" && liveReadinessLabel(entry) !== "Archived"}
                          <p class={`truncate text-muted-foreground ${tableSecondaryTextClass()}`}>{liveReadinessLabel(entry)}</p>
                        {:else if liveStateDetail(entry)}
                          <p class={`truncate text-muted-foreground ${tableSecondaryTextClass()}`}>{liveStateDetail(entry)}</p>
                        {/if}
                      </div>
                    {:else if column.key === "contribution"}
                      {#if contributionStateLabel(entry)}
                        <div class="min-w-0 max-w-full space-y-1">
                        <Badge variant={contributionStateVariant(resolvedContributionState(entry))} class="text-[10px]">
                          {contributionStateLabel(entry)}
                        </Badge>
                        {#if contributionColumnDetail(entry)}
                          <p class={`truncate text-muted-foreground ${tableSecondaryTextClass()}`}>{contributionColumnDetail(entry)}</p>
                        {/if}
                      </div>
                    {:else}
                        <span class="text-sm text-muted-foreground">—</span>
                      {/if}
                    {:else if column.key === "review"}
                      <div class="min-w-0 max-w-full space-y-1">
                        <Badge variant={reviewStateVariant(resolvedReviewState(entry))} class="text-[10px]">
                          {reviewStateLabel(entry)}
                        </Badge>
                        {#if reviewColumnDetail(entry)}
                          <p class={`truncate text-muted-foreground ${tableSecondaryTextClass()}`}>{reviewColumnDetail(entry)}</p>
                        {/if}
                      </div>
                    {:else if column.key === "language"}
                      <div class="min-w-0 max-w-full space-y-1">
                        <Badge variant="outline" class="text-[10px]">
                          {entry.locale.toUpperCase()}
                        </Badge>
                        <p class={`truncate text-muted-foreground ${tableSecondaryTextClass()}`}>{sessionLocaleLabel(entry.locale)}</p>
                        {#if languageColumnDetail(entry)}
                          <p class={`truncate text-muted-foreground ${tableSecondaryTextClass()}`}>{languageColumnDetail(entry)}</p>
                        {/if}
                      </div>
                    {:else if column.key === "translations"}
                      <div class="min-w-0 max-w-full space-y-1">
                        <Badge variant={translationHealthVariant(entry)} class="text-[10px]">
                          {translationCoverageLabel(entry)}
                        </Badge>
                        <div class="flex items-center gap-1">
                          <p class={`truncate text-muted-foreground ${tableSecondaryTextClass()}`}>{translationHealthSummary(entry)}</p>
                          {#if localizedDocumentCompatibilitySummary(entry)}
                            <Tooltip.Root>
                              <Tooltip.Trigger>
                                {#snippet child({ props })}
                                  <span class="inline-flex items-center text-amber-700" {...props}>
                                    <AlertCircle class="size-3.5" />
                                  </span>
                                {/snippet}
                              </Tooltip.Trigger>
                              <Tooltip.Content class="max-w-sm whitespace-normal break-words">
                                Extension compatibility: {localizedDocumentCompatibilitySummary(entry)}
                              </Tooltip.Content>
                            </Tooltip.Root>
                          {/if}
                        </div>
                      </div>
                    {:else if column.key === "activity"}
                      {#if activityLabel(entry)}
                        <div class="min-w-0 max-w-full space-y-1">
                        <Badge variant={entryMutationBlockedByLease(entry) ? "outline" : "secondary"} class="text-[10px]">
                          {activityLabel(entry)}
                        </Badge>
                        {#if activityDetail(entry)}
                          <p class={`truncate text-muted-foreground ${tableSecondaryTextClass()}`}>{activityDetail(entry)}</p>
                        {/if}
                      </div>
                    {:else}
                        <span class="text-sm text-muted-foreground">—</span>
                      {/if}
                    {:else if column.key === "views"}
                      <span class="flex items-center gap-1 text-xs text-muted-foreground">
                        <Eye class="size-3" />
                        {formatViewCount(getViewCount(entry))}
                      </span>
                    {:else if column.key === "updated"}
                      <span class="block overflow-hidden text-ellipsis whitespace-nowrap text-muted-foreground">
                        {formatDate(entry.updated_at)}
                      </span>
                    {/if}
                  </Table.Cell>
                {/each}
                <Table.Cell
                  class={`${tableBodyDensityClass()} ${tablePinnedCellClass("actions")} overflow-hidden`}
                  style={joinInlineStyles(entryTableResolvedColumnStyle(entryTableActionsColumnIndex), tablePinnedCellStyle("actions"))}
                  onclick={(e) => e.stopPropagation()}
                >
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
                        <DropdownMenu.Item onclick={() => openCreateTranslationDialog(entry)}>
                          <Plus class="size-4" />
                          <span>{localeActionLabel(entry)}</span>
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
                          <span>Reopen contribution</span>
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
          class="flex w-full items-start gap-4 rounded-lg border px-4 py-3 text-left transition-colors hover:bg-muted/50"
          onclick={() =>
            navigate(`/content/${collectionName}/${entry.id}`)}
        >
          <div class="min-w-0 flex-1">
            <p class="font-medium">{getEntryTitle(entry)}</p>
            {#if resolvedListSecondaryField}
              {#if columnTextValue(entry, `field:${resolvedListSecondaryField}`)}
                <p class="mt-1 truncate text-sm text-muted-foreground">
                  {columnTextValue(entry, `field:${resolvedListSecondaryField}`)}
                </p>
              {/if}
            {/if}
            <div class="mt-2 space-y-1 text-xs text-muted-foreground">
              {#each resolvedListVisibleFields as fieldKey}
                {#if columnTextLine(entry, fieldKey)}
                  <TooltipText tag="p" class="truncate" text={columnTextLine(entry, fieldKey)} />
                {/if}
              {/each}
              {#if localizedDocumentCompatibilitySummary(entry)}
                <div class="flex items-center gap-1">
                  <span>Compatibility warning</span>
                  <Tooltip.Root>
                    <Tooltip.Trigger>
                      {#snippet child({ props })}
                        <span {...props}>
                          <AlertCircle class="size-3.5 text-amber-700" />
                        </span>
                      {/snippet}
                    </Tooltip.Trigger>
                    <Tooltip.Content class="max-w-sm whitespace-normal break-words">
                      Extension compatibility: {localizedDocumentCompatibilitySummary(entry)}
                    </Tooltip.Content>
                  </Tooltip.Root>
                </div>
              {/if}
            </div>
          </div>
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
          {#if resolvedGridSecondaryField}
            {#if columnTextValue(entry, `field:${resolvedGridSecondaryField}`)}
              <p class="mb-2 truncate text-sm text-muted-foreground">
                {columnTextValue(entry, `field:${resolvedGridSecondaryField}`)}
              </p>
            {/if}
          {/if}
          <div class="space-y-1">
            {#each resolvedGridVisibleFields as fieldKey}
              {#if columnTextLine(entry, fieldKey)}
                <TooltipText tag="p" class="truncate text-xs text-muted-foreground" text={columnTextLine(entry, fieldKey)} />
              {/if}
            {/each}
            {#if localizedDocumentCompatibilitySummary(entry)}
              <div class="flex items-center gap-1 text-xs text-muted-foreground">
                <span>Compatibility warning</span>
                <Tooltip.Root>
                  <Tooltip.Trigger>
                    {#snippet child({ props })}
                      <span {...props}>
                        <AlertCircle class="size-3.5 text-amber-700" />
                      </span>
                    {/snippet}
                  </Tooltip.Trigger>
                  <Tooltip.Content class="max-w-sm whitespace-normal break-words">
                    Extension compatibility: {localizedDocumentCompatibilitySummary(entry)}
                  </Tooltip.Content>
                </Tooltip.Root>
              </div>
            {/if}
          </div>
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
          <Select.Root type="single" value={resolvedKanbanGroupField} onValueChange={(v) => { if (v) setUserKanbanGroupField(v as KanbanGroupKey); }}>
            <Select.Trigger class="h-7 w-32 text-xs">
              {kanbanGroupableFields.find((f) => f.name === resolvedKanbanGroupField)?.label ?? resolvedKanbanGroupField}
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
                    resolvedKanbanGroupField === "review_state" && column !== "_other"
                      ? reviewStateVariant(column as EntryReviewState["status"])
                      : resolvedKanbanGroupField === "contribution_state" && column !== "_other"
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
                    : resolvedKanbanGroupField === "review_state"
                      ? reviewStateOptionLabel(column as EntryReviewState["status"])
                      : resolvedKanbanGroupField === "contribution_state"
                        ? CONTRIBUTION_STATE_OPTIONS.find((state) => state.value === column)?.label ?? column
                        : resolvedKanbanGroupField.startsWith("field:")
                          ? column
                          : collectionStatusLabel(column)}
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
                    <div class="flex items-start justify-between gap-2">
                      <div class="min-w-0 flex-1">
                        <p class="break-words text-sm font-medium leading-5">{getEntryTitle(entry)}</p>
                        {#if kanbanSecondaryText(entry)}
                          <p class="mt-1 truncate text-xs text-muted-foreground">
                            {kanbanSecondaryText(entry)}
                          </p>
                        {/if}
                      </div>
                      {#if localizedDocumentCompatibilitySummary(entry)}
                        <Tooltip.Root>
                          <Tooltip.Trigger>
                            {#snippet child({ props })}
                              <span
                                {...props}
                                class="shrink-0 text-amber-700"
                              >
                                <AlertCircle class="size-3.5" />
                              </span>
                            {/snippet}
                          </Tooltip.Trigger>
                          <Tooltip.Content class="max-w-sm whitespace-normal break-words">
                            Extension compatibility: {localizedDocumentCompatibilitySummary(entry)}
                          </Tooltip.Content>
                        </Tooltip.Root>
                      {/if}
                    </div>

                    <div class="mt-3 flex items-center gap-2 text-[10px] text-muted-foreground">
                      {#if dateFieldValue(entry, resolvedKanbanDateField)}
                        <span>{dateFieldLabel(resolvedKanbanDateField)} {dateFieldValue(entry, resolvedKanbanDateField)}</span>
                      {/if}
                      {#if localizationActive}
                        <span>• {entry.locale.toUpperCase()}</span>
                      {/if}
                    </div>

                    {#if kanbanBadgeSignals(entry).length > 0}
                      <div class="mt-3 flex flex-wrap gap-1.5">
                        {#each kanbanBadgeSignals(entry) as signal}
                          <Badge variant={signal.variant} class="text-[9px]">
                            {signal.label}
                          </Badge>
                        {/each}
                      </div>
                    {/if}

                    {#if kanbanStatusLine(entry)}
                      <p class="mt-3 text-[11px] text-muted-foreground">
                        {kanbanStatusLine(entry)}
                      </p>
                    {/if}

                    {#if kanbanReviewLine(entry)}
                      <p class="mt-3 text-[11px] text-muted-foreground">
                        {kanbanReviewLine(entry)}
                      </p>
                    {/if}

                    {#if kanbanSupportingDetail(entry)}
                      <p class="mt-3 text-[11px] text-muted-foreground">
                        {kanbanSupportingDetail(entry)}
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
          <Select.Root type="single" value={resolvedCalendarDateField} onValueChange={(v) => { if (v) setUserCalendarDateField(v as DateFieldKey); }}>
            <Select.Trigger class="h-7 w-32 text-xs">
              {dateFieldLabel(resolvedCalendarDateField)}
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
                  <Tooltip.Root>
                    <Tooltip.Trigger>
                      {#snippet child({ props })}
                        <button
                          {...props}
                          class="rounded p-0.5 text-muted-foreground/30 hover:text-primary"
                          onclick={() => navigate(`/content/${collectionName}/new`)}
                        >
                          <Plus class="size-3" />
                        </button>
                      {/snippet}
                    </Tooltip.Trigger>
                    <Tooltip.Content>{canCreateEntries ? "Create entry on this date" : "Submit contribution"}</Tooltip.Content>
                  </Tooltip.Root>
                {/if}
              </div>
              <div class="mt-0.5 space-y-0.5">
                {#each day.entries.slice(0, 3) as entry}
                  <Tooltip.Root>
                    <Tooltip.Trigger>
                      {#snippet child({ props })}
                        <button
                          {...props}
                          class="flex w-full items-center gap-1 truncate rounded px-1 py-0.5 text-left text-[10px] transition-colors hover:bg-accent {entry.status === 'published' ? 'bg-primary/10 text-primary' : entry.status === 'draft' ? 'bg-muted text-muted-foreground' : 'bg-muted/50 text-muted-foreground/70'} {entryMutationBlockedByLease(entry) ? 'ring-1 ring-amber-300 dark:ring-amber-700' : entryEditingByCurrentUser(entry) ? 'ring-1 ring-sky-300 dark:ring-sky-700' : ''}"
                          onclick={() => navigate(`/content/${collectionName}/${entry.id}`)}
                        >
                          {#if entryMutationBlockedByLease(entry)}
                            <Lock class="size-2.5 shrink-0" />
                          {:else if entryEditingByCurrentUser(entry)}
                            <Pencil class="size-2.5 shrink-0" />
                          {/if}
                          <span class="truncate">{getEntryTitle(entry)}</span>
                        </button>
                      {/snippet}
                    </Tooltip.Trigger>
                    <Tooltip.Content side="right" class="w-72 max-w-none whitespace-normal">
                      <div class="space-y-3">
                        <div class="space-y-1">
                          <p class="text-sm font-medium text-background">{getEntryTitle(entry)}</p>
                          {#if titleColumnSecondary(entry)}
                            <p class="text-xs text-background/80">{titleColumnSecondary(entry)}</p>
                          {/if}
                        </div>
                        <div class="flex flex-wrap gap-1.5">
                          <Badge variant={statusVariant(entry.status)} class={`text-[10px] ${tooltipBadgeClass(statusVariant(entry.status))}`}>
                            {collectionStatusLabel(entry.status)}
                          </Badge>
                          {#if activityLabel(entry)}
                            <Badge
                              variant={entryMutationBlockedByLease(entry) ? "outline" : "secondary"}
                              class={`text-[10px] ${tooltipBadgeClass(entryMutationBlockedByLease(entry) ? "outline" : "secondary")}`}
                            >
                              {activityLabel(entry)}
                            </Badge>
                          {/if}
                        </div>
                        <div class="space-y-1 text-xs text-background/80">
                          {#if dateFieldValue(entry, resolvedCalendarDateField)}
                            <p>{dateFieldLabel(resolvedCalendarDateField)} {dateFieldValue(entry, resolvedCalendarDateField)}</p>
                          {/if}
                          {#if calendarEntryPreviewSummary(entry)}
                            <p>{calendarEntryPreviewSummary(entry)}</p>
                          {/if}
                          {#if localizedDocumentCompatibilitySummary(entry)}
                            <p class="text-amber-200">Compatibility: {localizedDocumentCompatibilitySummary(entry)}</p>
                          {/if}
                        </div>
                      </div>
                    </Tooltip.Content>
                  </Tooltip.Root>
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
  <Dialog.Content class="sm:max-w-3xl">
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

<Dialog.Root bind:open={showCreateTranslationDialog}>
  <Dialog.Content class="sm:max-w-lg">
    <Dialog.Header>
      <Dialog.Title>Create translation</Dialog.Title>
      <Dialog.Description>
        Choose which missing locale to create for this entry.
      </Dialog.Description>
    </Dialog.Header>
    <div class="space-y-4">
      {#if pendingTranslationEntry}
        <div class="rounded-md border bg-muted/40 px-3 py-2 text-sm">
          <p class="font-medium text-foreground">{getEntryTitle(pendingTranslationEntry)}</p>
          <p class="text-xs text-muted-foreground">
            {pendingTranslationEntry.slug || pendingTranslationEntry.id}
          </p>
        </div>
      {/if}

      <div class="space-y-2">
        <span class="text-sm font-medium">Locale</span>
        <Select.Root
          type="single"
          value={pendingTranslationLocale}
          onValueChange={(value) => {
            if (!value) return;
            pendingTranslationLocale = value;
          }}
        >
          <Select.Trigger>
            {pendingTranslationLocale ? sessionLocaleLabel(pendingTranslationLocale) : "Select a locale"}
          </Select.Trigger>
          <Select.Content>
            {#each (pendingTranslationEntry ? missingLocales(pendingTranslationEntry) : []) as locale}
              <Select.Item value={locale}>
                {sessionLocaleLabel(locale)}
                <span class="ml-1 text-muted-foreground">({locale})</span>
              </Select.Item>
            {/each}
          </Select.Content>
        </Select.Root>
      </div>
    </div>
    <Dialog.Footer>
      <Button variant="outline" onclick={closeCreateTranslationDialog} disabled={creatingTranslation}>
        Cancel
      </Button>
      <Button onclick={() => void confirmCreateTranslation()} disabled={creatingTranslation || !pendingTranslationLocale}>
        {#if creatingTranslation}
          <Loader2 class="mr-2 size-4 animate-spin" />
        {/if}
        Create translation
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
  <Dialog.Content class="sm:max-w-lg">
    <Dialog.Header>
      <Dialog.Title>View Settings</Dialog.Title>
      <Dialog.Description>
        {#if canManageCollectionDefaults}
          Configure your own layout or the collection defaults.
        {:else}
          Configure how each view works for you in this collection.
        {/if}
      </Dialog.Description>
    </Dialog.Header>

    {#snippet generalSettings(mode: "personal" | "collection")}
      <div class="space-y-4">
        <div class="flex items-center justify-between gap-3">
          <div>
            <p class="text-sm font-medium">{mode === "personal" ? "General" : "Collection general"}</p>
            <p class="text-xs text-muted-foreground">
              Choose the main field, default view, and the views available in this collection.
            </p>
          </div>
          {#if mode === "personal"}
            <Button
              variant="ghost"
              size="sm"
              class="h-7 px-2 text-xs"
              onclick={resetUserViewPreference}
              disabled={!hasUserViewOverride || loadingViewPreference}
            >
              {loadingViewPreference ? "Loading..." : "Reset my view"}
            </Button>
          {:else}
            <Button
              variant="ghost"
              size="sm"
              class="h-7 px-2 text-xs"
              onclick={resetCollectionViewDefaults}
              disabled={savingCollectionViewConfig}
            >
              Reset to system
            </Button>
          {/if}
        </div>

        <div class="space-y-2">
          <span class="text-sm font-medium">Primary field</span>
          <Select.Root
            type="single"
            value={(mode === "personal"
              ? normalizedUserViewPreference.general?.primary_field
              : collectionViewDraft.general?.primary_field) || "__auto__"}
            onValueChange={(value) => {
              if (!value) return;
              if (mode === "personal") {
                setUserPrimaryField(value === "__auto__" ? "" : value);
              } else {
                setCollectionPrimaryField(value === "__auto__" ? "" : value);
              }
            }}
          >
            <Select.Trigger>
              {#if mode === "personal"}
                {normalizedUserViewPreference.general?.primary_field
                  ? (fieldDefinition(normalizedUserViewPreference.general.primary_field)?.label || humanizeFieldName(normalizedUserViewPreference.general.primary_field))
                  : `Automatic (${automaticPrimaryFieldLabel})`}
              {:else}
                {collectionViewDraft.general?.primary_field
                  ? (fieldDefinition(collectionViewDraft.general.primary_field)?.label || humanizeFieldName(collectionViewDraft.general.primary_field))
                  : `Automatic (${automaticPrimaryFieldLabel})`}
              {/if}
            </Select.Trigger>
            <Select.Content>
              <Select.Item value="__auto__">Automatic ({automaticPrimaryFieldLabel})</Select.Item>
              {#each schemaFields as field}
                <Select.Item value={field.name}>{field.label || humanizeFieldName(field.name)}</Select.Item>
              {/each}
            </Select.Content>
          </Select.Root>
        </div>

        <div class="space-y-2">
          <span class="text-sm font-medium">{mode === "personal" ? "Preferred view" : "Default view"}</span>
          <Select.Root
            type="single"
            value={(mode === "personal"
              ? (normalizedUserViewPreference.general?.preferred_view || viewMode)
              : (collectionViewDraft.general?.default_view || "table")) as string}
            onValueChange={(value) => {
              if (!value) return;
              if (mode === "personal") {
                setViewMode(value as ViewMode);
              } else {
                setCollectionDefaultView(value as ViewMode);
              }
            }}
          >
            <Select.Trigger>
              {VIEW_MODE_LABELS[(mode === "personal"
                ? ((normalizedUserViewPreference.general?.preferred_view || viewMode) as ViewMode)
                : ((collectionViewDraft.general?.default_view || "table") as ViewMode))]}
            </Select.Trigger>
            <Select.Content>
              {#each (mode === "personal"
                ? enabledViewModes
                : ((collectionViewDraft.general?.enabled_views ?? [...ALL_VIEW_MODES]) as ViewMode[])) as modeOption}
                <Select.Item value={modeOption}>{VIEW_MODE_LABELS[modeOption]}</Select.Item>
              {/each}
            </Select.Content>
          </Select.Root>
        </div>

        {#if mode === "collection"}
          <div class="space-y-3">
            <span class="text-sm font-medium">Available views</span>
            {#each ALL_VIEW_MODES as modeOption}
              <div class="flex items-center justify-between">
                <label for="collection-view-{modeOption}" class="text-sm">{VIEW_MODE_LABELS[modeOption]}</label>
                <Switch.Root
                  id="collection-view-{modeOption}"
                  checked={(collectionViewDraft.general?.enabled_views ?? [...ALL_VIEW_MODES]).includes(modeOption)}
                  onCheckedChange={(checked) => toggleCollectionEnabledView(modeOption, checked)}
                  disabled={(collectionViewDraft.general?.default_view ?? "table") === modeOption && (collectionViewDraft.general?.enabled_views ?? [...ALL_VIEW_MODES]).length === 1}
                />
              </div>
            {/each}
          </div>
        {/if}
      </div>
    {/snippet}

    {#snippet tableSettings(mode: "personal" | "collection")}
      <div class="space-y-4">
        <div class="flex items-center justify-between gap-3">
          <div>
            <p class="text-sm font-medium">Table columns</p>
            <p class="text-xs text-muted-foreground">
              Choose columns, reorder the visible ones, pin what should stay in view, and tune widths where needed.
            </p>
          </div>
          <Button
            variant="ghost"
            size="sm"
            class="h-7 px-2 text-xs"
            onclick={mode === "personal" ? resetUserTableColumnWidths : resetCollectionTableColumnWidths}
          >
            Reset widths
          </Button>
        </div>

        {#if mode === "personal"}
          <div class="space-y-4 rounded-md border p-3">
            <div class="space-y-2">
              <span class="text-sm font-medium">Admin table density</span>
              <p class="text-xs text-muted-foreground">Used for entry tables unless this collection has its own personal override.</p>
              <Select.Root
                type="single"
                value={globalTableDensity}
                onValueChange={(value) => {
                  if (!value || (value !== "compact" && value !== "default" && value !== "comfortable")) return;
                  setGlobalTableDensity(value);
                }}
              >
                <Select.Trigger>
                  {globalTableDensity === "compact"
                    ? "Compact"
                    : globalTableDensity === "comfortable"
                      ? "Comfortable"
                      : "Default"}
                </Select.Trigger>
                <Select.Content>
                  <Select.Item value="compact">Compact</Select.Item>
                  <Select.Item value="default">Default</Select.Item>
                  <Select.Item value="comfortable">Comfortable</Select.Item>
                </Select.Content>
              </Select.Root>
            </div>

            <div class="space-y-2">
              <span class="text-sm font-medium">This collection</span>
              <p class="text-xs text-muted-foreground">Override the global density only for this collection if you want a different scan rhythm here.</p>
              <Select.Root
                type="single"
                value={currentPersonalTableDensityOverride() || "__global__"}
                onValueChange={(value) => {
                  if (!value) return;
                  if (value === "__global__") {
                    setPersonalTableDensityOverride("");
                    return;
                  }
                  if (value !== "compact" && value !== "default" && value !== "comfortable") return;
                  setPersonalTableDensityOverride(value);
                }}
              >
                <Select.Trigger>
                  {currentPersonalTableDensityOverride() === "compact"
                    ? "Compact"
                    : currentPersonalTableDensityOverride() === "comfortable"
                      ? "Comfortable"
                      : currentPersonalTableDensityOverride() === "default"
                        ? "Default"
                        : `Use global (${globalTableDensity === "compact"
                          ? "Compact"
                          : globalTableDensity === "comfortable"
                            ? "Comfortable"
                            : "Default"})`}
                </Select.Trigger>
                <Select.Content>
                  <Select.Item value="__global__">Use global</Select.Item>
                  <Select.Item value="compact">Compact</Select.Item>
                  <Select.Item value="default">Default</Select.Item>
                  <Select.Item value="comfortable">Comfortable</Select.Item>
                </Select.Content>
              </Select.Root>
            </div>
          </div>
        {/if}

        {#each tableSettingsColumnsForMode(mode) as column}
          {@const isVisible = (mode === "personal"
            ? visibleTableColumnKeys
            : currentTableOrderForMode("collection")).includes(column.key)}
          {@const isPinned = currentPinnedColumnsForMode(mode).includes(column.key)}
          <div
            class={`space-y-2 rounded-md border p-3 transition-colors ${draggingTableSettingsColumn?.mode === mode && draggingTableSettingsColumn?.columnKey === column.key ? "border-primary/60 bg-primary/5 opacity-70" : ""}`}
            role="listitem"
            data-table-settings-row
            ondragover={(event) => allowTableSettingsDrop(mode, column.key, event)}
            ondragenter={(event) => allowTableSettingsDrop(mode, column.key, event)}
            ondrop={(event) => dropTableSettingsColumn(mode, column.key, event)}
          >
            <div class="flex items-start justify-between gap-3">
              <div class="flex min-w-0 items-start gap-2">
                <Tooltip.Root>
                  <Tooltip.Trigger>
                    {#snippet child({ props })}
                      <button
                        {...props}
                        type="button"
                        class={`mt-0.5 inline-flex size-7 shrink-0 items-center justify-center rounded-md border text-muted-foreground ${isVisible && column.key !== "title" ? "cursor-grab hover:bg-muted" : "cursor-not-allowed opacity-40"}`}
                        draggable={isVisible && column.key !== "title"}
                        ondragstart={(event) => beginTableSettingsDrag(mode, column.key, event)}
                        ondragend={endTableSettingsDrag}
                        disabled={!isVisible || column.key === "title"}
                        aria-label={isVisible && column.key !== "title" ? "Drag to reorder visible columns" : "Show this column to reorder it"}
                      >
                        <GripVertical class="size-4" />
                      </button>
                    {/snippet}
                  </Tooltip.Trigger>
                  <Tooltip.Content>{isVisible && column.key !== "title" ? "Drag to reorder visible columns" : "Show this column to reorder it"}</Tooltip.Content>
                </Tooltip.Root>
                <Tooltip.Root>
                  <Tooltip.Trigger>
                    {#snippet child({ props })}
                      <button
                        {...props}
                        type="button"
                        class={`mt-0.5 inline-flex size-7 shrink-0 items-center justify-center rounded-md border ${isPinned ? "border-primary bg-primary text-primary-foreground shadow-sm" : "text-muted-foreground hover:bg-muted"} ${!isVisible ? "cursor-not-allowed opacity-40" : ""}`}
                        aria-pressed={isPinned}
                        aria-label={isPinned ? "Unpin column" : "Pin column"}
                        onclick={() => togglePinnedTableColumn(mode, column.key, !isPinned)}
                        disabled={!isVisible}
                      >
                        <Pin class="size-4" />
                      </button>
                    {/snippet}
                  </Tooltip.Trigger>
                  <Tooltip.Content>{isPinned ? "Unpin column" : "Pin column"}</Tooltip.Content>
                </Tooltip.Root>
                <div class="min-w-0 space-y-1">
                  <div class="flex min-w-0 items-center gap-2">
                    <p class="truncate text-sm font-medium">{column.label}</p>
                    {#if isPinned}
                      <span class="shrink-0 rounded-full bg-primary/10 px-2 py-0.5 text-[10px] font-medium uppercase tracking-wide text-primary">
                        Pinned
                      </span>
                    {/if}
                  </div>
                  {#if column.description}
                    <p class="text-xs text-muted-foreground">{column.description}</p>
                  {/if}
                  {#if isVisible}
                    <div class="flex items-center gap-2 pt-1">
                      <span class="shrink-0 text-[11px] font-medium uppercase tracking-wide text-muted-foreground">Width</span>
                      <Input
                        type="number"
                        min="96"
                        max="720"
                        step="8"
                        class="h-8 w-24"
                        value={String(currentTableColumnWidthForMode(mode, column))}
                        onchange={(event) => setTableColumnWidth(mode, column.key, (event.currentTarget as HTMLInputElement).value)}
                      />
                      <Button
                        type="button"
                        variant="ghost"
                        size="sm"
                        class="h-8 px-2 text-xs"
                        disabled={!hasExplicitTableColumnWidthForMode(mode, column.key)}
                        onclick={() => clearTableColumnWidth(mode, column.key)}
                      >
                        Auto
                      </Button>
                    </div>
                  {/if}
                </div>
              </div>
              <Switch.Root
                checked={isVisible}
                onCheckedChange={(checked) =>
                  mode === "personal"
                    ? toggleTableColumn(column.key, checked)
                    : toggleCollectionDefaultColumn(column.key, checked)}
                disabled={column.alwaysVisible}
              />
            </div>
          </div>
        {/each}
      </div>
    {/snippet}

    {#snippet layoutSettings(view: "list" | "grid" | "kanban", mode: "personal" | "collection")}
      <div class="space-y-4">
        <div>
          <p class="text-sm font-medium">{VIEW_MODE_LABELS[view]} layout</p>
          <p class="text-xs text-muted-foreground">
            Choose the secondary field and which entry details appear in this view.
          </p>
        </div>

        <div class="space-y-2">
          <span class="text-sm font-medium">Secondary field</span>
          <Select.Root
            type="single"
            value={(mode === "personal"
              ? (view === "list" ? normalizedUserViewPreference.list?.secondary_field : view === "grid" ? normalizedUserViewPreference.grid?.secondary_field : normalizedUserViewPreference.kanban?.secondary_field)
              : (view === "list" ? collectionViewDraft.list?.secondary_field : view === "grid" ? collectionViewDraft.grid?.secondary_field : collectionViewDraft.kanban?.secondary_field)) || "__auto__"}
            onValueChange={(value) => {
              if (!value) return;
              if (mode === "personal") {
                setUserSecondaryField(view, value === "__auto__" ? "" : value);
              } else {
                setCollectionSecondaryField(view, value === "__auto__" ? "" : value);
              }
            }}
          >
            <Select.Trigger>
              {#if mode === "personal"}
                {(view === "list" ? normalizedUserViewPreference.list?.secondary_field : view === "grid" ? normalizedUserViewPreference.grid?.secondary_field : normalizedUserViewPreference.kanban?.secondary_field)
                  ? (fieldDefinition((view === "list" ? normalizedUserViewPreference.list?.secondary_field : view === "grid" ? normalizedUserViewPreference.grid?.secondary_field : normalizedUserViewPreference.kanban?.secondary_field)!)?.label
                    || humanizeFieldName((view === "list" ? normalizedUserViewPreference.list?.secondary_field : view === "grid" ? normalizedUserViewPreference.grid?.secondary_field : normalizedUserViewPreference.kanban?.secondary_field)!))
                  : `Automatic (${fieldDefinition(resolveSecondaryFieldForView(view, normalizedCollectionViewSettings, normalizedUserViewPreference, schemaFields, resolvedPrimaryField))?.label || humanizeFieldName(resolveSecondaryFieldForView(view, normalizedCollectionViewSettings, normalizedUserViewPreference, schemaFields, resolvedPrimaryField))})`}
              {:else}
                {(view === "list" ? collectionViewDraft.list?.secondary_field : view === "grid" ? collectionViewDraft.grid?.secondary_field : collectionViewDraft.kanban?.secondary_field)
                  ? (fieldDefinition((view === "list" ? collectionViewDraft.list?.secondary_field : view === "grid" ? collectionViewDraft.grid?.secondary_field : collectionViewDraft.kanban?.secondary_field)!)?.label
                    || humanizeFieldName((view === "list" ? collectionViewDraft.list?.secondary_field : view === "grid" ? collectionViewDraft.grid?.secondary_field : collectionViewDraft.kanban?.secondary_field)!))
                  : `Automatic (${fieldDefinition(resolveSecondaryPreviewField(schemaFields, resolveConfiguredPrimaryField(collectionViewDraft.general?.primary_field ?? "", schemaFields) ?? automaticPrimaryField))?.label || humanizeFieldName(resolveSecondaryPreviewField(schemaFields, resolveConfiguredPrimaryField(collectionViewDraft.general?.primary_field ?? "", schemaFields) ?? automaticPrimaryField))})`}
              {/if}
            </Select.Trigger>
            <Select.Content>
              <Select.Item value="__auto__">Automatic</Select.Item>
              {#each schemaFields as field}
                <Select.Item value={field.name}>{field.label || humanizeFieldName(field.name)}</Select.Item>
              {/each}
            </Select.Content>
          </Select.Root>
        </div>

        <div class="space-y-3">
          <span class="text-sm font-medium">Visible details</span>
          {#each configurableViewFields as column}
            <div class="flex items-start justify-between gap-3">
              <div class="space-y-1">
              <p class="text-sm font-medium">{column.label}</p>
              {#if column.description}
                <p class="text-xs text-muted-foreground">{column.description}</p>
              {/if}
              </div>
              <Switch.Root
                checked={(mode === "personal"
                  ? (view === "list"
                    ? resolvedListVisibleFields.some((item) => item === column.key)
                    : view === "grid"
                      ? resolvedGridVisibleFields.some((item) => item === column.key)
                      : resolvedKanbanVisibleFields.some((item) => item === column.key))
                  : (view === "list"
                    ? (collectionViewDraft.list?.visible_fields ?? []).some((item) => item === column.key)
                    : view === "grid"
                      ? (collectionViewDraft.grid?.visible_fields ?? []).some((item) => item === column.key)
                      : (collectionViewDraft.kanban?.visible_fields ?? []).some((item) => item === column.key)))}
                onCheckedChange={(checked) =>
                  mode === "personal"
                    ? updateUserVisibleFields(view, column.key, checked)
                    : toggleCollectionVisibleFields(view, column.key, checked)}
              />
            </div>
          {/each}
        </div>

        {#if view === "kanban"}
          <div class="space-y-2">
            <span class="text-sm font-medium">Group by</span>
            <Select.Root
              type="single"
              value={mode === "personal" ? resolvedKanbanGroupField : (collectionViewDraft.kanban?.group_by || "status")}
              onValueChange={(value) => {
                if (!value) return;
                if (mode === "personal") setUserKanbanGroupField(value as KanbanGroupKey);
                else setCollectionKanbanGroupField(value as KanbanGroupKey);
              }}
            >
              <Select.Trigger>
                {kanbanGroupableFields.find((field) => field.name === (mode === "personal" ? resolvedKanbanGroupField : (collectionViewDraft.kanban?.group_by || "status")))?.label
                  ?? (mode === "personal" ? resolvedKanbanGroupField : (collectionViewDraft.kanban?.group_by || "status"))}
              </Select.Trigger>
              <Select.Content>
                {#each kanbanGroupableFields as field}
                  <Select.Item value={field.name}>{field.label}</Select.Item>
                {/each}
              </Select.Content>
            </Select.Root>
          </div>

          <div class="space-y-2">
            <span class="text-sm font-medium">Date field</span>
            <Select.Root
              type="single"
              value={mode === "personal" ? resolvedKanbanDateField : ((collectionViewDraft.kanban?.date_field || dateFieldFallback(schemaFields)) as string)}
              onValueChange={(value) => {
                if (!value) return;
                if (mode === "personal") setUserKanbanDateField(value as DateFieldKey);
                else setCollectionDateField("kanban", value as DateFieldKey);
              }}
            >
              <Select.Trigger>{dateFieldLabel((mode === "personal" ? resolvedKanbanDateField : ((collectionViewDraft.kanban?.date_field || dateFieldFallback(schemaFields)) as DateFieldKey)))}</Select.Trigger>
              <Select.Content>
                {#each dateFields as field}
                  <Select.Item value={field.name}>{field.label}</Select.Item>
                {/each}
              </Select.Content>
            </Select.Root>
          </div>
        {/if}
      </div>
    {/snippet}

    {#snippet calendarSettings(mode: "personal" | "collection")}
      <div class="space-y-4">
        <div>
          <p class="text-sm font-medium">Calendar layout</p>
          <p class="text-xs text-muted-foreground">Choose which date field places entries on the calendar.</p>
        </div>
        <div class="space-y-2">
          <span class="text-sm font-medium">Date field</span>
          <Select.Root
            type="single"
            value={mode === "personal" ? resolvedCalendarDateField : ((collectionViewDraft.calendar?.date_field || dateFieldFallback(schemaFields)) as string)}
            onValueChange={(value) => {
              if (!value) return;
              if (mode === "personal") setUserCalendarDateField(value as DateFieldKey);
              else setCollectionDateField("calendar", value as DateFieldKey);
            }}
          >
            <Select.Trigger>{dateFieldLabel((mode === "personal" ? resolvedCalendarDateField : ((collectionViewDraft.calendar?.date_field || dateFieldFallback(schemaFields)) as DateFieldKey)))}</Select.Trigger>
            <Select.Content>
              {#each dateFields as field}
                <Select.Item value={field.name}>{field.label}</Select.Item>
              {/each}
            </Select.Content>
          </Select.Root>
        </div>
      </div>
    {/snippet}

    {#snippet perViewTabs(mode: "personal" | "collection")}
      {@const tabs = availableLayoutTabs(mode)}
      <Tabs.Root value={mode === "personal" ? personalLayoutTab : collectionLayoutTab} onValueChange={(value) => {
        if (mode === "personal") personalLayoutTab = value as LayoutSettingsTab;
        else collectionLayoutTab = value as LayoutSettingsTab;
      }}>
        <Tabs.List class="flex flex-wrap gap-1">
          {#each tabs as tab}
            <Tabs.Trigger value={tab}>{layoutSettingsTabLabel(tab)}</Tabs.Trigger>
          {/each}
        </Tabs.List>
        {#if tabs.includes("general")}
          <Tabs.Content value="general" class="mt-4">
            {@render generalSettings(mode)}
          </Tabs.Content>
        {/if}
        {#if tabs.includes("table")}
          <Tabs.Content value="table" class="mt-4">
            {@render tableSettings(mode)}
          </Tabs.Content>
        {/if}
        {#if tabs.includes("list")}
          <Tabs.Content value="list" class="mt-4">
            {@render layoutSettings("list", mode)}
          </Tabs.Content>
        {/if}
        {#if tabs.includes("grid")}
          <Tabs.Content value="grid" class="mt-4">
            {@render layoutSettings("grid", mode)}
          </Tabs.Content>
        {/if}
        {#if tabs.includes("kanban")}
          <Tabs.Content value="kanban" class="mt-4">
            {@render layoutSettings("kanban", mode)}
          </Tabs.Content>
        {/if}
        {#if tabs.includes("calendar")}
          <Tabs.Content value="calendar" class="mt-4">
            {@render calendarSettings(mode)}
          </Tabs.Content>
        {/if}
      </Tabs.Root>
    {/snippet}

    {#if canManageCollectionDefaults}
      <Tabs.Root value={viewSettingsTab} onValueChange={(value) => (viewSettingsTab = value)}>
        <Tabs.List class="grid w-full grid-cols-2">
          <Tabs.Trigger value="personal">My view</Tabs.Trigger>
          <Tabs.Trigger value="collection">Collection defaults</Tabs.Trigger>
        </Tabs.List>
        <Tabs.Content value="personal" class="mt-4">
          {@render perViewTabs("personal")}
        </Tabs.Content>
        <Tabs.Content value="collection" class="mt-4">
          {@render perViewTabs("collection")}
        </Tabs.Content>
      </Tabs.Root>
    {:else}
      <div class="mt-1">
        {@render perViewTabs("personal")}
      </div>
    {/if}

    <Dialog.Footer>
      <Button variant="outline" onclick={closeViewConfig}>
        {canManageCollectionDefaults ? "Cancel" : "Close"}
      </Button>
      {#if canManageCollectionDefaults}
        <Button onclick={saveCollectionViewSettings} disabled={savingCollectionViewConfig}>
          {savingCollectionViewConfig ? "Saving..." : "Save collection defaults"}
        </Button>
      {/if}
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>
