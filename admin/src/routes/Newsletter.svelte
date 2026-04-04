<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import {
    communicationsApi,
    type NewsletterIssue,
  } from "$lib/api/communications";
  import { contentApi, type Entry } from "$lib/api/content";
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
  } from "@lucide/svelte";
  import { navigate } from "$lib/router";

  let activeView = $state("compose");
  let loading = $state(true);
  let issues = $state<NewsletterIssue[]>([]);

  // Compose
  let subject = $state("");
  let bodyHtml = $state("");
  let bodyText = $state("");
  let sourceEntryId = $state("");
  let sending = $state(false);
  let showSendConfirm = $state(false);
  let scheduledDate = $state("");
  let sendMode = $state<"now" | "scheduled">("now");

  // Preview
  let showPreview = $state(false);

  // Entry selection for "send post as newsletter"
  let entries = $state<Entry[]>([]);
  let entriesLoading = $state(false);
  let selectedCollection = $state("");

  $effect(() => {
    if (app.currentSpace) loadIssues();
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
    subject =
      (entry.data?.title as string) || (entry.data?.name as string) || "";
    // Generate basic HTML from entry data
    const title = (entry.data?.title as string) || "";
    const content =
      (entry.data?.body as string) ||
      (entry.data?.content as string) ||
      (entry.data?.excerpt as string) ||
      "";
    bodyHtml = `<h1>${title}</h1>\n${content}`;
    bodyText = `${title}\n\n${content.replace(/<[^>]*>/g, "")}`;
  }

  async function handleSend() {
    if (!app.currentSpace || !subject) return;
    sending = true;
    try {
      await communicationsApi.sendNewsletter(app.currentSpace.slug, {
        subject,
        body_html: bodyHtml,
        body_text: bodyText || bodyHtml.replace(/<[^>]*>/g, ""),
        source_entry_id: sourceEntryId || undefined,
      });
      toast.success("Newsletter sent");
      showSendConfirm = false;
      subject = "";
      bodyHtml = "";
      bodyText = "";
      sourceEntryId = "";
      activeView = "history";
      await loadIssues();
    } catch (err) {
      toast.error(
        err instanceof Error ? err.message : "Failed to send newsletter",
      );
    } finally {
      sending = false;
    }
  }

  function formatDate(dateStr: string): string {
    return new Date(dateStr).toLocaleDateString(undefined, {
      month: "short",
      day: "numeric",
      year: "numeric",
      hour: "2-digit",
      minute: "2-digit",
    });
  }
</script>

<div class="space-y-6">
  <div class="flex items-center justify-between">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight">Newsletter</h1>
      <p class="text-sm text-muted-foreground">
        Compose and send newsletters to your subscribers
      </p>
    </div>
  </div>

  <Tabs.Root value={activeView} onValueChange={(v) => (activeView = v)}>
    <Tabs.List>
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

    <!-- Compose -->
    <Tabs.Content value="compose">
      <div class="mt-6 grid gap-6 lg:grid-cols-3">
        <!-- Main compose area -->
        <div class="space-y-4 lg:col-span-2">
          <Card.Root>
            <Card.Header>
              <Card.Title>Compose Newsletter</Card.Title>
              <Card.Description>
                Write a custom newsletter or select a published post
              </Card.Description>
            </Card.Header>
            <Card.Content class="space-y-4">
              <div class="space-y-2">
                <label for="nl-subject" class="text-sm font-medium"
                  >Subject</label
                >
                <Input
                  id="nl-subject"
                  placeholder="Your newsletter subject line"
                  bind:value={subject}
                />
              </div>
              <div class="space-y-2">
                <label for="nl-body" class="text-sm font-medium"
                  >Content (HTML)</label
                >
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
                  Plain text
                  <span class="font-normal text-muted-foreground"
                    >(fallback)</span
                  >
                </label>
                <textarea
                  id="nl-text"
                  bind:value={bodyText}
                  placeholder="Plain text version for email clients that don't support HTML"
                  rows={4}
                  class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                ></textarea>
              </div>

              <div class="flex flex-wrap items-center gap-3">
                <Button
                  variant="outline"
                  onclick={() => (showPreview = true)}
                  disabled={!bodyHtml}
                >
                  <Eye class="mr-2 size-4" />
                  Preview
                </Button>

                <!-- Send mode toggle -->
                <div class="flex rounded-lg border p-1">
                  <button
                    class="rounded-md px-3 py-1 text-sm transition-colors {sendMode === 'now' ? 'bg-primary text-primary-foreground' : 'text-muted-foreground hover:text-foreground'}"
                    onclick={() => (sendMode = "now")}
                  >
                    Send now
                  </button>
                  <button
                    class="rounded-md px-3 py-1 text-sm transition-colors {sendMode === 'scheduled' ? 'bg-primary text-primary-foreground' : 'text-muted-foreground hover:text-foreground'}"
                    onclick={() => (sendMode = "scheduled")}
                  >
                    <Clock class="mr-1 inline size-3" />
                    Schedule
                  </button>
                </div>

                {#if sendMode === "scheduled"}
                  <Input
                    type="datetime-local"
                    bind:value={scheduledDate}
                    class="w-56"
                  />
                {/if}

                <Button
                  onclick={() => (showSendConfirm = true)}
                  disabled={!subject || !bodyHtml || (sendMode === "scheduled" && !scheduledDate)}
                >
                  {#if sendMode === "scheduled"}
                    <Clock class="mr-2 size-4" />
                    Schedule send
                  {:else}
                    <Send class="mr-2 size-4" />
                    Send newsletter
                  {/if}
                </Button>
              </div>
            </Card.Content>
          </Card.Root>
        </div>

        <!-- Sidebar: select from post -->
        <div class="space-y-4">
          <Card.Root>
            <Card.Header>
              <Card.Title class="text-base">
                <div class="flex items-center gap-2">
                  <FileText class="size-4" />
                  Send from post
                </div>
              </Card.Title>
              <Card.Description>
                Select a published entry to use as newsletter content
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
                  {app.collections.find((c) => c.name === selectedCollection)
                    ?.label ?? "Select collection"}
                </Select.Trigger>
                <Select.Content>
                  {#each app.collections as col}
                    <Select.Item value={col.name}>{col.label}</Select.Item>
                  {/each}
                </Select.Content>
              </Select.Root>

              {#if entriesLoading}
                <div class="flex items-center justify-center py-4">
                  <Loader2
                    class="size-4 animate-spin text-muted-foreground"
                  />
                </div>
              {:else if selectedCollection && entries.length === 0}
                <p class="py-2 text-center text-xs text-muted-foreground">
                  No published entries in this collection.
                </p>
              {:else if entries.length > 0}
                <div class="max-h-64 space-y-1 overflow-y-auto">
                  {#each entries as entry}
                    {@const title =
                      (entry.data?.title as string) ||
                      (entry.data?.name as string) ||
                      entry.slug}
                    <button
                      type="button"
                      class="w-full rounded-md px-3 py-2 text-left text-sm transition-colors hover:bg-muted {sourceEntryId === entry.id ? 'bg-primary/10 font-medium' : ''}"
                      onclick={() => selectEntry(entry)}
                    >
                      {title}
                    </button>
                  {/each}
                </div>
              {/if}
            </Card.Content>
          </Card.Root>

          <!-- Prototype: delivery analytics -->
          <Card.Root>
            <Card.Header>
              <Card.Title class="text-base">
                <div class="flex items-center gap-2">
                  <BarChart3 class="size-4" />
                  Delivery Analytics
                </div>
              </Card.Title>
            </Card.Header>
            <Card.Content>
              <p class="text-xs text-muted-foreground">
                Delivery tracking and analytics will be available once the
                backend supports email delivery status reporting.
              </p>
            </Card.Content>
          </Card.Root>
        </div>
      </div>
    </Tabs.Content>

    <!-- History -->
    <Tabs.Content value="history">
      <div class="mt-6">
        {#if loading}
          <div class="flex items-center justify-center py-16">
            <Loader2 class="size-6 animate-spin text-muted-foreground" />
          </div>
        {:else if issues.length === 0}
          <Card.Root>
            <Card.Content
              class="flex flex-col items-center justify-center py-16"
            >
              <Mail class="mb-4 size-12 text-muted-foreground/50" />
              <h2 class="mb-1 text-lg font-semibold">No newsletters sent</h2>
              <p class="mb-6 text-sm text-muted-foreground">
                Compose and send your first newsletter.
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
                  <div class="flex items-start justify-between">
                    <div class="min-w-0 flex-1">
                      <div class="flex items-center gap-2">
                        <Mail class="size-4 shrink-0 text-muted-foreground" />
                        <h3 class="truncate font-semibold">{issue.subject}</h3>
                      </div>
                      <div
                        class="mt-1 flex items-center gap-3 text-xs text-muted-foreground"
                      >
                        {#if issue.sent_at}
                          <span class="flex items-center gap-1">
                            <Send class="size-3" />
                            Sent {formatDate(issue.sent_at)}
                          </span>
                        {:else}
                          <span class="flex items-center gap-1">
                            <Clock class="size-3" />
                            Draft — {formatDate(issue.created_at)}
                          </span>
                        {/if}
                        <span class="flex items-center gap-1">
                          <Users class="size-3" />
                          {issue.recipient_count} recipient{issue.recipient_count !== 1 ? "s" : ""}
                        </span>
                      </div>
                    </div>
                    <Badge variant={issue.sent_at ? "default" : "secondary"}>
                      {issue.sent_at ? "Sent" : "Draft"}
                    </Badge>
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

<!-- Preview dialog -->
<Dialog.Root bind:open={showPreview}>
  <Dialog.Content class="max-h-[85vh] overflow-y-auto sm:max-w-2xl">
    <Dialog.Header>
      <Dialog.Title>Newsletter Preview</Dialog.Title>
      <Dialog.Description>
        {subject || "Untitled"}
      </Dialog.Description>
    </Dialog.Header>
    <div class="rounded-lg border bg-white p-6 text-black">
      {@html bodyHtml}
    </div>
    <Dialog.Footer>
      <Button variant="outline" onclick={() => (showPreview = false)}>
        Close
      </Button>
      <Button
        onclick={() => {
          showPreview = false;
          showSendConfirm = true;
        }}
        disabled={!subject}
      >
        <Send class="mr-2 size-4" />
        Send
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

<!-- Send confirmation -->
<AlertDialog.Root bind:open={showSendConfirm}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>{sendMode === "scheduled" ? "Schedule newsletter" : "Send newsletter"}</AlertDialog.Title>
      <AlertDialog.Description>
        {#if sendMode === "scheduled" && scheduledDate}
          Schedule "{subject}" for {new Date(scheduledDate).toLocaleString()}? It will be sent to all active subscribers at that time.
        {:else}
          Send "{subject}" to all active subscribers now? This action cannot be undone.
        {/if}
      </AlertDialog.Description>
    </AlertDialog.Header>
    <AlertDialog.Footer>
      <AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
      <AlertDialog.Action onclick={handleSend} disabled={sending}>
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
