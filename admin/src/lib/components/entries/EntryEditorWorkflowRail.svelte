<script lang="ts">
  import { Badge } from "$lib/components/ui/badge";
  import { Button } from "$lib/components/ui/button";
  import * as Card from "$lib/components/ui/card";
  import { Separator } from "$lib/components/ui/separator";
  import ReviewThreadsPanel from "$lib/components/entries/ReviewThreadsPanel.svelte";
  import { AlertCircle, Check, Copy, Loader2, Sparkles } from "@lucide/svelte";
  import type { PresenceUser } from "$lib/api/collaboration";
  import type {
    Entry,
    EntryReviewState,
    ReviewThread,
    ReviewThreadAnchor,
    ReviewThreadTargetSummary,
  } from "$lib/api/content";
  import type { CollectionField } from "$lib/api/spaces";

  let {
    collectionName = "",
    entryId = "",
    entry = null,
    visibleFields = [],
    activeLocale = "",
    disabled = false,
    reloadKey = 0,
    reviewPolicy = "optional",
    focusedFieldName = "",
    focusedThreadId = "",
    entryCollaborators = [],
    focusedFieldCollaborators = [],
    focusedThreadCollaborators = [],
    preferredThreadFilter = "all",
    selectionAnchor = null,
    onclearselectionanchor,
    onthreadfocus,
    canapplysuggestion,
    onapplysuggestion,
    onapplyandresolve,
    onresolvereviewthread,
    onreopenreviewthread,
    onrejectreviewsuggestion,
    onmarksuggestionpending,
    onthreadschange,
    onthreadsloaded,
    reviewStateLoading = false,
    reviewStateVariant = "outline",
    reviewStateLabel = "",
    workflowProfile = "",
    effectiveEntryLockingMode = "",
    reviewPolicyRequired = false,
    selfApprovalDisallowed = false,
    reviewAssignmentRequired = false,
    translationCompletionPolicy = "optional",
    reviewState = null,
    approvalCapableReviewerCount = 0,
    approvalProgressLabel = "",
    openReviewThreadCount = 0,
    liveState = "",
    hasLiveBaseline = false,
    status = "",
    canReviewEntries = false,
    canApproveEntries = false,
    reviewParticipantsLoading = false,
    reviewAssigneesMutating = false,
    reviewStateMutating = false,
    requiredApprovalCount = 1,
    remainingApprovals = 0,
    openreviewerdialog,
    openreviewdecisiondialog,
    latestChangesRequestedDecision = null,
    openReviewTargets = [],
    reviewTargetMatchesCurrentLocale,
    reviewTargetScopeLabel,
    reviewTargetLocaleLabel,
    reviewTargetAnchorLabel,
    reviewTargetSuggestionLabel,
    reviewTargetAnchorQuote,
    focusreviewtarget,
    reviewGateMessage = "",
    selfApprovalBlocked = false,
    currentUserAssignedReviewer = false,
    currentUserApprovedReview = false,
    appliedSuggestionBlockerCount = 0,
    primaryReviewBlocker = null,
    nextApplicableSuggestionThread = null,
    canResolveReviewThreads = false,
    onapplynextreviewsuggestion,
    onopendrafttolivecompare,
    reviewFocusFields = [],
    generalOpenThreadCount = 0,
    fieldOpenThreadCount,
    openfieldreview,
    clearfieldreviewfocus,
  }: {
    collectionName?: string;
    entryId?: string;
    entry?: Entry | null;
    visibleFields?: CollectionField[];
    activeLocale?: string;
    disabled?: boolean;
    reloadKey?: number;
    reviewPolicy?: string;
    focusedFieldName?: string;
    focusedThreadId?: string;
    entryCollaborators?: PresenceUser[];
    focusedFieldCollaborators?: PresenceUser[];
    focusedThreadCollaborators?: PresenceUser[];
    preferredThreadFilter?: "all" | "pending_suggestions" | "applied_suggestions" | "comments";
    selectionAnchor?: { field_name: string; locale?: string; anchor: ReviewThreadAnchor } | null;
    onclearselectionanchor?: () => void;
    onthreadfocus?: (thread: ReviewThread) => void;
    canapplysuggestion?: (thread: ReviewThread) => boolean;
    onapplysuggestion?: (thread: ReviewThread) => void;
    onapplyandresolve?: (thread: ReviewThread) => void;
    onresolvereviewthread?: (threadId: string) => void;
    onreopenreviewthread?: (threadId: string) => void;
    onrejectreviewsuggestion?: (threadId: string) => void;
    onmarksuggestionpending?: (threadId: string) => void;
    onthreadschange?: () => void;
    onthreadsloaded?: (threads: ReviewThread[]) => void;
    reviewStateLoading?: boolean;
    reviewStateVariant?: "default" | "secondary" | "outline";
    reviewStateLabel?: string;
    workflowProfile?: string;
    effectiveEntryLockingMode?: string;
    reviewPolicyRequired?: boolean;
    selfApprovalDisallowed?: boolean;
    reviewAssignmentRequired?: boolean;
    translationCompletionPolicy?: string;
    reviewState?: EntryReviewState | null;
    approvalCapableReviewerCount?: number;
    approvalProgressLabel?: string;
    openReviewThreadCount?: number;
    liveState?: string;
    hasLiveBaseline?: boolean;
    status?: string;
    canReviewEntries?: boolean;
    canApproveEntries?: boolean;
    reviewParticipantsLoading?: boolean;
    reviewAssigneesMutating?: boolean;
    reviewStateMutating?: boolean;
    requiredApprovalCount?: number;
    remainingApprovals?: number;
    openreviewerdialog?: () => void;
    openreviewdecisiondialog?: (status: EntryReviewState["status"]) => void;
    latestChangesRequestedDecision?: { note?: string | null } | null;
    openReviewTargets?: ReviewThreadTargetSummary[];
    reviewTargetMatchesCurrentLocale?: (target: ReviewThreadTargetSummary) => boolean;
    reviewTargetScopeLabel?: (target: ReviewThreadTargetSummary) => string;
    reviewTargetLocaleLabel?: (target: ReviewThreadTargetSummary) => string;
    reviewTargetAnchorLabel?: (target: ReviewThreadTargetSummary) => string | null;
    reviewTargetSuggestionLabel?: (target: ReviewThreadTargetSummary) => string | null;
    reviewTargetAnchorQuote?: (target: ReviewThreadTargetSummary) => string;
    focusreviewtarget?: (target: ReviewThreadTargetSummary) => void;
    reviewGateMessage?: string;
    selfApprovalBlocked?: boolean;
    currentUserAssignedReviewer?: boolean;
    currentUserApprovedReview?: boolean;
    appliedSuggestionBlockerCount?: number;
    primaryReviewBlocker?: ReviewThreadTargetSummary | null;
    nextApplicableSuggestionThread?: ReviewThread | null;
    canResolveReviewThreads?: boolean;
    onapplynextreviewsuggestion?: () => void;
    onopendrafttolivecompare?: () => void;
    reviewFocusFields?: CollectionField[];
    generalOpenThreadCount?: number;
    fieldOpenThreadCount?: (fieldName: string) => number;
    openfieldreview?: (fieldName: string) => void;
    clearfieldreviewfocus?: () => void;
  } = $props();

  let lockingLabel = $derived(
    effectiveEntryLockingMode === "lease_takeover"
      ? "Lease takeover"
      : effectiveEntryLockingMode === "soft_warning"
        ? "Soft warning"
        : "Hard lock",
  );

  let localeCompletionLabel = $derived(
    translationCompletionPolicy === "require_all_locales_live"
      ? "All locales live"
      : translationCompletionPolicy === "require_all_locales_present"
        ? "All locales present"
        : "Optional",
  );
