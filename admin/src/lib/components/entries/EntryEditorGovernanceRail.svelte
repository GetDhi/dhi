<script lang="ts">
  import { Button } from "$lib/components/ui/button";
  import { Badge } from "$lib/components/ui/badge";
  import { Input } from "$lib/components/ui/input";
  import * as Card from "$lib/components/ui/card";
  import * as Select from "$lib/components/ui/select";
  import { Separator } from "$lib/components/ui/separator";
  import { Calendar, Loader2 } from "@lucide/svelte";
  import type { Entry, EntryContributionState } from "$lib/api/content";
  import type { RuntimeStatus } from "$lib/api/system";
  import {
    contributionMergeBaselineLabel,
    contributionMergeSummaryLabel,
    workflowAgingLabel,
    workflowAgingTone,
    workflowGovernanceHeadline,
  } from "$lib/components/entries/entry-editor-governance-utils";

  type EntryStatusOption = {
    value: string;
    label: string;
  };

  let {
    status = "draft",
    liveState = "",
    previewEnabled = false,
    previewModeLabel = "Preview",
    entry = null,
    isNew = false,
    availableStatuses = [],
    canEditCurrentEntry = false,
    reviewReadyForLive = true,
    reviewGateMessage = "",
    onchangestatus,
    commentMode = "inherit",
    onsetcommentmode,
    contributionEnabled = false,
    contributionModeLabel = "closed",
    contributionStatus = null,
    contributionStateVariant = "outline",
    contributionStateLabel = "",
    canManageCurrentContribution = false,
    contributionStateMutating = false,
    latestRejectedContributionDecision = null,
    contributionDecisionBadge,
    contributionDecisionTimelineLabel,
    onopencontributiondecision,
    schedulerStatusLoading = false,
    runtimeStatus = null,
    scheduledAt = "",
    onupdatescheduledat,
    onhandleschedule,
  }: {
    status?: string;
    liveState?: string;
    previewEnabled?: boolean;
    previewModeLabel?: string;
    entry?: Entry | null;
    isNew?: boolean;
    availableStatuses?: EntryStatusOption[];
    canEditCurrentEntry?: boolean;
    reviewReadyForLive?: boolean;
    reviewGateMessage?: string;
    onchangestatus?: (nextStatus: string) => void;
    commentMode?: "inherit" | "disabled" | "open" | "closed";
    onsetcommentmode?: (nextMode: "inherit" | "disabled" | "open" | "closed") => void;
    contributionEnabled?: boolean;
    contributionModeLabel?: string;
    contributionStatus?: EntryContributionState["status"] | null;
    contributionStateVariant?: "default" | "secondary" | "destructive" | "outline";
    contributionStateLabel?: string;
    canManageCurrentContribution?: boolean;
    contributionStateMutating?: boolean;
    latestRejectedContributionDecision?: { note?: string | null } | null;
    contributionDecisionBadge?: (status: EntryContributionState["status"]) => "default" | "secondary" | "destructive" | "outline";
    contributionDecisionTimelineLabel?: (status: EntryContributionState["status"]) => string;
    onopencontributiondecision?: (status: EntryContributionState["status"]) => void;
    schedulerStatusLoading?: boolean;
    runtimeStatus?: RuntimeStatus | null;
    scheduledAt?: string;
    onupdatescheduledat?: (value: string) => void;
    onhandleschedule?: () => void;
  } = $props();

  let contributionTimeline = $derived(entry?.contribution_state?.decisions ?? []);
  let workflowGovernance = $derived(entry?.workflow_governance ?? null);
  let latestContributionMerge = $derived(
    entry?.contribution_state?.merge
      ?? contributionTimeline.find((decision) => decision.merge)?.merge
      ?? null,
  );
</script>

