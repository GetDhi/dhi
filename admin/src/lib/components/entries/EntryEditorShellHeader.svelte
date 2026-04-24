<script lang="ts">
  import { Badge } from "$lib/components/ui/badge";
  import { Button } from "$lib/components/ui/button";
  import * as DropdownMenu from "$lib/components/ui/dropdown-menu";
  import {
    ArrowLeft,
    Check,
    Columns2,
    Copy,
    Loader2,
    Maximize2,
    MoreHorizontal,
    PanelLeft,
    PencilLine,
    Save,
    Settings2,
    Trash2,
    X,
  } from "@lucide/svelte";

  let {
    collectionLabel = "",
    collectionName = "",
    liveState = "",
    loading = false,
    isNew = false,
    entryTitle = "",
    leftRailOpen = false,
    leftRailCollapsed = false,
    rightRailOpen = false,
    activeRightPanel = "details",
    hasDocumentFields = false,
    documentSessionMode = "edit",
    workspacePreset = "write",
    onback,
    ontoggleleftrail,
    ontoggleleftrailcollapse,
    ontogglefullscreen,
    canUseSourceMode = false,
    documentEditingMode = "visual",
    onsetdocumenteditingmode,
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
    workspaceStatusTone = "outline",
  }: {
    collectionLabel?: string;
    collectionName?: string;
    liveState?: string;
    loading?: boolean;
    isNew?: boolean;
    entryTitle?: string;
    leftRailOpen?: boolean;
    leftRailCollapsed?: boolean;
    rightRailOpen?: boolean;
    activeRightPanel?: "details";
    hasDocumentFields?: boolean;
    documentSessionMode?: "edit" | "view";
    workspacePreset?: string;
    onback?: () => void;
    ontoggleleftrail?: () => void;
    ontoggleleftrailcollapse?: () => void;
    ontogglefullscreen?: () => void;
    canUseSourceMode?: boolean;
    documentEditingMode?: "visual" | "source";
    onsetdocumenteditingmode?: (mode: "visual" | "source") => void;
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
    workspaceStatusTone?: "default" | "secondary" | "outline";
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

  let saveStateVariant = $derived.by<"default" | "secondary" | "outline">(() => {
    if (saving) return "secondary";
    if (hasUnsavedChanges) return "default";
    return "outline";
  });

  let secondaryLine = $derived.by(() => {
    const parts = [collectionLabel || collectionName];
    if (liveState) {
      parts.push(liveState);
    }
    if (leaseBlockedByName) {
      parts.push(`${leaseBlockedByName} editing`);
    } else if (softWarningByName) {
      parts.push(`${softWarningByName} also editing`);
    } else {
      parts.push(saveStateLabel);
    }
    return parts.filter(Boolean).join(" · ");
  });

  let showSourceRecovery = $derived(
    documentEditingMode === "source" && (readySourceCount > 0 || invalidSourceCount > 0 || driftedSourceCount > 0),
  );

  let liveStatusMessage = $derived.by(() => {
    if (saving) return `${saveLabel} in progress.`;
    if (hasUnsavedChanges) return "There are unsaved changes.";
    if (leaseBlockedByName) return `${leaseBlockedByName} is editing this entry.`;
    if (softWarningByName) return `${softWarningByName} is also editing this entry.`;
    return `Editing ${displayTitle}.`;
  });
</script>

<div class="rounded-lg border bg-card">
  <p class="sr-only" role="status" aria-live="polite" aria-atomic="true">{liveStatusMessage}</p>

  <div class="flex flex-col gap-4 p-4">
    <div class="flex items-start justify-between gap-3">
      <div class="flex min-w-0 items-start gap-2">
        <Button variant="ghost" size="icon-sm" aria-label="Back to entries" onclick={() => onback?.()}>
          <ArrowLeft class="size-4" />
        </Button>
        <Button
          variant={leftRailOpen ? "secondary" : "ghost"}
          size="icon-sm"
          aria-label={leftRailOpen ? "Hide navigation rail" : "Show navigation rail"}
          title={leftRailOpen ? "Hide navigation rail" : "Show navigation rail"}
          onclick={() => ontoggleleftrail?.()}
        >
          <PanelLeft class="size-4" />
        </Button>

        <div class="min-w-0 pl-1">
          <div class="flex min-w-0 flex-wrap items-center gap-2.5">
            <h1 class={`truncate font-semibold tracking-tight ${loading ? "text-muted-foreground" : ""} ${isNew ? "text-xl" : "text-2xl"}`}>
              {displayTitle}
            </h1>
            <Badge variant={saveStateVariant} class="text-[10px]">
              {saveStateLabel}
            </Badge>
            {#if workspaceLabel}
              <Badge variant="outline" class="text-[10px]">{workspaceLabel}</Badge>
            {/if}
            {#if workspaceStatus}
              <Badge variant={workspaceStatusTone} class="text-[10px]">{workspaceStatus}</Badge>
            {/if}
          </div>
          <p class="mt-1 truncate text-sm text-muted-foreground">{secondaryLine}</p>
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

    <div class="flex flex-wrap items-center justify-between gap-3 border-t pt-3">
      <div class="flex flex-wrap items-center gap-2">
        {#if hasDocumentFields && documentEditingMode === "visual" && canEditWorkspace}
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
      </div>

      <div class="flex shrink-0 items-center gap-2">
        <Button
          variant={rightRailOpen && activeRightPanel === "details" ? "secondary" : "ghost"}
          size="icon-sm"
          aria-label={rightRailOpen ? "Hide entry sidebar" : "Show entry sidebar"}
          title={rightRailOpen ? "Hide entry sidebar" : "Show entry sidebar"}
          onclick={() => ontogglerightrail?.()}
        >
          <Settings2 class="size-4" />
        </Button>

        <DropdownMenu.Root>
          <DropdownMenu.Trigger>
            <Button variant="outline" size="icon-sm" aria-label="Editor options">
              <MoreHorizontal class="size-4" />
            </Button>
          </DropdownMenu.Trigger>
          <DropdownMenu.Content align="end" class="w-56">
            <DropdownMenu.Label>Editor</DropdownMenu.Label>
            <DropdownMenu.Item onSelect={() => ontoggleleftrail?.()}>
              <PanelLeft class="size-4" />
              <span>{leftRailOpen ? "Hide navigation" : "Show navigation"}</span>
            </DropdownMenu.Item>
            {#if leftRailOpen}
              <DropdownMenu.Item onSelect={() => ontoggleleftrailcollapse?.()}>
                <Columns2 class="size-4" />
                <span>{leftRailCollapsed ? "Expand navigation" : "Collapse navigation"}</span>
              </DropdownMenu.Item>
            {/if}

          {#if canUseSourceMode}
            <DropdownMenu.Sub>
              <DropdownMenu.SubTrigger>
                <Columns2 class="size-4" />
                <span>Editing mode</span>
              </DropdownMenu.SubTrigger>
              <DropdownMenu.SubContent class="w-44">
                <DropdownMenu.Item onSelect={() => onsetdocumenteditingmode?.("visual")}>
                  {#if documentEditingMode === "visual"}
                    <Check class="size-4" />
                  {:else}
                    <PencilLine class="size-4" />
                  {/if}
                  <span>Visual</span>
                </DropdownMenu.Item>
                <DropdownMenu.Item onSelect={() => onsetdocumenteditingmode?.("source")} disabled={documentSessionMode !== "edit"}>
                  {#if documentEditingMode === "source"}
                    <Check class="size-4" />
                  {:else}
                    <Columns2 class="size-4" />
                  {/if}
                  <span>Source</span>
                </DropdownMenu.Item>
              </DropdownMenu.SubContent>
            </DropdownMenu.Sub>
          {/if}

          {#if hasDocumentFields && documentEditingMode === "visual" && canEditWorkspace}
            <DropdownMenu.Sub>
              <DropdownMenu.SubTrigger>
                <PencilLine class="size-4" />
                <span>Document mode</span>
              </DropdownMenu.SubTrigger>
              <DropdownMenu.SubContent class="w-44">
                <DropdownMenu.Item onSelect={() => onsetdocumentsessionmode?.("edit")}>
                  {#if documentSessionMode === "edit"}
                    <Check class="size-4" />
                  {:else}
                    <PencilLine class="size-4" />
                  {/if}
                  <span>Edit</span>
                </DropdownMenu.Item>
                <DropdownMenu.Item onSelect={() => onsetdocumentsessionmode?.("view")}>
                  {#if documentSessionMode === "view"}
                    <Check class="size-4" />
                  {:else}
                    <Columns2 class="size-4" />
                  {/if}
                  <span>View</span>
                </DropdownMenu.Item>
              </DropdownMenu.SubContent>
            </DropdownMenu.Sub>
          {/if}

          <DropdownMenu.Item onSelect={() => ontogglefullscreen?.()}>
            {#if workspacePreset === "fullscreen"}
              <Maximize2 class="size-4" />
              <span>Exit focus mode</span>
            {:else}
              <Maximize2 class="size-4" />
              <span>Enter focus mode</span>
            {/if}
          </DropdownMenu.Item>

          {#if showEntryActions}
            <DropdownMenu.Separator />
            <DropdownMenu.Label>Entry</DropdownMenu.Label>
            <DropdownMenu.Item onSelect={() => onduplicate?.()} disabled={duplicating || !canCreateEntries}>
              <Copy class="size-4" />
              <span>{duplicating ? "Duplicating..." : "Duplicate"}</span>
            </DropdownMenu.Item>
            <DropdownMenu.Item class="text-destructive" disabled={!canDeleteCurrentEntry} onSelect={() => onshowdelete?.()}>
              <Trash2 class="size-4" />
              <span>Delete entry</span>
            </DropdownMenu.Item>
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
