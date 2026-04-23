<script lang="ts">
  import { Button } from "$lib/components/ui/button";
  import { Badge } from "$lib/components/ui/badge";
  import { Input } from "$lib/components/ui/input";
  import * as Card from "$lib/components/ui/card";
  import { Separator } from "$lib/components/ui/separator";
  import { Calendar } from "@lucide/svelte";
  import type { Entry } from "$lib/api/content";
  import type { RuntimeStatus } from "$lib/api/system";
  import EntryEditorLocalizationRail from "$lib/components/entries/EntryEditorLocalizationRail.svelte";
  import EntryEditorProposalRail from "$lib/components/entries/EntryEditorProposalRail.svelte";

  type EntryStatusOption = {
    value: string;
    label: string;
  };

  let {
    status = "draft",
    liveState = "",
    entry = null,
    isNew = false,
    availableStatuses = [],
    canEditCurrentEntry = false,
    publishReadyForLive = true,
    publishGateMessage = "",
    onchangestatus,
    schedulerStatusLoading = false,
    runtimeStatus = null,
    scheduledAt = "",
    onupdatescheduledat,
    onhandleschedule,
    proposalEnabled = false,
    proposalMode = "disabled",
    proposalRailProps = {},
    localizationRailProps = {},
    proposalWorkspaceActive = false,
    canReviewProposals = false,
  }: {
    status?: string;
    liveState?: string;
    entry?: Entry | null;
    isNew?: boolean;
    availableStatuses?: EntryStatusOption[];
    canEditCurrentEntry?: boolean;
    publishReadyForLive?: boolean;
    publishGateMessage?: string;
    onchangestatus?: (nextStatus: string) => void;
    schedulerStatusLoading?: boolean;
    runtimeStatus?: RuntimeStatus | null;
    scheduledAt?: string;
    onupdatescheduledat?: (value: string) => void;
    onhandleschedule?: () => void;
    proposalEnabled?: boolean;
    proposalMode?: "disabled" | "trusted_only" | "open";
    proposalRailProps?: Record<string, unknown>;
    localizationRailProps?: Record<string, unknown>;
    proposalWorkspaceActive?: boolean;
    canReviewProposals?: boolean;
  } = $props();
</script>

{#if proposalEnabled}
  <Card.Root>
    <Card.Header>
      <Card.Title class="text-sm">Proposal workspace</Card.Title>
    </Card.Header>
    <Card.Content>
      <EntryEditorProposalRail proposalMode={proposalMode} {...proposalRailProps} />
    </Card.Content>
  </Card.Root>
{/if}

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
      {#if proposalWorkspaceActive}
        <p class="text-[11px] leading-5 text-muted-foreground">
          Main entry publishing controls stay on the canonical workspace. Switch back to the main entry to change status or schedule publication.
        </p>
      {:else if !canEditCurrentEntry}
        <p class="text-[11px] leading-5 text-muted-foreground">
          This workspace is read-only for your role. {proposalEnabled
            ? canReviewProposals
              ? "Open a submitted proposal to review or merge changes."
              : "Create a proposal when you want to suggest changes."
            : "You can inspect the current entry here, but you cannot change its publishing state."}
        </p>
      {:else}
        <div class="flex flex-col gap-2">
          {#each availableStatuses.filter((item) => item.value !== status && item.value !== "scheduled") as statusOption}
            <Button
              size="sm"
              variant="outline"
              class="w-full"
              onclick={() => onchangestatus?.(statusOption.value)}
              disabled={!canEditCurrentEntry || ((statusOption.value === "published" || statusOption.value === "scheduled") && !publishReadyForLive)}
            >
              {statusOption.label}
            </Button>
          {/each}
          {#if !publishReadyForLive && publishGateMessage}
            <p class="text-[11px] leading-5 text-muted-foreground">
              {publishGateMessage}
            </p>
          {/if}
        </div>
      {/if}
    {/if}
  </Card.Content>
</Card.Root>
{#if !isNew && entry && !proposalWorkspaceActive && canEditCurrentEntry}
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
          disabled={!canEditCurrentEntry || !scheduledAt || !publishReadyForLive}
        >
          <Calendar class="size-4" />
        </Button>
      </div>
      {#if !publishReadyForLive && publishGateMessage}
        <p class="text-[11px] leading-5 text-muted-foreground">
          {publishGateMessage}
        </p>
      {/if}
    </Card.Content>
  </Card.Root>
{/if}

{#if !isNew && entry && !proposalWorkspaceActive}
  <EntryEditorLocalizationRail {...localizationRailProps} />
{/if}
