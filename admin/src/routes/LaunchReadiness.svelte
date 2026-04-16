<script lang="ts">
  import { untrack } from "svelte";
  import { app } from "$lib/stores/app.svelte";
  import { navigate } from "$lib/router";
  import { contentApi, type ListEntriesParams } from "$lib/api/content";
  import { collaborationApi, type CollaborationSnapshot } from "$lib/api/collaboration";
  import { extensionsApi, type Extension } from "$lib/api/extensions";
  import * as Card from "$lib/components/ui/card";
  import * as Table from "$lib/components/ui/table";
  import { Badge } from "$lib/components/ui/badge";
  import { Button } from "$lib/components/ui/button";
  import { Separator } from "$lib/components/ui/separator";
  import { auditExtensionBlocks } from "$lib/editor/extension-support-audit";
  import {
    BUILTIN_DOCUMENT_NODE_DEFINITIONS,
    BUILTIN_DOCUMENT_NODE_SURFACES,
    builtinDocumentNodeSurfaceSummary,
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

  type LaunchQueueKey =
    | "blocked_threads"
    | "pending_suggestions"
    | "overdue_review"
    | "escalated_review"
    | "stale_triage"
    | "escalated_triage"
    | "recovery_recommended";

  interface QueueCollectionSummary {
    name: string;
    label: string;
    total: number;
    href: string;
  }

  interface QueueStat {
    id: LaunchQueueKey;
    label: string;
    description: string;
    total: number;
    affectedCollections: QueueCollectionSummary[];
    erroredCollections: string[];
  }

  interface AcceptanceRow {
    area: string;
    coverage: string;
    launchStatus: "supported" | "attention" | "blocked";
    signal: string;
    actionLabel?: string;
    actionHref?: string;
  }

  interface CapabilityAuditRow {
    label: string;
    requirement: string;
    supported: boolean;
    description: string;
    href: string;
  }

  interface QueueSpec {
    id: LaunchQueueKey;
    label: string;
    description: string;
    params: ListEntriesParams;
  }

  const queueSpecs: QueueSpec[] = [
    {
      id: "blocked_threads",
      label: "Blocked by open review threads",
      description: "Entries that still have unresolved review blockers.",
      params: { review_queue: "blocked_by_open_threads", page: 1, limit: 1 },
    },
    {
      id: "pending_suggestions",
      label: "Pending suggestions",
      description: "Entries where suggestion decisions still need reviewer or author action.",
      params: { review_queue: "pending_suggestions", page: 1, limit: 1 },
    },
    {
      id: "overdue_review",
      label: "Overdue review",
      description: "Entries that are past their review SLA but not yet escalated.",
      params: { review_queue: "overdue_review", page: 1, limit: 1 },
    },
    {
      id: "escalated_review",
      label: "Escalated review",
      description: "Entries that have crossed the review escalation threshold.",
      params: { review_queue: "escalated_review", page: 1, limit: 1 },
    },
    {
      id: "stale_triage",
      label: "Stale contribution triage",
      description: "Contribution submissions waiting too long for a decision.",
      params: { contribution_queue: "stale_triage", page: 1, limit: 1 },
    },
    {
      id: "escalated_triage",
      label: "Escalated contribution triage",
      description: "Contribution inbox items that have crossed the escalation threshold.",
      params: { contribution_queue: "escalated_triage", page: 1, limit: 1 },
    },
    {
      id: "recovery_recommended",
      label: "Recovery recommended",
      description: "Document sessions where persisted recovery should be reviewed before launch.",
      params: { editing_queue: "recovery_recommended", page: 1, limit: 1 },
    },
  ];

  let loading = $state(false);
  let refreshNonce = $state(0);
  let requestKey = $state("");
  let error = $state("");
  let queueStats = $state<QueueStat[]>([]);
  let collaborationSnapshot = $state<CollaborationSnapshot | null>(null);
  let extensions = $state<Extension[]>([]);

  const capabilities = $derived(app.currentSpace?.capabilities);
  const currentSpaceSlug = $derived(app.currentSpace?.slug ?? "");
  const collectionCount = $derived(app.collections.length);

  $effect(() => {
    const nextKey = `${currentSpaceSlug}:${collectionCount}:${refreshNonce}`;
    if (!currentSpaceSlug) {
      requestKey = "";
      queueStats = [];
      collaborationSnapshot = null;
      extensions = [];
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
      const [queueResults, snapshotResult, extensionsResult] = await Promise.all([
        loadQueueStats(spaceSlug),
        collaborationApi.snapshot(spaceSlug),
        extensionsApi.list(spaceSlug),
      ]);
      if (requestKey !== targetKey) return;
      queueStats = queueResults;
      collaborationSnapshot = snapshotResult.snapshot;
      extensions = extensionsResult.extensions ?? [];
    } catch (loadError) {
      if (requestKey !== targetKey) return;
      error = loadError instanceof Error ? loadError.message : "Failed to load launch-readiness data.";
    } finally {
      if (requestKey === targetKey) {
        loading = false;
      }
    }
  }

  async function loadQueueStats(spaceSlug: string): Promise<QueueStat[]> {
    const collections = app.collections.slice();
    if (collections.length === 0) {
      return queueSpecs.map((spec) => ({
        id: spec.id,
        label: spec.label,
        description: spec.description,
        total: 0,
        affectedCollections: [],
        erroredCollections: [],
      }));
    }

    return Promise.all(
      queueSpecs.map(async (spec) => {
        const collectionResults = await Promise.all(
          collections.map(async (collection) => {
            try {
              const response = await contentApi.list(spaceSlug, collection.name, spec.params);
              return {
                label: collection.label || collection.name,
                name: collection.name,
                total: response.total ?? 0,
                errored: false,
              };
            } catch {
              return {
                label: collection.label || collection.name,
                name: collection.name,
                total: 0,
                errored: true,
              };
            }
          }),
        );

        const affectedCollections = collectionResults
          .filter((result) => result.total > 0)
          .sort((left, right) => right.total - left.total)
          .map((result) => ({
            name: result.name,
            label: result.label,
            total: result.total,
            href: queueHref(spec.id, result.name),
          }));

        return {
          id: spec.id,
          label: spec.label,
          description: spec.description,
          total: affectedCollections.reduce((sum, result) => sum + result.total, 0),
          affectedCollections,
          erroredCollections: collectionResults
            .filter((result) => result.errored)
            .map((result) => result.label),
        };
      }),
    );
  }

  function queueHref(id: LaunchQueueKey, collectionName: string): string {
    switch (id) {
      case "blocked_threads":
        return `/content/${collectionName}?review_queue=blocked_by_open_threads`;
      case "pending_suggestions":
        return `/content/${collectionName}?review_queue=pending_suggestions`;
      case "overdue_review":
        return `/content/${collectionName}?review_queue=overdue_review`;
      case "escalated_review":
        return `/content/${collectionName}?review_queue=escalated_review`;
      case "stale_triage":
        return `/content/${collectionName}?contribution_queue=stale_triage`;
      case "escalated_triage":
        return `/content/${collectionName}?contribution_queue=escalated_triage`;
      case "recovery_recommended":
        return `/content/${collectionName}?editing_queue=recovery_recommended`;
    }
  }

  function statById(id: LaunchQueueKey): QueueStat | undefined {
    return queueStats.find((stat) => stat.id === id);
  }

  const extensionBlockTypes = $derived.by(() =>
    extensions.flatMap((extension) => extension.block_types ?? []),
  );

  const extensionAudit = $derived.by(() => auditExtensionBlocks(extensionBlockTypes));

  const readinessSignals = $derived.by(() => {
    const blockedThreads = statById("blocked_threads")?.total ?? 0;
    const pendingSuggestions = statById("pending_suggestions")?.total ?? 0;
    const overdueReview = statById("overdue_review")?.total ?? 0;
    const escalatedReview = statById("escalated_review")?.total ?? 0;
    const staleTriage = statById("stale_triage")?.total ?? 0;
    const escalatedTriage = statById("escalated_triage")?.total ?? 0;
    const recoveryRecommended = statById("recovery_recommended")?.total ?? 0;
    const degradedRealtime = collaborationSnapshot?.document_realtime.degraded_count ?? 0;
    const staleRealtime = collaborationSnapshot?.document_realtime.stale_count ?? 0;

    const blockers =
      escalatedReview +
      escalatedTriage +
      recoveryRecommended +
      degradedRealtime +
      extensionAudit.unsupported;
    const warnings =
      blockedThreads +
      pendingSuggestions +
      overdueReview +
      staleTriage +
      staleRealtime +
      extensionAudit.partial;

    if (blockers > 0) {
      return {
        tone: "destructive" as const,
        label: "Launch at risk",
        summary: `${blockers} blocking launch signal${blockers === 1 ? "" : "s"} still need attention before we call this ready.`,
      };
    }
    if (warnings > 0) {
      return {
        tone: "secondary" as const,
        label: "Launch needs attention",
        summary: `${warnings} readiness warning${warnings === 1 ? "" : "s"} remain, but nothing is currently hard-blocking launch.`,
      };
    }
    return {
      tone: "default" as const,
      label: "Launch ready",
      summary: "The supported editor, workflow, collaboration, and export surfaces are currently clear of blocking launch signals.",
    };
  });

  const acceptanceRows = $derived.by<AcceptanceRow[]>(() => {
    const blockedThreads = statById("blocked_threads")?.total ?? 0;
    const pendingSuggestions = statById("pending_suggestions")?.total ?? 0;
    const overdueReview = statById("overdue_review")?.total ?? 0;
    const escalatedReview = statById("escalated_review")?.total ?? 0;
    const staleTriage = statById("stale_triage")?.total ?? 0;
    const escalatedTriage = statById("escalated_triage")?.total ?? 0;
    const recoveryRecommended = statById("recovery_recommended")?.total ?? 0;
    const realtime = collaborationSnapshot?.document_realtime;
    const realtimeEnabled = collaborationSnapshot?.settings.realtime_enabled ?? false;

    return [
      {
        area: "Built-in document nodes",
        coverage: `${BUILTIN_DOCUMENT_NODE_DEFINITIONS.length} native node types across ${BUILTIN_DOCUMENT_NODE_SURFACES.length} surfaces`,
        launchStatus: "supported",
        signal: builtinDocumentNodeSurfaceSummary(),
        actionLabel: "Collections",
        actionHref: "/settings/collections",
      },
      {
        area: "Extension blocks",
        coverage: `${extensionAudit.complete}/${extensionAudit.total || 0} complete • ${extensionAudit.partial} partial • ${extensionAudit.unsupported} unsupported`,
        launchStatus:
          extensionAudit.unsupported > 0
            ? "blocked"
            : extensionAudit.partial > 0
              ? "attention"
              : "supported",
        signal:
          extensionAudit.total > 0
            ? `${extensionAudit.fallbackSurfaceCount} fallback surfaces • ${extensionAudit.missingSurfaceCount} missing surfaces`
            : "No extension block types installed in this space",
        actionLabel: "Extensions",
        actionHref: "/extensions",
      },
      {
        area: "Workflow and governance",
        coverage: "Approval gates, partial contribution merge, overdue triage, and escalation reporting are active",
        launchStatus:
          escalatedReview + escalatedTriage > 0
            ? "blocked"
            : overdueReview + staleTriage > 0
              ? "attention"
              : "supported",
        signal: `${overdueReview + escalatedReview} review SLA risk • ${staleTriage + escalatedTriage} contribution SLA risk`,
      },
      {
        area: "Review and suggestions",
        coverage: "Canvas, compare, and rail actions are live on the same review thread model",
        launchStatus:
          blockedThreads > 0
            ? "attention"
            : pendingSuggestions > 0
              ? "attention"
              : "supported",
        signal: `${blockedThreads} blocker${blockedThreads === 1 ? "" : "s"} • ${pendingSuggestions} pending suggestion${pendingSuggestions === 1 ? "" : "s"}`,
      },
      {
        area: "Collaboration runtime",
        coverage: "CRDT sessions, persisted fallback, recovery inspection, and operator health reporting",
        launchStatus:
          !realtimeEnabled || (realtime?.degraded_count ?? 0) > 0
            ? "blocked"
            : (realtime?.stale_count ?? 0) > 0 || (realtime?.pending_count ?? 0) > 0 || recoveryRecommended > 0
              ? "attention"
              : "supported",
        signal: realtimeEnabled
          ? `${realtime?.active_count ?? 0} active session${(realtime?.active_count ?? 0) === 1 ? "" : "s"} • ${realtime?.degraded_count ?? 0} degraded • ${realtime?.stale_count ?? 0} stale`
          : "Realtime collaboration disabled in site settings",
        actionLabel: "Collaboration",
        actionHref: "/collaboration",
      },
      {
        area: "Compact authoring shell",
        coverage: "Light authoring, compact review, and sheet-based rails are active on smaller screens",
        launchStatus: "supported",
        signal: "Mobile rails, compact toolbar behavior, and stacked review layouts are in place",
      },
    ];
  });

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
        This page turns the final checklist into an operator surface. We are pulling live workflow, collaboration,
        export, and compatibility signals from the actual editor platform instead of checking boxes by hand.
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
            {collaborationSnapshot?.document_realtime.active_count ?? 0}
          </p>
          <p class="mt-1 text-xs text-muted-foreground">
            active document session{(collaborationSnapshot?.document_realtime.active_count ?? 0) === 1 ? "" : "s"} • {(collaborationSnapshot?.document_realtime.degraded_count ?? 0)} degraded
          </p>
        </div>
        <div class="rounded-lg border bg-background/80 p-4">
          <div class="flex items-center gap-2 text-sm font-medium">
            <ShieldAlert class="size-4 text-muted-foreground" />
            Role gaps
          </div>
          <p class="mt-2 text-2xl font-semibold">{blockedCapabilities.length}</p>
          <p class="mt-1 text-xs text-muted-foreground">
            launch operations blocked for the current role in this space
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
            Supported editor and governance areas, plus the live signals we would use to decide whether this space is safe to ship.
          </Card.Description>
        </Card.Header>
        <Card.Content>
          <Table.Root>
            <Table.Header>
              <Table.Row>
                <Table.Head>Area</Table.Head>
                <Table.Head>Coverage</Table.Head>
                <Table.Head>Current signal</Table.Head>
                <Table.Head class="w-[160px]">Launch status</Table.Head>
              </Table.Row>
            </Table.Header>
            <Table.Body>
              {#each acceptanceRows as row}
                <Table.Row>
                  <Table.Cell class="align-top">
                    <div class="space-y-1">
                      <p class="font-medium">{row.area}</p>
                      {#if row.actionHref}
                        <button
                          type="button"
                          class="inline-flex items-center gap-1 text-xs text-primary hover:underline"
                          onclick={() => navigate(row.actionHref!)}
                        >
                          {row.actionLabel}
                          <ArrowRight class="size-3.5" />
                        </button>
                      {/if}
                    </div>
                  </Table.Cell>
                  <Table.Cell class="align-top text-sm text-muted-foreground">
                    {row.coverage}
                  </Table.Cell>
                  <Table.Cell class="align-top text-sm text-muted-foreground">
                    {row.signal}
                  </Table.Cell>
                  <Table.Cell class="align-top">
                    <Badge variant={toneVariant(row.launchStatus)}>
                      {row.launchStatus === "supported" ? "Supported" : row.launchStatus === "attention" ? "Attention" : "Blocked"}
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
            The launch bundle now includes concrete shell and build improvements, not only reporting.
          </Card.Description>
        </Card.Header>
        <Card.Content class="space-y-4">
          <div class="rounded-lg border bg-muted/20 p-4">
            <div class="flex items-center gap-2 font-medium">
              <ShieldCheck class="size-4 text-muted-foreground" />
              Accessibility pass
            </div>
            <p class="mt-2 text-sm text-muted-foreground">
              The editor shell now exposes named landmarks for the main canvas and rails, plus a polite live-status region for save, lease,
              and contribution state changes so screen-reader users can track editing health without hunting for it.
            </p>
          </div>
          <div class="rounded-lg border bg-muted/20 p-4">
            <div class="flex items-center gap-2 font-medium">
              <Gauge class="size-4 text-muted-foreground" />
              Performance pass
            </div>
            <p class="mt-2 text-sm text-muted-foreground">
              Build output is now split more intentionally across editor, UI, and icon vendors to reduce heavy admin pages
              ballooning into one shared chunk during launch review, while keeping the collaboration/runtime boundary simple and stable.
            </p>
          </div>
          <div class="rounded-lg border bg-muted/20 p-4">
            <div class="flex items-center gap-2 font-medium">
              <Rocket class="size-4 text-muted-foreground" />
              Final launch audit
            </div>
            <p class="mt-2 text-sm text-muted-foreground">
              This route now acts as the operational launch cockpit for content, workflow, collaboration, and export readiness in one place.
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
          {#each queueStats as stat}
            <div class="rounded-lg border p-4">
              <div class="flex flex-col gap-3 md:flex-row md:items-start md:justify-between">
                <div class="space-y-1">
                  <div class="flex flex-wrap items-center gap-2">
                    <p class="font-medium">{stat.label}</p>
                    <Badge variant={stat.total > 0 ? "secondary" : "outline"}>
                      {stat.total}
                    </Badge>
                    {#if stat.erroredCollections.length > 0}
                      <Badge variant="outline">
                        {stat.erroredCollections.length} unavailable
                      </Badge>
                    {/if}
                  </div>
                  <p class="text-sm text-muted-foreground">{stat.description}</p>
                </div>
                {#if stat.affectedCollections[0]}
                  <Button variant="outline" size="sm" onclick={() => navigate(stat.affectedCollections[0].href)}>
                    Open {stat.affectedCollections[0].label}
                  </Button>
                {/if}
              </div>

              {#if stat.affectedCollections.length > 0}
                <div class="mt-3 flex flex-wrap gap-2">
                  {#each stat.affectedCollections.slice(0, 6) as collection}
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
                  {extensionAudit.total > 0
                    ? `${extensionAudit.complete} complete • ${extensionAudit.partial} partial • ${extensionAudit.unsupported} unsupported`
                    : "No extension block types installed"}
                </p>
              </div>
              <Badge variant={extensionAudit.unsupported > 0 ? "destructive" : extensionAudit.partial > 0 ? "secondary" : "default"}>
                {extensionAudit.total || 0} block type{(extensionAudit.total || 0) === 1 ? "" : "s"}
              </Badge>
            </div>
            <p class="mt-3 text-xs text-muted-foreground">
              {extensionAudit.total > 0
                ? `${extensionAudit.fallbackSurfaceCount} fallback surfaces and ${extensionAudit.missingSurfaceCount} missing surfaces remain in the extension matrix.`
                : "Built-in document nodes are carrying the current content model without extension block additions."}
            </p>
          </div>

          <div class="rounded-lg border p-4">
            <div class="flex items-center justify-between gap-3">
              <div>
                <p class="font-medium">Realtime collaboration</p>
                <p class="mt-1 text-sm text-muted-foreground">
                  {collaborationSnapshot?.settings.realtime_enabled
                    ? "CRDT sessions are enabled in collaboration settings."
                    : "Realtime collaboration is disabled for this space."}
                </p>
              </div>
              <Badge
                variant={
                  !collaborationSnapshot?.settings.realtime_enabled || (collaborationSnapshot?.document_realtime.degraded_count ?? 0) > 0
                    ? "destructive"
                    : (collaborationSnapshot?.document_realtime.stale_count ?? 0) > 0
                      ? "secondary"
                      : "default"
                }
              >
                {(collaborationSnapshot?.document_realtime.active_count ?? 0)} active
              </Badge>
            </div>
            <p class="mt-3 text-xs text-muted-foreground">
              {(collaborationSnapshot?.document_realtime.healthy_count ?? 0)} healthy • {(collaborationSnapshot?.document_realtime.pending_count ?? 0)} pending • {(collaborationSnapshot?.document_realtime.stale_count ?? 0)} stale • {(collaborationSnapshot?.document_realtime.degraded_count ?? 0)} degraded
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
        Launch readiness is now grounded in supported-node coverage, live queue pressure, CRDT runtime health, and role capability gaps.
      </p>
      <Button variant="outline" size="sm" onclick={() => navigate("/settings")}>
        Review space settings
      </Button>
    </div>
  {/if}
</div>
