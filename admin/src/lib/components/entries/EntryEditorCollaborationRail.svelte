<script lang="ts">
  import { Badge } from "$lib/components/ui/badge";
  import * as Card from "$lib/components/ui/card";
  import * as Avatar from "$lib/components/ui/avatar";
  import type { PresenceUser, DocumentSessionState } from "$lib/api/collaboration";
  import type {
    EntryDocumentCollaboration,
    EntryDocumentCollabSession,
    EntryDocumentCollabState,
  } from "$lib/api/content";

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
    <Card.Title class="text-sm">Activity</Card.Title>
  </Card.Header>
  <Card.Content class="space-y-4 text-xs text-muted-foreground">
    <div class="rounded-md border bg-muted/20 p-3">
      <div class="flex flex-wrap items-center gap-2">
        <Badge variant={documentCollaboration?.enabled ? "default" : "outline"}>
          {documentCollaboration?.enabled ? "Live editing available" : "Live editing unavailable"}
        </Badge>
        {#if documentCollaboration?.active_session_count}
          <Badge variant="outline">{documentCollaboration.active_session_count} active session{documentCollaboration.active_session_count === 1 ? "" : "s"}</Badge>
        {/if}
      </div>
      {#if documentCollaborationModesLabel}
        <p class="mt-2 leading-5">{documentCollaborationModesLabel}</p>
      {/if}
    </div>

    {#if activePresenceDocumentField}
      <div class="rounded-md border bg-background p-3">
        <div class="flex flex-wrap items-center gap-2">
          <p class="font-medium text-foreground">{activePresenceDocumentField.label}</p>
          <Badge variant="outline">{activeDocumentScopeLabel}</Badge>
          {#if activeDocumentRuntimeLabel}
            <Badge variant={activeDocumentRuntimeTone}>{activeDocumentRuntimeLabel}</Badge>
          {/if}
        </div>
        {#if activeDocumentRuntimeMessage}
          <p class="mt-2 leading-5">{activeDocumentRuntimeMessage}</p>
        {/if}
        {#if activeDocumentSessionCoordinationHint}
          <p class="mt-2 text-[11px] leading-5 text-foreground/80">{activeDocumentSessionCoordinationHint}</p>
        {/if}
      </div>
    {/if}

    <div class="space-y-2">
      <div class="flex items-center justify-between gap-3">
        <p class="font-medium text-foreground">People here</p>
        <Badge variant="outline">{entryCollaborators.length}</Badge>
      </div>
      {#if entryCollaborators.length > 0}
        <div class="space-y-2">
          {#each entryCollaborators.slice(0, 6) as collaborator}
            <div class="flex items-center gap-3 rounded-md border bg-background px-3 py-2">
              <Avatar.Root class="size-7">
                <Avatar.Fallback class="text-[11px]">{collaboratorInitials?.(collaborator) ?? "?"}</Avatar.Fallback>
              </Avatar.Root>
              <div class="min-w-0 flex-1">
                <p class="truncate font-medium text-foreground">{collaborator.name}</p>
                <p class="truncate text-[11px] text-muted-foreground">
                  {[collaboratorScopeLabel?.(collaborator), collaboratorActivityLabel?.(collaborator)].filter(Boolean).join(" · ")}
                </p>
              </div>
            </div>
          {/each}
        </div>
      {:else}
        <div class="rounded-md border border-dashed px-3 py-4">
          No other collaborators are active on this entry right now.
        </div>
      {/if}
    </div>
  </Card.Content>
</Card.Root>
