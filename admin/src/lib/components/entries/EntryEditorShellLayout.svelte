<script lang="ts">
  import { Clock3, Loader2, MessageSquare, Settings2, Users } from "@lucide/svelte";
  import { Button } from "$lib/components/ui/button";
  import * as Sheet from "$lib/components/ui/sheet";
  import EntryEditorAlerts from "$lib/components/entries/EntryEditorAlerts.svelte";
  import EntryEditorCanvas from "$lib/components/entries/EntryEditorCanvas.svelte";
  import EntryEditorGovernanceRail from "$lib/components/entries/EntryEditorGovernanceRail.svelte";
  import EntryEditorLeftRail from "$lib/components/entries/EntryEditorLeftRail.svelte";
  import EntryEditorCollaborationRail from "$lib/components/entries/EntryEditorCollaborationRail.svelte";
  import EntryEditorLocaleSwitcher from "$lib/components/entries/EntryEditorLocaleSwitcher.svelte";
  import EntryEditorLocalizationRail from "$lib/components/entries/EntryEditorLocalizationRail.svelte";
  import EntryEditorReviewSurface from "$lib/components/entries/EntryEditorReviewSurface.svelte";
  import EntryEditorShellHeader from "$lib/components/entries/EntryEditorShellHeader.svelte";
  import EntryEditorWorkflowRail from "$lib/components/entries/EntryEditorWorkflowRail.svelte";

  let props = $props();

  let desktopGridStyle = $derived.by(() => {
    if (props.compactMode) {
      return "";
    }

    const columns: string[] = [];
    if (props.workspacePreset !== "fullscreen" && props.leftRailOpen) {
      columns.push(props.leftRailCollapsed ? "3.5rem" : "18rem");
    }
    columns.push("minmax(0,1fr)");
    if (props.workspacePreset !== "fullscreen") {
      columns.push("3rem");
      if (props.rightRailOpen) {
        columns.push("22rem");
      }
    }
    return `grid-template-columns: ${columns.join(" ")};`;
  });

  let rightPanelTitle = $derived.by(() => {
    switch (props.activeRightPanel) {
      case "comments":
        return "Comments and review";
      case "history":
        return "History and locales";
      case "activity":
        return "Collaboration";
      default:
        return "Entry details";
    }
  });

  let rightPanelDescription = $derived.by(() => {
    switch (props.activeRightPanel) {
      case "comments":
        return "Review threads, approvals, and publication blockers.";
      case "history":
        return "Version restore, translation progress, and locale compare.";
      case "activity":
        return "Presence, document sessions, and collaboration health.";
      default:
        return "Status, scheduling, and governance controls.";
    }
  });
</script>

