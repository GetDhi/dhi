<script lang="ts">
  import { Badge } from "$lib/components/ui/badge";
  import { Button } from "$lib/components/ui/button";
  import * as DropdownMenu from "$lib/components/ui/dropdown-menu";
  import {
    ArrowLeft,
    Check,
    Clock3,
    Columns2,
    Copy,
    Eye,
    Loader2,
    Maximize2,
    MessageSquare,
    Minimize2,
    MoreHorizontal,
    PanelLeft,
    PencilLine,
    Save,
    Sparkles,
    Trash2,
    Users,
    X,
  } from "@lucide/svelte";

  type WorkspacePreset = {
    value: string;
    label: string;
  };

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
    workspacePreset = "write",
    availableWorkspacePresets = [],
    onback,
    ontoggleleftrail,
    ontoggleleftrailcollapse,
    ontogglefullscreen,
    onapplyworkspacepreset,
    canUseSourceMode = false,
    documentEditingMode = "visual",
    onsetdocumenteditingmode,
    readySourceCount = 0,
    invalidSourceCount = 0,
    driftedSourceCount = 0,
    oncommitreadysource,
    onresetsource,
    previewEnabled = false,
    previewOpen = false,
    previewModeLabel = "Preview",
    ontogglepreview,
    reviewToggleVisible = false,
    reviewSurfaceOpen = false,
    ontogglereviewsurface,
    onopencommentspanel,
    onopenhistorypanel,
    hasLiveBaseline = false,
    liveCompareLoading = false,
    oncomparedrafttolive,
    leaseBlockedByName = "",
    softWarningByName = "",
    autosaving = false,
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
    showReviewRecovery = false,
    reviewRecoverySummary = "",
    latestChangesRequestedNote = "",
    showOpenPrimaryBlocker = false,
    onopenprimaryblocker,
    showOpenReviewBlockers = false,
    onopenreviewblockers,
    showApplyAndResolveSuggestion = false,
    onapplyandresolve,
    showApplyNextSuggestion = false,
    onapplynextsuggestion,
    showCompareBlockerToLive = false,
    oncompareblockertolive,
    showRequestReviewAgain = false,
    requestReviewAgainDisabled = false,
    onrequestreviewagain,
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
    activeRightPanel?: "details" | "comments" | "history" | "activity";
    workspacePreset?: string;
    availableWorkspacePresets?: WorkspacePreset[];
    onback?: () => void;
    ontoggleleftrail?: () => void;
    ontoggleleftrailcollapse?: () => void;
    ontogglefullscreen?: () => void;
    onapplyworkspacepreset?: (preset: string) => void;
    canUseSourceMode?: boolean;
    documentEditingMode?: "visual" | "source";
    onsetdocumenteditingmode?: (mode: "visual" | "source") => void;
    readySourceCount?: number;
    invalidSourceCount?: number;
    driftedSourceCount?: number;
    oncommitreadysource?: () => void;
    onresetsource?: () => void;
    previewEnabled?: boolean;
    previewOpen?: boolean;
    previewModeLabel?: string;
    ontogglepreview?: () => void;
    reviewToggleVisible?: boolean;
    reviewSurfaceOpen?: boolean;
    ontogglereviewsurface?: () => void;
    onopencommentspanel?: () => void;
    onopenhistorypanel?: () => void;
    hasLiveBaseline?: boolean;
    liveCompareLoading?: boolean;
    oncomparedrafttolive?: () => void;
    leaseBlockedByName?: string;
    softWarningByName?: string;
    autosaving?: boolean;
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
    showReviewRecovery?: boolean;
    reviewRecoverySummary?: string;
    latestChangesRequestedNote?: string;
    showOpenPrimaryBlocker?: boolean;
    onopenprimaryblocker?: () => void;
    showOpenReviewBlockers?: boolean;
    onopenreviewblockers?: () => void;
    showApplyAndResolveSuggestion?: boolean;
    onapplyandresolve?: () => void;
    showApplyNextSuggestion?: boolean;
    onapplynextsuggestion?: () => void;
    showCompareBlockerToLive?: boolean;
    oncompareblockertolive?: () => void;
    showRequestReviewAgain?: boolean;
    requestReviewAgainDisabled?: boolean;
    onrequestreviewagain?: () => void;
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
    if (autosaving) return "Saving";
    if (hasUnsavedChanges) return "Unsaved";
    return "Saved";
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
    if (autosaving) return "Autosaving changes.";
    if (hasUnsavedChanges) return "There are unsaved changes.";
    if (leaseBlockedByName) return `${leaseBlockedByName} is editing this entry.`;
    if (softWarningByName) return `${softWarningByName} is also editing this entry.`;
    return `Editing ${displayTitle}.`;
  });
