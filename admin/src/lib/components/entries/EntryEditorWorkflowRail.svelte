<script lang="ts">
  import { Badge } from "$lib/components/ui/badge";
  import { Button } from "$lib/components/ui/button";
  import * as Card from "$lib/components/ui/card";
  import { Separator } from "$lib/components/ui/separator";
  import ReviewThreadsPanel from "$lib/components/entries/ReviewThreadsPanel.svelte";
  import { AlertCircle, Check, Loader2, Sparkles } from "@lucide/svelte";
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

  let reviewStatus = $derived(reviewState?.status ?? "unreviewed");
  let reviewSummary = $derived.by(() => {
    const parts = [approvalProgressLabel || `${approvalCapableReviewerCount} reviewer${approvalCapableReviewerCount === 1 ? "" : "s"}`];
    if (openReviewThreadCount > 0) {
      parts.push(`${openReviewThreadCount} open thread${openReviewThreadCount === 1 ? "" : "s"}`);
    }
    if (remainingApprovals > 0) {
      parts.push(`${remainingApprovals} approval${remainingApprovals === 1 ? "" : "s"} left`);
    }
    return parts.filter(Boolean).join(" · ");
  });

  let canRequestReview = $derived(canReviewEntries && (reviewStatus === "unreviewed" || reviewStatus === "drafting" || reviewStatus === "changes_requested"));
  let canApproveReview = $derived(canApproveEntries && reviewStatus === "in_review");
  let canRequestChanges = $derived(canReviewEntries && reviewStatus === "in_review");
</script>

