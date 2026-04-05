<script lang="ts">
  import { auth } from "$lib/stores/auth.svelte";
  import { app } from "$lib/stores/app.svelte";
  import { navigate } from "$lib/router";
  import { toast } from "$lib/stores/toast.svelte";
  import { Button } from "$lib/components/ui/button";
  import { Badge } from "$lib/components/ui/badge";
  import { Separator } from "$lib/components/ui/separator";
  import * as Card from "$lib/components/ui/card";
  import * as Avatar from "$lib/components/ui/avatar";
  import * as Switch from "$lib/components/ui/switch";
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
  import {
    Users,
    Wifi,
    WifiOff,
    Activity,
    Eye,
    Pencil,
    FileText,
    MousePointer2,
    Lock,
    Unlock,
    Clock,
    Radio,
    Shield,
    Loader2,
    Settings,
    RefreshCw,
  } from "@lucide/svelte";

  // --- Presence ---
  interface PresenceUser {
    id: string;
    name: string;
    email: string;
    avatar?: string;
    status: "online" | "idle" | "editing";
    location: string;
    locationLabel: string;
    lastSeen: string;
  }

  let onlineUsers = $state<PresenceUser[]>([
    {
      id: "u1",
      name: auth.user?.name ?? "You",
      email: auth.user?.email ?? "",
      status: "online",
      location: "/",
      locationLabel: "Dashboard",
      lastSeen: new Date().toISOString(),
    },
    {
      id: "u2",
      name: "Jane Cooper",
      email: "jane@example.com",
      status: "editing",
      location: "/content/posts/abc123",
      locationLabel: "Editing: Getting Started Guide",
      lastSeen: new Date().toISOString(),
    },
    {
      id: "u3",
      name: "Mike Wilson",
      email: "mike@example.com",
      status: "idle",
      location: "/media",
      locationLabel: "Media Library",
      lastSeen: new Date(Date.now() - 300000).toISOString(),
    },
    {
      id: "u4",
      name: "Sarah Lee",
      email: "sarah@example.com",
      status: "online",
      location: "/content/pages",
      locationLabel: "Pages collection",
      lastSeen: new Date(Date.now() - 60000).toISOString(),
    },
  ]);

  // --- Live Activity Feed ---
  interface ActivityEvent {
    id: string;
    user: string;
    action: string;
    target: string;
    targetPath?: string;
    timestamp: string;
    type: "create" | "update" | "delete" | "publish" | "login" | "upload";
  }

  let activityFeed = $state<ActivityEvent[]>([
    { id: "a1", user: "Jane Cooper", action: "published", target: "Getting Started Guide", targetPath: "/content/posts/abc123", timestamp: new Date(Date.now() - 120000).toISOString(), type: "publish" },
    { id: "a2", user: "Mike Wilson", action: "uploaded", target: "hero-banner.jpg", targetPath: "/media", timestamp: new Date(Date.now() - 300000).toISOString(), type: "upload" },
    { id: "a3", user: "Sarah Lee", action: "created", target: "About Us", targetPath: "/content/pages/def456", timestamp: new Date(Date.now() - 600000).toISOString(), type: "create" },
    { id: "a4", user: "Jane Cooper", action: "updated", target: "API Documentation", targetPath: "/content/posts/ghi789", timestamp: new Date(Date.now() - 900000).toISOString(), type: "update" },
    { id: "a5", user: auth.user?.name ?? "You", action: "logged in", target: "", timestamp: new Date(Date.now() - 1800000).toISOString(), type: "login" },
    { id: "a6", user: "Mike Wilson", action: "deleted", target: "old-draft-post", timestamp: new Date(Date.now() - 3600000).toISOString(), type: "delete" },
    { id: "a7", user: "Sarah Lee", action: "published", target: "Release Notes v2.1", targetPath: "/content/posts/jkl012", timestamp: new Date(Date.now() - 7200000).toISOString(), type: "publish" },
    { id: "a8", user: "Jane Cooper", action: "created", target: "New Landing Page", targetPath: "/content/pages/mno345", timestamp: new Date(Date.now() - 10800000).toISOString(), type: "create" },
  ]);

  // --- Editing conflicts ---
  interface EditingConflict {
    entryId: string;
    entryTitle: string;
    collection: string;
    lockedBy: string;
    lockedAt: string;
  }

  let editingConflicts = $state<EditingConflict[]>([
    {
      entryId: "abc123",
      entryTitle: "Getting Started Guide",
      collection: "posts",
      lockedBy: "Jane Cooper",
      lockedAt: new Date(Date.now() - 600000).toISOString(),
    },
  ]);

  let showTakeoverDialog = $state(false);
  let takeoverTarget = $state<EditingConflict | null>(null);

  function requestTakeover(conflict: EditingConflict) {
    takeoverTarget = conflict;
    showTakeoverDialog = true;
  }

  async function confirmTakeover() {
    if (!takeoverTarget) return;
    // Prototype: remove the conflict
    editingConflicts = editingConflicts.filter(
      (c) => c.entryId !== takeoverTarget!.entryId,
    );
    showTakeoverDialog = false;
    toast.success(`You now have edit access to "${takeoverTarget.entryTitle}"`);
    navigate(`/content/${takeoverTarget.collection}/${takeoverTarget.entryId}`);
    takeoverTarget = null;
  }

  // --- Settings ---
  let realtimeEnabled = $state(true);
  let showPresence = $state(true);
  let showCursors = $state(false);
  let autoLockEntries = $state(true);
  let lockTimeout = $state(30);
  let savingSettings = $state(false);

  async function saveCollabSettings() {
    savingSettings = true;
    await new Promise((r) => setTimeout(r, 500));
    savingSettings = false;
    toast.success("Collaboration settings saved");
  }

  // --- Connection status ---
  let connected = $state(true);

  function statusColor(status: string) {
    switch (status) {
      case "online": return "bg-green-500";
      case "editing": return "bg-blue-500";
      case "idle": return "bg-amber-400";
      default: return "bg-gray-400";
    }
  }

  function actionIcon(type: string) {
    switch (type) {
      case "create": return FileText;
      case "update": return Pencil;
      case "delete": return FileText;
      case "publish": return Radio;
      case "login": return Shield;
      case "upload": return FileText;
      default: return Activity;
    }
  }

  function actionColor(type: string) {
    switch (type) {
      case "create": return "text-green-600";
      case "update": return "text-blue-600";
      case "delete": return "text-red-500";
      case "publish": return "text-primary";
      case "upload": return "text-purple-600";
      default: return "text-muted-foreground";
    }
  }

  function timeAgo(iso: string): string {
    const diff = Date.now() - new Date(iso).getTime();
    const mins = Math.floor(diff / 60000);
    if (mins < 1) return "just now";
    if (mins < 60) return `${mins}m ago`;
    const hours = Math.floor(mins / 60);
    if (hours < 24) return `${hours}h ago`;
    return `${Math.floor(hours / 24)}d ago`;
  }
