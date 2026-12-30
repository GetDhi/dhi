<script lang="ts">
 import { toast } from "$lib/stores/toast.svelte";
 import { stripAdminPath } from "$lib/router";
  import { app } from "$lib/stores/app.svelte";
  import { auth } from "$lib/stores/auth.svelte";
  import OrganizationSwitcher from "./OrganizationSwitcher.svelte";
  import { theme } from "$lib/stores/theme.svelte";
  import { navigate, getPath } from "$lib/router";
  import * as Sidebar from "$lib/components/ui/sidebar";
  import { Button } from "$lib/components/ui/button";
  import * as DropdownMenu from "$lib/components/ui/dropdown-menu";
  import * as Avatar from "$lib/components/ui/avatar";
  import { Separator } from "$lib/components/ui/separator";
  import { Search, ChevronRight, Moon, Sun, LogOut, User, ExternalLink } from "@lucide/svelte";
  let {
    onOpenSearch,
  }: {
    onOpenSearch: () => void;
  } = $props();
  let currentPath = $state(getPath());
  let currentSearch = $state(window.location.search);
  $effect(() => {
    function onNav() {
      currentPath = getPath();
      currentSearch = window.location.search;
    }
    window.addEventListener("popstate", onNav);
    return () => window.removeEventListener("popstate", onNav);
  });
  interface Crumb {
    label: string;
    path?: string;
  }
  function contentCollectionReturnPath(collectionName: string): string | null {
    const raw = new URLSearchParams(currentSearch).get("return_to");
    const fromQuery = validContentCollectionReturnPath(collectionName, raw);
    if (fromQuery) return fromQuery;
    try {
      return validContentCollectionReturnPath(
        collectionName,
        sessionStorage.getItem(`dhi:entry-list-return:${collectionName}`),
      );
    } catch {
      return null;
    }
  }
  function validContentCollectionReturnPath(
    collectionName: string,
    raw: string | null,
  ): string | null {
    if (!raw) return null;
    try {
      const parsed = new URL(raw, window.location.origin);
      const pathname = stripAdminPath(parsed.pathname);
      if (pathname !== `/content/${collectionName}`) return null;
      return `${pathname}${parsed.search}${parsed.hash}`;
    } catch {
      return null;
    }
  }
  let breadcrumbs = $derived.by((): Crumb[] => {
    const crumbs: Crumb[] = [];
    if (currentPath === "/") {
      crumbs.push({ label: "Dashboard" });
      return crumbs;
    }
    const segments = currentPath.split("/").filter(Boolean);
    if (segments[0] === "content" && segments[1]) {
      const col = app.collections.find((c) => c.name === segments[1]);
      crumbs.push({ label: "Collections", path: "/settings/collections" });
      crumbs.push({
        label: col?.label || segments[1],
        path: contentCollectionReturnPath(segments[1]) ?? `/content/${segments[1]}`,
      });
      if (segments[2]) {
        crumbs.push({
          label: segments[2] === "new" ? "New entry" : "Edit entry",
        });
      }
      return crumbs;
    }
    if (segments[0] === "media") {
      crumbs.push({ label: "Media" });
      return crumbs;
    }
    if (segments[0] === "members") {
      crumbs.push({ label: "Members", path: "/members" });
      if (segments[1] === "roles") crumbs.push({ label: "Roles" });
      else if (segments[1] === "api-keys") crumbs.push({ label: "API Keys" });
      return crumbs;
    }
    if (segments[0] === "automation") {
      crumbs.push({ label: "Automation", path: "/automation" });
      if (segments[1] === "webhooks") crumbs.push({ label: "Webhooks" });
      else if (segments[1] === "flows") crumbs.push({ label: "Flows" });
      else if (segments[1] === "audit-log") crumbs.push({ label: "Audit Log" });
      return crumbs;
    }
    if (segments[0] === "settings") {
      crumbs.push({ label: "Settings", path: "/settings" });
      if (segments[1] === "collections") {
        crumbs.push({ label: "Collections", path: "/settings/collections" });
        if (segments[2]) {
          const col = app.collections.find((c) => c.name === segments[2]);
          crumbs.push({ label: col?.label || segments[2] });
        }
      } else if (segments[1] === "localization") {
        crumbs.push({ label: "Languages" });
      } else if (segments[1] === "security") {
        crumbs.push({ label: "Security" });
      } else if (segments[1] === "organization") {
        crumbs.push({ label: "Organization" });
      }
      return crumbs;
    }
    if (segments[0] === "spaces" && segments[1] === "new") {
      crumbs.push({ label: "Create Space" });
      return crumbs;
    }
    if (segments[0] === "profile") {
      crumbs.push({ label: "Profile" });
      return crumbs;
    }
    // Generic: capitalize first segment
    const labelMap: Record<string, string> = {
      comments: "Comments",
      subscribers: "Subscribers",
      newsletter: "Newsletter",
      analytics: "Analytics",
      forms: "Forms",
      extensions: "Extensions",
      "dev-tools": "Developer Tools",
      "static-export": "Static Export",
      search: "Search",
    };
    crumbs.push({ label: labelMap[segments[0]] ?? segments[0] });
    return crumbs;
  });
  async function handleLogout(all = false) {
    try {await auth.logout(all); app.reset(); navigate("/login");}
    catch (err) {toast.error(err instanceof Error ? err.message : "Could not sign out. Try again.");}
  }