<Card.Root>
  <Card.Header>
    <Card.Title class="text-sm">Status</Card.Title>
  </Card.Header>
  <Card.Content class="space-y-3">
    <div class="flex items-center gap-2">
      <Badge variant={status === "published" ? "default" : "secondary"}>
        {status}
      </Badge>
      <Badge variant="outline">
        {liveState}
      </Badge>
      {#if previewEnabled}
        <Badge variant="outline">
          {previewModeLabel}
        </Badge>
      {/if}
    </div>
    {#if entry?.published_at}
      <p class="text-xs text-muted-foreground">
        Live since {new Date(entry.published_at).toLocaleString()}
      </p>
    {:else if status !== "published"}
      <p class="text-xs text-muted-foreground">
        This entry is not currently live on the site.
      </p>
    {/if}
    {#if !isNew}
      <Separator />
      <div class="flex flex-col gap-2">
        {#each availableStatuses.filter((item) => item.value !== status && item.value !== "scheduled") as statusOption}
          <Button
            size="sm"
            variant="outline"
            class="w-full"
            onclick={() => onchangestatus?.(statusOption.value)}
            disabled={!canEditCurrentEntry || ((statusOption.value === "published" || statusOption.value === "scheduled") && !reviewReadyForLive)}
          >
            {statusOption.label}
          </Button>
        {/each}
        {#if !reviewReadyForLive && reviewGateMessage}
          <p class="text-[11px] leading-5 text-muted-foreground">
            {reviewGateMessage}
          </p>
        {/if}
      </div>
    {/if}
  </Card.Content>
</Card.Root>

<Card.Root>
  <Card.Header>
    <Card.Title class="text-sm">Comments</Card.Title>
  </Card.Header>
  <Card.Content class="space-y-3">
    <div class="space-y-2">
      <span class="text-xs font-medium text-muted-foreground">
        Entry comment mode
      </span>
      <Select.Root
        type="single"
        value={commentMode}
        onValueChange={(value) => {
          if (value) {
            onsetcommentmode?.(value as "inherit" | "disabled" | "open" | "closed");
          }
        }}
      >
        <Select.Trigger class="w-full" disabled={!canEditCurrentEntry}>
          {commentMode === "inherit"
            ? "Inherit collection policy"
            : commentMode === "disabled"
              ? "Disabled"
              : commentMode === "open"
                ? "Force open"
                : "Closed"}
        </Select.Trigger>
        <Select.Content>
          <Select.Item value="inherit">Inherit collection policy</Select.Item>
          <Select.Item value="disabled">Disabled</Select.Item>
          <Select.Item value="open">Force open</Select.Item>
          <Select.Item value="closed">Closed</Select.Item>
        </Select.Content>
      </Select.Root>
    </div>
    <p class="text-xs text-muted-foreground">
      Inherit follows the space and collection policy. Disabled hides comments for this entry. Force open turns the thread and form on. Closed keeps existing discussion visible but stops new comments.
    </p>
  </Card.Content>
</Card.Root>

{#if !isNew && entry}
  {#if contributionEnabled}
    <Card.Root>
      <Card.Header>
        <Card.Title class="text-sm">Contribution</Card.Title>
      </Card.Header>
      <Card.Content class="space-y-3 text-xs text-muted-foreground">
        <div class="flex items-center justify-between gap-3">
          <span>Inbox mode</span>
          <Badge variant="outline">{contributionModeLabel}</Badge>
        </div>
        <div class="flex items-center justify-between gap-3">
          <span>Contribution state</span>
          <Badge variant={contributionStateVariant}>{contributionStateLabel}</Badge>
        </div>
        {#if contributionStatus === "accepted" && latestContributionMerge}
          <div class="flex items-center justify-between gap-3">
            <span>Merge decision</span>
            <Badge variant="outline">{contributionMergeSummaryLabel(latestContributionMerge)}</Badge>
          </div>
          <div class="flex justify-between gap-3">
            <span>Baseline</span>
            <span>{contributionMergeBaselineLabel(latestContributionMerge)}</span>
          </div>
          {#if latestContributionMerge.field_names?.length}
            <div class="rounded-md border bg-muted/30 p-3 leading-5">
              <p class="font-medium text-foreground">Merged fields</p>
              <p class="mt-1">
                {latestContributionMerge.field_names.join(", ")}
              </p>
            </div>
          {/if}
        {/if}
        {#if entry.contribution_state?.submitted_at}
          <div class="flex justify-between gap-3">
            <span>Submitted</span>
            <span>{new Date(entry.contribution_state.submitted_at).toLocaleDateString()}</span>
          </div>
        {/if}
        {#if entry.contribution_state?.submitted_by_name}
          <div class="flex justify-between gap-3">
            <span>Contributor</span>
            <span class="truncate">{entry.contribution_state.submitted_by_name}</span>
          </div>
        {/if}
        {#if entry.contribution_state?.decided_at}
          <div class="flex justify-between gap-3">
            <span>Decided</span>
            <span>{new Date(entry.contribution_state.decided_at).toLocaleDateString()}</span>
          </div>
        {/if}
        {#if entry.contribution_state?.decision_note}
          <div class="rounded-md border bg-muted/40 p-3 leading-5">
            {entry.contribution_state.decision_note}
          </div>
        {/if}
        {#if contributionTimeline.length > 0}
          <div class="flex flex-col gap-2">
            <span class="text-[11px] font-medium uppercase tracking-wide text-muted-foreground">
              Contribution timeline
            </span>
            <div class="flex max-h-72 flex-col gap-2 overflow-y-auto pr-1">
              {#each contributionTimeline as decision}
                <div class="rounded-md border px-3 py-2 text-[11px]">
                  <div class="flex items-start justify-between gap-3">
                    <div class="min-w-0">
                      <div class="flex flex-wrap items-center gap-2">
                        <Badge variant={contributionDecisionBadge?.(decision.to_status) ?? "outline"} class="text-[10px]">
                          {contributionDecisionTimelineLabel?.(decision.to_status) ?? decision.to_status}
                        </Badge>
                        {#if decision.merge}
                          <Badge variant="outline" class="text-[10px]">
                            {contributionMergeSummaryLabel(decision.merge)}
                          </Badge>
                        {/if}
                        <span class="truncate font-medium text-foreground">
                          {decision.actor_name || decision.actor_user_id}
                        </span>
                      </div>
                      {#if decision.merge}
                        <p class="mt-2 leading-5 text-muted-foreground">
                          {contributionMergeBaselineLabel(decision.merge)}
                          {#if decision.merge.field_names?.length}
                            · {decision.merge.field_names.join(", ")}
                          {/if}
                        </p>
                      {/if}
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
        {#if contributionStatus !== "accepted" && latestRejectedContributionDecision?.note}
          <div class="rounded-md border border-orange-500/20 bg-orange-500/5 p-2 text-[11px] leading-5 text-muted-foreground">
            <span class="font-medium text-foreground">Latest rejection feedback:</span>
            <span class="ml-1">{latestRejectedContributionDecision.note}</span>
          </div>
        {/if}
        {#if canManageCurrentContribution}
          <div class="flex flex-col gap-2">
            {#if contributionStatus !== "proposed"}
              <Button
                variant="ghost"
                size="sm"
                class="w-full"
                onclick={() => onopencontributiondecision?.("proposed")}
                disabled={contributionStateMutating}
              >
                Move back to proposed
              </Button>
            {/if}
            {#if contributionStatus !== "accepted"}
              <Button
                size="sm"
                class="w-full"
                onclick={() => onopencontributiondecision?.("accepted")}
                disabled={contributionStateMutating}
              >
                Accept contribution
              </Button>
            {/if}
            {#if contributionStatus === "proposed"}
              <Button
                variant="outline"
                size="sm"
                class="w-full"
                onclick={() => onopencontributiondecision?.("rejected")}
                disabled={contributionStateMutating}
              >
                Reject contribution
              </Button>
            {/if}
          </div>
        {/if}
      </Card.Content>
    </Card.Root>
  {/if}

  <Card.Root>
    <Card.Header>
      <Card.Title class="text-sm">Governance</Card.Title>
    </Card.Header>
    <Card.Content class="space-y-3 text-xs text-muted-foreground">
      <div class="flex items-center justify-between gap-3">
        <span>Workflow health</span>
        <Badge variant={workflowAgingTone(workflowGovernance?.review_aging ?? workflowGovernance?.contribution_aging ?? null)}>
          {workflowGovernanceHeadline(workflowGovernance)}
        </Badge>
      </div>
      {#if workflowGovernance?.review_aging}
        <div class="rounded-md border bg-muted/30 p-3">
          <div class="flex items-center justify-between gap-3">
            <span class="font-medium text-foreground">Review timer</span>
            <Badge variant={workflowAgingTone(workflowGovernance.review_aging)}>
              {workflowAgingLabel(workflowGovernance.review_aging)}
            </Badge>
          </div>
          <p class="mt-2 leading-5">{workflowGovernance.review_aging.message}</p>
          {#if workflowGovernance.review_aging.started_at}
            <p class="mt-2">Started {new Date(workflowGovernance.review_aging.started_at).toLocaleString()}</p>
          {/if}
          {#if workflowGovernance.review_aging.due_at}
            <p>Target {new Date(workflowGovernance.review_aging.due_at).toLocaleString()}</p>
          {/if}
          {#if workflowGovernance.review_aging.escalates_at}
            <p>Escalates {new Date(workflowGovernance.review_aging.escalates_at).toLocaleString()}</p>
          {/if}
        </div>
      {/if}
      {#if workflowGovernance?.contribution_aging}
        <div class="rounded-md border bg-muted/30 p-3">
          <div class="flex items-center justify-between gap-3">
            <span class="font-medium text-foreground">Contribution triage</span>
            <Badge variant={workflowAgingTone(workflowGovernance.contribution_aging)}>
              {workflowAgingLabel(workflowGovernance.contribution_aging)}
            </Badge>
          </div>
          <p class="mt-2 leading-5">{workflowGovernance.contribution_aging.message}</p>
          {#if workflowGovernance.contribution_aging.started_at}
            <p class="mt-2">Started {new Date(workflowGovernance.contribution_aging.started_at).toLocaleString()}</p>
          {/if}
          {#if workflowGovernance.contribution_aging.due_at}
            <p>Target {new Date(workflowGovernance.contribution_aging.due_at).toLocaleString()}</p>
          {/if}
          {#if workflowGovernance.contribution_aging.escalates_at}
            <p>Escalates {new Date(workflowGovernance.contribution_aging.escalates_at).toLocaleString()}</p>
          {/if}
        </div>
      {/if}
      {#if !workflowGovernance?.review_aging && !workflowGovernance?.contribution_aging}
        <p>No active review or contribution timers are currently running for this entry.</p>
      {/if}
    </Card.Content>
  </Card.Root>

  <Card.Root>
    <Card.Header>
      <Card.Title class="text-sm">Schedule</Card.Title>
    </Card.Header>
    <Card.Content class="space-y-3">
      {#if schedulerStatusLoading}
        <p class="text-xs text-muted-foreground">
          Checking automatic publishing status...
        </p>
      {:else if runtimeStatus?.scheduled_publishing.enabled}
        <div class="rounded-md border border-green-500/20 bg-green-500/5 p-2 text-xs text-muted-foreground">
          Automatic publishing is active. Due entries are checked every {runtimeStatus.scheduled_publishing.poll_interval}.
        </div>
      {:else}
        <div class="rounded-md border border-amber-500/20 bg-amber-500/5 p-2 text-xs text-muted-foreground">
          Automatic publishing status could not be confirmed. Scheduled entries may need operator attention.
        </div>
      {/if}
      {#if entry.scheduled_at}
        <p class="text-xs text-muted-foreground">
          Scheduled for {new Date(entry.scheduled_at).toLocaleString()}
        </p>
      {/if}
      <div class="flex items-center gap-2">
        <Input
          type="datetime-local"
          value={scheduledAt}
          oninput={(event) => onupdatescheduledat?.(event.currentTarget.value)}
          class="flex-1 text-xs"
          disabled={!canEditCurrentEntry}
        />
        <Button
          variant="outline"
          size="sm"
          onclick={() => onhandleschedule?.()}
          disabled={!canEditCurrentEntry || !scheduledAt || !reviewReadyForLive}
        >
          <Calendar class="size-4" />
        </Button>
      </div>
      {#if !reviewReadyForLive && reviewGateMessage}
        <p class="text-[11px] leading-5 text-muted-foreground">
          {reviewGateMessage}
        </p>
      {/if}
    </Card.Content>
  </Card.Root>
{/if}
