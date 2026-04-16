<script lang="ts">
  import type { CollectionField } from "$lib/api/spaces";
  import type { ExtensionBlockType, ExtensionSettingField } from "$lib/api/extensions";
  import type { ReviewThread, ReviewThreadAnchor } from "$lib/api/content";
  import type { PresenceUser, DocumentSessionState } from "$lib/api/collaboration";
  import { type DocumentCollabSession, type DocumentCollabSessionSnapshot } from "$lib/collaboration/document-collab";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import { Switch } from "$lib/components/ui/switch";
  import * as Select from "$lib/components/ui/select";
  import * as Card from "$lib/components/ui/card";
  import * as Avatar from "$lib/components/ui/avatar";
  import DocumentEditor from "$lib/components/editor/DocumentEditor.svelte";
  import EntryPreviewSurface from "$lib/components/entries/EntryPreviewSurface.svelte";
  import { Copy, GripVertical, Loader2, MessageSquareText, Plus, Save, X } from "@lucide/svelte";
  import { normalizeDocumentValue } from "$lib/editor/document-schema";
  import {
    allowedBuiltinDocumentNodeDefinitions,
    builtinDocumentNodeLabel,
    builtinDocumentNodeSurfaceSummary,
    nonBuiltinAllowedNodeKeys,
  } from "$lib/editor/document-node-support";
  import {
    documentCompatibilityIssueLabel,
    documentCompatibilitySurfaceTitle,
    type DocumentCompatibilityIssue,
  } from "$lib/editor/document-compatibility";

  type BadgeVariant = "default" | "secondary" | "outline";
  type Direction = "ltr" | "rtl";
  type FocusSelection = { from: number; to: number; requestKey: string } | null;
  type SelectionReplacement = { from: number; to: number; text: string; expectedQuote?: string; requestKey: string } | null;
  type ReviewAnchorMarker = {
    id: string;
    from: number;
    to: number;
    status: "open" | "resolved";
    suggestionState?: "pending" | "applied";
    active?: boolean;
    quote?: string;
  };

  let {
    visibleFields = [],
    totalSchemaFieldCount = 0,
    collectionName = "",
    collectionLabel = "",
    formData = {},
    status = "draft",
    liveState = "",
    previewSlug = "",
    previewLocale = "",
    defaultLocale = "",
    extensionBlockTypes = [],
    localizationActive = false,
    collectionLocalized = false,
    currentLocale = "",
    getLocaleLabel,
    compareFocusedField = "",
    highlightedField = "",
    selectedReviewField = "",
    canReviewEntries = false,
    canApproveEntries = false,
    isNew = false,
    canUseSourceMode = false,
    documentEditingMode = "visual",
    inlinePreviewOpen = false,
    splitPreviewOpen = false,
    hasLiveBaseline = false,
    liveCompareLoading = false,
    canEditCurrentEntry = false,
    canResolveReviewThreads = false,
    sourceErrors = {},
    documentReviewFocus = {},
    documentSuggestionApplications = {},
    documentReviewSelections = {},
    fieldReadOnly,
    fieldScopeVariant,
    fieldScopeLabel,
    fieldAccessLabel,
    fieldAccessVariant,
    fieldOpenThreadCount,
    fieldResolvedThreadCount,
    openFieldReview,
    fieldInputDirection,
    setField,
    isDocumentField,
    sourceDraftReadyToCommit,
    sourceDraftNeedsRecovery,
    sourceDraftDirty,
    commitSourceDraft,
    resetSourceDraftToLive,
    openDraftToLiveCompare,
    documentRuntimeSession,
    documentRuntimeStatusTone,
    documentRuntimeStatusLabel,
    documentRuntimeRecoveredLocally,
    fieldAnchoredOpenThreads,
    documentTransport = "",
    documentRuntimeStateForField,
    documentRuntimeStatusMessage,
    fieldDocumentSourceCompatibilitySummary,
    fieldDocumentSourceCompatibilityIssues,
    sourceDraftValue,
    updateSourceDraft,
    touchDocumentPresenceField,
    setDocumentField,
    syncSourceDraft,
    updateDocumentReviewSelection,
    handleSuggestionApplyResult,
    handleDocumentReviewAnchorClick,
    editorAllowedBlocks,
    fieldReviewAnchors,
    documentFieldHtml,
    documentFieldCollaborators,
    documentFieldIsActiveSession,
    documentFieldLocale,
    documentFieldCoordinationHint,
    documentSessionStateForField,
    documentSessionLoadingField,
    documentSessionSyncing,
    documentSessionHasUnsyncedLocalChanges,
    pendingDocumentSessionStateForField,
    collaboratorCountByActivity,
    collaboratorInitials,
    collaboratorScopeLabel,
    collaboratorActivityLabel,
    documentSessionUpdatedLabel,
    documentCollaborationStateForField,
    documentFieldRecoveryAvailable,
    documentFieldRecoveryRecommended,
    requestSharedDraftReset,
    documentRuntimeUsesFallback,
    inspectPersistedSharedDraft,
    documentFieldRecoveryMessage,
    acceptRemoteDocumentSession,
    dismissRemoteDocumentSession,
    documentSessionSyncError,
    fieldAnchoredOpenThreadCount,
    fieldPendingSuggestionCount,
    fieldAppliedSuggestionCount,
    nextAnchoredReviewThread,
    moveFieldReviewAnchor,
    activeAnchoredReviewThreadIndex,
    fieldAnchoredThreadLabel,
    canApplyReviewSuggestion,
    applyReviewSuggestion,
    applyAndResolveReviewSuggestion,
    resolveReviewThread,
    rejectReviewSuggestion,
    markSuggestionPending,
    focusReviewThread,
    fieldDocumentCompatibilityIssues,
    fieldDocumentCompatibilitySummary,
    fieldDocumentReadOnlyCompatibilitySummary,
    fieldDocumentReadOnlyCompatibilityIssues,
    fieldJsonValue,
    relationValues,
    relationAllowsMultiple,
    openRelationPicker,
    openAssetPicker,
    customFieldInputKind,
    customFieldPlaceholder,
    customFieldNumberLimit,
    customFieldConfigFields,
    onOpenSchemaBuilder,
  }: {
    visibleFields?: CollectionField[];
    totalSchemaFieldCount?: number;
    collectionName?: string;
    collectionLabel?: string;
    formData?: Record<string, unknown>;
    status?: string;
    liveState?: string;
    previewSlug?: string;
    previewLocale?: string;
    defaultLocale?: string;
    extensionBlockTypes?: ExtensionBlockType[];
    localizationActive?: boolean;
    collectionLocalized?: boolean;
    currentLocale?: string;
    getLocaleLabel?: (code: string) => string;
    compareFocusedField?: string;
    highlightedField?: string;
    selectedReviewField?: string;
    canReviewEntries?: boolean;
    canApproveEntries?: boolean;
    isNew?: boolean;
    canUseSourceMode?: boolean;
    documentEditingMode?: "visual" | "source";
    inlinePreviewOpen?: boolean;
    splitPreviewOpen?: boolean;
    hasLiveBaseline?: boolean;
    liveCompareLoading?: boolean;
    canEditCurrentEntry?: boolean;
    canResolveReviewThreads?: boolean;
    sourceErrors?: Record<string, string>;
    documentReviewFocus?: Record<string, FocusSelection>;
    documentSuggestionApplications?: Record<string, SelectionReplacement>;
    documentReviewSelections?: Record<string, { field_name: string; locale?: string; anchor: ReviewThreadAnchor } | null>;
    fieldReadOnly?: (field: CollectionField) => boolean;
    fieldScopeVariant?: (field: CollectionField) => BadgeVariant;
    fieldScopeLabel?: (field: CollectionField) => string;
    fieldAccessLabel?: (field: CollectionField) => string | null;
    fieldAccessVariant?: (field: CollectionField) => "outline" | "secondary";
    fieldOpenThreadCount?: (fieldName: string) => number;
    fieldResolvedThreadCount?: (fieldName: string) => number;
    openFieldReview?: (fieldName: string) => void;
    fieldInputDirection?: (field: CollectionField) => Direction;
    setField?: (fieldName: string, value: unknown) => void;
    isDocumentField?: (field: CollectionField) => boolean;
    sourceDraftReadyToCommit?: (field: CollectionField) => boolean;
    sourceDraftNeedsRecovery?: (field: CollectionField) => boolean;
    sourceDraftDirty?: (field: CollectionField) => boolean;
    commitSourceDraft?: (field: CollectionField) => void;
    resetSourceDraftToLive?: (field: CollectionField) => void;
    openDraftToLiveCompare?: (fieldName?: string) => Promise<void> | void;
    documentRuntimeSession?: (field: CollectionField) => DocumentCollabSession | null;
    documentRuntimeStatusTone?: (fieldName: string) => BadgeVariant;
    documentRuntimeStatusLabel?: (fieldName: string) => string;
    documentRuntimeRecoveredLocally?: (fieldName: string) => boolean;
    fieldAnchoredOpenThreads?: (fieldName: string) => ReviewThread[];
    documentTransport?: string;
    documentRuntimeStateForField?: (fieldName: string) => DocumentCollabSessionSnapshot | null;
    documentRuntimeStatusMessage?: (fieldName: string) => string;
    fieldDocumentSourceCompatibilitySummary?: (field: CollectionField) => string | null;
    fieldDocumentSourceCompatibilityIssues?: (field: CollectionField) => DocumentCompatibilityIssue[];
    sourceDraftValue?: (field: CollectionField) => string;
    updateSourceDraft?: (field: CollectionField, value: string) => void;
    touchDocumentPresenceField?: (fieldName: string) => void;
    setDocumentField?: (field: CollectionField, value: unknown, options?: { skipSharedDraftSave?: boolean }) => void;
    syncSourceDraft?: (fieldName: string, value: unknown) => void;
    updateDocumentReviewSelection?: (field: CollectionField, selection: ReviewThreadAnchor | null) => void;
    handleSuggestionApplyResult?: (fieldName: string, result: { requestKey: string; success: boolean; message?: string }) => void;
    handleDocumentReviewAnchorClick?: (fieldName: string, threadId: string) => void;
    editorAllowedBlocks?: (field: CollectionField) => string[] | undefined;
    fieldReviewAnchors?: (fieldName: string) => ReviewAnchorMarker[];
    documentFieldHtml?: (field: CollectionField) => string;
    documentFieldCollaborators?: (fieldName: string) => PresenceUser[];
    documentFieldIsActiveSession?: (fieldName: string) => boolean;
    documentFieldLocale?: (field: CollectionField) => string;
    documentFieldCoordinationHint?: (fieldName: string) => string | null;
    documentSessionStateForField?: (fieldName: string) => DocumentSessionState | null;
    documentSessionLoadingField?: (fieldName: string) => boolean;
    documentSessionSyncing?: (fieldName: string) => boolean;
    documentSessionHasUnsyncedLocalChanges?: (fieldName: string) => boolean;
    pendingDocumentSessionStateForField?: (fieldName: string) => DocumentSessionState | null;
    collaboratorCountByActivity?: (users: PresenceUser[], kind: string) => number;
    collaboratorInitials?: (user: PresenceUser) => string;
    collaboratorScopeLabel?: (user: PresenceUser) => string;
    collaboratorActivityLabel?: (user: PresenceUser) => string;
    documentSessionUpdatedLabel?: (state: DocumentSessionState | null | undefined) => string;
    documentCollaborationStateForField?: (fieldName: string) => { diverged_from_entry?: boolean } | null;
    documentFieldRecoveryAvailable?: (fieldName: string) => boolean;
    documentFieldRecoveryRecommended?: (fieldName: string) => boolean;
    requestSharedDraftReset?: (field: CollectionField) => void;
    documentRuntimeUsesFallback?: (fieldName: string) => boolean;
    inspectPersistedSharedDraft?: (field: CollectionField) => Promise<void> | void;
    documentFieldRecoveryMessage?: (fieldName: string) => string;
    acceptRemoteDocumentSession?: (field: CollectionField) => void;
    dismissRemoteDocumentSession?: (fieldName: string) => void;
    documentSessionSyncError?: (fieldName: string) => string;
    fieldAnchoredOpenThreadCount?: (fieldName: string) => number;
    fieldPendingSuggestionCount?: (fieldName: string) => number;
    fieldAppliedSuggestionCount?: (fieldName: string) => number;
    nextAnchoredReviewThread?: (fieldName: string) => ReviewThread | null;
    moveFieldReviewAnchor?: (fieldName: string, offset: -1 | 1) => void;
    activeAnchoredReviewThreadIndex?: (fieldName: string) => number;
    fieldAnchoredThreadLabel?: (thread: ReviewThread) => string;
    canApplyReviewSuggestion?: (thread: ReviewThread) => boolean;
    applyReviewSuggestion?: (thread: ReviewThread) => void;
    applyAndResolveReviewSuggestion?: (thread: ReviewThread) => void;
    resolveReviewThread?: (threadId: string) => void;
    rejectReviewSuggestion?: (threadId: string) => void;
    markSuggestionPending?: (threadId: string) => void;
    focusReviewThread?: (thread: ReviewThread) => void;
    fieldDocumentCompatibilityIssues?: (field: CollectionField) => DocumentCompatibilityIssue[];
    fieldDocumentCompatibilitySummary?: (field: CollectionField) => string | null;
    fieldDocumentReadOnlyCompatibilitySummary?: (field: CollectionField) => string | null;
    fieldDocumentReadOnlyCompatibilityIssues?: (field: CollectionField) => DocumentCompatibilityIssue[];
    fieldJsonValue?: (field: CollectionField) => string;
    relationValues?: (field: CollectionField) => string[];
    relationAllowsMultiple?: (field: CollectionField) => boolean;
    openRelationPicker?: (field: CollectionField) => void;
    openAssetPicker?: (field: CollectionField) => void;
    customFieldInputKind?: (field: CollectionField) => string | null;
    customFieldPlaceholder?: (field: CollectionField) => string;
    customFieldNumberLimit?: (field: CollectionField) => number;
    customFieldConfigFields?: (field: CollectionField) => ExtensionSettingField[];
    onOpenSchemaBuilder?: () => void;
  } = $props();

  function issueLabels(issues: DocumentCompatibilityIssue[] | undefined): string[] {
    return (issues ?? []).map((issue) => documentCompatibilityIssueLabel(issue));
  }

  function trackedThreadTone(thread: ReviewThread | null | undefined): "default" | "secondary" | "outline" {
    if (!thread?.suggested_text?.trim()) return "outline";
    return thread.suggestion_applied_at ? "secondary" : "default";
  }

  function reviewActionLabel(thread: ReviewThread | null | undefined): string {
    if (!thread) return "Review thread";
    if (thread.suggested_text?.trim()) {
      return thread.suggestion_applied_at ? "Applied suggestion" : "Pending suggestion";
    }
    return "Comment thread";
  }
