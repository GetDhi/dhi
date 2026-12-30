<script lang="ts">
  import type { Component } from "svelte";
  import { untrack } from "svelte";
  import { auth } from "$lib/stores/auth.svelte";
  import { canAccessCollectionPath, canAccessPath } from "$lib/access";
  import { app } from "$lib/stores/app.svelte";
  import { adminAddress, navigate, getPath } from "$lib/router";
  import * as Sidebar from "$lib/components/ui/sidebar";
  import { SIDEBAR_COOKIE_NAME } from "$lib/components/ui/sidebar/constants";
  import AppSidebar from "$lib/components/layout/AppSidebar.svelte";
  import OnboardingTour from "$lib/components/layout/OnboardingTour.svelte";
  import DemoNotice from "$lib/components/layout/DemoNotice.svelte";
  import Topbar from "$lib/components/layout/Topbar.svelte";
  import CommandPalette from "$lib/components/layout/CommandPalette.svelte";
  import ToastContainer from "$lib/components/layout/ToastContainer.svelte";
  // Route components
  import AcceptInvitation from "./routes/AcceptInvitation.svelte";
  import Login from "./routes/Login.svelte";
  import Setup from "./routes/Setup.svelte";
  import ForgotPassword from "./routes/ForgotPassword.svelte";
  import ResetPassword from "./routes/ResetPassword.svelte";
  let commandPaletteOpen = $state(false);
  let authInitStarted = $state(false);
  let spacesLoadStartedForUser = $state("");
  let activeRouteComponent = $state<Component<any> | null>(null);
  let activeRouteProps = $state<Record<string, unknown>>({});
  let activeRouteKey = $state("");
  let routeLoadStartedKey = $state("");
  let routeLoadError = $state("");
  let activeRouteToken = 0;
  let currentPath = $state(getPath());
 let currentSearch = $state(window.location.search);
 let addingAccount = $derived.by(() => {
    const params = new URLSearchParams(currentSearch);
    const target = params.get("org");
    return params.get("add") === "1" || Boolean(adminAddress.shared && target && target !== auth.user?.organization.slug);
  });
  // Listen for route changes
  $effect(() => {
    function onNav() {
      currentPath = getPath();
      currentSearch = window.location.search;
    }
    window.addEventListener("popstate", onNav);
    return () => window.removeEventListener("popstate", onNav);
  });
  // Initialize auth on startup
  $effect(() => {
    if (auth.initialized) {
      authInitStarted = false;
      return;
    }
    if (authInitStarted) return;
    authInitStarted = true;
    untrack(() => {
      void auth.initialize().finally(() => {
        authInitStarted = false;
      });
    });
  });
  // Load spaces when authenticated
  $effect(() => {
    const userKey = auth.isAuthenticated ? (auth.user?.id ?? "authenticated") : "";
    if (!userKey) {
      spacesLoadStartedForUser = "";
      return;
    }
    if (app.spaces.length > 0 || app.spacesLoading) return;
    if (spacesLoadStartedForUser === userKey) return;
    spacesLoadStartedForUser = userKey;
    untrack(() => {
      void app.loadSpaces().catch(() => {});
    });
  });
  $effect(() => {
    if (!auth.isAuthenticated && !app.spacesLoading && app.spaces.length === 0) {
      spacesLoadStartedForUser = "";
    }
  });
  // Derived route info
  let isPublicRoute = $derived(
    ["/login", "/setup", "/forgot-password"].includes(currentPath) ||
      currentPath.startsWith("/reset-password") || currentPath.startsWith("/accept-invitation/"),
  );
  let needsRedirect = $derived.by(() => {
    if (!auth.initialized) return null;
    if (auth.setupRequired && currentPath !== "/setup") return "/setup";
    if (!auth.isAuthenticated && !auth.setupRequired && !isPublicRoute) return "/login";
    if (auth.isAuthenticated && ((currentPath === "/login" && !addingAccount) || currentPath === "/setup")) return "/";
    return null;
  });
  // Perform redirects
  $effect(() => {
    if (needsRedirect) {
      navigate(needsRedirect);
    }
  });
  // Extract route params
  let resetToken = $derived(
    currentPath.startsWith("/reset-password/") ? (currentPath.split("/")[2] ?? "") : "",
  );
  // Parse /content/:collection and /content/:collection/:entryId
  let contentSegments = $derived(
    currentPath.startsWith("/content/") ? currentPath.split("/").slice(2) : [],
  );
  let collectionName = $derived(contentSegments[0] ?? "");
  let entryId = $derived(contentSegments[1] ?? "");
  let adminSidebarOpen = $state(
    !document.cookie.split("; ").includes(`${SIDEBAR_COOKIE_NAME}=false`),
  );
  let editorRouteKey = $derived(collectionName && entryId ? `${collectionName}:${entryId}` : "");
  let schemaCollectionName = $derived(
    currentPath.startsWith("/settings/collections/") ? (currentPath.split("/")[3] ?? "") : "",
  );
  let isContentCreateRoute = $derived(entryId === "new");
  let routeAllowed = $derived.by(() => {
    const capabilities = app.currentSpace?.capabilities;
    if (!auth.isAuthenticated || !capabilities) return true;
    if (collectionName) {
      if (app.collectionsLoading) return true;
      return canAccessCollectionPath(
        capabilities,
        app.collections,
        collectionName,
        isContentCreateRoute,
        app.currentSpace?.current_role_scopes,
      );
    }
    return canAccessPath(capabilities, currentPath);
  });
  function routeLabel(path: string): string {
    if (path === "/") return "Dashboard";
    if (path === "/media") return "Media Library";
    if (path === "/members") return "Members";
    if (path === "/comments") return "Comments";
    if (path === "/forms") return "Forms";
    if (path === "/analytics") return "Analytics";

    if (path.startsWith("/content/") && entryId) return "Editing entry";
    if (path.startsWith("/content/")) return `${collectionName} collection`;
    return path.replace(/^\//, "") || "Admin";
  }
  type RouteLoader = () => Promise<{
    default: Component<any>;
  }>;
  let routeTarget = $derived.by(() => {
    if (!auth.initialized || needsRedirect || !auth.isAuthenticated) return null;
    if (currentPath === "/profile") {
      return { key: currentPath, loader: () => import("./routes/Profile.svelte"), props: {} };
    }
    if (currentPath === "/") {
      return { key: currentPath, loader: () => import("./routes/Dashboard.svelte"), props: {} };
    }

    if (collectionName && entryId) {
      return {
        key: currentPath,
        loader: () => import("./routes/EntryEditor.svelte"),
        props: { collectionName, entryId },
      };
    }
    if (collectionName) {
      return {
        key: currentPath,
        loader: () => import("./routes/EntryList.svelte"),
        props: { collectionName },
      };
    }
    if (currentPath === "/media") {
      return { key: currentPath, loader: () => import("./routes/Media.svelte"), props: {} };
    }
    if (currentPath === "/spaces/new") {
      return { key: currentPath, loader: () => import("./routes/CreateSpace.svelte"), props: {} };
    }
    if (currentPath === "/members/roles") {
      return { key: currentPath, loader: () => import("./routes/Roles.svelte"), props: {} };
    }
    if (currentPath === "/members/api-keys") {
      return { key: currentPath, loader: () => import("./routes/ApiKeys.svelte"), props: {} };
    }
    if (currentPath === "/members") {
      return { key: currentPath, loader: () => import("./routes/Members.svelte"), props: {} };
    }
    if (currentPath === "/comments") {
      return { key: currentPath, loader: () => import("./routes/Comments.svelte"), props: {} };
    }
    if (currentPath === "/subscribers") {
      return { key: currentPath, loader: () => import("./routes/Subscribers.svelte"), props: {} };
    }
    if (currentPath === "/newsletter") {
      return { key: currentPath, loader: () => import("./routes/Newsletter.svelte"), props: {} };
    }
    if (currentPath === "/automation/webhooks") {
      return { key: currentPath, loader: () => import("./routes/Webhooks.svelte"), props: {} };
    }
    if (currentPath === "/automation/flows") {
      return { key: currentPath, loader: () => import("./routes/Flows.svelte"), props: {} };
    }
    if (currentPath === "/automation/audit-log") {
      return { key: currentPath, loader: () => import("./routes/AuditLog.svelte"), props: {} };
    }
    if (currentPath === "/automation") {
      return { key: currentPath, loader: () => import("./routes/Automation.svelte"), props: {} };
    }
    if (currentPath === "/settings/localization") {
      return { key: currentPath, loader: () => import("./routes/Localization.svelte"), props: {} };
    }
    if (currentPath === "/settings/collections") {
      return { key: currentPath, loader: () => import("./routes/Collections.svelte"), props: {} };
    }
    if (schemaCollectionName) {
      return {
        key: currentPath,
        loader: () => import("./routes/CollectionSchema.svelte"),
        props: { collectionName: schemaCollectionName },
      };
    }
    if (currentPath === "/settings/security") {
      return { key: currentPath, loader: () => import("./routes/Security.svelte"), props: {} };
    }
    if (currentPath === "/settings/organization") {
      return {
        key: currentPath,
        loader: () => import("./routes/OrganizationSettings.svelte"),
        props: {},
      };
    }
    if (currentPath === "/settings") {
      return { key: currentPath, loader: () => import("./routes/Settings.svelte"), props: {} };
    }
    if (currentPath === "/search") {
      return { key: currentPath, loader: () => import("./routes/SearchResults.svelte"), props: {} };
    }
    if (currentPath === "/analytics") {
      return { key: currentPath, loader: () => import("./routes/Analytics.svelte"), props: {} };
    }
    if (currentPath === "/forms") {
      return { key: currentPath, loader: () => import("./routes/Forms.svelte"), props: {} };
    }

    if (currentPath === "/extensions") {
      return { key: currentPath, loader: () => import("./routes/Extensions.svelte"), props: {} };
    }
    if (currentPath === "/dev-tools") {
      return { key: currentPath, loader: () => import("./routes/DevTools.svelte"), props: {} };
    }
    if (currentPath === "/static-export") {
      return { key: currentPath, loader: () => import("./routes/StaticExport.svelte"), props: {} };
    }
    return null;
  });
  async function loadRouteComponent(
    loader: RouteLoader,
    key: string,
    props: Record<string, unknown>,
    token: number,
  ) {
    try {
      const module = await loader();
      if (token !== activeRouteToken || activeRouteKey !== key) return;
      activeRouteComponent = module.default;
      activeRouteProps = props;
      routeLoadError = "";
    } catch (error) {
      if (token !== activeRouteToken || activeRouteKey !== key) return;
      activeRouteComponent = null;
      activeRouteProps = {};
      routeLoadError = error instanceof Error ? error.message : "Failed to load page";
    } finally {
      if (token === activeRouteToken && activeRouteKey === key) {
        routeLoadStartedKey = "";
      }
    }
  }
  $effect(() => {
    if (!routeTarget) {
      activeRouteComponent = null;
      activeRouteProps = {};
      activeRouteKey = "";
      routeLoadStartedKey = "";
      routeLoadError = "";
      return;
    }
    if (activeRouteKey === routeTarget.key && activeRouteComponent) {
      activeRouteProps = routeTarget.props;
      routeLoadError = "";
      return;
    }
    if (routeLoadStartedKey === routeTarget.key) return;
    activeRouteToken += 1;
    const token = activeRouteToken;
    activeRouteKey = routeTarget.key;
    activeRouteProps = routeTarget.props;
    activeRouteComponent = null;
    routeLoadError = "";
    routeLoadStartedKey = routeTarget.key;
    const loader = routeTarget.loader;
    const key = routeTarget.key;
    const props = routeTarget.props;
    untrack(() => {
      void loadRouteComponent(loader, key, props, token);
    });
  });
</script>

<svelte:head>
  <title>Dhi Admin</title>
</svelte:head>

{#if !auth.initialized}
  <div class="grid min-h-screen place-items-center">
    <div
      class="size-8 animate-spin rounded-full border-2 border-muted-foreground/20 border-t-primary"
    ></div>
  </div>
{:else if needsRedirect}
  <!-- Redirecting... -->
{:else if currentPath === "/login"}
  <div class="flex min-h-screen flex-col">
    <DemoNotice />
    <Login />
  </div>
{:else if currentPath === "/setup"}
  <Setup />
{:else if currentPath.startsWith("/accept-invitation/")}
 <AcceptInvitation token={currentPath.split("/")[2] ?? ""} />
{:else if currentPath === "/forgot-password"}
  <ForgotPassword />
{:else if currentPath.startsWith("/reset-password/")}
  <ResetPassword token={resetToken} />
{:else}
  <!-- Recreate local screen state when switching accounts. -->
  {#key auth.user?.id}
  <Sidebar.SidebarProvider bind:open={adminSidebarOpen}>
    <AppSidebar />
    <Sidebar.SidebarInset
      style="--admin-shell-offset: var(--admin-topbar-height); --admin-sticky-offset: calc(var(--admin-shell-offset) + var(--admin-sticky-gap));"
    >
      <Topbar onOpenSearch={() => (commandPaletteOpen = true)} />
      <DemoNotice />
      <main
        class={editorRouteKey
          ? "min-w-0 flex-1 px-0 py-0"
          : "min-w-0 flex-1 px-4 py-4 sm:px-6 sm:py-6"}
      >
        {#if app.spacesError}<div role="alert" class="mb-4 flex flex-wrap items-center gap-3 rounded-md border p-3 text-sm"><span>{app.spacesError}</span><button class="underline" onclick={() => void app.loadSpaces().catch(() => {})}>Try again</button></div>{/if}
        {#if !routeAllowed}
          {#key currentPath}
            <div class="mx-auto max-w-xl rounded-xl border bg-card p-8 text-center shadow-sm">
              <h1 class="text-2xl font-semibold tracking-tight">Access denied</h1>
              <p class="mt-2 text-sm text-muted-foreground">
                Your current role does not have permission to open this section. Ask a space owner
                or admin to adjust your access if you need it.
              </p>
            </div>
          {/key}
        {:else if routeTarget}
          {#if routeLoadError}
            {#key currentPath}
              <div class="mx-auto max-w-xl rounded-xl border bg-card p-8 text-center shadow-sm">
                <h1 class="text-2xl font-semibold tracking-tight">Page failed to load</h1>
                <p class="mt-2 text-sm text-muted-foreground">
                  {routeLoadError}
                </p>
              </div>
            {/key}
          {:else if activeRouteComponent}
            {@const ActiveRoute = activeRouteComponent}
            {#key activeRouteKey}
              <ActiveRoute {...activeRouteProps} />
            {/key}
          {:else}
            <div class="grid min-h-[40vh] place-items-center">
              <div
                class="size-8 animate-spin rounded-full border-2 border-muted-foreground/20 border-t-primary"
              ></div>
            </div>
          {/if}
        {:else}
          <div class="space-y-4">
            <h1 class="text-2xl font-semibold">Not found</h1>
            <p class="text-muted-foreground">This page doesn't exist.</p>
          </div>
        {/if}
      </main>
    </Sidebar.SidebarInset>
    <OnboardingTour />
  </Sidebar.SidebarProvider>
  {/key}
{/if}

{#key auth.user?.id}<CommandPalette bind:open={commandPaletteOpen} />{/key}
<ToastContainer />
