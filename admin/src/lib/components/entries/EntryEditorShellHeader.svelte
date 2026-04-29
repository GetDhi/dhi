<script lang="ts">
  import { Badge } from "$lib/components/ui/badge";
  import { Button } from "$lib/components/ui/button";
  import * as DropdownMenu from "$lib/components/ui/dropdown-menu";
  import {
    ArrowLeft,
    Copy,
    Loader2,
    Maximize2,
    MoreHorizontal,
    PanelLeft,
    Save,
    Settings2,
    Trash2,
  } from "@lucide/svelte";

  type RightPanelId = "details" | "comments" | "proposals" | "versions" | "activity";

  let {
    collectionLabel = "",
    collectionName = "",
    liveState = "",
    loading = false,
    isNew = false,
    entryTitle = "",
    leftRailOpen = false,
    rightRailOpen = false,
    activeRightPanel = "details",
    hasDocumentFields = false,
    documentSessionMode = "edit",
    workspacePreset = "write",
    onback,
    ontoggleleftrail,
    ontogglefullscreen,
    onsetdocumentsessionmode,
    readySourceCount = 0,
    invalidSourceCount = 0,
    driftedSourceCount = 0,
    oncommitreadysource,
    onresetsource,
    canEditWorkspace = false,
    ontogglerightrail,
    leaseBlockedByName = "",
    softWarningByName = "",
    hasUnsavedChanges = false,
    showEntryActions = false,
    duplicating = false,
    canCreateEntries = false,
    canDeleteCurrentEntry = false,
    onduplicate,
    onshowdelete,
    saving = false,
    saveDisabled = false,
    saveLabel = "Save",
    onsave,
    showSaveAction = true,
    workspaceLabel = "",
    workspaceStatus = "",
  }: {
    collectionLabel?: string;
    collectionName?: string;
    liveState?: string;
    loading?: boolean;
    isNew?: boolean;
    entryTitle?: string;
    leftRailOpen?: boolean;
    rightRailOpen?: boolean;
    activeRightPanel?: RightPanelId;
    hasDocumentFields?: boolean;
    documentSessionMode?: "edit" | "view";
    workspacePreset?: string;
    onback?: () => void;
    ontoggleleftrail?: () => void;
    ontogglefullscreen?: () => void;
    onsetdocumentsessionmode?: (mode: "edit" | "view") => void;
    readySourceCount?: number;
    invalidSourceCount?: number;
    driftedSourceCount?: number;
    oncommitreadysource?: () => void;
    onresetsource?: () => void;
    canEditWorkspace?: boolean;
    ontogglerightrail?: () => void;
    leaseBlockedByName?: string;
    softWarningByName?: string;
    hasUnsavedChanges?: boolean;
    showEntryActions?: boolean;
    duplicating?: boolean;
    canCreateEntries?: boolean;
    canDeleteCurrentEntry?: boolean;
    onduplicate?: () => void;
    onshowdelete?: () => void;
    saving?: boolean;
    saveDisabled?: boolean;
    saveLabel?: string;
    onsave?: () => void;
    showSaveAction?: boolean;
    workspaceLabel?: string;
    workspaceStatus?: string;
  } = $props();

  let displayTitle = $derived(
    loading
      ? "Loading..."
      : isNew
        ? `New ${collectionLabel || collectionName} entry`
        : entryTitle || "Untitled entry",
  );

  let saveStateLabel = $derived.by(() => {
    if (saving) return "Saving";
    if (hasUnsavedChanges) return "Unsaved";
    return "Saved";
  });

  let secondaryLine = $derived.by(() => {
    const parts = [collectionLabel || collectionName];
    if (leaseBlockedByName) {
      parts.push(`${leaseBlockedByName} editing`);
    } else if (softWarningByName) {
      parts.push(`${softWarningByName} also editing`);
    }
    if (workspaceStatus) {
      parts.push(workspaceStatus);
    }
    return parts.filter(Boolean).join(" · ");
  });

  let showSourceRecovery = $derived(readySourceCount > 0 || invalidSourceCount > 0 || driftedSourceCount > 0);
  let rightPanelToggleLabel = $derived(
    rightRailOpen ? `Hide ${activeRightPanel} sidebar` : "Show editor sidebar",
  );

  let liveStatusMessage = $derived.by(() => {
    if (saving) return `${saveLabel} in progress.`;
    if (hasUnsavedChanges) return "There are unsaved changes.";
    if (leaseBlockedByName) return `${leaseBlockedByName} is editing this entry.`;
    if (softWarningByName) return `${softWarningByName} is also editing this entry.`;
    return `Editing ${displayTitle}.`;
  });
</script>

