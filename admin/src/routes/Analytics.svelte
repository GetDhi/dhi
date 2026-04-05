<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { Button } from "$lib/components/ui/button";
  import { Badge } from "$lib/components/ui/badge";
  import * as Card from "$lib/components/ui/card";
  import * as Select from "$lib/components/ui/select";
  import * as Tabs from "$lib/components/ui/tabs";
  import {
    Eye,
    TrendingUp,
    TrendingDown,
    Users,
    Clock,
    BarChart3,
    Globe,
    Monitor,
    Smartphone,
    Tablet,
    ArrowUpRight,
    ArrowDownRight,
    CalendarDays,
    FileText,
    ExternalLink,
  } from "@lucide/svelte";

  let period = $state("7d");

  // --- Mock analytics data ---
  const overviewCards = $derived([
    {
      label: "Page Views",
      value: period === "7d" ? "12,847" : period === "30d" ? "48,293" : "2,104",
      change: period === "7d" ? "+12.5%" : period === "30d" ? "+8.3%" : "+3.1%",
      trend: "up" as const,
      icon: Eye,
    },
    {
      label: "Unique Visitors",
      value: period === "7d" ? "4,291" : period === "30d" ? "15,847" : "831",
      change: period === "7d" ? "+7.2%" : period === "30d" ? "+11.1%" : "-2.4%",
      trend: period === "24h" ? "down" as const : "up" as const,
      icon: Users,
    },
    {
      label: "Avg. Time on Page",
      value: "2m 34s",
      change: "+5.8%",
      trend: "up" as const,
      icon: Clock,
    },
    {
      label: "Bounce Rate",
      value: "38.2%",
      change: "-2.1%",
      trend: "up" as const, // lower bounce rate is good
      icon: BarChart3,
    },
  ]);

  // Mock chart data (7 days)
  const chartData = $derived.by(() => {
    const days = period === "7d" ? 7 : period === "30d" ? 30 : 24;
    const data: { label: string; views: number; visitors: number }[] = [];

    for (let i = days - 1; i >= 0; i--) {
      const date = new Date(Date.now() - i * (period === "24h" ? 3600000 : 86400000));
      const label = period === "24h"
        ? date.toLocaleTimeString("en-US", { hour: "2-digit" })
        : date.toLocaleDateString("en-US", { month: "short", day: "numeric" });
      const base = period === "24h" ? 80 : 1500;
      const variance = Math.random() * base * 0.6;
      data.push({
        label,
        views: Math.round(base + variance),
        visitors: Math.round((base + variance) * 0.35),
      });
    }
    return data;
  });

  let maxViews = $derived(Math.max(...chartData.map((d) => d.views)));

  // Top content
  const topContent = [
    { title: "Getting Started with Dhi", collection: "Posts", views: 2847, trend: 12 },
    { title: "API Documentation", collection: "Pages", views: 1923, trend: -3 },
    { title: "Building Custom Templates", collection: "Posts", views: 1456, trend: 8 },
    { title: "Content Modeling Guide", collection: "Docs", views: 1102, trend: 15 },
    { title: "Authentication & Roles", collection: "Pages", views: 987, trend: 5 },
    { title: "Media Management", collection: "Docs", views: 756, trend: -1 },
    { title: "Webhooks & Automation", collection: "Posts", views: 634, trend: 22 },
  ];

  // Top referrers
  const topReferrers = [
    { source: "google.com", visits: 4521, percentage: 35.2 },
    { source: "twitter.com", visits: 1847, percentage: 14.4 },
    { source: "github.com", visits: 1234, percentage: 9.6 },
    { source: "Direct", visits: 3102, percentage: 24.1 },
    { source: "reddit.com", visits: 892, percentage: 6.9 },
    { source: "dev.to", visits: 547, percentage: 4.3 },
    { source: "Other", visits: 704, percentage: 5.5 },
  ];

  // Device breakdown
  const devices = [
    { type: "Desktop", icon: Monitor, percentage: 62, count: 7965 },
    { type: "Mobile", icon: Smartphone, percentage: 31, count: 3983 },
    { type: "Tablet", icon: Tablet, percentage: 7, count: 899 },
  ];

  // Browser breakdown
  const browsers = [
    { name: "Chrome", percentage: 54 },
    { name: "Safari", percentage: 22 },
    { name: "Firefox", percentage: 12 },
    { name: "Edge", percentage: 8 },
    { name: "Other", percentage: 4 },
  ];

  let activeSubTab = $state("content");
