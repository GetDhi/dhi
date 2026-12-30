<script lang="ts">
  import AutomationHistoryPagination from "$lib/components/AutomationHistoryPagination.svelte";
  import AutomationNav from "$lib/components/AutomationNav.svelte";
  import { formatDateTime as regionalFormatDateTime } from "$lib/regional/index.svelte";
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import {
    automationApi,
    AUTOMATION_EVENT_OPTIONS,
    type AutomationEventDefinition,
    type Webhook,
    type WebhookLog,
  } from "$lib/api/automation";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import * as Switch from "$lib/components/ui/switch";
  import { Checkbox } from "$lib/components/ui/checkbox";
  import { Separator } from "$lib/components/ui/separator";
  import * as Dialog from "$lib/components/ui/dialog";
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
  import * as Table from "$lib/components/ui/table";
  import {
    Loader2,
    Plus,
    Webhook as WebhookIcon,
    Send,
    Clock,
    CheckCircle,
    XCircle,
    ChevronDown,
    ChevronRight,
    Pencil,
    Trash2,
    ExternalLink,
  } from "@lucide/svelte";

  let webhooks = $state<Webhook[]>([]);
  let loading = $state(true);
  let loadError = $state("");
  let editorError = $state("");
  let logsError = $state("");
  let deleteError = $state("");
  let updating = $state<string | null>(null);
  let canManage = $derived(!!app.currentSpace?.capabilities?.manage_automation);
  let loadToken = 0;
  let logToken = 0;
  let automationEvents = $state<AutomationEventDefinition[]>([...AUTOMATION_EVENT_OPTIONS]);

  let showEditor = $state(false);
  let editingWebhook = $state<Webhook | null>(null);
  let whName = $state("");
  let whUrl = $state("");
  let whSecret = $state("");
  let whEvents = $state<Set<string>>(new Set());
  let whEnabled = $state(true);
  let whRetryCount = $state(3);
  let saving = $state(false);

  let logsTarget = $state<Webhook | null>(null);
  let showLogs = $state(false);
  let logs = $state<WebhookLog[]>([]);
  let logsLoading = $state(false);
  let logsPage = $state(1);
  let logsLimit = $state(25);
  let logsTotal = $state(0);
  let logDetail = $state<WebhookLog | null>(null);
  let showLogDetail = $state(false);

  let testing = $state<string | null>(null);
  let expandedId = $state<string | null>(null);
  let deleteTarget = $state<Webhook | null>(null);
  let showDeleteDialog = $state(false);
  let deleting = $state(false);

  $effect(() => {
    const space = app.currentSpace?.slug;
    const allowed = canManage;
    showEditor = false;
    showLogs = false;
    showLogDetail = false;
    showDeleteDialog = false;
    webhooks = [];
    loadToken++;
    if (space && allowed) {
      loadWebhooks();
      loadAutomationCatalog();
    }
  });

  async function loadWebhooks() {
    const space = app.currentSpace?.slug;
    if (!space || !canManage) return;
    const token = ++loadToken;
    loading = true;
    loadError = "";
    try {
      const res = await automationApi.listWebhooks(space);
      if (token === loadToken && app.currentSpace?.slug === space) webhooks = res.webhooks ?? [];
    } catch (error) {
      if (token === loadToken && app.currentSpace?.slug === space)
        loadError = error instanceof Error ? error.message : "Could not load webhooks.";
    } finally {
      if (token === loadToken && app.currentSpace?.slug === space) loading = false;
    }
  }

  async function loadAutomationCatalog() {
    const space = app.currentSpace!.slug;
    try {
      const res = await automationApi.getCatalog(space);
      if (app.currentSpace?.slug !== space) return;
      automationEvents = res.events?.length ? res.events : [...AUTOMATION_EVENT_OPTIONS];
    } catch {
      automationEvents = [...AUTOMATION_EVENT_OPTIONS];
    }
  }

  function resetEditor() {
    editorError = "";
    editingWebhook = null;
    whName = "";
    whUrl = "";
    whSecret = "";
    whEvents = new Set();
    whEnabled = true;
    whRetryCount = 3;
  }

  function openCreate() {
    resetEditor();
    showEditor = true;
  }

  function openEdit(webhook: Webhook) {
    editorError = "";
    editingWebhook = webhook;
    whName = webhook.name;
    whUrl = webhook.url;
    whSecret = webhook.secret ?? "";
    whEvents = new Set(webhook.events);
    whEnabled = webhook.enabled;
    whRetryCount = webhook.retry_count;
    showEditor = true;
  }

  function toggleEvent(event: string) {
    const next = new Set(whEvents);
    if (next.has(event)) {
      next.delete(event);
    } else {
      next.add(event);
    }
    whEvents = next;
  }

  async function saveWebhook() {
    if (!app.currentSpace || !whName.trim() || !whUrl.trim() || whEvents.size === 0) return;
    if (saving || !canManage) return;
    editorError = "";
    saving = true;
    try {
      const payload = {
        name: whName.trim(),
        url: whUrl.trim(),
        events: [...whEvents],
        secret: whSecret,
        headers: editingWebhook?.headers ?? {},
        enabled: whEnabled,
        retry_count: whRetryCount,
      };
      if (editingWebhook) {
        await automationApi.updateWebhook(app.currentSpace.slug, editingWebhook.id, payload);
        toast.success("Webhook updated");
      } else {
        await automationApi.createWebhook(app.currentSpace.slug, payload);
        toast.success("Webhook created");
      }
      showEditor = false;
      resetEditor();
      await loadWebhooks();
    } catch (err) {
      editorError = err instanceof Error ? err.message : "Could not save webhook.";
    } finally {
      saving = false;
    }
  }

  async function toggleEnabled(webhook: Webhook, enabled: boolean) {
    if (!app.currentSpace || !canManage || updating) return;
    updating = webhook.id;
    try {
      const result = await automationApi.updateWebhook(app.currentSpace.slug, webhook.id, {
        name: webhook.name,
        url: webhook.url,
        events: webhook.events,
        secret: webhook.secret ?? "",
        headers: webhook.headers,
        enabled,
        retry_count: webhook.retry_count,
      });
      toast.success(enabled ? "Webhook enabled" : "Webhook disabled");
      webhooks = webhooks.map((item) => (item.id === webhook.id ? result.webhook : item));
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to update webhook");
    } finally {
      updating = null;
    }
  }

  async function confirmDelete() {
    if (!app.currentSpace || !deleteTarget) return;
    if (deleting || !canManage) return;
    deleteError = "";
    deleting = true;
    try {
      await automationApi.deleteWebhook(app.currentSpace.slug, deleteTarget.id);
      toast.success("Webhook deleted");
      showDeleteDialog = false;
      deleteTarget = null;
      await loadWebhooks();
    } catch (err) {
      deleteError = err instanceof Error ? err.message : "Could not delete webhook.";
    } finally {
      deleting = false;
    }
  }

  async function handleTest(webhook: Webhook) {
    if (!app.currentSpace) return;
    if (testing || !canManage) return;
    testing = webhook.id;
    try {
      await automationApi.testWebhook(app.currentSpace.slug, webhook.id);
      toast.success("Test queued. Check delivery logs for the result.");
      await loadWebhooks();
    } catch {
      toast.error("Test failed");
    } finally {
      testing = null;
    }
  }

  function openLogs(webhook: Webhook) {
    logsTarget = webhook;
    logs = [];
    logsTotal = 0;
    logsPage = 1;
    logDetail = null;
    showLogs = true;
    return loadLogs(1);
  }

  async function loadLogs(page = logsPage, limit = logsLimit) {
    const space = app.currentSpace?.slug;
    const target = logsTarget;
    if (!space || !target) return;
    const token = ++logToken;
    logsError = "";
    logsPage = page;
    logsLimit = limit;
    logsLoading = true;
    try {
      const result = await automationApi.listWebhookLogs(space, target.id, page, limit);
      if (token !== logToken || app.currentSpace?.slug !== space) return;
      logs = result.logs ?? [];
      logsTotal = result.total;
      logsPage = result.page;
      logsLimit = result.limit;
    } catch {
      if (token === logToken && app.currentSpace?.slug === space)
        logsError = "Could not load delivery logs.";
    } finally {
      if (token === logToken && app.currentSpace?.slug === space) logsLoading = false;
    }
  }

  function openLogDetail(log: WebhookLog) {
    logDetail = log;
    showLogDetail = true;
  }

  function formatDate(dateStr: string): string {
    return regionalFormatDateTime(dateStr);
  }

  function statusColor(status: string): string {
    switch (status) {
      case "success":
        return "text-green-600";
      case "failed":
      case "error":
        return "text-destructive";
      default:
        return "text-muted-foreground";
    }
  }

  function canSaveWebhook(): boolean {
    return Boolean(whName.trim() && whUrl.trim() && whEvents.size > 0);
  }
