<script lang="ts">
  import { canAccessPath, canAccessCollectionPath } from "$lib/access";
  import { commandSearchApi, type CommandSearchResponse } from "$lib/api/command-search";
  import { app } from "$lib/stores/app.svelte";
  import { navigate } from "$lib/router";
  import * as Dialog from "$lib/components/ui/dialog";
  import {
    LayoutDashboard,
    FileText,
    Image,
    Settings,
    Users,
    Zap,
    Webhook,
    Plus,
    Search,
    MessageSquare,
    Mail,
    Newspaper,
    Globe,
    Shield,
    Key,
    ArrowRight,
    BarChart3,
    Puzzle,
    Code,
    Download,
    Inbox,
    UsersRound,
    Building2,
    Workflow,
    ClipboardList,
    Link2,
    FolderKanban,
    Loader2,
    Rocket,
  } from "@lucide/svelte";
  let {
    open = $bindable(false),
  }: {
    open: boolean;
  } = $props();
  let query = $state("");
  let selectedIndex = $state(0);
  let capabilities = $derived(app.currentSpace?.capabilities);
  let activeSpaceSlug = $derived(app.currentSpace?.slug ?? "");
  interface CommandItem {
    id: string;
    label: string;
    description?: string;
    icon: typeof LayoutDashboard;
    path: string;
    action: () => void;
    category: string;
    keywords?: string;
  }
  let remoteResults = $state<CommandSearchResponse>({
    entries: [],
    collections: [],
    assets: [],
    members: [],
    roles: [],
    api_keys: [],
    webhooks: [],
    flows: [],
  });
  let remoteLoading = $state(false);
  let searchToken = 0;
  let lastOpenSpaceSlug = $state("");
  let staticCommands: CommandItem[] = $derived(
    [
      {
        id: "dashboard",
        label: "Dashboard",
        description: "Space overview",
        icon: LayoutDashboard,
        path: "/",
        action: () => go("/"),
        category: "Navigation",
      },
      {
        id: "media",
        label: "Media Library",
        description: "Manage files and images",
        icon: Image,
        path: "/media",
        action: () => go("/media"),
        category: "Navigation",
      },
      {
        id: "members",
        label: "Members",
        description: "Manage team members",
        icon: Users,
        path: "/members",
        action: () => go("/members"),
        category: "Navigation",
      },
      {
        id: "roles",
        label: "Roles",
        description: "Manage roles and permissions",
        icon: Shield,
        path: "/members/roles",
        action: () => go("/members/roles"),
        category: "Navigation",
      },
      {
        id: "api-keys",
        label: "API Keys",
        description: "Manage API access tokens",
        icon: Key,
        path: "/members/api-keys",
        action: () => go("/members/api-keys"),
        category: "Navigation",
      },
      {
        id: "comments",
        label: "Comments",
        description: "Moderate comments",
        icon: MessageSquare,
        path: "/comments",
        action: () => go("/comments"),
        category: "Navigation",
      },
      {
        id: "subscribers",
        label: "Subscribers",
        description: "Manage subscribers",
        icon: Mail,
        path: "/subscribers",
        action: () => go("/subscribers"),
        category: "Navigation",
      },
      {
        id: "newsletter",
        label: "Newsletter",
        description: "Compose and send newsletters",
        icon: Newspaper,
        path: "/newsletter",
        action: () => go("/newsletter"),
        category: "Navigation",
      },
      {
        id: "automation",
        label: "Automation",
        description: "Webhooks, flows, and audit logs",
        icon: Zap,
        path: "/automation",
        action: () => go("/automation"),
        category: "Navigation",
      },
      {
        id: "webhooks",
        label: "Webhooks",
        description: "Manage outbound event deliveries",
        icon: Webhook,
        path: "/automation/webhooks",
        action: () => go("/automation/webhooks"),
        category: "Navigation",
        keywords: "automation hooks events",
      },
      {
        id: "flows",
        label: "Flows",
        description: "Open workflow automation builder",
        icon: Workflow,
        path: "/automation/flows",
        action: () => go("/automation/flows"),
        category: "Navigation",
        keywords: "automation workflows triggers actions",
      },
      {
        id: "audit-log",
        label: "Audit Log",
        description: "Review activity across the space",
        icon: ClipboardList,
        path: "/automation/audit-log",
        action: () => go("/automation/audit-log"),
        category: "Navigation",
        keywords: "automation logs activity history",
      },
      {
        id: "collections",
        label: "Manage Collections",
        description: "Configure content types and schemas",
        icon: Settings,
        path: "/settings/collections",
        action: () => go("/settings/collections"),
        category: "Navigation",
        keywords: "collections collection content types schema manage",
      },
      {
        id: "settings",
        label: "Settings",
        description: "Space configuration",
        icon: Settings,
        path: "/settings",
        action: () => go("/settings"),
        category: "Navigation",
      },
      {
        id: "localization",
        label: "Languages",
        description: "Localization settings",
        icon: Globe,
        path: "/settings/localization",
        action: () => go("/settings/localization"),
        category: "Navigation",
      },
      {
        id: "security",
        label: "Security",
        description: "OAuth, 2FA, sessions, policies",
        icon: Shield,
        path: "/settings/security",
        action: () => go("/settings/security"),
        category: "Navigation",
      },
      {
        id: "organization",
        label: "Organization",
        description: "Manage current organization",
        icon: Building2,
        path: "/settings/organization",
        action: () => go("/settings/organization"),
        category: "Navigation",
      },
      {
        id: "analytics",
        label: "Analytics",
        description: "Traffic and content visibility",
        icon: BarChart3,
        path: "/analytics",
        action: () => go("/analytics"),
        category: "Navigation",
      },
      {
        id: "forms",
        label: "Forms",
        description: "Public submissions and form endpoints",
        icon: Inbox,
        path: "/forms",
        action: () => go("/forms"),
        category: "Navigation",
      },
      {
        id: "launch-readiness",
        label: "Launch Readiness",
        description: "Final launch audit across publishing, export, and capability risk",
        icon: Rocket,
        path: "/launch-readiness",
        action: () => go("/launch-readiness"),
        category: "Navigation",
      },
      {
        id: "extensions",
        label: "Extensions",
        description: "Browse and manage extensions",
        icon: Puzzle,
        path: "/extensions",
        action: () => go("/extensions"),
        category: "Navigation",
      },
      {
        id: "dev-tools",
        label: "Developer Tools",
        description: "API explorer, GraphQL, debug",
        icon: Code,
        path: "/dev-tools",
        action: () => go("/dev-tools"),
        category: "Navigation",
      },
      {
        id: "static-export",
        label: "Static Export",
        description: "Generate and deploy static sites",
        icon: Download,
        path: "/export",
        action: () => go("/export"),
        category: "Navigation",
      },
      {
        id: "search",
        label: "Search Content",
        description: "Open the full search page",
        icon: Search,
        path: "/search",
        action: () => go("/search"),
        category: "Navigation",
      },
      {
        id: "new-space",
        label: "Create New Space",
        description: "Start a new project",
        icon: Plus,
        path: "/spaces/new",
        action: () => go("/spaces/new"),
        category: "Actions",
      },
      {
        id: "new-collection",
        label: "New Collection",
        description: "Open collections and create a new content type",
        icon: Plus,
        path: "/settings/collections",
        action: () => go("/settings/collections"),
        category: "Actions",
        keywords: "create collection new content type schema",
      },
    ].filter((command) => canAccessPath(capabilities, command.path)),
  );

  let collectionSettingsCommands = $derived<CommandItem[]>(
    app.collections
      .filter((collection) =>
        canAccessPath(capabilities, `/settings/collections/${collection.name}`),
      )
      .map((collection) => ({
        id: `collection-settings-${collection.name}`,
        label: `Manage ${collection.label || collection.name}`,
        description: `Collection settings · ${collection.name}`,
        icon: Settings,
        path: `/settings/collections/${collection.name}`,
        action: () => go(`/settings/collections/${collection.name}`),
        category: "Collections",
        keywords: `${collection.name} ${collection.label || collection.name} schema settings manage`,
      })),
  );
  let collectionCommands = $derived<CommandItem[]>(
    app.collections
      .filter((collection) =>
        canAccessCollectionPath(
          capabilities,
          app.collections,
          collection.name,
          false,
          app.currentSpace?.current_role_scopes,
        ),
      )
      .map((collection) => ({
        id: `collection-${collection.name}`,
        label: collection.label || collection.name,
        description: `Open ${collection.label || collection.name}`,
        icon: FolderKanban,
        path: `/content/${collection.name}`,
        action: () => go(`/content/${collection.name}`),
        category: "Collections",
        keywords: collection.name,
      })),
  );
  let newEntryCommands = $derived<CommandItem[]>(
    app.collections
      .filter((collection) =>
        canAccessCollectionPath(
          capabilities,
          app.collections,
          collection.name,
          true,
          app.currentSpace?.current_role_scopes,
        ),
      )
      .map((collection) => ({
        id: `new-entry-${collection.name}`,
        label: `New ${collection.label || collection.name} entry`,
        description: `Create in ${collection.label || collection.name}`,
        icon: Plus,
        path: `/content/${collection.name}/new`,
        action: () => go(`/content/${collection.name}/new`),
        category: "Create Entry",
        keywords: collection.name,
      })),
  );
  let localCommands = $derived([
    ...staticCommands,
    ...collectionSettingsCommands,
    ...collectionCommands,
    ...newEntryCommands,
  ]);
  let filteredLocalCommands = $derived.by(() => {
    const trimmed = query.trim().toLowerCase();
    if (!trimmed) return localCommands;
    return localCommands.filter((command) =>
      `${command.label} ${command.description ?? ""} ${command.category} ${command.keywords ?? ""}`
        .toLowerCase()
        .includes(trimmed),
    );
  });
  let remoteCommands = $derived.by(() => {
    const trimmed = query.trim().toLowerCase();
    if (trimmed.length < 2) return [] as CommandItem[];
    const commands: CommandItem[] = [];
    for (const result of remoteResults.entries) {
      commands.push({
        id: `entry-${result.collection}-${result.id}`,
        label: result.title,
        description: `${result.collection_label} · ${result.status}${result.locale ? ` · ${result.locale}` : ""}`,
        icon: FileText,
        path: `/content/${result.collection}/${result.id}`,
        action: () => go(`/content/${result.collection}/${result.id}`),
        category: "Entries",
        keywords: `${result.collection} ${result.slug ?? ""}`,
      });
    }
    for (const collection of remoteResults.collections) {
      commands.push({
        id: `search-collection-${collection.name}`,
        label: collection.label || collection.name,
        description: `Collection · ${collection.name}`,
        icon: FolderKanban,
        path: `/content/${collection.name}`,
        action: () => go(`/content/${collection.name}`),
        category: "Collections",
        keywords: collection.name,
      });
    }
    for (const asset of remoteResults.assets) {
      commands.push({
        id: `asset-${asset.id}`,
        label: asset.name,
        description: asset.description,
        icon: Image,
        path: "/media",
        action: () => go("/media"),
        category: "Media",
      });
    }
    for (const member of remoteResults.members) {
      commands.push({
        id: `member-${member.user_id}`,
        label: member.name || member.email,
        description: `${member.email} · ${member.role}`,
        icon: Users,
        path: "/members",
        action: () => go("/members"),
        category: "Members",
        keywords: member.email,
      });
    }
    for (const role of remoteResults.roles) {
      commands.push({
        id: `role-${role.name}`,
        label: role.label || role.name,
        description: role.description || "Role and permission profile",
        icon: Shield,
        path: "/members/roles",
        action: () => go("/members/roles"),
        category: "Roles",
        keywords: role.name,
      });
    }
    for (const apiKey of remoteResults.api_keys) {
      commands.push({
        id: `api-key-${apiKey.id}`,
        label: apiKey.name,
        description: `API key · ${apiKey.role}`,
        icon: Key,
        path: "/members/api-keys",
        action: () => go("/members/api-keys"),
        category: "API Keys",
        keywords: apiKey.role,
      });
    }
    for (const webhook of remoteResults.webhooks) {
      commands.push({
        id: `webhook-${webhook.id}`,
        label: webhook.name,
        description: webhook.description,
        icon: Link2,
        path: "/automation/webhooks",
        action: () => go("/automation/webhooks"),
        category: "Webhooks",
      });
    }
    for (const flow of remoteResults.flows) {
      commands.push({
        id: `flow-${flow.id}`,
        label: flow.name,
        description: flow.description,
        icon: Workflow,
        path: "/automation/flows",
        action: () => go("/automation/flows"),
        category: "Flows",
      });
    }
    return commands;
  });
  let flatFiltered = $derived([...remoteCommands, ...filteredLocalCommands]);
  let groupedCommands = $derived.by(() => {
    const groups: Record<string, CommandItem[]> = {};
    for (const command of flatFiltered) {
      if (!groups[command.category]) groups[command.category] = [];
      groups[command.category].push(command);
    }
    return groups;
  });
  $effect(() => {
    if (open) {
      searchToken += 1;
      query = "";
      selectedIndex = 0;
      remoteResults = emptyRemoteResults();
      remoteLoading = false;
      lastOpenSpaceSlug = activeSpaceSlug;
    }
  });
  $effect(() => {
    void query;
    selectedIndex = 0;
  });
  $effect(() => {
    if (!open) return;
    if (activeSpaceSlug !== lastOpenSpaceSlug) {
      searchToken += 1;
      remoteResults = emptyRemoteResults();
      remoteLoading = false;
      lastOpenSpaceSlug = activeSpaceSlug;
    }
  });
  $effect(() => {
    if (!open || !activeSpaceSlug) return;
    const trimmed = query.trim();
    if (trimmed.length < 2) {
      searchToken += 1;
      remoteResults = emptyRemoteResults();
      remoteLoading = false;
      return;
    }
    const token = ++searchToken;
    const spaceSlug = activeSpaceSlug;
    const timer = window.setTimeout(async () => {
      remoteLoading = true;
      try {
        const response = await commandSearchApi.search(spaceSlug, trimmed);
        if (token !== searchToken) return;
        remoteResults = response;
      } catch {
        if (token !== searchToken) return;
        remoteResults = emptyRemoteResults();
      } finally {
        if (token === searchToken) {
          remoteLoading = false;
        }
      }
    }, 160);
    return () => {
      window.clearTimeout(timer);
    };
  });
  function go(path: string) {
    open = false;
    navigate(path);
  }
  function handleKeydown(event: KeyboardEvent) {
    if (event.key === "ArrowDown") {
      event.preventDefault();
      selectedIndex = Math.min(selectedIndex + 1, flatFiltered.length - 1);
    } else if (event.key === "ArrowUp") {
      event.preventDefault();
      selectedIndex = Math.max(selectedIndex - 1, 0);
    } else if (event.key === "Enter") {
      event.preventDefault();
      flatFiltered[selectedIndex]?.action();
    }
  }
  $effect(() => {
    function onKeydown(event: KeyboardEvent) {
      if ((event.ctrlKey || event.metaKey) && event.key === "k") {
        event.preventDefault();
        open = !open;
      }
    }
    window.addEventListener("keydown", onKeydown);
    return () => window.removeEventListener("keydown", onKeydown);
  });
  function emptyRemoteResults(): CommandSearchResponse {
    return {
      entries: [],
      collections: [],
      assets: [],
      members: [],
      roles: [],
      api_keys: [],
      webhooks: [],
      flows: [],
    };
  }
