<script lang="ts">
  import { Button } from "$lib/components/ui/button";
  import { Badge } from "$lib/components/ui/badge";
  import { Input } from "$lib/components/ui/input";
  import { Calendar } from "@lucide/svelte";
  import type { Entry } from "$lib/api/content";
  import type { RuntimeStatus } from "$lib/api/system";
  import EntryEditorLocalizationRail from "$lib/components/entries/EntryEditorLocalizationRail.svelte";
  import EntryEditorProposalRail from "$lib/components/entries/EntryEditorProposalRail.svelte";
  import EntryEditorField from "$lib/components/entries/EntryEditorField.svelte";
  import type { EntryEditorLayoutSection } from "$lib/components/entries/entry-editor-layout-utils";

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
    railSections = [],
    railFieldProps = {},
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
    railSections?: EntryEditorLayoutSection[];
    railFieldProps?: Record<string, unknown>;
  } = $props();

  let statusActions = $derived(
    availableStatuses.filter((item) => item.value !== status && item.value !== "scheduled"),
  );
</script>

<div class="space-y-5">
  {#if proposalEnabled}
    <section class="space-y-3 border-b pb-5">
      <h3 class="text-sm font-semibold text-foreground">Proposal</h3>
      <EntryEditorProposalRail proposalMode={proposalMode} {...proposalRailProps} />
    </section>
  {/if}

  <section class="space-y-3 border-b pb-5">
    <h3 class="text-sm font-semibold text-foreground">Publishing</h3>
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
        This entry is not currently live.
      </p>
    {/if}

    {#if !isNew}
      {#if proposalWorkspaceActive}
        <p class="text-xs leading-5 text-muted-foreground">
          Switch back to the main entry to change status or schedule publication.
        </p>
      {:else if !canEditCurrentEntry}
        <p class="text-xs leading-5 text-muted-foreground">
          This workspace is read-only for your role.
          {proposalEnabled
            ? canReviewProposals
              ? " Open a submitted proposal to review or merge changes."
              : " Create a proposal when you want to suggest changes."
            : ""}
        </p>
      {:else}
        <div class="grid gap-2">
          {#each statusActions as statusOption}
            <Button
              size="sm"
              variant={statusOption.value === "published" ? "default" : "outline"}
              class="w-full justify-center"
              onclick={() => onchangestatus?.(statusOption.value)}
              disabled={!canEditCurrentEntry || ((statusOption.value === "published" || statusOption.value === "scheduled") && !publishReadyForLive)}
            >
              {statusOption.label}
            </Button>
          {/each}
        </div>
      {/if}

      {#if !publishReadyForLive && publishGateMessage}
        <p class="text-xs leading-5 text-muted-foreground">
          {publishGateMessage}
        </p>
      {/if}
    {/if}
  </section>

  {#if !isNew && entry && !proposalWorkspaceActive && canEditCurrentEntry}
    <section class="space-y-3 border-b pb-5">
      <h3 class="text-sm font-semibold text-foreground">Schedule</h3>
      {#if runtimeStatus?.scheduled_publishing.enabled && !schedulerStatusLoading}
        <p class="text-xs text-muted-foreground">
          Automatic publishing checks every {runtimeStatus.scheduled_publishing.poll_interval}.
        </p>
      {:else if !schedulerStatusLoading && scheduledAt}
        <p class="text-xs text-muted-foreground">
          Automatic publishing status could not be confirmed.
        </p>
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
          aria-label="Schedule publication"
          title="Schedule publication"
          onclick={() => onhandleschedule?.()}
          disabled={!canEditCurrentEntry || !scheduledAt || !publishReadyForLive}
        >
          <Calendar class="size-4" />
        </Button>
      </div>
    </section>
  {/if}

  {#if railSections.length > 0}
    {#each railSections as section}
      <section class="space-y-2 border-b pb-5">
        {#if section.label}
          <h3 class="text-sm font-semibold text-foreground">{section.label}</h3>
        {/if}
        <div class="divide-y">
          {#each section.fields as item}
            <EntryEditorField
              field={item.field}
              zone="rail"
              width="full"
              {...railFieldProps}
            />
          {/each}
        </div>
      </section>
    {/each}
  {/if}

  {#if !isNew && entry && !proposalWorkspaceActive}
    <section class="space-y-3">
      <EntryEditorLocalizationRail {...localizationRailProps} />
    </section>
  {/if}
</div>
