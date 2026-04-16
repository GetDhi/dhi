<script lang="ts">
  import { untrack } from "svelte";
  import { app } from "$lib/stores/app.svelte";
  import { navigate } from "$lib/router";
  import {
    launchReadinessApi,
    type LaunchQueueSummary,
    type LaunchReadinessSummary,
  } from "$lib/api/launch-readiness";
  import * as Card from "$lib/components/ui/card";
  import * as Table from "$lib/components/ui/table";
  import { Badge } from "$lib/components/ui/badge";
  import { Button } from "$lib/components/ui/button";
  import { Separator } from "$lib/components/ui/separator";
  import {
    BUILTIN_DOCUMENT_NODE_DEFINITIONS,
    BUILTIN_DOCUMENT_NODE_SURFACES,
  } from "$lib/editor/document-node-support";
  import {
    ArrowRight,
    CheckCircle2,
    CircleAlert,
    Gauge,
    Loader2,
    Rocket,
    ShieldAlert,
    ShieldCheck,
    UsersRound,
    Workflow,
    Wrench,
  } from "@lucide/svelte";

  interface CapabilityAuditRow {
    label: string;
    requirement: string;
    supported: boolean;
    description: string;
    href: string;
  }

  let loading = $state(false);
  let refreshNonce = $state(0);
  let requestKey = $state("");
  let error = $state("");
  let summary = $state<LaunchReadinessSummary | null>(null);

  const capabilities = $derived(app.currentSpace?.capabilities);
  const currentSpaceSlug = $derived(app.currentSpace?.slug ?? "");

  $effect(() => {
    const nextKey = `${currentSpaceSlug}:${refreshNonce}`;
    if (!currentSpaceSlug) {
      requestKey = "";
      summary = null;
      error = "";
      loading = false;
      return;
    }
    if (requestKey === nextKey) return;
    requestKey = nextKey;
    untrack(() => {
      void loadLaunchReadiness(nextKey, currentSpaceSlug);
    });
  });

  async function loadLaunchReadiness(targetKey: string, spaceSlug: string) {
    loading = true;
    error = "";
    try {
      const response = await launchReadinessApi.summary(spaceSlug);
      if (requestKey !== targetKey) return;
      summary = response.summary;
    } catch (loadError) {
      if (requestKey !== targetKey) return;
      error = loadError instanceof Error ? loadError.message : "Failed to load launch-readiness data.";
    } finally {
      if (requestKey === targetKey) {
        loading = false;
      }
    }
  }

  function statById(id: string): LaunchQueueSummary | undefined {
    return summary?.queues.find((stat) => stat.id === id);
  }

  const readinessSignals = $derived.by(() => {
    const blockers = summary?.acceptance.filter((item) => item.status === "blocked").length ?? 0;
    const warnings = summary?.acceptance.filter((item) => item.status === "attention").length ?? 0;

    if (blockers > 0) {
      return {
        tone: "destructive" as const,
        label: "Launch at risk",
        summary: `${blockers} acceptance area${blockers === 1 ? "" : "s"} are currently blocking launch, based on the server-side launch audit.`,
      };
    }
    if (warnings > 0) {
      return {
        tone: "secondary" as const,
        label: "Launch needs attention",
        summary: `${warnings} acceptance area${warnings === 1 ? "" : "s"} still need attention, but none are currently marked as hard blockers.`,
      };
    }
    return {
      tone: "default" as const,
      label: "Launch ready",
      summary: "The supported editor, workflow, collaboration, accessibility, and delivery checks are currently clear of blocking launch signals.",
    };
  });

  const acceptanceRows = $derived(summary?.acceptance ?? []);

  const capabilityAudit = $derived.by<CapabilityAuditRow[]>(() => [
    {
      label: "Review and triage launch blockers",
      requirement: "review_entries / manage_contributions",
      supported: !!(capabilities?.review_entries || capabilities?.manage_contributions),
      description: "Open blocker queues, request fixes, and keep launch work moving.",
      href: "/launch-readiness",
    },
    {
      label: "Approve content",
      requirement: "approve_entries",
      supported: !!capabilities?.approve_entries,
      description: "Move required-review entries to an approvable state before launch.",
      href: "/launch-readiness",
    },
    {
      label: "Resolve review threads",
      requirement: "resolve_reviews",
      supported: !!capabilities?.resolve_reviews,
      description: "Close out suggestion and blocker threads from the workstation.",
      href: "/launch-readiness",
    },
    {
      label: "Publish and schedule launch content",
      requirement: "publish_entries / schedule_entries",
      supported: !!(capabilities?.publish_entries || capabilities?.schedule_entries),
      description: "Control the final live transition once launch content is approved.",
      href: "/launch-readiness",
    },
    {
      label: "Restore rollback versions",
      requirement: "restore_versions",
      supported: !!capabilities?.restore_versions,
      description: "Recover a safe baseline if launch review catches a late regression.",
      href: "/launch-readiness",
    },
    {
      label: "Export static output",
      requirement: "export_data",
      supported: !!capabilities?.export_data,
      description: "Run delivery-side export checks against the current content model.",
      href: "/export",
    },
    {
      label: "Inspect collaboration health",
      requirement: "read_admin",
      supported: !!capabilities?.read_admin,
      description: "Review active document sessions, degraded runtime health, and recovery notices.",
      href: "/collaboration",
    },
    {
      label: "Check audit and automation trails",
      requirement: "view_audit_logs / manage_automation",
      supported: !!(capabilities?.view_audit_logs || capabilities?.manage_automation),
      description: "Confirm launch flows and governance events are visible to operators.",
      href: "/automation/audit-log",
    },
  ]);

  const blockedCapabilities = $derived.by(() =>
    capabilityAudit.filter((item) => !item.supported),
  );

  const supportedCapabilities = $derived.by(() =>
    capabilityAudit.filter((item) => item.supported),
  );

  function refresh() {
    refreshNonce += 1;
  }

  function toneVariant(
    tone: "supported" | "attention" | "blocked",
  ): "default" | "secondary" | "destructive" {
    switch (tone) {
      case "supported":
        return "default";
      case "attention":
        return "secondary";
      default:
        return "destructive";
    }
  }

  function readinessVariant() {
    if (readinessSignals.tone === "default") return "default";
    if (readinessSignals.tone === "secondary") return "secondary";
    return "destructive";
  }