</script>

<div class="min-w-0">
  <Card.Root>
    <Card.Content class="space-y-5 pt-6">
      {#if localizationActive}
        <div class="rounded-lg border bg-muted/20 p-3 text-xs text-muted-foreground">
          You are editing the <span class="font-medium text-foreground">{getLocaleLabel?.(currentLocale) ?? currentLocale}</span> translation.
          Localized fields can vary by language. Shared fields stay synchronized from the default locale.
        </div>
      {:else if collectionLocalized}
        <div class="rounded-lg border border-dashed p-3 text-xs text-muted-foreground">
          This collection preserves localization settings, but space-level localization is currently inactive. Entries are operating in single-language mode until localization is re-enabled.
        </div>
      {/if}

      {#each visibleFields as field}
        {@const readOnly = fieldReadOnly?.(field) ?? false}
        {@const allowedNodes = editorAllowedBlocks?.(field) ?? undefined}
        {@const allowedBuiltinNodes = allowedBuiltinDocumentNodeDefinitions(allowedNodes)}
        {@const allowedCustomNodes = nonBuiltinAllowedNodeKeys(allowedNodes)}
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
              <Badge variant={fieldScopeVariant?.(field) ?? "outline"} class="ml-2 text-[10px]">
                {fieldScopeLabel?.(field) ?? "Field"}
              </Badge>
              {#if fieldAccessLabel?.(field)}
                <Badge variant={fieldAccessVariant?.(field) ?? "outline"} class="ml-2 text-[10px]">
                  {fieldAccessLabel?.(field)}
                </Badge>
              {/if}
              {#if compareFocusedField === field.name}
                <Badge variant="default" class="ml-2 text-[10px]">
                  In review diff
                </Badge>
              {/if}
            </label>
            <div class="flex flex-wrap items-center gap-2">
              {#if (fieldOpenThreadCount?.(field.name) ?? 0) > 0}
                <Badge variant="secondary" class="text-[10px]">
                  {fieldOpenThreadCount?.(field.name) ?? 0} open
                </Badge>
              {/if}
              {#if (fieldResolvedThreadCount?.(field.name) ?? 0) > 0}
                <Badge variant="outline" class="text-[10px]">
                  {fieldResolvedThreadCount?.(field.name) ?? 0} resolved
                </Badge>
              {/if}
              {#if (canReviewEntries || canApproveEntries) && !isNew}
                <Button
                  variant={selectedReviewField === field.name ? "default" : "outline"}
                  size="sm"
                  class="h-7 px-2 text-[11px]"
                  onclick={() => openFieldReview?.(field.name)}
                >
                  <Copy class="mr-1 size-3" />
                  Review
                </Button>
              {/if}
            </div>
          </div>

          {#if localizationActive && field.localized}
            <p class="text-xs text-muted-foreground">
              Changes to this field apply only to the {getLocaleLabel?.(currentLocale) ?? currentLocale} translation.
            </p>
          {:else if localizationActive}
            <p class="text-xs text-muted-foreground">
              This field is shared across translations and follows the default locale.
            </p>
          {/if}
          {#if readOnly}
            <p class="text-xs text-muted-foreground">
              Your role can review this field but cannot edit it.
            </p>
          {/if}
          {#if isDocumentField?.(field) && allowedNodes && allowedNodes.length > 0}
            <div class="rounded-md border bg-muted/20 px-3 py-3 text-xs text-muted-foreground">
              <div class="flex flex-wrap items-center gap-2">
                <p class="font-medium text-foreground">Allowed nodes</p>
                <Badge variant="outline">
                  {allowedNodes.length} allowed
                </Badge>
              </div>
              <p class="mt-2 leading-5">
                Built-in nodes in this field are {builtinDocumentNodeSurfaceSummary().toLowerCase()}. Extension nodes still follow their own declared surface contracts.
              </p>
              <div class="mt-2 flex flex-wrap gap-2">
                {#each allowedBuiltinNodes as node}
                  <Badge variant="outline" class="text-[10px]">
                    {node.label}
                  </Badge>
                {/each}
                {#each allowedCustomNodes as nodeKey}
                  <Badge variant="secondary" class="text-[10px]">
                    {builtinDocumentNodeLabel(nodeKey)}
                  </Badge>
                {/each}
              </div>
            </div>
          {/if}

          {#if field.type === "text" || field.type === "email" || field.type === "url" || field.type === "slug"}
            <Input
              id="field-{field.name}"
              type={field.type === "email" ? "email" : field.type === "url" ? "url" : "text"}
              value={String(formData[field.name] ?? "")}
              oninput={(e) => setField?.(field.name, e.currentTarget.value)}
              placeholder={field.label}
              required={field.required}
              disabled={readOnly}
              dir={fieldInputDirection?.(field) ?? "ltr"}
              class={(fieldInputDirection?.(field) ?? "ltr") === "rtl" ? "text-right" : ""}
            />
            {#if field.type === "slug"}
              <p class="text-xs text-muted-foreground">
                Auto-generated from title. Edit to customize.
              </p>
            {/if}
          {:else if isDocumentField?.(field)}
            <div dir={fieldInputDirection?.(field) ?? "ltr"}>
              {#if canUseSourceMode && documentEditingMode === "source"}
                <div class="space-y-3">
                  <div class="rounded-md border bg-muted/20 px-3 py-3 text-xs">
                    <div class="flex flex-wrap items-start justify-between gap-3">
                      <div class="space-y-2">
                        <div class="flex flex-wrap items-center gap-2">
                          <p class="font-medium text-foreground">Source draft workspace</p>
                          {#if sourceDraftReadyToCommit?.(field)}
                            <Badge variant="outline">Ready to commit</Badge>
                          {:else if sourceErrors[field.name]}
                            <Badge variant="secondary">Invalid JSON</Badge>
                          {:else if sourceDraftNeedsRecovery?.(field)}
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
                          {:else if sourceDraftNeedsRecovery?.(field)}
                            The live draft changed while you were editing source locally. Review the newest draft, then commit or reset this buffer.
                          {:else if sourceDraftReadyToCommit?.(field)}
                            This valid JSON is local-only until you commit it into the live draft.
                          {:else if documentRuntimeSession?.(field)}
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
                            onclick={() => commitSourceDraft?.(field)}
                            disabled={!sourceDraftReadyToCommit?.(field)}
                          >
                            <Save class="mr-2 size-3.5" />
                            Commit JSON
                          </Button>
                          <Button
                            variant="outline"
                            size="sm"
                            onclick={() => resetSourceDraftToLive?.(field)}
                            disabled={!(sourceDraftDirty?.(field) || sourceErrors[field.name] || sourceDraftNeedsRecovery?.(field))}
                          >
                            <X class="mr-2 size-3.5" />
                            Reset to live
                          </Button>
                        {/if}
                        <Button variant="outline" size="sm" onclick={() => openFieldReview?.(field.name)}>
                          <MessageSquareText class="mr-2 size-3.5" />
                          Open review
                        </Button>
                        {#if hasLiveBaseline}
                          <Button
                            variant="outline"
                            size="sm"
                            onclick={() => void openDraftToLiveCompare?.(field.name)}
                            disabled={liveCompareLoading}
                          >
                            <Copy class="mr-2 size-3.5" />
                            Compare to live
                          </Button>
                        {/if}
                      </div>
                    </div>
                    <div class="mt-3 flex flex-wrap items-center gap-2">
                      {#if sourceDraftDirty?.(field)}
                        <Badge variant="outline">Local buffer diverged</Badge>
                      {/if}
                      {#if sourceDraftNeedsRecovery?.(field)}
                        <Badge variant="secondary">Refresh recommended</Badge>
                      {/if}
                      {#if documentRuntimeSession?.(field)}
                        <Badge variant={documentRuntimeStatusTone?.(field.name) ?? "outline"}>
                          {documentRuntimeStatusLabel?.(field.name) ?? ""}
                        </Badge>
                      {/if}
                      {#if documentRuntimeRecoveredLocally?.(field.name)}
                        <Badge variant="secondary">Local recovery restored</Badge>
                      {/if}
                      {#if (fieldAnchoredOpenThreads?.(field.name) ?? []).length > 0}
                        <Badge variant="outline">
                          {(fieldAnchoredOpenThreads?.(field.name) ?? []).length} anchored review thread{(fieldAnchoredOpenThreads?.(field.name) ?? []).length === 1 ? "" : "s"}
                        </Badge>
                      {/if}
                    </div>
                  </div>
                  {#if documentRuntimeSession?.(field)}
                    <div class={`rounded-md border px-3 py-3 text-xs ${documentRuntimeStateForField?.(field.name)?.status === "degraded" ? "border-amber-300/60 bg-amber-50 text-amber-950" : "bg-muted/20 text-muted-foreground"}`}>
                      <div class="flex flex-wrap items-center gap-2">
                        <p class="font-medium text-foreground">Live document runtime</p>
                        <Badge variant={documentRuntimeStatusTone?.(field.name) ?? "outline"}>
                          {documentRuntimeStatusLabel?.(field.name) ?? ""}
                        </Badge>
                        {#if documentTransport}
                          <Badge variant="outline">{documentTransport}</Badge>
                        {/if}
                      </div>
                      <p class="mt-2 leading-5">{documentRuntimeStatusMessage?.(field.name) ?? ""}</p>
                    </div>
                  {/if}
                  {#if fieldDocumentSourceCompatibilitySummary?.(field)}
                    <div class="rounded-md border border-amber-300/60 bg-amber-50 px-3 py-3 text-xs text-amber-950">
                      <div class="flex flex-wrap items-center gap-2">
                        <p class="font-medium">{documentCompatibilitySurfaceTitle("source_mode")}</p>
                        <Badge variant="outline">{fieldDocumentSourceCompatibilitySummary?.(field)}</Badge>
                      </div>
                      <p class="mt-2 leading-5 text-amber-900/90">
                        Partial and unsupported extension blocks stay editable through canonical JSON here, even when the visual editor keeps them read-only.
                      </p>
                      {#if issueLabels(fieldDocumentSourceCompatibilityIssues?.(field)).length > 0}
                        <div class="mt-2 flex flex-wrap gap-2">
                          {#each issueLabels(fieldDocumentSourceCompatibilityIssues?.(field)) as label}
                            <Badge variant="outline" class="text-[10px]">{label}</Badge>
                          {/each}
                        </div>
                      {/if}
                    </div>
                  {/if}
                  <textarea
                    id="field-{field.name}"
                    class={`min-h-[420px] w-full rounded-md border bg-background px-3 py-3 font-mono text-sm leading-6 shadow-sm focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring ${sourceErrors[field.name] ? "border-destructive focus-visible:ring-destructive" : "border-input"}`}
                    value={sourceDraftValue?.(field) ?? ""}
                    oninput={(event) => updateSourceDraft?.(field, event.currentTarget.value)}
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
                      {:else if sourceDraftReadyToCommit?.(field)}
                        This JSON is valid and ready to commit into the live draft.
                      {:else if documentRuntimeSession?.(field)}
                        Edit canonical JSON locally, then commit it into the live CRDT draft when you’re ready.
                      {:else}
                        Edit canonical JSON locally, then commit it into the persisted shared-draft fallback when you’re ready.
                      {/if}
                    </p>
                    {#if sourceErrors[field.name]}
                      <p class="font-medium text-destructive">{sourceErrors[field.name]}</p>
                    {:else}
                      <p class="text-muted-foreground">
                        {readOnly ? "Read only" : sourceDraftDirty?.(field) ? "Local changes pending" : "Live draft in sync"}
                      </p>
                    {/if}
                  </div>
                  {#if documentRuntimeSession?.(field)}
                    <div class="hidden" aria-hidden="true">
                      <DocumentEditor
                        value={normalizeDocumentValue(formData[field.name])}
                        onchange={(value, origin) => {
                          touchDocumentPresenceField?.(field.name);
                          setDocumentField?.(field, value, { skipSharedDraftSave: origin === "remote" });
                          syncSourceDraft?.(field.name, value);
                        }}
                        onselectionchange={(selection) => {
                          touchDocumentPresenceField?.(field.name);
                          updateDocumentReviewSelection?.(field, selection);
                        }}
                        onapplyresult={(result) => handleSuggestionApplyResult?.(field.name, result)}
                        onreviewanchorclick={(threadId) => handleDocumentReviewAnchorClick?.(field.name, threadId)}
                        placeholder="Start writing, or type / for commands..."
                        customBlocks={extensionBlockTypes}
                        allowedBlocks={editorAllowedBlocks?.(field)}
                        focusSelection={documentReviewFocus[field.name] ?? null}
                        applySelectionReplacement={documentSuggestionApplications[field.name] ?? null}
                        reviewAnchors={fieldReviewAnchors?.(field.name) ?? []}
                        collaborationSession={documentRuntimeSession?.(field)}
                      />
                    </div>
                  {/if}
                </div>
              {:else if readOnly}
                <div class="space-y-3">
                  {#if fieldDocumentReadOnlyCompatibilitySummary?.(field)}
                    <div class="rounded-md border border-amber-300/60 bg-amber-50 px-3 py-3 text-xs text-amber-950">
                      <div class="flex flex-wrap items-center gap-2">
                        <p class="font-medium">{documentCompatibilitySurfaceTitle("read_only")}</p>
                        <Badge variant="outline">{fieldDocumentReadOnlyCompatibilitySummary?.(field)}</Badge>
                      </div>
                      <p class="mt-2 leading-5 text-amber-900/90">
                        This field is being shown in preserved read-only form. Unsupported extension contracts stay visible here instead of being flattened or silently dropped.
                      </p>
                      {#if issueLabels(fieldDocumentReadOnlyCompatibilityIssues?.(field)).length > 0}
                        <div class="mt-2 flex flex-wrap gap-2">
                          {#each issueLabels(fieldDocumentReadOnlyCompatibilityIssues?.(field)) as label}
                            <Badge variant="outline" class="text-[10px]">{label}</Badge>
                          {/each}
                        </div>
                      {/if}
                    </div>
                  {/if}
                  <div class="editor-document min-h-[320px] rounded-xl border bg-background px-6 py-6">
                    {@html documentFieldHtml?.(field) ?? ""}
                  </div>
                </div>
              {:else}
                {#if (documentFieldCollaborators?.(field.name) ?? []).length > 0 || documentFieldIsActiveSession?.(field.name)}
                  <div class="mb-3 rounded-md border bg-muted/20 px-3 py-3 text-xs text-muted-foreground">
                    <div class="flex flex-col gap-3 md:flex-row md:items-start md:justify-between">
                      <div>
                        <div class="flex flex-wrap items-center gap-2">
                          <p class="text-sm font-medium text-foreground">Live collaboration</p>
                          <Badge variant={documentFieldIsActiveSession?.(field.name) ? "default" : "outline"}>
                            {documentFieldIsActiveSession?.(field.name) ? "Active session" : "Observed session"}
                          </Badge>
                          <Badge variant="outline">
                            {documentFieldLocale?.(field) ? getLocaleLabel?.(documentFieldLocale?.(field) ?? "") ?? documentFieldLocale?.(field) : "Shared"}
                          </Badge>
                        </div>
                        <p class="mt-1 leading-5">
                          {#if (documentFieldCollaborators?.(field.name) ?? []).length === 0}
                            You are the only active editor in this document session right now.
                          {:else}
                            {(documentFieldCollaborators?.(field.name) ?? [])[0]?.name}
                            {#if (documentFieldCollaborators?.(field.name) ?? []).length > 1}
                              {" "}and {(documentFieldCollaborators?.(field.name) ?? []).length - 1} other collaborator{(documentFieldCollaborators?.(field.name) ?? []).length - 1 === 1 ? "" : "s"}
                            {/if}
                            {" "}are active in this document session.
                          {/if}
                        </p>
                        {#if documentFieldCoordinationHint?.(field.name)}
                          <p class="mt-2 text-[11px] text-foreground/80">{documentFieldCoordinationHint?.(field.name)}</p>
                        {/if}
                      </div>
                      <div class="flex flex-wrap items-center gap-2">
                        {#if documentSessionStateForField?.(field.name)}
                          <Badge variant="outline">
                            Shared draft v{documentSessionStateForField?.(field.name)?.version}
                          </Badge>
                        {/if}
                        {#if documentSessionLoadingField?.(field.name)}
                          <Badge variant="outline">Loading shared draft</Badge>
                        {/if}
                        {#if documentSessionSyncing?.(field.name)}
                          <Badge variant="secondary">Syncing draft</Badge>
                        {/if}
                        {#if documentSessionHasUnsyncedLocalChanges?.(field.name)}
                          <Badge variant="outline">Local draft ahead</Badge>
                        {/if}
                        {#if pendingDocumentSessionStateForField?.(field.name)}
                          <Badge variant="secondary">Remote update waiting</Badge>
                        {/if}
                        {#if documentFieldIsActiveSession?.(field.name)}
                          <Badge variant="outline">Broadcasting</Badge>
                        {/if}
                        {#if documentRuntimeStatusLabel?.(field.name)}
                          <Badge variant={documentRuntimeStatusTone?.(field.name) ?? "outline"}>
                            {documentRuntimeStatusLabel?.(field.name)}
                          </Badge>
                        {/if}
                        <Badge variant="outline">
                          {(documentFieldCollaborators?.(field.name) ?? []).length + 1} in session
                        </Badge>
                        {#if (collaboratorCountByActivity?.(documentFieldCollaborators?.(field.name) ?? [], "review_thread") ?? 0) + (collaboratorCountByActivity?.(documentFieldCollaborators?.(field.name) ?? [], "review_field") ?? 0) > 0}
                          <Badge variant="secondary">
                            {(collaboratorCountByActivity?.(documentFieldCollaborators?.(field.name) ?? [], "review_thread") ?? 0) + (collaboratorCountByActivity?.(documentFieldCollaborators?.(field.name) ?? [], "review_field") ?? 0)} reviewing
                          </Badge>
                        {/if}
                        {#if (collaboratorCountByActivity?.(documentFieldCollaborators?.(field.name) ?? [], "compare_field") ?? 0) > 0}
                          <Badge variant="outline">
                            {collaboratorCountByActivity?.(documentFieldCollaborators?.(field.name) ?? [], "compare_field") ?? 0} comparing
                          </Badge>
                        {/if}
                        {#if (collaboratorCountByActivity?.(documentFieldCollaborators?.(field.name) ?? [], "source_field") ?? 0) > 0}
                          <Badge variant="outline">
                            {collaboratorCountByActivity?.(documentFieldCollaborators?.(field.name) ?? [], "source_field") ?? 0} in source
                          </Badge>
                        {/if}
                      </div>
                    </div>
                    {#if (documentFieldCollaborators?.(field.name) ?? []).length > 0}
                      <div class="mt-3 flex flex-wrap items-center gap-2">
                        {#each (documentFieldCollaborators?.(field.name) ?? []).slice(0, 4) as collaborator}
                          <div class="flex items-center gap-2 rounded-full border bg-background px-2.5 py-1">
                            <Avatar.Root class="size-5">
                              <Avatar.Fallback class="text-[10px]">{collaboratorInitials?.(collaborator) ?? "?"}</Avatar.Fallback>
                            </Avatar.Root>
                            <span class="font-medium text-foreground">{collaborator.name}</span>
                            {#if collaboratorScopeLabel?.(collaborator)}
                              <span>{collaboratorScopeLabel?.(collaborator)}</span>
                            {/if}
                            <span>{collaboratorActivityLabel?.(collaborator)}</span>
                          </div>
                        {/each}
                        {#if (documentFieldCollaborators?.(field.name) ?? []).length > 4}
                          <Badge variant="outline">
                            +{(documentFieldCollaborators?.(field.name) ?? []).length - 4} more
                          </Badge>
                        {/if}
                      </div>
                    {/if}
                    {#if documentSessionStateForField?.(field.name)}
                      <p class="mt-3 text-[11px] text-foreground/80">
                        {documentSessionUpdatedLabel?.(documentSessionStateForField?.(field.name))}
                      </p>
                      <div class="mt-2 flex flex-wrap items-center gap-2">
                        {#if documentCollaborationStateForField?.(field.name)?.diverged_from_entry}
                          <Badge variant="secondary" class="text-[10px]">Ahead of saved entry</Badge>
                        {/if}
                        {#if documentSessionHasUnsyncedLocalChanges?.(field.name)}
                          <Badge variant="outline" class="text-[10px]">Local draft differs</Badge>
                        {/if}
                        {#if documentFieldRecoveryAvailable?.(field.name)}
                          <Badge variant={documentFieldRecoveryRecommended?.(field.name) ? "secondary" : "outline"} class="text-[10px]">
                            {documentFieldRecoveryRecommended?.(field.name) ? "Recovery recommended" : "Recovery available"}
                          </Badge>
                        {/if}
                        <Button
                          size="sm"
                          variant="ghost"
                          class="h-7 px-2 text-xs"
                          onclick={() => requestSharedDraftReset?.(field)}
                          disabled={!canEditCurrentEntry || documentSessionSyncing?.(field.name)}
                        >
                          Reset to saved entry
                        </Button>
                        {#if documentFieldRecoveryAvailable?.(field.name) && documentRuntimeUsesFallback?.(field.name)}
                          <Button
                            size="sm"
                            variant="ghost"
                            class="h-7 px-2 text-xs"
                            onclick={() => void inspectPersistedSharedDraft?.(field)}
                            disabled={documentSessionLoadingField?.(field.name)}
                          >
                            Inspect persisted draft
                          </Button>
                        {/if}
                      </div>
                    {/if}
                    {#if documentFieldRecoveryAvailable?.(field.name) && !pendingDocumentSessionStateForField?.(field.name)}
                      <div class="mt-3 rounded-md border border-dashed bg-background px-3 py-3">
                        <p class="font-medium text-foreground">
                          {documentFieldRecoveryRecommended?.(field.name) ? "Shared draft recovery is recommended for this field." : "Shared draft recovery is available for this field."}
                        </p>
                        <p class="mt-1 text-[11px] leading-5 text-muted-foreground">
                          {documentFieldRecoveryMessage?.(field.name) ?? ""}
                        </p>
                        <div class="mt-3 flex flex-wrap items-center gap-2">
                          <Button
                            size="sm"
                            variant="outline"
                            onclick={() => void inspectPersistedSharedDraft?.(field)}
                            disabled={documentSessionLoadingField?.(field.name)}
                          >
                            {#if documentSessionLoadingField?.(field.name)}
                              <Loader2 class="mr-2 size-3.5 animate-spin" />
                            {/if}
                            Check persisted draft
                          </Button>
                          {#if hasLiveBaseline}
                            <Button
                              size="sm"
                              variant="ghost"
                              onclick={() => void openDraftToLiveCompare?.(field.name)}
                              disabled={liveCompareLoading}
                            >
                              Compare to live
                            </Button>
                          {/if}
                        </div>
                      </div>
                    {/if}
                    {#if pendingDocumentSessionStateForField?.(field.name) && documentRuntimeUsesFallback?.(field.name)}
                      <div class="mt-3 rounded-md border border-dashed bg-background px-3 py-3">
                        <p class="font-medium text-foreground">A newer shared draft is available for this field.</p>
                        <p class="mt-1 text-[11px] leading-5">
                          {documentSessionUpdatedLabel?.(pendingDocumentSessionStateForField?.(field.name))}
                        </p>
                        <div class="mt-3 flex flex-wrap items-center gap-2">
                          <Button size="sm" variant="outline" onclick={() => acceptRemoteDocumentSession?.(field)}>
                            Load shared draft
                          </Button>
                          <Button size="sm" variant="ghost" onclick={() => dismissRemoteDocumentSession?.(field.name)}>
                            Keep local draft
                          </Button>
                          <Button
                            size="sm"
                            variant="ghost"
                            onclick={() => requestSharedDraftReset?.(field)}
                            disabled={!canEditCurrentEntry || documentSessionSyncing?.(field.name)}
                          >
                            Reset to saved entry
                          </Button>
                        </div>
                      </div>
                    {/if}
                    {#if documentSessionSyncError?.(field.name)}
                      <p class="mt-3 text-[11px] text-destructive">
                        {documentSessionSyncError?.(field.name)}
                      </p>
                    {/if}
                  </div>
                {/if}
                {#if (fieldAnchoredOpenThreadCount?.(field.name) ?? 0) > 0}
                  <div class="mb-3 rounded-md border bg-muted/20 px-3 py-3 text-xs text-muted-foreground">
                    <div class="flex flex-wrap items-center justify-between gap-3">
                      <div class="flex flex-wrap items-center gap-2">
                        <Badge variant="secondary">
                          {fieldAnchoredOpenThreadCount?.(field.name) ?? 0} anchored thread{(fieldAnchoredOpenThreadCount?.(field.name) ?? 0) === 1 ? "" : "s"}
                        </Badge>
                        {#if (fieldPendingSuggestionCount?.(field.name) ?? 0) > 0}
                          <Badge variant="outline">
                            {fieldPendingSuggestionCount?.(field.name) ?? 0} pending suggestion{(fieldPendingSuggestionCount?.(field.name) ?? 0) === 1 ? "" : "s"}
                          </Badge>
                        {/if}
                        {#if (fieldAppliedSuggestionCount?.(field.name) ?? 0) > 0}
                          <Badge variant="outline">
                            {fieldAppliedSuggestionCount?.(field.name) ?? 0} applied suggestion{(fieldAppliedSuggestionCount?.(field.name) ?? 0) === 1 ? "" : "s"}
                          </Badge>
                        {/if}
                      </div>
                      {#if nextAnchoredReviewThread?.(field.name)}
                        <div class="flex flex-wrap items-center gap-2">
                          {#if (fieldAnchoredOpenThreadCount?.(field.name) ?? 0) > 1}
                            <Button size="sm" variant="outline" onclick={() => moveFieldReviewAnchor?.(field.name, -1)}>
                              Prev anchor
                            </Button>
                            <Button size="sm" variant="outline" onclick={() => moveFieldReviewAnchor?.(field.name, 1)}>
                              Next anchor
                            </Button>
                          {/if}
                          <Button size="sm" variant="outline" onclick={() => focusReviewThread?.(nextAnchoredReviewThread?.(field.name)!)}>
                            Jump to active anchor
                          </Button>
                        </div>
                      {/if}
                    </div>
                    {#if nextAnchoredReviewThread?.(field.name)}
                      <div class="mt-3 flex flex-wrap items-center gap-2">
                        <Badge variant="outline">
                          Anchor {(activeAnchoredReviewThreadIndex?.(field.name) ?? 0) + 1} of {fieldAnchoredOpenThreadCount?.(field.name) ?? 0}
                        </Badge>
                        <Badge variant={trackedThreadTone(nextAnchoredReviewThread?.(field.name))}>
                          {reviewActionLabel(nextAnchoredReviewThread?.(field.name))}
                        </Badge>
                        <Badge variant="outline">
                          {fieldAnchoredThreadLabel?.(nextAnchoredReviewThread?.(field.name)!)}
                        </Badge>
                        {#if nextAnchoredReviewThread?.(field.name)?.suggested_text?.trim() && !nextAnchoredReviewThread?.(field.name)?.suggestion_applied_at && canApplyReviewSuggestion?.(nextAnchoredReviewThread?.(field.name)!)}
                          {#if canResolveReviewThreads}
                            <Button size="sm" variant="default" onclick={() => applyAndResolveReviewSuggestion?.(nextAnchoredReviewThread?.(field.name)!)}>
                              Accept suggestion
                            </Button>
                          {/if}
                          <Button size="sm" variant="outline" onclick={() => applyReviewSuggestion?.(nextAnchoredReviewThread?.(field.name)!)}>
                            Apply only
                          </Button>
                          {#if canResolveReviewThreads}
                            <Button size="sm" variant="outline" onclick={() => rejectReviewSuggestion?.(nextAnchoredReviewThread?.(field.name)!.id)}>
                              Reject suggestion
                            </Button>
                          {/if}
                        {:else if nextAnchoredReviewThread?.(field.name)?.suggested_text?.trim() && nextAnchoredReviewThread?.(field.name)?.suggestion_applied_at}
                          {#if canResolveReviewThreads}
                            <Button size="sm" variant="default" onclick={() => resolveReviewThread?.(nextAnchoredReviewThread?.(field.name)!.id)}>
                              Resolve applied suggestion
                            </Button>
                          {/if}
                          <Button size="sm" variant="outline" onclick={() => markSuggestionPending?.(nextAnchoredReviewThread?.(field.name)!.id)}>
                            Mark pending
                          </Button>
                        {:else if canResolveReviewThreads}
                          <Button size="sm" variant="default" onclick={() => resolveReviewThread?.(nextAnchoredReviewThread?.(field.name)!.id)}>
                            Resolve comment
                          </Button>
                        {/if}
                        <Button size="sm" variant="outline" onclick={() => openFieldReview?.(field.name)}>
                          Open field review
                        </Button>
                      </div>
                      {#if nextAnchoredReviewThread?.(field.name)?.anchor?.quote}
                        <p class="mt-3 line-clamp-2 whitespace-pre-wrap text-[11px] leading-5 text-foreground/80">
                          "{nextAnchoredReviewThread?.(field.name)?.anchor?.quote}"
                        </p>
                      {/if}
                      {#if nextAnchoredReviewThread?.(field.name)?.suggested_text?.trim()}
                        <div class="mt-3 rounded-md border border-dashed bg-background px-3 py-3 text-xs text-muted-foreground">
                          <div class="flex flex-wrap items-center gap-2">
                            <p class="font-medium text-foreground">Tracked change</p>
                            <Badge variant={trackedThreadTone(nextAnchoredReviewThread?.(field.name))}>
                              {reviewActionLabel(nextAnchoredReviewThread?.(field.name))}
                            </Badge>
                          </div>
                          <div class="mt-2 grid gap-2 md:grid-cols-2">
                            <div class="rounded-md border bg-muted/20 px-3 py-2">
                              <p class="text-[10px] font-medium uppercase tracking-[0.12em] text-muted-foreground">Original</p>
                              <p class="mt-1 whitespace-pre-wrap text-sm text-foreground">
                                {nextAnchoredReviewThread?.(field.name)?.anchor?.quote || "No quote available"}
                              </p>
                            </div>
                            <div class="rounded-md border bg-background px-3 py-2">
                              <p class="text-[10px] font-medium uppercase tracking-[0.12em] text-muted-foreground">Suggested</p>
                              <p class="mt-1 whitespace-pre-wrap text-sm text-foreground">
                                {nextAnchoredReviewThread?.(field.name)?.suggested_text}
                              </p>
                            </div>
                          </div>
                          {#if nextAnchoredReviewThread?.(field.name)?.suggestion_applied_at}
                            <p class="mt-2 text-[11px] text-muted-foreground">
                              This suggestion is already applied in the current draft but still belongs to an open review thread.
                            </p>
                          {/if}
                        </div>
                      {/if}
                    {/if}
                    {#if (fieldAnchoredOpenThreads?.(field.name) ?? []).length > 1}
                      <div class="mt-3 grid gap-2">
                        {#each (fieldAnchoredOpenThreads?.(field.name) ?? []).slice(0, 3) as thread}
                          <div
                            class={`rounded-md border px-3 py-2 text-left transition-colors ${nextAnchoredReviewThread?.(field.name)?.id === thread.id ? "border-primary/40 bg-primary/5" : "bg-background hover:bg-muted/40"}`}
                          >
                            <div class="flex flex-wrap items-center justify-between gap-2">
                              <div class="flex flex-wrap items-center gap-2">
                                <p class="font-medium text-foreground">{fieldAnchoredThreadLabel?.(thread)}</p>
                                <Badge variant={trackedThreadTone(thread)}>{reviewActionLabel(thread)}</Badge>
                                {#if thread.suggested_text?.trim() && thread.suggestion_applied_at}
                                  <Badge variant="outline">Applied</Badge>
                                {/if}
                              </div>
                              <div class="flex flex-wrap items-center gap-2">
                                {#if thread.suggested_text?.trim() && !thread.suggestion_applied_at && canApplyReviewSuggestion?.(thread)}
                                  {#if canResolveReviewThreads}
                                    <span class="text-[11px] text-muted-foreground">Accept or reject inline</span>
                                  {:else}
                                    <span class="text-[11px] text-muted-foreground">Apply inline</span>
                                  {/if}
                                {/if}
                              </div>
                            </div>
                            {#if thread.anchor?.quote}
                              <p class="mt-1 line-clamp-2 whitespace-pre-wrap text-[11px] leading-5 text-muted-foreground">
                                "{thread.anchor.quote}"
                              </p>
                            {/if}
                            {#if thread.suggested_text?.trim()}
                              <div class="mt-2 grid gap-2 md:grid-cols-2">
                                <div class="rounded-md border bg-muted/20 px-2 py-2">
                                  <p class="text-[10px] font-medium uppercase tracking-[0.12em] text-muted-foreground">Original</p>
                                  <p class="mt-1 line-clamp-2 whitespace-pre-wrap text-[11px] text-foreground">
                                    {thread.anchor?.quote || "No quote available"}
                                  </p>
                                </div>
                                <div class="rounded-md border bg-background px-2 py-2">
                                  <p class="text-[10px] font-medium uppercase tracking-[0.12em] text-muted-foreground">Suggested</p>
                                  <p class="mt-1 line-clamp-2 whitespace-pre-wrap text-[11px] text-foreground">
                                    {thread.suggested_text}
                                  </p>
                                </div>
                              </div>
                            {/if}
                            <div class="mt-2 flex flex-wrap items-center gap-2">
                              <Button size="sm" variant="outline" onclick={() => focusReviewThread?.(thread)}>
                                Open
                              </Button>
                              {#if thread.suggested_text?.trim() && !thread.suggestion_applied_at && canApplyReviewSuggestion?.(thread)}
                                {#if canResolveReviewThreads}
                                  <Button size="sm" variant="default" onclick={() => applyAndResolveReviewSuggestion?.(thread)}>
                                    Accept
                                  </Button>
                                {/if}
                                <Button size="sm" variant="outline" onclick={() => applyReviewSuggestion?.(thread)}>
                                  Apply
                                </Button>
                                {#if canResolveReviewThreads}
                                  <Button size="sm" variant="outline" onclick={() => rejectReviewSuggestion?.(thread.id)}>
                                    Reject
                                  </Button>
                                {/if}
                              {:else if thread.suggested_text?.trim() && thread.suggestion_applied_at}
                                {#if canResolveReviewThreads}
                                  <Button size="sm" variant="default" onclick={() => resolveReviewThread?.(thread.id)}>
                                    Resolve
                                  </Button>
                                {/if}
                                <Button size="sm" variant="outline" onclick={() => markSuggestionPending?.(thread.id)}>
                                  Mark pending
                                </Button>
                              {:else if canResolveReviewThreads}
                                <Button size="sm" variant="default" onclick={() => resolveReviewThread?.(thread.id)}>
                                  Resolve
                                </Button>
                              {/if}
                            </div>
                          </div>
                        {/each}
                        {#if (fieldAnchoredOpenThreads?.(field.name) ?? []).length > 3}
                          <p class="text-[11px] text-muted-foreground">
                            +{(fieldAnchoredOpenThreads?.(field.name) ?? []).length - 3} more anchored thread{(fieldAnchoredOpenThreads?.(field.name) ?? []).length - 3 === 1 ? "" : "s"} in field review
                          </p>
                        {/if}
                      </div>
                    {/if}
                  </div>
                {/if}
                {#if (fieldDocumentCompatibilityIssues?.(field) ?? []).length > 0}
                  <div class="mb-3 rounded-md border border-amber-300/60 bg-amber-50 px-3 py-3 text-xs text-amber-950">
                    <div class="flex flex-wrap items-center gap-2">
                      <p class="font-medium">{documentCompatibilitySurfaceTitle("editor")}</p>
                      <Badge variant="outline">{fieldDocumentCompatibilitySummary?.(field)}</Badge>
                    </div>
                    <p class="mt-2 leading-5 text-amber-900/90">
                      This field contains extension blocks the editor keeps read-only until their full editing contract is implemented.
                    </p>
                    {#if issueLabels(fieldDocumentCompatibilityIssues?.(field)).length > 0}
                      <div class="mt-2 flex flex-wrap gap-2">
                        {#each issueLabels(fieldDocumentCompatibilityIssues?.(field)) as label}
                          <Badge variant="outline" class="text-[10px]">{label}</Badge>
                        {/each}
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
                    <Button size="sm" variant="outline" onclick={() => openFieldReview?.(field.name)}>
                      Review selection
                    </Button>
                  </div>
                {/if}
                <DocumentEditor
                  value={normalizeDocumentValue(formData[field.name])}
                  onchange={(value, origin) => {
                    touchDocumentPresenceField?.(field.name);
                    setDocumentField?.(field, value, { skipSharedDraftSave: origin === "remote" });
                    syncSourceDraft?.(field.name, value);
                  }}
                  onselectionchange={(selection) => {
                    touchDocumentPresenceField?.(field.name);
                    updateDocumentReviewSelection?.(field, selection);
                  }}
                  onapplyresult={(result) => handleSuggestionApplyResult?.(field.name, result)}
                  onreviewanchorclick={(threadId) => handleDocumentReviewAnchorClick?.(field.name, threadId)}
                  placeholder="Start writing, or type / for commands..."
                  customBlocks={extensionBlockTypes}
                  allowedBlocks={editorAllowedBlocks?.(field)}
                  focusSelection={documentReviewFocus[field.name] ?? null}
                  applySelectionReplacement={documentSuggestionApplications[field.name] ?? null}
                  reviewAnchors={fieldReviewAnchors?.(field.name) ?? []}
                  collaborationSession={documentRuntimeSession?.(field)}
                />
              {/if}
            </div>
          {:else if field.type === "number"}
            <Input
              id="field-{field.name}"
              type="number"
              value={String(formData[field.name] ?? "")}
              oninput={(e) => setField?.(field.name, e.currentTarget.value === "" ? "" : Number(e.currentTarget.value))}
              placeholder={field.label}
              required={field.required}
              disabled={readOnly}
              dir={fieldInputDirection?.(field) ?? "ltr"}
              class={(fieldInputDirection?.(field) ?? "ltr") === "rtl" ? "text-right" : ""}
            />
          {:else if field.type === "boolean"}
            <div class="flex items-center gap-3">
              <Switch checked={Boolean(formData[field.name])} onCheckedChange={(v) => setField?.(field.name, v)} disabled={readOnly} />
              <span class="text-sm text-muted-foreground">
                {formData[field.name] ? "Yes" : "No"}
              </span>
            </div>
          {:else if field.type === "datetime"}
            <Input
              id="field-{field.name}"
              type="datetime-local"
              value={String(formData[field.name] ?? "")}
              oninput={(e) => setField?.(field.name, e.currentTarget.value)}
              required={field.required}
              disabled={readOnly}
              dir={fieldInputDirection?.(field) ?? "ltr"}
              class={(fieldInputDirection?.(field) ?? "ltr") === "rtl" ? "text-right" : ""}
            />
          {:else if field.type === "select"}
            <Select.Root type="single" value={String(formData[field.name] ?? "")} onValueChange={(v) => setField?.(field.name, v)}>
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
              dir={fieldInputDirection?.(field) ?? "ltr"}
              value={fieldJsonValue?.(field) ?? ""}
              oninput={(e) => {
                try {
                  setField?.(field.name, JSON.parse(e.currentTarget.value));
                } catch {
                  setField?.(field.name, e.currentTarget.value);
                }
              }}
              placeholder={'{"key": "value"}'}
              disabled={readOnly}
            ></textarea>
          {:else if field.type === "relation"}
            {@const ids = relationValues?.(field) ?? []}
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
                        if (relationAllowsMultiple?.(field)) {
                          const next = ids.filter((_, index) => index !== ri);
                          setField?.(field.name, next);
                        } else {
                          setField?.(field.name, "");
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
            <Button
              variant="outline"
              size="sm"
              type="button"
              class="w-full"
              onclick={() => openRelationPicker?.(field)}
              disabled={readOnly}
            >
              <Plus class="mr-1.5 size-3.5" />
              {ids.length > 0
                ? relationAllowsMultiple?.(field)
                  ? "Manage selection"
                  : "Change selection"
                : relationAllowsMultiple?.(field)
                  ? "Select entries"
                  : "Select entry"}
            </Button>
            {#if !field.target}
              <p class="text-xs text-muted-foreground">
                No target collection configured for this relation field.
              </p>
            {:else}
              <p class="text-xs text-muted-foreground">
                {field.cardinality ? field.cardinality.replace(/_/g, " ") : "many to one"} relation
              </p>
            {/if}
          {:else if field.type === "asset"}
            <div class="flex items-center gap-2">
              <Input
                id="field-{field.name}"
                value={String(formData[field.name] ?? "")}
                oninput={(e) => setField?.(field.name, e.currentTarget.value)}
                placeholder="Select or enter asset ID"
                disabled={readOnly}
                class={`flex-1 ${(fieldInputDirection?.(field) ?? "ltr") === "rtl" ? "text-right" : ""}`}
                dir={fieldInputDirection?.(field) ?? "ltr"}
              />
              <Button variant="outline" size="sm" type="button" onclick={() => openAssetPicker?.(field)} disabled={readOnly}>
                Browse
              </Button>
            </div>
          {:else if field.type === "multiselect"}
            <Input
              id="field-{field.name}"
              value={Array.isArray(formData[field.name]) ? (formData[field.name] as string[]).join(", ") : String(formData[field.name] ?? "")}
              oninput={(e) => setField?.(field.name, e.currentTarget.value.split(",").map((s) => s.trim()).filter(Boolean))}
              placeholder="Comma-separated values"
              disabled={readOnly}
              dir={fieldInputDirection?.(field) ?? "ltr"}
              class={(fieldInputDirection?.(field) ?? "ltr") === "rtl" ? "text-right" : ""}
            />
          {:else if customFieldInputKind?.(field) === "color"}
            <div class="flex items-center gap-3">
              <input
                id="field-{field.name}"
                type="color"
                class="size-10 rounded-md border border-input bg-background p-1"
                value={String(formData[field.name] || "#000000")}
                oninput={(e) => setField?.(field.name, e.currentTarget.value)}
                disabled={readOnly}
              />
              <Input
                value={String(formData[field.name] ?? "")}
                oninput={(e) => setField?.(field.name, e.currentTarget.value)}
                placeholder={customFieldPlaceholder?.(field) ?? field.label}
                disabled={readOnly}
                class="flex-1 font-mono"
              />
            </div>
          {:else if customFieldInputKind?.(field) === "rating"}
            <Select.Root
              type="single"
              value={String(formData[field.name] ?? "")}
              onValueChange={(value) => setField?.(field.name, value ? Number(value) : "")}
            >
              <Select.Trigger class="w-full" disabled={readOnly}>
                {formData[field.name] ? `${formData[field.name]} / ${customFieldNumberLimit?.(field) ?? 5}` : `Select ${field.label}`}
              </Select.Trigger>
              <Select.Content>
                {#each Array.from({ length: customFieldNumberLimit?.(field) ?? 5 }, (_, index) => index + 1) as rating}
                  <Select.Item value={String(rating)}>
                    {rating} / {customFieldNumberLimit?.(field) ?? 5}
                  </Select.Item>
                {/each}
              </Select.Content>
            </Select.Root>
          {:else if customFieldInputKind?.(field) === "code"}
            <textarea
              id="field-{field.name}"
              rows="8"
              class="w-full rounded-md border border-input bg-background px-3 py-2 font-mono text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
              placeholder={customFieldPlaceholder?.(field) ?? field.label}
              value={String(formData[field.name] ?? "")}
              oninput={(e) => setField?.(field.name, e.currentTarget.value)}
              disabled={readOnly}
            ></textarea>
            {#if (customFieldConfigFields?.(field) ?? []).find((item) => item.key === "language_hint")}
              <p class="text-xs text-muted-foreground">
                Language hint: {String(field.config?.language_hint || "not set")}
              </p>
            {/if}
          {:else if customFieldInputKind?.(field) === "textarea"}
            <textarea
              id="field-{field.name}"
              rows="6"
              class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
              placeholder={customFieldPlaceholder?.(field) ?? field.label}
              value={String(formData[field.name] ?? "")}
              oninput={(e) => setField?.(field.name, e.currentTarget.value)}
              disabled={readOnly}
            ></textarea>
          {:else}
            <Input
              id="field-{field.name}"
              value={String(formData[field.name] ?? "")}
              oninput={(e) => setField?.(field.name, e.currentTarget.value)}
              placeholder={field.label}
              disabled={readOnly}
              dir={fieldInputDirection?.(field) ?? "ltr"}
              class={(fieldInputDirection?.(field) ?? "ltr") === "rtl" ? "text-right" : ""}
            />
          {/if}
        </div>
      {/each}

      {#if visibleFields.length === 0}
        <p class="py-8 text-center text-sm text-muted-foreground">
          {#if totalSchemaFieldCount === 0}
            This collection has no fields. Add fields in the
            <button class="text-primary underline" onclick={() => onOpenSchemaBuilder?.()}>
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
        customBlocks={extensionBlockTypes}
        {status}
        slug={previewSlug}
        locale={previewLocale}
        {defaultLocale}
        {liveState}
        {collectionLabel}
      />
    </div>
  {/if}
</div>

{#if splitPreviewOpen}
  <div class="min-w-0">
    <EntryPreviewSurface
      fields={visibleFields}
      data={formData}
      customBlocks={extensionBlockTypes}
      {status}
      slug={previewSlug}
      locale={previewLocale}
      {defaultLocale}
      {liveState}
      {collectionLabel}
    />
  </div>
{/if}
