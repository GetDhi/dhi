<script lang="ts">
  import { Button } from "$lib/components/ui/button";
  import { Badge } from "$lib/components/ui/badge";
  import { Separator } from "$lib/components/ui/separator";
  import * as DropdownMenu from "$lib/components/ui/dropdown-menu";
  import {
    AlertCircle,
    ArrowLeft,
    Check,
    Clock3,
    Columns2,
    Copy,
    Eye,
    Loader2,
    Lock,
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
    showVersionBadge = false,
    currentVersion = 0,
    liveState = "",
    showReviewStateBadge = false,
    reviewStateVariant = "outline",
    reviewStateLabel = "",
    loading = false,
    isNew = false,
    entryTitle = "",
    editorSummary = "",
    compactMode = false,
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
    leaseOwned = false,
    leaseBlockedByName = "",
    softWarningByName = "",
    autosaving = false,
    hasUnsavedChanges = false,
    showContributionBadge = false,
    contributionStateVariant = "outline",
    contributionStateLabel = "",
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
    reviewChangesRequested = false,
    openReviewThreadCount = 0,
    suggestionBlockerCount = 0,
    appliedSuggestionBlockerCount = 0,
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
    showVersionBadge?: boolean;
    currentVersion?: number;
    liveState?: string;
    showReviewStateBadge?: boolean;
    reviewStateVariant?: "default" | "secondary" | "outline";
    reviewStateLabel?: string;
    loading?: boolean;
    isNew?: boolean;
    entryTitle?: string;
    editorSummary?: string;
    compactMode?: boolean;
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
    leaseOwned?: boolean;
    leaseBlockedByName?: string;
    softWarningByName?: string;
    autosaving?: boolean;
    hasUnsavedChanges?: boolean;
    showContributionBadge?: boolean;
    contributionStateVariant?: "default" | "secondary" | "outline" | "destructive";
    contributionStateLabel?: string;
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
    reviewChangesRequested?: boolean;
    openReviewThreadCount?: number;
    suggestionBlockerCount?: number;
    appliedSuggestionBlockerCount?: number;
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

  <div class="flex flex-col gap-4 p-4">
    <div class="flex flex-col gap-4 xl:flex-row xl:items-start xl:justify-between">
      <div class="flex min-w-0 items-start gap-3">
        <Button variant="ghost" size="icon-sm" aria-label="Back to entries" onclick={() => onback?.()}>
          <ArrowLeft class="size-4" />
        </Button>
        <div class="min-w-0 flex-1">
          <h1 class={`truncate font-semibold tracking-tight ${compactMode ? "text-xl" : "text-2xl"}`}>{displayTitle}</h1>
          <div class="mt-2 flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
            <span>{collectionLabel || collectionName}</span>
            {#if showVersionBadge}
              <Badge variant="outline">v{currentVersion}</Badge>
            {/if}
            <Badge variant="outline">{liveState}</Badge>
            {#if showReviewStateBadge}
              <Badge variant={reviewStateVariant}>{reviewStateLabel}</Badge>
            {/if}
            {#if showContributionBadge}
              <Badge variant={contributionStateVariant}>{contributionStateLabel}</Badge>
            {/if}
          </div>
          {#if editorSummary}
            <p class="mt-2 max-w-3xl text-sm leading-6 text-muted-foreground">{editorSummary}</p>
          {/if}
        </div>
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <div class="flex items-center gap-1 rounded-lg border bg-muted/20 p-1">
          <Button
            variant={leftRailOpen ? "secondary" : "ghost"}
            size="icon-sm"
            aria-label={leftRailOpen ? "Hide navigation rail" : "Show navigation rail"}
            title={leftRailOpen ? "Hide navigation rail" : "Show navigation rail"}
            onclick={() => ontoggleleftrail?.()}
          >
            <PanelLeft class="size-4" />
          </Button>
          <Button
            variant={leftRailOpen && leftRailCollapsed ? "secondary" : "ghost"}
            size="icon-sm"
            aria-label={leftRailCollapsed ? "Expand navigation rail" : "Collapse navigation rail"}
            title={leftRailCollapsed ? "Expand navigation rail" : "Collapse navigation rail"}
            onclick={() => ontoggleleftrailcollapse?.()}
            disabled={!leftRailOpen}
          >
            <Columns2 class="size-4" />
          </Button>
        </div>

        <Separator orientation="vertical" class="hidden h-8 md:block" />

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
            {compactMode ? "Preview" : previewModeLabel}
          </Button>
        {/if}

        {#if showEntryActions}
          <DropdownMenu.Root>
            <DropdownMenu.Trigger>
              <Button variant="outline" size="icon-sm" aria-label="More entry actions">
                <MoreHorizontal class="size-4" />
              </Button>
            </DropdownMenu.Trigger>
            <DropdownMenu.Content align="end">
              <DropdownMenu.Item onclick={() => onduplicate?.()} disabled={duplicating || !canCreateEntries}>
                <Copy class="size-4" />
                <span>{duplicating ? "Duplicating..." : "Duplicate"}</span>
              </DropdownMenu.Item>
              <DropdownMenu.Separator />
              <DropdownMenu.Item class="text-destructive" disabled={!canDeleteCurrentEntry} onclick={() => onshowdelete?.()}>
                <Trash2 class="size-4" />
                <span>Delete entry</span>
              </DropdownMenu.Item>
            </DropdownMenu.Content>
          </DropdownMenu.Root>
        {/if}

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

    <div class="flex flex-wrap items-center gap-2 border-t pt-3">
      {#each availableWorkspacePresets as preset}
        <Button
          variant={workspacePreset === preset.value ? "secondary" : "ghost"}
          size="sm"
          onclick={() => onapplyworkspacepreset?.(preset.value)}
        >
          {#if preset.value === "write"}
            <PencilLine class="mr-2 size-4" />
          {:else if preset.value === "collaborate"}
            <Users class="mr-2 size-4" />
          {:else if preset.value === "structured"}
            <Columns2 class="mr-2 size-4" />
          {:else if preset.value === "review"}
            <MessageSquare class="mr-2 size-4" />
          {:else}
            <Maximize2 class="mr-2 size-4" />
          {/if}
          {preset.label}
        </Button>
      {/each}

      {#if canUseSourceMode}
        <Separator orientation="vertical" class="hidden h-8 lg:block" />
        <Button
          variant={documentEditingMode === "visual" ? "secondary" : "ghost"}
          size="sm"
          onclick={() => onsetdocumenteditingmode?.("visual")}
        >
          Visual
        </Button>
        <Button
          variant={documentEditingMode === "source" ? "secondary" : "ghost"}
          size="sm"
          onclick={() => onsetdocumenteditingmode?.("source")}
        >
          Source
        </Button>
      {/if}

      {#if reviewToggleVisible}
        <Separator orientation="vertical" class="hidden h-8 lg:block" />
        <Button variant={reviewSurfaceOpen ? "secondary" : "ghost"} size="sm" onclick={() => ontogglereviewsurface?.()}>
          <Columns2 class="mr-2 size-4" />
          Compare
        </Button>
      {/if}

      {#if hasLiveBaseline}
        <Button variant="ghost" size="sm" onclick={() => oncomparedrafttolive?.()} disabled={liveCompareLoading}>
          {#if liveCompareLoading}
            <Loader2 class="mr-2 size-4 animate-spin" />
          {:else}
            <Copy class="mr-2 size-4" />
          {/if}
          Draft vs live
        </Button>
      {/if}

      <Button variant="ghost" size="sm" onclick={() => ontogglefullscreen?.()}>
        {#if workspacePreset === "fullscreen"}
          <Minimize2 class="mr-2 size-4" />
          Exit immersive
        {:else}
          <Maximize2 class="mr-2 size-4" />
          Immersive
        {/if}
      </Button>
    </div>

    <div class="flex flex-wrap items-center gap-3 text-xs text-muted-foreground">
      {#if leaseOwned}
        <span class="inline-flex items-center gap-1.5">
          <Lock class="size-3.5" />
          You are editing
        </span>
      {/if}
      {#if leaseBlockedByName}
        <span class="inline-flex items-center gap-1.5">
          <Lock class="size-3.5" />
          {leaseBlockedByName} is editing
        </span>
      {/if}
      {#if !leaseBlockedByName && softWarningByName}
        <span class="inline-flex items-center gap-1.5">
          <Users class="size-3.5" />
          {softWarningByName} is also editing
        </span>
      {/if}
      {#if autosaving}
        <span class="inline-flex items-center gap-1.5">
          <Loader2 class="size-3.5 animate-spin" />
          Saving...
        </span>
      {:else if hasUnsavedChanges}
        <span>Unsaved changes</span>
      {/if}
    </div>
  </div>

  {#if showSourceRecovery}
    <div class="border-t px-4 py-4">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div>
          <div class="flex flex-wrap items-center gap-2">
            <p class="text-sm font-medium text-foreground">Source recovery</p>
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
          <p class="mt-1 max-w-3xl text-xs leading-5 text-muted-foreground">
            Source buffers stay separate from the collaborative draft until you commit them, so structured editing and recovery can stay explicit.
          </p>
        </div>
        <div class="flex flex-wrap items-center gap-2">
          <Button variant="outline" size="sm" onclick={() => oncommitreadysource?.()} disabled={readySourceCount === 0}>
            <Save class="mr-2 size-3.5" />
            Commit ready JSON
          </Button>
          <Button
            variant="outline"
            size="sm"
            onclick={() => onresetsource?.()}
            disabled={readySourceCount === 0 && invalidSourceCount === 0 && driftedSourceCount === 0}
          >
            <X class="mr-2 size-3.5" />
            Reset to live draft
          </Button>
        </div>
      </div>
    </div>
  {/if}

  {#if showReviewRecovery}
    <div class="border-t px-4 py-4">
      <div class="flex flex-col gap-4 xl:flex-row xl:items-center xl:justify-between">
        <div class="min-w-0">
          <div class="flex flex-wrap items-center gap-2">
            <Badge variant="secondary">Review recovery</Badge>
            {#if reviewChangesRequested}
              <Badge variant="outline">Changes requested</Badge>
            {/if}
            {#if openReviewThreadCount > 0}
              <Badge variant="outline">
                {openReviewThreadCount} blocker{openReviewThreadCount === 1 ? "" : "s"}
              </Badge>
            {/if}
            {#if suggestionBlockerCount > 0}
              <Badge variant="outline">
                {suggestionBlockerCount} suggestion{suggestionBlockerCount === 1 ? "" : "s"}
              </Badge>
            {/if}
            {#if appliedSuggestionBlockerCount > 0}
              <Badge variant="outline">
                {appliedSuggestionBlockerCount} applied suggestion{appliedSuggestionBlockerCount === 1 ? "" : "s"}
              </Badge>
            {/if}
          </div>
          <p class="mt-2 text-sm font-medium text-foreground">Move through feedback without losing the draft context.</p>
          <p class="mt-1 text-sm leading-6 text-muted-foreground">{reviewRecoverySummary}</p>
          {#if latestChangesRequestedNote}
            <p class="mt-2 line-clamp-2 text-sm text-muted-foreground">
              <span class="font-medium text-foreground">Latest requested changes:</span>
              <span class="ml-1">{latestChangesRequestedNote}</span>
            </p>
          {/if}
        </div>
        <div class="flex flex-wrap gap-2">
          {#if showOpenPrimaryBlocker}
            <Button variant="outline" size="sm" onclick={() => onopenprimaryblocker?.()}>
              <AlertCircle class="mr-2 size-3.5" />
              Open next blocker
            </Button>
          {:else if showOpenReviewBlockers}
            <Button variant="outline" size="sm" onclick={() => onopenreviewblockers?.()}>
              <AlertCircle class="mr-2 size-3.5" />
              Open review blockers
            </Button>
          {/if}
          {#if showApplyAndResolveSuggestion}
            <Button variant="outline" size="sm" onclick={() => onapplyandresolve?.()}>
              <Check class="mr-2 size-3.5" />
              Apply + resolve
            </Button>
          {/if}
          {#if showApplyNextSuggestion}
            <Button variant="outline" size="sm" onclick={() => onapplynextsuggestion?.()}>
              <Sparkles class="mr-2 size-3.5" />
              Apply next suggestion
            </Button>
          {/if}
          {#if showCompareBlockerToLive}
            <Button variant="outline" size="sm" onclick={() => oncompareblockertolive?.()} disabled={liveCompareLoading}>
              {#if liveCompareLoading}
                <Loader2 class="mr-2 size-3.5 animate-spin" />
              {:else}
                <Columns2 class="mr-2 size-3.5" />
              {/if}
              Compare blocker to live
            </Button>
          {/if}
          {#if hasLiveBaseline}
            <Button variant="outline" size="sm" onclick={() => oncomparedrafttolive?.()} disabled={liveCompareLoading}>
              {#if liveCompareLoading}
                <Loader2 class="mr-2 size-3.5 animate-spin" />
              {:else}
                <Copy class="mr-2 size-3.5" />
              {/if}
              Compare draft to live
            </Button>
          {/if}
          {#if showRequestReviewAgain}
            <Button size="sm" onclick={() => onrequestreviewagain?.()} disabled={requestReviewAgainDisabled}>
              <Check class="mr-2 size-3.5" />
              Request review again
            </Button>
          {/if}
        </div>
      </div>
    </div>
  {/if}
</div>
