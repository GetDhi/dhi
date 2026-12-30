<script lang="ts">
  import RegionalDateInput from "$lib/regional/DateInput.svelte";
  import {
    fromDateTimeInput,
    settings as regionalSettings,
    formatDateTime,
  } from "$lib/regional/index.svelte";
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import {
    communicationsApi,
    type NewsletterDelivery,
    type NewsletterIssue,
  } from "$lib/api/communications";
  import { contentApi, type Entry } from "$lib/api/content";
  import { extensionsApi } from "$lib/api/extensions";
  import { systemApi, type RuntimeStatus } from "$lib/api/system";
  import { htmlToPlainText, newsletterFromEntry, newsletterPreview } from "$lib/newsletter/content";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import * as Card from "$lib/components/ui/card";
  import * as Dialog from "$lib/components/ui/dialog";
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
  import * as Select from "$lib/components/ui/select";
  import * as Tabs from "$lib/components/ui/tabs";
  import {
    Loader2,
    Send,
    Mail,
    Eye,
    Search,
    FileText,
    ChevronLeft,
    ChevronRight,
  } from "@lucide/svelte";

  const canSend = $derived(Boolean(app.currentSpace?.capabilities?.send_newsletters));
  let activeView = $state("compose");
  let issues = $state<NewsletterIssue[]>([]);
  let loading = $state(true);
  let loadError = $state(false);
  let search = $state("");
  let statusFilter = $state("all");
  let runtimeStatus = $state<RuntimeStatus | null>(null);
  let runtimeLoading = $state(false);
  let subject = $state("");
  let bodyHtml = $state("");
  let bodyText = $state("");
  let sourceEntryId = $state("");
  let sourceTitle = $state("");
  let sending = $state(false);
  let sendError = $state("");
  let showSendConfirm = $state(false);
  let scheduledDate = $state("");
  let sendMode = $state<"now" | "scheduled">("now");
  let showPreview = $state(false);
  let showEntryPicker = $state(false);
  let entries = $state<Entry[]>([]);
  let entriesLoading = $state(false);
  let entriesError = $state("");
  let selectedCollection = $state("");
  let entrySearch = $state("");
  let entryPage = $state(1);
  let entryTotal = $state(0);
  let copyingEntry = $state(false);
  let showIssueDetail = $state(false);
  let detailView = $state("deliveries");
  let selectedIssue = $state<NewsletterIssue | null>(null);
  let issueDeliveries = $state<NewsletterDelivery[]>([]);
  let deliveriesLoading = $state(false);
  let deliveriesError = $state(false);
  let spaceGeneration = 0,
    issueToken = 0,
    runtimeToken = 0,
    entryToken = 0,
    detailToken = 0;

  async function read<T>(request: Promise<T>): Promise<T> {
    let timer: ReturnType<typeof setTimeout> | undefined;
    try {
      return await Promise.race([
        request,
        new Promise<never>((_, reject) => {
          timer = setTimeout(() => reject(new Error("Request timed out")), 10000);
        }),
      ]);
    } finally {
      clearTimeout(timer);
    }
  }

  $effect(() => {
    const slug = app.currentSpace?.slug;
    spaceGeneration++;
    issues = [];
    search = "";
    statusFilter = "all";
    activeView = app.currentSpace?.capabilities?.send_newsletters ? "compose" : "history";
    showPreview = showSendConfirm = showIssueDetail = showEntryPicker = false;
    selectedIssue = null;
    selectedCollection = "";
    entrySearch = "";
    entryPage = 1;
    resetCompose();
    runtimeStatus = null;
    loadError = false;
    if (slug) {
      void loadIssues(slug);
      void loadRuntime();
    } else loading = false;
    return () => {
      spaceGeneration++;
      issueToken++;
      runtimeToken++;
      entryToken++;
      detailToken++;
    };
  });

  $effect(() => {
    if (!canSend) activeView = "history";
  });

  async function loadIssues(slug = app.currentSpace?.slug) {
    if (!slug) return;
    const token = ++issueToken;
    loading = true;
    loadError = false;
    try {
      const res = await read(communicationsApi.listIssues(slug));
      if (token === issueToken) issues = res.issues ?? [];
    } catch {
      if (token === issueToken) loadError = true;
    } finally {
      if (token === issueToken) loading = false;
    }
  }

  async function loadRuntime() {
    const token = ++runtimeToken;
    runtimeLoading = true;
    try {
      const res = await read(systemApi.runtime());
      if (token === runtimeToken) runtimeStatus = res.runtime;
    } catch {
      if (token === runtimeToken) runtimeStatus = null;
    } finally {
      if (token === runtimeToken) runtimeLoading = false;
    }
  }

  const schedulerActive = $derived(
    Boolean(
      runtimeStatus?.scheduled_newsletters?.enabled &&
      runtimeStatus.scheduled_newsletters.status === "active",
    ),
  );
  const plainText = $derived(bodyText.trim() ? bodyText : htmlToPlainText(bodyHtml));
  const filteredIssues = $derived(
    issues.filter((issue) => {
      const state = issueState(issue);
      return (
        (statusFilter === "all" ||
          (statusFilter === "failed" ? issue.delivery.failed > 0 : state === statusFilter)) &&
        issue.subject.toLowerCase().includes(search.trim().toLowerCase())
      );
    }),
  );
  const scheduledCount = $derived(
    issues.filter((issue) => issueState(issue) === "scheduled").length,
  );
  const scheduleError = $derived(validateSchedule());

  function validateSchedule() {
    if (sendMode !== "scheduled" || !scheduledDate.trim()) return "";
    try {
      const instant = fromDateTimeInput(scheduledDate);
      if (new Date(instant).getTime() <= Date.now()) return "Choose a delivery time in the future.";
    } catch (error) {
      return error instanceof Error ? error.message : "Choose a valid delivery time.";
    }
    return "";
  }

  function resetCompose() {
    subject = bodyHtml = bodyText = sourceEntryId = sourceTitle = scheduledDate = sendError = "";
    sendMode = "now";
  }

  function reviewSend() {
    if (!canSend || sending || !subject.trim() || !bodyHtml.trim()) return;
    sendError = validateSchedule();
    if (sendMode === "scheduled" && (!scheduledDate.trim() || !schedulerActive)) return;
    if (sendError) return;
    showSendConfirm = true;
  }

  async function handleSend() {
    const slug = app.currentSpace?.slug,
      generation = spaceGeneration;
    if (!slug || !canSend || sending) return;
    sendError = validateSchedule();
    if (
      sendError ||
      !subject.trim() ||
      !bodyHtml.trim() ||
      (sendMode === "scheduled" && (!scheduledDate.trim() || !schedulerActive))
    )
      return;
    sending = true;
    try {
      const res = await communicationsApi.sendNewsletter(slug, {
        subject: subject.trim(),
        body_html: bodyHtml,
        body_text: plainText,
        source_entry_id: sourceEntryId || undefined,
        scheduled_at: sendMode === "scheduled" ? fromDateTimeInput(scheduledDate) : undefined,
      });
      if (generation !== spaceGeneration) return;
      if (res.issue.scheduled_at && !res.issue.sent_at) toast.success("Newsletter scheduled");
      else if (res.issue.delivery.failed)
        toast.info(
          `${res.issue.delivery.sent} sent, ${res.issue.delivery.failed} failed. Review delivery details.`,
        );
      else
        toast.success(
          `Newsletter sent to ${res.issue.recipient_count} ${res.issue.recipient_count === 1 ? "subscriber" : "subscribers"}`,
        );
      showSendConfirm = false;
      resetCompose();
      activeView = "history";
      await loadIssues(slug);
    } catch (error) {
      if (generation === spaceGeneration)
        sendError =
          error instanceof Error ? error.message : "Could not send this newsletter. Try again.";
    } finally {
      sending = false;
    }
  }

  $effect(() => {
    const slug = app.currentSpace?.slug,
      collection = selectedCollection,
      query = entrySearch,
      page = entryPage;
    const open = showEntryPicker;
    entryToken++;
    entries = [];
    entriesError = "";
    if (!open || !slug || !collection) {
      entriesLoading = false;
      return;
    }
    entriesLoading = true;
    const timer = setTimeout(() => void loadEntries(slug, collection, query, page), 200);
    return () => {
      clearTimeout(timer);
      entryToken++;
    };
  });

  async function loadEntries(
    slug = app.currentSpace?.slug,
    collection = selectedCollection,
    query = entrySearch,
    page = entryPage,
  ) {
    if (!slug || !collection) return;
    const token = ++entryToken;
    entriesLoading = true;
    entriesError = "";
    try {
      const res = await read(
        contentApi.list(slug, collection, {
          status: "published",
          search: query.trim(),
          page,
          limit: 20,
        }),
      );
      if (token !== entryToken) return;
      entries = res.entries ?? [];
      entryTotal = res.total;
    } catch {
      if (token === entryToken) entriesError = "Published entries could not be loaded.";
    } finally {
      if (token === entryToken) entriesLoading = false;
    }
  }

  async function selectEntry(entry: Entry) {
    const slug = app.currentSpace?.slug,
      generation = spaceGeneration;
    if (!slug || copyingEntry) return;
    copyingEntry = true;
    entriesError = "";
    try {
      const [res, renderer, extensions] = await Promise.all([
        read(contentApi.getLiveVersion(slug, selectedCollection, entry.id)),
        import("$lib/editor/document-schema"),
        read(extensionsApi.list(slug)).catch(() => ({ extensions: [] })),
      ]);
      if (generation !== spaceGeneration || !showEntryPicker) return;
      const content = newsletterFromEntry(
        res.version.data,
        entry.slug || "Untitled entry",
        (value) =>
          renderer.documentToHtml(
            value,
            extensions.extensions
              .filter((item) => item.installed && item.enabled)
              .flatMap((item) => item.node_types ?? []),
            "export",
          ),
      );
      subject = content.subject;
      bodyHtml = content.html;
      bodyText = "";
      sourceEntryId = entry.id;
      sourceTitle = content.subject;
      showEntryPicker = false;
    } catch {
      if (generation === spaceGeneration)
        entriesError = "The published version could not be copied. Try again.";
    } finally {
      copyingEntry = false;
    }
  }

  async function openIssueDetail(issue: NewsletterIssue) {
    selectedIssue = issue;
    detailView = "deliveries";
    showIssueDetail = true;
    await loadDeliveries(issue);
  }

  async function loadDeliveries(issue = selectedIssue) {
    const slug = app.currentSpace?.slug;
    if (!slug || !issue) return;
    const token = ++detailToken;
    issueDeliveries = [];
    deliveriesLoading = true;
    deliveriesError = false;
    try {
      const res = await read(communicationsApi.listIssueDeliveries(slug, issue.id));
      if (token !== detailToken) return;
      issueDeliveries = res.deliveries ?? [];
      if (res.issue) {
        selectedIssue = res.issue;
        issues = issues.map((item) => (item.id === res.issue.id ? res.issue : item));
      }
    } catch {
      if (token === detailToken) deliveriesError = true;
    } finally {
      if (token === detailToken) deliveriesLoading = false;
    }
  }

  function issueState(issue: NewsletterIssue) {
    return issue.sent_at ? "sent" : issue.scheduled_at ? "scheduled" : "unsent";
  }
