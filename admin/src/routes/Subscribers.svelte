<script lang="ts">
  import { formatDate as regionalFormatDate } from "$lib/regional/index.svelte";
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import {
    communicationsApi,
    type Subscriber,
    type ImportSubscribersResult,
  } from "$lib/api/communications";
  import { subscribersCsv } from "$lib/subscribers/csv";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import * as Table from "$lib/components/ui/table";
  import * as Card from "$lib/components/ui/card";
  import * as Dialog from "$lib/components/ui/dialog";
  import * as Tabs from "$lib/components/ui/tabs";
  import * as Switch from "$lib/components/ui/switch";
  import { Loader2, Users, Search, Download, Upload } from "@lucide/svelte";

  let subscribers = $state<Subscriber[]>([]);
  let loading = $state(true);
  let loadError = $state(false);
  let search = $state("");
  let statusFilter = $state("all");
  let showImportDialog = $state(false);
  let importing = $state(false);
  let readingFile = $state(false);
  let importFileName = $state("");
  let importCsv = $state("");
  let importError = $state("");
  let fileInputKey = $state(0);
  let sendWelcomeOnImport = $state(false);
  let importResult = $state<ImportSubscribersResult | null>(null);
  let activeLoadToken = 0;
  let activeFileToken = 0;
  const canImport = $derived(Boolean(app.currentSpace?.capabilities?.manage_subscribers));

  $effect(() => {
    const slug = app.currentSpace?.slug;
    subscribers = [];
    search = "";
    statusFilter = "all";
    loadError = false;
    showImportDialog = false;
    resetImportState();
    if (slug) void loadSubscribers(slug);
    else loading = false;
    return () => {
      activeLoadToken++;
    };
  });

  async function loadSubscribers(slug = app.currentSpace?.slug) {
    if (!slug) return;
    const token = ++activeLoadToken;
    loading = true;
    loadError = false;
    let timeout: ReturnType<typeof setTimeout> | undefined;
    try {
      const res = await Promise.race([
        communicationsApi.listSubscribers(slug),
        new Promise<never>((_, reject) => {
          timeout = setTimeout(() => reject(new Error("Subscribers request timed out")), 10000);
        }),
      ]);
      if (token === activeLoadToken) subscribers = res.subscribers ?? [];
    } catch {
      if (token === activeLoadToken) loadError = true;
    } finally {
      clearTimeout(timeout);
      if (token === activeLoadToken) loading = false;
    }
  }

  const filteredSubscribers = $derived(
    subscribers.filter((subscriber) => {
      const query = search.trim().toLowerCase();
      return (
        (statusFilter === "all" || subscriber.status === statusFilter) &&
        (!query ||
          subscriber.email.toLowerCase().includes(query) ||
          subscriber.name.toLowerCase().includes(query))
      );
    }),
  );
  const activeCount = $derived(subscribers.filter((s) => s.status === "active").length);
  const unsubscribedCount = $derived(subscribers.filter((s) => s.status === "unsubscribed").length);

  function exportCsv() {
    if (loading || loadError || !filteredSubscribers.length) return;
    const blob = new Blob([subscribersCsv(filteredSubscribers)], {
      type: "text/csv;charset=utf-8",
    });
    const url = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = url;
    link.download = `subscribers-${app.currentSpace?.slug ?? "export"}.csv`;
    document.body.appendChild(link);
    link.click();
    link.remove();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
    toast.success(`${filteredSubscribers.length} subscribers exported`);
  }

  function resetImportState() {
    activeFileToken++;
    importFileName = "";
    importCsv = "";
    importError = "";
    importResult = null;
    sendWelcomeOnImport = false;
    readingFile = false;
    // Avoid reading reactive state inside the space-change effect.
    fileInputKey = activeFileToken;
  }

  async function handleImportFile(event: Event) {
    const file = (event.target as HTMLInputElement).files?.[0];
    if (!file) return;
    const token = ++activeFileToken;
    importFileName = file.name;
    importCsv = "";
    importResult = null;
    importError = "";
    readingFile = true;
    try {
      const csv = await file.text();
      if (token !== activeFileToken) return;
      if (!csv.trim())
        throw new Error("The CSV file is empty. Choose a file with subscriber rows.");
      importCsv = csv;
    } catch (error) {
      if (token === activeFileToken)
        importError =
          error instanceof Error ? error.message : "Could not read this file. Choose it again.";
    } finally {
      if (token === activeFileToken) readingFile = false;
    }
  }

  async function submitImport() {
    const slug = app.currentSpace?.slug;
    if (!slug || !canImport || importing || readingFile || !importCsv.trim() || importResult)
      return;
    const fileToken = activeFileToken;
    importing = true;
    importError = "";
    try {
      const res = await communicationsApi.importSubscribers(slug, {
        csv: importCsv,
        send_welcome: sendWelcomeOnImport,
      });
      if (app.currentSpace?.slug !== slug || fileToken !== activeFileToken) return;
      importResult = res.result;
      await loadSubscribers(slug);
    } catch (error) {
      if (app.currentSpace?.slug === slug && fileToken === activeFileToken)
        importError =
          error instanceof Error ? error.message : "Could not import subscribers. Try again.";
    } finally {
      importing = false;
    }
  }
