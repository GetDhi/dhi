<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import {
    contentApi,
    type EntryVersion,
    type EntryDiff,
  } from "$lib/api/content";
  import type { ExtensionBlockType } from "$lib/api/extensions";
  import type { CollectionField } from "$lib/api/spaces";
  import { documentToHtml, normalizeDocumentValue } from "$lib/editor/document-schema";
  import {
    documentCompatibilitySurfaceTitle,
    documentExtensionCompatibilitySummary,
  } from "$lib/editor/document-compatibility";
  import { Button } from "$lib/components/ui/button";
  import * as Card from "$lib/components/ui/card";
  import * as Dialog from "$lib/components/ui/dialog";
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
  import { Badge } from "$lib/components/ui/badge";
  import * as Tooltip from "$lib/components/ui/tooltip";
  import {
    History,
    RotateCcw,
    GitCompare,
    Loader2,
    ChevronRight,
  } from "@lucide/svelte";

  let {
    collectionName,
    entryId,
    currentVersion,
    fields = [],
    customBlocks = [],
    onrestored,
    oncompare,
  }: {
    collectionName: string;
    entryId: string;
    currentVersion: number;
    fields?: CollectionField[];
    customBlocks?: ExtensionBlockType[];
    onrestored?: () => void;
    oncompare?: (params: { leftVersion: number; rightVersion: number }) => void;
  } = $props();

  let versions: EntryVersion[] = $state([]);
  let loading = $state(false);
  let showPanel = $state(false);
  let selectedVersion = $state<EntryVersion | null>(null);

  // Diff state
  let showDiff = $state(false);
  let diff = $state<EntryDiff | null>(null);
  let diffLoading = $state(false);
  let diffLeft = $state(0);
  let diffRight = $state(0);

  // Restore state
  let showRestoreDialog = $state(false);
  let restoreVersion = $state(0);
  let restoring = $state(false);
  let restorePreview = $state<EntryVersion | null>(null);
  let fieldMap = $derived(new Map(fields.map((field) => [field.name, field])));

  async function loadVersions() {
    if (!app.currentSpace) return;
    loading = true;
    try {
      const res = await contentApi.listVersions(
        app.currentSpace.slug,
        collectionName,
        entryId,
      );
      versions = res.versions ?? [];
      if (!selectedVersion && versions.length > 0) {
        selectedVersion = versions[0];
      }
    } catch {
      toast.error("Failed to load version history");
    } finally {
      loading = false;
    }
  }

  function togglePanel() {
    showPanel = !showPanel;
    if (showPanel && versions.length === 0) {
      loadVersions();
    }
  }

  async function viewDiff(left: number, right: number) {
    if (oncompare) {
      oncompare({ leftVersion: left, rightVersion: right });
      return;
    }
    if (!app.currentSpace) return;
    diffLeft = left;
    diffRight = right;
    diffLoading = true;
    showDiff = true;
    try {
      diff = await contentApi.diffVersions(
        app.currentSpace.slug,
        collectionName,
        entryId,
        left,
        right,
      );
    } catch {
      toast.error("Failed to load diff");
      showDiff = false;
    } finally {
      diffLoading = false;
    }
  }

  async function handleRestore() {
    if (!app.currentSpace) return;
    restoring = true;
    try {
      await contentApi.restoreVersion(
        app.currentSpace.slug,
        collectionName,
        entryId,
        restoreVersion,
        currentVersion,
      );
      toast.success(`Restored to version ${restoreVersion}`);
      showRestoreDialog = false;
      onrestored?.();
    } catch {
      toast.error("Failed to restore version");
    } finally {
      restoring = false;
    }
  }

  function openRestore(version: EntryVersion) {
    restoreVersion = version.version;
    restorePreview = version;
    showRestoreDialog = true;
  }

  function formatDate(dateStr: string): string {
    return new Date(dateStr).toLocaleString(undefined, {
      month: "short",
      day: "numeric",
      hour: "2-digit",
      minute: "2-digit",
    });
  }

  function formatDiffValue(val: unknown): string {
    if (val === null || val === undefined) return "(empty)";
    if (typeof val === "object") return JSON.stringify(val, null, 2);
    return String(val);
  }

  function formatMaybeDate(value: string | null | undefined): string {
    if (!value) return "—";
    return formatDate(value);
  }

  function fieldDefinition(name: string): CollectionField | undefined {
    return fieldMap.get(name);
  }

  function fieldLabel(name: string): string {
    return fieldDefinition(name)?.label || name;
  }

  function fieldIsRich(name: string): boolean {
    const field = fieldDefinition(name);
    return field?.type === "document" || field?.type === "blocks";
  }

  function renderRichValue(value: unknown): string {
    return documentToHtml(normalizeDocumentValue(value), customBlocks, "diff");
  }

  function diffCompatibilitySummary(value: unknown): string | null {
    return documentExtensionCompatibilitySummary(value, customBlocks, "diff");
  }

  function orderedDiffEntries<T>(record: Record<string, T> | undefined): Array<[string, T]> {
    const source = record ?? {};
    const entries = Object.entries(source);
    const visible = entries.filter(([key]) => fieldMap.has(key));
    visible.sort((a, b) => fields.findIndex((field) => field.name === a[0]) - fields.findIndex((field) => field.name === b[0]));
    return visible;
  }

  function hiddenDiffCount(record: Record<string, unknown> | undefined): number {
    return Object.keys(record ?? {}).filter((key) => !fieldMap.has(key)).length;
  }

  function versionCompatibilitySummary(version: EntryVersion | null): string | null {
    if (!version) return null;
    const parts: string[] = [];
    for (const field of fields) {
      if (field.type !== "document" && field.type !== "blocks") continue;
      const summary = documentExtensionCompatibilitySummary(version.data?.[field.name], customBlocks, "restore");
      if (summary) {
        parts.push(`${field.label || field.name}: ${summary}`);
      }
    }
    return parts.length ? parts.join(" • ") : null;
  }

  let canRestoreVersions = $derived(Boolean(app.currentSpace?.capabilities?.restore_versions));
