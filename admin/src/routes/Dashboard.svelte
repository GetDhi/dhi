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

  const capabilities = $derived(app.currentSpace?.capabilities);
  const canReadAdmin = $derived(!!capabilities?.read_admin);
  const canManageCollections = $derived(!!capabilities?.manage_collections);
  const canManageMembers = $derived(!!capabilities?.manage_members);
  const canManageDomains = $derived(!!capabilities?.manage_domains);

  const launchChecklist = $derived.by(() => [
    {
      id: "collections",
      title: "Model your content",
      description: app.collections.length > 0 ? "Collections are already in place." : "Create your first collection so editors have somewhere to publish.",
      done: app.collections.length > 0,
      action: "Collections",
      href: app.collections.length > 0 ? "/settings/collections" : "/settings/collections/new",
    },
    {
      id: "branding",
      title: "Add site branding",
      description: app.currentSpace?.site?.site_name ? "Review your site name, logo, and SEO defaults." : "Set your site name, logo, and metadata before launch.",
      done: Boolean(app.currentSpace?.site?.site_name),
      action: "Settings",
      href: "/settings",
    },
    {
      id: "content",
      title: "Publish initial content",
      description: app.collections.length > 0 ? "Create entries in one of your collections to populate the site." : "Collections come first. Then you can create entries.",
      done: initialContentReady,
      action: app.collections.length > 0 ? "Open content" : "Create collection",
      href: app.collections.length > 0 ? `/content/${app.collections[0]?.name}` : "/settings/collections/new",
    },
    {
      id: "domain",
      title: "Connect a custom domain",
      description: "Configure DNS, verify ownership, and make the live URL production-ready.",
      done: domainReady,
      action: "Domains",
      href: "/settings",
    },
  ]);

  $effect(() => {
    const spaceSlug = app.currentSpace?.slug ?? "";
    if (!spaceSlug) {
      metricsRequestedKey = "";
      return;
    }
    const nextKey = [
      spaceSlug,
      app.collections.length,
      canReadAdmin ? "1" : "0",
      canManageMembers ? "1" : "0",
      canManageDomains ? "1" : "0",
    ].join(":");
    if (metricsRequestedKey === nextKey) return;
    metricsRequestedKey = nextKey;
    untrack(() => {
      void loadDashboardMetrics(nextKey);
    });
  });

  async function loadDashboardMetrics(requestKey: string) {
    if (!app.currentSpace) return;
    metricsLoading = true;
    try {
      const tasks: Promise<void>[] = [];

      if (canReadAdmin) {
        tasks.push(
          assetsApi
            .list(app.currentSpace.slug)
            .then((res) => {
              mediaCount = res.assets?.length ?? 0;
            })
            .catch(() => {
              mediaCount = null;
            }),
        );
      } else {
        mediaCount = null;
      }

      if (canManageMembers) {
        tasks.push(
          permissionsApi
            .listMembers(app.currentSpace.slug)
            .then((res) => {
              memberCount = res.members?.length ?? 0;
            })
            .catch(() => {
              memberCount = null;
            }),
        );
      } else {
        memberCount = null;
      }

      if (app.collections.length > 0) {
        tasks.push(
          contentApi
            .list(app.currentSpace.slug, app.collections[0].name, { page: 1, limit: 1 })
            .then((res) => {
              initialContentReady = (res.total ?? 0) > 0;
            })
            .catch(() => {
              initialContentReady = false;
            }),
        );
      } else {
        initialContentReady = false;
      }

      if (canManageDomains) {
        tasks.push(
          spacesApi
            .listDomains(app.currentSpace.slug)
            .then((res) => {
              domainReady = (res.domains ?? []).some((domain) => !!domain.verified_at);
            })
            .catch(() => {
              domainReady = false;
            }),
        );
      } else {
        domainReady = false;
      }

      await Promise.all(tasks);
    } finally {
      metricsLoading = false;
      const currentKey = [
        app.currentSpace?.slug ?? "",
        app.collections.length,
        canReadAdmin ? "1" : "0",
        canManageMembers ? "1" : "0",
        canManageDomains ? "1" : "0",
      ].join(":");
      if (metricsRequestedKey === requestKey && currentKey !== requestKey) {
        metricsRequestedKey = "";
      }
    }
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
      <Button onclick={() => navigate(`/settings`)}>
        Space settings
      </Button>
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
            <button
              class="text-left"
              onclick={() => navigate(`/content/${collection.name}`)}
            >
              <Card.Root class="transition-colors hover:bg-muted/50">
                <Card.Content class="py-6">
                  <div class="flex items-center gap-3">
                    <div
                      class="flex size-8 items-center justify-center rounded-md bg-primary/10"
                    >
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

    <!-- Launch checklist -->
    <div class="space-y-4">
      <div class="flex items-center justify-between">
        <h2 class="text-lg font-semibold">Launch Checklist</h2>
        <Badge variant="outline" class="text-[10px]">
          {launchChecklist.filter((item) => item.done).length}/{launchChecklist.length} done
        </Badge>
      </div>

      <Card.Root>
        <Card.Content class="space-y-3 p-4">
          {#each launchChecklist as item}
            <div class="flex items-start gap-3 rounded-lg border p-4">
              <div class={`mt-0.5 flex size-8 shrink-0 items-center justify-center rounded-full ${item.done ? "bg-green-500/10 text-green-600" : "bg-muted text-muted-foreground"}`}>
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
                  {#if item.done}
                    <Badge variant="outline" class="text-[10px]">Done</Badge>
                  {:else if item.id === "domain" && !canManageDomains}
                    <Badge variant="secondary" class="text-[10px]">No access</Badge>
                  {/if}
                </div>
                <p class="mt-1 text-sm text-muted-foreground">{item.description}</p>
              </div>
              <Button
                variant={item.done ? "outline" : "default"}
                size="sm"
                onclick={() => navigate(item.href)}
                disabled={item.id === "domain" && !canManageDomains}
              >
                {item.action}
              </Button>
            </div>
          {/each}
        </Card.Content>
      </Card.Root>
    </div>
  {/if}
</div>
