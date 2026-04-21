<script lang="ts">
  import { Loader2, MessageSquareMore, Settings2 } from "@lucide/svelte";
  import { Button } from "$lib/components/ui/button";
  import * as Sheet from "$lib/components/ui/sheet";
  import EntryEditorAlerts from "$lib/components/entries/EntryEditorAlerts.svelte";
  import EntryEditorCanvas from "$lib/components/entries/EntryEditorCanvas.svelte";
  import EntryEditorDiscussionRail from "$lib/components/entries/EntryEditorDiscussionRail.svelte";
  import EntryEditorGovernanceRail from "$lib/components/entries/EntryEditorGovernanceRail.svelte";
  import EntryEditorLeftRail from "$lib/components/entries/EntryEditorLeftRail.svelte";
  import EntryEditorShellHeader from "$lib/components/entries/EntryEditorShellHeader.svelte";

  let props = $props();
  let immersiveMode = $derived(props.workspacePreset === "fullscreen");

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

  let rightPanelTitle = $derived(props.activeRightPanel === "comments" ? "Comments" : "Entry");
  let rightPanelDescription = $derived(
    props.activeRightPanel === "comments"
      ? "Track open threads and jump back into the document when you need context."
      : "Publishing controls and entry settings.",
  );
</script>

{#snippet LeftRailContent(compact = false)}
  <aside id="entry-editor-left-rail" aria-label="Entry navigation rail">
    <EntryEditorLeftRail
      editorSummary={props.editorSummary}
      currentLocaleLabel={props.currentLocaleLabel}
      collectionLocalized={props.collectionLocalized}
      localizationActive={props.localizationActive}
      editorOutline={props.editorOutline}
      availableLocales={props.availableLocales}
      translations={props.translations}
      currentLocale={props.currentLocale}
      collapsed={compact ? false : props.leftRailCollapsed}
      onrequestexpand={props.onshowleftrail}
      onselectlocale={props.onselectleftlocale}
    />
  </aside>
{/snippet}

{#snippet RightDock()}
  <aside aria-label="Editor utility dock" class="rounded-xl border bg-card">
    <div class="flex flex-col items-center gap-2 p-2">
      <Button
        variant={props.rightRailOpen && props.activeRightPanel === "comments" ? "secondary" : "ghost"}
        size="icon-sm"
        class="w-full"
        aria-label="Show comments and suggestions"
        title="Show comments and suggestions"
        onclick={() => props.onselectrightpanel?.("comments")}
      >
        <MessageSquareMore class="size-4" />
      </Button>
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
  {#if props.activeRightPanel === "comments"}
    <EntryEditorDiscussionRail
      collectionName={props.collectionName}
      entryId={props.entry?.id ?? ""}
      fields={props.visibleFields}
      activeLocale={props.currentLocale}
      selectedFieldName={props.selectedReviewField}
      selectedThreadId={props.focusedReviewThreadId}
      selectionAnchor={props.activeReviewSelection}
      sessionMode={props.documentSessionMode}
      disabled={props.isNew}
      reloadKey={props.reviewThreadReloadNonce}
      onclearselection={props.onclearactivereviewselection}
      onthreadfocus={props.focusReviewThread}
      onthreadsloaded={props.onthreadsloaded}
    />
  {:else}
    <EntryEditorGovernanceRail
      status={props.status}
      liveState={props.liveState}
      entry={props.entry}
      isNew={props.isNew}
      availableStatuses={props.availableStatuses}
      canEditCurrentEntry={props.canEditCurrentEntry}
      reviewReadyForLive={props.reviewReadyForLive}
      reviewGateMessage={props.reviewGateMessage}
      onchangestatus={props.onchangestatus}
      schedulerStatusLoading={props.schedulerStatusLoading}
      runtimeStatus={props.runtimeStatus}
      scheduledAt={props.scheduledAt}
      onupdatescheduledat={props.onupdatescheduledat}
      onhandleschedule={props.onhandleschedule}
    />
  {/if}
{/snippet}

<div class={`mx-auto flex w-full flex-col gap-6 px-4 pb-8 pt-4 ${props.shellContainerClass}`}>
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

  <section aria-label="Entry editor header">
    <EntryEditorShellHeader
      collectionLabel={props.collectionLabel}
      collectionName={props.collectionName}
      liveState={props.liveState}
      loading={props.loading}
      isNew={props.isNew}
      entryTitle={props.entryTitle}
      leftRailOpen={props.leftRailOpen}
      leftRailCollapsed={props.leftRailCollapsed}
      rightRailOpen={props.rightRailOpen}
      activeRightPanel={props.activeRightPanel}
      hasDocumentFields={props.hasDocumentFields}
      documentSessionMode={props.documentSessionMode}
      workspacePreset={props.workspacePreset}
      onback={props.onback}
      ontoggleleftrail={props.ontoggleleftrail}
      ontoggleleftrailcollapse={props.ontoggleleftrailcollapse}
      ontogglefullscreen={props.ontogglefullscreen}
      canUseSourceMode={props.canUseSourceMode}
      documentEditingMode={props.documentEditingMode}
      onsetdocumenteditingmode={props.onsetdocumenteditingmode}
      onsetdocumentsessionmode={props.onsetdocumentsessionmode}
      readySourceCount={props.readySourceCount}
      invalidSourceCount={props.invalidSourceCount}
      driftedSourceCount={props.driftedSourceCount}
      oncommitreadysource={props.oncommitreadysource}
      onresetsource={props.onresetsource}
      ontogglerightrail={props.ontogglerightrail}
      onopencommentspanel={props.onopencommentspanel}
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

      <section id="entry-editor-main" aria-label="Entry editor canvas">
        <EntryEditorCanvas
          visibleFields={props.visibleFields}
          totalSchemaFieldCount={props.totalSchemaFieldCount}
          collectionName={props.collectionName}
          collectionLabel={props.collectionLabel}
          entryId={props.entry?.id ?? ""}
          formData={props.formData}
          status={props.status}
          liveState={props.liveState}
          previewSlug={props.previewSlug}
          previewLocale={props.previewLocale}
          defaultLocale={props.defaultLocale}
          extensionBlockTypes={props.extensionBlockTypes}
          localizationActive={props.localizationActive}
          collectionLocalized={props.collectionLocalized}
          currentLocale={props.currentLocale}
          getLocaleLabel={props.getLocaleLabel}
          compareFocusedField={props.compareFocusedField}
          highlightedField={props.highlightedField}
          selectedReviewField={props.selectedReviewField}
          canReviewEntries={props.canReviewEntries}
          canApproveEntries={props.canApproveEntries}
          isNew={props.isNew}
          canUseSourceMode={props.canUseSourceMode}
          documentEditingMode={props.documentEditingMode}
          documentSessionMode={props.documentSessionMode}
          hasLiveBaseline={props.hasLiveBaseline}
          liveCompareLoading={props.liveCompareLoading}
          canEditCurrentEntry={props.canEditCurrentEntry}
          canResolveReviewThreads={props.canResolveReviewThreads}
          sourceErrors={props.sourceErrors}
          documentReviewFocus={props.documentReviewFocus}
          documentSuggestionApplications={props.documentSuggestionApplications}
          documentReviewSelections={props.documentReviewSelections}
          documentReviewSelectionRects={props.documentReviewSelectionRects}
          inlineDiscussion={props.inlineDiscussion}
          focusedReviewThread={props.focusedReviewThread}
          fieldReadOnly={props.fieldReadOnly}
          fieldScopeVariant={props.fieldScopeVariant}
          fieldScopeLabel={props.fieldScopeLabel}
          fieldAccessLabel={props.fieldAccessLabel}
          fieldAccessVariant={props.fieldAccessVariant}
          fieldOpenThreadCount={props.fieldOpenThreadCount}
          fieldResolvedThreadCount={props.fieldResolvedThreadCount}
          fieldInputDirection={props.fieldInputDirection}
          setField={props.setField}
          isDocumentField={props.isDocumentField}
          sourceDraftReadyToCommit={props.sourceDraftReadyToCommit}
          sourceDraftNeedsRecovery={props.sourceDraftNeedsRecovery}
          sourceDraftDirty={props.sourceDraftDirty}
          commitSourceDraft={props.commitSourceDraft}
          resetSourceDraftToLive={props.resetSourceDraftToLive}
          openDraftToLiveCompare={props.openDraftToLiveCompare}
          fieldAnchoredOpenThreads={props.fieldAnchoredOpenThreads}
          sourceDraftValue={props.sourceDraftValue}
          updateSourceDraft={props.updateSourceDraft}
          touchDocumentPresenceField={props.touchDocumentPresenceField}
          setDocumentField={props.setDocumentField}
          syncSourceDraft={props.syncSourceDraft}
          updateDocumentReviewSelection={props.updateDocumentReviewSelection}
          setDocumentReviewSelectionRect={props.setDocumentReviewSelectionRect}
          handleSuggestionCommit={props.handleSuggestionCommit}
          handleSuggestionApplyResult={props.handleSuggestionApplyResult}
          documentAcceptSuggestionRequests={props.documentAcceptSuggestionRequests}
          documentRejectSuggestionRequests={props.documentRejectSuggestionRequests}
          handleDocumentReviewAnchorClick={props.handleDocumentReviewAnchorClick}
          editorAllowedBlocks={props.editorAllowedBlocks}
          fieldReviewAnchors={props.fieldReviewAnchors}
          fieldMaterializableThreads={props.fieldMaterializableThreads}
          documentFieldHtml={props.documentFieldHtml}
          documentFieldLocale={props.documentFieldLocale}
          fieldAnchoredOpenThreadCount={props.fieldAnchoredOpenThreadCount}
          fieldPendingSuggestionCount={props.fieldPendingSuggestionCount}
          fieldAppliedSuggestionCount={props.fieldAppliedSuggestionCount}
          nextAnchoredReviewThread={props.nextAnchoredReviewThread}
          moveFieldReviewAnchor={props.moveFieldReviewAnchor}
          activeAnchoredReviewThreadIndex={props.activeAnchoredReviewThreadIndex}
          fieldAnchoredThreadLabel={props.fieldAnchoredThreadLabel}
          canApplyReviewSuggestion={props.canApplyReviewSuggestion}
          applyReviewSuggestion={props.applyReviewSuggestion}
          applyAndResolveReviewSuggestion={props.applyAndResolveReviewSuggestion}
          resolveReviewThread={props.resolveReviewThread}
          reopenReviewThread={props.reopenReviewThread}
          rejectReviewSuggestion={props.rejectReviewSuggestion}
          markSuggestionPending={props.markSuggestionPending}
          focusReviewThread={props.focusReviewThread}
          openDiscussionPanel={props.openDiscussionPanel}
          openInlineDiscussion={props.openInlineDiscussion}
          setDocumentSessionMode={props.onsetdocumentsessionmode}
          closeInlineDiscussion={props.closeInlineDiscussion}
          clearInlineReviewSelection={props.onclearactivereviewselection}
          onthreadschange={props.onthreadschange}
          onthreadsloaded={props.onthreadsloaded}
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
          <aside id="entry-editor-right-rail" aria-label={rightPanelTitle}>
            <div class="rounded-xl border bg-card p-4">
              <div class="mb-4">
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
        <Sheet.Content side="left" class="w-full max-w-[92vw] overflow-y-auto p-0 sm:max-w-lg">
          <Sheet.Header class="border-b px-5 py-4 text-left">
            <Sheet.Title>Navigation</Sheet.Title>
            <Sheet.Description>Outline, locales, and workspace context stay close without crowding the editor.</Sheet.Description>
          </Sheet.Header>
          <div class="px-4 py-4">
            {@render LeftRailContent(true)}
          </div>
        </Sheet.Content>
      </Sheet.Root>
    {/if}

    {#if props.compactMode && props.rightRailOpen}
      <Sheet.Root open={props.rightRailOpen} onOpenChange={(open) => props.onsetrightrailopen?.(open)}>
        <Sheet.Content side="right" class="w-full max-w-[94vw] overflow-y-auto p-0 sm:max-w-xl">
          <Sheet.Header class="border-b px-5 py-4 text-left">
            <Sheet.Title>{rightPanelTitle}</Sheet.Title>
            <Sheet.Description>{rightPanelDescription}</Sheet.Description>
          </Sheet.Header>
          <div class="px-4 py-4">
            {@render RightPanelBody()}
          </div>
        </Sheet.Content>
      </Sheet.Root>
    {/if}
  {/if}
</div>
