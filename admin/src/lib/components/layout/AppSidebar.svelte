<script lang="ts">
 import { toast } from "$lib/stores/toast.svelte";
  import OrganizationSwitcher from "./OrganizationSwitcher.svelte";
  import { app } from "$lib/stores/app.svelte";
  import { auth } from "$lib/stores/auth.svelte";
  import { theme } from "$lib/stores/theme.svelte";
  import { canAccessPath } from "$lib/access";
  import { navigate, getPath } from "$lib/router";
  import * as Sidebar from "$lib/components/ui/sidebar";
  import { Button } from "$lib/components/ui/button";
  import * as DropdownMenu from "$lib/components/ui/dropdown-menu";
  import * as Avatar from "$lib/components/ui/avatar";
  import { Separator } from "$lib/components/ui/separator";
  import {
    LayoutDashboard,
    FileText,
    Image,
    Settings,
    Users,
    Zap,
    ChevronsUpDown,
    LogOut,
    Moon,
    Sun,
    Plus,
    ChevronRight,
    MessageSquare,
    Mail,
    Newspaper,
    Languages,
    BarChart3,
    Shield,
    Puzzle,
    Code,
    Download,
    Inbox,
    UsersRound,
    Building2,
  } from "@lucide/svelte";
  let currentPath = $state(getPath());
  $effect(() => {
    function onNav() {
      currentPath = getPath();
    }
    window.addEventListener("popstate", onNav);
    return () => window.removeEventListener("popstate", onNav);
  });
  function isActive(path: string) {
    if (path === "/") return currentPath === "/";
    return currentPath.startsWith(path);
  }
  function go(path: string) {
    navigate(path);
  }
  const caps = $derived(app.currentSpace?.capabilities);
  function can(path: string) {
    return canAccessPath(caps, path);
  }
  async function handleLogout(all = false) {
    try {await auth.logout(all); app.reset(); navigate("/login");}
    catch (err) {toast.error(err instanceof Error ? err.message : "Could not sign out. Try again.");}
  }
  const fixedNavItems = [
    { path: "/", label: "Dashboard", icon: LayoutDashboard },
    { path: "/media", label: "Media", icon: Image },
    { path: "/analytics", label: "Analytics", icon: BarChart3 },
  ];
  const communicationsNavItems = [
    { path: "/comments", label: "Comments", icon: MessageSquare },
    { path: "/subscribers", label: "Subscribers", icon: Mail },
    { path: "/newsletter", label: "Newsletter", icon: Newspaper },
    { path: "/forms", label: "Forms", icon: Inbox },
  ];
  const systemNavItems = [
    { path: "/members", label: "Members", icon: Users },
    { path: "/automation", label: "Automation", icon: Zap },
    { path: "/settings/localization", label: "Languages", icon: Languages },
    { path: "/settings/security", label: "Security", icon: Shield },
    { path: "/settings/organization", label: "Organization", icon: Building2 },
    { path: "/settings", label: "Settings", icon: Settings },
  ];
  const developerNavItems = [
    { path: "/extensions", label: "Extensions", icon: Puzzle },
    { path: "/dev-tools", label: "Dev Tools", icon: Code },
    { path: "/static-export", label: "Static Export", icon: Download },
  ];
</script>

