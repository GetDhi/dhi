<script lang="ts">
  import {
    formatDate as regionalFieldDate,
    formatDateTime as regionalFormatDateTime,
  } from "$lib/regional/index.svelte";
  import { tick } from "svelte";
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import { contentApi, type EntryDiff, type EntryVersion } from "$lib/api/content";
  import type { ExtensionNodeType } from "$lib/api/extensions";
  import type { CollectionField } from "$lib/api/spaces";
  import { documentToHtml, normalizeDocumentValue } from "$lib/editor/document-schema";
  import { enhanceMermaidHtml } from "$lib/editor/mermaid-preview";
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
    Milestone,
    Rocket,
    FileDiff,
  } from "@lucide/svelte";

  type VersioningMode = "none" | "snapshot_latest" | "timeline" | "timeline_plus_live";

  type DiffableSnapshot = Pick<
    EntryVersion,
    | "version"
    | "data"
    | "status"
    | "locale"
    | "slug"
    | "comment_mode"
    | "scheduled_at"
    | "published_at"
  >;

  let {
    collectionName,
    entryId,
    currentVersion,
    currentSnapshot = null,
    versioningMode = "timeline_plus_live",
    fields = [],
    customNodes = [],
    embedded = false,
    defaultOpen = false,
    onrestored,
  }: {
    collectionName: string;
    entryId: string;
    currentVersion: number;
    currentSnapshot?: EntryVersion | null;
    versioningMode?: VersioningMode;
    fields?: CollectionField[];
    customNodes?: ExtensionNodeType[];
    embedded?: boolean;
    defaultOpen?: boolean;
    onrestored?: () => void;
  } = $props();

  let versions: EntryVersion[] = $state([]);
  let publishedSnapshot = $state<EntryVersion | null>(null);
  let loading = $state(false);
  let showPanel = $state(false);
  let defaultOpenApplied = $state(false);
  let selectedVersion = $state<EntryVersion | null>(null);
  let surfaceLoaded = $state(false);

  let showDiff = $state(false);
  let diff = $state<EntryDiff | null>(null);
  let diffLoading = $state(false);
  let diffTitle = $state("");
  let diffLeftLabel = $state("");
  let diffRightLabel = $state("");
  let diffDialogContent: HTMLDivElement | null = $state(null);
  let diffScrollBody: HTMLDivElement | null = $state(null);

  let showRestoreDialog = $state(false);
  let restoreVersion = $state(0);
  let restoring = $state(false);
  let restorePreview = $state<EntryVersion | null>(null);
  let fieldMap = $derived(new Map(fields.map((field) => [field.name, field])));
  let canRestoreVersions = $derived(Boolean(app.currentSpace?.capabilities?.restore_versions));
  let historyEnabled = $derived(versioningMode !== "none");
  let historyTitle = $derived(
    historyEnabled ? "Published snapshot & history" : "Published snapshot",
  );
  let fieldHistoryLabel = $derived(historyEnabled ? "Saved history" : "Saved history is off");

  let historyVersions = $derived.by(() =>
    versions.filter((version) => !isPublishedSnapshotVersion(version)),
  );
  let toggleSummary = $derived.by(() => {
    if (publishedSnapshot && historyVersions.length > 0) {
      return `${historyVersions.length} saved version${historyVersions.length === 1 ? "" : "s"}`;
    }
    if (publishedSnapshot) return "Published snapshot available";
    if (historyVersions.length > 0)
      return `${historyVersions.length} saved version${historyVersions.length === 1 ? "" : "s"}`;
    return "No saved history yet";
  });

  $effect(() => {
    if (historyVersions.length === 0) {
      selectedVersion = null;
      return;
    }
    if (
      !selectedVersion ||
      !historyVersions.some((version) => version.version === selectedVersion?.version)
    ) {
      selectedVersion = historyVersions[0];
    }
  });

  $effect(() => {
    if ((embedded || defaultOpen) && !surfaceLoaded && !loading) {
      void loadHistorySurface();
    }
  });

  $effect(() => {
    if (defaultOpenApplied || (!defaultOpen && !embedded)) return;
    defaultOpenApplied = true;
    showPanel = true;
  });

  function compareValueKey(value: unknown): string {
    if (value === undefined) return "__undefined__";
    return JSON.stringify(value);
  }

  function sameValue(left: unknown, right: unknown): boolean {
    return compareValueKey(left) === compareValueKey(right);
  }

  function normalizedDateValue(value: string | null | undefined): string | null {
    if (!value) return null;
    const parsed = new Date(value);
    if (Number.isNaN(parsed.getTime())) return null;
    return parsed.toISOString();
  }

  function diffDateValue(
    left: string | null | undefined,
    right: string | null | undefined,
  ): [string | null, string | null] | undefined {
    const normalizedLeft = normalizedDateValue(left);
    const normalizedRight = normalizedDateValue(right);
    return normalizedLeft !== normalizedRight ? [normalizedLeft, normalizedRight] : undefined;
  }

  function buildDiff(left: DiffableSnapshot, right: DiffableSnapshot): EntryDiff {
    const added: Record<string, unknown> = {};
    const removed: Record<string, unknown> = {};
    const modified: Record<string, [unknown, unknown]> = {};

    const leftData = left.data ?? {};
    const rightData = right.data ?? {};
    const keys = new Set([...Object.keys(leftData), ...Object.keys(rightData)]);

    for (const key of keys) {
      const leftHas = Object.prototype.hasOwnProperty.call(leftData, key);
      const rightHas = Object.prototype.hasOwnProperty.call(rightData, key);
      if (!leftHas && rightHas) {
        added[key] = rightData[key];
        continue;
      }
      if (leftHas && !rightHas) {
        removed[key] = leftData[key];
        continue;
      }
      if (!sameValue(leftData[key], rightData[key])) {
        modified[key] = [leftData[key], rightData[key]];
      }
    }

    return {
      left_version: left.version,
      right_version: right.version,
      added,
      removed,
      modified,
      status: left.status !== right.status ? [left.status, right.status] : undefined,
      locale: left.locale !== right.locale ? [left.locale, right.locale] : undefined,
      slug: left.slug !== right.slug ? [left.slug, right.slug] : undefined,
      comment_mode:
        left.comment_mode !== right.comment_mode
          ? [left.comment_mode, right.comment_mode]
          : undefined,
      scheduled_at: diffDateValue(left.scheduled_at, right.scheduled_at),
      published_at: diffDateValue(left.published_at, right.published_at),
    };
  }

  function isSameSnapshot(
    left: DiffableSnapshot | null | undefined,
    right: DiffableSnapshot | null | undefined,
  ): boolean {
    if (!left || !right) return false;
    return (
      sameValue(left.data, right.data) &&
      left.status === right.status &&
      left.locale === right.locale &&
      left.slug === right.slug &&
      left.comment_mode === right.comment_mode &&
      !diffDateValue(left.scheduled_at, right.scheduled_at) &&
      !diffDateValue(left.published_at, right.published_at) &&
      left.version === right.version
    );
  }

  function isPublishedSnapshotVersion(version: EntryVersion): boolean {
    if (!publishedSnapshot) return false;
    return (
      version.version === publishedSnapshot.version &&
      version.status === publishedSnapshot.status &&
      version.published_at === publishedSnapshot.published_at
    );
  }

  async function loadHistorySurface() {
    if (!app.currentSpace) return;
    loading = true;
    try {
      const [versionRes, liveRes] = await Promise.allSettled([
        contentApi.listVersions(app.currentSpace.slug, collectionName, entryId),
        contentApi.getLiveVersion(app.currentSpace.slug, collectionName, entryId),
      ]);

      if (versionRes.status === "fulfilled") {
        versions = versionRes.value.versions ?? [];
      } else {
        versions = [];
        toast.error("Failed to load saved history");
      }

      publishedSnapshot = liveRes.status === "fulfilled" ? (liveRes.value.version ?? null) : null;
      if (!selectedVersion && historyVersions.length > 0) {
        selectedVersion = historyVersions[0];
      }
      surfaceLoaded = true;
    } finally {
      loading = false;
    }
  }

  function togglePanel() {
    showPanel = !showPanel;
    if (showPanel && !surfaceLoaded) {
      void loadHistorySurface();
    }
  }

  function openDiffDialog(options: {
    title: string;
    leftLabel: string;
    rightLabel: string;
    diff: EntryDiff;
  }) {
    diffTitle = options.title;
    diffLeftLabel = options.leftLabel;
    diffRightLabel = options.rightLabel;
    diff = options.diff;
    diffLoading = false;
    showDiff = true;
    resetDiffDialogScroll();
  }

  function resetDiffDialogScroll() {
    void tick().then(() => {
      diffDialogContent?.focus({ preventScroll: true });
      if (diffDialogContent) diffDialogContent.scrollTop = 0;
      if (diffScrollBody) diffScrollBody.scrollTop = 0;
    });
  }

  function comparePublishedSnapshotToCurrent() {
    if (!publishedSnapshot || !currentSnapshot) return;
    openDiffDialog({
      title: "Current draft vs published snapshot",
      leftLabel: "Published snapshot",
      rightLabel: "Current draft",
      diff: buildDiff(publishedSnapshot, currentSnapshot),
    });
  }

  function compareVersionToCurrent(version: EntryVersion) {
    if (!currentSnapshot) return;
    openDiffDialog({
      title: `Version ${version.version} vs current draft`,
      leftLabel: `Version ${version.version}`,
      rightLabel: "Current draft",
      diff: buildDiff(version, currentSnapshot),
    });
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
      toast.success(
        restorePreview?.status === "published"
          ? "Published snapshot restored as a draft"
          : `Restored version ${restoreVersion} as a draft`,
      );
      showRestoreDialog = false;
      onrestored?.();
      surfaceLoaded = false;
      if (showPanel) {
        void loadHistorySurface();
      }
    } catch {
      toast.error("Failed to restore saved content");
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
    return regionalFormatDateTime(dateStr);
  }

  function formatDiffValue(val: unknown, key?: string): string {
    const field = key ? fieldDefinition(key) : undefined;
    if (field?.type === "date" && val) return regionalFieldDate(String(val));
    if (field?.type === "datetime" && val) return regionalFormatDateTime(String(val));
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
    return field?.type === "document";
  }

  function renderRichValue(value: unknown): string {
    return documentToHtml(normalizeDocumentValue(value), customNodes, "diff");
  }

  function diffCompatibilitySummary(value: unknown): string | null {
    return documentExtensionCompatibilitySummary(value, customNodes, "diff");
  }

  function orderedDiffEntries<T>(record: Record<string, T> | undefined): Array<[string, T]> {
    const source = record ?? {};
    const entries = Object.entries(source);
    const visible = entries.filter(([key]) => fieldMap.has(key));
    visible.sort(
      (a, b) =>
        fields.findIndex((field) => field.name === a[0]) -
        fields.findIndex((field) => field.name === b[0]),
    );
    return visible;
  }

  function hiddenDiffCount(record: Record<string, unknown> | undefined): number {
    return Object.keys(record ?? {}).filter((key) => !fieldMap.has(key)).length;
  }

  function versionCompatibilitySummary(version: EntryVersion | null): string | null {
    if (!version) return null;
    const parts: string[] = [];
    for (const field of fields) {
      if (field.type !== "document") continue;
      const summary = documentExtensionCompatibilitySummary(
        version.data?.[field.name],
        customNodes,
        "restore",
      );
      if (summary) {
        parts.push(`${field.label || field.name}: ${summary}`);
      }
    }
    return parts.length ? parts.join(" • ") : null;
  }

  function historyEmptyMessage(): string {
    if (versioningMode === "none") {
      return publishedSnapshot
        ? "This collection keeps only the published snapshot."
        : "Publish once to create the first published snapshot.";
    }
    if (versioningMode === "snapshot_latest") {
      return "This collection keeps a light history. Older checkpoints are replaced as new saves come in.";
    }
    return "No saved versions yet.";
  }

  function diffFieldCountFor(version: EntryVersion | null): number {
    if (!version || !currentSnapshot) return Object.keys(version?.data ?? {}).length;
    const next = buildDiff(version, currentSnapshot);
    return (
      Object.keys(next.added ?? {}).length +
      Object.keys(next.modified ?? {}).length +
      Object.keys(next.removed ?? {}).length +
      (next.status ? 1 : 0) +
      (next.slug ? 1 : 0) +
      (next.locale ? 1 : 0) +
      (next.comment_mode ? 1 : 0) +
      (next.scheduled_at ? 1 : 0) +
      (next.published_at ? 1 : 0)
    );
  }

  function versionSummary(version: EntryVersion): string {
    const count = diffFieldCountFor(version);
    if (currentSnapshot && isSameSnapshot(version, currentSnapshot)) return "Current draft";
    return `${count} change${count === 1 ? "" : "s"} from current`;
  }