</script>

<div class="space-y-4">
  <h1 class="text-2xl font-semibold tracking-tight">Newsletter</h1>
  <Tabs.Root
    value={activeView}
    onValueChange={(value) => {
      activeView = value;
      if (value === "history") void loadIssues();
    }}
  >
    <div class="flex flex-wrap items-center justify-between gap-3">
      <Tabs.List>
        {#if canSend}<Tabs.Trigger value="compose">Compose</Tabs.Trigger>{/if}
        <Tabs.Trigger value="history">
          History{#if scheduledCount > 0}<Badge variant="secondary" class="ml-1.5 text-[10px]">
              {scheduledCount} scheduled
            </Badge>{/if}
        </Tabs.Trigger>
      </Tabs.List>
      {#if activeView === "compose" && canSend}
        <div class="flex gap-2">
          <Button
            size="sm"
            variant="outline"
            disabled={!bodyHtml.trim() || sending}
            onclick={() => (showPreview = true)}
          >
            <Eye class="size-4" />Preview
          </Button>
          <Button
            size="sm"
            onclick={reviewSend}
            disabled={sending ||
              !subject.trim() ||
              !bodyHtml.trim() ||
              Boolean(scheduleError) ||
              (sendMode === "scheduled" && (!scheduledDate.trim() || !schedulerActive))}
          >
            <Send class="size-4" />{sendMode === "scheduled" ? "Review schedule" : "Review send"}
          </Button>
        </div>
      {/if}
    </div>
    {#if canSend}
      <Tabs.Content value="compose" class="mt-4">
        <fieldset disabled={sending} class="min-w-0 space-y-4">
          <div class="flex flex-col gap-3 sm:flex-row sm:items-end">
            <div class="min-w-0 flex-1 space-y-2">
              <label for="nl-subject" class="text-sm font-medium">Subject</label><Input
                id="nl-subject"
                bind:value={subject}
              />
            </div>
            <Button
              variant="outline"
              size="sm"
              onclick={() => {
                showEntryPicker = true;
              }}
            >
              <FileText class="size-4" />Use published entry
            </Button>
          </div>
          {#if sourceTitle}<p class="break-words text-xs text-muted-foreground">
              Copied from {sourceTitle}
            </p>{/if}
          <div class="space-y-2">
            <label for="nl-body" class="text-sm font-medium">Message (HTML)</label><textarea
              id="nl-body"
              bind:value={bodyHtml}
              rows={14}
              class="w-full rounded-md border border-input bg-background px-3 py-2 font-mono text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
            ></textarea>
          </div>
          <details class="space-y-2">
            <summary class="w-fit cursor-pointer text-sm font-medium">
              Plain-text version <span class="font-normal text-muted-foreground">(optional)</span>
            </summary><textarea
              aria-label="Plain-text version"
              bind:value={bodyText}
              placeholder="Generated from your message when left blank"
              rows={4}
              class="mt-2 w-full rounded-md border border-input bg-background px-3 py-2 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
            ></textarea>
          </details>
          <div class="flex flex-wrap items-start gap-x-6 gap-y-3">
            <fieldset class="space-y-2">
              <legend class="text-sm font-medium">Delivery</legend>
              <div class="flex items-center gap-4">
                <label class="flex items-center gap-2 text-sm">
                  <input type="radio" bind:group={sendMode} value="now" />Send now
                </label><label class="flex items-center gap-2 text-sm">
                  <input type="radio" bind:group={sendMode} value="scheduled" />Schedule
                </label>
              </div>
            </fieldset>
            {#if sendMode === "scheduled"}
              <div class="w-full space-y-2 sm:w-72">
                <label for="nl-scheduled-date" class="text-sm font-medium">
                  Send time <span class="font-normal text-muted-foreground">
                    ({regionalSettings().timezone})
                  </span>
                </label><RegionalDateInput
                  id="nl-scheduled-date"
                  type="datetime-local"
                  bind:value={scheduledDate}
                  disabled={sending}
                />{#if scheduleError}<p class="text-xs text-destructive" role="alert">
                    {scheduleError}
                  </p>{/if}
              </div>
              {#if runtimeLoading}<p class="text-xs text-muted-foreground" role="status">
                  Checking scheduling…
                </p>{:else if !schedulerActive}<div class="space-y-2">
                  <p class="text-xs text-destructive" role="alert">
                    Scheduling is unavailable. Send now or try again.
                  </p>
                  <Button variant="outline" size="sm" onclick={loadRuntime}>
                    Retry scheduling check
                  </Button>
                </div>{/if}
            {/if}
          </div>
          {#if sendError && !showSendConfirm && sendError !== scheduleError}
            <p class="text-sm text-destructive" role="alert">{sendError}</p>
          {/if}
        </fieldset>
      </Tabs.Content>
    {/if}
    <Tabs.Content value="history" class="mt-4 space-y-4">
      <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <Select.Root
          type="single"
          value={statusFilter}
          onValueChange={(value) => {
            if (value) statusFilter = value;
          }}
        >
          <Select.Trigger aria-label="Filter newsletter history" class="w-40">
            {{
              all: "All issues",
              scheduled: "Scheduled",
              sent: "Sent",
              failed: "With failures",
              unsent: "Not sent",
            }[statusFilter]}
          </Select.Trigger><Select.Content>
            {#each [{ value: "all", label: "All issues" }, { value: "scheduled", label: "Scheduled" }, { value: "sent", label: "Sent" }, { value: "failed", label: "With failures" }, { value: "unsent", label: "Not sent" }] as option}<Select.Item
                value={option.value}
              >
                {option.label}
              </Select.Item>{/each}
          </Select.Content>
        </Select.Root>
        <div class="relative w-full sm:w-64">
          <Search
            class="absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
          /><Input
            aria-label="Search newsletters"
            placeholder="Search newsletters..."
            bind:value={search}
            class="pl-9 pr-9"
          />{#if loading}<Loader2
              class="absolute right-3 top-1/2 size-4 -translate-y-1/2 animate-spin text-muted-foreground"
            />{/if}
        </div>
      </div>
      {#if loadError}
        <Card.Root>
          <Card.Content class="flex flex-col items-center justify-center gap-3 py-12">
            <p class="text-sm font-medium" role="alert">Newsletters could not be loaded.</p>
            <Button variant="outline" onclick={() => loadIssues()}>Retry</Button>
          </Card.Content>
        </Card.Root>
      {:else if loading && !issues.length}<div
          class="flex justify-center py-16"
          role="status"
          aria-label="Loading newsletters"
        >
          <Loader2 class="size-6 animate-spin text-muted-foreground" />
        </div>
      {:else}
        {#if !filteredIssues.length}
          <Card.Root>
            <Card.Content class="flex flex-col items-center justify-center py-16 text-center">
              <Mail class="mb-4 size-12 text-muted-foreground/50" />
              <h2 class="mb-1 text-lg font-semibold">
                {issues.length ? "No matching newsletters" : "No newsletters yet"}
              </h2>
              <p class="text-sm text-muted-foreground">
                {issues.length
                  ? "Try another search or status."
                  : "Sent and scheduled newsletters will appear here."}
              </p>
            </Card.Content>
          </Card.Root>
        {:else}
          <div class="space-y-3">
            {#each filteredIssues as issue (issue.id)}
              <div class="rounded-lg border px-4 py-3">
                <div class="flex items-start justify-between gap-3">
                  <div class="min-w-0">
                    <div class="flex flex-wrap items-center gap-2">
                      <h2 class="break-words text-sm font-semibold">{issue.subject}</h2>
                      <Badge variant={issueState(issue) === "sent" ? "default" : "secondary"}>
                        {issueState(issue) === "sent"
                          ? "Sent"
                          : issueState(issue) === "scheduled"
                            ? "Scheduled"
                            : "Not sent"}
                      </Badge>
                    </div>
                    <div class="mt-2 flex flex-wrap gap-x-4 gap-y-1 text-xs text-muted-foreground">
                      <span>
                        {formatDateTime(issue.sent_at || issue.scheduled_at || issue.created_at)}
                      </span>{#if issue.sent_at}<span>
                          {issue.recipient_count} recipients · {issue.delivery.sent} sent
                        </span>{#if issue.delivery.failed}<span class="text-destructive">
                            {issue.delivery.failed} failed
                          </span>{/if}{:else if issue.scheduled_at}<span>
                          Active subscribers at send time
                        </span>{/if}
                    </div>
                  </div>
                  <Button
                    variant="ghost"
                    size="sm"
                    aria-label={`View details for ${issue.subject}`}
                    onclick={() => openIssueDetail(issue)}
                  >
                    Details
                  </Button>
                </div>
              </div>
            {/each}
          </div>
        {/if}
        <p class="text-xs text-muted-foreground" role="status">
          {filteredIssues.length} of {issues.length} newsletters
        </p>
      {/if}
    </Tabs.Content>
  </Tabs.Root>
</div>

<Dialog.Root bind:open={showPreview}>
  <Dialog.Content class="sm:max-w-3xl">
    <Dialog.Header>
      <Dialog.Title>Preview</Dialog.Title><Dialog.Description>
        {subject || "Untitled newsletter"}
      </Dialog.Description>
    </Dialog.Header>
    <Dialog.Body>
      <iframe
        title="Newsletter preview"
        sandbox=""
        referrerpolicy="no-referrer"
        srcdoc={newsletterPreview(bodyHtml)}
        class="h-96 w-full rounded-md border bg-white"
      ></iframe>
      <details>
        <summary class="cursor-pointer text-sm font-medium">Plain-text version</summary>
        <pre class="mt-2 whitespace-pre-wrap break-words text-sm">{plainText}</pre>
      </details>
    </Dialog.Body>
    <Dialog.Footer>
      <Button variant="outline" onclick={() => (showPreview = false)}>Close</Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

<Dialog.Root
  open={showEntryPicker}
  onOpenChange={(open) => {
    if (!copyingEntry) showEntryPicker = open;
  }}
>
  <Dialog.Content class="sm:max-w-xl" showCloseButton={!copyingEntry}>
    <Dialog.Header>
      <Dialog.Title>Use published entry</Dialog.Title><Dialog.Description>
        Replaces the subject and message with the published version.
      </Dialog.Description>
    </Dialog.Header>
    <Dialog.Body>
      <div class="space-y-3">
        <Select.Root
          type="single"
          value={selectedCollection}
          disabled={copyingEntry}
          onValueChange={(value) => {
            if (value) {
              selectedCollection = value;
              entryPage = 1;
            }
          }}
        >
          <Select.Trigger aria-label="Entry collection" class="w-full">
            {app.collections.find((collection) => collection.name === selectedCollection)?.label ??
              "Choose collection"}
          </Select.Trigger><Select.Content>
            {#each app.collections as collection}<Select.Item value={collection.name}>
                {collection.label}
              </Select.Item>{/each}
          </Select.Content>
        </Select.Root>
        {#if selectedCollection}<Input
            aria-label="Search published entries"
            placeholder="Search entries..."
            value={entrySearch}
            disabled={copyingEntry}
            oninput={(event) => {
              entrySearch = event.currentTarget.value;
              entryPage = 1;
            }}
          />{/if}
        {#if entriesError}<p class="text-sm text-destructive" role="alert">{entriesError}</p>
          <Button size="sm" variant="outline" onclick={() => loadEntries()} disabled={copyingEntry}>
            Retry
          </Button>{/if}
        {#if entriesLoading || copyingEntry}<div
            class="flex justify-center py-8"
            role="status"
            aria-label={copyingEntry ? "Copying published entry" : "Loading entries"}
          >
            <Loader2 class="size-5 animate-spin text-muted-foreground" />
          </div>
        {:else if selectedCollection && !entriesError}
          <div >
            {#each entries as entry (entry.id)}<button
                type="button"
                class="block w-full rounded-md px-3 py-2 text-left text-sm hover:bg-muted focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                onclick={() => selectEntry(entry)}
              >
                {String(entry.data.title || entry.data.name || entry.slug || "Untitled entry")}
              </button>{:else}<p class="py-8 text-center text-sm text-muted-foreground">
                No published entries match.
              </p>{/each}
          </div>
          <div class="flex items-center justify-between gap-2 text-xs text-muted-foreground">
            <span>{entryTotal} entries</span>{#if entryTotal > 20}<div
                class="flex items-center gap-2"
              >
                <Button
                  size="icon-sm"
                  variant="outline"
                  aria-label="Previous entries"
                  disabled={entryPage <= 1}
                  onclick={() => entryPage--}
                >
                  <ChevronLeft class="size-4" />
                </Button><span>{entryPage} / {Math.ceil(entryTotal / 20)}</span><Button
                  size="icon-sm"
                  variant="outline"
                  aria-label="Next entries"
                  disabled={entryPage * 20 >= entryTotal}
                  onclick={() => entryPage++}
                >
                  <ChevronRight class="size-4" />
                </Button>
              </div>{/if}
          </div>
        {/if}
      </div>
    </Dialog.Body>
    <Dialog.Footer>
      <Button variant="outline" disabled={copyingEntry} onclick={() => (showEntryPicker = false)}>
        Cancel
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

<Dialog.Root
  open={showIssueDetail}
  onOpenChange={(open) => {
    showIssueDetail = open;
    if (!open) detailToken++;
  }}
>
  <Dialog.Content class="sm:max-w-3xl">
    <Dialog.Header>
      <Dialog.Title class="break-words">
        {selectedIssue?.subject ?? "Newsletter"}
      </Dialog.Title><Dialog.Description>
        {selectedIssue
          ? formatDateTime(
              selectedIssue.sent_at || selectedIssue.scheduled_at || selectedIssue.created_at,
            )
          : "Delivery details"}
      </Dialog.Description>
    </Dialog.Header>
    <Dialog.Body>
      {#if selectedIssue}
        <Tabs.Root bind:value={detailView}>
          <Tabs.List>
            <Tabs.Trigger value="deliveries">Deliveries</Tabs.Trigger><Tabs.Trigger value="content">
              Message
            </Tabs.Trigger>
          </Tabs.List>
          <Tabs.Content value="deliveries" class="mt-4 space-y-3">
            {#if deliveriesLoading}<div
                class="flex justify-center py-10"
                role="status"
                aria-label="Loading deliveries"
              >
                <Loader2 class="size-5 animate-spin text-muted-foreground" />
              </div>
            {:else if deliveriesError}<p class="text-sm text-destructive" role="alert">
                Delivery details could not be loaded.
              </p>
              <Button variant="outline" onclick={() => loadDeliveries()}>Retry</Button>
            {:else}
              {#if selectedIssue.sent_at}<p class="text-sm text-muted-foreground">
                  {selectedIssue.recipient_count} recipients · {selectedIssue.delivery.sent} sent · {selectedIssue
                    .delivery.failed} failed
                </p>{/if}
              <div class="space-y-2">
                {#each issueDeliveries as delivery (delivery.id)}<div
                    class="rounded-md border px-3 py-2"
                  >
                    <div class="flex flex-wrap items-center justify-between gap-2">
                      <p class="break-all text-sm font-medium">{delivery.email}</p>
                      <Badge variant={delivery.status === "failed" ? "destructive" : "secondary"}>
                        {delivery.status === "failed" ? "Failed" : "Sent"}
                      </Badge>
                    </div>
                    {#if delivery.sent_at}<p class="mt-1 text-xs text-muted-foreground">
                        {formatDateTime(delivery.sent_at)}
                      </p>{/if}{#if delivery.error}<p
                        class="mt-1 break-words text-xs text-destructive"
                      >
                        {delivery.error}
                      </p>{/if}
                  </div>{:else}<p class="py-8 text-center text-sm text-muted-foreground">
                    {issueState(selectedIssue) === "scheduled"
                      ? "Deliveries will appear after the scheduled send."
                      : "No delivery records."}
                  </p>{/each}
              </div>
            {/if}
          </Tabs.Content><Tabs.Content value="content" class="mt-4">
            <iframe
              title="Saved newsletter message"
              sandbox=""
              referrerpolicy="no-referrer"
              srcdoc={newsletterPreview(selectedIssue.body_html)}
              class="h-80 w-full rounded-md border bg-white"
            ></iframe>
          </Tabs.Content>
        </Tabs.Root>
      {/if}
    </Dialog.Body><Dialog.Footer>
      <Button
        variant="outline"
        onclick={() => {
          showIssueDetail = false;
          detailToken++;
        }}
      >
        Close
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

<AlertDialog.Root
  open={showSendConfirm}
  onOpenChange={(open) => {
    if (!sending) showSendConfirm = open;
  }}
>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>
      {sendMode === "scheduled" ? "Schedule newsletter?" : "Send newsletter now?"}
      </AlertDialog.Title>
    </AlertDialog.Header>
    <AlertDialog.Body>
      <AlertDialog.Description>
          {#if sendMode === "scheduled"}“{subject}” will be sent on {scheduledDate
              ? formatDateTime(scheduledDate)
              : "the selected date"} ({regionalSettings().timezone}) to subscribers active at that
            time.{:else}Send “{subject}” to all active subscribers. This cannot be undone.{/if}
        </AlertDialog.Description>
      {#if sendError}<p class="text-sm text-destructive" role="alert">
              {sendError}
            </p>{/if}
    </AlertDialog.Body>
    <AlertDialog.Footer>
      <AlertDialog.Cancel disabled={sending}>Cancel</AlertDialog.Cancel><Button
        onclick={handleSend}
        disabled={sending}
      >
        {#if sending}<Loader2 class="size-4 animate-spin" />{sendMode === "scheduled"
            ? "Scheduling…"
            : "Sending…"}{:else}{sendMode === "scheduled" ? "Schedule" : "Send now"}{/if}
      </Button>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>
