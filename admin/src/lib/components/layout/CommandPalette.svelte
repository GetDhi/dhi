<script lang="ts">
  import { canAccessPath, canAccessCollectionPath } from "$lib/access";
  import { app } from "$lib/stores/app.svelte";
  import { navigate } from "$lib/router";
  import { Input } from "$lib/components/ui/input";
  import * as Dialog from "$lib/components/ui/dialog";
  import {
    LayoutDashboard,
    FileText,
    Image,
    Settings,
    Users,
    Zap,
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
  } from "@lucide/svelte";

  let {
    open = $bindable(false),
  }: {
    open: boolean;
  } = $props();

  let query = $state("");
  let selectedIndex = $state(0);
  let capabilities = $derived(app.currentSpace?.capabilities);

  interface CommandItem {
    id: string;
    label: string;
    description?: string;
    icon: typeof LayoutDashboard;
    path: string;
    action: () => void;
    category: string;
  }

  let staticCommands: CommandItem[] = $derived([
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
      description: "Content performance metrics",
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
      id: "collaboration",
      label: "Collaboration",
      description: "Real-time presence and activity",
      icon: UsersRound,
      path: "/collaboration",
      action: () => go("/collaboration"),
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
      description: "Search across all collections",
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
      label: "Create New Collection",
      description: "Define a new content type",
      icon: Plus,
      path: "/settings/collections",
      action: () => go("/settings/collections"),
      category: "Actions",
    },
  ].filter((command) => canAccessPath(capabilities, command.path)));

  let collectionCommands = $derived<CommandItem[]>(
    app.collections
      .filter((col) =>
        canAccessCollectionPath(capabilities, app.collections, col.name, false),
      )
      .map((col) => ({
      id: `col-${col.name}`,
      label: col.label || col.name,
      description: `View ${col.label || col.name} entries`,
      icon: FileText,
      path: `/content/${col.name}`,
      action: () => go(`/content/${col.name}`),
      category: "Collections",
      })),
  );

  let newEntryCommands = $derived<CommandItem[]>(
    app.collections
      .filter((col) =>
        canAccessCollectionPath(capabilities, app.collections, col.name, true),
      )
      .map((col) => ({
      id: `new-${col.name}`,
      label: `New ${col.label || col.name} entry`,
      description: `Create entry in ${col.label || col.name}`,
      icon: Plus,
      path: `/content/${col.name}/new`,
      action: () => go(`/content/${col.name}/new`),
      category: "Create Entry",
      })),
  );

  let allCommands = $derived([
    ...staticCommands,
    ...collectionCommands,
    ...newEntryCommands,
  ]);

  let filteredCommands = $derived.by(() => {
    if (!query.trim()) return allCommands;
    const q = query.toLowerCase();
    return allCommands.filter(
      (c) =>
        c.label.toLowerCase().includes(q) ||
        c.description?.toLowerCase().includes(q) ||
        c.category.toLowerCase().includes(q),
    );
  });

  let groupedCommands = $derived.by(() => {
    const groups: Record<string, CommandItem[]> = {};
    for (const cmd of filteredCommands) {
      if (!groups[cmd.category]) groups[cmd.category] = [];
      groups[cmd.category].push(cmd);
    }
    return groups;
  });

  let flatFiltered = $derived(filteredCommands);

  $effect(() => {
    if (open) {
      query = "";
      selectedIndex = 0;
    }
  });

  // Reset selected index when query changes
  $effect(() => {
    void query;
    selectedIndex = 0;
  });

  function go(path: string) {
    open = false;
    navigate(path);
  }

  function handleKeydown(e: KeyboardEvent) {
    if (e.key === "ArrowDown") {
      e.preventDefault();
      selectedIndex = Math.min(selectedIndex + 1, flatFiltered.length - 1);
    } else if (e.key === "ArrowUp") {
      e.preventDefault();
      selectedIndex = Math.max(selectedIndex - 1, 0);
    } else if (e.key === "Enter") {
      e.preventDefault();
      if (flatFiltered[selectedIndex]) {
        flatFiltered[selectedIndex].action();
      }
    }
  }

  // Global keyboard shortcut
  $effect(() => {
    function onKeydown(e: KeyboardEvent) {
      if ((e.ctrlKey || e.metaKey) && e.key === "k") {
        e.preventDefault();
        open = !open;
      }
    }
    window.addEventListener("keydown", onKeydown);
    return () => window.removeEventListener("keydown", onKeydown);
  });
</script>

<Dialog.Root bind:open>
  <Dialog.Content class="overflow-hidden p-0 sm:max-w-lg">
    <div class="flex items-center border-b px-3">
      <Search class="size-4 shrink-0 text-muted-foreground" />
      <input
        type="text"
        placeholder="Type a command or search..."
        class="flex h-12 w-full bg-transparent px-3 py-2 text-sm outline-none placeholder:text-muted-foreground"
        bind:value={query}
        onkeydown={handleKeydown}
      />
      <kbd class="rounded border bg-muted px-1.5 py-0.5 font-mono text-[10px] text-muted-foreground">
        ESC
      </kbd>
    </div>

    <div class="max-h-80 overflow-y-auto p-1">
      {#if flatFiltered.length === 0}
        <div class="py-8 text-center text-sm text-muted-foreground">
          No results found for "{query}"
        </div>
      {:else}
        {#each Object.entries(groupedCommands) as [category, items]}
          <div class="px-2 py-1.5">
            <p class="text-[10px] font-semibold uppercase tracking-wider text-muted-foreground">
              {category}
            </p>
          </div>
          {#each items as item, i}
            {@const globalIndex = flatFiltered.indexOf(item)}
            <button
              class="flex w-full items-center gap-3 rounded-md px-3 py-2 text-sm transition-colors {globalIndex === selectedIndex ? 'bg-accent text-accent-foreground' : 'text-foreground hover:bg-accent/50'}"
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

    <div class="flex items-center justify-between border-t px-3 py-2 text-[10px] text-muted-foreground">
      <div class="flex items-center gap-2">
        <kbd class="rounded border bg-muted px-1 py-0.5 font-mono">↑↓</kbd>
        <span>navigate</span>
        <kbd class="rounded border bg-muted px-1 py-0.5 font-mono">↵</kbd>
        <span>select</span>
      </div>
      <span>{flatFiltered.length} results</span>
    </div>
  </Dialog.Content>
</Dialog.Root>
