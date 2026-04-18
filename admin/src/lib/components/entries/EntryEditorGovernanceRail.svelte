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

  let workflowGovernance = $derived(entry?.workflow_governance ?? null);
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
    <Card.Title class="text-sm">Suggestions and comments</Card.Title>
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
      Inherit follows the collection policy. Disabled hides comments for this entry. Open allows new discussion. Closed keeps existing discussion visible but stops new comments.
    </p>
  </Card.Content>
</Card.Root>

{#if !isNew && entry}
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
