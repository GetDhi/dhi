<script lang="ts">
  import { Badge } from "$lib/components/ui/badge";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Separator } from "$lib/components/ui/separator";
  import type { EntryDiff, EntryProposal, EntryProposalEvent } from "$lib/api/content";
  import { Check, FileDiff, FilePlus2, GitMerge, GitPullRequest, Loader2, RotateCcw, Send, ShieldAlert, XCircle } from "@lucide/svelte";

  let {
    proposalMode = "disabled",
    currentUserId = "",
    proposals = [],
    activeProposal = null,
    proposalDiff = null,
    proposalDiffError = "",
    proposalEvents = [],
    proposalEventsError = "",
    detailsLoading = false,
    busyAction = "",
    canCreateProposal = false,
    canEditMainEntry = false,
    canReviewProposals = false,
    canEditActiveProposal = false,
    canSubmitActiveProposal = false,
    canMergeActiveProposal = false,
    canRejectActiveProposal = false,
    canReopenActiveProposal = false,
    proposalDraftTitle = "",
    proposalDraftNote = "",
    proposalDraftDirty = false,
    onactivateentry,
    onselectproposal,
    onproposaltitlechange,
    onproposalnotechange,
    oncreateproposal,
    onsaveproposal,
    onsubmitproposal,
    onmergeproposal,
    onrejectproposal,
    onreopenproposal,
  }: {
    proposalMode?: "disabled" | "trusted_only" | "open";
    currentUserId?: string;
    proposals?: EntryProposal[];
    activeProposal?: EntryProposal | null;
    proposalDiff?: EntryDiff | null;
    proposalDiffError?: string;
    proposalEvents?: EntryProposalEvent[];
    proposalEventsError?: string;
    detailsLoading?: boolean;
    busyAction?: string;
    canCreateProposal?: boolean;
    canEditMainEntry?: boolean;
    canReviewProposals?: boolean;
    canEditActiveProposal?: boolean;
    canSubmitActiveProposal?: boolean;
    canMergeActiveProposal?: boolean;
    canRejectActiveProposal?: boolean;
    canReopenActiveProposal?: boolean;
    proposalDraftTitle?: string;
    proposalDraftNote?: string;
    proposalDraftDirty?: boolean;
    onactivateentry?: () => void;
    onselectproposal?: (proposalId: string) => void;
    onproposaltitlechange?: (value: string) => void;
    onproposalnotechange?: (value: string) => void;
    oncreateproposal?: (payload: { title: string; note: string }) => void | Promise<void>;
    onsaveproposal?: () => void | Promise<void>;
    onsubmitproposal?: () => void | Promise<void>;
    onmergeproposal?: () => void | Promise<void>;
    onrejectproposal?: (reason: string) => void | Promise<void>;
    onreopenproposal?: () => void | Promise<void>;
  } = $props();

  let showCreateForm = $state(false);
  let createTitle = $state("");
  let createNote = $state("");
  let showRejectForm = $state(false);
  let rejectReason = $state("");
  let mergeStrategy = $state<"squash_entry" | "squash_draft" | "suggestion">("squash_entry");

  const statusOrder: Record<string, number> = {
    submitted: 0,
    not_submitted: 1,
    rejected: 2,
    merged: 3,
  };

  let sortedProposals = $derived.by(() =>
    [...proposals].sort((left, right) => {
      const orderDelta = (statusOrder[left.status] ?? 9) - (statusOrder[right.status] ?? 9);
      if (orderDelta !== 0) return orderDelta;
      if (left.status === "submitted" && right.status === "submitted") {
        return new Date(left.updated_at).getTime() - new Date(right.updated_at).getTime();
      }
      return new Date(right.updated_at).getTime() - new Date(left.updated_at).getTime();
    }),
  );

  let counts = $derived.by(() => ({
    submitted: proposals.filter((proposal) => proposal.status === "submitted").length,
    notSubmitted: proposals.filter((proposal) => proposal.status === "not_submitted").length,
    rejected: proposals.filter((proposal) => proposal.status === "rejected").length,
    merged: proposals.filter((proposal) => proposal.status === "merged").length,
  }));

  let reviewQueue = $derived(sortedProposals.filter((proposal) => proposal.status === "submitted"));
  let workingQueue = $derived(
    sortedProposals.filter((proposal) => proposal.status === "not_submitted" || proposal.status === "rejected"),
  );
  let completedQueue = $derived(sortedProposals.filter((proposal) => proposal.status === "merged"));
  let activeProposalSummary = $derived.by(() => {
    if (!activeProposal) return null;
    switch (activeProposal.status) {
      case "not_submitted":
        return {
          title: "Proposal is still being prepared",
          body: canEditActiveProposal
            ? "Keep editing here until the change is ready, then submit it for review."
            : "This proposal is still in progress and can only be edited by its contributor.",
          tone: "muted",
        };
      case "submitted":
        return {
          title: "Proposal is waiting for review",
          body: canMergeActiveProposal || canRejectActiveProposal
            ? "Review the diff, then merge it into the main entry or send it back with guidance."
            : "This proposal has been submitted and is waiting for an editor decision.",
          tone: "info",
        };
      case "rejected":
        return {
          title: "Proposal was sent back",
          body: activeProposal.rejection_reason?.trim()
            ? activeProposal.rejection_reason
            : "This proposal needs another pass before it can be reviewed again.",
          tone: "warning",
        };
      case "merged":
        return {
          title: "Proposal was merged",
          body: (activeProposal.merged_entry_version ?? 0) > 0
            ? `Its changes are already part of main entry version ${activeProposal.merged_entry_version}.`
            : "Its changes are already part of the main entry.",
          tone: "success",
        };
      default:
        return null;
    }
  });

  let changedFields = $derived.by(() => {
    if (!proposalDiff) return [];
    const modified = Object.keys(proposalDiff.modified ?? {}).map((field) => ({ field, kind: "Modified" }));
    const added = Object.keys(proposalDiff.added ?? {}).map((field) => ({ field, kind: "Added" }));
    const removed = Object.keys(proposalDiff.removed ?? {}).map((field) => ({ field, kind: "Removed" }));
    return [...modified, ...added, ...removed];
  });
  let diffStats = $derived.by(() => ({
    added: Object.keys(proposalDiff?.added ?? {}).length,
    modified: Object.keys(proposalDiff?.modified ?? {}).length,
    removed: Object.keys(proposalDiff?.removed ?? {}).length,
  }));

  $effect(() => {
    if (!activeProposal) {
      showRejectForm = false;
      rejectReason = "";
    }
  });

  function statusLabel(status: string): string {
    switch (status) {
      case "not_submitted":
        return "Not submitted";
      case "submitted":
        return "Submitted";
      case "merged":
        return "Merged";
      case "rejected":
        return "Rejected";
      default:
        return status.replace(/_/g, " ");
    }
  }

  function statusVariant(status: string): "default" | "secondary" | "outline" {
    switch (status) {
      case "submitted":
        return "default";
      case "rejected":
        return "secondary";
      default:
        return "outline";
    }
  }

  function actorLabel(userId?: string): string {
    if (!userId) return "Collaborator";
    return userId === currentUserId ? "You" : "Collaborator";
  }

  function proposalCreatorLabel(proposal: EntryProposal): string {
    if (proposal.created_by === currentUserId) return "You";
    return proposal.created_by_name?.trim() || "Collaborator";
  }

  function proposalCardSummary(proposal: EntryProposal): string {
    if (proposal.status === "submitted") {
      return `Submitted ${formatDateTime(proposal.submitted_at ?? proposal.updated_at)}`;
    }
    if (proposal.status === "rejected" && proposal.rejection_reason) {
      return proposal.rejection_reason;
    }
    if (proposal.note?.trim()) {
      return proposal.note;
    }
    return `Updated ${formatDateTime(proposal.updated_at)}`;
  }

  function proposalUpdatedLabel(proposal: EntryProposal): string {
    if (proposal.status === "submitted") {
      return formatDateTime(proposal.submitted_at ?? proposal.updated_at);
    }
    return formatDateTime(proposal.updated_at);
  }

  function summaryCardToneClass(kind: "submitted" | "not_submitted" | "rejected" | "merged"): string {
    switch (kind) {
      case "submitted":
        return "border-sky-200/80 bg-sky-50/70";
      case "rejected":
        return "border-amber-200/80 bg-amber-50/70";
      case "merged":
        return "border-emerald-200/80 bg-emerald-50/70";
      default:
        return "border-border bg-background";
    }
  }

  function proposalCardClass(active: boolean): string {
    return active
      ? "border-primary/35 bg-primary/[0.04]"
      : "border-border bg-background hover:bg-muted/30";
  }

  function eventActorLabel(event: EntryProposalEvent): string {
    if (event.actor_user_id === currentUserId) return "You";
    return event.actor_name?.trim() || actorLabel(event.actor_user_id);
  }

  function eventSummary(event: EntryProposalEvent): string {
    const actor = eventActorLabel(event);
    switch (event.to_status) {
      case "submitted":
        return `${actor} submitted this proposal`;
      case "merged":
        return `${actor} merged this proposal into the main entry`;
      case "rejected":
        return `${actor} rejected this proposal`;
      case "not_submitted":
        if (event.from_status === "rejected") {
          return `${actor} reopened this proposal for more edits`;
        }
        return `${actor} created or updated this proposal`;
      default:
        return actor;
    }
  }

  function createButtonLabel(): string {
    if (canReviewProposals && canEditMainEntry) return "Start a proposal";
    if (!canEditMainEntry) return "Start your proposal";
    return "Create proposal";
  }

  function formatDateTime(value?: string | null): string {
    if (!value) return "—";
    return new Date(value).toLocaleString();
  }

  async function createProposal() {
    if (!createTitle.trim()) return;
    await oncreateproposal?.({
      title: createTitle.trim(),
      note: createNote.trim(),
    });
    createTitle = "";
    createNote = "";
    showCreateForm = false;
  }

  async function rejectProposal() {
    await onrejectproposal?.(rejectReason.trim());
    rejectReason = "";
    showRejectForm = false;
  }

  let modeLabel = $derived(proposalMode === "open" ? "Open proposals" : proposalMode === "trusted_only" ? "Trusted proposals" : "Disabled");
  let queueHeadline = $derived(
    canReviewProposals
      ? "Review incoming proposal work without leaving the entry."
      : canEditMainEntry
        ? "Work on the main entry directly, or branch into a proposal when you want review."
        : "Read the main entry, then switch into your proposal workspace to prepare changes.",
  );
  let mergeChecks = $derived.by(() => [
    {
      label: activeProposal?.outdated ? "Proposal is behind the main entry" : "Proposal is based on the current entry version",
      passed: !activeProposal?.outdated,
    },
    {
      label: proposalDiffError ? "Diff could not be loaded" : "Changed fields are available for review",
      passed: !proposalDiffError,
    },
    {
      label: canMergeActiveProposal ? "Your role can merge this proposal" : "Merge permission is not available",
      passed: canMergeActiveProposal,
    },
  ]);