</script>

<div class="rounded-xl border bg-card">
  <p class="sr-only" role="status" aria-live="polite" aria-atomic="true">{liveStatusMessage}</p>

  <div class="flex items-start justify-between gap-3 p-4">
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
        <h1 class={`truncate font-semibold tracking-tight ${loading ? "text-muted-foreground" : ""} ${isNew ? "text-xl" : "text-2xl"}`}>
          {displayTitle}
        </h1>
        <p class="mt-1 truncate text-sm text-muted-foreground">{secondaryLine}</p>
      </div>
    </div>

    <div class="flex shrink-0 items-center gap-2">
      <Button
        variant={rightRailOpen && activeRightPanel === "comments" ? "secondary" : "ghost"}
        size="icon-sm"
        aria-label="Open comments and review panel"
        title="Open comments and review panel"
        onclick={() => onopencommentspanel?.()}
      >
        <MessageSquare class="size-4" />
      </Button>
      <Button
        variant={rightRailOpen && activeRightPanel === "history" ? "secondary" : "ghost"}
        size="icon-sm"
        aria-label="Open history and locale panel"
        title="Open history and locale panel"
        onclick={() => onopenhistorypanel?.()}
      >
        <Clock3 class="size-4" />
      </Button>

      {#if previewEnabled}
        <Button variant={previewOpen ? "secondary" : "outline"} size="sm" onclick={() => ontogglepreview?.()}>
          <Eye class="mr-2 size-4" />
          {previewModeLabel}
        </Button>
      {/if}

      <DropdownMenu.Root>
        <DropdownMenu.Trigger>
          <Button variant="outline" size="icon-sm" aria-label="Editor options">
            <MoreHorizontal class="size-4" />
          </Button>
        </DropdownMenu.Trigger>
        <DropdownMenu.Content align="end" class="w-56">
          <DropdownMenu.Label>Editor</DropdownMenu.Label>
          <DropdownMenu.Item onclick={() => ontoggleleftrail?.()}>
            <PanelLeft class="size-4" />
            <span>{leftRailOpen ? "Hide navigation" : "Show navigation"}</span>
          </DropdownMenu.Item>
          {#if leftRailOpen}
            <DropdownMenu.Item onclick={() => ontoggleleftrailcollapse?.()}>
              <Columns2 class="size-4" />
              <span>{leftRailCollapsed ? "Expand navigation" : "Collapse navigation"}</span>
            </DropdownMenu.Item>
          {/if}

          <DropdownMenu.Sub>
            <DropdownMenu.SubTrigger>
              <Sparkles class="size-4" />
              <span>Workspace</span>
            </DropdownMenu.SubTrigger>
            <DropdownMenu.SubContent class="w-48">
              {#each availableWorkspacePresets as preset}
                <DropdownMenu.Item onclick={() => onapplyworkspacepreset?.(preset.value)}>
                  {#if workspacePreset === preset.value}
                    <Check class="size-4" />
                  {:else if preset.value === "write"}
                    <PencilLine class="size-4" />
                  {:else if preset.value === "collaborate"}
                    <Users class="size-4" />
                  {:else if preset.value === "structured"}
                    <Columns2 class="size-4" />
                  {:else if preset.value === "review"}
                    <MessageSquare class="size-4" />
                  {:else}
                    <Maximize2 class="size-4" />
                  {/if}
                  <span>{preset.label}</span>
                </DropdownMenu.Item>
              {/each}
            </DropdownMenu.SubContent>
          </DropdownMenu.Sub>

          {#if canUseSourceMode}
            <DropdownMenu.Sub>
              <DropdownMenu.SubTrigger>
                <Columns2 class="size-4" />
                <span>Editing mode</span>
              </DropdownMenu.SubTrigger>
              <DropdownMenu.SubContent class="w-44">
                <DropdownMenu.Item onclick={() => onsetdocumenteditingmode?.("visual")}>
                  {#if documentEditingMode === "visual"}
                    <Check class="size-4" />
                  {:else}
                    <PencilLine class="size-4" />
                  {/if}
                  <span>Visual</span>
                </DropdownMenu.Item>
                <DropdownMenu.Item onclick={() => onsetdocumenteditingmode?.("source")}>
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

          {#if reviewToggleVisible}
            <DropdownMenu.Item onclick={() => ontogglereviewsurface?.()}>
              <Columns2 class="size-4" />
              <span>{reviewSurfaceOpen ? "Hide compare" : "Open compare"}</span>
            </DropdownMenu.Item>
          {/if}
          {#if hasLiveBaseline}
            <DropdownMenu.Item onclick={() => oncomparedrafttolive?.()} disabled={liveCompareLoading}>
              <Copy class="size-4" />
              <span>Draft vs live</span>
            </DropdownMenu.Item>
          {/if}
          <DropdownMenu.Item onclick={() => ontogglefullscreen?.()}>
            {#if workspacePreset === "fullscreen"}
              <Minimize2 class="size-4" />
              <span>Exit immersive</span>
            {:else}
              <Maximize2 class="size-4" />
              <span>Enter immersive</span>
            {/if}
          </DropdownMenu.Item>

          {#if showEntryActions}
            <DropdownMenu.Separator />
            <DropdownMenu.Label>Entry</DropdownMenu.Label>
            <DropdownMenu.Item onclick={() => onduplicate?.()} disabled={duplicating || !canCreateEntries}>
              <Copy class="size-4" />
              <span>{duplicating ? "Duplicating..." : "Duplicate"}</span>
            </DropdownMenu.Item>
            <DropdownMenu.Item class="text-destructive" disabled={!canDeleteCurrentEntry} onclick={() => onshowdelete?.()}>
              <Trash2 class="size-4" />
              <span>Delete entry</span>
            </DropdownMenu.Item>
          {/if}
        </DropdownMenu.Content>
      </DropdownMenu.Root>

      <Button onclick={() => onsave?.()} disabled={saveDisabled}>
        {#if saving}
          <Loader2 class="mr-2 size-4 animate-spin" />
          Saving...
        {:else}
          <Save class="mr-2 size-4" />
          {saveLabel}
        {/if}
      </Button>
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

  {#if showReviewRecovery}
    <div class="border-t px-4 py-3">
      <div class="flex flex-col gap-3 xl:flex-row xl:items-center xl:justify-between">
        <div class="min-w-0">
          <p class="text-sm font-medium text-foreground">{reviewRecoverySummary}</p>
          {#if latestChangesRequestedNote}
            <p class="mt-1 truncate text-xs text-muted-foreground">{latestChangesRequestedNote}</p>
          {/if}
        </div>
        <div class="flex flex-wrap gap-2">
          {#if showOpenPrimaryBlocker}
            <Button variant="outline" size="sm" onclick={() => onopenprimaryblocker?.()}>
              Open next blocker
            </Button>
          {:else if showOpenReviewBlockers}
            <Button variant="outline" size="sm" onclick={() => onopenreviewblockers?.()}>
              Open review blockers
            </Button>
          {/if}
          {#if showApplyAndResolveSuggestion}
            <Button variant="outline" size="sm" onclick={() => onapplyandresolve?.()}>
              Apply + resolve
            </Button>
          {/if}
          {#if showApplyNextSuggestion}
            <Button variant="outline" size="sm" onclick={() => onapplynextsuggestion?.()}>
              Apply next suggestion
            </Button>
          {/if}
          {#if showCompareBlockerToLive}
            <Button variant="outline" size="sm" onclick={() => oncompareblockertolive?.()} disabled={liveCompareLoading}>
              Compare blocker to live
            </Button>
          {/if}
          {#if showRequestReviewAgain}
            <Button size="sm" onclick={() => onrequestreviewagain?.()} disabled={requestReviewAgainDisabled}>
              Request review again
            </Button>
          {/if}
        </div>
      </div>
    </div>
  {/if}
</div>
