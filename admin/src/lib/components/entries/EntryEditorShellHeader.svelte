<script lang="ts">
  import { Badge } from "$lib/components/ui/badge";
  import { Button } from "$lib/components/ui/button";
  import * as DropdownMenu from "$lib/components/ui/dropdown-menu";
  import {
    ArrowLeft,
    ChevronDown,
    Copy,
    Eye,
    FileDiff,
    GitBranch,
    GitMerge,
    Globe2,
    Loader2,
    Maximize2,
    MoreHorizontal,
    Save,
    Send,
    Trash2,
    XCircle,
  } from "@lucide/svelte";

  type WorkspaceSurface = "entry" | "proposal_review" | "localization";
  type EntryStatusOption = {
    value: string;
    label: string;
  };
  type LocaleOption = {
    code: string;
    label: string;
    direction?: "ltr" | "rtl";
  };

  let {
    collectionLabel = "",
    collectionName = "",
    liveState = "",
    status = "draft",
    loading = false,
    isNew = false,
    entryTitle = "",
    currentLocaleLabel = "",
    localizationActive = false,
    availableLocales = [],
    currentLocale = "",
    defaultLocale = "",
    sourceLocale = "",
    getTranslationStatus,
    onselectlocale,
    hasDocumentFields = false,
    documentSessionMode = "edit",
    workspacePreset = "write",
    onback,
    ontogglefullscreen,
    onsetdocumentsessionmode,
    readySourceCount = 0,
    invalidSourceCount = 0,
    driftedSourceCount = 0,
    oncommitreadysource,
    onresetsource,
    canEditWorkspace = false,
    leaseBlockedByName = "",
    softWarningByName = "",
    hasUnsavedChanges = false,
    newEntryProposalMode = false,
    proposalOnlyView = false,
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
    showProposalAction = false,
    onstartproposal,
    canSubmitProposal = false,
    canMergeProposal = false,
    mergeProposalDisabled = false,
    canRebaseProposal = false,
    canResolveProposalConflicts = false,
    canRejectProposal = false,
    proposalActionBusy = false,
    onsubmitproposal,
    onmergeproposal,
    onrebaseproposal,
    onresolveproposalconflicts,
    onrejectproposal,
    showLocalizationCompare = false,
    localizationCompareLoading = false,
    oncomparelocalization,
    showLocalizationAdd = false,
    onaddlocalization,
    workspaceSurface = "entry",
    workspaceLabel = "",
    workspaceStatus = "",
    availableStatuses = [],
    publishReadyForLive = true,
    onchangestatus,
  }: {
    collectionLabel?: string;
    collectionName?: string;
    liveState?: string;
    status?: string;
    loading?: boolean;
    isNew?: boolean;
    entryTitle?: string;
    currentLocaleLabel?: string;
    localizationActive?: boolean;
    availableLocales?: LocaleOption[];
    currentLocale?: string;
    defaultLocale?: string;
    sourceLocale?: string;
    getTranslationStatus?: (locale: string) => "translated" | "draft" | "missing";
    onselectlocale?: (locale: string) => void;
    hasDocumentFields?: boolean;
    documentSessionMode?: "edit" | "view";
    workspacePreset?: string;
    onback?: () => void;
    ontogglefullscreen?: () => void;
    onsetdocumentsessionmode?: (mode: "edit" | "view") => void;
    readySourceCount?: number;
    invalidSourceCount?: number;
    driftedSourceCount?: number;
    oncommitreadysource?: () => void;
    onresetsource?: () => void;
    canEditWorkspace?: boolean;
    leaseBlockedByName?: string;
    softWarningByName?: string;
    hasUnsavedChanges?: boolean;
    newEntryProposalMode?: boolean;
    proposalOnlyView?: boolean;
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
    showProposalAction?: boolean;
    onstartproposal?: () => void;
    canSubmitProposal?: boolean;
    canMergeProposal?: boolean;
    mergeProposalDisabled?: boolean;
    canRebaseProposal?: boolean;
    canResolveProposalConflicts?: boolean;
    canRejectProposal?: boolean;
    proposalActionBusy?: boolean;
    onsubmitproposal?: () => void;
    onmergeproposal?: () => void;
    onrebaseproposal?: () => void;
    onresolveproposalconflicts?: () => void;
    onrejectproposal?: () => void;
    showLocalizationCompare?: boolean;
    localizationCompareLoading?: boolean;
    oncomparelocalization?: () => void;
    showLocalizationAdd?: boolean;
    onaddlocalization?: () => void;
    workspaceSurface?: WorkspaceSurface;
    workspaceLabel?: string;
    workspaceStatus?: string;
    availableStatuses?: EntryStatusOption[];
    publishReadyForLive?: boolean;
    onchangestatus?: (nextStatus: string) => void;
  } = $props();

  let displayTitle = $derived(
    loading
      ? "Loading..."
      : newEntryProposalMode
        ? `New ${collectionLabel || collectionName} proposal`
      : isNew
        ? `New ${collectionLabel || collectionName} entry`
        : entryTitle || "Untitled entry",
  );
  let showEntrySurfaceActions = $derived(workspaceSurface === "entry");
  let showProposalSurfaceActions = $derived(workspaceSurface === "proposal_review");
  let showLocalizationSurfaceActions = $derived(workspaceSurface === "localization");
  let showNewEntryProposalActions = $derived(newEntryProposalMode && showEntrySurfaceActions);
  let showHeaderLocaleControls = $derived(!proposalOnlyView && localizationActive && availableLocales.length > 0);

  let showSourceRecovery = $derived(readySourceCount > 0 || invalidSourceCount > 0 || driftedSourceCount > 0);
  let statusActions = $derived(
    availableStatuses.filter((item) => item.value !== status && item.value !== "scheduled"),
  );
  let primaryStatusAction = $derived(
    statusActions.find((item) => item.value === "published") ?? statusActions[0] ?? null,
  );
  let statusActionLabel = $derived(
    status === "published" ? "Published" : primaryStatusAction?.value === "published" ? "Publish" : "Status",
  );
  let showStatusActionMenu = $derived(showEntrySurfaceActions && !isNew && availableStatuses.length > 0);
  let saveSettled = $derived(!isNew && !hasUnsavedChanges && saveDisabled);
  let localeStatusLabel = $derived.by(() => {
    if (!localizationActive) return "";
    if (newEntryProposalMode || isNew) return "";
    if ((currentLocale || defaultLocale) === (sourceLocale || defaultLocale)) return "source";
    return getTranslationStatus?.(currentLocale) ?? "missing";
  });
  let localeMetaLabel = $derived.by(() => {
    if (!localizationActive) return "";
    const label = currentLocaleLabel || currentLocale || defaultLocale;
    if (newEntryProposalMode) return `Proposal locale: ${label}`;
    if (isNew) return `Entry locale: ${label}`;
    return localeStatusLabel ? `${label} (${localeStatusLabel})` : label;
  });
  let metaItems = $derived.by(() => {
    const items: string[] = [];
    if (liveState) items.push(liveState);
    if (workspaceLabel) items.push(workspaceStatus ? `${workspaceLabel}: ${workspaceStatus}` : workspaceLabel);
    if (localeMetaLabel) items.push(localeMetaLabel);
    if (leaseBlockedByName) items.push(`${leaseBlockedByName} editing`);
    else if (softWarningByName) items.push(`${softWarningByName} also editing`);
    return items;
  });

  let liveStatusMessage = $derived.by(() => {
    if (saving) return `${saveLabel} in progress.`;
    if (hasUnsavedChanges) return "There are unsaved changes.";
    if (leaseBlockedByName) return `${leaseBlockedByName} is editing this entry.`;
    if (softWarningByName) return `${softWarningByName} is also editing this entry.`;
    return `Editing ${displayTitle}.`;
  });
  function statusDisplay(value: string): string {
    return value.replace(/_/g, " ");
  }