</script>

<!-- Toggle button -->
<Button variant="outline" size="sm" class="w-full" onclick={togglePanel}>
  <History class="mr-2 size-4" />
  Version history
  <ChevronRight
    class="ml-auto size-4 transition-transform {showPanel
      ? 'rotate-90'
      : ''}"
  />
</Button>

<!-- Version list -->
{#if showPanel}
  <Card.Root>
    <Card.Content class="space-y-2 pt-4">
      {#if loading}
        <div class="flex items-center justify-center py-4">
          <Loader2 class="size-4 animate-spin text-muted-foreground" />
        </div>
      {:else if versions.length === 0}
        <p class="py-4 text-center text-xs text-muted-foreground">
          No version history
        </p>
      {:else}
        <div class="grid gap-3 lg:grid-cols-[minmax(0,1fr)_16rem]">
          <div class="space-y-1">
            {#each versions as ver}
              <button
                type="button"
                class="flex w-full items-center gap-2 rounded-md px-2 py-2 text-left text-xs transition-colors {selectedVersion?.version === ver.version ? 'bg-primary/10 ring-1 ring-primary/20' : 'hover:bg-muted'}"
                onclick={() => (selectedVersion = ver)}
              >
                <div class="min-w-0 flex-1">
                  <div class="flex items-center gap-1.5">
                    <span class="font-medium">v{ver.version}</span>
                    <Badge
                      variant={ver.status === "published"
                        ? "default"
                        : ver.status === "scheduled"
                          ? "outline"
                          : "secondary"}
                      class="h-4 px-1 text-[10px]"
                    >
                      {ver.status}
                    </Badge>
                    {#if ver.version === currentVersion}
                      <span class="text-[10px] text-primary">current</span>
                    {/if}
                  </div>
                  <p class="text-muted-foreground">
                    {formatDate(ver.created_at)}
                  </p>
                </div>
                <div class="flex gap-0.5">
                  {#if ver.version < currentVersion}
                    <Tooltip.Root>
                      <Tooltip.Trigger>
                        {#snippet child({ props })}
                          <Button
                            {...props}
                            variant="ghost"
                            size="sm"
                            class="size-6 p-0"
                            onclick={(event) => {
                              event.stopPropagation();
                              viewDiff(ver.version, currentVersion);
                            }}
                          >
                            <GitCompare class="size-3" />
                          </Button>
                        {/snippet}
                      </Tooltip.Trigger>
                      <Tooltip.Content>Compare with current</Tooltip.Content>
                    </Tooltip.Root>
                    {#if canRestoreVersions}
                      <Tooltip.Root>
                        <Tooltip.Trigger>
                          {#snippet child({ props })}
                            <Button
                              {...props}
                              variant="ghost"
                              size="sm"
                              class="size-6 p-0"
                              onclick={(event) => {
                                event.stopPropagation();
                                openRestore(ver);
                              }}
                            >
                              <RotateCcw class="size-3" />
                            </Button>
                          {/snippet}
                        </Tooltip.Trigger>
                        <Tooltip.Content>Restore this version</Tooltip.Content>
                      </Tooltip.Root>
                    {/if}
                  {/if}
                </div>
              </button>
            {/each}
          </div>
          {#if selectedVersion}
            <div class="rounded-lg border bg-muted/20 p-3 text-xs">
              <p class="font-medium">Selected version</p>
              <div class="mt-3 space-y-2 text-muted-foreground">
                <div class="flex justify-between gap-3">
                  <span>Version</span>
                  <span class="font-medium text-foreground">v{selectedVersion.version}</span>
                </div>
                <div class="flex justify-between gap-3">
                  <span>Status</span>
                  <span>{selectedVersion.status}</span>
                </div>
                <div class="flex justify-between gap-3">
                  <span>Locale</span>
                  <span>{selectedVersion.locale}</span>
                </div>
                <div class="flex justify-between gap-3">
                  <span>Comments</span>
                  <span>{selectedVersion.comment_mode}</span>
                </div>
                <div class="flex justify-between gap-3">
                  <span>Created</span>
                  <span>{formatDate(selectedVersion.created_at)}</span>
                </div>
                <div class="flex justify-between gap-3">
                  <span>Scheduled</span>
                  <span>{selectedVersion.scheduled_at ? formatDate(selectedVersion.scheduled_at) : "—"}</span>
                </div>
                <div class="flex justify-between gap-3">
                  <span>Published</span>
                  <span>{selectedVersion.published_at ? formatDate(selectedVersion.published_at) : "—"}</span>
                </div>
                <div class="flex justify-between gap-3">
                  <span>Changed fields</span>
                  <span>{Object.keys(selectedVersion.data ?? {}).length}</span>
                </div>
              </div>
              {#if versionCompatibilitySummary(selectedVersion)}
                <div class="mt-3 rounded-md border border-amber-300/60 bg-amber-50 px-3 py-2 text-[11px] text-amber-950">
                  <p class="font-medium">{documentCompatibilitySurfaceTitle("restore")}</p>
                  <p class="mt-1 leading-5">
                    {versionCompatibilitySummary(selectedVersion)}
                  </p>
                </div>
              {/if}
              {#if selectedVersion.version < currentVersion}
                <div class="mt-4 flex flex-col gap-2">
                  <Button
                    variant="outline"
                    size="sm"
                    onclick={() => selectedVersion && viewDiff(selectedVersion.version, currentVersion)}
                  >
                    <GitCompare class="mr-2 size-3" />
                    Compare to current
                  </Button>
                  {#if canRestoreVersions}
                    <Button
                      variant="outline"
                      size="sm"
                      onclick={() => selectedVersion && openRestore(selectedVersion)}
                    >
                      <RotateCcw class="mr-2 size-3" />
                      Restore this version
                    </Button>
                  {/if}
                </div>
              {/if}
            </div>
          {/if}
        </div>
      {/if}
    </Card.Content>
  </Card.Root>
{/if}

<!-- Diff dialog -->
<Dialog.Root bind:open={showDiff}>
  <Dialog.Content class="sm:max-w-2xl">
    <Dialog.Header>
      <Dialog.Title>
        Version {diffLeft} vs {diffRight}
      </Dialog.Title>
    </Dialog.Header>

    {#if diffLoading}
      <div class="flex items-center justify-center py-8">
        <Loader2 class="size-5 animate-spin text-muted-foreground" />
      </div>
    {:else if diff}
      <div class="max-h-96 space-y-3 overflow-y-auto">
        {#if diff.status}
          <div class="rounded-md border p-3">
            <p class="mb-1 text-xs font-medium text-muted-foreground">
              Status
            </p>
            <div class="flex items-center gap-2 text-sm">
              <span class="rounded bg-red-500/10 px-1.5 py-0.5 text-red-600 line-through dark:text-red-400">
                {diff.status[0]}
              </span>
              <span class="text-muted-foreground">&rarr;</span>
              <span class="rounded bg-green-500/10 px-1.5 py-0.5 text-green-600 dark:text-green-400">
                {diff.status[1]}
              </span>
            </div>
          </div>
        {/if}
        {#if diff.slug}
          <div class="rounded-md border p-3">
            <p class="mb-1 text-xs font-medium text-muted-foreground">
              Slug
            </p>
            <div class="flex items-center gap-2 text-sm">
              <span class="rounded bg-red-500/10 px-1.5 py-0.5 text-red-600 line-through dark:text-red-400">
                {diff.slug[0]}
              </span>
              <span class="text-muted-foreground">&rarr;</span>
              <span class="rounded bg-green-500/10 px-1.5 py-0.5 text-green-600 dark:text-green-400">
                {diff.slug[1]}
              </span>
            </div>
          </div>
        {/if}
        {#if diff.locale}
          <div class="rounded-md border p-3">
            <p class="mb-1 text-xs font-medium text-muted-foreground">
              Locale
            </p>
            <div class="flex items-center gap-2 text-sm">
              <span class="rounded bg-red-500/10 px-1.5 py-0.5 text-red-600 line-through dark:text-red-400">
                {diff.locale[0]}
              </span>
              <span class="text-muted-foreground">&rarr;</span>
              <span class="rounded bg-green-500/10 px-1.5 py-0.5 text-green-600 dark:text-green-400">
                {diff.locale[1]}
              </span>
            </div>
          </div>
        {/if}
        {#if diff.comment_mode}
          <div class="rounded-md border p-3">
            <p class="mb-1 text-xs font-medium text-muted-foreground">
              Comments
            </p>
            <div class="flex items-center gap-2 text-sm">
              <span class="rounded bg-red-500/10 px-1.5 py-0.5 text-red-600 line-through dark:text-red-400">
                {diff.comment_mode[0]}
              </span>
              <span class="text-muted-foreground">&rarr;</span>
              <span class="rounded bg-green-500/10 px-1.5 py-0.5 text-green-600 dark:text-green-400">
                {diff.comment_mode[1]}
              </span>
            </div>
          </div>
        {/if}
        {#if diff.scheduled_at}
          <div class="rounded-md border p-3">
            <p class="mb-1 text-xs font-medium text-muted-foreground">
              Scheduled time
            </p>
            <div class="flex items-center gap-2 text-sm">
              <span class="rounded bg-red-500/10 px-1.5 py-0.5 text-red-600 line-through dark:text-red-400">
                {formatMaybeDate(diff.scheduled_at[0])}
              </span>
              <span class="text-muted-foreground">&rarr;</span>
              <span class="rounded bg-green-500/10 px-1.5 py-0.5 text-green-600 dark:text-green-400">
                {formatMaybeDate(diff.scheduled_at[1])}
              </span>
            </div>
          </div>
        {/if}
        {#if diff.published_at}
          <div class="rounded-md border p-3">
            <p class="mb-1 text-xs font-medium text-muted-foreground">
              Published time
            </p>
            <div class="flex items-center gap-2 text-sm">
              <span class="rounded bg-red-500/10 px-1.5 py-0.5 text-red-600 line-through dark:text-red-400">
                {formatMaybeDate(diff.published_at[0])}
              </span>
              <span class="text-muted-foreground">&rarr;</span>
              <span class="rounded bg-green-500/10 px-1.5 py-0.5 text-green-600 dark:text-green-400">
                {formatMaybeDate(diff.published_at[1])}
              </span>
            </div>
          </div>
        {/if}
        {#each orderedDiffEntries(diff.modified) as [key, [before, after]]}
          <div class="rounded-md border p-3">
            <div class="mb-2 flex flex-wrap items-center gap-2">
              <p class="text-xs font-medium text-muted-foreground">
                {fieldLabel(key)}
              </p>
              {#if fieldIsRich(key)}
                <Badge variant="outline">Rich field</Badge>
              {/if}
            </div>
            {#if fieldIsRich(key)}
              <div class="grid gap-3 lg:grid-cols-2">
                <div class="rounded border border-red-500/20 bg-red-500/5 p-3">
                  <p class="mb-2 text-[11px] font-medium uppercase tracking-[0.12em] text-red-600 dark:text-red-400">Before</p>
                  {#if diffCompatibilitySummary(before)}
                    <p class="mb-2 text-[11px] text-amber-700">
                      {documentCompatibilitySurfaceTitle("diff")}: {diffCompatibilitySummary(before)}
                    </p>
                  {/if}
                  <div class="editor-document rounded-md border bg-background p-3">
                    {@html renderRichValue(before)}
                  </div>
                </div>
                <div class="rounded border border-green-500/20 bg-green-500/5 p-3">
                  <p class="mb-2 text-[11px] font-medium uppercase tracking-[0.12em] text-green-600 dark:text-green-400">After</p>
                  {#if diffCompatibilitySummary(after)}
                    <p class="mb-2 text-[11px] text-amber-700">
                      {documentCompatibilitySurfaceTitle("diff")}: {diffCompatibilitySummary(after)}
                    </p>
                  {/if}
                  <div class="editor-document rounded-md border bg-background p-3">
                    {@html renderRichValue(after)}
                  </div>
                </div>
              </div>
            {:else}
              <div class="space-y-1 text-sm">
                <div class="rounded bg-red-500/10 p-2 text-red-600 dark:text-red-400">
                  <pre class="whitespace-pre-wrap font-mono text-xs">{formatDiffValue(before)}</pre>
                </div>
                <div class="rounded bg-green-500/10 p-2 text-green-600 dark:text-green-400">
                  <pre class="whitespace-pre-wrap font-mono text-xs">{formatDiffValue(after)}</pre>
                </div>
              </div>
            {/if}
          </div>
        {/each}
        {#if hiddenDiffCount(diff.modified) > 0}
          <div class="rounded-md border border-dashed p-3 text-xs text-muted-foreground">
            {hiddenDiffCount(diff.modified)} changed field{hiddenDiffCount(diff.modified) === 1 ? "" : "s"} not visible in the current schema are omitted from this diff view.
          </div>
        {/if}
        {#each orderedDiffEntries(diff.added) as [key, value]}
          <div class="rounded-md border border-green-500/20 p-3">
            <p class="mb-1 text-xs font-medium text-green-600 dark:text-green-400">
              + {fieldLabel(key)}
            </p>
            {#if fieldIsRich(key)}
              {#if diffCompatibilitySummary(value)}
                <p class="mb-2 text-[11px] text-amber-700">
                  {documentCompatibilitySurfaceTitle("diff")}: {diffCompatibilitySummary(value)}
                </p>
              {/if}
              <div class="editor-document rounded-md border bg-background p-3">
                {@html renderRichValue(value)}
              </div>
            {:else}
              <pre class="whitespace-pre-wrap font-mono text-xs">{formatDiffValue(value)}</pre>
            {/if}
          </div>
        {/each}
        {#if hiddenDiffCount(diff.added) > 0}
          <div class="rounded-md border border-dashed p-3 text-xs text-muted-foreground">
            {hiddenDiffCount(diff.added)} added field{hiddenDiffCount(diff.added) === 1 ? "" : "s"} not visible in the current schema are omitted from this diff view.
          </div>
        {/if}
        {#each orderedDiffEntries(diff.removed) as [key, value]}
          <div class="rounded-md border border-red-500/20 p-3">
            <p class="mb-1 text-xs font-medium text-red-600 dark:text-red-400">
              - {fieldLabel(key)}
            </p>
            {#if fieldIsRich(key)}
              {#if diffCompatibilitySummary(value)}
                <p class="mb-2 text-[11px] text-amber-700">
                  {documentCompatibilitySurfaceTitle("diff")}: {diffCompatibilitySummary(value)}
                </p>
              {/if}
              <div class="editor-document rounded-md border bg-background p-3">
                {@html renderRichValue(value)}
              </div>
            {:else}
              <pre class="whitespace-pre-wrap font-mono text-xs line-through">{formatDiffValue(value)}</pre>
            {/if}
          </div>
        {/each}
        {#if hiddenDiffCount(diff.removed) > 0}
          <div class="rounded-md border border-dashed p-3 text-xs text-muted-foreground">
            {hiddenDiffCount(diff.removed)} removed field{hiddenDiffCount(diff.removed) === 1 ? "" : "s"} not visible in the current schema are omitted from this diff view.
          </div>
        {/if}
        {#if !diff.status && !diff.slug && !diff.locale && !diff.comment_mode && !diff.scheduled_at && !diff.published_at && orderedDiffEntries(diff.modified).length === 0 && orderedDiffEntries(diff.added).length === 0 && orderedDiffEntries(diff.removed).length === 0}
          <p class="py-4 text-center text-sm text-muted-foreground">
            No differences found
          </p>
        {/if}
      </div>
    {/if}
  </Dialog.Content>
</Dialog.Root>

<!-- Restore confirmation -->
<AlertDialog.Root bind:open={showRestoreDialog}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>Restore version {restoreVersion}?</AlertDialog.Title>
      <AlertDialog.Description>
        This will create a new version with the data from version {restoreVersion}.
        No data will be lost.
      </AlertDialog.Description>
    </AlertDialog.Header>
    {#if restorePreview}
      <div class="rounded-lg border bg-muted/20 p-3 text-xs">
        <div class="grid gap-2 sm:grid-cols-2">
          <div class="flex justify-between gap-3">
            <span class="text-muted-foreground">Status</span>
            <span>{restorePreview.status}</span>
          </div>
          <div class="flex justify-between gap-3">
            <span class="text-muted-foreground">Locale</span>
            <span>{restorePreview.locale}</span>
          </div>
          <div class="flex justify-between gap-3">
            <span class="text-muted-foreground">Comments</span>
            <span>{restorePreview.comment_mode}</span>
          </div>
          <div class="flex justify-between gap-3">
            <span class="text-muted-foreground">Scheduled</span>
            <span>{restorePreview.scheduled_at ? formatDate(restorePreview.scheduled_at) : "—"}</span>
          </div>
          <div class="flex justify-between gap-3">
            <span class="text-muted-foreground">Published</span>
            <span>{restorePreview.published_at ? formatDate(restorePreview.published_at) : "—"}</span>
          </div>
        </div>
        {#if versionCompatibilitySummary(restorePreview)}
          <div class="mt-3 rounded-md border border-amber-300/60 bg-amber-50 px-3 py-2 text-[11px] text-amber-950">
            <p class="font-medium">{documentCompatibilitySurfaceTitle("restore")}</p>
            <p class="mt-1 leading-5">
              {versionCompatibilitySummary(restorePreview)}
            </p>
          </div>
        {/if}
      </div>
    {/if}
    <AlertDialog.Footer>
      <AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
      <AlertDialog.Action onclick={handleRestore} disabled={restoring}>
        {restoring ? "Restoring..." : "Restore"}
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>
