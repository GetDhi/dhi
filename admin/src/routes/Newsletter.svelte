<script lang="ts">
  import RegionalDateInput from "$lib/regional/DateInput.svelte";
  import { fromDateTimeInput, settings as regionalSettings } from "$lib/regional/index.svelte";
  import { formatDateTime as regionalFormatDateTime } from "$lib/regional/index.svelte";
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import {
    communicationsApi,
    type NewsletterDelivery,
    type NewsletterIssue,
  } from "$lib/api/communications";
  import { contentApi, type Entry } from "$lib/api/content";
  import { systemApi, type RuntimeStatus } from "$lib/api/system";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import * as Card from "$lib/components/ui/card";
  import * as Dialog from "$lib/components/ui/dialog";
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
  import * as Select from "$lib/components/ui/select";
  import * as Tabs from "$lib/components/ui/tabs";
  import { Separator } from "$lib/components/ui/separator";
  import {
    Loader2,
    Send,
    Plus,
    Mail,
    Clock,
    Users,
    FileText,
    Eye,
    BarChart3,
    AlertTriangle,
    CheckCircle2,
  } from "@lucide/svelte";

  let activeView = $state("compose");
  let loading = $state(true);
  let issues = $state<NewsletterIssue[]>([]);
  let runtimeStatus = $state<RuntimeStatus | null>(null);
  let runtimeLoading = $state(false);

  let subject = $state("");
  let bodyHtml = $state("");
  let bodyText = $state("");
  let sourceEntryId = $state("");
  let sending = $state(false);
  let showSendConfirm = $state(false);
  let scheduledDate = $state("");
  let sendMode = $state<"now" | "scheduled">("now");

  let showPreview = $state(false);

  let entries = $state<Entry[]>([]);
  let entriesLoading = $state(false);
  let selectedCollection = $state("");

  let showIssueDetail = $state(false);
  let selectedIssue = $state<NewsletterIssue | null>(null);
  let issueDeliveries = $state<NewsletterDelivery[]>([]);
  let deliveriesLoading = $state(false);

  $effect(() => {
    if (app.currentSpace) {
      loadIssues();
      loadRuntimeStatus();
    }
  });

  async function loadIssues() {
    loading = true;
    try {
      const res = await communicationsApi.listIssues(app.currentSpace!.slug);
      issues = res.issues ?? [];
    } catch {
      toast.error("Failed to load newsletter issues");
    } finally {
      loading = false;
    }
  }

  async function loadRuntimeStatus() {
    runtimeLoading = true;
    try {
      const res = await systemApi.runtime();
      runtimeStatus = res.runtime ?? null;
    } catch {
      runtimeStatus = null;
    } finally {
      runtimeLoading = false;
    }
  }

  async function loadEntries(collectionName: string) {
    if (!collectionName) {
      entries = [];
      return;
    }
    entriesLoading = true;
    try {
      const res = await contentApi.list(app.currentSpace!.slug, collectionName, {
        status: "published",
        limit: 50,
      });
      entries = res.entries ?? [];
    } catch {
      toast.error("Failed to load entries");
    } finally {
      entriesLoading = false;
    }
  }

  function handleCollectionChange(value: string) {
    selectedCollection = value;
    sourceEntryId = "";
    if (value) loadEntries(value);
  }

  function selectEntry(entry: Entry) {
    sourceEntryId = entry.id;
    subject = (entry.data?.title as string) || (entry.data?.name as string) || "";
    const title = (entry.data?.title as string) || "";
    const content =
      (entry.data?.body as string) ||
      (entry.data?.content as string) ||
      (entry.data?.excerpt as string) ||
      "";
    bodyHtml = `<h1>${title}</h1>\n${content}`;
    bodyText = `${title}\n\n${stripHtml(content)}`.trim();
  }

  function stripHtml(value: string): string {
    return value
      .replace(/<[^>]*>/g, " ")
      .replace(/\s+/g, " ")
      .trim();
  }

  function toIsoFromLocalDateTime(value: string): string | undefined {
    return value.trim() ? fromDateTimeInput(value) : undefined;
  }

  function resetComposeState() {
    subject = "";
    bodyHtml = "";
    bodyText = "";
    sourceEntryId = "";
    selectedCollection = "";
    entries = [];
    scheduledDate = "";
    sendMode = "now";
  }

  async function handleSend() {
    if (!app.currentSpace || !subject || !bodyHtml) return;
    sending = true;
    try {
      await communicationsApi.sendNewsletter(app.currentSpace.slug, {
        subject,
        body_html: bodyHtml,
        body_text: bodyText || stripHtml(bodyHtml),
        source_entry_id: sourceEntryId || undefined,
        scheduled_at: sendMode === "scheduled" ? toIsoFromLocalDateTime(scheduledDate) : undefined,
      });
      toast.success(sendMode === "scheduled" ? "Newsletter scheduled" : "Newsletter sent");
      showSendConfirm = false;
      resetComposeState();
      activeView = "history";
      await loadIssues();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to deliver newsletter");
    } finally {
      sending = false;
    }
  }

  async function openIssueDetail(issue: NewsletterIssue) {
    if (!app.currentSpace) return;
    selectedIssue = issue;
    issueDeliveries = [];
    deliveriesLoading = true;
    showIssueDetail = true;
    try {
      const res = await communicationsApi.listIssueDeliveries(app.currentSpace.slug, issue.id);
      issueDeliveries = res.deliveries ?? [];
    } catch {
      toast.error("Failed to load delivery details");
    } finally {
      deliveriesLoading = false;
    }
  }

  function formatDate(dateStr: string): string {
    return regionalFormatDateTime(dateStr);
  }

  function issueState(issue: NewsletterIssue): "scheduled" | "sent" | "draft" {
    if (issue.sent_at) return "sent";
    if (issue.scheduled_at) return "scheduled";
    return "draft";
  }

  let canSendNewsletters = $derived(
    app.currentSpace?.capabilities ? app.currentSpace.capabilities.send_newsletters : true,
  );
  let schedulerActive = $derived(
    runtimeStatus?.scheduled_newsletters?.enabled &&
      runtimeStatus.scheduled_newsletters.status === "active",
  );
  let sendBlockedReason = $derived.by(() => {
    if (!canSendNewsletters) return "Your role can review newsletters here, but cannot send them.";
    if (!subject.trim()) return "Add a subject line.";
    if (!bodyHtml.trim()) return "Add newsletter content.";
    if (sendMode === "scheduled" && !scheduledDate.trim()) return "Pick a delivery time.";
    if (sendMode === "scheduled" && scheduledDate.trim()) {
      try {
        fromDateTimeInput(scheduledDate);
      } catch (error) {
        return error instanceof Error ? error.message : "Choose a valid delivery time.";
      }
    }
    if (sendMode === "scheduled" && !schedulerActive)
      return "Newsletter scheduling is not active in runtime.";
    return "";
  });
  let selectedEntry = $derived(entries.find((entry) => entry.id === sourceEntryId) ?? null);
  let sentIssuesCount = $derived(issues.filter((issue) => issueState(issue) === "sent").length);
  let scheduledIssuesCount = $derived(
    issues.filter((issue) => issueState(issue) === "scheduled").length,
  );
  let deliveryFailures = $derived(
    issues.reduce((sum, issue) => sum + (issue.delivery?.failed ?? 0), 0),
  );
  let totalDelivered = $derived(
    issues.reduce((sum, issue) => sum + (issue.delivery?.sent ?? 0), 0),
  );
