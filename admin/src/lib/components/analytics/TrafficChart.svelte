<script lang="ts">
  import {
    formatDateTime,
    formatDate,
    formatTime,
    compactDate,
    settings,
  } from "$lib/regional/index.svelte";
  import type { AnalyticsTimeseriesPoint } from "$lib/api/analytics";

  let { points, period }: { points: AnalyticsTimeseriesPoint[]; period: string } = $props();
  const number = new Intl.NumberFormat("en-US");
  const peak = $derived(
    Math.max(0, ...points.flatMap((point) => [point.page_views, point.unique_visitors])),
  );
  const step = $derived.by(() => {
    const target = Math.max(1, peak / 4);
    const power = 10 ** Math.floor(Math.log10(target));
    return [1, 2, 5, 10].find((factor) => factor * power >= target)! * power;
  });
  const ticks = $derived([4, 3, 2, 1, 0].map((value) => value * step));
  const labelIndices = $derived(
    points.length <= 7
      ? points.map((_, index) => index)
      : [
          ...new Set([
            0,
            Math.round((points.length - 1) / 4),
            Math.round((points.length - 1) / 2),
            Math.round((3 * (points.length - 1)) / 4),
            points.length - 1,
          ]),
        ].filter((index) => index >= 0),
  );
  function dateLabel(point: AnalyticsTimeseriesPoint) {
    return period === "24h" ? formatDateTime(point.bucket_start) : formatDate(point.bucket_start);
  }
</script>

<div class="flex flex-col gap-5" aria-label="Traffic chart" aria-busy="false">
  <div class="flex flex-wrap items-center gap-x-5 gap-y-2 text-xs text-muted-foreground">
    <span class="inline-flex items-center gap-2">
      <span class="size-2.5 rounded-sm bg-chart-3"></span>Page views
    </span>
    <span class="inline-flex items-center gap-2">
      <span class="size-2.5 rounded-sm bg-chart-2"></span>Unique visitors
    </span>
    <span class="ml-auto">{period === "24h" ? "Hourly" : "Daily"} · {settings().timezone}</span>
  </div>
  <div class="grid min-w-0 grid-cols-[max-content_minmax(0,1fr)] gap-x-3 gap-y-2">
    <div
      class="relative h-52 text-right text-[10px] tabular-nums text-muted-foreground sm:h-60"
      aria-hidden="true"
    >
      {#each ticks as tick, index}<span
          class="absolute right-0 -translate-y-1/2"
          style:top={`${index * 25}%`}
        >
          {number.format(tick)}
        </span>{/each}
    </div>
    <div class="relative h-52 sm:h-60">
      <div class="pointer-events-none absolute inset-0" aria-hidden="true">
        {#each ticks as _, index}<div
            class="absolute inset-x-0 border-t border-border/60"
            style:top={`${index * 25}%`}
          ></div>{/each}
      </div>
      <div
        class="absolute inset-0 grid"
        style:grid-template-columns={`repeat(${Math.max(1, points.length)}, minmax(0, 1fr))`}
      >
        {#each points as point, index (point.bucket_start)}
          <button
            type="button"
            class="group relative min-w-0 rounded-sm border-l border-border/20 outline-none hover:bg-muted/50 focus-visible:bg-muted focus-visible:ring-2 focus-visible:ring-ring"
            aria-label={`${dateLabel(point)} ${settings().timezone}: ${number.format(point.page_views)} page views, ${number.format(point.unique_visitors)} unique visitors`}
          >
            <span
              class="pointer-events-none absolute inset-0 flex items-end justify-center gap-0.5 px-0.5 sm:gap-1 sm:px-1"
              aria-hidden="true"
            >
              <span
                class="w-full max-w-4 rounded-t-sm bg-chart-3"
                style:height={`${(point.page_views / (step * 4)) * 100}%`}
              ></span>
              <span
                class="w-full max-w-4 rounded-t-sm bg-chart-2"
                style:height={`${(point.unique_visitors / (step * 4)) * 100}%`}
              ></span>
            </span>
            <span
              class="pointer-events-none absolute bottom-full z-30 mb-2 hidden w-max rounded-md border bg-popover px-3 py-2 text-left text-xs text-popover-foreground shadow-md group-hover:block group-focus-visible:block"
              class:left-0={index < points.length / 2}
              class:right-0={index >= points.length / 2}
            >
              <span class="mb-1 block font-medium">{dateLabel(point)} {settings().timezone}</span>
              <span class="flex justify-between gap-4">
                <span>Page views</span><span class="font-medium tabular-nums">
                  {number.format(point.page_views)}
                </span>
              </span>
              <span class="flex justify-between gap-4">
                <span>Unique visitors</span><span class="font-medium tabular-nums">
                  {number.format(point.unique_visitors)}
                </span>
              </span>
            </span>
          </button>
        {/each}
      </div>
      {#if peak === 0}<p
          class="pointer-events-none absolute inset-0 flex items-center justify-center text-sm text-muted-foreground"
        >
          No traffic in this period
        </p>{/if}
    </div>
    <div></div>
    <div class="relative h-5 text-[10px] tabular-nums text-muted-foreground" aria-hidden="true">
      {#each labelIndices as index}
        <span
          class="absolute whitespace-nowrap"
          style:left={`${((index + 0.5) / Math.max(1, points.length)) * 100}%`}
          style:transform={points.length <= 7
            ? "translateX(-50%)"
            : index === 0
              ? "none"
              : index === points.length - 1
                ? "translateX(-100%)"
                : "translateX(-50%)"}
        >
          {period === "24h"
            ? formatTime(points[index]?.bucket_start)
            : compactDate(points[index]?.bucket_start)}
        </span>
      {/each}
    </div>
  </div>
</div>
