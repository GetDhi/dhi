<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import {
    communicationsApi,
    type Subscriber,
    type ImportSubscribersResult,
  } from "$lib/api/communications";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import * as Table from "$lib/components/ui/table";
  import * as Card from "$lib/components/ui/card";
  import * as Dialog from "$lib/components/ui/dialog";
  import * as Tabs from "$lib/components/ui/tabs";
  import * as Switch from "$lib/components/ui/switch";
  import {
    Loader2,
    Users,
    Search,
    Download,
    Upload,
    Mail,
  } from "@lucide/svelte";

  let subscribers = $state<Subscriber[]>([]);
  let loading = $state(true);
  let search = $state("");
  let statusFilter = $state("all");
  let importInput = $state<HTMLInputElement | null>(null);
  let showImportDialog = $state(false);
  let importing = $state(false);
  let importFileName = $state("");
  let importCsv = $state("");
  let sendWelcomeOnImport = $state(false);
  let importResult = $state<ImportSubscribersResult | null>(null);

  $effect(() => {
    if (app.currentSpace) loadSubscribers();
  });

  async function loadSubscribers() {
    loading = true;
    try {
      const res = await communicationsApi.listSubscribers(
        app.currentSpace!.slug,
      );
      subscribers = res.subscribers ?? [];
    } catch {
      toast.error("Failed to load subscribers");
    } finally {
      loading = false;
    }
  }

  let filteredSubscribers = $derived.by(() => {
    let list = subscribers;
    if (statusFilter !== "all") {
      list = list.filter((s) => s.status === statusFilter);
    }
    if (search) {
      const q = search.toLowerCase();
      list = list.filter(
        (s) =>
          s.email.toLowerCase().includes(q) ||
          s.name.toLowerCase().includes(q),
      );
    }
    return list;
  });

  let activeCount = $derived(
    subscribers.filter((s) => s.status === "active").length,
  );
  let unsubscribedCount = $derived(
    subscribers.filter((s) => s.status === "unsubscribed").length,
  );

  function formatDate(dateStr: string): string {
    return new Date(dateStr).toLocaleDateString(undefined, {
      month: "short",
      day: "numeric",
      year: "numeric",
    });
  }

  // Prototype: CSV export
  function exportCsv() {
    const header = "email,name,status,subscribed_at\n";
    const rows = filteredSubscribers
      .map(
        (s) =>
          `"${s.email}","${s.name}","${s.status}","${s.subscribed_at}"`,
      )
      .join("\n");
    const blob = new Blob([header + rows], { type: "text/csv" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = `subscribers-${app.currentSpace?.slug ?? "export"}.csv`;
    a.click();
    URL.revokeObjectURL(url);
    toast.success("Subscribers exported");
  }

  function handleImportClick() {
    showImportDialog = true;
  }

  async function handleImportFile(e: Event) {
    const input = e.target as HTMLInputElement;
    const file = input.files?.[0];
    if (!file) return;
    importFileName = file.name;
    importCsv = await file.text();
    importResult = null;
  }

  function resetImportState() {
    importFileName = "";
    importCsv = "";
    importResult = null;
    sendWelcomeOnImport = false;
    if (importInput) {
      importInput.value = "";
    }
  }

  async function submitImport() {
    if (!app.currentSpace || !importCsv.trim()) {
      toast.error("Choose a CSV file to import");
      return;
    }
    importing = true;
    try {
      const res = await communicationsApi.importSubscribers(app.currentSpace.slug, {
        csv: importCsv,
        send_welcome: sendWelcomeOnImport,
      });
      importResult = res.result;
      await loadSubscribers();
      toast.success("Subscriber import completed");
    } catch (err) {
      toast.error(
        err instanceof Error ? err.message : "Failed to import subscribers",
      );
    } finally {
      importing = false;
    }
  }
</script>

<div class="space-y-6">
  <div class="flex flex-col gap-4 lg:flex-row lg:items-start lg:justify-between">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight">Subscribers</h1>
      <p class="text-sm text-muted-foreground">
        Manage newsletter subscribers for{" "}
        {app.currentSpace?.name ?? "your space"}
      </p>
    </div>
    <div class="flex flex-wrap gap-2">
      <Button variant="outline" size="sm" onclick={handleImportClick}>
        <Upload class="mr-2 size-4" />
        Import CSV
      </Button>
      <Button
        variant="outline"
        size="sm"
        onclick={exportCsv}
        disabled={filteredSubscribers.length === 0}
      >
        <Download class="mr-2 size-4" />
        Export CSV
      </Button>
    </div>
  </div>

  {#if loading}
    <div class="flex items-center justify-center py-16">
      <Loader2 class="size-6 animate-spin text-muted-foreground" />
    </div>
  {:else}
    <!-- Stats row -->
    <div class="grid gap-4 sm:grid-cols-3">
      <Card.Root>
        <Card.Content class="pt-6">
          <div class="flex items-center gap-3">
            <div
              class="flex size-10 items-center justify-center rounded-lg bg-primary/10"
            >
              <Users class="size-5 text-primary" />
            </div>
            <div>
              <p class="text-2xl font-bold">{subscribers.length}</p>
              <p class="text-xs text-muted-foreground">Total subscribers</p>
            </div>
          </div>
        </Card.Content>
      </Card.Root>
      <Card.Root>
        <Card.Content class="pt-6">
          <div class="flex items-center gap-3">
            <div
              class="flex size-10 items-center justify-center rounded-lg bg-green-500/10"
            >
              <Mail class="size-5 text-green-600" />
            </div>
            <div>
              <p class="text-2xl font-bold">{activeCount}</p>
              <p class="text-xs text-muted-foreground">Active</p>
            </div>
          </div>
        </Card.Content>
      </Card.Root>
      <Card.Root>
        <Card.Content class="pt-6">
          <div class="flex items-center gap-3">
            <div
              class="flex size-10 items-center justify-center rounded-lg bg-muted"
            >
              <Users class="size-5 text-muted-foreground" />
            </div>
            <div>
              <p class="text-2xl font-bold">{unsubscribedCount}</p>
              <p class="text-xs text-muted-foreground">Unsubscribed</p>
            </div>
          </div>
        </Card.Content>
      </Card.Root>
    </div>

    <!-- Filters -->
    <div class="admin-sticky-surface flex flex-col gap-3 px-3 py-3 sm:px-4 lg:flex-row lg:items-center">
      <Tabs.Root
        value={statusFilter}
        onValueChange={(v) => (statusFilter = v)}
        class="flex-1"
      >
        <Tabs.List>
          <Tabs.Trigger value="all">
            All
            <Badge variant="secondary" class="ml-1.5 text-[10px]">
              {subscribers.length}
            </Badge>
          </Tabs.Trigger>
          <Tabs.Trigger value="active">Active</Tabs.Trigger>
          <Tabs.Trigger value="unsubscribed">Unsubscribed</Tabs.Trigger>
        </Tabs.List>
      </Tabs.Root>
      <div class="relative w-full lg:w-64">
        <Search
          class="absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
        />
        <Input
          placeholder="Search subscribers..."
          bind:value={search}
          class="pl-9"
        />
      </div>
    </div>

    {#if filteredSubscribers.length === 0}
      <Card.Root>
        <Card.Content
          class="flex flex-col items-center justify-center py-16"
        >
          <Users class="mb-4 size-12 text-muted-foreground/50" />
          <h2 class="mb-1 text-lg font-semibold">No subscribers</h2>
          <p class="text-sm text-muted-foreground">
            {#if search}
              No subscribers match your search.
            {:else}
              Subscribers will appear here when visitors sign up.
            {/if}
          </p>
        </Card.Content>
      </Card.Root>
    {:else}
      <div class="rounded-lg border">
        <Table.Root>
          <Table.Header>
            <Table.Row>
              <Table.Head>Email</Table.Head>
              <Table.Head>Name</Table.Head>
              <Table.Head>Status</Table.Head>
              <Table.Head>Subscribed</Table.Head>
              <Table.Head>Unsubscribed</Table.Head>
            </Table.Row>
          </Table.Header>
          <Table.Body>
            {#each filteredSubscribers as subscriber (subscriber.id)}
              <Table.Row>
                <Table.Cell class="font-medium">
                  {subscriber.email}
                </Table.Cell>
                <Table.Cell class="text-muted-foreground">
                  {subscriber.name || "—"}
                </Table.Cell>
                <Table.Cell>
                  {#if subscriber.status === "active"}
                    <Badge variant="default">Active</Badge>
                  {:else}
                    <Badge variant="secondary">Unsubscribed</Badge>
                  {/if}
                </Table.Cell>
                <Table.Cell class="text-muted-foreground">
                  {formatDate(subscriber.subscribed_at)}
                </Table.Cell>
                <Table.Cell class="text-muted-foreground">
                  {#if subscriber.unsubscribed_at}
                    {formatDate(subscriber.unsubscribed_at)}
                  {:else}
                    —
                  {/if}
                </Table.Cell>
              </Table.Row>
            {/each}
          </Table.Body>
        </Table.Root>
      </div>
    {/if}
  {/if}
</div>

<Dialog.Root bind:open={showImportDialog}>
  <Dialog.Content class="sm:max-w-2xl">
    <Dialog.Header>
      <Dialog.Title>Import subscribers</Dialog.Title>
      <Dialog.Description>
        Upload a CSV with an <code>email</code> column and optional <code>name</code> and <code>status</code> columns.
      </Dialog.Description>
    </Dialog.Header>

    <div class="space-y-4">
      <div class="rounded-lg border bg-muted/20 p-4">
        <p class="text-sm font-medium">Accepted columns</p>
        <p class="mt-1 text-sm text-muted-foreground">
          Use <code>email</code> for the address, plus optional <code>name</code> and <code>status</code>. Supported status values are <code>active</code> and <code>unsubscribed</code>.
        </p>
      </div>

      <div class="space-y-2">
        <label for="subscriber-import-file" class="text-sm font-medium">CSV file</label>
        <Input
          bind:ref={importInput}
          id="subscriber-import-file"
          type="file"
          accept=".csv,text/csv"
          onchange={handleImportFile}
        />
        <p class="text-xs text-muted-foreground">
          Existing subscribers are updated in place, and unsubscribed rows stay respected during import.
        </p>
      </div>

      {#if importFileName}
        <div class="rounded-lg border p-4">
          <p class="text-sm font-medium">{importFileName}</p>
          <p class="mt-1 text-xs text-muted-foreground">
            Ready to import into {app.currentSpace?.name ?? "this space"}.
          </p>
        </div>
      {/if}

      <div class="flex items-start justify-between gap-4 rounded-lg border p-4">
        <div class="space-y-1">
          <p class="text-sm font-medium">Send welcome email during import</p>
          <p class="text-xs text-muted-foreground">
            Leave this off for migrated lists. Turn it on only if you intentionally want welcome mail sent to imported active subscribers.
          </p>
        </div>
        <Switch.Root bind:checked={sendWelcomeOnImport} />
      </div>

      {#if importResult}
        <div class="space-y-4 rounded-lg border p-4">
          <div class="grid gap-3 sm:grid-cols-5">
            <div class="rounded-lg bg-muted/30 p-3">
              <p class="text-xs text-muted-foreground">Rows</p>
              <p class="text-lg font-semibold">{importResult.total_rows}</p>
            </div>
            <div class="rounded-lg bg-green-500/10 p-3">
              <p class="text-xs text-muted-foreground">Imported</p>
              <p class="text-lg font-semibold">{importResult.imported}</p>
            </div>
            <div class="rounded-lg bg-blue-500/10 p-3">
              <p class="text-xs text-muted-foreground">Updated</p>
              <p class="text-lg font-semibold">{importResult.updated}</p>
            </div>
            <div class="rounded-lg bg-amber-500/10 p-3">
              <p class="text-xs text-muted-foreground">Reactivated</p>
              <p class="text-lg font-semibold">{importResult.reactivated}</p>
            </div>
            <div class="rounded-lg bg-red-500/10 p-3">
              <p class="text-xs text-muted-foreground">Skipped</p>
              <p class="text-lg font-semibold">{importResult.skipped}</p>
            </div>
          </div>

          {#if importResult.errors && importResult.errors.length > 0}
            <div class="space-y-2">
              <p class="text-sm font-medium">Rows that need attention</p>
              <div class="max-h-52 space-y-2 overflow-y-auto rounded-lg border bg-muted/20 p-3">
                {#each importResult.errors as item}
                  <div class="rounded-md border bg-background p-3 text-sm">
                    <p class="font-medium">
                      Row {item.row}
                      {#if item.email}
                        <span class="font-normal text-muted-foreground"> · {item.email}</span>
                      {/if}
                    </p>
                    <p class="mt-1 text-muted-foreground">{item.error}</p>
                  </div>
                {/each}
              </div>
            </div>
          {/if}
        </div>
      {/if}
    </div>

    <Dialog.Footer>
      <Button
        variant="outline"
        onclick={() => {
          if (importing) return;
          showImportDialog = false;
          resetImportState();
        }}
      >
        Close
      </Button>
      <Button
        variant="outline"
        onclick={resetImportState}
        disabled={importing}
      >
        Clear file
      </Button>
      <Button onclick={submitImport} disabled={importing || !importCsv.trim()}>
        {#if importing}
          <Loader2 class="mr-2 size-4 animate-spin" />
          Importing
        {:else}
          <Upload class="mr-2 size-4" />
          Start import
        {/if}
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>