</script>

<div class="space-y-6">
  <div class="flex items-center justify-between">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight">Newsletter</h1>
      <p class="text-sm text-muted-foreground">
        Compose, schedule, and monitor newsletter delivery for {app.currentSpace?.name ??
          "your space"}
      </p>
    </div>
  </div>

  <Tabs.Root value={activeView} onValueChange={(v) => (activeView = v)}>
    <Tabs.List class="admin-sticky-bar">
      <Tabs.Trigger value="compose">
        <Plus class="mr-1.5 size-4" />
        Compose
      </Tabs.Trigger>
      <Tabs.Trigger value="history">
        <Clock class="mr-1.5 size-4" />
        History
        {#if issues.length > 0}
          <Badge variant="secondary" class="ml-1.5 text-[10px]">
            {issues.length}
          </Badge>
        {/if}
      </Tabs.Trigger>
    </Tabs.List>

    <Tabs.Content value="compose">
      <div class="mt-6 grid gap-6 lg:grid-cols-3">
        <div class="space-y-4 lg:col-span-2">
          <Card.Root>
            <Card.Header>
              <Card.Title>Compose Newsletter</Card.Title>
              <Card.Description>
                Write a custom message or start from a published entry. What you schedule here will
                now run through the real newsletter worker.
              </Card.Description>
            </Card.Header>
            <Card.Content class="space-y-4">
              <div class="grid gap-4 md:grid-cols-[1fr_auto]">
                <div class="space-y-2">
                  <label for="nl-subject" class="text-sm font-medium">Subject</label>
                  <Input
                    id="nl-subject"
                    placeholder="Your newsletter subject line"
                    bind:value={subject}
                  />
                </div>
                <div class="space-y-2 md:w-64">
                  <p id="newsletter-delivery-mode" class="text-sm font-medium">Delivery mode</p>
                  <div
                    class="flex rounded-lg border p-1"
                    role="group"
                    aria-labelledby="newsletter-delivery-mode"
                  >
                    <button
                      type="button"
                      class="flex-1 rounded-md px-3 py-1 text-sm transition-colors {sendMode ===
                      'now'
                        ? 'bg-primary text-primary-foreground'
                        : 'text-muted-foreground hover:text-foreground'}"
                      onclick={() => (sendMode = "now")}
                    >
                      Send now
                    </button>
                    <button
                      type="button"
                      class="flex-1 rounded-md px-3 py-1 text-sm transition-colors {sendMode ===
                      'scheduled'
                        ? 'bg-primary text-primary-foreground'
                        : 'text-muted-foreground hover:text-foreground'}"
                      onclick={() => {
                        if (schedulerActive) sendMode = "scheduled";
                      }}
                      disabled={!schedulerActive}
                    >
                      Schedule
                    </button>
                  </div>
                </div>
              </div>

              {#if sendMode === "scheduled"}
                <div class="space-y-2">
                  <label for="nl-scheduled-date" class="text-sm font-medium">
                    Scheduled send time
                  </label>
                  <RegionalDateInput
                    id="nl-scheduled-date"
                    type="datetime-local"
                    bind:value={scheduledDate}
                    class="w-full md:max-w-xs"
                  />
                  <p class="text-xs text-muted-foreground">
                    {regionalSettings().timezone}
                  </p>
                </div>
              {/if}

              <div class="space-y-2">
                <label for="nl-body" class="text-sm font-medium">Content (HTML)</label>
                <textarea
                  id="nl-body"
                  bind:value={bodyHtml}
                  placeholder="<h1>Hello!</h1>\n<p>Write your newsletter content here...</p>"
                  rows={12}
                  class="w-full rounded-md border border-input bg-background px-3 py-2 font-mono text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                ></textarea>
              </div>

              <div class="space-y-2">
                <label for="nl-text" class="text-sm font-medium">
                  Plain text <span class="font-normal text-muted-foreground">(fallback)</span>
                </label>
                <textarea
                  id="nl-text"
                  bind:value={bodyText}
                  placeholder="Optional plain text version for email clients that do not support HTML"
                  rows={4}
                  class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                ></textarea>
              </div>

              <div class="flex flex-wrap items-center gap-3">
                <Button
                  variant="outline"
                  onclick={() => (showPreview = true)}
                  disabled={!bodyHtml.trim()}
                >
                  <Eye class="mr-2 size-4" />
                  Preview
                </Button>
                <Button
                  onclick={() => (showSendConfirm = true)}
                  disabled={Boolean(sendBlockedReason)}
                >
                  {#if sendMode === "scheduled"}
                    <Clock class="mr-2 size-4" />
                    Schedule newsletter
                  {:else}
                    <Send class="mr-2 size-4" />
                    Send newsletter
                  {/if}
                </Button>
                {#if sendBlockedReason}
                  <p class="text-sm text-muted-foreground">{sendBlockedReason}</p>
                {/if}
              </div>
            </Card.Content>
          </Card.Root>
        </div>

        <div class="space-y-4">
          <Card.Root>
            <Card.Header>
              <Card.Title class="text-base">
                <div class="flex items-center gap-2">
                  <Clock class="size-4" />
                  Delivery runtime
                </div>
              </Card.Title>
            </Card.Header>
            <Card.Content class="space-y-3">
              {#if runtimeLoading}
                <div class="flex items-center gap-2 text-sm text-muted-foreground">
                  <Loader2 class="size-4 animate-spin" />
                  Checking runtime status
                </div>
              {:else if schedulerActive}
                <div class="rounded-lg border border-emerald-500/20 bg-emerald-500/5 p-3">
                  <p class="text-sm font-medium text-emerald-700">
                    Scheduled newsletters are active
                  </p>
                  <p class="mt-1 text-xs text-muted-foreground">
                    The runtime checks for due newsletters every {runtimeStatus
                      ?.scheduled_newsletters.poll_interval ?? "1m"}.
                  </p>
                </div>
              {:else}
                <div class="rounded-lg border border-amber-500/20 bg-amber-500/5 p-3">
                  <p class="text-sm font-medium text-amber-700">Scheduling is not confirmed</p>
                  <p class="mt-1 text-xs text-muted-foreground">
                    You can still send newsletters immediately, but scheduled delivery should not be
                    trusted until runtime is active.
                  </p>
                </div>
              {/if}

              <Separator />

              <div class="grid gap-3 sm:grid-cols-2">
                <div class="rounded-lg border bg-muted/20 p-3">
                  <p class="text-xs text-muted-foreground">Sent issues</p>
                  <p class="text-lg font-semibold">{sentIssuesCount}</p>
                </div>
                <div class="rounded-lg border bg-muted/20 p-3">
                  <p class="text-xs text-muted-foreground">Scheduled</p>
                  <p class="text-lg font-semibold">{scheduledIssuesCount}</p>
                </div>
                <div class="rounded-lg border bg-muted/20 p-3">
                  <p class="text-xs text-muted-foreground">Delivered</p>
                  <p class="text-lg font-semibold">{totalDelivered}</p>
                </div>
                <div class="rounded-lg border bg-muted/20 p-3">
                  <p class="text-xs text-muted-foreground">Failures</p>
                  <p class="text-lg font-semibold">{deliveryFailures}</p>
                </div>
              </div>
            </Card.Content>
          </Card.Root>

          <Card.Root>
            <Card.Header>
              <Card.Title class="text-base">
                <div class="flex items-center gap-2">
                  <FileText class="size-4" />
                  Send from post
                </div>
              </Card.Title>
              <Card.Description>
                Use a published entry as the starting point for this newsletter.
              </Card.Description>
            </Card.Header>
            <Card.Content class="space-y-3">
              <Select.Root
                type="single"
                value={selectedCollection}
                onValueChange={(v) => {
                  if (v) handleCollectionChange(v);
                }}
              >
                <Select.Trigger class="w-full">
                  {app.collections.find((c) => c.name === selectedCollection)?.label ??
                    "Select collection"}
                </Select.Trigger>
                <Select.Content>
                  {#each app.collections as col}
                    <Select.Item value={col.name}>{col.label}</Select.Item>
                  {/each}
                </Select.Content>
              </Select.Root>

              {#if entriesLoading}
                <div class="flex items-center justify-center py-4">
                  <Loader2 class="size-4 animate-spin text-muted-foreground" />
                </div>
              {:else if selectedCollection && entries.length === 0}
                <p class="py-2 text-center text-xs text-muted-foreground">
                  No published entries in this collection.
                </p>
              {:else if entries.length > 0}
                <div class="max-h-64 space-y-1 overflow-y-auto">
                  {#each entries as entry}
                    {@const title =
                      (entry.data?.title as string) || (entry.data?.name as string) || entry.slug}
                    <button
                      type="button"
                      class="w-full rounded-md px-3 py-2 text-left text-sm transition-colors hover:bg-muted {sourceEntryId ===
                      entry.id
                        ? 'bg-primary/10 font-medium'
                        : ''}"
                      onclick={() => selectEntry(entry)}
                    >
                      {title}
                    </button>
                  {/each}
                </div>
              {/if}

              {#if selectedEntry}
                <div class="rounded-lg border p-3">
                  <p class="text-sm font-medium">Using content from {selectedEntry.slug}</p>
                  <p class="mt-1 text-xs text-muted-foreground">
                    Subject and content were copied into the compose form. You can keep editing
                    before sending.
                  </p>
                </div>
              {/if}
            </Card.Content>
          </Card.Root>

          <Card.Root>
            <Card.Header>
              <Card.Title class="text-base">
                <div class="flex items-center gap-2">
                  <BarChart3 class="size-4" />
                  Delivery overview
                </div>
              </Card.Title>
            </Card.Header>
            <Card.Content class="space-y-3">
              <p class="text-sm text-muted-foreground">
                Delivery status is now based on real issue and delivery records, not placeholder
                analytics.
              </p>
              <div class="space-y-2">
                {#each issues.slice(0, 3) as issue}
                  <div class="rounded-lg border p-3">
                    <div class="flex items-center justify-between gap-3">
                      <p class="truncate text-sm font-medium">{issue.subject}</p>
                      <Badge variant={issue.delivery.failed > 0 ? "secondary" : "outline"}>
                        {issue.delivery.sent} sent
                      </Badge>
                    </div>
                    {#if issue.delivery.failed > 0}
                      <p class="mt-1 text-xs text-muted-foreground">
                        {issue.delivery.failed} delivery failure{issue.delivery.failed === 1
                          ? ""
                          : "s"} need review.
                      </p>
                    {/if}
                  </div>
                {/each}
                {#if issues.length === 0}
                  <p class="text-xs text-muted-foreground">
                    Sent and scheduled issues will appear here once you start using the newsletter
                    workflow.
                  </p>
                {/if}
              </div>
            </Card.Content>
          </Card.Root>
        </div>
      </div>
    </Tabs.Content>

    <Tabs.Content value="history">
      <div class="mt-6">
        {#if loading}
          <div class="flex items-center justify-center py-16">
            <Loader2 class="size-6 animate-spin text-muted-foreground" />
          </div>
        {:else if issues.length === 0}
          <Card.Root>
            <Card.Content class="flex flex-col items-center justify-center py-16">
              <Mail class="mb-4 size-12 text-muted-foreground/50" />
              <h2 class="mb-1 text-lg font-semibold">No newsletter issues yet</h2>
              <p class="mb-6 text-sm text-muted-foreground">
                Create your first newsletter and this screen will track delivery history and
                failures.
              </p>
              <Button onclick={() => (activeView = "compose")}>
                <Plus class="mr-2 size-4" />
                Compose newsletter
              </Button>
            </Card.Content>
          </Card.Root>
        {:else}
          <div class="space-y-3">
            {#each issues as issue (issue.id)}
              <Card.Root>
                <Card.Content class="pt-6">
                  <div class="flex flex-col gap-4 lg:flex-row lg:items-start lg:justify-between">
                    <div class="min-w-0 flex-1">
                      <div class="flex items-center gap-2">
                        <Mail class="size-4 shrink-0 text-muted-foreground" />
                        <h3 class="truncate font-semibold">{issue.subject}</h3>
                      </div>
                      <div class="mt-2 flex flex-wrap items-center gap-2">
                        {#if issueState(issue) === "sent"}
                          <Badge>Sent</Badge>
                        {:else if issueState(issue) === "scheduled"}
                          <Badge variant="secondary">Scheduled</Badge>
                        {:else}
                          <Badge variant="outline">Draft</Badge>
                        {/if}
                        {#if issue.delivery.failed > 0}
                          <Badge variant="secondary">{issue.delivery.failed} failed</Badge>
                        {/if}
                      </div>
                      <div
                        class="mt-3 flex flex-wrap items-center gap-3 text-xs text-muted-foreground"
                      >
                        {#if issue.sent_at}
                          <span class="flex items-center gap-1">
                            <CheckCircle2 class="size-3" />
                            Sent {formatDate(issue.sent_at)}
                          </span>
                        {:else if issue.scheduled_at}
                          <span class="flex items-center gap-1">
                            <Clock class="size-3" />
                            Scheduled for {formatDate(issue.scheduled_at)}
                          </span>
                        {:else}
                          <span class="flex items-center gap-1">
                            <Clock class="size-3" />
                            Created {formatDate(issue.created_at)}
                          </span>
                        {/if}
                        <span class="flex items-center gap-1">
                          <Users class="size-3" />
                          {issue.recipient_count} recipient{issue.recipient_count === 1 ? "" : "s"}
                        </span>
                        <span class="flex items-center gap-1">
                          <Send class="size-3" />
                          {issue.delivery.sent} delivered
                        </span>
                        {#if issue.delivery.failed > 0}
                          <span class="flex items-center gap-1 text-amber-700">
                            <AlertTriangle class="size-3" />
                            {issue.delivery.failed} failed
                          </span>
                        {/if}
                      </div>
                    </div>
                    <div class="flex items-center gap-2">
                      <Button variant="outline" size="sm" onclick={() => openIssueDetail(issue)}>
                        <Eye class="mr-2 size-4" />
                        Details
                      </Button>
                    </div>
                  </div>
                </Card.Content>
              </Card.Root>
            {/each}
          </div>
        {/if}
      </div>
    </Tabs.Content>
  </Tabs.Root>
</div>

<Dialog.Root bind:open={showPreview}>
  <Dialog.Content class="max-h-[85vh] overflow-y-auto sm:max-w-3xl">
    <Dialog.Header>
      <Dialog.Title>Newsletter Preview</Dialog.Title>
      <Dialog.Description>{subject || "Untitled newsletter"}</Dialog.Description>
    </Dialog.Header>
    <div class="grid gap-4 lg:grid-cols-2">
      <div class="space-y-2">
        <p class="text-sm font-medium">HTML preview</p>
        <div class="rounded-lg border bg-white p-6 text-black">
          {@html bodyHtml}
        </div>
      </div>
      <div class="space-y-2">
        <p class="text-sm font-medium">Plain text fallback</p>
        <div class="rounded-lg border bg-muted/20 p-4 text-sm whitespace-pre-wrap">
          {bodyText || stripHtml(bodyHtml) || "No plain text fallback will be stored."}
        </div>
      </div>
    </div>
    <Dialog.Footer>
      <Button variant="outline" onclick={() => (showPreview = false)}>Close</Button>
      <Button
        onclick={() => {
          showPreview = false;
          showSendConfirm = true;
        }}
        disabled={Boolean(sendBlockedReason)}
      >
        <Send class="mr-2 size-4" />
        Continue to delivery
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

<Dialog.Root bind:open={showIssueDetail}>
  <Dialog.Content class="max-h-[85vh] overflow-y-auto sm:max-w-3xl">
    <Dialog.Header>
      <Dialog.Title>{selectedIssue?.subject ?? "Newsletter issue"}</Dialog.Title>
      <Dialog.Description>Delivery details for this newsletter issue.</Dialog.Description>
    </Dialog.Header>
    {#if selectedIssue}
      <div class="space-y-4">
        <div class="grid gap-3 sm:grid-cols-4">
          <div class="rounded-lg border bg-muted/20 p-3">
            <p class="text-xs text-muted-foreground">Recipients</p>
            <p class="text-lg font-semibold">{selectedIssue.recipient_count}</p>
          </div>
          <div class="rounded-lg border bg-muted/20 p-3">
            <p class="text-xs text-muted-foreground">Delivered</p>
            <p class="text-lg font-semibold">{selectedIssue.delivery.sent}</p>
          </div>
          <div class="rounded-lg border bg-muted/20 p-3">
            <p class="text-xs text-muted-foreground">Failed</p>
            <p class="text-lg font-semibold">{selectedIssue.delivery.failed}</p>
          </div>
          <div class="rounded-lg border bg-muted/20 p-3">
            <p class="text-xs text-muted-foreground">State</p>
            <p class="text-lg font-semibold capitalize">{issueState(selectedIssue)}</p>
          </div>
        </div>

        {#if deliveriesLoading}
          <div class="flex items-center justify-center py-10">
            <Loader2 class="size-5 animate-spin text-muted-foreground" />
          </div>
        {:else if issueDeliveries.length === 0}
          <div class="rounded-lg border p-6 text-sm text-muted-foreground">
            {#if issueState(selectedIssue) === "scheduled"}
              Delivery records will appear here after the scheduled send runs.
            {:else}
              No delivery rows were recorded for this issue.
            {/if}
          </div>
        {:else}
          <div class="space-y-2">
            {#each issueDeliveries as delivery (delivery.id)}
              <div class="rounded-lg border p-3">
                <div class="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
                  <div>
                    <p class="text-sm font-medium">{delivery.email}</p>
                    {#if delivery.sent_at}
                      <p class="text-xs text-muted-foreground">
                        {formatDate(delivery.sent_at)}
                      </p>
                    {/if}
                  </div>
                  <Badge variant={delivery.status === "failed" ? "secondary" : "outline"}>
                    {delivery.status}
                  </Badge>
                </div>
                {#if delivery.error}
                  <p class="mt-2 text-xs text-amber-700">{delivery.error}</p>
                {/if}
              </div>
            {/each}
          </div>
        {/if}
      </div>
    {/if}
    <Dialog.Footer>
      <Button variant="outline" onclick={() => (showIssueDetail = false)}>Close</Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

<AlertDialog.Root bind:open={showSendConfirm}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>
        {sendMode === "scheduled" ? "Schedule newsletter" : "Send newsletter"}
      </AlertDialog.Title>
      <AlertDialog.Description>
        {#if sendMode === "scheduled" && scheduledDate}
          Schedule "{subject}" for {regionalFormatDateTime(scheduledDate)}? The runtime will deliver
          it to the active subscriber list when that time arrives.
        {:else}
          Send "{subject}" to the active subscriber list now? Delivery records will be stored for
          operator review.
        {/if}
      </AlertDialog.Description>
    </AlertDialog.Header>
    <AlertDialog.Footer>
      <AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
      <AlertDialog.Action onclick={handleSend} disabled={sending || Boolean(sendBlockedReason)}>
        {#if sending}
          <Loader2 class="mr-2 size-4 animate-spin" />
          {sendMode === "scheduled" ? "Scheduling..." : "Sending..."}
        {:else if sendMode === "scheduled"}
          <Clock class="mr-2 size-4" />
          Schedule
        {:else}
          <Send class="mr-2 size-4" />
          Send now
        {/if}
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>