</script>

<div class="min-w-0 space-y-4">
  <div class="flex flex-wrap items-start gap-3 sm:gap-4">
    <div class="min-w-0 flex-1">
      <h1 class="text-2xl font-semibold tracking-tight">Webhooks</h1>
    </div>
    {#if canManage}<Button class="sm:ml-auto" onclick={openCreate}>
        <Plus class="mr-2 size-4" />
        New webhook
      </Button>{/if}
  </div>

  <AutomationNav current="/automation/webhooks" />

  {#if !canManage}
    <p class="py-12 text-center text-sm text-muted-foreground">
      You don’t have access to webhooks.
    </p>
  {:else if loadError}
    <div role="alert" class="space-y-3 rounded-lg border p-8 text-center">
      <p class="text-sm text-destructive">{loadError}</p>
      <Button variant="outline" size="sm" onclick={loadWebhooks}>Retry</Button>
    </div>
  {:else if loading}
    <div
      role="status"
      class="flex items-center justify-center gap-2 py-16 text-sm text-muted-foreground"
    >
      <Loader2 class="size-5 animate-spin" />Loading…
    </div>
  {:else if webhooks.length === 0}
    <div class="rounded-lg border py-12 text-center">
      <WebhookIcon class="mx-auto mb-3 size-6 text-muted-foreground" />
      <h2 class="text-sm font-medium">No webhooks</h2>
      <p class="mt-1 text-sm text-muted-foreground">Add an endpoint to receive space events.</p>
    </div>
  {:else}
    <div class="divide-y rounded-lg border">
      {#each webhooks as webhook (webhook.id)}
        {@const isExpanded = expandedId === webhook.id}
        <div>
          <div class="p-3 sm:p-4">
            <div class="flex flex-col gap-4 lg:flex-row lg:items-start lg:justify-between">
              <div class="flex min-w-0 items-start gap-2">
                <button
                  type="button"
                  class="flex size-7 shrink-0 items-center justify-center rounded hover:bg-muted"
                  aria-label={isExpanded ? `Collapse ${webhook.name}` : `Expand ${webhook.name}`}
                  aria-expanded={isExpanded}
                  onclick={() => (expandedId = isExpanded ? null : webhook.id)}
                >
                  {#if isExpanded}
                    <ChevronDown class="size-4 text-muted-foreground" />
                  {:else}
                    <ChevronRight class="size-4 text-muted-foreground" />
                  {/if}
                </button>
                <div class="min-w-0">
                  <div class="flex flex-wrap items-center gap-2">
                    <p class="break-all text-sm font-medium">{webhook.name}</p>
                    <Badge variant={webhook.enabled ? "default" : "secondary"} class="text-[10px]">
                      {webhook.enabled ? "Active" : "Disabled"}
                    </Badge>
                  </div>
                  <p class="mt-0.5 break-all font-mono text-xs text-muted-foreground">
                    {webhook.url}
                  </p>
                  <div class="mt-1 flex flex-wrap items-center gap-3 text-xs text-muted-foreground">
                    {#if webhook.last_triggered}
                      <span class="flex items-center gap-1 {statusColor(webhook.last_status)}">
                        {#if webhook.last_status === "success"}
                          <CheckCircle class="size-3" />
                        {:else}
                          <XCircle class="size-3" />
                        {/if}
                        Last: {formatDate(webhook.last_triggered)}
                      </span>
                    {:else}
                      <span class="flex items-center gap-1">
                        <Clock class="size-3" />
                        Never triggered
                      </span>
                    {/if}
                    <span>{webhook.retry_count} attempt{webhook.retry_count === 1 ? "" : "s"}</span>
                  </div>
                </div>
              </div>

              <div class="flex flex-wrap items-center gap-2">
                <div class="flex items-center gap-2">
                  <span class="text-xs text-muted-foreground">Enabled</span>
                  <Switch.Root
                    aria-label={`Enable ${webhook.name}`}
                    disabled={updating !== null}
                    checked={webhook.enabled}
                    onCheckedChange={(value) => toggleEnabled(webhook, value)}
                  />
                </div>
                <Button
                  variant="outline"
                  size="sm"
                  onclick={() => handleTest(webhook)}
                  disabled={testing !== null || !webhook.enabled}
                >
                  {#if testing === webhook.id}
                    <Loader2 class="mr-1.5 size-3 animate-spin" />
                  {:else}
                    <Send class="mr-1.5 size-3" />
                  {/if}
                  Test
                </Button>
                <Button variant="outline" size="sm" onclick={() => openLogs(webhook)}>Logs</Button>
                <Button variant="outline" size="sm" onclick={() => openEdit(webhook)}>
                  <Pencil class="mr-1.5 size-3" />
                  Edit
                </Button>
                <Button
                  variant="outline"
                  size="sm"
                  class="text-destructive hover:text-destructive"
                  onclick={() => {
                    deleteError = "";
                    deleteTarget = webhook;
                    showDeleteDialog = true;
                  }}
                >
                  <Trash2 class="mr-1.5 size-3" />
                  Delete
                </Button>
              </div>
            </div>

            {#if isExpanded}
              <div class="mt-4 space-y-3 border-t pt-4">
                <div>
                  <p class="text-xs font-medium text-muted-foreground">Events</p>
                  <div class="mt-1 flex flex-wrap gap-1">
                    {#each webhook.events as event}
                      <Badge variant="outline" class="text-[10px]">{event}</Badge>
                    {/each}
                  </div>
                </div>
                <div class="grid gap-4 text-sm sm:grid-cols-3">
                  <div>
                    <p class="text-xs font-medium text-muted-foreground">Signing secret</p>
                    <p class="font-mono text-xs">{webhook.secret ? "Configured" : "None"}</p>
                  </div>
                  <div>
                    <p class="text-xs font-medium text-muted-foreground">Created</p>
                    <p>{formatDate(webhook.created_at)}</p>
                  </div>
                  <div>
                    <p class="text-xs font-medium text-muted-foreground">Destination</p>
                    <a
                      href={webhook.url}
                      target="_blank"
                      rel="noreferrer"
                      class="inline-flex items-center gap-1 text-xs"
                    >
                      Open endpoint
                      <ExternalLink class="size-3" />
                    </a>
                  </div>
                </div>
              </div>
            {/if}
          </div>
        </div>
      {/each}
    </div>
    <p class="text-xs text-muted-foreground">
      {webhooks.length}
      {webhooks.length === 1 ? "webhook" : "webhooks"}
    </p>
  {/if}
</div>

<Dialog.Root
  open={showEditor}
  onOpenChange={(open) => {
    if (!saving) showEditor = open;
  }}
>
  <Dialog.Content class="sm:max-w-lg">
    <Dialog.Header>
      <Dialog.Title>{editingWebhook ? "Edit webhook" : "Create webhook"}</Dialog.Title>
    </Dialog.Header>
    <form
      onsubmit={(e) => {
        e.preventDefault();
        saveWebhook();
      }}
    >
      <Dialog.Body>
        <fieldset disabled={saving} class="min-w-0 space-y-4">
          <div class="space-y-2">
            <label for="wh-name" class="text-sm font-medium">Name</label>
            <Input id="wh-name" bind:value={whName} placeholder="Editorial notifications" required />
          </div>
          <div class="space-y-2">
            <label for="wh-url" class="text-sm font-medium">URL</label>
            <Input
              id="wh-url"
              type="url"
              bind:value={whUrl}
              placeholder="https://example.com/webhook"
              required
            />
          </div>
          <div class="space-y-2">
            <label for="wh-secret" class="text-sm font-medium">
              Secret <span class="font-normal text-muted-foreground">(optional)</span>
            </label>
            <Input id="wh-secret" type="password" bind:value={whSecret} autocomplete="new-password" />
            <p class="text-xs text-muted-foreground">
              Payloads are signed with HMAC-SHA256 when a secret is configured.
            </p>
          </div>

          <Separator />

          <div class="space-y-2">
            <p class="text-sm font-medium">Events</p>
            <div class="grid gap-2 sm:grid-cols-2">
              {#each automationEvents as event}
                <label class="flex items-start gap-2 rounded-md border p-2">
                  <Checkbox
                    aria-label={event.label}
                    checked={whEvents.has(event.name)}
                    onCheckedChange={() => toggleEvent(event.name)}
                  />
                  <div class="space-y-1">
                    <span class="text-xs">{event.label}</span>
                  </div>
                </label>
              {/each}
            </div>
          </div>

          <Separator />

          <div class="grid gap-4 sm:grid-cols-2">
            <div class="flex items-center justify-between rounded-lg border px-3 py-3">
              <div>
                <p class="text-sm font-medium">Enabled</p>
                <p class="text-xs text-muted-foreground">Start delivering immediately</p>
              </div>
              <Switch.Root aria-label="Enabled" bind:checked={whEnabled} />
            </div>
            <div class="space-y-2">
              <label for="wh-retries" class="text-sm font-medium">Delivery attempts</label>
              <Input
                id="wh-retries"
                type="number"
                min="1"
                max="10"
                bind:value={whRetryCount}
                class="w-24"
              />
            </div>
          </div>
        </fieldset>
        {#if editorError}<p role="alert" class="text-sm text-destructive">{editorError}</p>{/if}
      </Dialog.Body>
      <Dialog.Footer>
        <Button
          variant="outline"
          disabled={saving}
          type="button"
          onclick={() => (showEditor = false)}
        >
          Cancel
        </Button>
        <Button type="submit" disabled={saving || !canSaveWebhook()}>
          {#if saving}
            <Loader2 class="mr-2 size-4 animate-spin" />
            Saving
          {:else}
            {editingWebhook ? "Save changes" : "Create webhook"}
          {/if}
        </Button>
      </Dialog.Footer>
    </form>
  </Dialog.Content>
</Dialog.Root>

<Dialog.Root bind:open={showLogs}>
  <Dialog.Content
    class="h-[min(44rem,calc(100dvh-2rem))] sm:max-w-3xl"
  >
    <Dialog.Header class="min-w-0 shrink-0 pr-8 break-words [overflow-wrap:anywhere]">
      <Dialog.Title>Delivery logs</Dialog.Title>
      <Dialog.Description>
        {logsTarget?.name ?? "Webhook"}
      </Dialog.Description>
    </Dialog.Header>
    <Dialog.Body>
      <div class="min-h-0 min-w-0 flex-1" aria-busy={logsLoading}>
        {#if logsLoading}
          <div
            role="status"
            class="flex items-center justify-center gap-2 py-8 text-sm text-muted-foreground"
          >
            <Loader2 class="size-5 animate-spin" />Loading…
          </div>
        {:else if logsError}
          <div role="alert" class="space-y-3 py-8 text-center">
            <p class="text-sm text-destructive">{logsError}</p>
            <Button variant="outline" onclick={() => loadLogs()}>Retry</Button>
          </div>
        {:else if logs.length === 0}
          <p class="py-8 text-center text-sm text-muted-foreground">No delivery logs yet.</p>
        {:else}
          <!-- svelte-ignore a11y_no_noninteractive_tabindex (Keyboard users need to scroll the delivery table.) -->
          <div
            class="min-w-0 overflow-x-auto rounded-lg border"
            role="region"
            aria-label="Delivery logs"
            tabindex="0"
          >
            <Table.Root>
              <Table.Header>
                <Table.Row>
                  <Table.Head>Event</Table.Head>
                  <Table.Head>Status</Table.Head>
                  <Table.Head>Code</Table.Head>
                  <Table.Head>Duration</Table.Head>
                  <Table.Head>Time</Table.Head>
                </Table.Row>
              </Table.Header>
              <Table.Body>
                {#each logs as log (log.id)}
                  <Table.Row>
                    <Table.Cell>
                      <button
                        type="button"
                        class="text-left font-mono text-xs underline underline-offset-4"
                        onclick={() => openLogDetail(log)}
                        aria-label={`Delivery ${log.event} at ${formatDate(log.created_at)}`}
                      >
                        {log.event}
                      </button>
                    </Table.Cell>
                    <Table.Cell>
                      <span class={statusColor(log.status)}>
                        {#if log.status === "success"}
                          <CheckCircle class="inline size-3" />
                        {:else}
                          <XCircle class="inline size-3" />
                        {/if}
                        {log.status}
                      </span>
                    </Table.Cell>
                    <Table.Cell class="font-mono text-xs">{log.response_code}</Table.Cell>
                    <Table.Cell class="text-muted-foreground">{log.duration_ms}ms</Table.Cell>
                    <Table.Cell class="text-muted-foreground">
                      {formatDate(log.created_at)}
                    </Table.Cell>
                  </Table.Row>
                {/each}
              </Table.Body>
            </Table.Root>
          </div>
        {/if}
      </div>
      {#if !logsError}
        <AutomationHistoryPagination
          label="Deliveries"
          page={logsPage}
          limit={logsLimit}
          total={logsTotal}
          loading={logsLoading}
          onPageChange={(page) => loadLogs(page)}
          onLimitChange={(limit) => loadLogs(1, limit)}
        />
      {/if}
    </Dialog.Body>
    <Dialog.Footer class="shrink-0">
      <Button variant="outline" disabled={logsLoading} onclick={() => loadLogs(1)}>Refresh</Button>
      <Button variant="outline" onclick={() => (showLogs = false)}>Close</Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

<Dialog.Root bind:open={showLogDetail}>
  <Dialog.Content
    class="sm:max-w-2xl"
  >
    <Dialog.Header class="min-w-0 shrink-0 pr-8 break-words [overflow-wrap:anywhere]">
      <Dialog.Title>Webhook delivery detail</Dialog.Title>
      <Dialog.Description>
        {#if logDetail}
          {logDetail.event} · {formatDate(logDetail.created_at)}
        {/if}
      </Dialog.Description>
    </Dialog.Header>
    <Dialog.Body>
      {#if logDetail}
        <div
          class="min-h-0 min-w-0 space-y-4 [overflow-wrap:anywhere]"
        >
          <div class="grid min-w-0 grid-cols-2 gap-3 break-words sm:grid-cols-4">
            <div class="min-w-0">
              <p class="text-xs text-muted-foreground">Status</p>
              <p class="text-sm font-medium">{logDetail.status}</p>
            </div>
            <div class="min-w-0">
              <p class="text-xs text-muted-foreground">HTTP code</p>
              <p class="text-sm font-medium">{logDetail.response_code}</p>
            </div>
            <div class="min-w-0">
              <p class="text-xs text-muted-foreground">Duration</p>
              <p class="text-sm font-medium">{logDetail.duration_ms}ms</p>
            </div>
            <div class="min-w-0">
              <p class="text-xs text-muted-foreground">Event</p>
              <p class="text-sm font-medium">{logDetail.event}</p>
            </div>
          </div>
          <div class="min-w-0 space-y-2">
            <p class="text-sm font-medium">Response body</p>
            <!-- svelte-ignore a11y_no_noninteractive_tabindex (Keyboard users need to scroll payloads.) -->
            <pre
              tabindex="0"
              role="region"
              aria-label="Response body"
              class="w-full min-w-0 max-w-full max-h-64 overflow-auto rounded-lg bg-muted p-3 font-mono text-xs">{logDetail.response_body ||
                "No response body recorded."}</pre>
          </div>
        </div>
      {/if}
    </Dialog.Body>
    <Dialog.Footer class="shrink-0">
      <Button variant="outline" onclick={() => (showLogDetail = false)}>Close</Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

<AlertDialog.Root
  open={showDeleteDialog}
  onOpenChange={(open) => {
    if (!deleting) showDeleteDialog = open;
  }}
>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>Delete webhook</AlertDialog.Title>
    </AlertDialog.Header>
    <AlertDialog.Body>
      <AlertDialog.Description>
          {#if deleteTarget}
            Delete "{deleteTarget.name}"? This also removes its delivery logs.
          {/if}
        </AlertDialog.Description>
      {#if deleteError}<p role="alert" class="text-sm text-destructive">{deleteError}</p>{/if}
    </AlertDialog.Body>
    <AlertDialog.Footer>
      <AlertDialog.Cancel disabled={deleting}>Cancel</AlertDialog.Cancel>
      <Button variant="destructive" onclick={confirmDelete} disabled={deleting}>
        {#if deleting}
          <Loader2 class="mr-2 size-4 animate-spin" />
          Deleting
        {:else}
          Delete
        {/if}
      </Button>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>
