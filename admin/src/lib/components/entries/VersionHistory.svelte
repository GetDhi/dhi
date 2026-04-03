<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import {
    contentApi,
    type EntryVersion,
    type EntryDiff,
  } from "$lib/api/content";
  import { Button } from "$lib/components/ui/button";
  import * as Card from "$lib/components/ui/card";
  import * as Dialog from "$lib/components/ui/dialog";
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
  import { Badge } from "$lib/components/ui/badge";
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
    onrestored,
  }: {
    collectionName: string;
    entryId: string;
    currentVersion: number;
    onrestored?: () => void;
  } = $props();

  let versions: EntryVersion[] = $state([]);
  let loading = $state(false);
  let showPanel = $state(false);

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
        <div class="space-y-1">
          {#each versions as ver}
            <div
              class="flex items-center gap-2 rounded-md px-2 py-1.5 text-xs {ver.version ===
              currentVersion
                ? 'bg-primary/10'
                : 'hover:bg-muted'}"
            >
              <div class="min-w-0 flex-1">
                <div class="flex items-center gap-1.5">
                  <span class="font-medium">v{ver.version}</span>
                  <Badge
                    variant={ver.status === "published"
                      ? "default"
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
                  <Button
                    variant="ghost"
                    size="sm"
                    class="size-6 p-0"
                    onclick={() =>
                      viewDiff(ver.version, currentVersion)}
                    title="Compare with current"
                  >
                    <GitCompare class="size-3" />
                  </Button>
                  <Button
                    variant="ghost"
                    size="sm"
                    class="size-6 p-0"
                    onclick={() => {
                      restoreVersion = ver.version;
                      showRestoreDialog = true;
                    }}
                    title="Restore this version"
                  >
                    <RotateCcw class="size-3" />
                  </Button>
                {/if}
              </div>
            </div>
          {/each}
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
        {#each Object.entries(diff.modified ?? {}) as [key, [before, after]]}
          <div class="rounded-md border p-3">
            <p class="mb-1 text-xs font-medium text-muted-foreground">
              {key}
            </p>
            <div class="space-y-1 text-sm">
              <div class="rounded bg-red-500/10 p-2 text-red-600 dark:text-red-400">
                <pre class="whitespace-pre-wrap font-mono text-xs">{formatDiffValue(before)}</pre>
              </div>
              <div class="rounded bg-green-500/10 p-2 text-green-600 dark:text-green-400">
                <pre class="whitespace-pre-wrap font-mono text-xs">{formatDiffValue(after)}</pre>
              </div>
            </div>
          </div>
        {/each}
        {#each Object.entries(diff.added ?? {}) as [key, value]}
          <div class="rounded-md border border-green-500/20 p-3">
            <p class="mb-1 text-xs font-medium text-green-600 dark:text-green-400">
              + {key}
            </p>
            <pre class="whitespace-pre-wrap font-mono text-xs">{formatDiffValue(value)}</pre>
          </div>
        {/each}
        {#each Object.entries(diff.removed ?? {}) as [key, value]}
          <div class="rounded-md border border-red-500/20 p-3">
            <p class="mb-1 text-xs font-medium text-red-600 dark:text-red-400">
              - {key}
            </p>
            <pre class="whitespace-pre-wrap font-mono text-xs line-through">{formatDiffValue(value)}</pre>
          </div>
        {/each}
        {#if !diff.status && !diff.slug && Object.keys(diff.modified ?? {}).length === 0 && Object.keys(diff.added ?? {}).length === 0 && Object.keys(diff.removed ?? {}).length === 0}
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
    <AlertDialog.Footer>
      <AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
      <AlertDialog.Action onclick={handleRestore} disabled={restoring}>
        {restoring ? "Restoring..." : "Restore"}
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>