</script>

<div class="space-y-4">
  <div class="flex flex-wrap items-center justify-between gap-3">
    <h1 class="text-2xl font-semibold tracking-tight">Subscribers</h1>
    <div class="flex items-center gap-2">
      <Button
        variant="outline"
        size="sm"
        onclick={exportCsv}
        disabled={loading || loadError || !filteredSubscribers.length}
      >
        <Download class="size-4" />Export CSV
      </Button>
      {#if canImport}
        <Button
          size="sm"
          onclick={() => {
            resetImportState();
            showImportDialog = true;
          }}
          disabled={importing}
        >
          <Upload class="size-4" />Import CSV
        </Button>
      {/if}
    </div>
  </div>

  <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
    <Tabs.Root value={statusFilter} onValueChange={(value) => (statusFilter = value)}>
      <Tabs.List>
        <Tabs.Trigger value="all">All</Tabs.Trigger>
        <Tabs.Trigger value="active">
          Active{#if !loading && !loadError}<Badge variant="secondary" class="ml-1.5 text-[10px]">
              {activeCount}
            </Badge>{/if}
        </Tabs.Trigger>
        <Tabs.Trigger value="unsubscribed">
          Unsubscribed{#if !loading && !loadError}<Badge
              variant="secondary"
              class="ml-1.5 text-[10px]"
            >
              {unsubscribedCount}
            </Badge>{/if}
        </Tabs.Trigger>
      </Tabs.List>
    </Tabs.Root>
    <div class="relative w-full sm:w-64">
      <Search class="absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
      <Input
        aria-label="Search subscribers"
        placeholder="Search subscribers..."
        bind:value={search}
        class="pl-9 pr-9"
      />
      {#if loading}<Loader2
          class="pointer-events-none absolute right-3 top-1/2 size-4 -translate-y-1/2 animate-spin text-muted-foreground"
        />{/if}
    </div>
  </div>

  <div class="sr-only" role="status" aria-live="polite">
    {#if loading}Loading subscribers…{/if}
  </div>
  {#if loadError}
    <Card.Root>
      <Card.Content class="flex flex-col items-center justify-center gap-3 py-12 text-center">
        <p class="text-sm font-medium" role="alert">Subscribers could not be loaded.</p>
        <Button variant="outline" onclick={() => loadSubscribers()}>Retry</Button>
      </Card.Content>
    </Card.Root>
  {:else if loading && !subscribers.length}
    <div class="flex items-center justify-center py-16" aria-label="Loading subscribers">
      <Loader2 class="size-6 animate-spin text-muted-foreground" />
    </div>
  {:else}
    {#if !filteredSubscribers.length}
      <Card.Root>
        <Card.Content class="flex flex-col items-center justify-center py-16 text-center">
          <Users class="mb-4 size-12 text-muted-foreground/50" />
          <h2 class="mb-1 text-lg font-semibold">No subscribers</h2>
          <p class="text-sm text-muted-foreground">
            {#if search.trim()}No subscribers match your search.
            {:else if statusFilter === "active"}No active subscribers.
            {:else if statusFilter === "unsubscribed"}No unsubscribed subscribers.
            {:else}Subscribers will appear here when visitors sign up or you import a CSV.{/if}
          </p>
        </Card.Content>
      </Card.Root>
    {:else}
      <div class="overflow-x-auto rounded-lg border" aria-busy={loading}>
        <Table.Root>
          <Table.Header class="[&_th]:static">
            <Table.Row>
              <Table.Head>Subscriber</Table.Head><Table.Head>Status</Table.Head>
              <Table.Head>Subscribed</Table.Head><Table.Head>Unsubscribed</Table.Head>
            </Table.Row>
          </Table.Header>
          <Table.Body>
            {#each filteredSubscribers as subscriber (subscriber.id)}
              <Table.Row>
                <Table.Cell class="max-w-xs whitespace-normal break-words">
                  <p class="font-medium">{subscriber.name || subscriber.email}</p>
                  {#if subscriber.name}<p class="break-all text-xs text-muted-foreground">
                      {subscriber.email}
                    </p>{/if}
                </Table.Cell>
                <Table.Cell>
                  <Badge variant={subscriber.status === "active" ? "default" : "secondary"}>
                    {subscriber.status === "active" ? "Active" : "Unsubscribed"}
                  </Badge>
                </Table.Cell>
                <Table.Cell class="text-muted-foreground">
                  {regionalFormatDate(subscriber.subscribed_at)}
                </Table.Cell>
                <Table.Cell class="text-muted-foreground">
                  {subscriber.unsubscribed_at
                    ? regionalFormatDate(subscriber.unsubscribed_at)
                    : "—"}
                </Table.Cell>
              </Table.Row>
            {/each}
          </Table.Body>
        </Table.Root>
      </div>
    {/if}
    <p class="text-xs text-muted-foreground" role="status">
      {filteredSubscribers.length} of {subscribers.length} subscribers
    </p>
  {/if}
</div>

<Dialog.Root
  open={showImportDialog}
  onOpenChange={(open) => {
    if (!importing) {
      showImportDialog = open;
      if (!open) resetImportState();
    }
  }}
>
  <Dialog.Content class="sm:max-w-lg" showCloseButton={!importing}>
    <Dialog.Header>
      <Dialog.Title>Import subscribers</Dialog.Title>
      <Dialog.Description>
        CSV for {app.currentSpace?.name ?? "this space"}. Include <code>email</code>;
        <code>name</code>
        and <code>status</code> are optional.
      </Dialog.Description>
    </Dialog.Header>
    <Dialog.Body>
      <div class="space-y-4">
        {#if !importResult}
          <div class="space-y-2">
            <label for="subscriber-import-file" class="text-sm font-medium">CSV file</label>
            {#key fileInputKey}<Input
                id="subscriber-import-file"
                type="file"
                accept=".csv,text/csv"
                onchange={handleImportFile}
                disabled={importing || readingFile}
              />{/key}
            <p class="text-xs text-muted-foreground">
              Status: <code>active</code> (default) or <code>unsubscribed</code>. Existing addresses
              are updated. Active rows reactivate unsubscribed addresses.
            </p>
            {#if readingFile}<p class="text-xs text-muted-foreground" role="status">
                Reading file…
              </p>{/if}
          </div>
          <div class="flex items-start justify-between gap-4">
            <div class="space-y-1">
              <label for="subscriber-welcome" class="text-sm font-medium">Send welcome email</label>
              <p class="text-xs text-muted-foreground">
                Send to every active row, including existing subscribers. Leave off for migrated
                lists.
              </p>
            </div>
            <Switch.Root
              id="subscriber-welcome"
              bind:checked={sendWelcomeOnImport}
              disabled={importing}
            />
          </div>
        {:else}
          <div class="space-y-3" role="status">
            <p class="break-all text-sm font-medium">{importFileName}</p>
            <p class="text-sm">
              {importResult.total_rows} rows processed: {importResult.imported} added, {importResult.updated}
              updated, {importResult.reactivated} reactivated, {importResult.skipped} skipped.
            </p>
            {#if importResult.welcome_failed > 0}<p class="text-sm text-destructive">
                {importResult.welcome_failed} welcome emails could not be sent.
              </p>{/if}
            {#if importResult.errors?.length}
              <div class="space-y-2 rounded-md border p-3">
                {#each importResult.errors as item}
                  <div class="break-words text-sm">
                    <p class="font-medium">
                      Row {item.row}{#if item.email}
                        · {item.email}{/if}
                    </p>
                    <p class="text-muted-foreground">{item.error}</p>
                  </div>
                {/each}
              </div>
            {/if}
          </div>
        {/if}
        {#if importError}<p class="text-sm text-destructive" role="alert">{importError}</p>{/if}
      </div>
    </Dialog.Body>
    <Dialog.Footer>
      <Button
        variant="outline"
        onclick={() => {
          showImportDialog = false;
          resetImportState();
        }}
        disabled={importing}
      >
        {importResult ? "Done" : "Cancel"}
      </Button>
      {#if importResult}
        <Button onclick={resetImportState}>Import another file</Button>
      {:else}
        <Button onclick={submitImport} disabled={importing || readingFile || !importCsv.trim()}>
          {#if importing}<Loader2 class="size-4 animate-spin" />Importing…{:else}Import CSV{/if}
        </Button>
      {/if}
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>