</script>

<Card.Root>
  <Card.Header>
    <Card.Title class="text-sm">Workflow</Card.Title>
  </Card.Header>
  <Card.Content class="space-y-2 text-xs text-muted-foreground">
    <div class="flex items-center justify-between gap-3">
      <span>Review state</span>
      <div class="flex items-center gap-2">
        {#if reviewStateLoading}
          <Loader2 class="size-3 animate-spin" />
        {:else}
          <Badge variant={reviewStateVariant}>{reviewStateLabel}</Badge>
        {/if}
      </div>
    </div>
    <div class="flex justify-between">
      <span>Workflow profile</span>
      <span class="capitalize">{workflowProfile}</span>
    </div>
    <div class="flex justify-between">
      <span>Locking</span>
      <span>{lockingLabel}</span>
    </div>
    <div class="flex justify-between">
      <span>Review policy</span>
      <span>{reviewPolicyRequired ? "Required" : "Optional"}</span>
    </div>
    <div class="flex justify-between">
      <span>Self approval</span>
      <span>{selfApprovalDisallowed ? "Disallowed" : "Allowed"}</span>
    </div>
    <div class="flex justify-between">
      <span>Reviewer assignment</span>
      <span>{reviewAssignmentRequired ? "Required" : "Optional"}</span>
    </div>
    <div class="flex justify-between">
      <span>Locale completion</span>
      <span>{localeCompletionLabel}</span>
    </div>
    <div class="flex justify-between">
      <span>Assigned reviewers</span>
      <span>{reviewState?.assignees?.length ?? 0}</span>
    </div>
    <div class="flex justify-between">
      <span>Can approve</span>
      <span>{approvalCapableReviewerCount}</span>
    </div>
    <div class="flex justify-between">
      <span>Approvals</span>
      <span>{approvalProgressLabel}</span>
    </div>
    <div class="flex justify-between">
      <span>Open threads</span>
      <span>{openReviewThreadCount}</span>
    </div>
    <div class="flex justify-between">
      <span>Live state</span>
      <span>{liveState}</span>
    </div>
    <div class="flex justify-between">
      <span>Live baseline</span>
      <span>{hasLiveBaseline ? "Available" : "None"}</span>
    </div>
    <div class="flex justify-between">
      <span>Current status</span>
      <span>{status}</span>
    </div>
    <div class="flex justify-between">
      <span>Published at</span>
      <span>{entry?.published_at ? new Date(entry.published_at).toLocaleDateString() : "—"}</span>
    </div>
    <div class="flex justify-between">
      <span>Scheduled at</span>
      <span>{entry?.scheduled_at ? new Date(entry.scheduled_at).toLocaleDateString() : "—"}</span>
    </div>
    <Separator />
    <div class="flex justify-between">
      <span>ID</span>
      <span class="font-mono">{entry?.id.slice(0, 12) ?? "—"}</span>
    </div>
    <div class="flex justify-between">
      <span>Slug</span>
      <span>{entry?.slug || "—"}</span>
    </div>
    <div class="flex justify-between">
      <span>Version</span>
      <span>{entry?.current_version ?? "—"}</span>
    </div>
    <div class="flex justify-between">
      <span>Created</span>
      <span>{entry?.created_at ? new Date(entry.created_at).toLocaleDateString() : "—"}</span>
    </div>
    <div class="flex justify-between">
      <span>Updated</span>
      <span>{entry?.updated_at ? new Date(entry.updated_at).toLocaleDateString() : "—"}</span>
    </div>
    {#if reviewState?.requested_at}
      <div class="flex justify-between">
        <span>Requested</span>
        <span>{new Date(reviewState.requested_at).toLocaleDateString()}</span>
      </div>
    {/if}
    {#if reviewState?.approved_at}
      <div class="flex justify-between">
        <span>Approved</span>
        <span>{new Date(reviewState.approved_at).toLocaleDateString()}</span>
      </div>
    {/if}
    <Separator />
    {#if (reviewState?.assignees?.length ?? 0) > 0}
      <div class="flex flex-col gap-2">
        <span class="text-[11px] font-medium uppercase tracking-wide text-muted-foreground">
          Reviewers
        </span>
        <div class="flex flex-wrap gap-1.5">
          {#each reviewState?.assignees ?? [] as assignee}
            <Badge variant={assignee.is_current ? "default" : "outline"}>
              {assignee.name || assignee.email || assignee.user_id}
            </Badge>
          {/each}
        </div>
      </div>
    {/if}
    {#if (reviewState?.approvals?.length ?? 0) > 0}
      <div class="flex flex-col gap-2">
        <span class="text-[11px] font-medium uppercase tracking-wide text-muted-foreground">
          Approvals
        </span>
        <div class="flex flex-col gap-1.5">
          {#each reviewState?.approvals ?? [] as approval}
            <div class="flex items-center justify-between gap-3 rounded-md border px-2 py-1.5 text-[11px]">
              <div class="min-w-0">
                <p class="truncate font-medium text-foreground">
                  {approval.name || approval.email || approval.user_id}
                </p>
                <p class="truncate text-muted-foreground">
                  {approval.role || "Reviewer"}
                </p>
              </div>
              <div class="shrink-0 text-right text-muted-foreground">
                {#if approval.is_current}
                  <p>You</p>
                {/if}
                <p>{new Date(approval.approved_at).toLocaleDateString()}</p>
              </div>
            </div>
          {/each}
        </div>
      </div>
    {/if}
    <div class="flex flex-col gap-2">
      {#if canReviewEntries || canApproveEntries}
        <Button
          variant="outline"
          size="sm"
          class="w-full"
          onclick={() => openreviewerdialog?.()}
          disabled={reviewParticipantsLoading || reviewAssigneesMutating}
        >
          Manage reviewers
        </Button>
      {/if}
      {#if canReviewEntries && (reviewState?.status === "drafting" || reviewState?.status === "changes_requested" || !reviewState)}
        <Button
          variant="outline"
          size="sm"
          class="w-full"
          onclick={() => openreviewdecisiondialog?.("in_review")}
          disabled={reviewStateMutating || (reviewAssignmentRequired && ((reviewState?.assignees?.length ?? 0) === 0 || approvalCapableReviewerCount < requiredApprovalCount))}
        >
          Request review
        </Button>
      {/if}
      {#if canApproveEntries && reviewState?.status === "in_review"}
        <Button
          size="sm"
          class="w-full"
          onclick={() => openreviewdecisiondialog?.("approved")}
          disabled={reviewStateMutating || openReviewThreadCount > 0 || selfApprovalBlocked || currentUserApprovedReview || (reviewAssignmentRequired && !currentUserAssignedReviewer)}
        >
          {currentUserApprovedReview ? "Approval recorded" : "Approve"}
        </Button>
        <Button
          variant="outline"
          size="sm"
          class="w-full"
          onclick={() => openreviewdecisiondialog?.("changes_requested")}
          disabled={reviewStateMutating || (reviewAssignmentRequired && !currentUserAssignedReviewer)}
        >
          Request changes
        </Button>
      {/if}
      {#if canReviewEntries && reviewState?.status === "in_review"}
        <Button
          variant="ghost"
          size="sm"
          class="w-full"
          onclick={() => openreviewdecisiondialog?.("drafting")}
          disabled={reviewStateMutating}
        >
          Move back to drafting
        </Button>
      {/if}
    </div>
    {#if (reviewState?.decisions?.length ?? 0) > 0}
      <div class="flex flex-col gap-2">
        <span class="text-[11px] font-medium uppercase tracking-wide text-muted-foreground">
          Review timeline
        </span>
        <div class="flex max-h-72 flex-col gap-2 overflow-y-auto pr-1">
          {#each reviewState?.decisions ?? [] as decision}
            <div class="rounded-md border px-3 py-2 text-[11px]">
              <div class="flex items-start justify-between gap-3">
                <div class="min-w-0">
                  <div class="flex flex-wrap items-center gap-2">
                    <Badge variant={decision.to_status === "approved" ? "default" : decision.to_status === "changes_requested" ? "secondary" : "outline"} class="text-[10px]">
                      {decision.to_status === "in_review"
                        ? "Review requested"
                        : decision.to_status === "approved"
                          ? "Approved"
                          : decision.to_status === "changes_requested"
                            ? "Changes requested"
                            : "Moved to drafting"}
                    </Badge>
                    <span class="truncate font-medium text-foreground">
                      {decision.actor_name || decision.actor_user_id}
                    </span>
                  </div>
                  {#if decision.note}
                    <p class="mt-2 whitespace-pre-wrap leading-5 text-muted-foreground">
                      {decision.note}
                    </p>
                  {/if}
                </div>
                <div class="shrink-0 text-right text-[10px] text-muted-foreground">
                  <p>{new Date(decision.created_at).toLocaleDateString()}</p>
                  <p>{new Date(decision.created_at).toLocaleTimeString([], { hour: "numeric", minute: "2-digit" })}</p>
                </div>
              </div>
            </div>
          {/each}
        </div>
      </div>
    {/if}
    {#if reviewState?.status === "changes_requested" && latestChangesRequestedDecision?.note}
      <div class="rounded-md border border-orange-500/20 bg-orange-500/5 p-2 text-[11px] leading-5 text-muted-foreground">
        <span class="font-medium text-foreground">Latest requested changes:</span>
        <span class="ml-1">{latestChangesRequestedDecision.note}</span>
      </div>
    {/if}
    {#if openReviewTargets.length > 0}
      <div class="rounded-md border border-amber-500/20 bg-amber-500/5 p-3">
        <div class="flex items-center justify-between gap-3">
          <div>
            <p class="text-[11px] font-medium uppercase tracking-wide text-muted-foreground">
              Review blockers
            </p>
            <p class="mt-1 text-[11px] leading-5 text-muted-foreground">
              Resolve these threads before approval or live actions can continue.
            </p>
          </div>
          <Badge variant="secondary">
            {openReviewThreadCount} open
          </Badge>
        </div>
        <div class="mt-3 flex flex-col gap-2">
          {#each openReviewTargets as target}
            <button
              class={`flex items-start justify-between gap-3 rounded-md border px-3 py-2 text-left transition-colors hover:bg-background/70 ${reviewTargetMatchesCurrentLocale?.(target) ? "border-primary/30 bg-background/70" : "bg-background/40"}`}
              onclick={() => focusreviewtarget?.(target)}
            >
              <div class="min-w-0">
                <div class="flex flex-wrap items-center gap-2">
                  <span class="text-sm font-medium text-foreground">
                    {reviewTargetScopeLabel?.(target)}
                  </span>
                  <Badge variant={reviewTargetMatchesCurrentLocale?.(target) ? "default" : "outline"} class="text-[10px]">
                    {reviewTargetLocaleLabel?.(target)}
                  </Badge>
                  {#if reviewTargetAnchorLabel?.(target)}
                    <Badge variant="outline" class="text-[10px]">
                      {reviewTargetAnchorLabel?.(target)}
                    </Badge>
                  {/if}
                  {#if reviewTargetSuggestionLabel?.(target)}
                    <Badge variant="outline" class="text-[10px]">
                      {reviewTargetSuggestionLabel?.(target)}
                    </Badge>
                  {/if}
                </div>
                <p class="mt-1 text-[11px] leading-5 text-muted-foreground">
                  {target.count === 1 ? "1 open thread" : `${target.count} open threads`}
                </p>
                {#if reviewTargetAnchorQuote?.(target)}
                  <p class="mt-2 line-clamp-2 whitespace-pre-wrap text-[11px] leading-5 text-foreground/80">
                    "{reviewTargetAnchorQuote?.(target)}"
                  </p>
                {/if}
              </div>
              <Badge variant="outline" class="shrink-0 text-[10px]">
                Open
              </Badge>
            </button>
          {/each}
        </div>
      </div>
    {/if}
    {#if reviewGateMessage}
      <div class="rounded-md border border-amber-500/20 bg-amber-500/5 p-2 text-[11px] leading-5 text-muted-foreground">
        {reviewGateMessage}
      </div>
    {/if}
    {#if selfApprovalBlocked && canApproveEntries && reviewState?.status === "in_review"}
      <div class="rounded-md border border-amber-500/20 bg-amber-500/5 p-2 text-[11px] leading-5 text-muted-foreground">
        This collection disallows self-approval. Another reviewer must approve the latest changes before this entry can move forward.
      </div>
    {/if}
    {#if reviewAssignmentRequired && (reviewState?.status === "drafting" || reviewState?.status === "changes_requested") && (reviewState?.assignees?.length ?? 0) === 0}
      <div class="rounded-md border border-amber-500/20 bg-amber-500/5 p-2 text-[11px] leading-5 text-muted-foreground">
        This collection requires reviewer assignment before the entry can move into review.
      </div>
    {/if}
    {#if reviewAssignmentRequired && requiredApprovalCount > 1 && (reviewState?.status === "drafting" || reviewState?.status === "changes_requested") && approvalCapableReviewerCount < requiredApprovalCount}
      <div class="rounded-md border border-amber-500/20 bg-amber-500/5 p-2 text-[11px] leading-5 text-muted-foreground">
        This collection requires {requiredApprovalCount} approvals, but only {approvalCapableReviewerCount} assigned reviewer{approvalCapableReviewerCount === 1 ? "" : "s"} can approve. Assign more approvers before requesting review.
      </div>
    {/if}
    {#if reviewAssignmentRequired && canApproveEntries && reviewState?.status === "in_review" && !currentUserAssignedReviewer}
      <div class="rounded-md border border-amber-500/20 bg-amber-500/5 p-2 text-[11px] leading-5 text-muted-foreground">
        Only assigned reviewers can approve or request changes for this entry.
      </div>
    {/if}
    {#if canApproveEntries && reviewState?.status === "in_review" && currentUserApprovedReview}
      <div class="rounded-md border border-sky-500/20 bg-sky-500/5 p-2 text-[11px] leading-5 text-muted-foreground">
        Your approval has been recorded. This entry will move to approved once it reaches {requiredApprovalCount} total approval{requiredApprovalCount === 1 ? "" : "s"}.
      </div>
    {/if}
    {#if reviewState?.status === "changes_requested" || openReviewTargets.length > 0 || (hasLiveBaseline && canReviewEntries)}
      <div class="rounded-md border bg-muted/20 p-3">
        <div class="flex items-center justify-between gap-3">
          <div>
            <p class="text-[11px] font-medium uppercase tracking-wide text-muted-foreground">
              Review recovery
            </p>
            <p class="mt-1 text-[11px] leading-5 text-muted-foreground">
              Work through the requested feedback, compare against live content, and send the draft back for review when it is ready.
            </p>
          </div>
          {#if reviewState?.status === "changes_requested"}
            <Badge variant="secondary">Changes requested</Badge>
          {/if}
        </div>
        {#if appliedSuggestionBlockerCount > 0}
          <div class="mt-3 rounded-md border border-sky-500/20 bg-sky-500/5 p-2 text-[11px] leading-5 text-muted-foreground">
            {appliedSuggestionBlockerCount} suggestion{appliedSuggestionBlockerCount === 1 ? "" : "s"} already applied to the draft still belong to open review threads. Resolve or revisit them here before sending the entry forward.
          </div>
        {/if}
        <div class="mt-3 grid gap-2">
          {#if primaryReviewBlocker}
            <Button
              variant="outline"
              size="sm"
              class="w-full justify-start"
              onclick={() => focusreviewtarget?.(primaryReviewBlocker)}
            >
              <AlertCircle class="mr-2 size-3.5" />
              Open next blocker: {reviewTargetScopeLabel?.(primaryReviewBlocker)}
            </Button>
          {:else if openReviewThreadCount > 0}
            <Button
              variant="outline"
              size="sm"
              class="w-full justify-start"
              onclick={() => focusreviewtarget?.({ count: openReviewThreadCount })}
            >
              <AlertCircle class="mr-2 size-3.5" />
              Open review blockers
            </Button>
          {/if}
          {#if nextApplicableSuggestionThread}
            {#if canResolveReviewThreads}
              <Button
                variant="outline"
                size="sm"
                class="w-full justify-start"
                onclick={() => onapplyandresolve?.(nextApplicableSuggestionThread)}
              >
                <Check class="mr-2 size-3.5" />
                Apply + resolve
              </Button>
            {/if}
            <Button
              variant="outline"
              size="sm"
              class="w-full justify-start"
              onclick={() => onapplynextreviewsuggestion?.()}
            >
              <Sparkles class="mr-2 size-3.5" />
              Apply next suggestion
            </Button>
          {/if}
          {#if hasLiveBaseline}
            <Button
              variant="outline"
              size="sm"
              class="w-full justify-start"
              onclick={() => onopendrafttolivecompare?.()}
            >
              <Copy class="mr-2 size-3.5" />
              Compare current draft to live
            </Button>
          {/if}
          {#if canReviewEntries && reviewState?.status === "changes_requested" && openReviewThreadCount === 0}
            <Button
              size="sm"
              class="w-full justify-start"
              onclick={() => openreviewdecisiondialog?.("in_review")}
              disabled={reviewStateMutating || (reviewAssignmentRequired && ((reviewState?.assignees?.length ?? 0) === 0 || approvalCapableReviewerCount < requiredApprovalCount))}
            >
              <Check class="mr-2 size-3.5" />
              Request review again
            </Button>
          {/if}
        </div>
      </div>
    {/if}
    {#if reviewState?.status === "in_review" && requiredApprovalCount > 1}
      <div class="rounded-md border border-border/60 bg-muted/40 p-2 text-[11px] leading-5 text-muted-foreground">
        Approval progress: {approvalProgressLabel}
        {#if remainingApprovals > 0}
          . {remainingApprovals === 1 ? "One more approval is still required." : `${remainingApprovals} more approvals are still required.`}
        {/if}
      </div>
    {/if}
    {#if hasLiveBaseline}
      <Separator />
      <Button
        variant="outline"
        size="sm"
        class="w-full"
        onclick={() => onopendrafttolivecompare?.()}
      >
        <Copy class="mr-2 size-3" />
        Compare draft to live
      </Button>
    {/if}
  </Card.Content>
</Card.Root>

<Card.Root>
  <Card.Header>
    <Card.Title class="text-sm">Review Focus</Card.Title>
    <Card.Description>
      Jump between field-specific review conversations without leaving the editor canvas.
    </Card.Description>
  </Card.Header>
  <Card.Content class="space-y-3">
    <div class="flex flex-wrap items-center gap-2">
      <Button
        variant={focusedFieldName === "" ? "default" : "outline"}
        size="sm"
        onclick={() => clearfieldreviewfocus?.()}
      >
        Entry feedback
      </Button>
      {#if generalOpenThreadCount > 0}
        <Badge variant="secondary">{generalOpenThreadCount} open</Badge>
      {/if}
    </div>
    <div class="flex max-h-44 flex-wrap gap-2 overflow-y-auto pr-1">
      {#each reviewFocusFields as field}
        <Button
          variant={focusedFieldName === field.name ? "default" : "outline"}
          size="sm"
          class="h-7 text-[11px]"
          onclick={() => openfieldreview?.(field.name)}
        >
          {field.label || field.name}
          {#if fieldOpenThreadCount?.(field.name)}
            <Badge variant="secondary" class="ml-2 text-[10px]">
              {fieldOpenThreadCount?.(field.name)}
            </Badge>
          {/if}
        </Button>
      {/each}
    </div>
  </Card.Content>
</Card.Root>

<ReviewThreadsPanel
  {collectionName}
  {entryId}
  fields={visibleFields}
  {activeLocale}
  {disabled}
  {reloadKey}
  {reviewPolicy}
  focusedFieldName={focusedFieldName}
  focusedThreadId={focusedThreadId}
  {entryCollaborators}
  focusedFieldCollaborators={focusedFieldCollaborators}
  focusedThreadCollaborators={focusedThreadCollaborators}
  preferredThreadFilter={preferredThreadFilter}
  selectionAnchor={selectionAnchor}
  onclearselectionanchor={() => onclearselectionanchor?.()}
  onthreadfocus={(thread) => onthreadfocus?.(thread)}
  canapplysuggestion={canapplysuggestion}
  onapplysuggestion={(thread) => onapplysuggestion?.(thread)}
  onapplyandresolve={(thread) => onapplyandresolve?.(thread)}
  onresolvereviewthread={(threadId) => onresolvereviewthread?.(threadId)}
  onreopenreviewthread={(threadId) => onreopenreviewthread?.(threadId)}
  onrejectreviewsuggestion={(threadId) => onrejectreviewsuggestion?.(threadId)}
  onmarksuggestionpending={(threadId) => onmarksuggestionpending?.(threadId)}
  onthreadschange={() => onthreadschange?.()}
  onthreadsloaded={(threads) => onthreadsloaded?.(threads)}
/>
