<script lang="ts">
  import { documentSummary, documentToHtml, normalizeDocumentValue } from "$lib/editor/document-schema";
  import {
    documentCompatibilitySurfaceTitle,
    documentExtensionCompatibilitySummary,
  } from "$lib/editor/document-compatibility";
  import type { ExtensionBlockType } from "$lib/api/extensions";
  import type { CollectionField } from "$lib/api/spaces";
  import type { EntryVersion, ReviewThread, ReviewThreadTargetSummary } from "$lib/api/content";
  import type { PresenceUser } from "$lib/api/collaboration";
  import {
    collaborationActivityCounts,
    collaborationActivityLabel as collaboratorActivityLabel,
  } from "$lib/collaboration/presence";
  import { Badge } from "$lib/components/ui/badge";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import * as ScrollArea from "$lib/components/ui/scroll-area";
  import { ArrowRight, Check, MessageSquareText, Search, Sparkles } from "@lucide/svelte";

  let {
    fields = [],
    leftVersion,
    rightVersion,
    layout = "side-by-side",
    leftLabel = "Earlier",
    rightLabel = "Later",
    selectedFieldName = "",
    focusedThreadId = "",
    selectedFieldCollaborators = [],
    focusedThreadCollaborators = [],
    reviewThreads = [],
    emphasizedFieldNames = [],
    emphasizedTargets = [],
    customBlocks = [],
    onselectfield,
    onopenfield,
    onreviewfield,
    onopenthread,
    onapplynextsuggestion,
    onapplynextsuggestionandresolve,
    onapplythreadsuggestion,
    onapplythreadsuggestionandresolve,
    onrejectthreadsuggestion,
    onresolvereviewthread,
    onmarksuggestionpending,
  }: {
    fields: CollectionField[];
    leftVersion: EntryVersion;
    rightVersion: EntryVersion;
    layout?: "side-by-side" | "stacked";
    leftLabel?: string;
    rightLabel?: string;
    selectedFieldName?: string;
    focusedThreadId?: string;
    selectedFieldCollaborators?: PresenceUser[];
    focusedThreadCollaborators?: PresenceUser[];
    reviewThreads?: ReviewThread[];
    emphasizedFieldNames?: string[];
    emphasizedTargets?: ReviewThreadTargetSummary[];
    customBlocks?: ExtensionBlockType[];
    onselectfield?: ((fieldName: string) => void) | undefined;
    onopenfield?: ((fieldName: string) => void) | undefined;
    onreviewfield?: ((fieldName: string) => void) | undefined;
    onopenthread?: ((threadId: string, fieldName?: string) => void) | undefined;
    onapplynextsuggestion?: ((fieldName: string) => void) | undefined;
    onapplynextsuggestionandresolve?: ((fieldName: string) => void) | undefined;
    onapplythreadsuggestion?: ((threadId: string) => void) | undefined;
    onapplythreadsuggestionandresolve?: ((threadId: string) => void) | undefined;
    onrejectthreadsuggestion?: ((threadId: string) => void) | undefined;
    onresolvereviewthread?: ((threadId: string) => void) | undefined;
    onmarksuggestionpending?: ((threadId: string) => void) | undefined;
  } = $props();

  let fieldQuery = $state("");
  let internalSelectedFieldName = $state("");
  let compareFilter = $state<"all" | "blocking" | "localized" | "rich">("all");
  let normalizedFocusedThreadId = $derived(focusedThreadId?.trim() ?? "");

  type ChangedFieldRecord = {
    field: CollectionField;
    leftValue: unknown;
    rightValue: unknown;
    leftPreview: string;
    rightPreview: string;
    changeKind: "added" | "removed" | "updated";
  };

  let changedFields = $derived.by(() =>
    fields
      .filter((field) => !fieldValuesEqual(field, leftVersion.data?.[field.name], rightVersion.data?.[field.name]))
      .map((field) => {
        const leftValue = leftVersion.data?.[field.name];
        const rightValue = rightVersion.data?.[field.name];
        return {
          field,
          leftValue,
          rightValue,
          leftPreview: summarizeValue(field, leftValue),
          rightPreview: summarizeValue(field, rightValue),
          changeKind: determineChangeKind(field, leftValue, rightValue),
        } satisfies ChangedFieldRecord;
      }),
  );
  let filteredChangedFields = $derived.by(() => {
    const query = fieldQuery.trim().toLowerCase();
    return changedFields.filter((item) => {
      if (compareFilter === "blocking" && !emphasizedFieldSet.has(item.field.name)) {
        return false;
      }
      if (compareFilter === "localized" && !item.field.localized) {
        return false;
      }
      if (compareFilter === "rich" && !fieldIsRich(item.field)) {
        return false;
      }
      if (!query) return true;
      const haystack = [
        item.field.label,
        item.field.name,
        item.field.type,
        item.leftPreview,
        item.rightPreview,
        item.field.localized ? "localized" : "shared",
      ]
        .filter(Boolean)
        .join(" ")
        .toLowerCase();
      return haystack.includes(query);
    });
  });
  let localizedChangedCount = $derived(changedFields.filter((item) => item.field.localized).length);
  let richChangedCount = $derived(changedFields.filter((item) => fieldIsRich(item.field)).length);
  let emphasizedFieldSet = $derived(new Set((emphasizedFieldNames ?? []).filter(Boolean)));
  let emphasizedTargetByField = $derived.by(() => {
    const targets = new Map<string, ReviewThreadTargetSummary>();
    for (const target of emphasizedTargets ?? []) {
      const fieldName = target.field_name?.trim() ?? "";
      if (!fieldName || targets.has(fieldName)) continue;
      targets.set(fieldName, target);
    }
    return targets;
  });
  let focusedTarget = $derived(
    normalizedFocusedThreadId
      ? (emphasizedTargets ?? []).find((target) => target.thread_id === normalizedFocusedThreadId) ?? null
      : null,
  );
  let focusedThread = $derived(
    normalizedFocusedThreadId
      ? reviewThreads.find((thread) => thread.id === normalizedFocusedThreadId) ?? null
      : null,
  );
  let focusedThreadFieldName = $derived(focusedTarget?.field_name?.trim() ?? "");
  let focusedChangedField = $derived(
    focusedThreadFieldName
      ? changedFields.find((item) => item.field.name === focusedThreadFieldName) ?? null
      : null,
  );
  let emphasizedChangedCount = $derived(
    changedFields.filter((item) => emphasizedFieldSet.has(item.field.name)).length,
  );
  let blockingFilteredFields = $derived(
    filteredChangedFields.filter((item) => emphasizedFieldSet.has(item.field.name)),
  );
  let filteredFieldNames = $derived(filteredChangedFields.map((item) => item.field.name));
  let selectedField = $derived.by(() => {
    const current = filteredChangedFields.find((item) => item.field.name === internalSelectedFieldName);
    return current ?? filteredChangedFields[0] ?? null;
  });
  let selectedFieldIndex = $derived(
    selectedField ? filteredChangedFields.findIndex((item) => item.field.name === selectedField.field.name) : -1,
  );
  let selectedBlockingFieldIndex = $derived(
    selectedField ? blockingFilteredFields.findIndex((item) => item.field.name === selectedField.field.name) : -1,
  );
  let selectedFieldSuggestionThread = $derived.by(() => {
    if (!selectedField) return null;
    if (
      focusedThread
      && focusedThread.field_name === selectedField.field.name
      && focusedThread.suggested_text?.trim()
    ) {
      return focusedThread;
    }
    return reviewThreads.find((thread) =>
      thread.status === "open"
      && thread.field_name === selectedField.field.name
      && Boolean(thread.suggested_text?.trim()),
    ) ?? null;
  });
  let focusedThreadActivityBreakdown = $derived(collaborationActivityCounts(focusedThreadCollaborators));
  let selectedFieldActivityBreakdown = $derived(collaborationActivityCounts(selectedFieldCollaborators));

  $effect(() => {
    if (selectedFieldName && selectedFieldName !== internalSelectedFieldName) {
      internalSelectedFieldName = selectedFieldName;
    }
  });

  $effect(() => {
    if (filteredFieldNames.length === 0) {
      internalSelectedFieldName = "";
      return;
    }
    if (!filteredFieldNames.includes(internalSelectedFieldName)) {
      internalSelectedFieldName = filteredFieldNames[0];
    }
  });

  function fieldValuesEqual(field: CollectionField, left: unknown, right: unknown): boolean {
    if (field.type === "document" || field.type === "blocks") {
      return JSON.stringify(normalizeDocumentValue(left)) === JSON.stringify(normalizeDocumentValue(right));
    }
    return JSON.stringify(left ?? null) === JSON.stringify(right ?? null);
  }

  function formatValue(field: CollectionField, value: unknown): string {
    if (value === null || value === undefined || value === "") return "—";
    if (field.type === "boolean") return value ? "Yes" : "No";
    if (field.type === "multiselect" && Array.isArray(value)) return value.map(String).join(", ");
    if (field.type === "relation" && Array.isArray(value)) return value.map(String).join(", ");
    if (typeof value === "object") return JSON.stringify(value, null, 2);
    return String(value);
  }

  function fieldIsRich(field: CollectionField): boolean {
    return field.type === "document" || field.type === "blocks";
  }

  function valuePresent(field: CollectionField, value: unknown): boolean {
    if (fieldIsRich(field)) {
      return documentSummary(value) !== "Empty document";
    }
    if (value === null || value === undefined || value === "") return false;
    if (Array.isArray(value)) return value.length > 0;
    if (typeof value === "object") return Object.keys(value as Record<string, unknown>).length > 0;
    return true;
  }

  function determineChangeKind(field: CollectionField, left: unknown, right: unknown): "added" | "removed" | "updated" {
    const leftPresent = valuePresent(field, left);
    const rightPresent = valuePresent(field, right);
    if (!leftPresent && rightPresent) return "added";
    if (leftPresent && !rightPresent) return "removed";
    return "updated";
  }

  function summarizeValue(field: CollectionField, value: unknown): string {
    if (fieldIsRich(field)) {
      return documentSummary(value);
    }
    const formatted = formatValue(field, value).replace(/\s+/g, " ").trim();
    if (!formatted || formatted === "—") return "Empty";
    return formatted.length > 90 ? `${formatted.slice(0, 87).trimEnd()}...` : formatted;
  }

  function fieldHtml(value: unknown): string {
    return documentToHtml(normalizeDocumentValue(value), customBlocks, "review");
  }

  function fieldCompatibilitySummary(value: unknown): string | null {
    return documentExtensionCompatibilitySummary(value, customBlocks, "review");
  }

  function selectField(fieldName: string) {
    internalSelectedFieldName = fieldName;
    onselectfield?.(fieldName);
  }

  function changeKindLabel(record: ChangedFieldRecord): string {
    switch (record.changeKind) {
      case "added":
        return "Added";
      case "removed":
        return "Removed";
      default:
        return "Updated";
    }
  }

  function nextField(offset: -1 | 1) {
    if (!selectedField || filteredChangedFields.length <= 1) return;
    const nextIndex = (selectedFieldIndex + offset + filteredChangedFields.length) % filteredChangedFields.length;
    selectField(filteredChangedFields[nextIndex].field.name);
  }

  function nextBlockingField(offset: -1 | 1) {
    if (!selectedField || blockingFilteredFields.length <= 1) return;
    const nextIndex = (selectedBlockingFieldIndex + offset + blockingFilteredFields.length) % blockingFilteredFields.length;
    selectField(blockingFilteredFields[nextIndex].field.name);
  }

  function setCompareFilter(nextFilter: "all" | "blocking" | "localized" | "rich") {
    compareFilter = nextFilter;
  }

  function blockerAnchorLabel(target: ReviewThreadTargetSummary | undefined): string | null {
    if (!target?.anchored_count) return null;
    if (target.anchored_count === 1) return "1 anchored blocker";
    return `${target.anchored_count} anchored blockers`;
  }

  function blockerSuggestionLabel(target: ReviewThreadTargetSummary | undefined): string | null {
    const labels: string[] = [];
    if (target?.suggested_count) {
      labels.push(target.suggested_count === 1 ? "1 pending suggestion" : `${target.suggested_count} pending suggestions`);
    }
    if (target?.applied_suggestion_count) {
      labels.push(
        target.applied_suggestion_count === 1
          ? "1 applied suggestion"
          : `${target.applied_suggestion_count} applied suggestions`,
      );
    }
    return labels.length > 0 ? labels.join(" · ") : null;
  }

  function isFocusedThreadField(fieldName: string): boolean {
    return Boolean(
      normalizedFocusedThreadId
        && focusedTarget?.thread_id === normalizedFocusedThreadId
        && focusedThreadFieldName === fieldName,
    );
  }

  function openFocusedThread() {
    if (focusedTarget?.thread_id) {
      onopenthread?.(focusedTarget.thread_id, focusedThreadFieldName || undefined);
      return;
    }
    if (focusedThreadFieldName) {
      onreviewfield?.(focusedThreadFieldName);
    }
  }

  function hasPendingSuggestion(target: ReviewThreadTargetSummary | undefined | null): boolean {
    return (target?.suggested_count ?? 0) > 0;
  }

  function applyNextSuggestion(fieldName: string | undefined) {
    if (!fieldName) return;
    onapplynextsuggestion?.(fieldName);
  }

  function applyNextSuggestionAndResolve(fieldName: string | undefined) {
    if (!fieldName) return;
    onapplynextsuggestionandresolve?.(fieldName);
  }

  function applyFocusedThreadSuggestion(resolveAfterApply = false) {
    if (!focusedThread?.id) return;
    if (resolveAfterApply) {
      onapplythreadsuggestionandresolve?.(focusedThread.id);
      return;
    }
    onapplythreadsuggestion?.(focusedThread.id);
  }

  function rejectFocusedThreadSuggestion() {
    if (!focusedThread?.id) return;
    onrejectthreadsuggestion?.(focusedThread.id);
  }

  function resolveFocusedThread() {
    if (!focusedThread?.id) return;
    onresolvereviewthread?.(focusedThread.id);
  }

  function selectedSuggestionStatus(thread: ReviewThread | null): string | null {
    if (!thread?.suggested_text?.trim()) return null;
    return thread.suggestion_applied_at ? "Applied suggestion" : "Pending suggestion";
  }

  function collaboratorInitials(user: PresenceUser): string {
    return user.name.split(" ").map((part) => part[0] ?? "").join("").slice(0, 2).toUpperCase();
  }