<Card.Root>
  <Card.Header>
    <Card.Title class="text-sm">Review</Card.Title>
  </Card.Header>
  <Card.Content class="space-y-4 text-xs text-muted-foreground">
    <div class="rounded-md border bg-muted/20 p-3">
      <div class="flex flex-wrap items-center gap-2">
        {#if reviewStateLoading}
          <Loader2 class="size-3 animate-spin" />
        {:else}
          <Badge variant={reviewStateVariant}>{reviewStateLabel || reviewStatus}</Badge>
        {/if}
        {#if approvalProgressLabel}
          <Badge variant="outline">{approvalProgressLabel}</Badge>
        {/if}
        <Badge variant="outline">{openReviewThreadCount} open</Badge>
      </div>
      {#if reviewSummary}
        <p class="mt-2 leading-5">{reviewSummary}</p>
      {/if}
      {#if latestChangesRequestedDecision?.note}
        <p class="mt-2 rounded-md border bg-background px-3 py-2 text-[11px] leading-5 text-foreground/80">
          {latestChangesRequestedDecision.note}
        </p>
      {/if}
    </div>

    <div class="grid gap-2">
      {#if canRequestReview}
        <Button size="sm" onclick={() => openreviewdecisiondialog?.("in_review")} disabled={reviewStateMutating}>
          <Sparkles class="mr-2 size-3.5" />
          Request review
        </Button>
      {/if}
      {#if canApproveReview}
        <Button size="sm" onclick={() => openreviewdecisiondialog?.("approved")} disabled={reviewStateMutating || selfApprovalBlocked || currentUserApprovedReview}>
          <Check class="mr-2 size-3.5" />
          Approve
        </Button>
      {/if}
      {#if canRequestChanges}
        <Button size="sm" variant="outline" onclick={() => openreviewdecisiondialog?.("changes_requested")} disabled={reviewStateMutating}>
          <AlertCircle class="mr-2 size-3.5" />
          Request changes
        </Button>
      {/if}
      {#if canReviewEntries || canApproveEntries}
        <Button
          size="sm"
          variant="outline"
          onclick={() => openreviewerdialog?.()}
          disabled={reviewParticipantsLoading || reviewAssigneesMutating}
        >
          Reviewers
        </Button>
      {/if}
      {#if nextApplicableSuggestionThread}
        <Button size="sm" variant="outline" onclick={() => onapplynextreviewsuggestion?.()}>
          Apply next suggestion
        </Button>
      {/if}
    </div>

    {#if reviewGateMessage}
      <div class="rounded-md border border-dashed px-3 py-3 leading-5">
        {reviewGateMessage}
      </div>
    {/if}

    {#if selectionAnchor?.anchor?.quote}
      <div class="rounded-md border bg-background px-3 py-3">
        <div class="flex items-center justify-between gap-3">
          <p class="font-medium text-foreground">Current selection</p>
          <Button size="sm" variant="ghost" class="h-7 px-2" onclick={() => onclearselectionanchor?.()}>
            Clear
          </Button>
        </div>
        <p class="mt-2 line-clamp-3 whitespace-pre-wrap leading-5">
          "{selectionAnchor.anchor.quote}"
        </p>
      </div>
    {/if}

    {#if primaryReviewBlocker}
      <div class="rounded-md border bg-background px-3 py-3">
        <div class="flex items-center gap-2">
          <Badge variant="secondary">Next blocker</Badge>
          {#if reviewTargetSuggestionLabel?.(primaryReviewBlocker)}
            <span>{reviewTargetSuggestionLabel(primaryReviewBlocker)}</span>
          {/if}
        </div>
        {#if reviewTargetAnchorQuote?.(primaryReviewBlocker)}
          <p class="mt-2 line-clamp-3 whitespace-pre-wrap leading-5 text-foreground/80">
            "{reviewTargetAnchorQuote(primaryReviewBlocker)}"
          </p>
        {/if}
        <div class="mt-3 flex flex-wrap gap-2">
          <Button size="sm" variant="outline" onclick={() => focusreviewtarget?.(primaryReviewBlocker)}>
            Open blocker
          </Button>
          {#if hasLiveBaseline}
            <Button size="sm" variant="ghost" onclick={() => onopendrafttolivecompare?.()}>
              Compare to published
            </Button>
          {/if}
        </div>
      </div>
    {/if}

    <div class="grid gap-2 text-[11px]">
      <div class="flex justify-between gap-3">
        <span>Workflow</span>
        <span class="capitalize">{workflowProfile || "editorial"}</span>
      </div>
      <div class="flex justify-between gap-3">
        <span>Review policy</span>
        <span>{reviewPolicyRequired ? "Required" : "Optional"}</span>
      </div>
      <div class="flex justify-between gap-3">
        <span>Assignments</span>
        <span>{reviewAssignmentRequired ? "Required" : "Optional"}</span>
      </div>
      <div class="flex justify-between gap-3">
        <span>Current state</span>
        <span>{status || liveState || "Draft"}</span>
      </div>
    </div>

    <Separator />

    <ReviewThreadsPanel
      {collectionName}
      {entryId}
      fields={visibleFields}
      activeLocale={activeLocale}
      {disabled}
      {reloadKey}
      reviewPolicy={reviewPolicy}
      focusedFieldName={focusedFieldName}
      focusedThreadId={focusedThreadId}
      entryCollaborators={entryCollaborators}
      focusedFieldCollaborators={focusedFieldCollaborators}
      focusedThreadCollaborators={focusedThreadCollaborators}
      preferredThreadFilter={preferredThreadFilter}
      selectionAnchor={selectionAnchor}
      onclearselectionanchor={onclearselectionanchor}
      onthreadfocus={onthreadfocus}
      canapplysuggestion={canapplysuggestion}
      onapplysuggestion={onapplysuggestion}
      onapplyandresolve={onapplyandresolve}
      onresolvereviewthread={onresolvereviewthread}
      onreopenreviewthread={onreopenreviewthread}
      onrejectreviewsuggestion={onrejectreviewsuggestion}
      onmarksuggestionpending={onmarksuggestionpending}
      onthreadschange={onthreadschange}
      onthreadsloaded={onthreadsloaded}
    />
  </Card.Content>
</Card.Root>
