<script lang="ts">
  import { Loader2, Settings2 } from "@lucide/svelte";
  import { Button } from "$lib/components/ui/button";
  import * as Sheet from "$lib/components/ui/sheet";
  import EntryEditorAlerts from "$lib/components/entries/EntryEditorAlerts.svelte";
  import EntryEditorCanvas from "$lib/components/entries/EntryEditorCanvas.svelte";
  import EntryEditorGovernanceRail from "$lib/components/entries/EntryEditorGovernanceRail.svelte";
  import EntryEditorLeftRail from "$lib/components/entries/EntryEditorLeftRail.svelte";
  import EntryEditorShellHeader from "$lib/components/entries/EntryEditorShellHeader.svelte";
  import { buildEntryEditorLayoutModel } from "$lib/components/entries/entry-editor-layout-utils";

  let props = $props();
  let immersiveMode = $derived(props.workspacePreset === "fullscreen");
  let canvasWidthClass = $derived(props.canvasWidthClass ?? "mx-auto w-full max-w-4xl");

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
        columns.push("22rem");
      }
    }
    return `grid-template-columns: ${columns.join(" ")};`;
  });

  let rightPanelTitle = $derived("Entry");
  let rightPanelDescription = $derived("Publishing controls and entry settings.");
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

{#snippet RightDock()}
  <aside aria-label="Editor utility dock" class="border-l bg-background">
    <div class="flex flex-col items-center gap-2 px-1 py-2">
      <Button
        variant={props.rightRailOpen && props.activeRightPanel === "details" ? "secondary" : "ghost"}
        size="icon-sm"
        class="w-full"
        aria-label={props.rightRailOpen ? "Hide entry sidebar" : "Show entry sidebar"}
        title={props.rightRailOpen ? "Hide entry sidebar" : "Show entry sidebar"}
        onclick={() => props.onselectrightpanel?.("details")}
      >
        <Settings2 class="size-4" />
      </Button>
    </div>
  </aside>
{/snippet}

{#snippet RightPanelBody()}
  {#if props.activeRightPanel === "details"}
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
      proposalMode={props.proposalMode}
      proposalRailProps={props.proposalRailProps}
      localizationRailProps={props.localizationRailProps}
      proposalWorkspaceActive={props.proposalWorkspaceActive}
      canReviewProposals={props.canReviewProposals}
      railSections={layoutModel.railSections}
      railFieldProps={railFieldProps}
    />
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
      loading={props.loading}
      isNew={props.isNew}
      entryTitle={props.entryTitle}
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
            <div class="border-l bg-background pl-4">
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
            <Sheet.Description>{rightPanelDescription}</Sheet.Description>
          </Sheet.Header>
          <div class="px-5 py-4">
            {@render RightPanelBody()}
          </div>
        </Sheet.Content>
      </Sheet.Root>
    {/if}
  {/if}
</div>