<Sidebar.Sidebar>
  <Sidebar.SidebarHeader>
    <Sidebar.SidebarMenu>
      <Sidebar.SidebarMenuItem>
        <DropdownMenu.Root>
          <DropdownMenu.Trigger>
            {#snippet child({ props })}
              <Sidebar.SidebarMenuButton {...props} class="h-10">
                <div
                  class="flex size-6 items-center justify-center rounded-md bg-primary text-primary-foreground text-xs font-bold"
                >
                  {(app.currentSpace?.name ?? "D").charAt(0).toUpperCase()}
                </div>
                <span class="font-semibold truncate">
                  {app.currentSpace?.name ?? "Dhi"}
                </span>
                {#if auth.user?.organization?.name}
                  <span class="hidden truncate text-xs text-muted-foreground md:inline">
                    {auth.user.organization.name}
                  </span>
                {/if}
                <ChevronsUpDown class="ml-auto size-4 opacity-50" />
              </Sidebar.SidebarMenuButton>
            {/snippet}
          </DropdownMenu.Trigger>
          <DropdownMenu.Content class="w-56" align="start">
            {#if auth.user?.organization?.name}
              <DropdownMenu.Label>{auth.user.organization.name}</DropdownMenu.Label>
              <DropdownMenu.Separator />
            {/if}
            <OrganizationSwitcher />
            <DropdownMenu.Separator />
            <DropdownMenu.Label>Spaces</DropdownMenu.Label>
            <DropdownMenu.Separator />
            {#each app.spaces as space}
              <DropdownMenu.Item onclick={() => app.switchSpace(space)}>
                <div
                  class="flex size-5 items-center justify-center rounded bg-muted text-xs font-bold"
                >
                  {space.name.charAt(0).toUpperCase()}
                </div>
                <span class="truncate">{space.name}</span>
                {#if space.slug === app.currentSpace?.slug}
                  <span class="ml-auto text-xs text-muted-foreground">current</span>
                {/if}
              </DropdownMenu.Item>
            {/each}
            <DropdownMenu.Separator />
            <DropdownMenu.Item onclick={() => go("/settings/organization")}>
              <Building2 class="size-4" />
              <span>Organization settings</span>
            </DropdownMenu.Item>
            <DropdownMenu.Separator />
            <DropdownMenu.Item onclick={() => go("/spaces/new")}>
              <Plus class="size-4" />
              <span>Create space</span>
            </DropdownMenu.Item>
          </DropdownMenu.Content>
        </DropdownMenu.Root>
      </Sidebar.SidebarMenuItem>
    </Sidebar.SidebarMenu>
  </Sidebar.SidebarHeader>

  <Sidebar.SidebarContent>
    <!-- Main navigation -->
    <Sidebar.SidebarGroup>
      <Sidebar.SidebarMenu>
        {#each fixedNavItems.filter((item) => can(item.path)) as item}
          <Sidebar.SidebarMenuItem>
            <Sidebar.SidebarMenuButton
              onclick={() => go(item.path)}
              isActive={isActive(item.path)}
              data-tour={item.path === "/media" ? "media" : undefined}
            >
              <item.icon class="size-4" />
              <span>{item.label}</span>
            </Sidebar.SidebarMenuButton>
          </Sidebar.SidebarMenuItem>
        {/each}
      </Sidebar.SidebarMenu>
    </Sidebar.SidebarGroup>

    <Separator />

    <!-- Dynamic collections from current space -->
    <Sidebar.SidebarGroup data-tour="sidebar-collections">
      <Sidebar.SidebarGroupLabel>
        {#snippet child({ props })}
          {#if can("/settings/collections")}
            <button
              {...props}
              type="button"
              class={`${String(props.class ?? "")} w-full cursor-pointer justify-between hover:text-sidebar-foreground`}
              onclick={() => go("/settings/collections")}
            >
              <span>Collections</span>
              <ChevronRight class="ml-auto size-3.5 opacity-50" />
            </button>
          {:else}
            <div {...props}>
              <span>Collections</span>
            </div>
          {/if}
        {/snippet}
      </Sidebar.SidebarGroupLabel>
      <Sidebar.SidebarMenu>
        {#if app.collectionsLoading}
          {#each [1, 2, 3] as _}
            <Sidebar.SidebarMenuItem>
              <Sidebar.SidebarMenuSkeleton />
            </Sidebar.SidebarMenuItem>
          {/each}
        {:else if app.collectionsError}
          <div role="alert" class="space-y-1 px-3 py-2 text-xs text-muted-foreground">
            <p>{app.collectionsError}</p>
            <Button
              variant="link"
              size="sm"
              class="h-auto p-0 text-xs"
              onclick={() => void app.loadCollections().catch(() => {})}
            >
              Retry collections
            </Button>
          </div>
        {:else if app.collections.length === 0}
          <div class="px-3 py-2 text-xs text-muted-foreground">No collections yet</div>
        {:else}
          {#each app.collections as collection}
            <Sidebar.SidebarMenuItem>
              <Sidebar.SidebarMenuButton
                onclick={() => go(`/content/${collection.name}`)}
                isActive={isActive(`/content/${collection.name}`)}
              >
                <FileText class="size-4" />
                <span>{collection.label || collection.name}</span>
              </Sidebar.SidebarMenuButton>
            </Sidebar.SidebarMenuItem>
          {/each}
        {/if}
      </Sidebar.SidebarMenu>
    </Sidebar.SidebarGroup>

    <Separator />

    <!-- Communications -->
    <Sidebar.SidebarGroup>
      <Sidebar.SidebarGroupLabel>Communications</Sidebar.SidebarGroupLabel>
      <Sidebar.SidebarMenu>
        {#each communicationsNavItems.filter((item) => can(item.path)) as item}
          <Sidebar.SidebarMenuItem>
            <Sidebar.SidebarMenuButton
              onclick={() => go(item.path)}
              isActive={isActive(item.path)}
              data-tour={item.path === "/settings" ? "settings" : undefined}
            >
              <item.icon class="size-4" />
              <span>{item.label}</span>
            </Sidebar.SidebarMenuButton>
          </Sidebar.SidebarMenuItem>
        {/each}
      </Sidebar.SidebarMenu>
    </Sidebar.SidebarGroup>

    <Separator />

    <!-- System navigation -->
    <Sidebar.SidebarGroup>
      <Sidebar.SidebarGroupLabel>System</Sidebar.SidebarGroupLabel>
      <Sidebar.SidebarMenu>
        {#each systemNavItems.filter((item) => can(item.path)) as item}
          <Sidebar.SidebarMenuItem>
            <Sidebar.SidebarMenuButton onclick={() => go(item.path)} isActive={isActive(item.path)}>
              <item.icon class="size-4" />
              <span>{item.label}</span>
            </Sidebar.SidebarMenuButton>
          </Sidebar.SidebarMenuItem>
        {/each}
      </Sidebar.SidebarMenu>
    </Sidebar.SidebarGroup>

    <Separator />

    <!-- Developer -->
    <Sidebar.SidebarGroup>
      <Sidebar.SidebarGroupLabel>Developer</Sidebar.SidebarGroupLabel>
      <Sidebar.SidebarMenu>
        {#each developerNavItems.filter((item) => can(item.path)) as item}
          <Sidebar.SidebarMenuItem>
            <Sidebar.SidebarMenuButton onclick={() => go(item.path)} isActive={isActive(item.path)}>
              <item.icon class="size-4" />
              <span>{item.label}</span>
            </Sidebar.SidebarMenuButton>
          </Sidebar.SidebarMenuItem>
        {/each}
      </Sidebar.SidebarMenu>
    </Sidebar.SidebarGroup>
  </Sidebar.SidebarContent>

  <Sidebar.SidebarFooter>
    <Sidebar.SidebarMenu>
      <Sidebar.SidebarMenuItem>
        <DropdownMenu.Root>
          <DropdownMenu.Trigger>
            {#snippet child({ props })}
              <Sidebar.SidebarMenuButton {...props} class="h-10">
                <Avatar.Root class="size-6">
                  <Avatar.Fallback class="text-xs">
                    {(auth.user?.name ?? "U").charAt(0).toUpperCase()}
                  </Avatar.Fallback>
                </Avatar.Root>
                <span class="truncate">{auth.user?.name ?? "User"}</span>
                <ChevronsUpDown class="ml-auto size-4 opacity-50" />
              </Sidebar.SidebarMenuButton>
            {/snippet}
          </DropdownMenu.Trigger>
          <DropdownMenu.Content class="w-56" align="start" side="top">
            <DropdownMenu.Label>
              <div class="flex flex-col">
                <span class="break-words">{auth.user?.organization.name}</span>
                <span class="truncate text-xs font-normal text-muted-foreground">
                  {auth.user?.email}
                </span>
              </div>
            </DropdownMenu.Label>
            <DropdownMenu.Separator />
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
      </Sidebar.SidebarMenuItem>
    </Sidebar.SidebarMenu>
  </Sidebar.SidebarFooter>
  <Sidebar.SidebarRail />
</Sidebar.Sidebar>
