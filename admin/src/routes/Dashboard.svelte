<script lang="ts">
  import { untrack } from "svelte";
  import { app } from "$lib/stores/app.svelte";
  import { navigate } from "$lib/router";
  import { assetsApi } from "$lib/api/assets";
  import { permissionsApi } from "$lib/api/permissions";
  import { contentApi } from "$lib/api/content";
  import { spacesApi } from "$lib/api/spaces";
  import * as Card from "$lib/components/ui/card";
  import { Button } from "$lib/components/ui/button";
  import {
    FileText,
    Image,
    Users,
    Plus,
    ArrowRight,
    Globe,
    Upload,
    CheckCircle2,
    Settings,
    Loader2,
  } from "@lucide/svelte";
  import { Badge } from "$lib/components/ui/badge";
  let collectionCount = $derived(app.collections.length);
  let mediaCount = $state<number | null>(null);
  let memberCount = $state<number | null>(null);
  let initialContentReady = $state(false);
  let domainReady = $state(false);
  let metricsLoading = $state(false);
  let metricsRequestedKey = $state("");
  let metricsLoadedKey = $state("");
  let dismissedSpaces = $state<Record<string, boolean>>({});
  let dismissalLoadedFor = $state("");
  const checklistStorageKey = $derived(
    app.currentSpace ? `dhi:getting-started:dismissed:${app.currentSpace.id}` : "",
  );
  $effect(() => {
    const key = checklistStorageKey;
    if (!key) {
      dismissalLoadedFor = "";
      return;
    }
    let dismissed = false;
    try {
      dismissed = localStorage.getItem(key) === "true";
    } catch {
      /* Storage may be disabled. */
    }
    untrack(() => {
      dismissedSpaces[key] = dismissedSpaces[key] || dismissed;
      dismissalLoadedFor = key;
    });
  });
  function dismissGettingStarted() {
    if (!checklistStorageKey) return;
    dismissedSpaces[checklistStorageKey] = true;
    try {
      localStorage.setItem(checklistStorageKey, "true");
    } catch {
      /* Keep dismissal for this session. */
    }
  }

  const capabilities = $derived(app.currentSpace?.capabilities);
  const canReadAdmin = $derived(!!capabilities?.read_admin);
  const canManageCollections = $derived(!!capabilities?.manage_collections);
  const canManageMembers = $derived(!!capabilities?.manage_members);
  const canManageDomains = $derived(!!capabilities?.manage_domains);

  const gettingStartedChecklist = $derived.by(() =>
    [
      {
        id: "collections",
        applicable: canManageCollections,
        optional: false,
        title: "Model your content",
        description:
          app.collections.length > 0
            ? "Collections are already in place."
            : "Create your first collection so editors have somewhere to publish.",
        done: app.collections.length > 0,
        action: "Collections",
        href: app.collections.length > 0 ? "/settings/collections" : "/settings/collections/new",
      },
      {
        id: "branding",
        applicable: Boolean(capabilities?.manage_site),
        optional: false,
        title: "Add site branding",
        description: app.currentSpace?.site?.site_name
          ? "Review your site name, logo, and SEO defaults."
          : "Set your site name, logo, and metadata before launch.",
        done: Boolean(app.currentSpace?.site?.site_name),
        action: "Settings",
        href: "/settings",
      },
      {
        id: "content",
        applicable: Boolean(capabilities?.publish_entries),
        optional: false,
        title: "Publish initial content",
        description: initialContentReady
          ? "Published content is in place."
          : app.collections.length > 0
            ? "Publish an entry in one of your collections."
            : "Create a collection, then publish your first entry.",
        done: initialContentReady,
        action: app.collections.length > 0 ? "Open content" : "Create collection",
        href:
          app.collections.length > 0
            ? `/content/${app.collections[0]?.name}`
            : "/settings/collections/new",
      },
      {
        id: "domain",
        applicable: canManageDomains,
        optional: true,
        title: "Connect a custom domain",
        description: "Optional: use your own domain for the public site.",
        done: domainReady,
        action: "Domains",
        href: "/settings",
      },
    ].filter((item) => item.applicable),
  );
  const requiredSteps = $derived(gettingStartedChecklist.filter((item) => !item.optional));
  const completedSteps = $derived(requiredSteps.filter((item) => item.done).length);
  const showGettingStarted = $derived(
    dismissalLoadedFor === checklistStorageKey &&
      !dismissedSpaces[checklistStorageKey] &&
      !app.collectionsLoading &&
      metricsLoadedKey === metricsRequestedKey &&
      requiredSteps.length > 0 &&
      completedSteps < requiredSteps.length,
  );

  $effect(() => {
    const spaceSlug = app.currentSpace?.slug ?? "";
    if (!spaceSlug) {
      metricsRequestedKey = "";
      return;
    }
    const nextKey = [
      spaceSlug,
      app.collections.map((collection) => collection.id).join(","),
      canReadAdmin ? "1" : "0",
      canManageMembers ? "1" : "0",
      canManageDomains ? "1" : "0",
      capabilities?.publish_entries ? "1" : "0",
    ].join(":");
    if (metricsRequestedKey === nextKey) return;
    metricsRequestedKey = nextKey;
    untrack(() => {
      void loadDashboardMetrics(nextKey);
    });
  });

  async function loadDashboardMetrics(requestKey: string) {
    const space = app.currentSpace;
    if (!space) return;
    const collections = [...app.collections];
    metricsLoading = true;
    const [assets, members, content, domains] = await Promise.allSettled([
      canReadAdmin ? assetsApi.list(space.slug) : Promise.resolve(null),
      canManageMembers ? permissionsApi.listMembers(space.slug) : Promise.resolve(null),
      capabilities?.publish_entries
        ? Promise.all(
            collections.map((collection) =>
              contentApi.list(space.slug, collection.name, {
                page: 1,
                limit: 1,
                status: "published",
              }),
            ),
          )
        : Promise.resolve([]),
      canManageDomains ? spacesApi.listDomains(space.slug) : Promise.resolve(null),
    ]);
    // Ignore results from a space or collection list that is no longer active.
    if (metricsRequestedKey !== requestKey || app.currentSpace?.id !== space.id) return;
    mediaCount = assets.status === "fulfilled" ? (assets.value?.assets?.length ?? null) : null;
    memberCount = members.status === "fulfilled" ? (members.value?.members?.length ?? null) : null;
    initialContentReady =
      content.status === "fulfilled" && content.value.some((res) => (res.total ?? 0) > 0);
    domainReady =
      domains.status === "fulfilled" &&
      Boolean(domains.value?.domains?.some((domain) => domain.verified_at));
    metricsLoading = false;
    metricsLoadedKey = requestKey;
  }
