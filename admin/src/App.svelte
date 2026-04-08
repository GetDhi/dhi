<script lang="ts">
  import { untrack } from "svelte";
  import { auth } from "$lib/stores/auth.svelte";
  import { canAccessCollectionPath, canAccessPath } from "$lib/access";
  import { app } from "$lib/stores/app.svelte";
  import { collaboration } from "$lib/stores/collaboration.svelte";
  import { navigate, getPath } from "$lib/router";
  import * as Sidebar from "$lib/components/ui/sidebar";
  import AppSidebar from "$lib/components/layout/AppSidebar.svelte";
  import OnboardingTour from "$lib/components/layout/OnboardingTour.svelte";
  import Topbar from "$lib/components/layout/Topbar.svelte";
  import CommandPalette from "$lib/components/layout/CommandPalette.svelte";
  import ToastContainer from "$lib/components/layout/ToastContainer.svelte";

  // Route components
  import Login from "./routes/Login.svelte";
  import Setup from "./routes/Setup.svelte";
  import ForgotPassword from "./routes/ForgotPassword.svelte";
  import ResetPassword from "./routes/ResetPassword.svelte";
  import Dashboard from "./routes/Dashboard.svelte";
  import Collections from "./routes/Collections.svelte";
  import CollectionSchema from "./routes/CollectionSchema.svelte";
  import EntryList from "./routes/EntryList.svelte";
  import EntryEditor from "./routes/EntryEditor.svelte";
  import Media from "./routes/Media.svelte";
  import Members from "./routes/Members.svelte";
  import Roles from "./routes/Roles.svelte";
  import ApiKeys from "./routes/ApiKeys.svelte";
  import Settings from "./routes/Settings.svelte";
  import Comments from "./routes/Comments.svelte";
  import Subscribers from "./routes/Subscribers.svelte";
  import Newsletter from "./routes/Newsletter.svelte";
  import Automation from "./routes/Automation.svelte";
  import Webhooks from "./routes/Webhooks.svelte";
  import Flows from "./routes/Flows.svelte";
  import AuditLog from "./routes/AuditLog.svelte";
  import CreateSpace from "./routes/CreateSpace.svelte";
  import Localization from "./routes/Localization.svelte";
  import Profile from "./routes/Profile.svelte";
  import Security from "./routes/Security.svelte";
  import OrganizationSettings from "./routes/OrganizationSettings.svelte";
  import SearchResults from "./routes/SearchResults.svelte";
  import Analytics from "./routes/Analytics.svelte";
  import Forms from "./routes/Forms.svelte";
  import Collaboration from "./routes/Collaboration.svelte";
  import Extensions from "./routes/Extensions.svelte";
  import DevTools from "./routes/DevTools.svelte";
  import StaticExport from "./routes/StaticExport.svelte";

  let commandPaletteOpen = $state(false);
  let authInitStarted = $state(false);
  let spacesLoadStartedForUser = $state("");
  let collaborationSignature = $state("");

  let currentPath = $state(getPath());

  // Listen for route changes
  $effect(() => {
    function onNav() {
      currentPath = getPath();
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
    const userKey = auth.isAuthenticated ? auth.user?.id ?? "authenticated" : "";
    if (!userKey) {
      spacesLoadStartedForUser = "";
      return;
    }
    if (app.spaces.length > 0 || app.spacesLoading) return;
    if (spacesLoadStartedForUser === userKey) return;
    spacesLoadStartedForUser = userKey;
    untrack(() => {
      void app.loadSpaces().finally(() => {
        if (app.spaces.length === 0) {
          spacesLoadStartedForUser = "";
        }
      });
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
      currentPath.startsWith("/reset-password"),
  );

  let needsRedirect = $derived.by(() => {
    if (!auth.initialized) return null;
    if (auth.setupRequired && currentPath !== "/setup") return "/setup";
    if (
      !auth.isAuthenticated &&
      !auth.setupRequired &&
      !isPublicRoute
    )
      return "/login";
    if (
      auth.isAuthenticated &&
      (currentPath === "/login" || currentPath === "/setup")
    )
      return "/";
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
    currentPath.startsWith("/reset-password/")
      ? currentPath.split("/")[2] ?? ""
      : "",
  );

  // Parse /content/:collection and /content/:collection/:entryId
  let contentSegments = $derived(
    currentPath.startsWith("/content/")
      ? currentPath.split("/").slice(2)
      : [],
  );
  let collectionName = $derived(contentSegments[0] ?? "");
  let entryId = $derived(contentSegments[1] ?? "");

  let schemaCollectionName = $derived(
    currentPath.startsWith("/settings/collections/")
      ? currentPath.split("/")[3] ?? ""
      : "",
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
    if (path === "/collaboration") return "Collaboration";
    if (path.startsWith("/content/") && entryId) return "Editing entry";
    if (path.startsWith("/content/")) return `${collectionName} collection`;
    return path.replace(/^\//, "") || "Admin";
  }

  $effect(() => {
    const spaceSlug = auth.isAuthenticated ? (app.currentSpace?.slug ?? "") : "";
    if (!spaceSlug) {
      collaborationSignature = "";
      untrack(() => collaboration.disconnect());
      return;
    }

    const nextSignature = [
      spaceSlug,
      currentPath,
      collectionName,
      entryId,
      currentPath.startsWith("/content/") && entryId ? "editing" : "online",
    ].join(":");

    if (collaborationSignature === nextSignature) return;
    collaborationSignature = nextSignature;

    untrack(() => {
      collaboration.ensureConnected(spaceSlug);
      collaboration.setLocation({
        path: currentPath,
        label: routeLabel(currentPath),
        collection: collectionName || undefined,
        entryId: entryId && entryId !== "new" ? entryId : undefined,
        status: currentPath.startsWith("/content/") && entryId ? "editing" : "online",
      });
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
  <Login />
{:else if currentPath === "/setup"}
  <Setup />
{:else if currentPath === "/forgot-password"}
  <ForgotPassword />
{:else if currentPath.startsWith("/reset-password/")}
  <ResetPassword token={resetToken} />
{:else}
  <!-- Authenticated shell -->
  <Sidebar.SidebarProvider>
    <AppSidebar />
    <Sidebar.SidebarInset>
      <Topbar onOpenSearch={() => (commandPaletteOpen = true)} />
      <main class="flex-1 p-6">
        {#if !routeAllowed}
          <div class="mx-auto max-w-xl rounded-xl border bg-card p-8 text-center shadow-sm">
            <h1 class="text-2xl font-semibold tracking-tight">Access denied</h1>
            <p class="mt-2 text-sm text-muted-foreground">
              Your current role does not have permission to open this section.
              Ask a space owner or admin to adjust your access if you need it.
            </p>
          </div>
        {:else if currentPath === "/profile"}
          <Profile />
        {:else if currentPath === "/"}
          <Dashboard />
        {:else if collectionName && entryId}
          <EntryEditor {collectionName} {entryId} />
        {:else if collectionName}
          <EntryList {collectionName} />
        {:else if currentPath === "/media"}
          <Media />
        {:else if currentPath === "/spaces/new"}
          <CreateSpace />
        {:else if currentPath === "/members/roles"}
          <Roles />
        {:else if currentPath === "/members/api-keys"}
          <ApiKeys />
        {:else if currentPath === "/members"}
          <Members />
        {:else if currentPath === "/comments"}
          <Comments />
        {:else if currentPath === "/subscribers"}
          <Subscribers />
        {:else if currentPath === "/newsletter"}
          <Newsletter />
        {:else if currentPath === "/automation/webhooks"}
          <Webhooks />
        {:else if currentPath === "/automation/flows"}
          <Flows />
        {:else if currentPath === "/automation/audit-log"}
          <AuditLog />
        {:else if currentPath === "/automation"}
          <Automation />
        {:else if currentPath === "/settings/localization"}
          <Localization />
        {:else if currentPath === "/settings/collections"}
          <Collections />
        {:else if schemaCollectionName}
          <CollectionSchema collectionName={schemaCollectionName} />
        {:else if currentPath === "/settings/security"}
          <Security />
        {:else if currentPath === "/settings/organization"}
          <OrganizationSettings />
        {:else if currentPath === "/settings"}
          <Settings />
        {:else if currentPath === "/search"}
          <SearchResults />
        {:else if currentPath === "/analytics"}
          <Analytics />
        {:else if currentPath === "/forms"}
          <Forms />
        {:else if currentPath === "/collaboration"}
          <Collaboration />
        {:else if currentPath === "/extensions"}
          <Extensions />
        {:else if currentPath === "/dev-tools"}
          <DevTools />
        {:else if currentPath === "/export"}
          <StaticExport />
        {:else}
          <div class="space-y-4">
            <h1 class="text-2xl font-semibold">Not found</h1>
            <p class="text-muted-foreground">
              This page doesn't exist.
            </p>
          </div>
        {/if}
      </main>
    </Sidebar.SidebarInset>
    <OnboardingTour />
  </Sidebar.SidebarProvider>
{/if}

<CommandPalette bind:open={commandPaletteOpen} />
<ToastContainer />