</script>

<div class="border-b bg-background">
  <p class="sr-only" role="status" aria-live="polite" aria-atomic="true">{liveStatusMessage}</p>

  <div class="flex flex-col gap-2 px-1 py-2">
    <div class="flex items-center justify-between gap-3">
      <div class="flex min-w-0 items-center gap-2">
        <Button variant="ghost" size="icon-sm" aria-label="Back to entries" onclick={() => onback?.()}>
          <ArrowLeft class="size-4" />
        </Button>

        <div class="min-w-0 pl-1">
          <div class="flex min-w-0 items-center gap-1.5 text-sm">
            <span class="truncate">{collectionLabel || collectionName || "Content"}</span>
            {#if !isNew}
              <span class="text-muted-foreground">/</span>
              <span class={`truncate font-medium text-foreground ${loading ? "text-muted-foreground" : ""}`}>{entryTitle || "Untitled entry"}</span>
            {:else}
              <span class="text-muted-foreground">/</span>
              <span class={`truncate font-medium text-foreground ${loading ? "text-muted-foreground" : ""}`}>{displayTitle}</span>
            {/if}
          </div>
        </div>
      </div>

      <div class="flex min-w-0 flex-wrap items-center justify-end gap-1.5">
        {#if showNewEntryProposalActions}
          <Badge variant="outline" class="hidden sm:inline-flex">Draft proposal</Badge>
          <Button onclick={() => onstartproposal?.()} disabled={saveDisabled || saving}>
            {#if saving}
              <Loader2 class="mr-2 size-4 animate-spin" />
              Creating...
            {:else}
              <Send class="mr-2 size-4" />
              Create proposal
            {/if}
          </Button>
        {:else}
        {#if !showEntrySurfaceActions}
          <Badge variant={showProposalSurfaceActions ? "secondary" : "outline"} class="hidden sm:inline-flex">
            {showProposalSurfaceActions ? "Proposal" : "Translation"}
          </Badge>
        {/if}
        {#if showEntrySurfaceActions && !showStatusActionMenu}
          <Badge variant={status === "published" ? "default" : "outline"} class="hidden sm:inline-flex">
            {statusDisplay(status)}
          </Badge>
        {/if}
        {#if showEntrySurfaceActions && hasDocumentFields}
          <Button
            variant={documentSessionMode === "view" ? "secondary" : "outline"}
            size="sm"
            onclick={() => onsetdocumentsessionmode?.("view")}
          >
            <Eye class="size-4" />
            Preview
          </Button>
        {/if}
        {#if showLocalizationSurfaceActions && showLocalizationCompare}
          <Button
            variant="outline"
            size="sm"
            onclick={() => oncomparelocalization?.()}
            disabled={localizationCompareLoading}
          >
            {#if localizationCompareLoading}
              <Loader2 class="size-4 animate-spin" />
            {:else}
              <FileDiff class="size-4" />
            {/if}
            Compare source
          </Button>
        {/if}
        {#if showLocalizationSurfaceActions && showLocalizationAdd}
          <Button size="sm" onclick={() => onaddlocalization?.()}>
            Add translation
          </Button>
        {/if}
        {#if showSaveAction && (showEntrySurfaceActions || showLocalizationSurfaceActions || canEditWorkspace)}
          {#if saveSettled}
            <span class="inline-flex h-9 items-center gap-1.5 rounded-md bg-muted/35 px-2.5 text-sm font-medium text-muted-foreground">
              <Save class="size-4" />
              {saveLabel}
            </span>
          {:else}
            <Button
              onclick={() => onsave?.()}
              disabled={saveDisabled}
              variant={hasUnsavedChanges ? "default" : "outline"}
            >
              {#if saving}
                <Loader2 class="mr-2 size-4 animate-spin" />
                Saving...
              {:else}
                <Save class="mr-2 size-4" />
                {saveLabel}
              {/if}
            </Button>
          {/if}
        {/if}
        {#if showEntrySurfaceActions && showProposalAction}
          <Button variant="outline" onclick={() => onstartproposal?.()}>
            Start proposal
          </Button>
        {/if}
        {#if showProposalSurfaceActions && canSubmitProposal}
          <Button size="sm" onclick={() => onsubmitproposal?.()} disabled={proposalActionBusy}>
            <Send class="size-4" />
            Submit
          </Button>
        {/if}
        {#if showProposalSurfaceActions && canMergeProposal}
          <Button size="sm" onclick={() => onmergeproposal?.()} disabled={proposalActionBusy || mergeProposalDisabled}>
            <GitMerge class="size-4" />
            {proposalOnlyView ? "Create entry" : "Merge"}
          </Button>
        {/if}
        {#if showProposalSurfaceActions && canRebaseProposal}
          <Button size="sm" onclick={() => onrebaseproposal?.()} disabled={proposalActionBusy}>
            <GitBranch class="size-4" />
            Rebase
          </Button>
        {/if}
        {#if showProposalSurfaceActions && canResolveProposalConflicts}
          <Button size="sm" onclick={() => onresolveproposalconflicts?.()} disabled={proposalActionBusy}>
            <FileDiff class="size-4" />
            Resolve
          </Button>
        {/if}
        {#if showProposalSurfaceActions && canRejectProposal}
          <Button variant="outline" size="sm" onclick={() => onrejectproposal?.()} disabled={proposalActionBusy}>
            <XCircle class="size-4" />
            Reject
          </Button>
        {/if}
        {#if showStatusActionMenu}
          <DropdownMenu.Root>
            <DropdownMenu.Trigger>
              <Button
                variant={primaryStatusAction?.value === "published" ? "default" : "outline"}
                disabled={!canEditWorkspace || !primaryStatusAction || (primaryStatusAction.value === "published" && !publishReadyForLive)}
              >
                {statusActionLabel}
                <ChevronDown class="size-4" />
              </Button>
            </DropdownMenu.Trigger>
            <DropdownMenu.Content align="end" class="w-52">
              <DropdownMenu.Label>Change status</DropdownMenu.Label>
              {#each statusActions as statusOption}
                <DropdownMenu.Item
                  disabled={!canEditWorkspace || ((statusOption.value === "published" || statusOption.value === "scheduled") && !publishReadyForLive)}
                  onSelect={() => onchangestatus?.(statusOption.value)}
                >
                  <span>{statusOption.label}</span>
                </DropdownMenu.Item>
              {/each}
            </DropdownMenu.Content>
          </DropdownMenu.Root>
        {/if}
        {/if}
      </div>
    </div>

    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="flex min-w-0 flex-wrap items-center gap-2 text-xs text-muted-foreground">
        {#each metaItems as item, index}
          {#if index > 0}<span>·</span>{/if}
          <span class="truncate">{item}</span>
        {/each}
      </div>

      <div class="flex shrink-0 items-center gap-2">
        {#if hasDocumentFields && canEditWorkspace && !showProposalSurfaceActions && !showNewEntryProposalActions}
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
        {#if showHeaderLocaleControls}
          <DropdownMenu.Root>
            <DropdownMenu.Trigger>
              <Button variant="outline" size="sm" class="h-8 gap-1.5">
                <Globe2 class="size-4" />
                <span class="max-w-24 truncate">{currentLocale || defaultLocale}</span>
              </Button>
            </DropdownMenu.Trigger>
            <DropdownMenu.Content align="end" class="w-56">
              <DropdownMenu.Label>Locale</DropdownMenu.Label>
              {#each availableLocales as locale}
                {@const translationStatus = (newEntryProposalMode || isNew)
                  ? (locale.code === (currentLocale || defaultLocale) ? "selected" : "")
                  : (locale.code === (sourceLocale || defaultLocale) ? "source" : (getTranslationStatus?.(locale.code) ?? "missing"))}
                <DropdownMenu.Item onSelect={() => onselectlocale?.(locale.code)}>
                  <span class="min-w-0 flex-1 truncate">{locale.label}</span>
                  <span class="ml-2 font-mono text-[10px] text-muted-foreground">{locale.code}</span>
                  {#if translationStatus}
                    <Badge variant={locale.code === currentLocale ? "secondary" : "outline"} class="ml-1 text-[10px]">
                      {translationStatus}
                    </Badge>
                  {/if}
                </DropdownMenu.Item>
              {/each}
            </DropdownMenu.Content>
          </DropdownMenu.Root>
        {/if}
        <Button
          variant={workspacePreset === "fullscreen" ? "secondary" : "ghost"}
          size="icon-sm"
          aria-label="Focus canvas"
          title="Focus canvas"
          onclick={() => ontogglefullscreen?.()}
        >
          <Maximize2 class="size-4" />
        </Button>

        {#if !showNewEntryProposalActions}
        {#if !proposalOnlyView}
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
        {/if}
        {/if}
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