</script>

<div class="space-y-6">
  <!-- Header -->
  <div class="flex items-center justify-between">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight">Collaboration</h1>
      <p class="text-sm text-muted-foreground">
        Real-time presence, activity, and editing coordination
      </p>
    </div>
    <div class="flex items-center gap-2">
      <div class="flex items-center gap-1.5">
        {#if connected}
          <Wifi class="size-4 text-green-600" />
          <span class="text-xs text-green-600">Connected</span>
        {:else}
          <WifiOff class="size-4 text-destructive" />
          <span class="text-xs text-destructive">Disconnected</span>
        {/if}
      </div>
    </div>
  </div>

  <div class="grid gap-6 lg:grid-cols-3">
    <!-- Left: Presence + Conflicts -->
    <div class="space-y-6 lg:col-span-1">
      <!-- Online users -->
      <Card.Root>
        <Card.Header class="pb-3">
          <div class="flex items-center justify-between">
            <Card.Title class="text-sm">
              <div class="flex items-center gap-2">
                <Users class="size-4" />
                Online Now
              </div>
            </Card.Title>
            <Badge variant="secondary" class="text-[10px]">{onlineUsers.length}</Badge>
          </div>
        </Card.Header>
        <Card.Content class="space-y-3">
          {#each onlineUsers as user}
            <div class="flex items-center gap-3">
              <div class="relative">
                <Avatar.Root class="size-8">
                  <Avatar.Fallback class="text-xs">
                    {user.name.charAt(0).toUpperCase()}
                  </Avatar.Fallback>
                </Avatar.Root>
                <div class="absolute -bottom-0.5 -right-0.5 size-2.5 rounded-full border-2 border-background {statusColor(user.status)}"></div>
              </div>
              <div class="min-w-0 flex-1">
                <p class="truncate text-sm font-medium">
                  {user.name}
                  {#if user.id === "u1"}
                    <span class="text-muted-foreground">(you)</span>
                  {/if}
                </p>
                <p class="truncate text-[10px] text-muted-foreground">
                  {#if user.status === "editing"}
                    <span class="flex items-center gap-1">
                      <Pencil class="size-2.5" />
                      {user.locationLabel}
                    </span>
                  {:else}
                    {user.locationLabel}
                  {/if}
                </p>
              </div>
              <span class="text-[10px] text-muted-foreground">{timeAgo(user.lastSeen)}</span>
            </div>
          {/each}
        </Card.Content>
      </Card.Root>

      <!-- Editing conflicts -->
      {#if editingConflicts.length > 0}
        <Card.Root class="border-amber-200 dark:border-amber-800">
          <Card.Header class="pb-3">
            <Card.Title class="text-sm">
              <div class="flex items-center gap-2 text-amber-700 dark:text-amber-400">
                <Lock class="size-4" />
                Editing Locks
              </div>
            </Card.Title>
          </Card.Header>
          <Card.Content class="space-y-3">
            {#each editingConflicts as conflict}
              <div class="rounded-lg border border-amber-200 bg-amber-50 p-3 dark:border-amber-800 dark:bg-amber-950/20">
                <div class="flex items-start justify-between">
                  <div>
                    <p class="text-sm font-medium">{conflict.entryTitle}</p>
                    <p class="text-xs text-muted-foreground">
                      Locked by <span class="font-medium">{conflict.lockedBy}</span> &middot; {timeAgo(conflict.lockedAt)}
                    </p>
                  </div>
                  <Button
                    variant="outline"
                    size="sm"
                    class="text-xs"
                    onclick={() => requestTakeover(conflict)}
                  >
                    <Unlock class="mr-1 size-3" />
                    Take over
                  </Button>
                </div>
              </div>
            {/each}
          </Card.Content>
        </Card.Root>
      {/if}

      <!-- Collaboration settings -->
      <Card.Root>
        <Card.Header class="pb-3">
          <Card.Title class="text-sm">
            <div class="flex items-center gap-2">
              <Settings class="size-4" />
              Settings
            </div>
          </Card.Title>
        </Card.Header>
        <Card.Content class="space-y-4">
          <div class="flex items-center justify-between">
            <div>
              <span class="text-sm font-medium">Real-time updates</span>
              <p class="text-[10px] text-muted-foreground">Live sync via WebSocket</p>
            </div>
            <Switch.Root bind:checked={realtimeEnabled} />
          </div>
          <div class="flex items-center justify-between">
            <div>
              <span class="text-sm font-medium">Show presence</span>
              <p class="text-[10px] text-muted-foreground">See who's online</p>
            </div>
            <Switch.Root bind:checked={showPresence} />
          </div>
          <div class="flex items-center justify-between">
            <div>
              <span class="text-sm font-medium">Show cursors</span>
              <p class="text-[10px] text-muted-foreground">See cursor positions in editor</p>
            </div>
            <Switch.Root bind:checked={showCursors} />
          </div>
          <div class="flex items-center justify-between">
            <div>
              <span class="text-sm font-medium">Auto-lock entries</span>
              <p class="text-[10px] text-muted-foreground">Lock entries when editing</p>
            </div>
            <Switch.Root bind:checked={autoLockEntries} />
          </div>
          <Button size="sm" class="w-full" onclick={saveCollabSettings} disabled={savingSettings}>
            {#if savingSettings}
              <Loader2 class="mr-2 size-3 animate-spin" />
            {/if}
            Save settings
          </Button>
        </Card.Content>
      </Card.Root>
    </div>

    <!-- Right: Activity Feed -->
    <div class="lg:col-span-2">
      <Card.Root>
        <Card.Header>
          <div class="flex items-center justify-between">
            <Card.Title>
              <div class="flex items-center gap-2">
                <Activity class="size-4" />
                Live Activity Feed
              </div>
            </Card.Title>
            <div class="flex items-center gap-2">
              <div class="flex items-center gap-1.5">
                <div class="size-2 animate-pulse rounded-full bg-green-500"></div>
                <span class="text-xs text-muted-foreground">Live</span>
              </div>
              <Button variant="ghost" size="sm" onclick={() => toast.info("Feed refreshed")}>
                <RefreshCw class="size-4" />
              </Button>
            </div>
          </div>
        </Card.Header>
        <Card.Content>
          <div class="space-y-1">
            {#each activityFeed as event}
              {@const ActionIcon = actionIcon(event.type)}
              <div class="group flex items-start gap-3 rounded-lg px-2 py-2.5 transition-colors hover:bg-muted/50">
                <div class="mt-0.5 flex size-7 shrink-0 items-center justify-center rounded-full bg-muted">
                  <ActionIcon class="size-3.5 {actionColor(event.type)}" />
                </div>
                <div class="min-w-0 flex-1">
                  <p class="text-sm">
                    <span class="font-medium">{event.user}</span>
                    {" "}{event.action}{" "}
                    {#if event.target}
                      {#if event.targetPath}
                        <button
                          class="font-medium text-primary hover:underline"
                          onclick={() => navigate(event.targetPath!)}
                        >
                          {event.target}
                        </button>
                      {:else}
                        <span class="font-medium">{event.target}</span>
                      {/if}
                    {/if}
                  </p>
                  <p class="text-[10px] text-muted-foreground">{timeAgo(event.timestamp)}</p>
                </div>
              </div>
            {/each}
          </div>
        </Card.Content>
      </Card.Root>

      <!-- Cursor co-editing prototype -->
      <Card.Root class="mt-6 border-dashed">
        <Card.Header>
          <Card.Title class="text-sm">
            <div class="flex items-center gap-2">
              <MousePointer2 class="size-4" />
              Real-time Co-editing
            </div>
          </Card.Title>
          <Card.Description>
            See other users' cursor positions and selections in the block editor.
          </Card.Description>
        </Card.Header>
        <Card.Content>
          <!-- Prototype visualization -->
          <div class="relative rounded-lg border bg-muted/30 p-4 font-mono text-sm">
            <p class="text-muted-foreground">The quick brown fox jumps over the lazy dog.</p>
            <p class="mt-2 text-muted-foreground">
              Lorem ipsum dolor sit amet, consectetur adipiscing elit.
              <span class="relative">
                <span class="absolute -top-5 left-0 rounded bg-blue-500 px-1 py-0.5 text-[9px] text-white whitespace-nowrap">
                  Jane Cooper
                </span>
                <span class="border-l-2 border-blue-500"></span>
              </span>
              Sed do eiusmod tempor incididunt.
            </p>
            <p class="mt-2 text-muted-foreground">
              Ut enim ad minim veniam, quis nostrud
              <span class="relative">
                <span class="absolute -top-5 left-0 rounded bg-purple-500 px-1 py-0.5 text-[9px] text-white whitespace-nowrap">
                  Mike Wilson
                </span>
                <span class="border-l-2 border-purple-500"></span>
              </span>
              exercitation ullamco laboris.
            </p>
          </div>
          <p class="mt-3 text-center text-xs text-muted-foreground">
            This is a visual prototype. Real-time cursors require WebSocket integration.
          </p>
        </Card.Content>
      </Card.Root>
    </div>
  </div>
</div>

<!-- Takeover dialog -->
<AlertDialog.Root bind:open={showTakeoverDialog}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>Take over editing?</AlertDialog.Title>
      <AlertDialog.Description>
        {takeoverTarget?.lockedBy} is currently editing "{takeoverTarget?.entryTitle}".
        Taking over will notify them and they'll lose unsaved changes.
        Are you sure you want to proceed?
      </AlertDialog.Description>
    </AlertDialog.Header>
    <AlertDialog.Footer>
      <AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
      <AlertDialog.Action onclick={confirmTakeover}>
        Take over
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>
