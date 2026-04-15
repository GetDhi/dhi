<script lang="ts">
  import { Badge } from "$lib/components/ui/badge";
  import { Button } from "$lib/components/ui/button";
  import * as Card from "$lib/components/ui/card";
  import * as Avatar from "$lib/components/ui/avatar";
  import type { PresenceUser, DocumentSessionState } from "$lib/api/collaboration";
  import type {
    EntryDocumentCollaboration,
    EntryDocumentCollabSession,
    EntryDocumentCollabState,
  } from "$lib/api/content";
  import { Loader2 } from "@lucide/svelte";

  let {
    documentCollaboration = null,
    documentCollaborationModesLabel = "",
    documentCollaborationSessions = [],
    documentCollaborationFieldStates = [],
    fieldlabel,
    localelabel,
    fieldhealthtone,
    fieldhealthlabel,
    runtimeRecoveredLocally,
    sessionScopeLabel,
    sessionActivityLabel,
    fieldStateScopeLabel,
    fieldStateLabel,
    onopenfieldstate,
    entryCollaborators = [],
    collaboratorInitials,
    collaboratorActivityLabel,
    collaboratorScopeLabel,
    activePresenceDocumentField = null,
    activeDocumentScopeLabel = "Shared",
    activeDocumentSessionCollaborators = [],
    activeDocumentSessionCoordinationHint = "",
    activeDocumentRuntimeTone = "outline",
    activeDocumentRuntimeLabel = "",
    activeDocumentRuntimeMessage = "",
    activeDocumentSessionState = null,
    activeDocumentPendingState = null,
    activeDocumentFieldHealthTone = "outline",
    activeDocumentFieldHealthLabel = "",
    activeDocumentFieldHealthMessage = "",
    activeDocumentFieldCheckpointSeq = 0,
    activeDocumentFieldHasCheckpoint = false,
    activeDocumentFieldRecoveryAvailable = false,
    activeDocumentFieldRecoveryRecommended = false,
    activeDocumentFieldRecoveryMessage = "",
    activeDocumentFieldAheadOfSaved = false,
    activeDocumentFieldLocalDraftDiffers = false,
    activeDocumentFieldUsesFallback = false,
    activeDocumentFieldSessionCount = 0,
    activeReviewerCount = 0,
    activeCompareCount = 0,
    activeSourceCount = 0,
    activeDocumentSessionUpdatedLabel = "",
    activeDocumentSessionLoading = false,
    activeDocumentSessionSyncing = false,
    canEditCurrentEntry = false,
    hasLiveBaseline = false,
    liveCompareLoading = false,
    onrequestshareddraftreset,
    oninspectpersisteddraft,
    oncomparetolive,
    onacceptremotedraft,
    ondismissremotedraft,
  }: {
    documentCollaboration?: EntryDocumentCollaboration | null;
    documentCollaborationModesLabel?: string;
    documentCollaborationSessions?: EntryDocumentCollabSession[];
    documentCollaborationFieldStates?: EntryDocumentCollabState[];
    fieldlabel?: (fieldName: string) => string;
    localelabel?: (locale: string) => string;
    fieldhealthtone?: (fieldName: string) => "outline" | "secondary" | "default";
    fieldhealthlabel?: (fieldName: string) => string;
    runtimeRecoveredLocally?: (fieldName: string) => boolean;
    sessionScopeLabel?: (session: EntryDocumentCollabSession) => string;
    sessionActivityLabel?: (session: EntryDocumentCollabSession) => string;
    fieldStateScopeLabel?: (state: EntryDocumentCollabState) => string;
    fieldStateLabel?: (state: EntryDocumentCollabState) => string;
    onopenfieldstate?: (fieldName: string) => void;
    entryCollaborators?: PresenceUser[];
    collaboratorInitials?: (user: PresenceUser) => string;
    collaboratorActivityLabel?: (user: PresenceUser) => string;
    collaboratorScopeLabel?: (user: PresenceUser) => string;
    activePresenceDocumentField?: { name: string; label: string } | null;
    activeDocumentScopeLabel?: string;
    activeDocumentSessionCollaborators?: PresenceUser[];
    activeDocumentSessionCoordinationHint?: string | null;
    activeDocumentRuntimeTone?: "outline" | "secondary" | "default";
    activeDocumentRuntimeLabel?: string;
    activeDocumentRuntimeMessage?: string;
    activeDocumentSessionState?: DocumentSessionState | null;
    activeDocumentPendingState?: DocumentSessionState | null;
    activeDocumentFieldHealthTone?: "outline" | "secondary" | "default";
    activeDocumentFieldHealthLabel?: string;
    activeDocumentFieldHealthMessage?: string;
    activeDocumentFieldCheckpointSeq?: number;
    activeDocumentFieldHasCheckpoint?: boolean;
    activeDocumentFieldRecoveryAvailable?: boolean;
    activeDocumentFieldRecoveryRecommended?: boolean;
    activeDocumentFieldRecoveryMessage?: string;
    activeDocumentFieldAheadOfSaved?: boolean;
    activeDocumentFieldLocalDraftDiffers?: boolean;
    activeDocumentFieldUsesFallback?: boolean;
    activeDocumentFieldSessionCount?: number;
    activeReviewerCount?: number;
    activeCompareCount?: number;
    activeSourceCount?: number;
    activeDocumentSessionUpdatedLabel?: string;
    activeDocumentSessionLoading?: boolean;
    activeDocumentSessionSyncing?: boolean;
    canEditCurrentEntry?: boolean;
    hasLiveBaseline?: boolean;
    liveCompareLoading?: boolean;
    onrequestshareddraftreset?: () => void;
    oninspectpersisteddraft?: () => void;
    oncomparetolive?: () => void;
    onacceptremotedraft?: () => void;
    ondismissremotedraft?: () => void;
  } = $props();
