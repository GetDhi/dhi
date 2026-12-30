<script lang="ts">
  import AutomationNav from "$lib/components/AutomationNav.svelte";
  import { formatDateTime as regionalFormatDateTime } from "$lib/regional/index.svelte";
  import { app } from "$lib/stores/app.svelte";
  import { automationApi, type AuditLog } from "$lib/api/automation";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import * as Dialog from "$lib/components/ui/dialog";
  import { Loader2, Search, ClipboardList } from "@lucide/svelte";

  let logs = $state<AuditLog[]>([]);
  let loading = $state(true);
  let loadError = $state("");
  let search = $state("");
  let actionFilter = $state("");
  let resourceFilter = $state("");
  let page = $state(1);
  let limit = $state(25);
  let total = $state(0);
  let uniqueActions = $state<string[]>([]);
  let uniqueResources = $state<string[]>([]);
  let retry = $state(0);
  let requestID = 0;
  let loadedSpace = "";
  let detailTarget = $state<AuditLog | null>(null);
  let showDetail = $state(false);
  let canView = $derived(!!app.currentSpace?.capabilities?.view_audit_logs);

  $effect(() => {
    const space = app.currentSpace?.slug;
    const allowed = canView;
    const query = { page, limit, search, action: actionFilter, resource: resourceFilter };
    retry;
    const token = ++requestID;
    if (!space || !allowed) {
      loading = false;
      logs = [];
      return;
    }
    if (space !== loadedSpace) {
      loadedSpace = space;
      logs = [];
      search = "";
      actionFilter = "";
      resourceFilter = "";
      page = 1;
      showDetail = false;
      query.page = 1;
      query.search = "";
      query.action = "";
      query.resource = "";
    }
    loading = true;
    loadError = "";
    const timer = setTimeout(async () => {
      try {
        const result = await automationApi.listAuditLogs(space, query);
        if (token !== requestID) return;
        logs = result.logs ?? [];
        total = result.total;
        page = result.page;
        uniqueActions = result.actions ?? [];
        uniqueResources = result.resources ?? [];
      } catch (error) {
        if (token === requestID)
          loadError = error instanceof Error ? error.message : "Could not load audit logs.";
      } finally {
        if (token === requestID) loading = false;
      }
    }, 200);
    return () => {
      clearTimeout(timer);
      if (requestID === token) requestID++;
    };
  });

  function resetFilters() {
    search = "";
    actionFilter = "";
    resourceFilter = "";
    page = 1;
  }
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

  function detailIPAddress(log: AuditLog): string {
    const ip = log.details.ip_address;
    return typeof ip === "string" && ip.trim() ? ip : "—";
  }
</script>