</script>

{#if !embedded}
  <Button
    variant="outline"
    size="sm"
    class="h-auto w-full justify-start px-3 py-3"
    onclick={togglePanel}
  >
    <History class="mr-2 size-4 shrink-0" />
    <div class="min-w-0 flex-1 text-left">
      <div class="text-sm font-medium text-foreground">{historyTitle}</div>
      <div class="text-xs text-muted-foreground">{toggleSummary}</div>
    </div>
    <ChevronRight
      class="ml-3 size-4 shrink-0 transition-transform {showPanel ? 'rotate-90' : ''}"
    />
  </Button>
{/if}

{#if showPanel || embedded}
  <Card.Root class={embedded ? "border-0 bg-transparent py-0 shadow-none ring-0" : ""}>
    <Card.Content class={embedded ? "space-y-4 px-0 pt-0" : "space-y-4 pt-4"}>
      {#if loading}
        <div class="flex items-center justify-center py-4">
          <Loader2 class="size-4 animate-spin text-muted-foreground" />
        </div>
      {:else}
        <section
          class={embedded
            ? "space-y-3 border-b pb-4"
            : "space-y-3 rounded-lg border bg-muted/15 p-4"}
        >
          <div class="flex items-start justify-between gap-3">
            <div class="space-y-1">
              <div class="flex items-center gap-2">
                <Rocket class="size-4 text-muted-foreground" />
                <p class="text-sm font-medium">Published snapshot</p>
              </div>
              <p class="text-xs leading-5 text-muted-foreground">
                The live baseline stays available for compare and rollback even when full history is
                off.
              </p>
            </div>
            {#if publishedSnapshot}
              <Badge variant="default">Live</Badge>
            {:else}
              <Badge variant="outline">Not published</Badge>
            {/if}
          </div>

          {#if publishedSnapshot}
            <div class={embedded ? "grid gap-2" : "grid gap-3 sm:grid-cols-2"}>
              <div class="rounded-md border bg-background p-3 text-xs">
                <div class="flex items-center justify-between gap-3">
                  <span class="text-muted-foreground">Version</span>
                  <span class="font-medium text-foreground">v{publishedSnapshot.version}</span>
                </div>
                <div class="mt-2 flex items-center justify-between gap-3">
                  <span class="text-muted-foreground">Published</span>
                  <span>{formatMaybeDate(publishedSnapshot.published_at)}</span>
                </div>
                <div class="mt-2 flex items-center justify-between gap-3">
                  <span class="text-muted-foreground">Status</span>
                  <span>{publishedSnapshot.status}</span>
                </div>
                <div class="mt-2 flex items-center justify-between gap-3">
                  <span class="text-muted-foreground">Locale</span>
                  <span>{publishedSnapshot.locale}</span>
                </div>
              </div>

              <div class="rounded-md border bg-background p-3 text-xs">
                <div class="flex items-center justify-between gap-3">
                  <span class="text-muted-foreground">Current draft</span>
                  <span class="font-medium text-foreground">
                    {currentSnapshot ? `v${currentSnapshot.version}` : "Unavailable"}
                  </span>
                </div>
                <div class="mt-2 flex items-center justify-between gap-3">
                  <span class="text-muted-foreground">State</span>
                  <span>{currentSnapshot ? currentSnapshot.status : "—"}</span>
                </div>
                <div class="mt-2 flex items-center justify-between gap-3">
                  <span class="text-muted-foreground">Compare</span>
                  <span>
                    {#if currentSnapshot}
                      {isSameSnapshot(publishedSnapshot, currentSnapshot)
                        ? "Already matches live"
                        : "Draft has changes"}
                    {:else}
                      —
                    {/if}
                  </span>
                </div>
              </div>
            </div>

            <div class={embedded ? "flex flex-col gap-2" : "flex flex-col gap-2 sm:flex-row"}>
              <Button
                variant="outline"
                size="sm"
                class="min-w-0 flex-1 justify-start whitespace-normal text-left"
                onclick={comparePublishedSnapshotToCurrent}
                disabled={!currentSnapshot}
              >
                <GitCompare class="mr-2 size-3" />
                Compare with current draft
              </Button>
              {#if canRestoreVersions}
                <Button
                  variant="outline"
                  size="sm"
                  class="min-w-0 flex-1 justify-start whitespace-normal text-left"
                  onclick={() => publishedSnapshot && openRestore(publishedSnapshot)}
                >
                  <RotateCcw class="mr-2 size-3" />
                  Restore published snapshot
                </Button>
              {/if}
            </div>

            {#if versionCompatibilitySummary(publishedSnapshot)}
              <div
                class="rounded-md border border-amber-300/60 bg-amber-50 px-3 py-2 text-[11px] text-amber-950"
              >
                <p class="font-medium">{documentCompatibilitySurfaceTitle("restore")}</p>
                <p class="mt-1 leading-5">
                  {versionCompatibilitySummary(publishedSnapshot)}
                </p>
              </div>
            {/if}
          {:else}
            <div
              class="rounded-md border border-dashed bg-background px-3 py-4 text-xs leading-5 text-muted-foreground"
            >
              This entry has not been published yet, so there is no live snapshot to compare against
              or restore.
            </div>
          {/if}
        </section>

        <section class="space-y-3">
          <div class="flex items-start justify-between gap-3">
            <div class="space-y-1">
              <div class="flex items-center gap-2">
                <Milestone class="size-4 text-muted-foreground" />
                <p class="text-sm font-medium">Timeline</p>
              </div>
              <p class="text-xs leading-5 text-muted-foreground">
                {#if versioningMode === "timeline_plus_live"}
                  Every save is kept, with the live publish point called out separately above.
                {:else if versioningMode === "timeline"}
                  Every save is kept in history.
                {:else if versioningMode === "snapshot_latest"}
                  This collection keeps the current saved state plus the published snapshot, not a
                  long timeline.
                {:else}
                  Full version history is disabled for this collection.
                {/if}
              </p>
            </div>
            <Badge variant="outline">{historyVersions.length}</Badge>
          </div>

          {#if historyVersions.length === 0}
            <div
              class="rounded-md border border-dashed bg-background px-3 py-4 text-xs leading-5 text-muted-foreground"
            >
              {historyEmptyMessage()}
            </div>
          {:else}
            <div class="grid gap-3">
              <div
                class="relative space-y-1 pl-3 before:absolute before:bottom-2 before:left-[0.38rem] before:top-2 before:w-px before:bg-border"
              >
                {#each historyVersions as ver}
                  <button
                    type="button"
                    class="relative flex w-full items-center gap-3 rounded-md border px-3 py-2.5 text-left text-xs transition-colors {selectedVersion?.version ===
                    ver.version
                      ? 'border-primary/25 bg-primary/[0.04]'
                      : 'border-transparent hover:border-border hover:bg-muted/30'}"
                    onclick={() => (selectedVersion = ver)}
                  >
                    <span
                      class={`absolute -left-[0.62rem] top-4 size-2 rounded-full border bg-background ${ver.status === "published" ? "border-primary bg-primary" : selectedVersion?.version === ver.version ? "border-primary" : "border-border"}`}
                    ></span>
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
                        {#if currentSnapshot && isSameSnapshot(ver, currentSnapshot)}
                          <span class="text-[10px] text-primary">current draft</span>
                        {/if}
                      </div>
                      <p class="mt-0.5 truncate text-muted-foreground">
                        {formatDate(ver.created_at)} · {versionSummary(ver)}
                      </p>
                    </div>
                    <div class="flex shrink-0 gap-0.5">
                      {#if currentSnapshot && !isSameSnapshot(ver, currentSnapshot)}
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
                                  compareVersionToCurrent(ver);
                                }}
                              >
                                <GitCompare class="size-3" />
                              </Button>
                            {/snippet}
                          </Tooltip.Trigger>
                          <Tooltip.Content>Compare with current draft</Tooltip.Content>
                        </Tooltip.Root>
                      {/if}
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
                          <Tooltip.Content>Restore this saved version</Tooltip.Content>
                        </Tooltip.Root>
                      {/if}
                    </div>
                  </button>
                {/each}
              </div>

              {#if selectedVersion}
                <div class="rounded-md border bg-muted/15 p-3 text-xs">
                  <div class="flex items-center justify-between gap-3">
                    <p class="font-medium">Selected version</p>
                    <Badge variant="outline" class="text-[10px]">
                      <FileDiff class="size-3" />
                      {diffFieldCountFor(selectedVersion)} changed
                    </Badge>
                  </div>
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
                      <span>Public comments</span>
                      <span>{selectedVersion.comment_mode}</span>
                    </div>
                    <div class="flex justify-between gap-3">
                      <span>Created</span>
                      <span>{formatDate(selectedVersion.created_at)}</span>
                    </div>
                    <div class="flex justify-between gap-3">
                      <span>Scheduled</span>
                      <span>
                        {selectedVersion.scheduled_at
                          ? formatDate(selectedVersion.scheduled_at)
                          : "—"}
                      </span>
                    </div>
                    <div class="flex justify-between gap-3">
                      <span>Published</span>
                      <span>
                        {selectedVersion.published_at
                          ? formatDate(selectedVersion.published_at)
                          : "—"}
                      </span>
                    </div>
                    <div class="flex justify-between gap-3">
                      <span>Changed fields</span>
                      <span>{Object.keys(selectedVersion.data ?? {}).length}</span>
                    </div>
                  </div>
                  {#if versionCompatibilitySummary(selectedVersion)}
                    <div
                      class="mt-3 rounded-md border border-amber-300/60 bg-amber-50 px-3 py-2 text-[11px] text-amber-950"
                    >
                      <p class="font-medium">{documentCompatibilitySurfaceTitle("restore")}</p>
                      <p class="mt-1 leading-5">
                        {versionCompatibilitySummary(selectedVersion)}
                      </p>
                    </div>
                  {/if}
                  <div class="mt-4 flex flex-col gap-2">
                    {#if currentSnapshot && !isSameSnapshot(selectedVersion, currentSnapshot)}
                      <Button
                        variant="outline"
                        size="sm"
                        class="min-w-0 justify-start whitespace-normal text-left"
                        onclick={() => selectedVersion && compareVersionToCurrent(selectedVersion)}
                      >
                        <GitCompare class="mr-2 size-3" />
                        Compare to current draft
                      </Button>
                    {/if}
                    {#if canRestoreVersions}
                      <Button
                        variant="outline"
                        size="sm"
                        class="min-w-0 justify-start whitespace-normal text-left"
                        onclick={() => selectedVersion && openRestore(selectedVersion)}
                      >
                        <RotateCcw class="mr-2 size-3" />
                        Restore this version
                      </Button>
                    {/if}
                  </div>
                </div>
              {/if}
            </div>
          {/if}
        </section>
      {/if}
    </Card.Content>
  </Card.Root>
{/if}

<Dialog.Root bind:open={showDiff}>
  <Dialog.Content
    bind:ref={diffDialogContent}
    class="sm:max-w-2xl"
    onOpenAutoFocus={(event) => {
      event.preventDefault();
      resetDiffDialogScroll();
    }}
  >
    <Dialog.Header>
      <Dialog.Title>{diffTitle || "Compare saved content"}</Dialog.Title>
    </Dialog.Header>

    <Dialog.Body bind:ref={diffScrollBody}>
      {#if diffLoading}
        <div class="flex items-center justify-center py-8">
          <Loader2 class="size-5 animate-spin text-muted-foreground" />
        </div>
      {:else if diff}
        <div class="min-w-0 space-y-3">
          <div class="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
            <Badge variant="outline">{diffLeftLabel}</Badge>
            <span>to</span>
            <Badge variant="outline">{diffRightLabel}</Badge>
          </div>
          {#if diff.status}
            <div class="min-w-0 rounded-md border p-3">
              <p class="mb-1 text-xs font-medium text-muted-foreground">Status</p>
              <div class="flex items-center gap-2 text-sm">
                <span
                  class="rounded bg-red-500/10 px-1.5 py-0.5 text-red-600 line-through dark:text-red-400"
                >
                  {diff.status[0]}
                </span>
                <span class="text-muted-foreground">&rarr;</span>
                <span
                  class="rounded bg-green-500/10 px-1.5 py-0.5 text-green-600 dark:text-green-400"
                >
                  {diff.status[1]}
                </span>
              </div>
            </div>
          {/if}
          {#if diff.slug}
            <div class="min-w-0 rounded-md border p-3">
              <p class="mb-1 text-xs font-medium text-muted-foreground">Slug</p>
              <div class="flex items-center gap-2 text-sm">
                <span
                  class="rounded bg-red-500/10 px-1.5 py-0.5 text-red-600 line-through dark:text-red-400"
                >
                  {diff.slug[0]}
                </span>
                <span class="text-muted-foreground">&rarr;</span>
                <span
                  class="rounded bg-green-500/10 px-1.5 py-0.5 text-green-600 dark:text-green-400"
                >
                  {diff.slug[1]}
                </span>
              </div>
            </div>
          {/if}
          {#if diff.locale}
            <div class="min-w-0 rounded-md border p-3">
              <p class="mb-1 text-xs font-medium text-muted-foreground">Locale</p>
              <div class="flex items-center gap-2 text-sm">
                <span
                  class="rounded bg-red-500/10 px-1.5 py-0.5 text-red-600 line-through dark:text-red-400"
                >
                  {diff.locale[0]}
                </span>
                <span class="text-muted-foreground">&rarr;</span>
                <span
                  class="rounded bg-green-500/10 px-1.5 py-0.5 text-green-600 dark:text-green-400"
                >
                  {diff.locale[1]}
                </span>
              </div>
            </div>
          {/if}
          {#if diff.comment_mode}
            <div class="min-w-0 rounded-md border p-3">
              <p class="mb-1 text-xs font-medium text-muted-foreground">Public comments</p>
              <div class="flex items-center gap-2 text-sm">
                <span
                  class="rounded bg-red-500/10 px-1.5 py-0.5 text-red-600 line-through dark:text-red-400"
                >
                  {diff.comment_mode[0]}
                </span>
                <span class="text-muted-foreground">&rarr;</span>
                <span
                  class="rounded bg-green-500/10 px-1.5 py-0.5 text-green-600 dark:text-green-400"
                >
                  {diff.comment_mode[1]}
                </span>
              </div>
            </div>
          {/if}
          {#if diff.scheduled_at}
            <div class="min-w-0 rounded-md border p-3">
              <p class="mb-1 text-xs font-medium text-muted-foreground">Scheduled time</p>
              <div class="flex items-center gap-2 text-sm">
                <span
                  class="rounded bg-red-500/10 px-1.5 py-0.5 text-red-600 line-through dark:text-red-400"
                >
                  {formatMaybeDate(diff.scheduled_at[0])}
                </span>
                <span class="text-muted-foreground">&rarr;</span>
                <span
                  class="rounded bg-green-500/10 px-1.5 py-0.5 text-green-600 dark:text-green-400"
                >
                  {formatMaybeDate(diff.scheduled_at[1])}
                </span>
              </div>
            </div>
          {/if}
          {#if diff.published_at}
            <div class="min-w-0 rounded-md border p-3">
              <p class="mb-1 text-xs font-medium text-muted-foreground">Published time</p>
              <div class="flex items-center gap-2 text-sm">
                <span
                  class="rounded bg-red-500/10 px-1.5 py-0.5 text-red-600 line-through dark:text-red-400"
                >
                  {formatMaybeDate(diff.published_at[0])}
                </span>
                <span class="text-muted-foreground">&rarr;</span>
                <span
                  class="rounded bg-green-500/10 px-1.5 py-0.5 text-green-600 dark:text-green-400"
                >
                  {formatMaybeDate(diff.published_at[1])}
                </span>
              </div>
            </div>
          {/if}
          {#each orderedDiffEntries(diff.modified) as [key, [before, after]]}
            <div class="min-w-0 rounded-md border p-3">
              <div class="mb-2 flex flex-wrap items-center gap-2">
                <p class="text-xs font-medium text-muted-foreground">
                  {fieldLabel(key)}
                </p>
                {#if fieldIsRich(key)}
                  <Badge variant="outline">Rich field</Badge>
                {/if}
              </div>
              {#if fieldIsRich(key)}
                <div class="grid min-w-0 grid-cols-1 gap-3 lg:grid-cols-2">
                  <div class="min-w-0 rounded border border-red-500/20 bg-red-500/5 p-3">
                    <p
                      class="mb-2 text-[11px] font-medium uppercase tracking-[0.12em] text-red-600 dark:text-red-400"
                    >
                      Before
                    </p>
                    {#if diffCompatibilitySummary(before)}
                      <p class="mb-2 text-[11px] text-amber-700">
                        {documentCompatibilitySurfaceTitle("diff")}: {diffCompatibilitySummary(
                          before,
                        )}
                      </p>
                    {/if}
                    <div
                      class="editor-document rounded-md border bg-background p-3"
                      use:enhanceMermaidHtml={renderRichValue(before)}
                    >
                      {@html renderRichValue(before)}
                    </div>
                  </div>
                  <div class="min-w-0 rounded border border-green-500/20 bg-green-500/5 p-3">
                    <p
                      class="mb-2 text-[11px] font-medium uppercase tracking-[0.12em] text-green-600 dark:text-green-400"
                    >
                      After
                    </p>
                    {#if diffCompatibilitySummary(after)}
                      <p class="mb-2 text-[11px] text-amber-700">
                        {documentCompatibilitySurfaceTitle("diff")}: {diffCompatibilitySummary(after)}
                      </p>
                    {/if}
                    <div
                      class="editor-document rounded-md border bg-background p-3"
                      use:enhanceMermaidHtml={renderRichValue(after)}
                    >
                      {@html renderRichValue(after)}
                    </div>
                  </div>
                </div>
              {:else}
                <div class="space-y-1 text-sm">
                  <div class="rounded bg-red-500/10 p-2 text-red-600 dark:text-red-400">
                    <pre class="whitespace-pre-wrap font-mono text-xs">{formatDiffValue(
                        before,
                        key,
                      )}</pre>
                  </div>
                  <div class="rounded bg-green-500/10 p-2 text-green-600 dark:text-green-400">
                    <pre class="whitespace-pre-wrap font-mono text-xs">{formatDiffValue(
                        after,
                        key,
                      )}</pre>
                  </div>
                </div>
              {/if}
            </div>
          {/each}
          {#if hiddenDiffCount(diff.modified) > 0}
            <div class="rounded-md border border-dashed p-3 text-xs text-muted-foreground">
              {hiddenDiffCount(diff.modified)} changed field{hiddenDiffCount(diff.modified) === 1
                ? ""
                : "s"} not visible in the current schema are omitted from this diff view.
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
                <div
                  class="editor-document rounded-md border bg-background p-3"
                  use:enhanceMermaidHtml={renderRichValue(value)}
                >
                  {@html renderRichValue(value)}
                </div>
              {:else}
                <pre class="whitespace-pre-wrap font-mono text-xs">{formatDiffValue(value, key)}</pre>
              {/if}
            </div>
          {/each}
          {#if hiddenDiffCount(diff.added) > 0}
            <div class="rounded-md border border-dashed p-3 text-xs text-muted-foreground">
              {hiddenDiffCount(diff.added)} added field{hiddenDiffCount(diff.added) === 1 ? "" : "s"} not
              visible in the current schema are omitted from this diff view.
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
                <div
                  class="editor-document rounded-md border bg-background p-3"
                  use:enhanceMermaidHtml={renderRichValue(value)}
                >
                  {@html renderRichValue(value)}
                </div>
              {:else}
                <pre class="whitespace-pre-wrap font-mono text-xs line-through">{formatDiffValue(
                    value,
                    key,
                  )}</pre>
              {/if}
            </div>
          {/each}
          {#if hiddenDiffCount(diff.removed) > 0}
            <div class="rounded-md border border-dashed p-3 text-xs text-muted-foreground">
              {hiddenDiffCount(diff.removed)} removed field{hiddenDiffCount(diff.removed) === 1
                ? ""
                : "s"} not visible in the current schema are omitted from this diff view.
            </div>
          {/if}
          {#if !diff.status && !diff.slug && !diff.locale && !diff.comment_mode && !diff.scheduled_at && !diff.published_at && orderedDiffEntries(diff.modified).length === 0 && orderedDiffEntries(diff.added).length === 0 && orderedDiffEntries(diff.removed).length === 0}
            <p class="py-4 text-center text-sm text-muted-foreground">No differences found</p>
          {/if}
        </div>
      {/if}
    </Dialog.Body>
  </Dialog.Content>
</Dialog.Root>

<AlertDialog.Root bind:open={showRestoreDialog}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>
      {restorePreview?.status === "published"
      ? "Restore published snapshot?"
      : `Restore version ${restoreVersion}?`}
      </AlertDialog.Title>
    </AlertDialog.Header>
    <AlertDialog.Body>
      <AlertDialog.Description>
          {#if restorePreview?.status === "published"}
            This will copy the live snapshot into a new draft revision. Publish separately to change
            the live site.
          {:else}
            This will create a new draft revision from version {restoreVersion}. No data will be lost.
          {/if}
        </AlertDialog.Description>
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
                  <span class="text-muted-foreground">Public comments</span>
                  <span>{restorePreview.comment_mode}</span>
                </div>
                <div class="flex justify-between gap-3">
                  <span class="text-muted-foreground">Scheduled</span>
                  <span>
                    {restorePreview.scheduled_at ? formatDate(restorePreview.scheduled_at) : "—"}
                  </span>
                </div>
                <div class="flex justify-between gap-3">
                  <span class="text-muted-foreground">Published</span>
                  <span>
                    {restorePreview.published_at ? formatDate(restorePreview.published_at) : "—"}
                  </span>
                </div>
              </div>
              {#if versionCompatibilitySummary(restorePreview)}
                <div
                  class="mt-3 rounded-md border border-amber-300/60 bg-amber-50 px-3 py-2 text-[11px] text-amber-950"
                >
                  <p class="font-medium">{documentCompatibilitySurfaceTitle("restore")}</p>
                  <p class="mt-1 leading-5">
                    {versionCompatibilitySummary(restorePreview)}
                  </p>
                </div>
              {/if}
            </div>
          {/if}
    </AlertDialog.Body>
    <AlertDialog.Footer>
      <AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
      <AlertDialog.Action onclick={handleRestore} disabled={restoring}>
        {restoring ? "Restoring..." : "Restore"}
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>
