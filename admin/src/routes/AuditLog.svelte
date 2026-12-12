<script lang="ts">
  import { formatDateTime as regionalFormatDateTime } from "$lib/regional/index.svelte";
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import { navigate } from "$lib/router";
  import { automationApi, type AuditLog } from "$lib/api/automation";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import * as Card from "$lib/components/ui/card";
  import * as Dialog from "$lib/components/ui/dialog";
  import * as Select from "$lib/components/ui/select";
  import { Loader2, ArrowLeft, Search, ClipboardList, User, Clock, FileText } from "@lucide/svelte";

  let logs = $state<AuditLog[]>([]);
  let loading = $state(true);

  // Filters
  let search = $state("");
  let actionFilter = $state("all");
  let resourceFilter = $state("all");

  // Detail
  let detailTarget = $state<AuditLog | null>(null);
  let showDetail = $state(false);
  let canManageAutomation = $derived(!!app.currentSpace?.capabilities?.manage_automation);

  $effect(() => {
    if (app.currentSpace) loadLogs();
  });

  async function loadLogs() {
    loading = true;
    try {
      const res = await automationApi.listAuditLogs(app.currentSpace!.slug);
      logs = res.logs ?? [];
    } catch {
      toast.error("Failed to load audit logs");
    } finally {
      loading = false;
    }
  }

  let uniqueActions = $derived([...new Set(logs.map((l) => l.action))].sort());

  let uniqueResources = $derived([...new Set(logs.map((l) => l.resource_type))].sort());

  let filteredLogs = $derived.by(() => {
    let list = logs;
    if (actionFilter !== "all") {
      list = list.filter((l) => l.action === actionFilter);
    }
    if (resourceFilter !== "all") {
      list = list.filter((l) => l.resource_type === resourceFilter);
    }
    if (search) {
      const q = search.toLowerCase();
      list = list.filter(
        (l) =>
          l.action.toLowerCase().includes(q) ||
          l.resource_type.toLowerCase().includes(q) ||
          l.resource_id.toLowerCase().includes(q) ||
          l.actor_id.toLowerCase().includes(q),
      );
    }
    return list;
  });

  function formatDate(dateStr: string): string {
    return regionalFormatDateTime(dateStr, undefined, true);
  }

  function formatDateShort(dateStr: string): string {
    return regionalFormatDateTime(dateStr);
  }

  function actionColor(action: string): "default" | "secondary" | "destructive" | "outline" {
    if (action.includes("delete") || action.includes("remove")) return "destructive";
    if (action.includes("create") || action.includes("add")) return "default";
    return "secondary";
  }

  function actionIcon(action: string): string {
    if (action.includes("create") || action.includes("add")) return "+";
    if (action.includes("delete") || action.includes("remove")) return "×";
    if (action.includes("update") || action.includes("change")) return "~";
    return "·";
  }

  function detailIPAddress(log: AuditLog): string {
    const ip = log.details.ip_address;
    return typeof ip === "string" && ip.trim() ? ip : "—";
  }
</script>