</script>

<Dialog.Root bind:open>
  <Dialog.Content class="overflow-hidden p-0 sm:max-w-lg">
    <div class="flex items-center border-b px-3">
      <Search class="size-4 shrink-0 text-muted-foreground" />
      <input
        type="text"
        placeholder="Search this project..."
        class="flex h-12 w-full bg-transparent px-3 py-2 text-sm outline-none placeholder:text-muted-foreground"
        bind:value={query}
        onkeydown={handleKeydown}
      />
      <kbd
        class="rounded border bg-muted px-1.5 py-0.5 font-mono text-[10px] text-muted-foreground"
      >
        ESC
      </kbd>
    </div>

    <div class="max-h-80 overflow-y-auto p-1">
      {#if flatFiltered.length === 0}
        <div class="py-8 text-center text-sm text-muted-foreground">
          {#if remoteLoading}
            Searching…
          {:else}
            No results found for "{query}"
          {/if}
        </div>
      {:else}
        {#each Object.entries(groupedCommands) as [category, items]}
          <div class="px-2 py-1.5">
            <p class="text-[10px] font-semibold uppercase tracking-wider text-muted-foreground">
              {category}
            </p>
          </div>
          {#each items as item}
            {@const globalIndex = flatFiltered.indexOf(item)}
            <button
              class={`flex w-full items-center gap-3 rounded-md px-3 py-2 text-sm transition-colors ${globalIndex === selectedIndex ? "bg-accent text-accent-foreground" : "text-foreground hover:bg-accent/50"}`}
              onclick={() => item.action()}
              onmouseenter={() => (selectedIndex = globalIndex)}
            >
              <item.icon class="size-4 shrink-0 text-muted-foreground" />
              <div class="min-w-0 flex-1 text-left">
                <p class="truncate">{item.label}</p>
                {#if item.description}
                  <p class="truncate text-xs text-muted-foreground">
                    {item.description}
                  </p>
                {/if}
              </div>
              <ArrowRight class="size-3 shrink-0 text-muted-foreground/50" />
            </button>
          {/each}
        {/each}
      {/if}
    </div>

    <div
      class="flex items-center justify-between border-t px-3 py-2 text-[10px] text-muted-foreground"
    >
      <div class="flex items-center gap-2">
        <kbd class="rounded border bg-muted px-1 py-0.5 font-mono">↑↓</kbd>
        <span>navigate</span>
        <kbd class="rounded border bg-muted px-1 py-0.5 font-mono">↵</kbd>
        <span>select</span>
      </div>
      <div class="flex items-center gap-2">
        {#if remoteLoading}
          <Loader2 class="size-3 animate-spin" />
          <span>searching</span>
        {/if}
        <span>{flatFiltered.length} results</span>
      </div>
    </div>
  </Dialog.Content>
</Dialog.Root>
