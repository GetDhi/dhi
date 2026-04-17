<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { analyticsApi, type AnalyticsOverview } from "$lib/api/analytics";
  import { navigate } from "$lib/router";
  import { Skeleton } from "$lib/components/ui/skeleton";
  import * as Card from "$lib/components/ui/card";
  import * as Select from "$lib/components/ui/select";
  import {
    CalendarDays,
    ArrowUpRight,
    ArrowDownRight,
    ExternalLink,
    Monitor,
    Smartphone,
    Tablet,
    Globe,
  } from "@lucide/svelte";

  let period = $state("7d");
  let loading = $state(false);
  let error = $state("");
  let overview = $state<AnalyticsOverview | null>(null);

  $effect(() => {
    if (!app.currentSpace) return;
    void loadOverview();
  });

  async function loadOverview() {
    if (!app.currentSpace) return;
    loading = true;
    error = "";
    try {
      const response = await analyticsApi.overview(app.currentSpace.slug, period);
      overview = response.overview;
    } catch (err) {
      overview = null;
      error = err instanceof Error ? err.message : "Failed to load analytics";
    } finally {
      loading = false;
    }
  }

  let maxViews = $derived(
    Math.max(1, ...(overview?.timeseries ?? []).map((point) => point.page_views)),
  );

  function formatNumber(value: number) {
    return new Intl.NumberFormat("en-US").format(value);
  }

  function formatChange(value: number) {
    return `${value > 0 ? "+" : ""}${formatNumber(value)}`;
  }

  function canOpenTopContentItem(item: AnalyticsOverview["top_content"][number]) {
    return Boolean(item.collection && item.entry_id);
  }

  function openTopContentItem(item: AnalyticsOverview["top_content"][number]) {
    if (!item.collection || !item.entry_id) return;
    navigate(`/content/${item.collection}/${item.entry_id}`);
  }
</script>