</script>

<div class="space-y-4">
  {#if changedFields.length === 0}
    <div class="rounded-lg border bg-muted/20 px-4 py-6 text-center text-sm text-muted-foreground">
      No differences found between these versions.
    </div>
  {:else}
    <div class="grid gap-4 xl:grid-cols-[300px_minmax(0,1fr)]">
      <aside class="space-y-4">
        <div class="grid gap-3 sm:grid-cols-3 xl:grid-cols-1">
          <div class="rounded-xl border bg-card p-3">
            <p class="text-[11px] font-medium uppercase tracking-[0.12em] text-muted-foreground">Changed Fields</p>
            <p class="mt-2 text-2xl font-semibold">{changedFields.length}</p>
          </div>
          <div class="rounded-xl border bg-card p-3">
            <p class="text-[11px] font-medium uppercase tracking-[0.12em] text-muted-foreground">Localized</p>
            <p class="mt-2 text-2xl font-semibold">{localizedChangedCount}</p>
          </div>
          <div class="rounded-xl border bg-card p-3">
            <p class="text-[11px] font-medium uppercase tracking-[0.12em] text-muted-foreground">Rich Content</p>
            <p class="mt-2 text-2xl font-semibold">{richChangedCount}</p>
          </div>
          {#if emphasizedChangedCount > 0}
            <div class="rounded-xl border bg-card p-3">
              <p class="text-[11px] font-medium uppercase tracking-[0.12em] text-muted-foreground">Blocking</p>
              <p class="mt-2 text-2xl font-semibold">{emphasizedChangedCount}</p>
            </div>
          {/if}
        </div>

        {#if focusedTarget}
          <div class="rounded-xl border border-primary/30 bg-primary/5 p-3">
            <div class="flex flex-wrap items-center gap-2">
              <p class="text-[11px] font-medium uppercase tracking-[0.12em] text-muted-foreground">Focused Thread</p>
              <Badge variant="default" class="text-[10px]">Thread focus</Badge>
              {#if focusedChangedField?.field.localized}
                <Badge variant="outline" class="text-[10px]">Localized</Badge>
              {/if}
            </div>
            <div class="mt-3 flex flex-wrap items-center gap-2">
              <p class="text-sm font-medium text-foreground">
                {focusedChangedField?.field.label || focusedThreadFieldName || "Entry review"}
              </p>
              {#if blockerAnchorLabel(focusedTarget)}
                <Badge variant="outline" class="text-[10px]">{blockerAnchorLabel(focusedTarget)}</Badge>
              {/if}
              {#if blockerSuggestionLabel(focusedTarget)}
                <Badge variant="outline" class="text-[10px]">{blockerSuggestionLabel(focusedTarget)}</Badge>
              {/if}
            </div>
            {#if focusedTarget.anchor_quote}
              <div class="mt-3 rounded-lg border border-dashed bg-background/70 px-3 py-2 text-sm text-muted-foreground">
                <p class="text-[11px] font-medium uppercase tracking-[0.12em] text-muted-foreground">Original quoted text</p>
                <p class="mt-2 whitespace-pre-wrap text-foreground">"{focusedTarget.anchor_quote}"</p>
              </div>
            {/if}
            {#if focusedThread?.suggested_text?.trim()}
              <div class="mt-3 rounded-lg border border-dashed bg-background/70 px-3 py-2 text-sm text-muted-foreground">
                <div class="flex flex-wrap items-center gap-2">
                  <p class="text-[11px] font-medium uppercase tracking-[0.12em] text-muted-foreground">Tracked change</p>
                  <Badge variant={focusedThread.suggestion_applied_at ? "secondary" : "outline"} class="text-[10px]">
                    {selectedSuggestionStatus(focusedThread)}
                  </Badge>
                </div>
                <div class="mt-2 grid gap-2 md:grid-cols-2">
                  <div class="rounded-md border bg-muted/20 px-3 py-2">
                    <p class="text-[10px] font-medium uppercase tracking-[0.12em] text-muted-foreground">Original</p>
                    <p class="mt-1 whitespace-pre-wrap text-foreground">
                      {focusedThread.anchor?.quote || focusedTarget.anchor_quote || "No quote available"}
                    </p>
                  </div>
                  <div class="rounded-md border bg-background px-3 py-2">
                    <p class="text-[10px] font-medium uppercase tracking-[0.12em] text-muted-foreground">Suggested</p>
                    <p class="mt-1 whitespace-pre-wrap text-foreground">{focusedThread.suggested_text}</p>
                  </div>
                </div>
              </div>
            {/if}
            {#if focusedThreadCollaborators.length > 0}
              <div class="mt-3 rounded-lg border border-dashed bg-background/70 px-3 py-2 text-sm text-muted-foreground">
                <div class="flex flex-wrap items-center gap-2">
                  <p class="text-[11px] font-medium uppercase tracking-[0.12em] text-muted-foreground">Active collaborators</p>
                  <Badge variant="outline" class="text-[10px]">{focusedThreadCollaborators.length} in this field</Badge>
                  {#each focusedThreadActivityBreakdown as item}
                    <Badge variant="outline" class="text-[10px]">{item.count} {item.label.toLowerCase()}</Badge>
                  {/each}
                </div>
                <div class="mt-2 flex flex-wrap items-center gap-2">
                  {#each focusedThreadCollaborators.slice(0, 4) as collaborator}
                    <div class="flex items-center gap-2 rounded-full border bg-background px-2.5 py-1 text-[11px]">
                      <span class="inline-flex size-5 items-center justify-center rounded-full bg-muted font-medium text-foreground">
                        {collaboratorInitials(collaborator)}
                      </span>
                      <span class="font-medium text-foreground">{collaborator.name}</span>
                      <span>{collaboratorActivityLabel(collaborator)}</span>
                    </div>
                  {/each}
                </div>
              </div>
            {/if}
            <div class="mt-3 flex flex-wrap items-center gap-2">
              {#if focusedThreadFieldName}
                <Button variant="outline" size="sm" onclick={() => selectField(focusedThreadFieldName)}>
                  Focus field
                </Button>
              {/if}
              {#if focusedThread?.suggested_text?.trim() && !focusedThread.suggestion_applied_at}
                {#if onapplythreadsuggestionandresolve}
                  <Button variant="default" size="sm" onclick={() => applyFocusedThreadSuggestion(true)}>
                    <Check class="size-3.5" />
                    Accept suggestion
                  </Button>
                {/if}
                {#if onapplythreadsuggestion}
                  <Button variant="outline" size="sm" onclick={() => applyFocusedThreadSuggestion(false)}>
                    <Sparkles class="size-3.5" />
                    Apply only
                  </Button>
                {/if}
                {#if onrejectthreadsuggestion}
                  <Button variant="outline" size="sm" onclick={rejectFocusedThreadSuggestion}>
                    Reject suggestion
                  </Button>
                {/if}
              {:else if focusedThread?.suggested_text?.trim() && focusedThread.suggestion_applied_at}
                {#if onresolvereviewthread}
                  <Button variant="default" size="sm" onclick={resolveFocusedThread}>
                    Resolve applied suggestion
                  </Button>
                {/if}
                {#if onmarksuggestionpending}
                  <Button variant="outline" size="sm" onclick={() => focusedThread?.id && onmarksuggestionpending?.(focusedThread.id)}>
                    Mark pending
                  </Button>
                {/if}
              {:else if focusedThread?.id && onresolvereviewthread}
                <Button variant="default" size="sm" onclick={resolveFocusedThread}>
                  Resolve comment
                </Button>
              {/if}
              {#if hasPendingSuggestion(focusedTarget)}
                {#if onapplynextsuggestionandresolve}
                  <Button variant="outline" size="sm" onclick={() => applyNextSuggestionAndResolve(focusedThreadFieldName)}>
                    <Check class="size-3.5" />
                    Apply + resolve
                  </Button>
                {/if}
                {#if onapplynextsuggestion}
                  <Button variant="outline" size="sm" onclick={() => applyNextSuggestion(focusedThreadFieldName)}>
                    <Sparkles class="size-3.5" />
                    Apply suggestion
                  </Button>
                {/if}
              {/if}
              <Button variant="outline" size="sm" onclick={openFocusedThread}>
                <MessageSquareText class="size-3.5" />
                Open thread
              </Button>
            </div>
          </div>
        {/if}

        <div class="rounded-xl border bg-card p-3">
          <div class="mb-3 flex flex-wrap items-center gap-2">
            <Badge variant="outline">{leftLabel}</Badge>
            <Badge variant="outline">{rightLabel}</Badge>
            {#if emphasizedChangedCount > 0}
              <Badge variant="secondary">{emphasizedChangedCount} blocking</Badge>
            {/if}
          </div>
          <div class="mb-3 flex flex-wrap items-center gap-2">
            <Button
              variant={compareFilter === "all" ? "default" : "outline"}
              size="sm"
              onclick={() => setCompareFilter("all")}
            >
              All
            </Button>
            {#if emphasizedChangedCount > 0}
              <Button
                variant={compareFilter === "blocking" ? "default" : "outline"}
                size="sm"
                onclick={() => setCompareFilter("blocking")}
              >
                Blocking
              </Button>
            {/if}
            {#if localizedChangedCount > 0}
              <Button
                variant={compareFilter === "localized" ? "default" : "outline"}
                size="sm"
                onclick={() => setCompareFilter("localized")}
              >
                Localized
              </Button>
            {/if}
            {#if richChangedCount > 0}
              <Button
                variant={compareFilter === "rich" ? "default" : "outline"}
                size="sm"
                onclick={() => setCompareFilter("rich")}
              >
                Rich
              </Button>
            {/if}
          </div>
          <div class="relative">
            <Search class="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
            <Input
              value={fieldQuery}
              oninput={(event) => (fieldQuery = event.currentTarget.value)}
              placeholder="Search changed fields"
              class="pl-9"
            />
          </div>
          <ScrollArea.Root class="mt-3 h-[min(58vh,720px)]">
            <div class="space-y-2 pr-3">
              {#if filteredChangedFields.length === 0}
                <div class="rounded-lg border border-dashed px-3 py-6 text-center text-sm text-muted-foreground">
                  No changed fields match this search.
                </div>
              {:else}
                {#each filteredChangedFields as item}
                  <button
                    class={`w-full rounded-xl border px-3 py-3 text-left transition-colors hover:bg-muted/40 ${selectedField?.field.name === item.field.name ? "border-primary bg-primary/5 ring-1 ring-primary/20" : "bg-background"}`}
                    onclick={() => selectField(item.field.name)}
                  >
                    <div class="flex flex-wrap items-center gap-2">
                      <p class="text-sm font-medium">{item.field.label || item.field.name}</p>
                      <Badge variant="secondary" class="text-[10px]">{changeKindLabel(item)}</Badge>
                      {#if emphasizedFieldSet.has(item.field.name)}
                        <Badge variant="default" class="text-[10px]">Blocking</Badge>
                      {/if}
                      {#if isFocusedThreadField(item.field.name)}
                        <Badge variant="default" class="text-[10px]">Focused thread</Badge>
                      {/if}
                      {#if blockerAnchorLabel(emphasizedTargetByField.get(item.field.name))}
                        <Badge variant="outline" class="text-[10px]">{blockerAnchorLabel(emphasizedTargetByField.get(item.field.name))}</Badge>
                      {/if}
                      {#if blockerSuggestionLabel(emphasizedTargetByField.get(item.field.name))}
                        <Badge variant="outline" class="text-[10px]">{blockerSuggestionLabel(emphasizedTargetByField.get(item.field.name))}</Badge>
                      {/if}
                      {#if item.field.localized}
                        <Badge variant="outline" class="text-[10px]">Localized</Badge>
                      {/if}
                    </div>
                    <p class="mt-1 text-[11px] uppercase tracking-[0.12em] text-muted-foreground">{item.field.type}</p>
                    <div class="mt-3 space-y-2 text-xs text-muted-foreground">
                      <p class="line-clamp-2">
                        <span class="font-medium text-foreground/80">{leftLabel}:</span>
                        {item.leftPreview}
                      </p>
                      <p class="line-clamp-2">
                        <span class="font-medium text-foreground/80">{rightLabel}:</span>
                        {item.rightPreview}
                      </p>
                    </div>
                  </button>
                {/each}
              {/if}
            </div>
          </ScrollArea.Root>
        </div>
      </aside>

      <div class="min-w-0">
        {#if selectedField}
          <section class="rounded-xl border bg-card">
            <header class="space-y-4 border-b px-4 py-4">
              <div class="flex flex-wrap items-start justify-between gap-3">
                <div class="space-y-2">
                  <div class="flex flex-wrap items-center gap-2">
                    <h3 class="text-base font-semibold">{selectedField.field.label || selectedField.field.name}</h3>
                    <Badge variant="secondary">{changeKindLabel(selectedField)}</Badge>
                    {#if emphasizedFieldSet.has(selectedField.field.name)}
                      <Badge variant="default">Blocking field</Badge>
                    {/if}
                    {#if isFocusedThreadField(selectedField.field.name)}
                      <Badge variant="default">Focused thread</Badge>
                    {/if}
                    <Badge variant="outline">{selectedField.field.type}</Badge>
                    <Badge variant="outline">{selectedField.field.localized ? "Localized field" : "Shared field"}</Badge>
                  </div>
                  <p class="text-sm text-muted-foreground">
                    Reviewing field {selectedFieldIndex + 1} of {filteredChangedFields.length}.
                  </p>
                  {#if emphasizedFieldSet.has(selectedField.field.name)}
                    <p class="text-sm text-muted-foreground">
                      This field is actively blocking approval or live actions.
                    </p>
                  {/if}
                  {#if emphasizedTargetByField.get(selectedField.field.name)?.anchor_quote}
                    <div class="max-w-2xl rounded-lg border border-dashed bg-muted/20 px-3 py-2 text-sm text-muted-foreground">
                      <p class="text-[11px] font-medium uppercase tracking-[0.12em] text-muted-foreground">Anchored blocker</p>
                      <p class="mt-2 whitespace-pre-wrap text-foreground">"{emphasizedTargetByField.get(selectedField.field.name)?.anchor_quote}"</p>
                    </div>
                  {/if}
                  {#if blockerSuggestionLabel(emphasizedTargetByField.get(selectedField.field.name))}
                    <p class="text-sm text-muted-foreground">
                      {blockerSuggestionLabel(emphasizedTargetByField.get(selectedField.field.name))} tracked for this blocking field.
                    </p>
                  {/if}
                  {#if isFocusedThreadField(selectedField.field.name) && focusedTarget?.anchor_quote}
                    <p class="text-sm text-muted-foreground">
                      The current compare focus is tied to an exact quoted review thread in this field.
                    </p>
                  {/if}
                  {#if hasPendingSuggestion(emphasizedTargetByField.get(selectedField.field.name))}
                    <p class="text-sm text-muted-foreground">
                      Pending suggestions are available for this field directly from the compare workspace.
                    </p>
                  {/if}
                  {#if selectedFieldSuggestionThread?.suggested_text?.trim()}
                    <div class="max-w-2xl rounded-lg border border-dashed bg-background/70 px-3 py-2 text-sm text-muted-foreground">
                      <div class="flex flex-wrap items-center gap-2">
                        <p class="text-[11px] font-medium uppercase tracking-[0.12em] text-muted-foreground">Tracked change preview</p>
                        <Badge
                          variant={selectedFieldSuggestionThread.suggestion_applied_at ? "secondary" : "outline"}
                          class="text-[10px]">
                          {selectedSuggestionStatus(selectedFieldSuggestionThread)}
                        </Badge>
                      </div>
                      <div class="mt-2 grid gap-2 md:grid-cols-2">
                        <div class="rounded-md border bg-muted/20 px-3 py-2">
                          <p class="text-[10px] font-medium uppercase tracking-[0.12em] text-muted-foreground">Original</p>
                          <p class="mt-1 whitespace-pre-wrap text-foreground">
                            {selectedFieldSuggestionThread.anchor?.quote || "No quote available"}
                          </p>
                        </div>
                        <div class="rounded-md border bg-background px-3 py-2">
                          <p class="text-[10px] font-medium uppercase tracking-[0.12em] text-muted-foreground">Suggested</p>
                          <p class="mt-1 whitespace-pre-wrap text-foreground">{selectedFieldSuggestionThread.suggested_text}</p>
                        </div>
                      </div>
                    </div>
                  {/if}
                  {#if selectedFieldCollaborators.length > 0}
                    <div class="max-w-2xl rounded-lg border border-dashed bg-background/70 px-3 py-2 text-sm text-muted-foreground">
                      <div class="flex flex-wrap items-center gap-2">
                        <p class="text-[11px] font-medium uppercase tracking-[0.12em] text-muted-foreground">Live session</p>
                        <Badge variant="outline" class="text-[10px]">{selectedFieldCollaborators.length} active</Badge>
                        {#each selectedFieldActivityBreakdown as item}
                          <Badge variant="outline" class="text-[10px]">{item.count} {item.label.toLowerCase()}</Badge>
                        {/each}
                      </div>
                      <p class="mt-2">
                        {selectedFieldCollaborators[0].name}
                        {#if selectedFieldCollaborators.length > 1}
                          {" "}and {selectedFieldCollaborators.length - 1} other collaborator{selectedFieldCollaborators.length - 1 === 1 ? "" : "s"}
                        {/if}
                        {" "}are active in this field while you review.
                      </p>
                      <div class="mt-2 flex flex-wrap items-center gap-2">
                        {#each selectedFieldCollaborators.slice(0, 4) as collaborator}
                          <div class="flex items-center gap-2 rounded-full border bg-background px-2.5 py-1 text-[11px]">
                            <span class="inline-flex size-5 items-center justify-center rounded-full bg-muted font-medium text-foreground">
                              {collaboratorInitials(collaborator)}
                            </span>
                            <span class="font-medium text-foreground">{collaborator.name}</span>
                            <span>{collaboratorActivityLabel(collaborator)}</span>
                          </div>
                        {/each}
                      </div>
                    </div>
                  {/if}
                </div>
                <div class="flex flex-wrap items-center gap-2">
                  <Button variant="outline" size="sm" onclick={() => nextField(-1)} disabled={filteredChangedFields.length <= 1}>
                    Previous
                  </Button>
                  <Button variant="outline" size="sm" onclick={() => nextField(1)} disabled={filteredChangedFields.length <= 1}>
                    Next
                  </Button>
                  {#if blockingFilteredFields.length > 0}
                    <Button variant="outline" size="sm" onclick={() => nextBlockingField(-1)} disabled={blockingFilteredFields.length <= 1}>
                      Previous blocker
                    </Button>
                    <Button variant="outline" size="sm" onclick={() => nextBlockingField(1)} disabled={blockingFilteredFields.length <= 1}>
                      Next blocker
                    </Button>
                  {/if}
                  <Button variant="outline" size="sm" onclick={() => onopenfield?.(selectedField.field.name)}>
                    <ArrowRight class="size-3.5" />
                    Jump to field
                  </Button>
                  <Button variant="outline" size="sm" onclick={() => onreviewfield?.(selectedField.field.name)}>
                    <MessageSquareText class="size-3.5" />
                    Open review
                  </Button>
                  {#if hasPendingSuggestion(emphasizedTargetByField.get(selectedField.field.name))}
                    {#if selectedFieldSuggestionThread?.id && !selectedFieldSuggestionThread.suggestion_applied_at}
                      {#if onapplythreadsuggestionandresolve}
                        <Button variant="default" size="sm" onclick={() => onapplythreadsuggestionandresolve?.(selectedFieldSuggestionThread.id)}>
                          <Check class="size-3.5" />
                          Accept preview suggestion
                        </Button>
                      {/if}
                      {#if onapplythreadsuggestion}
                        <Button variant="outline" size="sm" onclick={() => onapplythreadsuggestion?.(selectedFieldSuggestionThread.id)}>
                          <Sparkles class="size-3.5" />
                          Apply only
                        </Button>
                      {/if}
                      {#if onrejectthreadsuggestion}
                        <Button variant="outline" size="sm" onclick={() => onrejectthreadsuggestion?.(selectedFieldSuggestionThread.id)}>
                          Reject suggestion
                        </Button>
                      {/if}
                    {:else if selectedFieldSuggestionThread?.id && selectedFieldSuggestionThread.suggestion_applied_at}
                      {#if onresolvereviewthread}
                        <Button variant="default" size="sm" onclick={() => onresolvereviewthread?.(selectedFieldSuggestionThread.id)}>
                          Resolve applied suggestion
                        </Button>
                      {/if}
                      {#if onmarksuggestionpending}
                        <Button variant="outline" size="sm" onclick={() => onmarksuggestionpending?.(selectedFieldSuggestionThread.id)}>
                          Mark pending
                        </Button>
                      {/if}
                    {/if}
                    {#if onapplynextsuggestionandresolve}
                      <Button variant="outline" size="sm" onclick={() => applyNextSuggestionAndResolve(selectedField.field.name)}>
                        <Check class="size-3.5" />
                        Apply + resolve
                      </Button>
                    {/if}
                    {#if onapplynextsuggestion}
                      <Button variant="outline" size="sm" onclick={() => applyNextSuggestion(selectedField.field.name)}>
                        <Sparkles class="size-3.5" />
                        Apply suggestion
                      </Button>
                    {/if}
                  {/if}
                  {#if isFocusedThreadField(selectedField.field.name)}
                    <Button variant="outline" size="sm" onclick={openFocusedThread}>
                      <MessageSquareText class="size-3.5" />
                      Open focused thread
                    </Button>
                  {/if}
                </div>
              </div>

              <div class="grid gap-3 lg:grid-cols-2">
                <div class="rounded-lg border bg-muted/20 p-3 text-sm">
                  <p class="text-[11px] font-medium uppercase tracking-[0.12em] text-muted-foreground">{leftLabel}</p>
                  <p class="mt-2 line-clamp-3 text-muted-foreground">{selectedField.leftPreview}</p>
                </div>
                <div class="rounded-lg border bg-muted/20 p-3 text-sm">
                  <p class="text-[11px] font-medium uppercase tracking-[0.12em] text-muted-foreground">{rightLabel}</p>
                  <p class="mt-2 line-clamp-3 text-muted-foreground">{selectedField.rightPreview}</p>
                </div>
              </div>
            </header>

            {#if layout === "side-by-side"}
              <div class="grid gap-px bg-border lg:grid-cols-2">
                <div class="bg-background p-4">
                  <p class="mb-3 text-xs font-medium text-muted-foreground">{leftLabel}</p>
                  {#if fieldIsRich(selectedField.field)}
                    {#if fieldCompatibilitySummary(selectedField.leftValue)}
                      <p class="mb-2 text-[11px] text-amber-700">
                        {documentCompatibilitySurfaceTitle("review")}: {fieldCompatibilitySummary(selectedField.leftValue)}
                      </p>
                    {/if}
                    <div class="editor-document min-h-16 rounded-lg border bg-muted/10 p-4">
                      {@html fieldHtml(selectedField.leftValue)}
                    </div>
                  {:else}
                    <pre class="whitespace-pre-wrap break-words rounded-lg border bg-muted/10 p-4 text-sm">{formatValue(selectedField.field, selectedField.leftValue)}</pre>
                  {/if}
                </div>
                <div class="bg-background p-4">
                  <p class="mb-3 text-xs font-medium text-muted-foreground">{rightLabel}</p>
                  {#if fieldIsRich(selectedField.field)}
                    {#if fieldCompatibilitySummary(selectedField.rightValue)}
                      <p class="mb-2 text-[11px] text-amber-700">
                        {documentCompatibilitySurfaceTitle("review")}: {fieldCompatibilitySummary(selectedField.rightValue)}
                      </p>
                    {/if}
                    <div class="editor-document min-h-16 rounded-lg border bg-muted/10 p-4">
                      {@html fieldHtml(selectedField.rightValue)}
                    </div>
                  {:else}
                    <pre class="whitespace-pre-wrap break-words rounded-lg border bg-muted/10 p-4 text-sm">{formatValue(selectedField.field, selectedField.rightValue)}</pre>
                  {/if}
                </div>
              </div>
            {:else}
              <div class="space-y-3 p-4">
                <div>
                  <p class="mb-2 text-xs font-medium text-muted-foreground">{leftLabel}</p>
                  {#if fieldIsRich(selectedField.field)}
                    {#if fieldCompatibilitySummary(selectedField.leftValue)}
                      <p class="mb-2 text-[11px] text-amber-700">
                        {documentCompatibilitySurfaceTitle("review")}: {fieldCompatibilitySummary(selectedField.leftValue)}
                      </p>
                    {/if}
                    <div class="editor-document min-h-16 rounded-lg border bg-muted/10 p-4">
                      {@html fieldHtml(selectedField.leftValue)}
                    </div>
                  {:else}
                    <pre class="whitespace-pre-wrap break-words rounded-lg border bg-muted/10 p-4 text-sm">{formatValue(selectedField.field, selectedField.leftValue)}</pre>
                  {/if}
                </div>
                <div>
                  <p class="mb-2 text-xs font-medium text-muted-foreground">{rightLabel}</p>
                  {#if fieldIsRich(selectedField.field)}
                    {#if fieldCompatibilitySummary(selectedField.rightValue)}
                      <p class="mb-2 text-[11px] text-amber-700">
                        {documentCompatibilitySurfaceTitle("review")}: {fieldCompatibilitySummary(selectedField.rightValue)}
                      </p>
                    {/if}
                    <div class="editor-document min-h-16 rounded-lg border bg-muted/10 p-4">
                      {@html fieldHtml(selectedField.rightValue)}
                    </div>
                  {:else}
                    <pre class="whitespace-pre-wrap break-words rounded-lg border bg-muted/10 p-4 text-sm">{formatValue(selectedField.field, selectedField.rightValue)}</pre>
                  {/if}
                </div>
              </div>
            {/if}
          </section>
        {/if}
      </div>
    </div>
  {/if}
</div>