<div class="space-y-6">
  <div class="flex items-center gap-4">
    <Button variant="ghost" size="sm" onclick={() => navigate("/automation")}>
      <ArrowLeft class="size-4" />
    </Button>
    <div class="flex-1">
      <h1 class="text-2xl font-semibold tracking-tight">Audit Log</h1>
      <p class="text-sm text-muted-foreground">Track all actions performed in this space</p>
    </div>
  </div>

  <div class="flex flex-wrap gap-2">
    <Button variant="outline" size="sm" onclick={() => navigate("/automation")}>Overview</Button>
    {#if canManageAutomation}
      <Button variant="outline" size="sm" onclick={() => navigate("/automation/webhooks")}>
        Webhooks
      </Button>
      <Button variant="outline" size="sm" onclick={() => navigate("/automation/flows")}>
        Flows
      </Button>
    {/if}
    <Button variant="default" size="sm" disabled>Audit Log</Button>
  </div>

  {#if loading}
    <div class="flex items-center justify-center py-16">
      <Loader2 class="size-6 animate-spin text-muted-foreground" />
    </div>
  {:else}
    <!-- Filters -->
    <div class="flex flex-wrap items-center gap-3">
      <div class="relative w-64">
        <Search class="absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
        <Input placeholder="Search logs..." bind:value={search} class="pl-9" />
      </div>
      <Select.Root
        type="single"
        value={actionFilter}
        onValueChange={(v) => {
          if (v) actionFilter = v;
        }}
      >
        <Select.Trigger class="w-44">
          {actionFilter === "all" ? "All actions" : actionFilter}
        </Select.Trigger>
        <Select.Content>
          <Select.Item value="all">All actions</Select.Item>
          {#each uniqueActions as action}
            <Select.Item value={action}>
              <span class="font-mono text-xs">{action}</span>
            </Select.Item>
          {/each}
        </Select.Content>
      </Select.Root>
      <Select.Root
        type="single"
        value={resourceFilter}
        onValueChange={(v) => {
          if (v) resourceFilter = v;
        }}
      >
        <Select.Trigger class="w-44">
          {resourceFilter === "all" ? "All resources" : resourceFilter}
        </Select.Trigger>
        <Select.Content>
          <Select.Item value="all">All resources</Select.Item>
          {#each uniqueResources as resource}
            <Select.Item value={resource}>{resource}</Select.Item>
          {/each}
        </Select.Content>
      </Select.Root>
      {#if actionFilter !== "all" || resourceFilter !== "all" || search}
        <Button
          variant="ghost"
          size="sm"
          onclick={() => {
            actionFilter = "all";
            resourceFilter = "all";
            search = "";
          }}
        >
          Clear filters
        </Button>
      {/if}
    </div>

    {#if filteredLogs.length === 0}
      <Card.Root>
        <Card.Content class="flex flex-col items-center justify-center py-16">
          <ClipboardList class="mb-4 size-12 text-muted-foreground/50" />
          <h2 class="mb-1 text-lg font-semibold">No audit logs</h2>
          <p class="text-sm text-muted-foreground">
            {#if search || actionFilter !== "all" || resourceFilter !== "all"}
              No logs match your filters.
            {:else}
              Actions will be logged here as they occur.
            {/if}
          </p>
        </Card.Content>
      </Card.Root>
    {:else}
      <div class="space-y-1">
        {#each filteredLogs as log (log.id)}
          <button
            type="button"
            class="flex w-full items-center gap-4 rounded-lg px-4 py-3 text-left transition-colors hover:bg-muted/50"
            onclick={() => {
              detailTarget = log;
              showDetail = true;
            }}
          >
            <!-- Action indicator -->
            <div
              class="flex size-8 shrink-0 items-center justify-center rounded-full bg-muted text-sm font-bold"
            >
              {actionIcon(log.action)}
            </div>

            <!-- Main content -->
            <div class="min-w-0 flex-1">
              <div class="flex items-center gap-2">
                <Badge variant={actionColor(log.action)} class="text-[10px]">
                  {log.action}
                </Badge>
                <span class="text-xs text-muted-foreground">
                  on {log.resource_type}
                </span>
              </div>
              <div class="mt-0.5 flex items-center gap-3 text-xs text-muted-foreground">
                <span class="flex items-center gap-1">
                  <User class="size-3" />
                  {log.actor_id.substring(0, 8)}...
                </span>
                <span class="flex items-center gap-1">
                  <FileText class="size-3" />
                  {log.resource_id.substring(0, 12)}...
                </span>
              </div>
            </div>

            <!-- Timestamp -->
            <span class="shrink-0 text-xs text-muted-foreground">
              {formatDateShort(log.created_at)}
            </span>
          </button>
        {/each}
      </div>
    {/if}
  {/if}
</div>

<!-- Detail dialog -->
<Dialog.Root bind:open={showDetail}>
  <Dialog.Content class="sm:max-w-lg">
    <Dialog.Header>
      <Dialog.Title>Audit Log Detail</Dialog.Title>
      <Dialog.Description>Full details for this audit event</Dialog.Description>
    </Dialog.Header>
    {#if detailTarget}
      <div class="space-y-4">
        <div class="grid gap-4 sm:grid-cols-2">
          <div>
            <p class="text-xs font-medium text-muted-foreground">Action</p>
            <Badge variant={actionColor(detailTarget.action)} class="mt-1">
              {detailTarget.action}
            </Badge>
          </div>
          <div>
            <p class="text-xs font-medium text-muted-foreground">When</p>
            <p class="mt-1 text-sm">{formatDate(detailTarget.created_at)}</p>
          </div>
          <div>
            <p class="text-xs font-medium text-muted-foreground">Actor ID</p>
            <p class="mt-1 font-mono text-xs">{detailTarget.actor_id}</p>
          </div>
          <div>
            <p class="text-xs font-medium text-muted-foreground">IP Address</p>
            <p class="mt-1 font-mono text-xs">
              {detailIPAddress(detailTarget)}
            </p>
          </div>
          <div>
            <p class="text-xs font-medium text-muted-foreground">Resource</p>
            <p class="mt-1 text-sm">
              {detailTarget.resource_type}
            </p>
          </div>
          <div>
            <p class="text-xs font-medium text-muted-foreground">Resource ID</p>
            <p class="mt-1 font-mono text-xs">{detailTarget.resource_id}</p>
          </div>
        </div>

        <!-- Diff visualization -->
        {#if detailTarget.details}
          {@const details = detailTarget.details as Record<string, unknown>}
          {#if details.before || details.after || details.changes}
            <div>
              <p class="mb-2 text-xs font-medium text-muted-foreground">Changes</p>
              {#if details.changes && typeof details.changes === "object"}
                <div class="space-y-1.5">
                  {#each Object.entries(details.changes as Record<string, unknown>) as [field, change]}
                    <div class="rounded-md border text-xs">
                      <div class="border-b bg-muted/50 px-3 py-1 font-medium">{field}</div>
                      <div class="grid grid-cols-2 divide-x">
                        <div class="px-3 py-1.5">
                          <span class="text-[10px] text-muted-foreground">Before</span>
                          <p class="mt-0.5 text-destructive line-through">
                            {typeof change === "object" &&
                            change !== null &&
                            "before" in (change as Record<string, unknown>)
                              ? String((change as Record<string, unknown>).before ?? "—")
                              : "—"}
                          </p>
                        </div>
                        <div class="px-3 py-1.5">
                          <span class="text-[10px] text-muted-foreground">After</span>
                          <p class="mt-0.5 text-green-600">
                            {typeof change === "object" &&
                            change !== null &&
                            "after" in (change as Record<string, unknown>)
                              ? String((change as Record<string, unknown>).after ?? "—")
                              : String(change ?? "—")}
                          </p>
                        </div>
                      </div>
                    </div>
                  {/each}
                </div>
              {:else if details.before && details.after}
                <div class="grid grid-cols-2 gap-2">
                  <div>
                    <p class="mb-1 text-[10px] font-medium text-destructive">Before</p>
                    <pre
                      class="max-h-32 overflow-auto rounded-md bg-red-50 p-2 font-mono text-[11px] dark:bg-red-950/20">{JSON.stringify(
                        details.before,
                        null,
                        2,
                      )}</pre>
                  </div>
                  <div>
                    <p class="mb-1 text-[10px] font-medium text-green-600">After</p>
                    <pre
                      class="max-h-32 overflow-auto rounded-md bg-green-50 p-2 font-mono text-[11px] dark:bg-green-950/20">{JSON.stringify(
                        details.after,
                        null,
                        2,
                      )}</pre>
                  </div>
                </div>
              {:else}
                <pre
                  class="max-h-48 overflow-auto rounded-lg bg-muted p-3 font-mono text-xs">{JSON.stringify(
                    detailTarget.details,
                    null,
                    2,
                  )}</pre>
              {/if}
            </div>
          {:else if Object.keys(details).length > 0}
            <div>
              <p class="text-xs font-medium text-muted-foreground">Details</p>
              <pre
                class="mt-1 max-h-48 overflow-auto rounded-lg bg-muted p-3 font-mono text-xs">{JSON.stringify(
                  detailTarget.details,
                  null,
                  2,
                )}</pre>
            </div>
          {/if}
        {/if}
      </div>
    {/if}
    <Dialog.Footer>
      <Button variant="outline" onclick={() => (showDetail = false)}>Close</Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>