<div class="space-y-6">
  <div class="flex flex-wrap items-start justify-between gap-3">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight">Analytics</h1>
      <p class="text-sm text-muted-foreground">
        First-party traffic and content visibility for {app.currentSpace?.name ?? "this space"}.
      </p>
    </div>

    <Select.Root
      type="single"
      value={period}
      onValueChange={(next) => {
        if (!next || next === period) return;
        period = next;
        void loadOverview();
      }}
    >
      <Select.Trigger class="w-32">
        <CalendarDays class="mr-2 size-4" />
        {period === "24h" ? "24 hours" : period === "30d" ? "30 days" : "7 days"}
      </Select.Trigger>
      <Select.Content>
        <Select.Item value="24h">Last 24 hours</Select.Item>
        <Select.Item value="7d">Last 7 days</Select.Item>
        <Select.Item value="30d">Last 30 days</Select.Item>
      </Select.Content>
    </Select.Root>
  </div>

  {#if loading && !overview}
    <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
      {#each [1, 2, 3, 4] as _card}
        <Card.Root>
          <Card.Content class="flex flex-col gap-3 py-6">
            <Skeleton class="h-4 w-24" />
            <Skeleton class="h-8 w-28" />
            <Skeleton class="h-4 w-20" />
          </Card.Content>
        </Card.Root>
      {/each}
    </div>
  {:else if error}
    <Card.Root>
      <Card.Content class="py-8">
        <p class="text-sm text-destructive">{error}</p>
      </Card.Content>
    </Card.Root>
  {:else if overview}
    <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
      {#each overview.summary_cards as card}
        <Card.Root>
          <Card.Header class="pb-2">
            <Card.Title class="text-sm font-medium">{card.label}</Card.Title>
          </Card.Header>
          <Card.Content>
            <div class="text-2xl font-bold">{formatNumber(card.value)}</div>
            <div class="mt-1 flex items-center gap-1 text-xs">
              {#if card.trend_up}
                <ArrowUpRight class="size-3 text-emerald-600" />
                <span class="text-emerald-600">{formatChange(card.change)}</span>
              {:else}
                <ArrowDownRight class="size-3 text-rose-600" />
                <span class="text-rose-600">{formatChange(card.change)}</span>
              {/if}
              <span class="text-muted-foreground">vs previous period</span>
            </div>
          </Card.Content>
        </Card.Root>
      {/each}
    </div>

    <Card.Root>
      <Card.Header>
        <Card.Title>Traffic over time</Card.Title>
        <Card.Description>
          {period === "24h" ? "Hourly" : "Daily"} page views and unique visitors.
        </Card.Description>
      </Card.Header>
      <Card.Content>
        {#if overview.timeseries.length === 0}
          <p class="text-sm text-muted-foreground">No public traffic has been recorded yet.</p>
        {:else}
          <div class="flex items-end gap-1" style="height: 200px;">
            {#each overview.timeseries as point}
              <div class="group relative flex flex-1 flex-col items-center justify-end" style="height: 100%;">
                <div
                  class="w-full rounded-t bg-primary/20 transition-colors group-hover:bg-primary/35"
                  style={`height: ${(point.page_views / maxViews) * 100}%;`}
                >
                  <div
                    class="w-full rounded-t bg-primary"
                    style={`height: ${point.page_views > 0 ? (point.unique_visitors / point.page_views) * 100 : 0}%;`}
                  ></div>
                </div>
                <div class="absolute -top-16 left-1/2 z-10 hidden -translate-x-1/2 rounded-md border bg-popover px-3 py-2 text-xs shadow-sm group-hover:block">
                  <p class="font-medium">{point.label}</p>
                  <p class="text-muted-foreground">{formatNumber(point.page_views)} views</p>
                  <p class="text-muted-foreground">{formatNumber(point.unique_visitors)} visitors</p>
                </div>
              </div>
            {/each}
          </div>
          <div class="mt-2 flex justify-between text-[10px] text-muted-foreground">
            <span>{overview.timeseries[0]?.label}</span>
            <span>{overview.timeseries[Math.floor(overview.timeseries.length / 2)]?.label}</span>
            <span>{overview.timeseries[overview.timeseries.length - 1]?.label}</span>
          </div>
        {/if}
      </Card.Content>
    </Card.Root>

    <div class="grid gap-6 lg:grid-cols-3">
      <Card.Root class="lg:col-span-2">
        <Card.Header>
          <Card.Title>Top content</Card.Title>
          <Card.Description>Most viewed public paths in the current period.</Card.Description>
        </Card.Header>
        <Card.Content>
          {#if overview.top_content.length === 0}
            <p class="text-sm text-muted-foreground">No tracked content views yet.</p>
          {:else}
            <div class="space-y-1">
              <div class="flex items-center gap-4 py-2 text-xs font-medium text-muted-foreground">
                <span class="w-6 text-center">#</span>
                <span class="flex-1">Entry</span>
                <span class="w-20 text-right">Views</span>
                <span class="w-20 text-right">Visitors</span>
              </div>
              {#each overview.top_content as item, index}
                <button
                  type="button"
                  class="flex w-full items-center gap-4 rounded-md py-2 text-left text-sm transition-colors hover:bg-muted/40 disabled:cursor-default disabled:hover:bg-transparent"
                  onclick={() => openTopContentItem(item)}
                  disabled={!canOpenTopContentItem(item)}
                >
                  <span class="w-6 text-center text-xs text-muted-foreground">{index + 1}</span>
                  <div class="min-w-0 flex-1">
                    <p class="truncate font-medium">{item.title}</p>
                    <div class="mt-0.5 flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
                      {#if item.collection}
                        <span>{item.collection_label || item.collection}</span>
                      {/if}
                      <span>{item.path}</span>
                    </div>
                  </div>
                  <span class="w-20 text-right font-mono text-xs">{formatNumber(item.views)}</span>
                  <span class="w-20 text-right font-mono text-xs">{formatNumber(item.visitor_count)}</span>
                </button>
              {/each}
            </div>
          {/if}
        </Card.Content>
      </Card.Root>

      <Card.Root>
        <Card.Header>
          <Card.Title>Referrers</Card.Title>
          <Card.Description>Where visits are coming from.</Card.Description>
        </Card.Header>
        <Card.Content>
          {#if overview.referrers.length === 0}
            <p class="text-sm text-muted-foreground">No referral data yet.</p>
          {:else}
            <div class="space-y-3">
              {#each overview.referrers as item}
                <div class="flex items-center justify-between gap-3 text-sm">
                  <div class="flex min-w-0 items-center gap-2">
                    <Globe class="size-4 text-muted-foreground" />
                    <span class="truncate">{item.label}</span>
                  </div>
                  <div class="text-right text-xs text-muted-foreground">
                    <div class="font-medium text-foreground">{formatNumber(item.value)}</div>
                    <div>{item.percentage.toFixed(1)}%</div>
                  </div>
                </div>
              {/each}
            </div>
          {/if}
        </Card.Content>
      </Card.Root>
    </div>

    <div class="grid gap-6 lg:grid-cols-2">
      <Card.Root>
        <Card.Header>
          <Card.Title>Devices</Card.Title>
        </Card.Header>
        <Card.Content>
          {#if overview.devices.length === 0}
            <p class="text-sm text-muted-foreground">No device data yet.</p>
          {:else}
            <div class="space-y-3">
              {#each overview.devices as item}
                <div class="flex items-center justify-between gap-3 text-sm">
                  <div class="flex items-center gap-2">
                    {#if item.label.toLowerCase() === "mobile"}
                      <Smartphone class="size-4 text-muted-foreground" />
                    {:else if item.label.toLowerCase() === "tablet"}
                      <Tablet class="size-4 text-muted-foreground" />
                    {:else}
                      <Monitor class="size-4 text-muted-foreground" />
                    {/if}
                    <span>{item.label}</span>
                  </div>
                  <div class="text-right text-xs text-muted-foreground">
                    <div class="font-medium text-foreground">{formatNumber(item.value)}</div>
                    <div>{item.percentage.toFixed(1)}%</div>
                  </div>
                </div>
              {/each}
            </div>
          {/if}
        </Card.Content>
      </Card.Root>

      <Card.Root>
        <Card.Header>
          <Card.Title>Browsers</Card.Title>
        </Card.Header>
        <Card.Content>
          {#if overview.browsers.length === 0}
            <p class="text-sm text-muted-foreground">No browser data yet.</p>
          {:else}
            <div class="space-y-3">
              {#each overview.browsers as item}
                <div class="flex items-center justify-between gap-3 text-sm">
                  <div class="flex items-center gap-2">
                    <ExternalLink class="size-4 text-muted-foreground" />
                    <span>{item.label}</span>
                  </div>
                  <div class="text-right text-xs text-muted-foreground">
                    <div class="font-medium text-foreground">{formatNumber(item.value)}</div>
                    <div>{item.percentage.toFixed(1)}%</div>
                  </div>
                </div>
              {/each}
            </div>
          {/if}
        </Card.Content>
      </Card.Root>
    </div>
  {/if}
</div>
