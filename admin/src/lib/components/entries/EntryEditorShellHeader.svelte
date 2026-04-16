<script lang="ts">
  import { Button } from "$lib/components/ui/button";
  import { Badge } from "$lib/components/ui/badge";
  import { Separator } from "$lib/components/ui/separator";
  import * as DropdownMenu from "$lib/components/ui/dropdown-menu";
  import {
    ArrowLeft,
    Save,
    Trash2,
    MoreHorizontal,
    Loader2,
    Sparkles,
    Columns2,
    X,
    PanelLeftClose,
    PanelRightClose,
    Maximize2,
    Minimize2,
    PencilLine,
    PanelLeft,
    Users,
    Copy,
    Check,
    AlertCircle,
    Lock,
    Eye,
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
    rightRailOpen = false,
    workspacePreset = "write",
    availableWorkspacePresets = [],
    onback,
    ontoggleleftrail,
    ontogglerightrail,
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
    rightRailOpen?: boolean;
    workspacePreset?: string;
    availableWorkspacePresets?: WorkspacePreset[];
    onback?: () => void;
    ontoggleleftrail?: () => void;
    ontogglerightrail?: () => void;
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

  let showSourceWorkspaceSummary = $derived(
    canUseSourceMode && documentEditingMode === "source",
  );

  let showSourceRecovery = $derived(
    documentEditingMode === "source" && (readySourceCount > 0 || invalidSourceCount > 0 || driftedSourceCount > 0),
  );
  let activeWorkspaceLabel = $derived(
    availableWorkspacePresets.find((preset) => preset.value === workspacePreset)?.label ?? "Workspace",
  );
  let liveStatusMessage = $derived.by(() => {
    if (saving) return `${saveLabel} in progress.`;
    if (autosaving) return "Autosaving changes.";
    if (hasUnsavedChanges) return "There are unsaved changes.";
    if (leaseBlockedByName) return `${leaseBlockedByName} is editing this entry.`;
    if (softWarningByName) return `${softWarningByName} is also editing this entry.`;
    if (showContributionBadge && contributionStateLabel) {
      return `Contribution state is ${contributionStateLabel}.`;
    }
    return `Editing ${displayTitle}.`;
  });
</script>

<div class={`rounded-xl border bg-card/80 shadow-sm backdrop-blur-sm ${compactMode ? "p-3" : "p-4"}`}>
  <p class="sr-only" role="status" aria-live="polite" aria-atomic="true">{liveStatusMessage}</p>
  <div class="flex flex-col gap-4 lg:flex-row lg:items-start lg:justify-between">
    <div class="flex min-w-0 flex-1 items-start gap-3">
      <Button variant="ghost" size="sm" class="mt-0.5" onclick={() => onback?.()}>
        <ArrowLeft class="size-4" />
      </Button>
      <div class="min-w-0 flex-1">
        <div class="flex flex-wrap items-center gap-2" aria-label="Entry status summary">
          <Badge variant="outline">{collectionLabel || collectionName}</Badge>
          {#if showVersionBadge}
            <Badge variant="secondary">v{currentVersion}</Badge>
          {/if}
          <Badge variant="outline">{liveState}</Badge>
          {#if showReviewStateBadge}
            <Badge variant={reviewStateVariant}>{reviewStateLabel}</Badge>
          {/if}
        </div>
        <h1 class={`mt-2 font-semibold tracking-tight ${compactMode ? "text-xl leading-tight" : "text-2xl"}`}>{displayTitle}</h1>
        <p class="mt-2 max-w-3xl text-sm text-muted-foreground">{editorSummary}</p>
      </div>
    </div>
    <div class="flex flex-wrap items-center gap-2" aria-label="Editor shell controls">
      <Button
        variant="outline"
        size="sm"
        onclick={() => ontoggleleftrail?.()}
        aria-controls="entry-editor-left-rail"
        aria-expanded={leftRailOpen}
      >
        {#if leftRailOpen}
          <PanelLeftClose class="mr-2 size-4" />
          {compactMode ? "Close outline" : "Hide Left Rail"}
        {:else}
          <PanelLeft class="mr-2 size-4" />
          {compactMode ? "Outline" : "Show Left Rail"}
        {/if}
      </Button>
      <Button
        variant="outline"
        size="sm"
        onclick={() => ontogglerightrail?.()}
        aria-controls="entry-editor-right-rail"
        aria-expanded={rightRailOpen}
      >
        {#if rightRailOpen}
          <PanelRightClose class="mr-2 size-4" />
          {compactMode ? "Close tools" : "Hide Inspector"}
        {:else}
          <PanelRightClose class="mr-2 size-4 rotate-180" />
          {compactMode ? "Tools" : "Show Inspector"}
        {/if}
      </Button>
      <Button variant="outline" size="sm" onclick={() => ontogglefullscreen?.()}>
        {#if workspacePreset === "fullscreen"}
          <Minimize2 class="mr-2 size-4" />
          {compactMode ? "Exit immersive" : "Exit Fullscreen"}
        {:else}
          <Maximize2 class="mr-2 size-4" />
          {compactMode ? "Immersive" : "Fullscreen"}
        {/if}
      </Button>
    </div>
  </div>

  <div class="mt-4 flex flex-wrap items-center gap-2">
    {#if compactMode}
      <DropdownMenu.Root>
        <DropdownMenu.Trigger>
          <Button variant="outline" size="sm">
            <Columns2 class="mr-2 size-4" />
            {activeWorkspaceLabel}
          </Button>
        </DropdownMenu.Trigger>
        <DropdownMenu.Content align="start">
          {#each availableWorkspacePresets as preset}
            <DropdownMenu.Item onclick={() => onapplyworkspacepreset?.(preset.value)}>
              {#if preset.value === "write"}
                <PencilLine class="size-4" />
              {:else if preset.value === "collaborate"}
                <Users class="size-4" />
              {:else if preset.value === "structured"}
                <Columns2 class="size-4" />
              {:else if preset.value === "review"}
                <Copy class="size-4" />
              {:else}
                <Maximize2 class="size-4" />
              {/if}
              <span>{preset.label}</span>
            </DropdownMenu.Item>
          {/each}
        </DropdownMenu.Content>
      </DropdownMenu.Root>
    {:else}
      {#each availableWorkspacePresets as preset}
        <Button
          variant={workspacePreset === preset.value ? "default" : "outline"}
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
            <Copy class="mr-2 size-4" />
          {:else}
            <Maximize2 class="mr-2 size-4" />
          {/if}
          {preset.label}
        </Button>
      {/each}
    {/if}
    {#if canUseSourceMode}
      <Separator orientation="vertical" class="hidden h-8 md:block" />
      <Button
        variant={documentEditingMode === "visual" ? "default" : "outline"}
        size="sm"
        onclick={() => onsetdocumenteditingmode?.("visual")}
      >
        Visual
      </Button>
      <Button
        variant={documentEditingMode === "source" ? "default" : "outline"}
        size="sm"
        onclick={() => onsetdocumenteditingmode?.("source")}
      >
        Source
      </Button>
      {#if showSourceWorkspaceSummary}
        <div class="flex flex-wrap items-center gap-2 rounded-md border bg-muted/20 px-3 py-2 text-xs">
          <p class="font-medium text-foreground">Source workspace</p>
          {#if readySourceCount > 0}
            <Badge variant="outline">{readySourceCount} ready to commit</Badge>
          {/if}
          {#if invalidSourceCount > 0}
            <Badge variant="secondary">{invalidSourceCount} invalid</Badge>
          {/if}
          {#if driftedSourceCount > 0}
            <Badge variant="outline">{driftedSourceCount} drifted from live</Badge>
          {/if}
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
      {/if}
    {/if}
    {#if previewEnabled}
      <Separator orientation="vertical" class="hidden h-8 md:block" />
      <Button variant={previewOpen ? "default" : "outline"} size="sm" onclick={() => ontogglepreview?.()}>
        <Eye class="mr-2 size-4" />
        {compactMode ? previewModeLabel : previewOpen ? `Hide ${previewModeLabel}` : `Show ${previewModeLabel}`}
      </Button>
    {/if}
    {#if reviewToggleVisible}
      <Separator orientation="vertical" class="hidden h-8 md:block" />
      <Button
        variant="outline"
        size="sm"
        onclick={() => ontogglereviewsurface?.()}
        aria-controls="entry-editor-review-surface"
        aria-expanded={reviewSurfaceOpen}
      >
        <Columns2 class="mr-2 size-4" />
        {compactMode ? "Review" : reviewSurfaceOpen ? "Hide Review" : "Show Review"}
      </Button>
    {/if}
    {#if hasLiveBaseline}
      <Button variant="outline" size="sm" onclick={() => oncomparedrafttolive?.()} disabled={liveCompareLoading}>
        {#if liveCompareLoading}
          <Loader2 class="mr-2 size-4 animate-spin" />
        {:else}
          <Copy class="mr-2 size-4" />
        {/if}
        Compare Draft to Live
      </Button>
    {/if}
  </div>

  {#if showSourceRecovery}
    <div class="mt-4 rounded-md border bg-muted/20 px-4 py-3">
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
          <p class="mt-1 text-xs leading-5 text-muted-foreground">
            Local source buffers stay separate from the live CRDT draft until you commit them. Review and compare continue to follow the live draft.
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

  <div class="mt-4 flex flex-wrap items-center gap-2">
    {#if leaseOwned}
      <Badge variant="outline" class="gap-1.5 border-emerald-300 bg-emerald-50 text-emerald-700 dark:bg-emerald-950/30 dark:text-emerald-400">
        <Lock class="size-3" />
        You are editing
      </Badge>
    {/if}
    {#if leaseBlockedByName}
      <Badge variant="outline" class="gap-1.5 border-amber-300 bg-amber-50 text-amber-700 dark:bg-amber-950/30 dark:text-amber-400">
        <Lock class="size-3" />
        {leaseBlockedByName} is editing
      </Badge>
    {/if}
    {#if !leaseBlockedByName && softWarningByName}
      <Badge variant="outline" class="gap-1.5 border-sky-300 bg-sky-50 text-sky-700 dark:bg-sky-950/30 dark:text-sky-400">
        <Users class="size-3" />
        {softWarningByName} is also editing
      </Badge>
    {/if}
    {#if autosaving}
      <span class="flex items-center gap-1.5 text-xs text-muted-foreground">
        <Loader2 class="size-3 animate-spin" />
        Saving...
      </span>
    {:else if hasUnsavedChanges}
      <span class="text-xs text-muted-foreground">Unsaved changes</span>
    {/if}
    {#if showContributionBadge}
      <Badge variant={contributionStateVariant} class="gap-1.5">
        <Sparkles class="size-3" />
        {contributionStateLabel}
      </Badge>
    {/if}
    {#if showEntryActions}
      <DropdownMenu.Root>
        <DropdownMenu.Trigger>
          <Button variant="outline" size="sm">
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

  {#if showReviewRecovery}
    <div class="mt-4 rounded-lg border bg-muted/20 p-4">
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
          <p class="mt-2 text-sm font-medium">
            Work through feedback without leaving the main editor shell.
          </p>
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