</script>

<div class="space-y-5">
  <section class="space-y-3">
    <div class="rounded-md border bg-muted/15 p-3">
      <div class="flex items-start justify-between gap-3">
        <div class="min-w-0">
          <div class="flex items-center gap-2">
            <GitPullRequest class="size-4 text-muted-foreground" />
            <h3 class="text-sm font-semibold text-foreground">Proposals</h3>
            <Badge variant="outline">{modeLabel}</Badge>
          </div>
          <p class="mt-2 text-xs leading-5 text-muted-foreground">{queueHeadline}</p>
        </div>
      </div>
      <div class="mt-3 grid grid-cols-4 divide-x rounded-md border bg-background text-center text-xs">
        <div class="px-2 py-2">
          <p class="font-semibold text-foreground">{counts.submitted}</p>
          <p class="mt-0.5 text-[10px] text-muted-foreground">review</p>
        </div>
        <div class="px-2 py-2">
          <p class="font-semibold text-foreground">{counts.notSubmitted}</p>
          <p class="mt-0.5 text-[10px] text-muted-foreground">draft</p>
        </div>
        <div class="px-2 py-2">
          <p class="font-semibold text-foreground">{counts.rejected}</p>
          <p class="mt-0.5 text-[10px] text-muted-foreground">sent back</p>
        </div>
        <div class="px-2 py-2">
          <p class="font-semibold text-foreground">{counts.merged}</p>
          <p class="mt-0.5 text-[10px] text-muted-foreground">merged</p>
        </div>
      </div>
    </div>

    <div class="flex items-center justify-between gap-3">
      <div>
        <h3 class="text-sm font-semibold text-foreground">Queue</h3>
        <p class="mt-1 text-xs leading-5 text-muted-foreground">Choose main or open a proposal workspace.</p>
      </div>
    </div>

    <button
      class={`flex w-full items-center justify-between rounded-lg border px-4 py-3 text-left transition-colors ${proposalCardClass(!activeProposal)}`}
      onclick={() => onactivateentry?.()}
    >
      <div class="space-y-1">
        <p class="text-sm font-medium text-foreground">Main entry</p>
        <p class="text-xs leading-5 text-muted-foreground">
          {canEditMainEntry ? "Canonical workspace and publishing controls." : "Read-only reference workspace for the current main entry."}
        </p>
      </div>
      {#if !activeProposal}
        <Badge variant="secondary">Current</Badge>
      {/if}
    </button>

    {#if !canEditMainEntry && !activeProposal}
      <div class="rounded-lg border border-dashed px-3 py-3 text-sm text-muted-foreground">
        You cannot edit the main entry directly. Start a proposal to prepare changes for review.
      </div>
    {/if}

    {#if reviewQueue.length > 0}
      <div class="space-y-2">
        <div class="flex items-center justify-between gap-3">
          <p class="text-xs font-medium text-muted-foreground">Review queue</p>
          <Badge variant={counts.submitted > 0 ? "default" : "outline"}>{counts.submitted}</Badge>
        </div>
        {#each reviewQueue as proposal}
          <button
            class={`flex w-full items-start justify-between gap-3 rounded-lg border px-4 py-3 text-left transition-colors ${proposalCardClass(activeProposal?.id === proposal.id)}`}
            onclick={() => onselectproposal?.(proposal.id)}
          >
            <div class="min-w-0 space-y-1">
              <div class="flex items-center gap-2">
                <p class="truncate text-sm font-medium text-foreground">{proposal.title}</p>
                {#if proposal.created_by === currentUserId}
                  <Badge variant="outline" class="text-[10px]">You</Badge>
                {/if}
              </div>
              <p class="truncate text-xs text-muted-foreground">
                {proposalCardSummary(proposal)}
              </p>
              <p class="truncate text-[11px] text-muted-foreground">
                {proposalCreatorLabel(proposal)} • {proposalUpdatedLabel(proposal)}
              </p>
            </div>
            <div class="shrink-0 space-y-2 text-right">
              <Badge variant={statusVariant(proposal.status)} class="text-[10px]">{statusLabel(proposal.status)}</Badge>
              {#if proposal.outdated}
                <p class="text-[11px] text-amber-700">Outdated</p>
              {/if}
            </div>
          </button>
        {/each}
      </div>
    {/if}

    {#if workingQueue.length > 0}
      <div class="space-y-2">
        <div class="flex items-center justify-between gap-3">
          <p class="text-xs font-medium text-muted-foreground">{canReviewProposals ? "In progress" : "Your working set"}</p>
          <Badge variant="outline">{workingQueue.length}</Badge>
        </div>
        {#each workingQueue as proposal}
          <button
            class={`flex w-full items-start justify-between gap-3 rounded-lg border px-4 py-3 text-left transition-colors ${proposalCardClass(activeProposal?.id === proposal.id)}`}
            onclick={() => onselectproposal?.(proposal.id)}
          >
            <div class="min-w-0 space-y-1">
              <div class="flex items-center gap-2">
                <p class="truncate text-sm font-medium text-foreground">{proposal.title}</p>
                {#if proposal.created_by === currentUserId}
                  <Badge variant="outline" class="text-[10px]">You</Badge>
                {/if}
              </div>
              <p class="line-clamp-2 text-xs leading-5 text-muted-foreground">{proposalCardSummary(proposal)}</p>
              <p class="truncate text-[11px] text-muted-foreground">{proposalCreatorLabel(proposal)} • {proposalUpdatedLabel(proposal)}</p>
            </div>
            <div class="shrink-0 space-y-2 text-right">
              <Badge variant={statusVariant(proposal.status)} class="text-[10px]">{statusLabel(proposal.status)}</Badge>
            </div>
          </button>
        {/each}
      </div>
    {/if}

    {#if completedQueue.length > 0}
      <div class="space-y-2">
        <div class="flex items-center justify-between gap-3">
          <p class="text-xs font-medium text-muted-foreground">Merged history</p>
          <Badge variant="outline">{completedQueue.length}</Badge>
        </div>
        {#each completedQueue as proposal}
          <button
            class={`flex w-full items-start justify-between gap-3 rounded-lg border px-4 py-3 text-left transition-colors ${proposalCardClass(activeProposal?.id === proposal.id)}`}
            onclick={() => onselectproposal?.(proposal.id)}
          >
            <div class="min-w-0 space-y-1">
              <p class="truncate text-sm font-medium text-foreground">{proposal.title}</p>
              <p class="truncate text-xs text-muted-foreground">{proposalCardSummary(proposal)}</p>
            </div>
            <Badge variant={statusVariant(proposal.status)} class="text-[10px]">{statusLabel(proposal.status)}</Badge>
          </button>
        {/each}
      </div>
    {/if}

    {#if sortedProposals.length === 0}
      <div class="rounded-lg border border-dashed px-3 py-4 text-sm text-muted-foreground">
        No proposals yet for this entry.
      </div>
    {/if}

    {#if canCreateProposal}
      {#if showCreateForm}
        <div class="space-y-3 rounded-lg border bg-muted/10 p-3">
          <div class="space-y-2">
            <label class="text-sm font-medium" for="proposal-create-title">Proposal title</label>
            <Input id="proposal-create-title" value={createTitle} oninput={(event) => (createTitle = event.currentTarget.value)} placeholder="Summarize the change" />
          </div>
          <div class="space-y-2">
            <label class="text-sm font-medium" for="proposal-create-note">Note</label>
            <textarea
              id="proposal-create-note"
              class="min-h-[96px] w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
              value={createNote}
              oninput={(event) => (createNote = event.currentTarget.value)}
              placeholder="Optional context for reviewers"
            ></textarea>
          </div>
          <div class="flex items-center justify-end gap-2">
            <Button variant="outline" size="sm" onclick={() => { showCreateForm = false; createTitle = ""; createNote = ""; }} disabled={busyAction === "create"}>
              Cancel
            </Button>
            <Button size="sm" onclick={() => void createProposal()} disabled={!createTitle.trim() || busyAction === "create"}>
              {#if busyAction === "create"}
                <Loader2 class="mr-2 size-3.5 animate-spin" />
              {:else}
                <FilePlus2 class="mr-2 size-3.5" />
              {/if}
              Create proposal
            </Button>
          </div>
        </div>
      {:else}
        <Button variant="outline" class="w-full" onclick={() => (showCreateForm = true)}>
          <FilePlus2 class="mr-2 size-4" />
          {createButtonLabel()}
        </Button>
      {/if}
    {/if}
  </section>

  {#if activeProposal}
    <Separator />

    <section class="space-y-4">
      <div class="rounded-lg border bg-background p-4">
        <div class="flex items-start justify-between gap-3">
          <div class="min-w-0">
            <div class="flex flex-wrap items-center gap-2">
              <p class="text-sm font-semibold text-foreground">{activeProposal.title}</p>
              <Badge variant={statusVariant(activeProposal.status)}>{statusLabel(activeProposal.status)}</Badge>
              {#if activeProposal.outdated}
                <Badge variant="secondary">Outdated</Badge>
              {/if}
            </div>
            <p class="mt-2 text-xs leading-5 text-muted-foreground">
              {proposalCreatorLabel(activeProposal)} • Created {formatDateTime(activeProposal.created_at)}
            </p>
            {#if activeProposal.note}
              <p class="mt-3 text-sm leading-6 text-foreground">{activeProposal.note}</p>
            {:else}
              <p class="mt-3 text-sm text-muted-foreground">No proposal note yet.</p>
            {/if}
          </div>
          {#if detailsLoading}
            <Loader2 class="size-4 animate-spin text-muted-foreground" />
          {/if}
        </div>
      </div>

      <div class="rounded-md border bg-muted/10 p-3">
        <div class="flex items-center justify-between gap-3">
          <p class="flex items-center gap-2 text-sm font-medium text-foreground">
            <FileDiff class="size-4 text-muted-foreground" />
            Review checks
          </p>
          {#if proposalDiff}
            <Badge variant="outline" class="text-[10px]">
              +{diffStats.added} / ~{diffStats.modified} / -{diffStats.removed}
            </Badge>
          {/if}
        </div>
        <div class="mt-3 space-y-2">
          {#each mergeChecks as check}
            <div class="flex items-start gap-2 text-xs">
              {#if check.passed}
                <Check class="mt-0.5 size-3.5 shrink-0 text-foreground" />
              {:else}
                <ShieldAlert class="mt-0.5 size-3.5 shrink-0 text-muted-foreground" />
              {/if}
              <span class={check.passed ? "text-foreground" : "text-muted-foreground"}>{check.label}</span>
            </div>
          {/each}
        </div>
      </div>

      {#if activeProposalSummary}
        <div
          class={`rounded-lg border px-3 py-3 text-sm ${
            activeProposalSummary.tone === "warning"
              ? "border-amber-300/60 bg-amber-50/60 text-foreground dark:border-amber-800 dark:bg-amber-950/20"
              : activeProposalSummary.tone === "success"
                ? "border-emerald-300/60 bg-emerald-50/60 text-foreground dark:border-emerald-800 dark:bg-emerald-950/20"
                : activeProposalSummary.tone === "info"
                  ? "border-sky-300/60 bg-sky-50/60 text-foreground dark:border-sky-800 dark:bg-sky-950/20"
                  : "border-border bg-muted/20 text-foreground"
          }`}
        >
          <p class="font-medium">{activeProposalSummary.title}</p>
          <p class="mt-1 leading-6">{activeProposalSummary.body}</p>
        </div>
      {/if}

      {#if canEditActiveProposal}
        <div class="space-y-3">
          <div class="space-y-2">
            <label class="text-sm font-medium" for="active-proposal-title">Proposal title</label>
            <Input id="active-proposal-title" value={proposalDraftTitle} oninput={(event) => onproposaltitlechange?.(event.currentTarget.value)} />
          </div>
          <div class="space-y-2">
            <label class="text-sm font-medium" for="active-proposal-note">Note</label>
            <textarea
              id="active-proposal-note"
              class="min-h-[112px] w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
              value={proposalDraftNote}
              oninput={(event) => onproposalnotechange?.(event.currentTarget.value)}
              placeholder="Add reviewer context or a rejection follow-up plan"
            ></textarea>
          </div>
        </div>
      {/if}

      <div class="grid gap-2 sm:grid-cols-2">
          <div class="rounded-lg border px-3 py-3">
            <p class="text-[11px] font-medium text-muted-foreground">Contributor</p>
            <p class="mt-1 text-sm font-medium text-foreground">{proposalCreatorLabel(activeProposal)}</p>
            <p class="mt-1 text-xs text-muted-foreground">{formatDateTime(activeProposal.created_at)}</p>
          </div>
          <div class="rounded-lg border px-3 py-3">
            <p class="text-[11px] font-medium text-muted-foreground">Created from</p>
            <p class="mt-1 text-sm font-medium text-foreground">Version {activeProposal.base_entry_version}</p>
            <p class="mt-1 text-xs text-muted-foreground">{formatDateTime(activeProposal.base_entry_updated_at)}</p>
          </div>
          <div class="rounded-lg border px-3 py-3 sm:col-span-2">
            <p class="text-[11px] font-medium text-muted-foreground">Current entry</p>
            <p class="mt-1 text-sm font-medium text-foreground">Version {activeProposal.current_entry_version}</p>
            <p class="mt-1 text-xs text-muted-foreground">{activeProposal.outdated ? "Proposal needs a refresh before merge." : "Proposal is aligned with the current entry version."}</p>
          </div>
      </div>

      {#if activeProposal.outdated}
        <div class="rounded-lg border border-amber-300/60 bg-amber-50/60 px-3 py-3 text-sm text-foreground dark:border-amber-800 dark:bg-amber-950/20">
          <p class="font-medium">Proposal is outdated</p>
          <p class="mt-1 leading-6">The main entry changed after this proposal was created. Review it against the latest main entry before merging.</p>
        </div>
      {/if}

      <div class="rounded-lg border bg-muted/10 p-3">
        <div class="mb-3 flex items-center justify-between gap-3">
          <p class="text-sm font-medium text-foreground">Actions</p>
          {#if canSubmitActiveProposal}
            <p class="text-xs text-muted-foreground">Submit when the proposal is ready for review.</p>
          {:else if canMergeActiveProposal || canRejectActiveProposal}
            <p class="text-xs text-muted-foreground">Decide what happens to this proposal from here.</p>
          {:else}
            <p class="text-xs text-muted-foreground">This workspace is currently read-only.</p>
          {/if}
        </div>
        {#if canMergeActiveProposal}
          <div class="mb-3 space-y-2">
            <p class="text-xs font-medium text-muted-foreground">Merge strategy</p>
            <button
              type="button"
              class={`flex w-full items-start gap-2 rounded-md border px-3 py-2 text-left text-xs ${mergeStrategy === "squash_entry" ? "border-primary bg-primary/[0.04]" : "bg-background"}`}
              onclick={() => (mergeStrategy = "squash_entry")}
            >
              <span class={`mt-0.5 size-3 rounded-full border ${mergeStrategy === "squash_entry" ? "border-primary bg-primary" : ""}`}></span>
              <span>
                <span class="block font-medium text-foreground">Squash into entry</span>
                <span class="mt-0.5 block text-muted-foreground">Create one new main-entry version and keep the current publish state.</span>
              </span>
            </button>
            <button
              type="button"
              class={`flex w-full items-start gap-2 rounded-md border px-3 py-2 text-left text-xs ${mergeStrategy === "squash_draft" ? "border-primary bg-primary/[0.04]" : "bg-background"}`}
              onclick={() => (mergeStrategy = "squash_draft")}
            >
              <span class={`mt-0.5 size-3 rounded-full border ${mergeStrategy === "squash_draft" ? "border-primary bg-primary" : ""}`}></span>
              <span>
                <span class="block font-medium text-foreground">Squash to draft</span>
                <span class="mt-0.5 block text-muted-foreground">Stage the proposal without changing live content. Requires draft-merge support.</span>
              </span>
            </button>
            <button
              type="button"
              class={`flex w-full items-start gap-2 rounded-md border px-3 py-2 text-left text-xs ${mergeStrategy === "suggestion" ? "border-primary bg-primary/[0.04]" : "bg-background"}`}
              onclick={() => (mergeStrategy = "suggestion")}
            >
              <span class={`mt-0.5 size-3 rounded-full border ${mergeStrategy === "suggestion" ? "border-primary bg-primary" : ""}`}></span>
              <span>
                <span class="block font-medium text-foreground">Open as suggestions</span>
                <span class="mt-0.5 block text-muted-foreground">Keep inline suggestions for manual application.</span>
              </span>
            </button>
          </div>
        {/if}
        <div class="flex flex-wrap gap-2">
        {#if canEditActiveProposal}
          <Button size="sm" variant="outline" onclick={() => void onsaveproposal?.()} disabled={busyAction !== "" || !proposalDraftDirty}>
            {#if busyAction === "save"}
              <Loader2 class="mr-2 size-3.5 animate-spin" />
            {/if}
            Save edits
          </Button>
        {/if}
        {#if canSubmitActiveProposal}
          <Button size="sm" onclick={() => void onsubmitproposal?.()} disabled={busyAction !== ""}>
            {#if busyAction === "submit"}
              <Loader2 class="mr-2 size-3.5 animate-spin" />
            {:else}
              <Send class="mr-2 size-3.5" />
            {/if}
            Submit for review
          </Button>
        {/if}
        {#if canMergeActiveProposal}
          <Button size="sm" onclick={() => void onmergeproposal?.()} disabled={busyAction !== "" || activeProposal.outdated || mergeStrategy !== "squash_entry"}>
            {#if busyAction === "merge"}
              <Loader2 class="mr-2 size-3.5 animate-spin" />
            {:else}
              <GitMerge class="mr-2 size-3.5" />
            {/if}
            Merge proposal
          </Button>
        {/if}
        {#if canRejectActiveProposal}
          <Button size="sm" variant="outline" onclick={() => (showRejectForm = !showRejectForm)} disabled={busyAction !== ""}>
            <ShieldAlert class="mr-2 size-3.5" />
            Send back
          </Button>
        {/if}
        {#if canReopenActiveProposal}
          <Button size="sm" variant="outline" onclick={() => void onreopenproposal?.()} disabled={busyAction !== ""}>
            {#if busyAction === "reopen"}
              <Loader2 class="mr-2 size-3.5 animate-spin" />
            {:else}
              <RotateCcw class="mr-2 size-3.5" />
            {/if}
            Reopen for editing
          </Button>
        {/if}
        </div>
      </div>

      {#if showRejectForm && canRejectActiveProposal}
        <div class="space-y-3 rounded-lg border bg-muted/10 p-3">
          <div class="space-y-2">
            <label class="text-sm font-medium" for="proposal-reject-reason">Reason</label>
            <textarea
              id="proposal-reject-reason"
              class="min-h-[96px] w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
              value={rejectReason}
              oninput={(event) => (rejectReason = event.currentTarget.value)}
              placeholder="Tell the contributor what should change before resubmitting"
            ></textarea>
          </div>
          <div class="flex items-center justify-end gap-2">
            <Button variant="outline" size="sm" onclick={() => { showRejectForm = false; rejectReason = ""; }} disabled={busyAction === "reject"}>
              Cancel
            </Button>
            <Button size="sm" variant="outline" onclick={() => void rejectProposal()} disabled={busyAction === "reject"}>
              {#if busyAction === "reject"}
                <Loader2 class="mr-2 size-3.5 animate-spin" />
              {:else}
                <XCircle class="mr-2 size-3.5" />
              {/if}
              Confirm rejection
            </Button>
          </div>
        </div>
      {/if}

      <div class="space-y-3">
        <div class="flex items-center justify-between gap-3">
          <p class="text-sm font-medium text-foreground">Changed fields</p>
          {#if proposalDiff}
            <Badge variant="outline">{changedFields.length} changed fields</Badge>
          {/if}
        </div>
        {#if detailsLoading}
          <div class="rounded-lg border px-3 py-4 text-sm text-muted-foreground">Loading proposal diff…</div>
        {:else if proposalDiffError}
          <div class="rounded-lg border border-dashed px-3 py-4 text-sm text-muted-foreground">{proposalDiffError}</div>
        {:else if proposalDiff && changedFields.length > 0}
          <div class="space-y-2">
            {#each changedFields.slice(0, 8) as item}
              <div class="flex items-center justify-between gap-3 rounded-lg border px-3 py-2 text-sm">
                <span class="truncate font-medium text-foreground">{item.field}</span>
                <Badge variant="outline">{item.kind}</Badge>
              </div>
            {/each}
            {#if changedFields.length > 8}
              <p class="text-xs text-muted-foreground">+{changedFields.length - 8} more fields changed</p>
            {/if}
          </div>
        {:else}
          <div class="rounded-lg border px-3 py-4 text-sm text-muted-foreground">No field differences are available yet.</div>
        {/if}
      </div>

      <div class="space-y-3">
        <div class="flex items-center justify-between gap-3">
          <p class="text-sm font-medium text-foreground">Timeline</p>
          <Badge variant="outline">{proposalEvents.length}</Badge>
        </div>
        {#if detailsLoading}
          <div class="rounded-lg border px-3 py-4 text-sm text-muted-foreground">Loading proposal timeline…</div>
        {:else if proposalEventsError}
          <div class="rounded-lg border border-dashed px-3 py-4 text-sm text-muted-foreground">{proposalEventsError}</div>
        {:else if proposalEvents.length > 0}
          <div class="space-y-2">
            {#each proposalEvents as event}
              <div class="rounded-lg border px-3 py-3">
                <div class="flex items-center justify-between gap-3">
                  <p class="text-sm font-medium text-foreground">{statusLabel(event.to_status)}</p>
                  <p class="text-xs text-muted-foreground">{formatDateTime(event.created_at)}</p>
                </div>
                <p class="mt-1 text-xs text-muted-foreground">{eventSummary(event)}</p>
                {#if event.note}
                  <p class="mt-2 text-sm leading-6 text-foreground">{event.note}</p>
                {/if}
              </div>
            {/each}
          </div>
        {:else}
          <div class="rounded-lg border px-3 py-4 text-sm text-muted-foreground">No proposal events yet.</div>
        {/if}
      </div>
    </section>
  {/if}
</div>
