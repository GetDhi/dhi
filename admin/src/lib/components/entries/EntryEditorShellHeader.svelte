<script lang="ts">
  import { Badge } from "$lib/components/ui/badge";
  import { Button } from "$lib/components/ui/button";
  import * as DropdownMenu from "$lib/components/ui/dropdown-menu";
  import {
    ArrowLeft,
    ChevronDown,
    Copy,
    Eye,
    Globe2,
    Loader2,
    Maximize2,
    MoreHorizontal,
    PanelLeft,
    PanelRight,
    Save,
    Trash2,
  } from "@lucide/svelte";

  type RightPanelId = "details" | "comments" | "proposals" | "versions" | "localization" | "activity";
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
    getTranslationStatus,
    onselectlocale,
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
    showProposalAction = false,
    onstartproposal,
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
    getTranslationStatus?: (locale: string) => "translated" | "draft" | "missing";
    onselectlocale?: (locale: string) => void;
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
    showProposalAction?: boolean;
    onstartproposal?: () => void;
    workspaceLabel?: string;
    workspaceStatus?: string;
    availableStatuses?: EntryStatusOption[];
    publishReadyForLive?: boolean;
    onchangestatus?: (nextStatus: string) => void;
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
    if (!isNew && entryTitle) {
      parts.push(entryTitle);
    }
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
  let statusActions = $derived(
    availableStatuses.filter((item) => item.value !== status && item.value !== "scheduled"),
  );
  let primaryStatusAction = $derived(
    statusActions.find((item) => item.value === "published") ?? statusActions[0] ?? null,
  );
  let statusActionLabel = $derived(
    status === "published" ? "Published" : primaryStatusAction?.value === "published" ? "Publish" : "Status",
  );
  let localeStatusLabel = $derived.by(() => {
    if (!localizationActive) return "";
    if ((currentLocale || defaultLocale) === defaultLocale) return "source";
    return getTranslationStatus?.(currentLocale) ?? "missing";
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

  <div class="flex flex-col gap-2.5 px-1 py-2.5">
    <div class="flex items-center justify-between gap-3">
      <div class="flex min-w-0 items-center gap-2">
        <Button variant="ghost" size="icon-sm" aria-label="Back to entries" onclick={() => onback?.()}>
          <ArrowLeft class="size-4" />
        </Button>

        <div class="min-w-0 pl-1">
          <div class="flex min-w-0 items-center gap-1.5 text-xs text-muted-foreground">
            <span class="truncate">{collectionLabel || collectionName || "Content"}</span>
            {#if !isNew}
              <span>/</span>
              <span class="truncate text-foreground">{entryTitle || "Untitled entry"}</span>
            {/if}
          </div>
          <div class="mt-0.5 flex min-w-0 items-center gap-2.5">
            <h1 class={`truncate text-lg font-semibold tracking-tight ${loading ? "text-muted-foreground" : ""}`}>
              {displayTitle}
            </h1>
            <Badge variant={hasUnsavedChanges || saving ? "outline" : "secondary"} class="shrink-0">
              {saveStateLabel}
            </Badge>
          </div>
        </div>
      </div>

      <div class="flex shrink-0 items-center gap-1.5">
        <Badge variant={status === "published" ? "default" : "outline"} class="hidden sm:inline-flex">
          {statusDisplay(status)}
        </Badge>
        {#if hasDocumentFields}
          <Button
            variant={documentSessionMode === "view" ? "secondary" : "outline"}
            size="sm"
            onclick={() => onsetdocumentsessionmode?.("view")}
          >
            <Eye class="size-4" />
            Preview
          </Button>
        {/if}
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
        {#if showProposalAction}
          <Button variant="outline" onclick={() => onstartproposal?.()}>
            Start proposal
          </Button>
        {/if}
        {#if !isNew && availableStatuses.length > 0}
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
      </div>
    </div>

    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="flex min-w-0 flex-wrap items-center gap-2 text-xs text-muted-foreground">
        <span class="truncate">{secondaryLine}</span>
        {#if liveState}
          <span>·</span>
          <span>{liveState}</span>
        {/if}
        {#if workspaceLabel}
          <span>·</span>
          <span>{workspaceLabel}</span>
        {/if}
        {#if localizationActive}
          <span>·</span>
          <span>{currentLocaleLabel || currentLocale}</span>
          {#if localeStatusLabel}
            <span>({localeStatusLabel})</span>
          {/if}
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
        {#if localizationActive && availableLocales.length > 0}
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
                {@const translationStatus = locale.code === defaultLocale ? "source" : (getTranslationStatus?.(locale.code) ?? "missing")}
                <DropdownMenu.Item onSelect={() => onselectlocale?.(locale.code)}>
                  <span class="min-w-0 flex-1 truncate">{locale.label}</span>
                  <span class="ml-2 font-mono text-[10px] text-muted-foreground">{locale.code}</span>
                  <Badge variant={locale.code === currentLocale ? "secondary" : "outline"} class="ml-1 text-[10px]">
                    {translationStatus}
                  </Badge>
                </DropdownMenu.Item>
              {/each}
            </DropdownMenu.Content>
          </DropdownMenu.Root>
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
          <PanelRight class="size-4" />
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