</script>

<div class="space-y-8">
  <div class="flex flex-col gap-4 md:flex-row md:items-start md:justify-between">
    <div>
      <div class="flex flex-wrap items-center gap-2">
        <Badge variant={readinessVariant()}>
          <Rocket class="mr-1.5 size-3.5" />
          {readinessSignals.label}
        </Badge>
        <Badge variant="outline">Launch readiness bundle</Badge>
      </div>
      <h1 class="mt-3 text-2xl font-semibold tracking-tight">Launch Readiness</h1>
      <p class="mt-2 max-w-3xl text-sm text-muted-foreground">
        This page turns the final launch gate into an operator surface. We are pulling a cached server-backed summary of
        workflow, collaboration, accessibility, performance, and compatibility evidence from the editor platform instead
        of checking boxes by hand.
      </p>
    </div>
    <div class="flex flex-wrap items-center gap-2">
      <Button variant="outline" onclick={() => navigate("/collaboration")}>
        Collaboration
      </Button>
      <Button variant="outline" onclick={() => navigate("/extensions")}>
        Extensions
      </Button>
      <Button variant="outline" onclick={refresh} disabled={loading}>
        {#if loading}
          <Loader2 class="mr-2 size-4 animate-spin" />
          Refreshing
        {:else}
          Refresh audit
        {/if}
      </Button>
    </div>
  </div>

  {#if !app.currentSpace}
    <Card.Root>
      <Card.Content class="py-10 text-center">
        <p class="text-sm text-muted-foreground">
          Select a space before running launch readiness.
        </p>
      </Card.Content>
    </Card.Root>
  {:else}
    <Card.Root class="border-primary/25 bg-gradient-to-br from-card via-card to-primary/5">
      <Card.Header class="gap-2">
        <div class="flex flex-wrap items-center gap-2">
          <Card.Title class="text-xl">Readiness summary</Card.Title>
          <Badge variant={readinessVariant()}>{readinessSignals.label}</Badge>
        </div>
        <Card.Description>{readinessSignals.summary}</Card.Description>
      </Card.Header>
      <Card.Content class="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
        <div class="rounded-lg border bg-background/80 p-4">
          <div class="flex items-center gap-2 text-sm font-medium">
            <Wrench class="size-4 text-muted-foreground" />
            Supported document model
          </div>
          <p class="mt-2 text-2xl font-semibold">
            {BUILTIN_DOCUMENT_NODE_DEFINITIONS.length}
          </p>
          <p class="mt-1 text-xs text-muted-foreground">
            built-in node types native across {BUILTIN_DOCUMENT_NODE_SURFACES.length} surfaces
          </p>
        </div>
        <div class="rounded-lg border bg-background/80 p-4">
          <div class="flex items-center gap-2 text-sm font-medium">
            <Workflow class="size-4 text-muted-foreground" />
            Governance pressure
          </div>
          <p class="mt-2 text-2xl font-semibold">
            {(statById("overdue_review")?.total ?? 0) + (statById("escalated_review")?.total ?? 0) + (statById("stale_triage")?.total ?? 0) + (statById("escalated_triage")?.total ?? 0)}
          </p>
          <p class="mt-1 text-xs text-muted-foreground">
            overdue or escalated review / contribution items across collections
          </p>
        </div>
        <div class="rounded-lg border bg-background/80 p-4">
          <div class="flex items-center gap-2 text-sm font-medium">
            <UsersRound class="size-4 text-muted-foreground" />
            Collaboration runtime
          </div>
          <p class="mt-2 text-2xl font-semibold">
            {summary?.collaboration.document_realtime.active_count ?? 0}
          </p>
          <p class="mt-1 text-xs text-muted-foreground">
            active document session{(summary?.collaboration.document_realtime.active_count ?? 0) === 1 ? "" : "s"} • {(summary?.collaboration.document_realtime.degraded_count ?? 0)} degraded
          </p>
        </div>
        <div class="rounded-lg border bg-background/80 p-4">
          <div class="flex items-center gap-2 text-sm font-medium">
            <ShieldAlert class="size-4 text-muted-foreground" />
            Server audit
          </div>
          <p class="mt-2 text-2xl font-semibold">{summary?.meta.queue_query_count ?? 0}</p>
          <p class="mt-1 text-xs text-muted-foreground">
            queue scans condensed behind one cached admin summary across {summary?.meta.collection_count ?? 0} collection{(summary?.meta.collection_count ?? 0) === 1 ? "" : "s"}
          </p>
        </div>
      </Card.Content>
    </Card.Root>

    {#if error}
      <Card.Root class="border-destructive/40">
        <Card.Content class="flex items-start gap-3 py-5">
          <CircleAlert class="mt-0.5 size-5 text-destructive" />
          <div>
            <p class="font-medium text-destructive">Launch audit failed to load</p>
            <p class="mt-1 text-sm text-muted-foreground">{error}</p>
          </div>
        </Card.Content>
      </Card.Root>
    {/if}

    <div class="grid gap-6 xl:grid-cols-[1.4fr_1fr]">
      <Card.Root>
        <Card.Header>
          <Card.Title>Acceptance matrix</Card.Title>
          <Card.Description>
            Server-defined launch checks with explicit evidence, so the matrix comes from the platform contract instead of route-local heuristics.
          </Card.Description>
        </Card.Header>
        <Card.Content>
          <Table.Root>
            <Table.Header>
              <Table.Row>
                <Table.Head>Area</Table.Head>
                <Table.Head>Summary</Table.Head>
                <Table.Head>Evidence</Table.Head>
                <Table.Head class="w-[160px]">Launch status</Table.Head>
              </Table.Row>
            </Table.Header>
            <Table.Body>
              {#each acceptanceRows as row}
                <Table.Row>
                  <Table.Cell class="align-top">
                    <div class="space-y-1">
                      <p class="font-medium">{row.label}</p>
                      <p class="text-xs uppercase tracking-[0.12em] text-muted-foreground">
                        {row.category}
                      </p>
                      {#if row.action_href}
                        <button
                          type="button"
                          class="inline-flex items-center gap-1 text-xs text-primary hover:underline"
                          onclick={() => navigate(row.action_href!)}
                        >
                          {row.action_label}
                          <ArrowRight class="size-3.5" />
                        </button>
                      {/if}
                    </div>
                  </Table.Cell>
                  <Table.Cell class="align-top text-sm text-muted-foreground">
                    {row.summary}
                  </Table.Cell>
                  <Table.Cell class="align-top text-sm text-muted-foreground">
                    <ul class="space-y-1">
                      {#each row.evidence as item}
                        <li>{item}</li>
                      {/each}
                    </ul>
                  </Table.Cell>
                  <Table.Cell class="align-top">
                    <Badge variant={toneVariant(row.status)}>
                      {row.status === "supported" ? "Supported" : row.status === "attention" ? "Attention" : "Blocked"}
                    </Badge>
                  </Table.Cell>
                </Table.Row>
              {/each}
            </Table.Body>
          </Table.Root>
        </Card.Content>
      </Card.Root>

      <Card.Root>
        <Card.Header>
          <Card.Title>Accessibility and performance outcomes</Card.Title>
          <Card.Description>
            These checks are part of the server-backed launch summary, not just narrative copy on the route.
          </Card.Description>
        </Card.Header>
        <Card.Content class="space-y-4">
          <div class="rounded-lg border bg-muted/20 p-4">
            <div class="flex items-center gap-2 font-medium">
              <ShieldCheck class="size-4 text-muted-foreground" />
              {summary?.accessibility.label ?? "Accessibility validation"}
            </div>
            <p class="mt-2 text-sm text-muted-foreground">{summary?.accessibility.summary}</p>
            <ul class="mt-3 space-y-1 text-xs text-muted-foreground">
              {#each summary?.accessibility.evidence ?? [] as item}
                <li>{item}</li>
              {/each}
            </ul>
          </div>
          <div class="rounded-lg border bg-muted/20 p-4">
            <div class="flex items-center gap-2 font-medium">
              <Gauge class="size-4 text-muted-foreground" />
              {summary?.performance.label ?? "Performance validation"}
            </div>
            <p class="mt-2 text-sm text-muted-foreground">{summary?.performance.summary}</p>
            <ul class="mt-3 space-y-1 text-xs text-muted-foreground">
              {#each summary?.performance.evidence ?? [] as item}
                <li>{item}</li>
              {/each}
            </ul>
          </div>
          <div class="rounded-lg border bg-muted/20 p-4">
            <div class="flex items-center gap-2 font-medium">
              <Rocket class="size-4 text-muted-foreground" />
              Final launch audit
            </div>
            <p class="mt-2 text-sm text-muted-foreground">
              Generated {summary?.meta.generated_at ? new Date(summary.meta.generated_at).toLocaleString() : "just now"} from a {summary?.meta.source === "server_aggregate" ? "server aggregate" : "launch summary"} with a {summary?.meta.cache_state === "hit" ? "warm" : "fresh"} cache.
            </p>
          </div>
        </Card.Content>
      </Card.Root>
    </div>

    <div class="grid gap-6 xl:grid-cols-[1.15fr_1fr]">
      <Card.Root>
        <Card.Header>
          <Card.Title>Live launch risks</Card.Title>
          <Card.Description>
            Queue-driven risks gathered from the same review, contribution, and collaboration surfaces the team already uses.
          </Card.Description>
        </Card.Header>
        <Card.Content class="space-y-4">
          {#each summary?.queues ?? [] as stat}
            <div class="rounded-lg border p-4">
              <div class="flex flex-col gap-3 md:flex-row md:items-start md:justify-between">
                <div class="space-y-1">
                  <div class="flex flex-wrap items-center gap-2">
                    <p class="font-medium">{stat.label}</p>
                    <Badge variant={stat.total > 0 ? "secondary" : "outline"}>
                      {stat.total}
                    </Badge>
                    {#if stat.errored_collections.length > 0}
                      <Badge variant="outline">
                        {stat.errored_collections.length} unavailable
                      </Badge>
                    {/if}
                  </div>
                  <p class="text-sm text-muted-foreground">{stat.description}</p>
                </div>
                {#if stat.affected_collections[0]}
                  <Button variant="outline" size="sm" onclick={() => navigate(stat.affected_collections[0].href)}>
                    Open {stat.affected_collections[0].label}
                  </Button>
                {/if}
              </div>

              {#if stat.affected_collections.length > 0}
                <div class="mt-3 flex flex-wrap gap-2">
                  {#each stat.affected_collections.slice(0, 6) as collection}
                    <button
                      type="button"
                      class="inline-flex items-center gap-2 rounded-full border px-3 py-1 text-xs text-muted-foreground transition hover:border-primary hover:text-foreground"
                      onclick={() => navigate(collection.href)}
                    >
                      <span class="font-medium text-foreground">{collection.label}</span>
                      <span>{collection.total}</span>
                    </button>
                  {/each}
                </div>
              {:else}
                <p class="mt-3 text-xs text-muted-foreground">
                  No affected collections right now.
                </p>
              {/if}
            </div>
          {/each}
        </Card.Content>
      </Card.Root>

      <Card.Root>
        <Card.Header>
          <Card.Title>Extension and collaboration health</Card.Title>
          <Card.Description>
            Extra delivery and runtime context that usually surfaces late in launch week.
          </Card.Description>
        </Card.Header>
        <Card.Content class="space-y-4">
          <div class="rounded-lg border p-4">
            <div class="flex items-center justify-between gap-3">
              <div>
                <p class="font-medium">Extension surfaces</p>
                <p class="mt-1 text-sm text-muted-foreground">
                  {(summary?.extensions.total ?? 0) > 0
                    ? `${summary?.extensions.complete ?? 0} complete • ${summary?.extensions.partial ?? 0} partial • ${summary?.extensions.unsupported ?? 0} unsupported`
                    : "No extension block types installed"}
                </p>
              </div>
              <Badge variant={(summary?.extensions.unsupported ?? 0) > 0 ? "destructive" : (summary?.extensions.partial ?? 0) > 0 ? "secondary" : "default"}>
                {summary?.extensions.total || 0} block type{(summary?.extensions.total || 0) === 1 ? "" : "s"}
              </Badge>
            </div>
            <p class="mt-3 text-xs text-muted-foreground">
              {(summary?.extensions.total ?? 0) > 0
                ? `${summary?.extensions.fallback_surface_count ?? 0} fallback surfaces and ${summary?.extensions.missing_surface_count ?? 0} missing surfaces remain in the extension matrix.`
                : "Built-in document nodes are carrying the current content model without extension block additions."}
            </p>
          </div>

          <div class="rounded-lg border p-4">
            <div class="flex items-center justify-between gap-3">
              <div>
                <p class="font-medium">Realtime collaboration</p>
                <p class="mt-1 text-sm text-muted-foreground">
                  {summary?.collaboration.settings.realtime_enabled
                    ? "CRDT sessions are enabled in collaboration settings."
                    : "Realtime collaboration is disabled for this space."}
                </p>
              </div>
              <Badge
                variant={
                  !summary?.collaboration.settings.realtime_enabled || (summary?.collaboration.document_realtime.degraded_count ?? 0) > 0
                    ? "destructive"
                    : (summary?.collaboration.document_realtime.stale_count ?? 0) > 0
                      ? "secondary"
                      : "default"
                }
              >
                {(summary?.collaboration.document_realtime.active_count ?? 0)} active
              </Badge>
            </div>
            <p class="mt-3 text-xs text-muted-foreground">
              {(summary?.collaboration.document_realtime.healthy_count ?? 0)} healthy • {(summary?.collaboration.document_realtime.pending_count ?? 0)} pending • {(summary?.collaboration.document_realtime.stale_count ?? 0)} stale • {(summary?.collaboration.document_realtime.degraded_count ?? 0)} degraded
            </p>
          </div>
        </Card.Content>
      </Card.Root>
    </div>

    <div class="grid gap-6 xl:grid-cols-2">
      <Card.Root>
        <Card.Header>
          <Card.Title>Supported launch operations</Card.Title>
          <Card.Description>
            What the current role can do directly in this space right now.
          </Card.Description>
        </Card.Header>
        <Card.Content class="space-y-3">
          {#each supportedCapabilities as item}
            <div class="rounded-lg border p-4">
              <div class="flex items-start justify-between gap-3">
                <div>
                  <div class="flex items-center gap-2">
                    <CheckCircle2 class="size-4 text-emerald-500" />
                    <p class="font-medium">{item.label}</p>
                  </div>
                  <p class="mt-1 text-sm text-muted-foreground">{item.description}</p>
                </div>
                <Button variant="ghost" size="sm" onclick={() => navigate(item.href)}>
                  Open
                </Button>
              </div>
            </div>
          {/each}
          {#if supportedCapabilities.length === 0}
            <p class="text-sm text-muted-foreground">
              This role currently does not expose any of the launch operations audited here.
            </p>
          {/if}
        </Card.Content>
      </Card.Root>

      <Card.Root>
        <Card.Header>
          <Card.Title>Blocked by current role</Card.Title>
          <Card.Description>
            Capabilities that still need an admin or space owner before launch day.
          </Card.Description>
        </Card.Header>
        <Card.Content class="space-y-3">
          {#each blockedCapabilities as item}
            <div class="rounded-lg border border-amber-200 bg-amber-50/50 p-4 dark:border-amber-900 dark:bg-amber-950/20">
              <div class="flex items-start gap-2">
                <CircleAlert class="mt-0.5 size-4 text-amber-600 dark:text-amber-400" />
                <div>
                  <p class="font-medium">{item.label}</p>
                  <p class="mt-1 text-sm text-muted-foreground">{item.description}</p>
                  <p class="mt-2 text-xs text-muted-foreground">
                    Requires: <span class="font-medium text-foreground">{item.requirement}</span>
                  </p>
                </div>
              </div>
            </div>
          {/each}
          {#if blockedCapabilities.length === 0}
            <div class="rounded-lg border border-emerald-200 bg-emerald-50/60 p-4 dark:border-emerald-900 dark:bg-emerald-950/20">
              <div class="flex items-start gap-2">
                <ShieldCheck class="mt-0.5 size-4 text-emerald-600 dark:text-emerald-400" />
                <div>
                  <p class="font-medium">No role-based blockers in this audit</p>
                  <p class="mt-1 text-sm text-muted-foreground">
                    The current role can access every launch operation tracked on this page.
                  </p>
                </div>
              </div>
            </div>
          {/if}
        </Card.Content>
      </Card.Root>
    </div>

    <Separator />

    <div class="flex flex-col gap-2 text-sm text-muted-foreground md:flex-row md:items-center md:justify-between">
      <p>
        Launch readiness is now grounded in explicit acceptance checks, live queue pressure, CRDT runtime health, accessibility evidence, performance evidence, and role capability gaps.
      </p>
      <Button variant="outline" size="sm" onclick={() => navigate("/settings")}>
        Review space settings
      </Button>
    </div>
  {/if}
</div>