</script>

<Card.Root>
  <Card.Header>
    <Card.Title class="text-sm">Live Collaboration</Card.Title>
  </Card.Header>
  <Card.Content class="space-y-3 text-xs text-muted-foreground">
    {#if documentCollaboration}
      <div class="rounded-md border bg-muted/20 px-3 py-3">
        <div class="flex flex-wrap items-center gap-2">
          <p class="font-medium text-foreground">Document collaboration</p>
          <Badge variant={documentCollaboration.enabled ? "default" : "outline"}>
            {documentCollaboration.enabled ? "Enabled" : "Unavailable"}
          </Badge>
          {#if documentCollaboration.crdt_enabled}
            <Badge variant="default">CRDT</Badge>
          {/if}
          {#if documentCollaboration.transport}
            <Badge variant="outline">{documentCollaboration.transport}</Badge>
          {/if}
          <Badge variant={documentCollaboration.realtime_enabled ? "secondary" : "outline"}>
            {documentCollaboration.realtime_enabled ? "Realtime on" : "Realtime off"}
          </Badge>
          <Badge variant={documentCollaboration.presence_enabled ? "secondary" : "outline"}>
            {documentCollaboration.presence_enabled ? "Presence on" : "Presence off"}
          </Badge>
        </div>
        <p class="mt-2 leading-5">
          {documentCollaboration.document_fields.length} document field{documentCollaboration.document_fields.length === 1 ? "" : "s"} ready for shared editing.
          {#if documentCollaboration.active_session_count > 0}
            {" "}{documentCollaboration.active_session_count} live session{documentCollaboration.active_session_count === 1 ? "" : "s"} currently observed.
          {/if}
        </p>
        <p class="mt-2 text-[11px] text-foreground/80">{documentCollaborationModesLabel}</p>
        <p class="mt-2 text-[11px] leading-5 text-foreground/80">
          {documentCollaboration.crdt_enabled
            ? documentCollaboration.fallback_available
              ? "Eligible document fields use the live CRDT runtime first and fall back to persisted shared drafts if realtime transport degrades."
              : "Eligible document fields use the live CRDT runtime for shared editing."
            : "Document collaboration currently relies on persisted shared drafts and presence."}
        </p>
        <div class="mt-3 flex flex-wrap items-center gap-2">
          <Badge variant="outline">
            {documentCollaboration.document_fields.length} field{documentCollaboration.document_fields.length === 1 ? "" : "s"}
          </Badge>
          <Badge variant="outline">
            {documentCollaboration.active_session_count} active session{documentCollaboration.active_session_count === 1 ? "" : "s"}
          </Badge>
          {#if documentCollaboration.persisted_state_count > 0}
            <Badge variant="outline">
              {documentCollaboration.persisted_state_count} shared draft{documentCollaboration.persisted_state_count === 1 ? "" : "s"}
            </Badge>
          {/if}
          {#if documentCollaboration.diverged_field_count > 0}
            <Badge variant="secondary">
              {documentCollaboration.diverged_field_count} ahead of saved entry
            </Badge>
          {/if}
          {#if documentCollaboration.shared_session_count > 0}
            <Badge variant="outline">
              {documentCollaboration.shared_session_count} shared session{documentCollaboration.shared_session_count === 1 ? "" : "s"}
            </Badge>
          {/if}
          {#if documentCollaboration.healthy_field_count > 0}
            <Badge variant="default">
              {documentCollaboration.healthy_field_count} healthy
            </Badge>
          {/if}
          {#if documentCollaboration.pending_field_count > 0}
            <Badge variant="outline">
              {documentCollaboration.pending_field_count} pending checkpoint
            </Badge>
          {/if}
          {#if documentCollaboration.stale_field_count > 0}
            <Badge variant="secondary">
              {documentCollaboration.stale_field_count} stale
            </Badge>
          {/if}
          {#if documentCollaboration.degraded_field_count > 0}
            <Badge variant="secondary">
              {documentCollaboration.degraded_field_count} degraded
            </Badge>
          {/if}
        </div>
        {#if documentCollaboration.document_fields.length > 0}
          <div class="mt-3 space-y-2">
            <p class="font-medium text-foreground">CRDT field health</p>
            {#each documentCollaboration.document_fields.slice(0, 4) as field}
              <div class="rounded-md border bg-background px-3 py-2">
                <div class="flex flex-wrap items-center justify-between gap-2">
                  <p class="font-medium text-foreground">
                    {fieldlabel?.(field.field_name) ?? field.field_name}
                    {#if field.locale?.trim()}
                      · {localelabel?.(field.locale) ?? field.locale}
                    {:else if !field.localizable}
                      · Shared
                    {/if}
                  </p>
                  <div class="flex flex-wrap items-center gap-2">
                    <Badge variant={fieldhealthtone?.(field.field_name) ?? "outline"}>
                      {fieldhealthlabel?.(field.field_name) ?? "Unknown"}
                    </Badge>
                    {#if field.has_active_session}
                      <Badge variant="outline">
                        {field.participant_count ?? 0} active
                      </Badge>
                    {/if}
                  </div>
                </div>
                {#if field.health_message}
                  <p class="mt-1 text-[11px] text-muted-foreground">{field.health_message}</p>
                {/if}
                <div class="mt-2 flex flex-wrap items-center gap-2">
                  {#if field.checkpoint_updated_at}
                    <Badge variant="outline" class="text-[10px]">
                      Checkpoint {field.checkpoint_last_seq ?? 0}
                    </Badge>
                  {/if}
                  {#if field.persisted_state_updated_at}
                    <Badge variant="outline" class="text-[10px]">
                      Shared draft v{field.persisted_state_version ?? 0}
                    </Badge>
                  {/if}
                  {#if field.recovery_available}
                    <Badge variant={field.recovery_recommended ? "secondary" : "outline"} class="text-[10px]">
                      {field.recovery_recommended ? "Recovery recommended" : "Recovery available"}
                    </Badge>
                  {/if}
                  {#if runtimeRecoveredLocally?.(field.field_name)}
                    <Badge variant="secondary" class="text-[10px]">
                      Local recovery restored
                    </Badge>
                  {/if}
                  {#if field.last_activity_at}
                    <Badge variant="outline" class="text-[10px]">
                      Active {new Date(field.last_activity_at).toLocaleTimeString()}
                    </Badge>
                  {/if}
                </div>
                {#if field.recovery_message}
                  <p class="mt-2 text-[11px] text-muted-foreground">{field.recovery_message}</p>
                {/if}
              </div>
            {/each}
            {#if documentCollaboration.document_fields.length > 4}
              <p class="text-[11px]">
                +{documentCollaboration.document_fields.length - 4} more document field{documentCollaboration.document_fields.length - 4 === 1 ? "" : "s"} with CRDT health details.
              </p>
            {/if}
          </div>
        {/if}
        {#if documentCollaborationSessions.length > 0}
          <div class="mt-3 space-y-2">
            {#each documentCollaborationSessions.slice(0, 4) as session}
              <div class="rounded-md border bg-background px-3 py-2">
                <div class="flex flex-wrap items-center justify-between gap-2">
                  <p class="font-medium text-foreground">{sessionScopeLabel?.(session) ?? session.field_name}</p>
                  <Badge variant="outline">
                    {session.participant_count} active
                  </Badge>
                </div>
                <p class="mt-1 text-[11px]">
                  {sessionActivityLabel?.(session) ?? "Active session"}
                  {#if session.workspace?.trim()}
                    {" "}· {session.workspace}
                  {/if}
                </p>
              </div>
            {/each}
            {#if documentCollaborationSessions.length > 4}
              <p class="text-[11px]">
                +{documentCollaborationSessions.length - 4} more live document session{documentCollaborationSessions.length - 4 === 1 ? "" : "s"} on this entry.
              </p>
            {/if}
          </div>
        {/if}
        {#if documentCollaborationFieldStates.length > 0}
          <div class="mt-3 space-y-2">
            <p class="font-medium text-foreground">Shared draft states</p>
            {#each documentCollaborationFieldStates.slice(0, 4) as state}
              <button
                type="button"
                class="w-full rounded-md border bg-background px-3 py-2 text-left transition-colors hover:bg-muted/40"
                onclick={() => onopenfieldstate?.(state.field_name)}
              >
                <div class="flex flex-wrap items-center justify-between gap-2">
                  <p class="font-medium text-foreground">{fieldStateScopeLabel?.(state) ?? state.field_name}</p>
                  <div class="flex flex-wrap items-center gap-2">
                    <Badge variant="outline">v{state.version}</Badge>
                    {#if state.diverged_from_entry}
                      <Badge variant="secondary">Ahead of saved</Badge>
                    {/if}
                  </div>
                </div>
                <p class="mt-1 text-[11px] text-muted-foreground">
                  {fieldStateLabel?.(state) ?? "Shared draft"} · {new Date(state.updated_at).toLocaleString()}
                </p>
              </button>
            {/each}
            {#if documentCollaborationFieldStates.length > 4}
              <p class="text-[11px]">
                +{documentCollaborationFieldStates.length - 4} more shared draft state{documentCollaborationFieldStates.length - 4 === 1 ? "" : "s"} on this entry.
              </p>
            {/if}
          </div>
        {/if}
      </div>
    {/if}
    <div class="flex items-center justify-between gap-3">
      <span>Entry presence</span>
      <Badge variant="outline">
        {entryCollaborators.length + 1} active
      </Badge>
    </div>
    {#if activePresenceDocumentField}
      <div class="rounded-md border bg-muted/20 px-3 py-3">
        <div class="flex flex-wrap items-center gap-2">
          <p class="font-medium text-foreground">Current document session</p>
          <Badge variant="secondary">{activePresenceDocumentField.label}</Badge>
          <Badge variant="outline">{activeDocumentScopeLabel}</Badge>
        </div>
        <p class="mt-2 leading-5">
          {#if activeDocumentSessionCollaborators.length === 0}
            You’re alone in this document session right now.
          {:else}
            {activeDocumentSessionCollaborators[0].name}
            {#if activeDocumentSessionCollaborators.length > 1}
              {" "}and {activeDocumentSessionCollaborators.length - 1} other collaborator{activeDocumentSessionCollaborators.length - 1 === 1 ? "" : "s"}
            {/if}
            {" "}are here with you.
          {/if}
        </p>
        {#if activeDocumentSessionCoordinationHint}
          <p class="mt-2 text-[11px] text-foreground/80">{activeDocumentSessionCoordinationHint}</p>
        {/if}
        <div class="mt-3 flex flex-wrap items-center gap-2">
          {#if activeDocumentRuntimeLabel}
            <Badge variant={activeDocumentRuntimeTone}>
              {activeDocumentRuntimeLabel}
            </Badge>
          {/if}
          {#if activePresenceDocumentField && runtimeRecoveredLocally?.(activePresenceDocumentField.name)}
            <Badge variant="secondary">
              Local recovery restored
            </Badge>
          {/if}
          {#if activeDocumentFieldHealthLabel}
            <Badge variant={activeDocumentFieldHealthTone}>
              {activeDocumentFieldHealthLabel}
            </Badge>
          {/if}
          {#if activeDocumentSessionState}
            <Badge variant="outline">
              Shared draft v{activeDocumentSessionState.version}
            </Badge>
          {/if}
          {#if activeDocumentPendingState}
            <Badge variant="secondary">Remote update waiting</Badge>
          {/if}
          {#if activeDocumentFieldSessionCount > 0}
            <Badge variant="outline">
              {activeDocumentFieldSessionCount} live session{activeDocumentFieldSessionCount === 1 ? "" : "s"}
            </Badge>
          {/if}
          {#if activeReviewerCount > 0}
            <Badge variant="secondary">
              {activeReviewerCount} reviewing
            </Badge>
          {/if}
          {#if activeCompareCount > 0}
            <Badge variant="outline">
              {activeCompareCount} comparing
            </Badge>
          {/if}
          {#if activeSourceCount > 0}
            <Badge variant="outline">
              {activeSourceCount} in source
            </Badge>
          {/if}
          {#if activeDocumentFieldHasCheckpoint}
            <Badge variant="outline">
              Checkpoint {activeDocumentFieldCheckpointSeq}
            </Badge>
          {/if}
          {#if activeDocumentFieldRecoveryAvailable}
            <Badge variant={activeDocumentFieldRecoveryRecommended ? "secondary" : "outline"}>
              {activeDocumentFieldRecoveryRecommended ? "Recovery recommended" : "Recovery available"}
            </Badge>
          {/if}
        </div>
        {#if activeDocumentFieldHealthMessage}
          <p class="mt-2 text-[11px] text-foreground/80">
            {activeDocumentFieldHealthMessage}
          </p>
        {/if}
        {#if activeDocumentFieldRecoveryMessage}
          <p class="mt-2 text-[11px] text-foreground/80">
            {activeDocumentFieldRecoveryMessage}
          </p>
        {/if}
        {#if activeDocumentSessionState}
          <p class="mt-3 text-[11px] text-foreground/80">
            {activeDocumentSessionUpdatedLabel}
          </p>
          {#if activeDocumentRuntimeMessage}
            <p class="mt-2 text-[11px] leading-5 text-foreground/80">
              {activeDocumentRuntimeMessage}
            </p>
          {/if}
          <div class="mt-2 flex flex-wrap items-center gap-2">
            {#if activeDocumentFieldAheadOfSaved}
              <Badge variant="secondary">Ahead of saved entry</Badge>
            {/if}
            {#if activeDocumentFieldLocalDraftDiffers}
              <Badge variant="outline">Local draft differs</Badge>
            {/if}
            <Button
              size="sm"
              variant="ghost"
              class="h-7 px-2 text-xs"
              onclick={() => onrequestshareddraftreset?.()}
              disabled={!canEditCurrentEntry || activeDocumentSessionSyncing}
            >
              Reset to saved entry
            </Button>
            {#if activeDocumentFieldRecoveryAvailable && activeDocumentFieldUsesFallback}
              <Button
                size="sm"
                variant="ghost"
                class="h-7 px-2 text-xs"
                onclick={() => oninspectpersisteddraft?.()}
                disabled={activeDocumentSessionLoading}
              >
                Inspect persisted draft
              </Button>
            {/if}
          </div>
        {/if}
        {#if activeDocumentFieldRecoveryAvailable && !activeDocumentPendingState}
          <div class="mt-3 rounded-md border border-dashed bg-background px-3 py-3">
            <p class="font-medium text-foreground">
              {activeDocumentFieldRecoveryRecommended ? "Persisted shared draft recovery is recommended here." : "Persisted shared draft recovery is available here."}
            </p>
            <p class="mt-1 text-[11px] leading-5 text-muted-foreground">
              {activeDocumentFieldRecoveryMessage}
            </p>
            <div class="mt-3 flex flex-wrap items-center gap-2">
              <Button
                size="sm"
                variant="outline"
                onclick={() => oninspectpersisteddraft?.()}
                disabled={activeDocumentSessionLoading}
              >
                {#if activeDocumentSessionLoading}
                  <Loader2 class="mr-2 size-3.5 animate-spin" />
                {/if}
                Check persisted draft
              </Button>
              {#if hasLiveBaseline}
                <Button
                  size="sm"
                  variant="ghost"
                  onclick={() => oncomparetolive?.()}
                  disabled={liveCompareLoading}
                >
                  Compare to live
                </Button>
              {/if}
            </div>
          </div>
        {/if}
        {#if activeDocumentPendingState}
          <div class="mt-3 rounded-md border border-dashed bg-background px-3 py-3">
            <p class="font-medium text-foreground">A newer shared draft is waiting for this session.</p>
            <div class="mt-3 flex flex-wrap items-center gap-2">
              <Button size="sm" variant="outline" onclick={() => onacceptremotedraft?.()}>
                Load shared draft
              </Button>
              <Button size="sm" variant="ghost" onclick={() => ondismissremotedraft?.()}>
                Keep local draft
              </Button>
              <Button
                size="sm"
                variant="ghost"
                onclick={() => onrequestshareddraftreset?.()}
                disabled={!canEditCurrentEntry || activeDocumentSessionSyncing}
              >
                Reset to saved entry
              </Button>
            </div>
          </div>
        {/if}
      </div>
    {/if}
    {#if entryCollaborators.length === 0}
      <p>You’re the only active editor on this entry right now.</p>
    {:else}
      <div class="space-y-2">
        {#each entryCollaborators.slice(0, 4) as collaborator}
          <div class="flex items-center gap-2 rounded-md border bg-background px-3 py-2">
            <Avatar.Root class="size-6">
              <Avatar.Fallback class="text-[10px]">{collaboratorInitials?.(collaborator) ?? "?"}</Avatar.Fallback>
            </Avatar.Root>
            <div class="min-w-0 flex-1">
              <p class="truncate font-medium text-foreground">{collaborator.name}</p>
              <p class="truncate text-[11px]">
                {collaboratorActivityLabel?.(collaborator) ?? "Active"} · {collaboratorScopeLabel?.(collaborator) || collaborator.location_label}
              </p>
            </div>
          </div>
        {/each}
        {#if entryCollaborators.length > 4}
          <p>+{entryCollaborators.length - 4} more active collaborator{entryCollaborators.length - 4 === 1 ? "" : "s"} on this entry.</p>
        {/if}
      </div>
    {/if}
  </Card.Content>
</Card.Root>