</script>

<header class="admin-topbar @container/topbar flex shrink-0 items-center gap-2 px-4">
  <Sidebar.SidebarTrigger />
  <Separator orientation="vertical" class="mr-2 h-5" />

  <!-- Breadcrumb -->
  <nav class="flex min-w-0 flex-1 items-center gap-1 text-sm">
    {#each breadcrumbs as crumb, i}
      {#if i > 0}
        <ChevronRight class="size-3.5 shrink-0 text-muted-foreground/50" />
      {/if}
      {#if crumb.path && i < breadcrumbs.length - 1}
        <button
          class="truncate text-muted-foreground transition-colors hover:text-foreground"
          onclick={() => navigate(crumb.path!)}
        >
          {crumb.label}
        </button>
      {:else}
        <span class="truncate font-medium">{crumb.label}</span>
      {/if}
    {/each}
  </nav>

  <!-- Search trigger -->
  <Button
    variant="outline"
    size="sm"
    class="hidden h-8 w-56 justify-start gap-2 text-muted-foreground @min-[40rem]/topbar:flex"
    onclick={onOpenSearch}
  >
    <Search class="size-3.5" />
    <span class="text-xs">Search...</span>
    <kbd
      class="pointer-events-none ml-auto hidden rounded border bg-muted px-1.5 py-0.5 font-mono text-[10px] text-muted-foreground sm:inline"
    >
      Ctrl+K
    </kbd>
  </Button>
  <Button variant="ghost" size="sm" class="size-8 p-0 @min-[40rem]/topbar:hidden" onclick={onOpenSearch}>
    <Search class="size-4" />
  </Button>

  {#if app.currentSpace?.public_url}
    <Button
      href={app.currentSpace.public_url}
      target="_blank"
      rel="noopener noreferrer"
      variant="ghost"
      size="sm"
      class="h-8 gap-1.5 px-2"
      aria-label="View website (opens in a new tab)"
      title="View website (opens in a new tab)"
    >
      <ExternalLink class="size-4" />
      <span class="hidden @min-[30rem]/topbar:inline">View website</span>
    </Button>
  {/if}

  <!-- User menu -->
  <DropdownMenu.Root>
    <DropdownMenu.Trigger>
      {#snippet child({ props })}
      <Button {...props} variant="ghost" size="sm" class="h-8 gap-2 px-2" aria-label={`Account: ${auth.user?.organization.name} · ${auth.user?.email}`}>
        <Avatar.Root class="size-6">
          <Avatar.Fallback class="text-xs">
            {(auth.user?.name ?? "U").charAt(0).toUpperCase()}
          </Avatar.Fallback>
        </Avatar.Root>
        <span class="hidden text-sm @min-[40rem]/topbar:inline">{auth.user?.name ?? "User"}</span>
      </Button>
      {/snippet}
    </DropdownMenu.Trigger>
    <DropdownMenu.Content align="end" class="w-64 max-w-[calc(100vw-1rem)]">
      <DropdownMenu.Label>
        <div class="flex flex-col">
          <span class="break-words">{auth.user?.organization.name}</span>
          <span class="truncate text-xs font-normal text-muted-foreground">
            {auth.user?.email}
          </span>
        </div>
      </DropdownMenu.Label>
      <DropdownMenu.Separator />
      <DropdownMenu.Item onclick={() => navigate("/profile")}>
        <User class="size-4" />
        <span>Profile</span>
      </DropdownMenu.Item>
      <OrganizationSwitcher />
      <DropdownMenu.Item onclick={() => theme.toggle()}>
        {#if theme.isDark}
          <Sun class="size-4" />
          <span>Light mode</span>
        {:else}
          <Moon class="size-4" />
          <span>Dark mode</span>
        {/if}
      </DropdownMenu.Item>
      <DropdownMenu.Separator />
      <DropdownMenu.Item onclick={() => void handleLogout()}>
        <LogOut class="size-4" />
        <span>Sign out of this account</span>
      </DropdownMenu.Item>
 {#if auth.accounts.length > 1}<DropdownMenu.Item onclick={() => void handleLogout(true)}>Sign out of all accounts</DropdownMenu.Item>{/if}
    </DropdownMenu.Content>
  </DropdownMenu.Root>
</header>