<div class="min-w-0 space-y-4">
  <div class="flex flex-wrap items-center gap-3">
    <div class="flex-1">
      <h1 class="text-2xl font-semibold tracking-tight">Audit log</h1>
    </div>
  </div>

  <AutomationNav current="/automation/audit-log" />

  {#if !canView}
    <p class="py-12 text-center text-sm text-muted-foreground">
      You don’t have access to audit logs.
    </p>
  {:else}
    <div class="flex flex-wrap items-center gap-2">
      <div class="relative w-full sm:w-64">
        <Search class="absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
        <Input
          aria-label="Search audit logs"
          placeholder="Search actions, actors or resources…"
          value={search}
          oninput={(e) => {
            search = e.currentTarget.value;
            page = 1;
          }}
          class="pl-9"
        />
      </div>
      <select
        aria-label="Filter by action"
        class="h-9 max-w-full rounded-md border bg-background px-2 text-sm"
        value={actionFilter}
        onchange={(e) => {
          actionFilter = e.currentTarget.value;
          page = 1;
        }}
      >
        <option value="">All actions</option>
        {#each uniqueActions as action}<option value={action}>{action}</option>{/each}
      </select>
      <select
        aria-label="Filter by resource"
        class="h-9 max-w-full rounded-md border bg-background px-2 text-sm"
        value={resourceFilter}
        onchange={(e) => {
          resourceFilter = e.currentTarget.value;
          page = 1;
        }}
      >
        <option value="">All resources</option>
        {#each uniqueResources as resource}<option value={resource}>{resource}</option>{/each}
      </select>
      {#if search || actionFilter || resourceFilter}<Button
          variant="ghost"
          size="sm"
          onclick={resetFilters}
        >
          Clear filters
        </Button>{/if}
    </div>
    <div aria-busy={loading} class="min-h-48 rounded-lg border">
      {#if loadError}
        <div role="alert" class="space-y-3 p-8 text-center">
          <p class="text-sm text-destructive">{loadError}</p>
          <Button variant="outline" size="sm" onclick={() => retry++}>Retry</Button>
        </div>
      {:else if loading}
        <div
          role="status"
          class="flex items-center justify-center gap-2 py-16 text-sm text-muted-foreground"
        >
          <Loader2 class="size-5 animate-spin" />Loading audit logs…
        </div>
      {:else if logs.length === 0}
        <div class="p-8 text-center">
          <ClipboardList class="mx-auto mb-3 size-6 text-muted-foreground" />
          <h2 class="text-sm font-medium">
            {search || actionFilter || resourceFilter ? "No matching logs" : "No audit logs"}
          </h2>
          <p class="mt-1 text-sm text-muted-foreground">
            {search || actionFilter || resourceFilter
              ? "Try another search or clear the filters."
              : "Recorded activity will appear here."}
          </p>
        </div>
      {:else}
        <div class="divide-y">
          {#each logs as log (log.id)}
            <button
              type="button"
              class="flex w-full flex-col gap-2 p-3 text-left transition-colors hover:bg-muted/50 sm:flex-row sm:items-center sm:gap-4"
              onclick={() => {
                detailTarget = log;
                showDetail = true;
              }}
            >
              <div class="min-w-0 flex-1 space-y-1">
                <div class="flex flex-wrap items-center gap-2">
                  <Badge
                    variant={actionColor(log.action)}
                    class="max-w-full break-all text-xs whitespace-normal"
                  >
                    {log.action}
                  </Badge><span class="text-xs text-muted-foreground">{log.resource_type}</span>
                </div>
                <div
                  class="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-muted-foreground"
                >
                  <span class="break-all">Actor: {log.actor_id || "System"}</span><span
                    class="break-all"
                  >
                    Resource: {log.resource_id || "—"}
                  </span>
                </div>
              </div>
              <time datetime={log.created_at} class="text-xs text-muted-foreground sm:shrink-0">
                {formatDateShort(log.created_at)}
              </time>
            </button>
          {/each}
        </div>
      {/if}
    </div>
    {#if !loadError}
      <div
        role="group"
        aria-label="Audit log pagination"
        class="flex flex-wrap items-center justify-between gap-3 text-sm"
      >
        <p role="status" class="text-muted-foreground">
          {#if loading}Loading…{:else}{total === 0 ? 0 : (page - 1) * limit + 1}–{Math.min(page * limit, total)} of {total} logs{/if}
        </p>
        <div class="flex flex-wrap items-center gap-2">
          <div class="flex items-center gap-2">
          <label for="audit-limit" class="text-xs text-muted-foreground">Per page</label>
          <select
            id="audit-limit"
            class="h-8 rounded-md border bg-background px-2 text-xs"
            value={String(limit)}
            onchange={(e) => {
              limit = Number(e.currentTarget.value);
              page = 1;
            }}
          >
            <option value="25">25</option><option value="50">50</option><option value="100">
              100
            </option>
          </select>
          </div>
          <div class="flex items-center gap-2">
          <Button
            variant="outline"
            size="sm"
            class="px-2 sm:px-3"
            disabled={loading || page <= 1}
            onclick={() => page--}
          >
            Previous
          </Button>
          <span class="text-xs text-muted-foreground">
            {page} / {Math.max(1, Math.ceil(total / limit))}
          </span>
          <Button
            variant="outline"
            size="sm"
            class="px-2 sm:px-3"
            disabled={loading || page * limit >= total}
            onclick={() => page++}
          >
            Next
          </Button>
          </div>
        </div>
      </div>
    {/if}
  {/if}
</div>

<!-- Detail dialog -->
<Dialog.Root bind:open={showDetail}>
  <Dialog.Content class="break-words sm:max-w-lg">
    <Dialog.Header>
      <Dialog.Title>Audit event</Dialog.Title>
    </Dialog.Header>
    <Dialog.Body>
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
              <p class="mt-1 font-mono text-xs">{detailTarget.actor_id || "System"}</p>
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
    </Dialog.Body>
    <Dialog.Footer>
      <Button variant="outline" onclick={() => (showDetail = false)}>Close</Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>