<div class="border-b bg-background">
  <p class="sr-only" role="status" aria-live="polite" aria-atomic="true">{liveStatusMessage}</p>

  <div class="flex flex-col gap-2.5 px-1 py-3">
    <div class="flex items-center justify-between gap-3">
      <div class="flex min-w-0 items-center gap-2">
        <Button variant="ghost" size="icon-sm" aria-label="Back to entries" onclick={() => onback?.()}>
          <ArrowLeft class="size-4" />
        </Button>

        <div class="min-w-0 pl-1">
          <div class="flex min-w-0 items-center gap-2.5">
            <h1 class={`truncate font-semibold tracking-tight ${loading ? "text-muted-foreground" : ""} ${isNew ? "text-lg" : "text-xl"}`}>
              {displayTitle}
            </h1>
            <span class={`shrink-0 text-xs ${hasUnsavedChanges || saving ? "font-medium text-foreground" : "text-muted-foreground"}`}>
              {saveStateLabel}
            </span>
          </div>
          <p class="mt-0.5 truncate text-xs text-muted-foreground">{secondaryLine}</p>
        </div>
      </div>

      <div class="flex shrink-0 items-center gap-2">
        {#if showSaveAction}
          <Button onclick={() => onsave?.()} disabled={saveDisabled} variant={hasUnsavedChanges ? "default" : "outline"}>
            {#if saving}
              <Loader2 class="mr-2 size-4 animate-spin" />
              Saving...
            {:else}
              <Save class="mr-2 size-4" />
              {saveLabel}
            {/if}
          </Button>
        {/if}
      </div>
    </div>

    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="flex min-w-0 flex-wrap items-center gap-2 text-xs text-muted-foreground">
        {#if workspaceLabel}
          <span>{workspaceLabel}</span>
        {/if}
        {#if liveState}
          <span>{liveState}</span>
        {/if}
      </div>

      <div class="flex shrink-0 items-center gap-2">
        <Button
          variant={leftRailOpen ? "secondary" : "ghost"}
          size="icon-sm"
          aria-label={leftRailOpen ? "Hide navigation rail" : "Show navigation rail"}
          title={leftRailOpen ? "Hide navigation rail" : "Show navigation rail"}
          onclick={() => ontoggleleftrail?.()}
        >
          <PanelLeft class="size-4" />
        </Button>
        {#if hasDocumentFields && canEditWorkspace}
          <div class="hidden items-center gap-1 rounded-lg border bg-background p-1 md:flex">
            <Button
              variant={documentSessionMode === "edit" ? "secondary" : "ghost"}
              size="sm"
              class="h-8 rounded-md px-3 text-xs"
              onclick={() => onsetdocumentsessionmode?.("edit")}
            >
              Edit
            </Button>
            <Button
              variant={documentSessionMode === "view" ? "secondary" : "ghost"}
              size="sm"
              class="h-8 rounded-md px-3 text-xs"
              onclick={() => onsetdocumentsessionmode?.("view")}
            >
              View
            </Button>
          </div>
        {/if}
        <Button
          variant={workspacePreset === "fullscreen" ? "secondary" : "ghost"}
          size="icon-sm"
          aria-label={workspacePreset === "fullscreen" ? "Exit focus mode" : "Enter focus mode"}
          title={workspacePreset === "fullscreen" ? "Exit focus mode" : "Enter focus mode"}
          onclick={() => ontogglefullscreen?.()}
        >
          <Maximize2 class="size-4" />
        </Button>
        <Button
          variant={rightRailOpen ? "secondary" : "ghost"}
          size="icon-sm"
          aria-label={rightPanelToggleLabel}
          title={rightPanelToggleLabel}
          onclick={() => ontogglerightrail?.()}
        >
          <Settings2 class="size-4" />
        </Button>

        <DropdownMenu.Root>
          <DropdownMenu.Trigger>
            <Button variant="outline" size="icon-sm" aria-label="Entry actions">
              <MoreHorizontal class="size-4" />
            </Button>
          </DropdownMenu.Trigger>
          <DropdownMenu.Content align="end" class="w-52">
          {#if showEntryActions}
            <DropdownMenu.Label>Entry</DropdownMenu.Label>
            <DropdownMenu.Item onSelect={() => onduplicate?.()} disabled={duplicating || !canCreateEntries}>
              <Copy class="size-4" />
              <span>{duplicating ? "Duplicating..." : "Duplicate"}</span>
            </DropdownMenu.Item>
            <DropdownMenu.Item class="text-destructive" disabled={!canDeleteCurrentEntry} onSelect={() => onshowdelete?.()}>
              <Trash2 class="size-4" />
              <span>Delete entry</span>
            </DropdownMenu.Item>
          {:else}
            <div class="px-2 py-2 text-sm text-muted-foreground">No entry actions</div>
          {/if}
          </DropdownMenu.Content>
        </DropdownMenu.Root>
      </div>
    </div>
  </div>

  {#if showSourceRecovery}
    <div class="border-t px-4 py-3">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="flex flex-wrap items-center gap-2">
          <span class="text-sm font-medium text-foreground">Source draft needs attention</span>
          {#if readySourceCount > 0}
            <Badge variant="outline">{readySourceCount} ready</Badge>
          {/if}
          {#if invalidSourceCount > 0}
            <Badge variant="secondary">{invalidSourceCount} invalid</Badge>
          {/if}
          {#if driftedSourceCount > 0}
            <Badge variant="outline">{driftedSourceCount} drifted</Badge>
          {/if}
        </div>
        <div class="flex flex-wrap items-center gap-2">
          <Button variant="outline" size="sm" onclick={() => oncommitreadysource?.()} disabled={readySourceCount === 0}>
            Commit ready JSON
          </Button>
          <Button
            variant="outline"
            size="sm"
            onclick={() => onresetsource?.()}
            disabled={readySourceCount === 0 && invalidSourceCount === 0 && driftedSourceCount === 0}
          >
            Reset to live draft
          </Button>
        </div>
      </div>
    </div>
  {/if}

</div>