</script>

<div class="space-y-6">
  <!-- Header -->
  <div class="flex items-center justify-between">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight">Analytics</h1>
      <p class="text-sm text-muted-foreground">
        Content performance for {app.currentSpace?.name ?? "your space"}
      </p>
    </div>
    <div class="flex items-center gap-2">
      <Select.Root type="single" value={period} onValueChange={(v) => { if (v) period = v; }}>
        <Select.Trigger class="w-32">
          <CalendarDays class="mr-2 size-4" />
          {period === "24h" ? "24 hours" : period === "7d" ? "7 days" : "30 days"}
        </Select.Trigger>
        <Select.Content>
          <Select.Item value="24h">Last 24 hours</Select.Item>
          <Select.Item value="7d">Last 7 days</Select.Item>
          <Select.Item value="30d">Last 30 days</Select.Item>
        </Select.Content>
      </Select.Root>
    </div>
  </div>

  <!-- Overview Cards -->
  <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
    {#each overviewCards as card}
      <Card.Root>
        <Card.Header class="flex flex-row items-center justify-between pb-2">
          <Card.Title class="text-sm font-medium">{card.label}</Card.Title>
          <card.icon class="size-4 text-muted-foreground" />
        </Card.Header>
        <Card.Content>
          <div class="text-2xl font-bold">{card.value}</div>
          <div class="flex items-center gap-1 text-xs">
            {#if card.trend === "up"}
              <ArrowUpRight class="size-3 text-green-600" />
              <span class="text-green-600">{card.change}</span>
            {:else}
              <ArrowDownRight class="size-3 text-red-500" />
              <span class="text-red-500">{card.change}</span>
            {/if}
            <span class="text-muted-foreground">vs previous period</span>
          </div>
        </Card.Content>
      </Card.Root>
    {/each}
  </div>

  <!-- Page views chart (CSS-only bar chart) -->
  <Card.Root>
    <Card.Header>
      <Card.Title>Page Views Over Time</Card.Title>
      <Card.Description>
        {period === "24h" ? "Hourly" : "Daily"} page views and unique visitors
      </Card.Description>
    </Card.Header>
    <Card.Content>
      <div class="flex items-end gap-1" style="height: 200px;">
        {#each chartData as point}
          <div class="group relative flex flex-1 flex-col items-center justify-end" style="height: 100%;">
            <!-- Bar -->
            <div
              class="w-full rounded-t bg-primary/20 transition-colors group-hover:bg-primary/40"
              style="height: {(point.views / maxViews) * 100}%;"
            >
              <div
                class="w-full rounded-t bg-primary transition-all"
                style="height: {(point.visitors / point.views) * 100}%;"
              ></div>
            </div>
            <!-- Tooltip -->
            <div class="absolute -top-16 left-1/2 z-10 hidden -translate-x-1/2 rounded-md bg-popover px-3 py-2 text-xs shadow-md group-hover:block">
              <p class="font-medium">{point.label}</p>
              <p class="text-muted-foreground">{point.views.toLocaleString()} views</p>
              <p class="text-muted-foreground">{point.visitors.toLocaleString()} visitors</p>
            </div>
          </div>
        {/each}
      </div>
      <div class="mt-2 flex justify-between text-[10px] text-muted-foreground">
        <span>{chartData[0]?.label}</span>
        <span>{chartData[Math.floor(chartData.length / 2)]?.label}</span>
        <span>{chartData[chartData.length - 1]?.label}</span>
      </div>
      <div class="mt-3 flex items-center gap-4 text-xs text-muted-foreground">
        <div class="flex items-center gap-1.5">
          <div class="size-2.5 rounded bg-primary/20"></div>
          <span>Page Views</span>
        </div>
        <div class="flex items-center gap-1.5">
          <div class="size-2.5 rounded bg-primary"></div>
          <span>Unique Visitors</span>
        </div>
      </div>
    </Card.Content>
  </Card.Root>

  <!-- Bottom section: content + referrers + devices -->
  <div class="grid gap-6 lg:grid-cols-3">
    <!-- Top Content -->
    <Card.Root class="lg:col-span-2">
      <Card.Header>
        <div class="flex items-center justify-between">
          <div>
            <Card.Title>Top Content</Card.Title>
            <Card.Description>Most viewed entries across collections</Card.Description>
          </div>
        </div>
      </Card.Header>
      <Card.Content>
        <div class="space-y-1">
          <div class="flex items-center gap-4 py-2 text-xs font-medium text-muted-foreground">
            <span class="w-6 text-center">#</span>
            <span class="flex-1">Entry</span>
            <span class="w-20 text-right">Views</span>
            <span class="w-16 text-right">Trend</span>
          </div>
          {#each topContent as item, i}
            <div class="flex items-center gap-4 rounded-md py-2 text-sm hover:bg-muted/50">
              <span class="w-6 text-center text-xs text-muted-foreground">{i + 1}</span>
              <div class="min-w-0 flex-1">
                <p class="truncate font-medium">{item.title}</p>
                <Badge variant="outline" class="mt-0.5 text-[10px]">
                  {item.collection}
                </Badge>
              </div>
              <span class="w-20 text-right font-mono text-xs">
                {item.views.toLocaleString()}
              </span>
              <span class="flex w-16 items-center justify-end gap-1 text-xs {item.trend >= 0 ? 'text-green-600' : 'text-red-500'}">
                {#if item.trend >= 0}
                  <TrendingUp class="size-3" />
                {:else}
                  <TrendingDown class="size-3" />
                {/if}
                {item.trend > 0 ? "+" : ""}{item.trend}%
              </span>
            </div>
          {/each}
        </div>
      </Card.Content>
    </Card.Root>

    <!-- Right column: Referrers + Devices -->
    <div class="space-y-6">
      <!-- Top Referrers -->
      <Card.Root>
        <Card.Header>
          <Card.Title class="text-sm">Top Referrers</Card.Title>
        </Card.Header>
        <Card.Content class="space-y-3">
          {#each topReferrers as ref}
            <div class="space-y-1">
              <div class="flex items-center justify-between text-sm">
                <span class="flex items-center gap-1.5">
                  <Globe class="size-3 text-muted-foreground" />
                  {ref.source}
                </span>
                <span class="font-mono text-xs text-muted-foreground">
                  {ref.visits.toLocaleString()}
                </span>
              </div>
              <div class="h-1.5 w-full rounded-full bg-muted">
                <div
                  class="h-1.5 rounded-full bg-primary/60"
                  style="width: {ref.percentage}%;"
                ></div>
              </div>
            </div>
          {/each}
        </Card.Content>
      </Card.Root>

      <!-- Devices -->
      <Card.Root>
        <Card.Header>
          <Card.Title class="text-sm">Devices</Card.Title>
        </Card.Header>
        <Card.Content class="space-y-3">
          {#each devices as device}
            <div class="flex items-center gap-3">
              <device.icon class="size-4 text-muted-foreground" />
              <div class="flex-1">
                <div class="flex items-center justify-between text-sm">
                  <span>{device.type}</span>
                  <span class="text-xs text-muted-foreground">{device.percentage}%</span>
                </div>
                <div class="mt-1 h-1.5 w-full rounded-full bg-muted">
                  <div
                    class="h-1.5 rounded-full bg-primary/60"
                    style="width: {device.percentage}%;"
                  ></div>
                </div>
              </div>
            </div>
          {/each}

          <div class="border-t pt-3">
            <p class="mb-2 text-xs font-medium text-muted-foreground">Browsers</p>
            <div class="flex gap-1">
              {#each browsers as browser}
                <div
                  class="h-2 rounded-full bg-primary transition-all"
                  style="width: {browser.percentage}%; opacity: {0.3 + (browser.percentage / 100) * 0.7};"
                  title="{browser.name}: {browser.percentage}%"
                ></div>
              {/each}
            </div>
            <div class="mt-2 flex flex-wrap gap-x-3 gap-y-1 text-[10px] text-muted-foreground">
              {#each browsers as browser}
                <span>{browser.name} {browser.percentage}%</span>
              {/each}
            </div>
          </div>
        </Card.Content>
      </Card.Root>
    </div>
  </div>

  <!-- Prototype notice -->
  <Card.Root class="border-dashed">
    <Card.Content class="py-4">
      <p class="text-center text-xs text-muted-foreground">
        Analytics data shown above is a prototype with sample data.
        Connect your analytics provider in Settings to see real metrics.
      </p>
    </Card.Content>
  </Card.Root>
</div>
