<script lang="ts">
  import { statusActionLabel, statusLabel } from "./entry-status-labels";
  import RegionalDateInput from "$lib/regional/DateInput.svelte";
  import { formatDateTime as regionalFormatDateTime } from "$lib/regional/index.svelte";
  import { Button } from "$lib/components/ui/button";
  import { Badge } from "$lib/components/ui/badge";
  import { Clock3, GitBranch, Rocket } from "@lucide/svelte";
  import type { Entry } from "$lib/api/content";
  import type { RuntimeStatus } from "$lib/api/system";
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
    localizationRailProps = {},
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
    localizationRailProps?: Record<string, unknown>;
  } = $props();
  let statusActions = $derived(
    availableStatuses.filter(
      (item) =>
        item.value !== status &&
        item.value !== "scheduled" &&
        !(status === "scheduled" && item.value === "draft"),
    ),
  );
  let localizationReadyForLive = $derived(
    Boolean(localizationRailProps.translationReadyForLive ?? true),
  );
  let localizationHealthMessage = $derived(
    String(localizationRailProps.translationHealthMessage ?? ""),
  );
</script>

<div class="space-y-5">
  <section class="space-y-3 border-b pb-5">
    <div class="flex items-center justify-between gap-3">
      <h3 class="text-sm font-semibold text-foreground">Revision status</h3>
      <Badge variant={status === "published" ? "default" : "outline"}>{statusLabel(status)}</Badge>
    </div>

    <div class="divide-y rounded-md border text-xs">
      <div class="flex items-center justify-between gap-3 px-3 py-2.5">
        <span class="flex items-center gap-2 text-muted-foreground">
          <Rocket class="size-3.5" />
          Website
        </span>
        <span class="font-medium text-foreground">
          {entry?.published_at || entry?.status === "published" ? "Live" : "Not live"}
        </span>
      </div>
      <div class="flex items-center justify-between gap-3 px-3 py-2.5">
        <span class="flex items-center gap-2 text-muted-foreground">
          <GitBranch class="size-3.5" />
          Version
        </span>
        <span class="font-medium text-foreground">v{entry?.current_version ?? 0}</span>
      </div>
      <div class="flex items-center justify-between gap-3 px-3 py-2.5">
        <span class="flex items-center gap-2 text-muted-foreground">
          <Clock3 class="size-3.5" />
          Live since
        </span>
        <span class="text-right text-foreground">
          {entry?.published_at ? regionalFormatDateTime(entry.published_at) : "—"}
        </span>
      </div>
    </div>

    {#if !isNew}
      {#if !canEditCurrentEntry}
        <p class="text-xs leading-5 text-muted-foreground">
          This workspace is read-only for your role.
          {""}
        </p>
      {:else}
        <div class="grid gap-2">
          {#each statusActions as statusOption}
            <Button
              size="sm"
              variant="outline"
              class="w-full justify-center"
              onclick={() => onchangestatus?.(statusOption.value)}
              disabled={!canEditCurrentEntry ||
                ((statusOption.value === "published" || statusOption.value === "scheduled") &&
                  !publishReadyForLive)}
            >
              {statusActionLabel(statusOption.value, statusOption.label, status)}
            </Button>
          {/each}
        </div>
      {/if}

      {#if !publishReadyForLive && publishGateMessage}
        <p class="text-xs leading-5 text-muted-foreground">
          {publishGateMessage}
        </p>
      {/if}

      {#if !localizationReadyForLive}
        <div
          class="rounded-md border border-amber-500/40 bg-amber-500/10 px-3 py-2 text-xs leading-5 text-amber-800 dark:text-amber-200"
        >
          <span class="font-medium">Localization blocks publishing.</span>
          {#if localizationHealthMessage}
            <span class="mt-1 block">{localizationHealthMessage}</span>
          {/if}
        </div>
      {/if}
    {/if}
  </section>

  {#if !isNew && entry && canEditCurrentEntry}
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
          Scheduled for {regionalFormatDateTime(entry.scheduled_at)}
        </p>
      {/if}

      <div class="space-y-2">
        <RegionalDateInput
          id="publication-schedule"
          type="datetime-local"
          aria-label="Publication date and time"
          value={scheduledAt}
          onValueChange={(value) => onupdatescheduledat?.(value)}
          class="w-full text-xs"
          disabled={!canEditCurrentEntry}
        />
        <div class="flex flex-wrap items-center gap-2">
          <Button
            variant="outline"
            size="sm"
            aria-label={entry.scheduled_at ? "Reschedule publication" : "Schedule publication"}
            title={entry.scheduled_at ? "Reschedule publication" : "Schedule publication"}
            onclick={() => onhandleschedule?.()}
            disabled={!canEditCurrentEntry || !scheduledAt || !publishReadyForLive}
          >
            {entry.scheduled_at ? "Reschedule" : "Schedule"}
          </Button>
          {#if entry.scheduled_at}
            <Button variant="outline" size="sm" onclick={() => onchangestatus?.("draft")}>
              Cancel schedule
            </Button>
          {/if}
        </div>
      </div>
    </section>
  {/if}
</div>
