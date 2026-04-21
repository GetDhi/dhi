<script lang="ts">
  import type { CollectionField } from "$lib/api/spaces";
  import type { ExtensionBlockType, ExtensionSettingField } from "$lib/api/extensions";
  import type { ReviewSuggestionKind, ReviewSuggestionPayload, ReviewThread, ReviewThreadAnchor } from "$lib/api/content";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import { Switch } from "$lib/components/ui/switch";
  import * as Select from "$lib/components/ui/select";
  import DocumentEditor from "$lib/components/editor/DocumentEditor.svelte";
  import EntryEditorInlineDiscussionPopover from "$lib/components/entries/EntryEditorInlineDiscussionPopover.svelte";
  import { GripVertical, MessageSquareText, Plus, Save, X } from "@lucide/svelte";
  import { normalizeDocumentValue } from "$lib/editor/document-schema";
  import type { EditorViewportRect } from "$lib/editor/tiptap-document-runtime";
  import type { ExtractedSuggestion, MaterializableThread } from "$lib/editor/suggestion-engine";

  type BadgeVariant = "default" | "secondary" | "outline";
  type Direction = "ltr" | "rtl";
  type FocusSelection = { from: number; to: number; requestKey: string } | null;
  type SelectionReplacement =
    | { kind?: "text"; from: number; to: number; text: string; expectedQuote?: string; requestKey: string }
    | { kind: "format"; from: number; to: number; payload: ReviewSuggestionPayload; expectedQuote?: string; requestKey: string }
    | null;
  type ReviewAnchorMarker = {
    id: string;
    from: number;
    to: number;
    status: "open" | "resolved";
    suggestionState?: "pending" | "applied";
    active?: boolean;
    quote?: string;
    suggestionKind?: ReviewSuggestionKind;
    suggestedText?: string;
    suggestionPayload?: ReviewSuggestionPayload;
    transient?: boolean;
  };
  type InlineDiscussionState = {
    fieldName: string;
    intent: "comment" | "suggestion";
    threadId?: string;
    anchorRect: EditorViewportRect | null;
    selectionAnchor?: { field_name: string; locale?: string; anchor: ReviewThreadAnchor } | null;
  } | null;

  let {
    visibleFields = [],
    totalSchemaFieldCount = 0,
    collectionName = "",
    collectionLabel = "",
    entryId = "",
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
    documentSessionMode = "edit",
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
    documentReviewSelectionRects = {},
    inlineDiscussion = null,
    focusedReviewThread = null,
    fieldReadOnly,
    fieldScopeVariant,
    fieldScopeLabel,
    fieldAccessLabel,
    fieldAccessVariant,
    fieldOpenThreadCount,
    fieldResolvedThreadCount,
    fieldInputDirection,
    setField,
    isDocumentField,
    sourceDraftReadyToCommit,
    sourceDraftNeedsRecovery,
    sourceDraftDirty,
    commitSourceDraft,
    resetSourceDraftToLive,
    openDraftToLiveCompare,
    fieldAnchoredOpenThreads,
    sourceDraftValue,
    updateSourceDraft,
    touchDocumentPresenceField,
    setDocumentField,
    syncSourceDraft,
    updateDocumentReviewSelection,
    setDocumentReviewSelectionRect,
    handleSuggestionCommit,
    handleSuggestionApplyResult,
    documentAcceptSuggestionRequests = {},
    documentRejectSuggestionRequests = {},
    handleDocumentReviewAnchorClick,
    editorAllowedBlocks,
    fieldReviewAnchors,
    fieldMaterializableThreads,
    documentFieldHtml,
    documentFieldLocale,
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
    reopenReviewThread,
    rejectReviewSuggestion,
    markSuggestionPending,
    focusReviewThread,
    openDiscussionPanel,
    openInlineDiscussion,
    setDocumentSessionMode,
    closeInlineDiscussion,
    clearInlineReviewSelection,
    onthreadschange,
    onthreadsloaded,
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
    entryId?: string;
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
    documentSessionMode?: "edit" | "suggest" | "view";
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
    documentReviewSelectionRects?: Record<string, EditorViewportRect | null>;
    inlineDiscussion?: InlineDiscussionState;
    focusedReviewThread?: ReviewThread | null;
    fieldReadOnly?: (field: CollectionField) => boolean;
    fieldScopeVariant?: (field: CollectionField) => BadgeVariant;
    fieldScopeLabel?: (field: CollectionField) => string;
    fieldAccessLabel?: (field: CollectionField) => string | null;
    fieldAccessVariant?: (field: CollectionField) => "outline" | "secondary";
    fieldOpenThreadCount?: (fieldName: string) => number;
    fieldResolvedThreadCount?: (fieldName: string) => number;
    fieldInputDirection?: (field: CollectionField) => Direction;
    setField?: (fieldName: string, value: unknown) => void;
    isDocumentField?: (field: CollectionField) => boolean;
    sourceDraftReadyToCommit?: (field: CollectionField) => boolean;
    sourceDraftNeedsRecovery?: (field: CollectionField) => boolean;
    sourceDraftDirty?: (field: CollectionField) => boolean;
    commitSourceDraft?: (field: CollectionField) => void;
    resetSourceDraftToLive?: (field: CollectionField) => void;
    openDraftToLiveCompare?: (fieldName?: string) => Promise<void> | void;
    fieldAnchoredOpenThreads?: (fieldName: string) => ReviewThread[];
    sourceDraftValue?: (field: CollectionField) => string;
    updateSourceDraft?: (field: CollectionField, value: string) => void;
    touchDocumentPresenceField?: (fieldName: string) => void;
    setDocumentField?: (field: CollectionField, value: unknown) => void;
    syncSourceDraft?: (fieldName: string, value: unknown) => void;
    updateDocumentReviewSelection?: (field: CollectionField, selection: ReviewThreadAnchor | null) => void;
    setDocumentReviewSelectionRect?: (fieldName: string, rect: EditorViewportRect | null) => void;
    handleSuggestionCommit?: (fieldName: string, suggestions: ExtractedSuggestion[], tagMark: (suggestionId: string, threadId: string) => void) => Promise<void> | void;
    documentAcceptSuggestionRequests?: Record<string, { threadId: string; requestKey: string } | null>;
    documentRejectSuggestionRequests?: Record<string, { threadId: string; requestKey: string } | null>;
    handleSuggestionApplyResult?: (fieldName: string, result: { requestKey: string; success: boolean; message?: string }) => void;
    handleDocumentReviewAnchorClick?: (fieldName: string, payload: { threadId: string; rect: EditorViewportRect | null }) => void;
    editorAllowedBlocks?: (field: CollectionField) => string[] | undefined;
    fieldReviewAnchors?: (fieldName: string) => ReviewAnchorMarker[];
    fieldMaterializableThreads?: (fieldName: string) => MaterializableThread[];
    documentFieldHtml?: (field: CollectionField) => string;
    documentFieldLocale?: (field: CollectionField) => string;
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
    reopenReviewThread?: (threadId: string) => void;
    rejectReviewSuggestion?: (threadId: string) => void;
    markSuggestionPending?: (threadId: string) => void;
    focusReviewThread?: (thread: ReviewThread) => void;
    openDiscussionPanel?: (fieldName: string, intent?: "comment" | "suggestion") => void;
    openInlineDiscussion?: (fieldName: string, intent?: "comment" | "suggestion") => void;
    setDocumentSessionMode?: (mode: "edit" | "suggest" | "view") => void;
    closeInlineDiscussion?: () => void;
    clearInlineReviewSelection?: () => void;
    onthreadschange?: () => void;
    onthreadsloaded?: (threads: ReviewThread[]) => void;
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

  function fieldTypeLabel(field: CollectionField): string {
    const customKind = customFieldInputKind?.(field);
    if (customKind === "code") return "Code";
    if (customKind === "textarea") return "Long text";
    if (customKind === "color") return "Color";
    if (customKind === "rating") return "Rating";
    switch (field.type) {
      case "document":
        return "Document";
      case "relation":
        return "Relationship";
      case "asset":
        return "Media";
      case "json":
        return "JSON";
      case "datetime":
        return "Date and time";
      case "multiselect":
        return "List";
      default:
        return field.type.charAt(0).toUpperCase() + field.type.slice(1);
    }
  }

  function isWideField(field: CollectionField): boolean {
    const customKind = customFieldInputKind?.(field);
    return Boolean(isDocumentField?.(field) || field.type === "json" || customKind === "code" || customKind === "textarea");
  }

  function fieldReviewSummary(fieldName: string): string | null {
    const open = fieldOpenThreadCount?.(fieldName) ?? 0;
    const resolved = fieldResolvedThreadCount?.(fieldName) ?? 0;
    if (open > 0 && resolved > 0) {
      return `${open} open, ${resolved} resolved`;
    }
    if (open > 0) {
      return `${open} open comment${open === 1 ? "" : "s"}`;
    }
    if (resolved > 0) {
      return `${resolved} resolved`;
    }
    return null;
  }

  function fieldReviewButtonLabel(fieldName: string): string {
    const open = fieldOpenThreadCount?.(fieldName) ?? 0;
    if (open > 0) {
      return `${open} open`;
    }
    return "Discuss";
  }

  function selectionActionStyle(rect: EditorViewportRect | null, showSuggestButton: boolean): string {
    if (!rect || typeof window === "undefined") return "";
    const width = showSuggestButton ? 236 : 126;
    const gap = 12;
    const margin = 16;
    const rectWidth = rect.right - rect.left;
    const rectHeight = rect.bottom - rect.top;
    let left = rect.left + rectWidth / 2 - width / 2;
    left = Math.max(margin, Math.min(left, window.innerWidth - width - margin));
    let top = rect.top - 54;
    if (top < 88) {
      top = rect.top + rectHeight + gap;
    }
    top = Math.max(88, Math.min(top, window.innerHeight - 64));
    return `position: fixed; top: ${top}px; left: ${left}px; width: ${width}px;`;
  }

</script>

<div class="min-w-0 space-y-6">
  <div class="grid gap-5 lg:grid-cols-2">
    {#each visibleFields as field}
      {@const readOnly = fieldReadOnly?.(field) ?? false}
      <section
        id={`field-section-${field.name}`}
        class={`scroll-mt-28 space-y-4 rounded-lg border bg-background p-4 transition-colors ${isWideField(field) ? "lg:col-span-2" : ""} ${compareFocusedField === field.name || highlightedField === field.name ? "border-primary/50 ring-1 ring-primary/20" : ""}`}
      >
        <div class="flex flex-wrap items-start justify-between gap-4 border-b pb-3">
          <div class="min-w-0 space-y-2">
            <div class="flex flex-wrap items-center gap-2">
              <label for="field-{field.name}" class="text-sm font-semibold leading-none text-foreground">
                {field.label || field.name}
              </label>
              {#if field.required}
                <span class="text-sm text-destructive">*</span>
              {/if}
              {#if collectionLocalized}
                <Badge variant={fieldScopeVariant?.(field) ?? "outline"} class="text-[10px]">
                  {fieldScopeLabel?.(field) ?? (field.localized ? "Localized" : "Shared")}
                </Badge>
              {/if}
              {#if fieldAccessLabel?.(field)}
                <Badge variant={fieldAccessVariant?.(field) ?? "outline"} class="text-[10px]">
                  {fieldAccessLabel?.(field)}
                </Badge>
              {/if}
            </div>
            <div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-muted-foreground">
              <span class="font-mono text-[11px]">{field.name}</span>
              <span>{fieldTypeLabel(field)}</span>
              {#if readOnly}
                <span>Read only</span>
              {/if}
              {#if fieldReviewSummary(field.name)}
                <span>{fieldReviewSummary(field.name)}</span>
              {/if}
              {#if collectionLocalized && localizationActive && field.localized}
                <span>{getLocaleLabel?.(currentLocale) ?? currentLocale}</span>
              {/if}
            </div>
          </div>
          {#if (canReviewEntries || canApproveEntries) && !isNew}
            <Button
              variant={selectedReviewField === field.name ? "secondary" : "outline"}
              size="sm"
              class="h-8 px-3 text-[11px]"
              onclick={() => openDiscussionPanel?.(field.name, "comment")}
            >
              <MessageSquareText class="mr-1.5 size-3" />
              {fieldReviewButtonLabel(field.name)}
            </Button>
          {/if}
        </div>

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
            {@const documentReadOnly = readOnly || documentSessionMode === "view"}
            <div dir={fieldInputDirection?.(field) ?? "ltr"}>
              {#if canUseSourceMode && documentEditingMode === "source"}
                <div class="space-y-3">
                  <div class="rounded-md border px-3 py-3 text-xs">
                    <div class="flex flex-wrap items-start justify-between gap-3">
                      <div class="space-y-2">
                        <div class="flex flex-wrap items-center gap-2">
                          <p class="font-medium text-foreground">Source</p>
                          {#if sourceDraftReadyToCommit?.(field)}
                            <Badge variant="outline">Ready</Badge>
                          {:else if sourceErrors[field.name]}
                            <Badge variant="secondary">Invalid JSON</Badge>
                          {:else if sourceDraftNeedsRecovery?.(field)}
                            <Badge variant="outline">Refresh recommended</Badge>
                          {:else}
                            <Badge variant="outline">In sync</Badge>
                          {/if}
                        </div>
                        <p class="leading-5 text-muted-foreground">
                          {#if readOnly}
                            Inspect the canonical document JSON for this field.
                          {:else if sourceErrors[field.name]}
                            Invalid JSON stays local until you fix it.
                          {:else if sourceDraftNeedsRecovery?.(field)}
                            The draft changed while you were editing locally.
                          {:else if sourceDraftReadyToCommit?.(field)}
                            Commit when you are ready to replace the current draft.
                          {:else}
                            Edit locally, then commit to update the current draft.
                          {/if}
                        </p>
                      </div>
                      <div class="flex flex-wrap items-center gap-2">
                        {#if !readOnly && documentSessionMode === "edit"}
                          <Button
                            variant="outline"
                            size="sm"
                            onclick={() => commitSourceDraft?.(field)}
                            disabled={!sourceDraftReadyToCommit?.(field)}
                          >
                            <Save class="mr-2 size-3.5" />
                            Commit
                          </Button>
                          <Button
                            variant="outline"
                            size="sm"
                            onclick={() => resetSourceDraftToLive?.(field)}
                            disabled={!(sourceDraftDirty?.(field) || sourceErrors[field.name] || sourceDraftNeedsRecovery?.(field))}
                          >
                            <X class="mr-2 size-3.5" />
                            Reset
                          </Button>
                        {/if}
                        <Button variant="outline" size="sm" onclick={() => openDiscussionPanel?.(field.name, "comment")}>
                          <MessageSquareText class="mr-2 size-3.5" />
                          Comments
                        </Button>
                      </div>
                    </div>
                    <div class="mt-3 flex flex-wrap items-center gap-2">
                      {#if sourceDraftDirty?.(field)}
                        <Badge variant="outline">Local buffer diverged</Badge>
                      {/if}
                      {#if sourceDraftNeedsRecovery?.(field)}
                        <Badge variant="secondary">Refresh recommended</Badge>
                      {/if}
                      {#if (fieldAnchoredOpenThreads?.(field.name) ?? []).length > 0}
                        <Badge variant="outline">
                          {(fieldAnchoredOpenThreads?.(field.name) ?? []).length} anchored thread{(fieldAnchoredOpenThreads?.(field.name) ?? []).length === 1 ? "" : "s"}
                        </Badge>
                      {/if}
                    </div>
                  </div>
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
                      {:else if documentSessionMode !== "edit"}
                        Source mode is available only while the document is in edit mode.
                      {:else if sourceErrors[field.name]}
                        Invalid JSON stays local until you fix it.
                      {:else if sourceDraftReadyToCommit?.(field)}
                        This JSON is valid and ready to commit.
                      {:else}
                        Edit locally, then commit into the current draft.
                      {/if}
                    </p>
                    {#if sourceErrors[field.name]}
                      <p class="font-medium text-destructive">{sourceErrors[field.name]}</p>
                    {:else}
                      <p class="text-muted-foreground">
                        {readOnly ? "Read only" : sourceDraftDirty?.(field) ? "Local changes pending" : "Draft in sync"}
                      </p>
                    {/if}
                  </div>
                </div>
              {:else if readOnly}
                <div class="space-y-3">
                  <div class="editor-document min-h-[320px] rounded-xl border bg-background px-6 py-6">
                    {@html documentFieldHtml?.(field) ?? ""}
                  </div>
                </div>
              {:else}
                {@const fieldSelection = documentReviewSelections[field.name] ?? null}
                {@const selectionRect = documentReviewSelectionRects[field.name] ?? null}
                {@const fieldInlineDiscussionOpen = inlineDiscussion?.fieldName === field.name}
                <div class="mb-3 flex flex-wrap items-center justify-between gap-3 rounded-2xl border bg-muted/15 px-4 py-3">
                  <div class="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
                    <Badge variant={documentSessionMode === "edit" ? "default" : "outline"}>
                      {documentSessionMode === "edit" ? "Editing" : documentSessionMode === "suggest" ? "Suggesting" : "Viewing"}
                    </Badge>
                    {#if (fieldOpenThreadCount?.(field.name) ?? 0) > 0}
                      <Badge variant="outline">
                        {fieldOpenThreadCount?.(field.name) ?? 0} open thread{(fieldOpenThreadCount?.(field.name) ?? 0) === 1 ? "" : "s"}
                      </Badge>
                    {/if}
                    {#if (fieldPendingSuggestionCount?.(field.name) ?? 0) > 0}
                      <Badge variant="outline">
                        {fieldPendingSuggestionCount?.(field.name) ?? 0} pending suggestion{(fieldPendingSuggestionCount?.(field.name) ?? 0) === 1 ? "" : "s"}
                      </Badge>
                    {/if}
                  </div>
                  <Button size="sm" variant="outline" onclick={() => openDiscussionPanel?.(field.name, "comment")}>
                    <MessageSquareText class="mr-2 size-3.5" />
                    Open discussion
                  </Button>
                </div>
                <div
                  class="relative rounded-lg border bg-background p-1"
                  onfocusout={() => {
                    // Suggestion commit is handled by the editor shell on blur/mode change
                  }}
                >
                  {#if fieldSelection?.anchor && selectionRect && !fieldInlineDiscussionOpen}
                    <div
                      class="z-[60] flex items-center gap-2 rounded-full border border-border/80 bg-popover/96 px-2 py-2 shadow-[0_18px_40px_-24px_rgba(15,23,42,0.28)] backdrop-blur"
                      style={selectionActionStyle(selectionRect, documentSessionMode === "edit")}
                    >
                      <Button
                        size="sm"
                        variant="outline"
                        class="h-8 rounded-full px-3"
                        onpointerdown={(event) => {
                          event.preventDefault();
                          event.stopPropagation();
                          openInlineDiscussion?.(field.name, "comment");
                        }}
                        disabled={documentSessionMode === "view"}
                      >
                        Comment
                      </Button>
                      {#if documentSessionMode === "edit"}
                        <Button
                          size="sm"
                          class="h-8 rounded-full px-3"
                          onpointerdown={(event) => {
                            event.preventDefault();
                            event.stopPropagation();
                            setDocumentSessionMode?.("suggest");
                          }}
                        >
                          Suggest
                        </Button>
                      {/if}
                    </div>
                  {/if}
                  <DocumentEditor
                    value={normalizeDocumentValue(formData[field.name])}
                    readOnly={documentReadOnly}
                    suggestionMode={documentSessionMode === "suggest"}
                    onchange={(value) => {
                      touchDocumentPresenceField?.(field.name);
                      setDocumentField?.(field, value);
                      syncSourceDraft?.(field.name, value);
                    }}
                    onselectionchange={(selection) => {
                      touchDocumentPresenceField?.(field.name);
                      updateDocumentReviewSelection?.(field, selection);
                    }}
                    onselectionrectchange={(rect) => setDocumentReviewSelectionRect?.(field.name, rect)}
                    onsuggestcommit={(suggestions, tagMark) => handleSuggestionCommit?.(field.name, suggestions, tagMark)}
                    onapplyresult={(result) => handleSuggestionApplyResult?.(field.name, result)}
                    onreviewanchorclick={(payload) => handleDocumentReviewAnchorClick?.(field.name, payload)}
                    placeholder="Start writing, or type / for commands..."
                    customBlocks={extensionBlockTypes}
                    allowedBlocks={editorAllowedBlocks?.(field)}
                    focusSelection={documentReviewFocus[field.name] ?? null}
                    applySelectionReplacement={documentSuggestionApplications[field.name] ?? null}
                    reviewAnchors={fieldReviewAnchors?.(field.name) ?? []}
                    materializableThreads={fieldMaterializableThreads?.(field.name) ?? []}
                    acceptSuggestionRequest={documentAcceptSuggestionRequests[field.name] ?? null}
                    rejectSuggestionRequest={documentRejectSuggestionRequests[field.name] ?? null}
                  />
                </div>
                {#if fieldInlineDiscussionOpen && inlineDiscussion}
                  <EntryEditorInlineDiscussionPopover
                    collectionName={collectionName}
                    {entryId}
                    field={field}
                    activeLocale={currentLocale}
                    selectionAnchor={inlineDiscussion.selectionAnchor ?? fieldSelection}
                    anchorRect={inlineDiscussion.anchorRect ?? selectionRect}
                    mode={inlineDiscussion.intent}
                    thread={inlineDiscussion.threadId ? focusedReviewThread : null}
                    threadId={inlineDiscussion.threadId ?? ""}
                    sessionMode={documentSessionMode}
                    canapplysuggestion={canApplyReviewSuggestion}
                    onapplysuggestion={applyReviewSuggestion}
                    onapplyandresolve={applyAndResolveReviewSuggestion}
                    onresolvereviewthread={resolveReviewThread}
                    onreopenreviewthread={reopenReviewThread}
                    onrejectreviewsuggestion={rejectReviewSuggestion}
                    onmarksuggestionpending={markSuggestionPending}
                    onthreadfocus={focusReviewThread}
                    onthreadschange={onthreadschange}
                    onthreadsloaded={onthreadsloaded}
                    onclose={closeInlineDiscussion}
                    onclearselection={clearInlineReviewSelection}
                  />
                {/if}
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
        </section>
      {/each}

    {#if visibleFields.length === 0}
      <p class="py-8 text-center text-sm text-muted-foreground lg:col-span-2">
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
  </div>
</div>