{#snippet LeftRailContent(compact = false)}
  <aside id="entry-editor-left-rail" aria-label="Entry navigation rail">
    <EntryEditorLeftRail
      workspacePreset={props.workspacePreset}
      availableWorkspacePresets={props.availableWorkspacePresets}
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
        variant={props.rightRailOpen && props.activeRightPanel === "details" ? "secondary" : "ghost"}
        size="icon-sm"
        class="w-full"
        aria-label="Details"
        title="Details"
        onclick={() => props.ontogglerightpanel?.("details")}
      >
        <Settings2 class="size-4" />
      </Button>
      <Button
        variant={props.rightRailOpen && props.activeRightPanel === "comments" ? "secondary" : "ghost"}
        size="icon-sm"
        class="w-full"
        aria-label="Comments and review"
        title="Comments and review"
        onclick={() => props.ontogglerightpanel?.("comments")}
      >
        <MessageSquare class="size-4" />
      </Button>
      <Button
        variant={props.rightRailOpen && props.activeRightPanel === "history" ? "secondary" : "ghost"}
        size="icon-sm"
        class="w-full"
        aria-label="History and locales"
        title="History and locales"
        onclick={() => props.ontogglerightpanel?.("history")}
      >
        <Clock3 class="size-4" />
      </Button>
      <Button
        variant={props.rightRailOpen && props.activeRightPanel === "activity" ? "secondary" : "ghost"}
        size="icon-sm"
        class="w-full"
        aria-label="Collaboration"
        title="Collaboration"
        onclick={() => props.ontogglerightpanel?.("activity")}
      >
        <Users class="size-4" />
      </Button>
    </div>
  </aside>
{/snippet}

{#snippet RightPanelBody()}
  <div class="space-y-4">
    {#if props.activeRightPanel === "details"}
      <EntryEditorGovernanceRail
        status={props.status}
        liveState={props.liveState}
        previewEnabled={props.previewEnabled}
        previewModeLabel={props.previewModeLabel}
        entry={props.entry}
        isNew={props.isNew}
        availableStatuses={props.availableStatuses}
        canEditCurrentEntry={props.canEditCurrentEntry}
        reviewReadyForLive={props.reviewReadyForLive}
        reviewGateMessage={props.reviewGateMessage}
        onchangestatus={props.onchangestatus}
        commentMode={props.commentMode}
        onsetcommentmode={props.onsetcommentmode}
        contributionEnabled={props.contributionEnabled}
        contributionModeLabel={props.contributionModeLabel}
        contributionStatus={props.contributionStatus}
        contributionStateVariant={props.contributionStateVariant}
        contributionStateLabel={props.contributionStateLabel}
        canManageCurrentContribution={props.canManageCurrentContribution}
        contributionStateMutating={props.contributionStateMutating}
        latestRejectedContributionDecision={props.latestRejectedContributionDecision}
        contributionDecisionBadge={props.contributionDecisionBadge}
        contributionDecisionTimelineLabel={props.contributionDecisionTimelineLabel}
        onopencontributiondecision={props.onopencontributiondecision}
        schedulerStatusLoading={props.schedulerStatusLoading}
        runtimeStatus={props.runtimeStatus}
        scheduledAt={props.scheduledAt}
        onupdatescheduledat={props.onupdatescheduledat}
        onhandleschedule={props.onhandleschedule}
      />
    {:else if props.activeRightPanel === "activity"}
      <EntryEditorCollaborationRail
        documentCollaboration={props.documentCollaboration}
        documentCollaborationModesLabel={props.documentCollaborationModesLabel}
        documentCollaborationSessions={props.documentCollaborationSessions}
        documentCollaborationFieldStates={props.documentCollaborationFieldStates}
        fieldlabel={props.fieldlabel}
        localelabel={props.localelabel}
        fieldhealthtone={props.fieldhealthtone}
        fieldhealthlabel={props.fieldhealthlabel}
        runtimeRecoveredLocally={props.runtimeRecoveredLocally}
        sessionScopeLabel={props.sessionScopeLabel}
        sessionActivityLabel={props.sessionActivityLabel}
        fieldStateScopeLabel={props.fieldStateScopeLabel}
        fieldStateLabel={props.fieldStateLabel}
        onopenfieldstate={props.onopenfieldstate}
        entryCollaborators={props.entryCollaborators}
        collaboratorInitials={props.collaboratorInitials}
        collaboratorActivityLabel={props.collaboratorActivityLabel}
        collaboratorScopeLabel={props.collaboratorScopeLabel}
        activePresenceDocumentField={props.activePresenceDocumentField}
        activeDocumentScopeLabel={props.activeDocumentScopeLabel}
        activeDocumentSessionCollaborators={props.activeDocumentSessionCollaborators}
        activeDocumentSessionCoordinationHint={props.activeDocumentSessionCoordinationHint}
        activeDocumentRuntimeTone={props.activeDocumentRuntimeTone}
        activeDocumentRuntimeLabel={props.activeDocumentRuntimeLabel}
        activeDocumentRuntimeMessage={props.activeDocumentRuntimeMessage}
        activeDocumentSessionState={props.activeDocumentSessionState}
        activeDocumentPendingState={props.activeDocumentPendingState}
        activeDocumentFieldHealthTone={props.activeDocumentFieldHealthTone}
        activeDocumentFieldHealthLabel={props.activeDocumentFieldHealthLabel}
        activeDocumentFieldHealthMessage={props.activeDocumentFieldHealthMessage}
        activeDocumentFieldCheckpointSeq={props.activeDocumentFieldCheckpointSeq}
        activeDocumentFieldHasCheckpoint={props.activeDocumentFieldHasCheckpoint}
        activeDocumentFieldRecoveryAvailable={props.activeDocumentFieldRecoveryAvailable}
        activeDocumentFieldRecoveryRecommended={props.activeDocumentFieldRecoveryRecommended}
        activeDocumentFieldRecoveryMessage={props.activeDocumentFieldRecoveryMessage}
        activeDocumentFieldAheadOfSaved={props.activeDocumentFieldAheadOfSaved}
        activeDocumentFieldLocalDraftDiffers={props.activeDocumentFieldLocalDraftDiffers}
        activeDocumentFieldUsesFallback={props.activeDocumentFieldUsesFallback}
        activeDocumentFieldSessionCount={props.activeDocumentFieldSessionCount}
        activeReviewerCount={props.activeReviewerCount}
        activeCompareCount={props.activeCompareCount}
        activeSourceCount={props.activeSourceCount}
        activeDocumentSessionUpdatedLabel={props.activeDocumentSessionUpdatedLabel}
        activeDocumentSessionLoading={props.activeDocumentSessionLoading}
        activeDocumentSessionSyncing={props.activeDocumentSessionSyncing}
        canEditCurrentEntry={props.canEditCurrentEntry}
        hasLiveBaseline={props.hasLiveBaseline}
        liveCompareLoading={props.liveCompareLoading}
        onrequestshareddraftreset={props.onrequestshareddraftreset}
        oninspectpersisteddraft={props.oninspectpersisteddraft}
        oncomparetolive={props.oncomparetolive}
        onacceptremotedraft={props.onacceptremotedraft}
        ondismissremotedraft={props.ondismissremotedraft}
      />
    {:else if props.activeRightPanel === "comments"}
      {#if !props.isNew && props.entry}
        <EntryEditorWorkflowRail
          collectionName={props.collectionName}
          entryId={props.entryId}
          entry={props.entry}
          visibleFields={props.visibleFields}
          activeLocale={props.currentLocale}
          disabled={props.isNew}
          reloadKey={props.reviewThreadReloadNonce}
          reviewPolicy={props.reviewPolicy}
          focusedFieldName={props.focusedFieldName}
          focusedThreadId={props.focusedThreadId}
          entryCollaborators={props.entryCollaborators}
          focusedFieldCollaborators={props.focusedFieldCollaborators}
          focusedThreadCollaborators={props.focusedThreadCollaborators}
          preferredThreadFilter={props.preferredThreadFilter}
          selectionAnchor={props.selectionAnchor}
          onclearselectionanchor={props.onclearselectionanchor}
          onthreadfocus={props.onthreadfocus}
          canapplysuggestion={props.canapplysuggestion}
          onapplysuggestion={props.onapplysuggestion}
          onapplyandresolve={props.onapplyandresolveworkflow}
          onresolvereviewthread={props.onresolvereviewthread}
          onreopenreviewthread={props.onreopenreviewthread}
          onrejectreviewsuggestion={props.onrejectreviewsuggestion}
          onmarksuggestionpending={props.onmarksuggestionpending}
          onthreadschange={props.onthreadschange}
          onthreadsloaded={props.onthreadsloaded}
          reviewStateLoading={props.reviewStateLoading}
          reviewStateVariant={props.reviewStateVariant}
          reviewStateLabel={props.reviewStateLabel}
          workflowProfile={props.workflowProfile}
          effectiveEntryLockingMode={props.effectiveEntryLockingMode}
          reviewPolicyRequired={props.reviewPolicyRequired}
          selfApprovalDisallowed={props.selfApprovalDisallowed}
          reviewAssignmentRequired={props.reviewAssignmentRequired}
          translationCompletionPolicy={props.translationCompletionPolicy}
          reviewState={props.reviewState}
          approvalCapableReviewerCount={props.approvalCapableReviewerCount}
          approvalProgressLabel={props.approvalProgressLabel}
          openReviewThreadCount={props.openReviewThreadCount}
          liveState={props.liveState}
          hasLiveBaseline={props.hasLiveBaseline}
          status={props.status}
          canReviewEntries={props.canReviewEntries}
          canApproveEntries={props.canApproveEntries}
          reviewParticipantsLoading={props.reviewParticipantsLoading}
          reviewAssigneesMutating={props.reviewAssigneesMutating}
          reviewStateMutating={props.reviewStateMutating}
          requiredApprovalCount={props.requiredApprovalCount}
          remainingApprovals={props.remainingApprovals}
          openreviewerdialog={props.openreviewerdialog}
          openreviewdecisiondialog={props.openreviewdecisiondialog}
          latestChangesRequestedDecision={props.latestChangesRequestedDecision}
          openReviewTargets={props.openReviewTargets}
          reviewTargetMatchesCurrentLocale={props.reviewTargetMatchesCurrentLocale}
          reviewTargetScopeLabel={props.reviewTargetScopeLabel}
          reviewTargetLocaleLabel={props.reviewTargetLocaleLabel}
          reviewTargetAnchorLabel={props.reviewTargetAnchorLabel}
          reviewTargetSuggestionLabel={props.reviewTargetSuggestionLabel}
          reviewTargetAnchorQuote={props.reviewTargetAnchorQuote}
          focusreviewtarget={props.focusreviewtarget}
          reviewGateMessage={props.reviewGateMessage}
          selfApprovalBlocked={props.selfApprovalBlocked}
          currentUserAssignedReviewer={props.currentUserAssignedReviewer}
          currentUserApprovedReview={props.currentUserApprovedReview}
          appliedSuggestionBlockerCount={props.appliedSuggestionBlockerCount}
          primaryReviewBlocker={props.primaryReviewBlocker}
          nextApplicableSuggestionThread={props.nextApplicableSuggestionThread}
          canResolveReviewThreads={props.canResolveReviewThreads}
          onapplynextreviewsuggestion={props.onapplynextreviewsuggestion}
          onopendrafttolivecompare={props.onopendrafttolivecompare}
          reviewFocusFields={props.reviewFocusFields}
          generalOpenThreadCount={props.generalOpenThreadCount}
          fieldOpenThreadCount={props.fieldOpenThreadCount}
          openfieldreview={props.openfieldreview}
          clearfieldreviewfocus={props.clearfieldreviewfocus}
        />
      {:else}
        <div class="rounded-xl border border-dashed px-4 py-5 text-sm text-muted-foreground">
          Comments, suggestions, and review history become available after the entry exists.
        </div>
      {/if}
    {:else}
      {#if !props.isNew && props.entry}
        <EntryEditorLocalizationRail
          localizationActive={props.localizationActive}
          currentLocale={props.currentLocale}
          defaultLocale={props.defaultLocale}
          getLocaleLabel={props.getLocaleLabel}
          translationProgressLabel={props.translationProgressLabel}
          missingLocales={props.missingLocales}
          nonLiveTranslationCount={props.nonLiveTranslationCount}
          translationCompletionPolicy={props.translationCompletionPolicy}
          translationReadyForLive={props.translationReadyForLive}
          translationHealthMessage={props.translationHealthMessage}
          localizedFieldsCount={props.localizedFieldsCount}
          sharedFieldsCount={props.sharedFieldsCount}
          baseLocaleTranslation={props.baseLocaleTranslation}
          translationStatusLabel={props.translationStatusLabel}
          loadingSideBySide={props.loadingSideBySide}
          onopentranslationcompare={props.onopentranslationcompare}
          onopenbaselocale={props.onopenbaselocale}
          availableLocales={props.availableLocales}
          compareableTranslations={props.compareableTranslations}
          translations={props.translations}
          getTranslationStatus={props.getTranslationStatus}
          firstMissingTranslationLocale={props.firstMissingTranslationLocale}
          firstDraftTranslation={props.firstDraftTranslation}
          onpromptcreatetranslation={props.onpromptcreatetranslation}
          onopendrafttranslation={props.onopendrafttranslation}
          onopencomparepicker={props.onopencomparepicker}
          collectionName={props.collectionName}
          entryId={props.entryId}
          currentVersion={props.currentVersion}
          fields={props.visibleFields}
          customBlocks={props.extensionBlockTypes}
          onrestored={props.onrestored}
          oncompare={props.oncompareversions}
        />
      {:else}
        <div class="rounded-xl border border-dashed px-4 py-5 text-sm text-muted-foreground">
          Version history and locale comparison become available after the first save.
        </div>
      {/if}
    {/if}
  </div>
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
      compactMode={props.compactMode}
      collectionLabel={props.collectionLabel}
      collectionName={props.collectionName}
      showVersionBadge={props.showVersionBadge}
      currentVersion={props.currentVersion}
      liveState={props.liveState}
      showReviewStateBadge={props.showReviewStateBadge}
      reviewStateVariant={props.reviewStateVariant}
      reviewStateLabel={props.reviewStateLabel}
      loading={props.loading}
      isNew={props.isNew}
      entryTitle={props.entryTitle}
      editorSummary={props.editorSummary}
      leftRailOpen={props.leftRailOpen}
      leftRailCollapsed={props.leftRailCollapsed}
      rightRailOpen={props.rightRailOpen}
      activeRightPanel={props.activeRightPanel}
      workspacePreset={props.workspacePreset}
      availableWorkspacePresets={props.availableWorkspacePresets}
      onback={props.onback}
      ontoggleleftrail={props.ontoggleleftrail}
      ontoggleleftrailcollapse={props.ontoggleleftrailcollapse}
      ontogglefullscreen={props.ontogglefullscreen}
      onapplyworkspacepreset={props.onapplyworkspacepreset}
      canUseSourceMode={props.canUseSourceMode}
      documentEditingMode={props.documentEditingMode}
      onsetdocumenteditingmode={props.onsetdocumenteditingmode}
      readySourceCount={props.readySourceCount}
      invalidSourceCount={props.invalidSourceCount}
      driftedSourceCount={props.driftedSourceCount}
      oncommitreadysource={props.oncommitreadysource}
      onresetsource={props.onresetsource}
      previewEnabled={props.previewEnabled}
      previewOpen={props.previewOpen}
      previewModeLabel={props.previewModeLabel}
      ontogglepreview={props.ontogglepreview}
      reviewToggleVisible={props.reviewToggleVisible}
      reviewSurfaceOpen={props.reviewSurfaceOpen}
      ontogglereviewsurface={props.ontogglereviewsurface}
      onopencommentspanel={props.onopencommentspanel}
      onopenhistorypanel={props.onopenhistorypanel}
      hasLiveBaseline={props.hasLiveBaseline}
      liveCompareLoading={props.liveCompareLoading}
      oncomparedrafttolive={props.oncomparedrafttolive}
      leaseOwned={props.leaseOwned}
      leaseBlockedByName={props.leaseBlockedByName}
      softWarningByName={props.softWarningByName}
      autosaving={props.autosaving}
      hasUnsavedChanges={props.hasUnsavedChanges}
      showContributionBadge={props.showContributionBadge}
      contributionStateVariant={props.contributionStateVariant}
      contributionStateLabel={props.contributionStateLabel}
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
      showReviewRecovery={props.showReviewRecovery}
      reviewChangesRequested={props.reviewChangesRequested}
      openReviewThreadCount={props.openReviewThreadCount}
      suggestionBlockerCount={props.suggestionBlockerCount}
      appliedSuggestionBlockerCount={props.appliedSuggestionBlockerCount}
      reviewRecoverySummary={props.reviewRecoverySummary}
      latestChangesRequestedNote={props.latestChangesRequestedNote}
      showOpenPrimaryBlocker={props.showOpenPrimaryBlocker}
      onopenprimaryblocker={props.onopenprimaryblocker}
      showOpenReviewBlockers={props.showOpenReviewBlockers}
      onopenreviewblockers={props.onopenreviewblockers}
      showApplyAndResolveSuggestion={props.showApplyAndResolveSuggestion}
      onapplyandresolve={props.onapplyandresolve}
      showApplyNextSuggestion={props.showApplyNextSuggestion}
      onapplynextsuggestion={props.onapplynextsuggestion}
      showCompareBlockerToLive={props.showCompareBlockerToLive}
      oncompareblockertolive={props.oncompareblockertolive}
      showRequestReviewAgain={props.showRequestReviewAgain}
      requestReviewAgainDisabled={props.requestReviewAgainDisabled}
      onrequestreviewagain={props.onrequestreviewagain}
    />
  </section>

  {#if !props.loading && !props.isNew && props.localizationActive}
    <EntryEditorLocaleSwitcher
      availableLocales={props.availableLocales}
      currentLocale={props.currentLocale}
      defaultLocale={props.defaultLocale}
      rtlLocales={props.rtlLocales}
      getTranslationStatus={props.getTranslationStatus}
      onselectlocale={props.onselectlocale}
      showCompareAction={props.showCompareAction}
      oncompare={props.oncompare}
      showTranslateAction={props.showTranslateAction}
      ontranslate={props.ontranslate}
    />
  {/if}

  {#if props.loading}
    <div class="flex items-center justify-center py-16">
      <Loader2 class="size-6 animate-spin text-muted-foreground" />
    </div>
  {:else}
    {#if props.reviewSurfaceOpen}
      <section id="entry-editor-review-surface" aria-label="Entry review compare surface">
        <EntryEditorReviewSurface
          compactMode={props.compactMode}
          reviewCompareMode={props.reviewCompareMode}
          emphasizedFieldNames={props.emphasizedFieldNames}
          selectedFieldName={props.selectedFieldName}
          focusedThreadId={props.focusedThreadId}
          reviewLayout={props.reviewLayout}
          reviewLoading={props.reviewLoading}
          leftVersion={props.leftVersion}
          rightVersion={props.rightVersion}
          compareFields={props.compareFields}
          fallbackFields={props.fallbackFields}
          customBlocks={props.customBlocks}
          leftLabel={props.leftLabel}
          rightLabel={props.rightLabel}
          selectedFieldCollaborators={props.selectedFieldCollaborators}
          focusedThreadCollaborators={props.focusedThreadCollaborators}
          reviewThreads={props.reviewThreads}
          emphasizedTargets={props.emphasizedTargets}
          onfocusfirstblocker={props.onfocusfirstblocker}
          onopenblockerreview={props.onopenblockerreview}
          onopenfocusedthread={props.onopenfocusedthread}
          onsetlayout={props.onsetlayout}
          onselectfield={props.onselectfield}
          onopenfield={props.onopenfield}
          onreviewfield={props.onreviewfield}
          onapplynextsuggestion={props.onapplynextsuggestionforfield}
          onapplynextsuggestionandresolve={props.onapplynextsuggestionandresolveforfield}
          onapplythreadsuggestion={props.onapplythreadsuggestion}
          onapplythreadsuggestionandresolve={props.onapplythreadsuggestionandresolve}
          onrejectthreadsuggestion={props.onrejectreviewsuggestion}
          onresolvereviewthread={props.onresolvereviewthread}
          onmarksuggestionpending={props.onmarksuggestionpending}
          onopenthread={props.onopenthread}
        />
      </section>
    {/if}

    <div class="grid items-start gap-6" style={desktopGridStyle}>
      {#if !props.compactMode && props.leftRailOpen && props.workspacePreset !== "fullscreen"}
        {@render LeftRailContent()}
      {/if}

      <section id="entry-editor-main" aria-label="Entry editor canvas">
        <EntryEditorCanvas
          visibleFields={props.visibleFields}
          totalSchemaFieldCount={props.totalSchemaFieldCount}
          collectionName={props.collectionName}
          collectionLabel={props.collectionLabel}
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
          inlinePreviewOpen={props.inlinePreviewOpen}
          splitPreviewOpen={props.splitPreviewOpen}
          hasLiveBaseline={props.hasLiveBaseline}
          liveCompareLoading={props.liveCompareLoading}
          canEditCurrentEntry={props.canEditCurrentEntry}
          canResolveReviewThreads={props.canResolveReviewThreads}
          sourceErrors={props.sourceErrors}
          documentReviewFocus={props.documentReviewFocus}
          documentSuggestionApplications={props.documentSuggestionApplications}
          documentReviewSelections={props.documentReviewSelections}
          fieldReadOnly={props.fieldReadOnly}
          fieldScopeVariant={props.fieldScopeVariant}
          fieldScopeLabel={props.fieldScopeLabel}
          fieldAccessLabel={props.fieldAccessLabel}
          fieldAccessVariant={props.fieldAccessVariant}
          fieldOpenThreadCount={props.fieldOpenThreadCount}
          fieldResolvedThreadCount={props.fieldResolvedThreadCount}
          openFieldReview={props.openFieldReview}
          fieldInputDirection={props.fieldInputDirection}
          setField={props.setField}
          isDocumentField={props.isDocumentField}
          sourceDraftReadyToCommit={props.sourceDraftReadyToCommit}
          sourceDraftNeedsRecovery={props.sourceDraftNeedsRecovery}
          sourceDraftDirty={props.sourceDraftDirty}
          commitSourceDraft={props.commitSourceDraft}
          resetSourceDraftToLive={props.resetSourceDraftToLive}
          openDraftToLiveCompare={props.openDraftToLiveCompare}
          documentRuntimeSession={props.documentRuntimeSession}
          documentRuntimeStatusTone={props.documentRuntimeStatusTone}
          documentRuntimeStatusLabel={props.documentRuntimeStatusLabel}
          documentRuntimeRecoveredLocally={props.documentRuntimeRecoveredLocally}
          fieldAnchoredOpenThreads={props.fieldAnchoredOpenThreads}
          documentTransport={props.documentTransport}
          documentRuntimeStateForField={props.documentRuntimeStateForField}
          documentRuntimeStatusMessage={props.documentRuntimeStatusMessage}
          fieldDocumentSourceCompatibilitySummary={props.fieldDocumentSourceCompatibilitySummary}
          fieldDocumentSourceCompatibilityIssues={props.fieldDocumentSourceCompatibilityIssues}
          sourceDraftValue={props.sourceDraftValue}
          updateSourceDraft={props.updateSourceDraft}
          touchDocumentPresenceField={props.touchDocumentPresenceField}
          setDocumentField={props.setDocumentField}
          syncSourceDraft={props.syncSourceDraft}
          updateDocumentReviewSelection={props.updateDocumentReviewSelection}
          handleSuggestionApplyResult={props.handleSuggestionApplyResult}
          handleDocumentReviewAnchorClick={props.handleDocumentReviewAnchorClick}
          editorAllowedBlocks={props.editorAllowedBlocks}
          fieldReviewAnchors={props.fieldReviewAnchors}
          documentFieldHtml={props.documentFieldHtml}
          documentFieldCollaborators={props.documentFieldCollaborators}
          documentFieldIsActiveSession={props.documentFieldIsActiveSession}
          documentFieldLocale={props.documentFieldLocale}
          documentFieldCoordinationHint={props.documentFieldCoordinationHint}
          documentSessionStateForField={props.documentSessionStateForField}
          documentSessionLoadingField={props.documentSessionLoadingField}
          documentSessionSyncing={props.documentSessionSyncing}
          documentSessionHasUnsyncedLocalChanges={props.documentSessionHasUnsyncedLocalChanges}
          pendingDocumentSessionStateForField={props.pendingDocumentSessionStateForField}
          collaboratorCountByActivity={props.collaboratorCountByActivity}
          collaboratorInitials={props.collaboratorInitials}
          collaboratorScopeLabel={props.collaboratorScopeLabel}
          collaboratorActivityLabel={props.collaboratorActivityLabel}
          documentSessionUpdatedLabel={props.documentSessionUpdatedLabel}
          documentCollaborationStateForField={props.documentCollaborationStateForField}
          documentFieldRecoveryAvailable={props.documentFieldRecoveryAvailable}
          documentFieldRecoveryRecommended={props.documentFieldRecoveryRecommended}
          requestSharedDraftReset={props.requestSharedDraftReset}
          documentRuntimeUsesFallback={props.documentRuntimeUsesFallback}
          inspectPersistedSharedDraft={props.inspectPersistedSharedDraft}
          documentFieldRecoveryMessage={props.documentFieldRecoveryMessage}
          acceptRemoteDocumentSession={props.acceptRemoteDocumentSession}
          dismissRemoteDocumentSession={props.dismissRemoteDocumentSession}
          documentSessionSyncError={props.documentSessionSyncError}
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
          resolveReviewThread={props.onresolvereviewthread}
          rejectReviewSuggestion={props.onrejectreviewsuggestion}
          markSuggestionPending={props.onmarksuggestionpending}
          focusReviewThread={props.focusReviewThread}
          fieldDocumentCompatibilityIssues={props.fieldDocumentCompatibilityIssues}
          fieldDocumentCompatibilitySummary={props.fieldDocumentCompatibilitySummary}
          fieldDocumentReadOnlyCompatibilitySummary={props.fieldDocumentReadOnlyCompatibilitySummary}
          fieldDocumentReadOnlyCompatibilityIssues={props.fieldDocumentReadOnlyCompatibilityIssues}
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

      {#if !props.compactMode && props.workspacePreset !== "fullscreen"}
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