</script>

<div class="space-y-8">
  <!-- Page header -->
  <div class="flex items-center justify-between">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight">Dashboard</h1>
      <p class="text-sm text-muted-foreground">
        {#if app.currentSpace}
          {app.currentSpace.name}
        {:else}
          Select a space to get started
        {/if}
      </p>
    </div>
    {#if app.currentSpace}
      <Button onclick={() => navigate(`/settings`)}>Space settings</Button>
    {/if}
  </div>

  {#if !app.currentSpace}
    <!-- No space selected -->
    <Card.Root>
      <Card.Content class="flex flex-col items-center justify-center py-12">
        <p class="mb-4 text-muted-foreground">
          No space selected. Create one to start managing content.
        </p>
        <Button onclick={() => navigate("/spaces/new")}>
          <Plus class="mr-2 size-4" />
          Create space
        </Button>
      </Card.Content>
    </Card.Root>
  {:else}
    <!-- Stats cards -->
    <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
      <button
        type="button"
        class="w-full text-left disabled:cursor-default"
        onclick={() => navigate("/settings/collections")}
        disabled={!canManageCollections}
      >
        <Card.Root class={canManageCollections ? "transition-colors hover:bg-muted/40" : ""}>
          <Card.Header class="flex flex-row items-center justify-between pb-2">
            <Card.Title class="text-sm font-medium">Collections</Card.Title>
            <FileText class="size-4 text-muted-foreground" />
          </Card.Header>
          <Card.Content>
            <div class="text-2xl font-bold">{collectionCount}</div>
            <p class="text-xs text-muted-foreground">Content types defined</p>
          </Card.Content>
        </Card.Root>
      </button>

      <button
        type="button"
        class="w-full text-left disabled:cursor-default"
        onclick={() => navigate("/media")}
        disabled={!canReadAdmin}
      >
        <Card.Root class={canReadAdmin ? "transition-colors hover:bg-muted/40" : ""}>
          <Card.Header class="flex flex-row items-center justify-between pb-2">
            <Card.Title class="text-sm font-medium">Media</Card.Title>
            <Image class="size-4 text-muted-foreground" />
          </Card.Header>
          <Card.Content>
            {#if metricsLoading && canReadAdmin && mediaCount === null}
              <Loader2 class="size-4 animate-spin text-muted-foreground" />
            {:else}
              <div class="text-2xl font-bold">{mediaCount ?? "—"}</div>
            {/if}
            <p class="text-xs text-muted-foreground">
              {canReadAdmin ? "Files uploaded" : "No media access"}
            </p>
          </Card.Content>
        </Card.Root>
      </button>

      <button
        type="button"
        class="w-full text-left disabled:cursor-default"
        onclick={() => navigate("/members")}
        disabled={!canManageMembers}
      >
        <Card.Root class={canManageMembers ? "transition-colors hover:bg-muted/40" : ""}>
          <Card.Header class="flex flex-row items-center justify-between pb-2">
            <Card.Title class="text-sm font-medium">Members</Card.Title>
            <Users class="size-4 text-muted-foreground" />
          </Card.Header>
          <Card.Content>
            {#if metricsLoading && canManageMembers && memberCount === null}
              <Loader2 class="size-4 animate-spin text-muted-foreground" />
            {:else}
              <div class="text-2xl font-bold">{memberCount ?? "—"}</div>
            {/if}
            <p class="text-xs text-muted-foreground">
              {canManageMembers ? "Team members" : "No member access"}
            </p>
          </Card.Content>
        </Card.Root>
      </button>
    </div>

    <!-- Collections quick access -->
    <div class="space-y-4">
      <div class="flex items-center justify-between">
        <h2 class="text-lg font-semibold">Collections</h2>
        <Button
          variant="ghost"
          size="sm"
          data-tour="collections"
          onclick={() => navigate("/settings/collections")}
        >
          Manage
          <ArrowRight class="ml-1 size-4" />
        </Button>
      </div>

      {#if app.collectionsLoading}
        <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {#each [1, 2, 3] as _}
            <Card.Root>
              <Card.Content class="py-6">
                <div class="h-5 w-24 animate-pulse rounded bg-muted"></div>
                <div class="mt-2 h-4 w-16 animate-pulse rounded bg-muted"></div>
              </Card.Content>
            </Card.Root>
          {/each}
        </div>
      {:else if app.collections.length === 0}
        <Card.Root>
          <Card.Content class="flex flex-col items-center justify-center py-8">
            <FileText class="mb-3 size-8 text-muted-foreground" />
            <p class="mb-1 font-medium">No collections yet</p>
            <p class="mb-4 text-sm text-muted-foreground">
              Create your first collection to start adding content.
            </p>
            <Button variant="outline" onclick={() => navigate("/settings/collections/new")}>
              <Plus class="mr-2 size-4" />
              New collection
            </Button>
          </Card.Content>
        </Card.Root>
      {:else}
        <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {#each app.collections as collection}
            <button class="text-left" onclick={() => navigate(`/content/${collection.name}`)}>
              <Card.Root class="transition-colors hover:bg-muted/50">
                <Card.Content class="py-6">
                  <div class="flex items-center gap-3">
                    <div class="flex size-8 items-center justify-center rounded-md bg-primary/10">
                      <FileText class="size-4 text-primary" />
                    </div>
                    <div>
                      <p class="font-medium">
                        {collection.label || collection.name}
                      </p>
                      <p class="text-xs text-muted-foreground">
                        {collection.name}
                      </p>
                    </div>
                  </div>
                </Card.Content>
              </Card.Root>
            </button>
          {/each}
        </div>
      {/if}
    </div>

    {#if showGettingStarted}
      <div class="space-y-4">
        <div class="flex items-center justify-between">
          <h2 class="text-lg font-semibold">Getting started</h2>
          <div class="flex items-center gap-3">
            <Badge variant="outline" class="text-[10px]">
              {completedSteps}/{requiredSteps.length} done
            </Badge>
            <Button variant="ghost" size="sm" onclick={dismissGettingStarted}>Dismiss</Button>
          </div>
        </div>

        <Card.Root>
          <Card.Content class="space-y-3 p-4">
            {#each gettingStartedChecklist as item (item.id)}
              <div class="flex items-start gap-3 rounded-lg border p-4">
                <div
                  class={`mt-0.5 flex size-8 shrink-0 items-center justify-center rounded-full ${item.done ? "bg-green-500/10 text-green-600" : "bg-muted text-muted-foreground"}`}
                >
                  {#if item.done}
                    <CheckCircle2 class="size-4" />
                  {:else if item.id === "branding"}
                    <Settings class="size-4" />
                  {:else if item.id === "domain"}
                    <Globe class="size-4" />
                  {:else if item.id === "content"}
                    <Upload class="size-4" />
                  {:else}
                    <FileText class="size-4" />
                  {/if}
                </div>
                <div class="min-w-0 flex-1">
                  <div class="flex items-center gap-2">
                    <p class="font-medium">{item.title}</p>
                    {#if item.optional}<Badge variant="secondary" class="text-[10px]">
                        Optional
                      </Badge>{/if}
                    {#if item.done}
                      <Badge variant="outline" class="text-[10px]">Done</Badge>
                    {/if}
                  </div>
                  <p class="mt-1 text-sm text-muted-foreground">{item.description}</p>
                </div>
                <Button
                  variant={item.done ? "outline" : "default"}
                  size="sm"
                  onclick={() => navigate(item.href)}
                >
                  {item.action}
                </Button>
              </div>
            {/each}
          </Card.Content>
        </Card.Root>
      </div>
    {/if}
  {/if}
</div>
