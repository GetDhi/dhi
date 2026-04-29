<script lang="ts">
  import {
    Activity,
    GitMerge,
    History,
    Loader2,
    MessageSquare,
    Settings2,
  } from "@lucide/svelte";
  import { Badge } from "$lib/components/ui/badge";
  import { Button } from "$lib/components/ui/button";
  import * as Select from "$lib/components/ui/select";
  import * as Sheet from "$lib/components/ui/sheet";
  import * as Tooltip from "$lib/components/ui/tooltip";
  import EntryEditorAlerts from "$lib/components/entries/EntryEditorAlerts.svelte";
  import EntryEditorCanvas from "$lib/components/entries/EntryEditorCanvas.svelte";
  import EntryEditorGovernanceRail from "$lib/components/entries/EntryEditorGovernanceRail.svelte";
  import EntryEditorLeftRail from "$lib/components/entries/EntryEditorLeftRail.svelte";
  import EntryEditorProposalRail from "$lib/components/entries/EntryEditorProposalRail.svelte";
  import EntryEditorShellHeader from "$lib/components/entries/EntryEditorShellHeader.svelte";
  import VersionHistory from "$lib/components/entries/VersionHistory.svelte";
  import { buildEntryEditorLayoutModel } from "$lib/components/entries/entry-editor-layout-utils";

  type RightPanelId = "details" | "comments" | "proposals" | "versions" | "activity";
  type ProposalLike = {
    id?: string;
    title?: string;
    status?: string;
    created_at?: string;
    submitted_at?: string;
    decided_at?: string;
    updated_at?: string;
    created_by_name?: string;
    submitted_by?: string;
    decided_by?: string;
  };
  type ProposalEventLike = {
    id?: string;
    proposal_id?: string;
    actor_name?: string;
    from_status?: string;
    to_status?: string;
    note?: string;
    created_at?: string;
  };
  type ActivityItem = {
    id: string;
    label: string;
    meta: string;
    time?: string;
  };

  const RIGHT_PANELS: Array<{
    id: RightPanelId;
    label: string;
    description: string;
    ariaLabel: string;
  }> = [
    {
      id: "details",
      label: "Workflow",
      description: "Publishing, schedule, metadata, and localization readiness.",
      ariaLabel: "Entry details",
    },
    {
      id: "comments",
      label: "Comments",
      description: "Public comment policy for this entry.",
      ariaLabel: "Comment settings",
    },
    {
      id: "proposals",
      label: "Proposals",
      description: "Draft proposals, review, and merge decisions.",
      ariaLabel: "Entry proposals",
    },
    {
      id: "versions",
      label: "History",
      description: "Timeline, compare, and restore.",
      ariaLabel: "Version history",
    },
    {
      id: "activity",
      label: "Activity",
      description: "Presence and recent entry state.",
      ariaLabel: "Entry activity",
    },
  ];

  const COMMENT_MODE_OPTIONS = [
    { value: "inherit", label: "Use site default" },
    { value: "open", label: "Open" },
    { value: "closed", label: "Closed" },
    { value: "disabled", label: "Disabled" },
  ];

  let props = $props();
  let immersiveMode = $derived(props.workspacePreset === "fullscreen");
  let canvasWidthClass = $derived(props.canvasWidthClass ?? "mx-auto w-full max-w-4xl");
  let activeRightPanel = $derived.by((): RightPanelId => {
    const panel = props.activeRightPanel as RightPanelId | undefined;
    return RIGHT_PANELS.some((item) => item.id === panel) ? panel! : "details";
  });
  let rightPanel = $derived(RIGHT_PANELS.find((item) => item.id === activeRightPanel) ?? RIGHT_PANELS[0]);

  let desktopGridStyle = $derived.by(() => {
    if (props.compactMode) {
      return "";
    }

    const columns: string[] = [];
    if (!immersiveMode && props.leftRailOpen) {
      columns.push(props.leftRailCollapsed ? "3.5rem" : "18rem");
    }
    columns.push("minmax(0,1fr)");
    if (!immersiveMode) {
      columns.push("3rem");
      if (props.rightRailOpen) {
        columns.push(activeRightPanel === "proposals" || activeRightPanel === "versions" ? "26rem" : "22rem");
      }
    }
    return `grid-template-columns: ${columns.join(" ")};`;
  });

  let rightPanelTitle = $derived(rightPanel.label);
  let rightPanelDescription = $derived(rightPanel.description);
  let layoutModel = $derived(buildEntryEditorLayoutModel({
    fields: props.visibleFields ?? [],
    layout: props.editorLayout ?? null,
  }));
  let leftRailAutoOpenKey = $state("");
  let leftRailUseful = $derived(
    (props.editorOutline?.length ?? 0) > 0 ||
      layoutModel.mainSections.length > 1 ||
      Boolean(props.localizationActive),
  );
  let leftRailAutoKey = $derived(
    [
      props.collectionName ?? "",
      layoutModel.mainSections.map((section) => section.id).join(","),
      props.localizationActive ? "localized" : "base",
      props.editorOutline?.length ?? 0,
    ].join(":"),
  );
  let navigationItems = $derived.by(() => {
    const showSectionRows = layoutModel.mainSections.length > 1;
    return layoutModel.mainSections.flatMap((section) => {
      const items: Array<{
        id: string;
        label: string;
        kind: "section" | "field";
        fieldName?: string;
      }> = [];
      if (showSectionRows) {
        items.push({
          id: `editor-section-${section.id}`,
          label: section.label || "Content",
          kind: "section",
        });
      }
      for (const item of section.fields) {
        items.push({
          id: `field-section-${item.field.name}`,
          label: item.field.label || item.field.name,
          kind: "field",
          fieldName: item.field.name,
        });
      }
      return items;
    });
  });
  let railFieldProps = $derived({
    formData: props.formData,
    extensionNodeTypes: props.extensionNodeTypes,
    localizationActive: props.localizationActive,
    collectionLocalized: props.collectionLocalized,
    currentLocale: props.currentLocale,
    getLocaleLabel: props.getLocaleLabel,
    compareFocusedField: props.compareFocusedField,
    highlightedField: props.highlightedField,
    canUseSourceMode: props.canUseSourceMode,
    documentEditingMode: props.documentEditingMode,
    onsetdocumenteditingmode: props.onsetdocumenteditingmode,
    documentSessionMode: props.documentSessionMode,
    sourceErrors: props.sourceErrors,
    fieldReadOnly: props.fieldReadOnly,
    fieldScopeVariant: props.fieldScopeVariant,
    fieldScopeLabel: props.fieldScopeLabel,
    fieldAccessLabel: props.fieldAccessLabel,
    fieldAccessVariant: props.fieldAccessVariant,
    fieldInputDirection: props.fieldInputDirection,
    setField: props.setField,
    isDocumentField: props.isDocumentField,
    sourceDraftReadyToCommit: props.sourceDraftReadyToCommit,
    sourceDraftNeedsRecovery: props.sourceDraftNeedsRecovery,
    sourceDraftDirty: props.sourceDraftDirty,
    commitSourceDraft: props.commitSourceDraft,
    resetSourceDraftToLive: props.resetSourceDraftToLive,
    sourceDraftValue: props.sourceDraftValue,
    updateSourceDraft: props.updateSourceDraft,
    touchDocumentPresenceField: props.touchDocumentPresenceField,
    setDocumentField: props.setDocumentField,
    syncSourceDraft: props.syncSourceDraft,
    editorAllowedNodes: props.editorAllowedNodes,
    documentFieldHtml: props.documentFieldHtml,
    fieldJsonValue: props.fieldJsonValue,
    relationValues: props.relationValues,
    relationAllowsMultiple: props.relationAllowsMultiple,
    openRelationPicker: props.openRelationPicker,
    openAssetPicker: props.openAssetPicker,
    customFieldInputKind: props.customFieldInputKind,
    customFieldPlaceholder: props.customFieldPlaceholder,
    customFieldNumberLimit: props.customFieldNumberLimit,
    customFieldConfigFields: props.customFieldConfigFields,
  });

  $effect(() => {
    if (props.loading || props.compactMode || immersiveMode || !leftRailUseful) {
      return;
    }
    if (leftRailAutoOpenKey === leftRailAutoKey) return;
    leftRailAutoOpenKey = leftRailAutoKey;
    if (!props.leftRailOpen) {
      props.onshowleftrail?.();
    }
  });

  let currentCommentModeLabel = $derived(
    COMMENT_MODE_OPTIONS.find((option) => option.value === (props.commentMode ?? "inherit"))?.label ?? "Use site default",
  );
  let proposalItems = $derived.by((): ProposalLike[] => {
    const proposals = props.proposalRailProps?.proposals;
    return Array.isArray(proposals) ? proposals as ProposalLike[] : [];
  });
  let proposalEventItems = $derived.by((): ProposalEventLike[] => {
    const events = props.proposalRailProps?.proposalEvents;
    return Array.isArray(events) ? events as ProposalEventLike[] : [];
  });
  let submittedProposalCount = $derived(proposalItems.filter((item) => item.status === "submitted").length);
  let activeProposalCount = $derived(
    proposalItems.filter((item) => item.status !== "merged" && item.status !== "rejected").length,
  );
  let collaboratorCount = $derived(props.entryCollaborators?.length ?? 0);
  let activityItems = $derived.by((): ActivityItem[] => {
    const items: ActivityItem[] = [];
    if (props.saving) {
      items.push({
        id: "saving",
        label: "Saving",
        meta: "Current changes are being saved.",
      });
    } else if (props.hasUnsavedChanges) {
      items.push({
        id: "unsaved",
        label: "Unsaved changes",
        meta: "This draft has local edits.",
      });
    }
    if (props.entry?.updated_at) {
      items.push({
        id: "updated",
        label: "Saved",
        meta: props.entry?.updated_by ? `Updated by ${props.entry.updated_by}` : "Latest saved entry version.",
        time: props.entry.updated_at,
      });
    }
    if (props.entry?.published_at) {
      items.push({
        id: "published",
        label: "Published",
        meta: "Current live snapshot is available.",
        time: props.entry.published_at,
      });
    }
    if (props.entry?.scheduled_at) {
      items.push({
        id: "scheduled",
        label: "Scheduled",
        meta: "Publication is scheduled.",
        time: props.entry.scheduled_at,
      });
    }
    for (const event of proposalEventItems) {
      items.push({
        id: event.id || `proposal-event-${items.length}`,
        label: proposalEventLabel(event),
        meta: event.actor_name ? `By ${event.actor_name}` : "Proposal workflow update.",
        time: event.created_at,
      });
    }
    for (const proposal of proposalItems) {
      if (proposal.submitted_at) {
        items.push({
          id: `proposal-submitted-${proposal.id}`,
          label: "Proposal submitted",
          meta: proposal.title || "Untitled proposal",
          time: proposal.submitted_at,
        });
      }
      if (proposal.decided_at) {
        items.push({
          id: `proposal-decided-${proposal.id}`,
          label: proposal.status === "merged" ? "Proposal merged" : "Proposal rejected",
          meta: proposal.title || "Untitled proposal",
          time: proposal.decided_at,
        });
      }
    }
    return items
      .sort((a, b) => dateSortValue(b.time) - dateSortValue(a.time))
      .slice(0, 10);
  });

  function selectRightPanel(panel: RightPanelId) {
    props.onselectrightpanel?.(panel);
  }

  function formatDateTime(value: string | null | undefined): string {
    if (!value) return "Not set";
    return new Date(value).toLocaleString(undefined, {
      month: "short",
      day: "numeric",
      hour: "2-digit",
      minute: "2-digit",
    });
  }

  function collaboratorName(user: Record<string, unknown>): string {
    return String(user.name || user.email || user.id || "Collaborator");
  }

  function collaboratorInitials(user: Record<string, unknown>): string {
    const name = collaboratorName(user);
    const parts = name.split(/\s+/).filter(Boolean);
    const source = parts.length > 1 ? `${parts[0][0]}${parts[1][0]}` : name.slice(0, 2);
    return source.toUpperCase();
  }

  function dateSortValue(value: string | null | undefined): number {
    if (!value) return 0;
    const parsed = new Date(value).getTime();
    return Number.isFinite(parsed) ? parsed : 0;
  }

  function proposalEventLabel(event: ProposalEventLike): string {
    if (event.to_status === "submitted") return "Proposal submitted";
    if (event.to_status === "merged") return "Proposal merged";
    if (event.to_status === "rejected") return "Proposal rejected";
    if (event.to_status === "not_submitted" && event.from_status) return "Proposal reopened";
    return "Proposal updated";
  }

  function dockBadge(panel: RightPanelId): string {
    if (panel === "details") {
      if (!props.publishReadyForLive && props.publishGateMessage) return "!";
      if (props.entry?.scheduled_at || props.scheduledAt) return "S";
      return "";
    }
    if (panel === "comments") {
      const mode = props.commentMode ?? "inherit";
      if (mode === "inherit") return "";
      if (mode === "disabled") return "Off";
      return mode === "open" ? "On" : "Closed";
    }
    if (panel === "proposals") {
      if (!props.proposalEnabled) return "";
      return String(submittedProposalCount || activeProposalCount || "");
    }
    if (panel === "versions") {
      const version = props.entry?.current_version ?? 0;
      return version > 0 ? `v${version}` : "";
    }
    if (panel === "activity") {
      return collaboratorCount > 0 ? String(collaboratorCount) : "";
    }
    return "";
  }

  function dockTooltip(panel: typeof RIGHT_PANELS[number]): string {
    const badge = dockBadge(panel.id);
    if (!badge) return panel.label;
    if (panel.id === "details" && badge === "!") return "Details needs attention";
    if (panel.id === "proposals") return `${panel.label}: ${badge} active`;
    if (panel.id === "activity") return `${panel.label}: ${badge} active`;
    return `${panel.label}: ${badge}`;
  }
