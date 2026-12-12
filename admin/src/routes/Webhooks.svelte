<script lang="ts">
  import { formatDateTime as regionalFormatDateTime } from "$lib/regional/index.svelte";
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import { navigate } from "$lib/router";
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
  import * as Card from "$lib/components/ui/card";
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
    ArrowLeft,
    Pencil,
    Trash2,
    ExternalLink,
  } from "@lucide/svelte";

  let webhooks = $state<Webhook[]>([]);
  let loading = $state(true);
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
  let logDetail = $state<WebhookLog | null>(null);
  let showLogDetail = $state(false);

  let testing = $state<string | null>(null);
  let expandedId = $state<string | null>(null);
  let deleteTarget = $state<Webhook | null>(null);
  let showDeleteDialog = $state(false);
  let deleting = $state(false);
  let canViewAuditLog = $derived(!!app.currentSpace?.capabilities?.view_audit_logs);

  $effect(() => {
    if (app.currentSpace) {
      loadWebhooks();
      loadAutomationCatalog();
    }
  });

  async function loadWebhooks() {
    loading = true;
    try {
      const res = await automationApi.listWebhooks(app.currentSpace!.slug);
      webhooks = res.webhooks ?? [];
    } catch {
      toast.error("Failed to load webhooks");
    } finally {
      loading = false;
    }
  }

  async function loadAutomationCatalog() {
    try {
      const res = await automationApi.getCatalog(app.currentSpace!.slug);
      automationEvents = res.events?.length ? res.events : [...AUTOMATION_EVENT_OPTIONS];
    } catch {
      automationEvents = [...AUTOMATION_EVENT_OPTIONS];
    }
  }

  function resetEditor() {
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
    saving = true;
    try {
      const payload = {
        name: whName,
        url: whUrl,
        events: [...whEvents],
        secret: whSecret,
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
      toast.error(err instanceof Error ? err.message : "Failed to save webhook");
    } finally {
      saving = false;
    }
  }

  async function toggleEnabled(webhook: Webhook, enabled: boolean) {
    if (!app.currentSpace) return;
    try {
      await automationApi.updateWebhook(app.currentSpace.slug, webhook.id, {
        name: webhook.name,
        url: webhook.url,
        events: webhook.events,
        secret: webhook.secret ?? "",
        headers: webhook.headers,
        enabled,
        retry_count: webhook.retry_count,
      });
      toast.success(enabled ? "Webhook enabled" : "Webhook disabled");
      await loadWebhooks();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to update webhook");
    }
  }

  async function confirmDelete() {
    if (!app.currentSpace || !deleteTarget) return;
    deleting = true;
    try {
      await automationApi.deleteWebhook(app.currentSpace.slug, deleteTarget.id);
      toast.success("Webhook deleted");
      showDeleteDialog = false;
      deleteTarget = null;
      await loadWebhooks();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to delete webhook");
    } finally {
      deleting = false;
    }
  }

  async function handleTest(webhook: Webhook) {
    if (!app.currentSpace) return;
    testing = webhook.id;
    try {
      await automationApi.testWebhook(app.currentSpace.slug, webhook.id);
      toast.success("Test event sent");
      await loadWebhooks();
    } catch {
      toast.error("Test failed");
    } finally {
      testing = null;
    }
  }

  async function openLogs(webhook: Webhook) {
    logsTarget = webhook;
    showLogs = true;
    logDetail = null;
    logsLoading = true;
    try {
      const res = await automationApi.listWebhookLogs(app.currentSpace!.slug, webhook.id);
      logs = res.logs ?? [];
    } catch {
      toast.error("Failed to load logs");
    } finally {
      logsLoading = false;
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

<div class="space-y-6">
  <div class="flex flex-wrap items-start gap-3 sm:gap-4">
    <Button variant="ghost" size="sm" onclick={() => navigate("/automation")}>
      <ArrowLeft class="size-4" />
    </Button>
    <div class="min-w-0 flex-1">
      <h1 class="text-2xl font-semibold tracking-tight">Webhooks</h1>
      <p class="text-sm text-muted-foreground">
        Manage delivery endpoints, retry policy, and delivery history
      </p>
    </div>
    <Button class="sm:ml-auto" onclick={openCreate}>
      <Plus class="mr-2 size-4" />
      New webhook
    </Button>
  </div>

  <div class="flex flex-wrap gap-2">
    <Button variant="outline" size="sm" onclick={() => navigate("/automation")}>Overview</Button>
    <Button variant="default" size="sm" disabled>Webhooks</Button>
    <Button variant="outline" size="sm" onclick={() => navigate("/automation/flows")}>Flows</Button>
    {#if canViewAuditLog}
      <Button variant="outline" size="sm" onclick={() => navigate("/automation/audit-log")}>
        Audit Log
      </Button>
    {/if}
  </div>

  {#if loading}
    <div class="flex items-center justify-center py-16">
      <Loader2 class="size-6 animate-spin text-muted-foreground" />
    </div>
  {:else if webhooks.length === 0}
    <Card.Root>
      <Card.Content class="flex flex-col items-center justify-center py-16">
        <WebhookIcon class="mb-4 size-12 text-muted-foreground/50" />
        <h2 class="mb-1 text-lg font-semibold">No webhooks</h2>
        <p class="mb-6 text-sm text-muted-foreground">
          Create a webhook to receive event notifications with retries and delivery logs.
        </p>
        <Button onclick={openCreate}>
          <Plus class="mr-2 size-4" />
          Create first webhook
        </Button>
      </Card.Content>
    </Card.Root>
  {:else}
    <div class="space-y-3">
      {#each webhooks as webhook (webhook.id)}
        {@const isExpanded = expandedId === webhook.id}
        <Card.Root>
          <Card.Content class="pt-6">
            <div class="flex flex-col gap-4 lg:flex-row lg:items-start lg:justify-between">
              <div class="flex items-start gap-3">
                <button
                  type="button"
                  class="mt-1"
                  onclick={() => (expandedId = isExpanded ? null : webhook.id)}
                >
                  {#if isExpanded}
                    <ChevronDown class="size-4 text-muted-foreground" />
                  {:else}
                    <ChevronRight class="size-4 text-muted-foreground" />
                  {/if}
                </button>
                <div>
                  <div class="flex items-center gap-2">
                    <p class="font-semibold">{webhook.name}</p>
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
                    <span>{webhook.retry_count} retr{webhook.retry_count === 1 ? "y" : "ies"}</span>
                  </div>
                </div>
              </div>

              <div class="flex flex-wrap items-center gap-2">
                <div class="flex items-center gap-2 rounded-lg border px-3 py-2">
                  <span class="text-xs text-muted-foreground">Enabled</span>
                  <Switch.Root
                    checked={webhook.enabled}
                    onCheckedChange={(value) => toggleEnabled(webhook, value)}
                  />
                </div>
                <Button
                  variant="outline"
                  size="sm"
                  onclick={() => handleTest(webhook)}
                  disabled={testing === webhook.id || !webhook.enabled}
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
          </Card.Content>
        </Card.Root>
      {/each}
    </div>
  {/if}
</div>

<Dialog.Root bind:open={showEditor}>
  <Dialog.Content class="max-h-[85vh] overflow-y-auto sm:max-w-lg">
    <Dialog.Header>
      <Dialog.Title>{editingWebhook ? "Edit webhook" : "Create webhook"}</Dialog.Title>
      <Dialog.Description>
        Configure delivery, retries, signing, and event subscriptions.
      </Dialog.Description>
    </Dialog.Header>
    <form
      class="space-y-4"
      onsubmit={(e) => {
        e.preventDefault();
        saveWebhook();
      }}
    >
      <div class="space-y-2">
        <label for="wh-name" class="text-sm font-medium">Name</label>
        <Input id="wh-name" bind:value={whName} placeholder="Slack Notifier" required />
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
        <Input id="wh-secret" bind:value={whSecret} placeholder="Signing secret" />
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
                checked={whEvents.has(event.name)}
                onCheckedChange={() => toggleEvent(event.name)}
              />
              <div class="space-y-1">
                <span class="font-mono text-xs">{event.name}</span>
                <p class="text-[11px] text-muted-foreground">{event.description}</p>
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
          <Switch.Root bind:checked={whEnabled} />
        </div>
        <div class="space-y-2">
          <label for="wh-retries" class="text-sm font-medium">Retry count</label>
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

      <Dialog.Footer>
        <Button variant="outline" type="button" onclick={() => (showEditor = false)}>Cancel</Button>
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
  <Dialog.Content class="max-h-[85vh] overflow-y-auto sm:max-w-3xl">
    <Dialog.Header>
      <Dialog.Title>Delivery logs</Dialog.Title>
      <Dialog.Description>{logsTarget?.name ?? "Webhook"} — recent deliveries</Dialog.Description>
    </Dialog.Header>
    {#if logsLoading}
      <div class="flex items-center justify-center py-8">
        <Loader2 class="size-5 animate-spin text-muted-foreground" />
      </div>
    {:else if logs.length === 0}
      <p class="py-8 text-center text-sm text-muted-foreground">No delivery logs yet.</p>
    {:else}
      <div class="rounded-lg border">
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
              <Table.Row class="cursor-pointer" onclick={() => openLogDetail(log)}>
                <Table.Cell>
                  <Badge variant="outline" class="font-mono text-[10px]">{log.event}</Badge>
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
                <Table.Cell class="text-muted-foreground">{formatDate(log.created_at)}</Table.Cell>
              </Table.Row>
            {/each}
          </Table.Body>
        </Table.Root>
      </div>
    {/if}
    <Dialog.Footer>
      <Button variant="outline" onclick={() => (showLogs = false)}>Close</Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

<Dialog.Root bind:open={showLogDetail}>
  <Dialog.Content class="max-h-[85vh] overflow-y-auto sm:max-w-2xl">
    <Dialog.Header>
      <Dialog.Title>Webhook delivery detail</Dialog.Title>
      <Dialog.Description>
        {#if logDetail}
          {logDetail.event} · {formatDate(logDetail.created_at)}
        {/if}
      </Dialog.Description>
    </Dialog.Header>
    {#if logDetail}
      <div class="space-y-4">
        <div class="grid gap-3 sm:grid-cols-4">
          <div class="rounded-lg border p-3">
            <p class="text-xs text-muted-foreground">Status</p>
            <p class="text-sm font-medium">{logDetail.status}</p>
          </div>
          <div class="rounded-lg border p-3">
            <p class="text-xs text-muted-foreground">HTTP code</p>
            <p class="text-sm font-medium">{logDetail.response_code}</p>
          </div>
          <div class="rounded-lg border p-3">
            <p class="text-xs text-muted-foreground">Duration</p>
            <p class="text-sm font-medium">{logDetail.duration_ms}ms</p>
          </div>
          <div class="rounded-lg border p-3">
            <p class="text-xs text-muted-foreground">Event</p>
            <p class="text-sm font-medium">{logDetail.event}</p>
          </div>
        </div>
        <div class="space-y-2">
          <p class="text-sm font-medium">Response body</p>
          <pre
            class="max-h-64 overflow-auto rounded-lg bg-muted p-3 font-mono text-xs">{logDetail.response_body ||
              "No response body recorded."}</pre>
        </div>
      </div>
    {/if}
    <Dialog.Footer>
      <Button variant="outline" onclick={() => (showLogDetail = false)}>Close</Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

<AlertDialog.Root bind:open={showDeleteDialog}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>Delete webhook</AlertDialog.Title>
      <AlertDialog.Description>
        {#if deleteTarget}
          Delete "{deleteTarget.name}"? This also removes its delivery logs.
        {/if}
      </AlertDialog.Description>
    </AlertDialog.Header>
    <AlertDialog.Footer>
      <AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
      <AlertDialog.Action onclick={confirmDelete} disabled={deleting}>
        {#if deleting}
          <Loader2 class="mr-2 size-4 animate-spin" />
          Deleting
        {:else}
          Delete
        {/if}
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>