</script>

{#snippet LeftRailContent(compact = false)}
  <aside
    id="entry-editor-left-rail"
    aria-label="Entry navigation rail"
    class={compact ? "" : "sticky overflow-y-auto"}
    style={compact ? undefined : "top: calc(var(--admin-sticky-offset, 0.75rem) + 5.25rem); max-height: calc(100vh - var(--admin-sticky-offset, 0.75rem) - 6.25rem);"}
  >
    <EntryEditorLeftRail
      editorSummary={props.editorSummary}
      currentLocaleLabel={props.currentLocaleLabel}
      collectionLocalized={props.collectionLocalized}
      localizationActive={props.localizationActive}
      editorOutline={props.editorOutline}
      navigationItems={navigationItems}
      availableLocales={props.availableLocales}
      translations={props.translations}
      currentLocale={props.currentLocale}
      collapsed={compact ? false : props.leftRailCollapsed}
      sheetMode={compact}
      onrequestexpand={props.onshowleftrail}
      onselectlocale={props.onselectleftlocale}
    />
  </aside>
{/snippet}

{#snippet RightDock(compact = false)}
  <aside aria-label="Editor utility dock" class={compact ? "bg-background" : "border-l bg-background"}>
    <div class={compact ? "flex items-center gap-1 overflow-x-auto px-3 py-2" : "flex flex-col items-center gap-1 px-1 py-2"}>
      {#each RIGHT_PANELS as item}
        <Tooltip.Root>
          <Tooltip.Trigger>
            {#snippet child({ props: triggerProps })}
              <Button
                {...triggerProps}
                variant={props.rightRailOpen && activeRightPanel === item.id ? "secondary" : "ghost"}
                size="icon-sm"
                class={`relative ${compact ? "shrink-0" : "w-full"}`}
                aria-label={item.ariaLabel}
                title={dockTooltip(item)}
                onclick={() => selectRightPanel(item.id)}
              >
                {#if item.id === "details"}
                  <Settings2 class="size-4" />
                {:else if item.id === "comments"}
                  <MessageSquare class="size-4" />
                {:else if item.id === "proposals"}
                  <GitMerge class="size-4" />
                {:else if item.id === "versions"}
                  <History class="size-4" />
                {:else}
                  <Activity class="size-4" />
                {/if}
                {#if dockBadge(item.id)}
                  <span class="absolute -right-0.5 -top-0.5 min-w-3.5 rounded-sm border bg-background px-0.5 text-[9px] font-medium leading-3 text-foreground">
                    {dockBadge(item.id)}
                  </span>
                {/if}
              </Button>
            {/snippet}
          </Tooltip.Trigger>
          <Tooltip.Content side={compact ? "bottom" : "left"}>{dockTooltip(item)}</Tooltip.Content>
        </Tooltip.Root>
      {/each}
    </div>
  </aside>
{/snippet}

{#snippet CommentsPanel()}
  <div class="space-y-5">
    <section class="space-y-3 border-b pb-5">
      <h3 class="text-sm font-semibold text-foreground">Public comments</h3>
      <div class="grid grid-cols-[7rem_minmax(0,1fr)] gap-2 border-b pb-3 text-xs">
        <span class="text-muted-foreground">Current policy</span>
        <span class="font-medium text-foreground">{currentCommentModeLabel}</span>
        <span class="text-muted-foreground">Applies to</span>
        <span class="text-foreground">Public entry comments</span>
      </div>
      <Select.Root
        type="single"
        value={props.commentMode ?? "inherit"}
        onValueChange={(value) => {
          if (value) props.onsetcommentmode?.(value);
        }}
      >
        <Select.Trigger class="w-full" disabled={!props.canEditCurrentEntry || props.proposalWorkspaceActive}>
          {currentCommentModeLabel}
        </Select.Trigger>
        <Select.Content>
          {#each COMMENT_MODE_OPTIONS as option}
            <Select.Item value={option.value}>{option.label}</Select.Item>
          {/each}
        </Select.Content>
      </Select.Root>
      {#if props.proposalWorkspaceActive}
        <p class="text-xs leading-5 text-muted-foreground">
          Comment policy belongs to the main entry workspace.
        </p>
      {:else if !props.canEditCurrentEntry}
        <p class="text-xs leading-5 text-muted-foreground">
          Your role can view this setting but cannot change it.
        </p>
      {/if}
    </section>

    <section class="space-y-3">
      <h3 class="text-sm font-semibold text-foreground">Editorial discussion</h3>
      <div class="rounded-md border border-dashed bg-muted/20 px-3 py-4 text-sm leading-6 text-muted-foreground">
        Anchored editorial threads are separate from public comments. This editor does not have an editorial thread surface yet.
      </div>
    </section>
  </div>
{/snippet}

{#snippet ProposalsPanel()}
  {#if props.proposalEnabled}
    <EntryEditorProposalRail proposalMode={props.proposalMode} {...(props.proposalRailProps ?? {})} />
  {:else}
    <div class="rounded-md border border-dashed bg-muted/20 px-3 py-4 text-sm leading-6 text-muted-foreground">
      Proposals are not enabled for this collection.
    </div>
  {/if}
{/snippet}

{#snippet VersionsPanel()}
  {#if props.isNew || !(props.entry?.id ?? props.entryId)}
    <div class="rounded-md border border-dashed bg-muted/20 px-3 py-4 text-sm leading-6 text-muted-foreground">
      Version history starts after the entry is created.
    </div>
  {:else}
    <VersionHistory
      collectionName={props.collectionName}
      entryId={props.entry?.id ?? props.entryId}
      currentVersion={props.entry?.current_version ?? 0}
      currentSnapshot={props.currentSnapshot}
      versioningMode={props.versioningMode}
      fields={props.versionFields ?? props.visibleFields ?? []}
      customNodes={props.extensionNodeTypes ?? []}
      embedded
      defaultOpen
      onrestored={props.onrestored}
    />
  {/if}
{/snippet}

{#snippet ActivityPanel()}
  <div class="space-y-5">
    <section class="space-y-3 border-b pb-5">
      <h3 class="text-sm font-semibold text-foreground">Presence</h3>
      {#if (props.entryCollaborators?.length ?? 0) > 0}
        <div class="space-y-2">
          {#each props.entryCollaborators as user}
            <div class="flex items-center gap-3 rounded-md border bg-background px-3 py-2 text-sm">
              <div class="flex size-7 shrink-0 items-center justify-center rounded-full border bg-muted text-[10px] font-medium">
                {collaboratorInitials(user)}
              </div>
              <div class="min-w-0">
                <p class="truncate font-medium text-foreground">{collaboratorName(user)}</p>
                <p class="truncate text-xs text-muted-foreground">{user.email ?? "Editing this entry"}</p>
              </div>
            </div>
          {/each}
        </div>
      {:else}
        <div class="rounded-md border border-dashed bg-muted/20 px-3 py-4 text-sm leading-6 text-muted-foreground">
          No other collaborators are currently on this entry.
        </div>
      {/if}
    </section>

    <section class="space-y-3">
      <h3 class="text-sm font-semibold text-foreground">Recent activity</h3>
      {#if activityItems.length > 0}
        <div class="space-y-3">
          {#each activityItems as item}
            <div class="grid grid-cols-[0.5rem_minmax(0,1fr)] gap-3 text-sm">
              <div class="mt-1.5 size-1.5 rounded-full bg-muted-foreground/60"></div>
              <div class="min-w-0 border-b pb-3">
                <div class="flex items-center justify-between gap-3">
                  <p class="truncate font-medium text-foreground">{item.label}</p>
                  {#if item.time}
                    <span class="shrink-0 text-[11px] text-muted-foreground">{formatDateTime(item.time)}</span>
                  {/if}
                </div>
                <p class="mt-0.5 truncate text-xs text-muted-foreground">{item.meta}</p>
              </div>
            </div>
          {/each}
        </div>
      {:else}
        <div class="rounded-md border border-dashed bg-muted/20 px-3 py-4 text-sm leading-6 text-muted-foreground">
          No saved activity yet.
        </div>
      {/if}
    </section>

    <section class="space-y-3">
      <h3 class="text-sm font-semibold text-foreground">State summary</h3>
      <div class="space-y-2 text-xs">
        <div class="flex items-center justify-between gap-3 border-b pb-2">
          <span class="text-muted-foreground">Status</span>
          <Badge variant={props.status === "published" ? "default" : "secondary"}>{props.status}</Badge>
        </div>
        <div class="flex items-center justify-between gap-3 border-b pb-2">
          <span class="text-muted-foreground">Current version</span>
          <span class="font-medium text-foreground">v{props.entry?.current_version ?? 0}</span>
        </div>
        <div class="flex items-center justify-between gap-3 border-b pb-2">
          <span class="text-muted-foreground">Scheduled</span>
          <span class="text-right text-foreground">{formatDateTime(props.entry?.scheduled_at)}</span>
        </div>
        <div class="flex items-center justify-between gap-3">
          <span class="text-muted-foreground">Published</span>
          <span class="text-right text-foreground">{formatDateTime(props.entry?.published_at)}</span>
        </div>
      </div>
    </section>
  </div>
{/snippet}

{#snippet RightPanelBody()}
  {#if activeRightPanel === "details"}
    <EntryEditorGovernanceRail
      status={props.status}
      liveState={props.liveState}
      entry={props.entry}
      isNew={props.isNew}
      availableStatuses={props.availableStatuses}
      canEditCurrentEntry={props.canEditCurrentEntry}
      publishReadyForLive={props.publishReadyForLive}
      publishGateMessage={props.publishGateMessage}
      onchangestatus={props.onchangestatus}
      schedulerStatusLoading={props.schedulerStatusLoading}
      runtimeStatus={props.runtimeStatus}
      scheduledAt={props.scheduledAt}
      onupdatescheduledat={props.onupdatescheduledat}
      onhandleschedule={props.onhandleschedule}
      proposalEnabled={props.proposalEnabled}
      localizationRailProps={props.localizationRailProps}
      proposalWorkspaceActive={props.proposalWorkspaceActive}
      canReviewProposals={props.canReviewProposals}
      railSections={layoutModel.railSections}
      railFieldProps={railFieldProps}
    />
  {:else if activeRightPanel === "comments"}
    {@render CommentsPanel()}
  {:else if activeRightPanel === "proposals"}
    {@render ProposalsPanel()}
  {:else if activeRightPanel === "versions"}
    {@render VersionsPanel()}
  {:else if activeRightPanel === "activity"}
    {@render ActivityPanel()}
  {/if}
{/snippet}

<div class={`mx-auto flex w-full flex-col gap-4 px-3 pb-10 pt-0 sm:px-4 lg:px-6 ${props.shellContainerClass}`}>
  <section aria-label="Entry editor alerts">
    <EntryEditorAlerts
      leaseBlockedBy={props.leaseBlockedBy}
      softWarningBy={props.softWarningBy}
      staleConflict={props.staleConflict}
      canOverrideLocks={props.canOverrideLocks}
      onshowtakeoverconfirm={props.onshowtakeoverconfirm}
      onreload={props.onreload}
    />
  </section>

  <section aria-label="Entry editor header" class="admin-sticky-offset sticky z-30 bg-background/95 backdrop-blur">
    <EntryEditorShellHeader
      collectionLabel={props.collectionLabel}
      collectionName={props.collectionName}
      liveState={props.liveState}
      status={props.status}
      loading={props.loading}
      isNew={props.isNew}
      entryTitle={props.entryTitle}
      currentLocaleLabel={props.currentLocaleLabel}
      localizationActive={props.localizationActive}
      availableLocales={props.availableLocales}
      currentLocale={props.currentLocale}
      defaultLocale={props.defaultLocale}
      getTranslationStatus={props.getTranslationStatus}
      onselectlocale={props.onselectlocale}
      leftRailOpen={props.leftRailOpen}
      rightRailOpen={props.rightRailOpen}
      activeRightPanel={props.activeRightPanel}
      hasDocumentFields={props.hasDocumentFields}
      documentSessionMode={props.documentSessionMode}
      workspacePreset={props.workspacePreset}
      onback={props.onback}
      ontoggleleftrail={props.ontoggleleftrail}
      ontogglefullscreen={props.ontogglefullscreen}
      onsetdocumentsessionmode={props.onsetdocumentsessionmode}
      readySourceCount={props.readySourceCount}
      invalidSourceCount={props.invalidSourceCount}
      driftedSourceCount={props.driftedSourceCount}
      oncommitreadysource={props.oncommitreadysource}
      onresetsource={props.onresetsource}
      canEditWorkspace={props.canEditWorkspace}
      ontogglerightrail={props.ontogglerightrail}
      leaseBlockedByName={props.leaseBlockedByName}
      softWarningByName={props.softWarningByName}
      hasUnsavedChanges={props.hasUnsavedChanges}
      showEntryActions={props.showEntryActions}
      duplicating={props.duplicating}
      canCreateEntries={props.canCreateEntries}
      canDeleteCurrentEntry={props.canDeleteCurrentEntry}
      onduplicate={props.onduplicate}
      onshowdelete={props.onshowdelete}
      saving={props.saving}
      saveDisabled={props.saveDisabled}
      saveLabel={props.saveLabel}
      onsave={props.onsave}
      showSaveAction={props.showSaveAction}
      workspaceLabel={props.workspaceLabel}
      workspaceStatus={props.workspaceStatus}
      availableStatuses={props.availableStatuses}
      publishReadyForLive={props.publishReadyForLive}
      onchangestatus={props.onchangestatus}
    />
  </section>

  {#if props.loading}
    <div class="flex items-center justify-center py-16">
      <Loader2 class="size-6 animate-spin text-muted-foreground" />
    </div>
  {:else}
    <div class="grid items-start gap-6" style={desktopGridStyle}>
      {#if !props.compactMode && props.leftRailOpen && !immersiveMode}
        {@render LeftRailContent()}
      {/if}

      <section id="entry-editor-main" aria-label="Entry editor canvas" class={`min-w-0 ${canvasWidthClass}`}>
        <EntryEditorCanvas
          visibleFields={props.visibleFields}
          totalSchemaFieldCount={props.totalSchemaFieldCount}
          editorLayout={props.editorLayout}
          formData={props.formData}
          extensionNodeTypes={props.extensionNodeTypes}
          localizationActive={props.localizationActive}
          collectionLocalized={props.collectionLocalized}
          currentLocale={props.currentLocale}
          getLocaleLabel={props.getLocaleLabel}
          compareFocusedField={props.compareFocusedField}
          highlightedField={props.highlightedField}
          canUseSourceMode={props.canUseSourceMode}
          documentEditingMode={props.documentEditingMode}
          onsetdocumenteditingmode={props.onsetdocumenteditingmode}
          documentSessionMode={props.documentSessionMode}
          sourceErrors={props.sourceErrors}
          fieldReadOnly={props.fieldReadOnly}
          fieldScopeVariant={props.fieldScopeVariant}
          fieldScopeLabel={props.fieldScopeLabel}
          fieldAccessLabel={props.fieldAccessLabel}
          fieldAccessVariant={props.fieldAccessVariant}
          fieldInputDirection={props.fieldInputDirection}
          setField={props.setField}
          isDocumentField={props.isDocumentField}
          sourceDraftReadyToCommit={props.sourceDraftReadyToCommit}
          sourceDraftNeedsRecovery={props.sourceDraftNeedsRecovery}
          sourceDraftDirty={props.sourceDraftDirty}
          commitSourceDraft={props.commitSourceDraft}
          resetSourceDraftToLive={props.resetSourceDraftToLive}
          sourceDraftValue={props.sourceDraftValue}
          updateSourceDraft={props.updateSourceDraft}
          touchDocumentPresenceField={props.touchDocumentPresenceField}
          setDocumentField={props.setDocumentField}
          syncSourceDraft={props.syncSourceDraft}
          editorAllowedNodes={props.editorAllowedNodes}
          documentFieldHtml={props.documentFieldHtml}
          fieldJsonValue={props.fieldJsonValue}
          relationValues={props.relationValues}
          relationAllowsMultiple={props.relationAllowsMultiple}
          openRelationPicker={props.openRelationPicker}
          openAssetPicker={props.openAssetPicker}
          customFieldInputKind={props.customFieldInputKind}
          customFieldPlaceholder={props.customFieldPlaceholder}
          customFieldNumberLimit={props.customFieldNumberLimit}
          customFieldConfigFields={props.customFieldConfigFields}
          onOpenSchemaBuilder={props.onOpenSchemaBuilder}
        />
      </section>

      {#if !props.compactMode && !immersiveMode}
        {@render RightDock()}
        {#if props.rightRailOpen}
          <aside
            id="entry-editor-right-rail"
            aria-label={rightPanelTitle}
            class="sticky overflow-y-auto"
            style="top: calc(var(--admin-sticky-offset, 0.75rem) + 5.25rem); max-height: calc(100vh - var(--admin-sticky-offset, 0.75rem) - 6.25rem);"
          >
            <div class="min-h-full border-l bg-background pl-4">
              <div class="mb-4 border-b pb-3">
                <h2 class="text-sm font-semibold text-foreground">{rightPanelTitle}</h2>
                <p class="mt-1 text-xs leading-5 text-muted-foreground">{rightPanelDescription}</p>
              </div>
              {@render RightPanelBody()}
            </div>
          </aside>
        {/if}
      {/if}
    </div>

    {#if props.compactMode && props.leftRailOpen}
      <Sheet.Root open={props.leftRailOpen} onOpenChange={(open) => props.onsetleftrailopen?.(open)}>
        <Sheet.Content side="left" class="w-full overflow-y-auto p-0 sm:max-w-md">
          <Sheet.Header class="border-b px-5 py-4 text-left">
            <Sheet.Title>Navigation</Sheet.Title>
            <Sheet.Description>Outline, locales, and entry context.</Sheet.Description>
          </Sheet.Header>
          <div class="min-h-0">
            {@render LeftRailContent(true)}
          </div>
        </Sheet.Content>
      </Sheet.Root>
    {/if}

    {#if props.compactMode && props.rightRailOpen}
      <Sheet.Root open={props.rightRailOpen} onOpenChange={(open) => props.onsetrightrailopen?.(open)}>
        <Sheet.Content side="right" class="w-full overflow-y-auto p-0 sm:max-w-lg">
          <Sheet.Header class="border-b px-5 py-4 text-left">
            <Sheet.Title>{rightPanelTitle}</Sheet.Title>
            <Sheet.Description class="sr-only">{rightPanelDescription}</Sheet.Description>
          </Sheet.Header>
          <div class="sticky top-0 z-10 border-b bg-background">
            {@render RightDock(true)}
          </div>
          <div class="px-5 py-4">
            {@render RightPanelBody()}
          </div>
        </Sheet.Content>
      </Sheet.Root>
    {/if}
  {/if}
</div>
