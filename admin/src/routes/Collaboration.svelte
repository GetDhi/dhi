<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { collaboration } from "$lib/stores/collaboration.svelte";
  import { collaborationApi } from "$lib/api/collaboration";
  import { navigate } from "$lib/router";
  import { toast } from "$lib/stores/toast.svelte";
  import { Button } from "$lib/components/ui/button";
  import { Badge } from "$lib/components/ui/badge";
  import * as Card from "$lib/components/ui/card";
  import * as Avatar from "$lib/components/ui/avatar";
  import { Switch } from "$lib/components/ui/switch";
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
  import {
    Users,
    Wifi,
    WifiOff,
    Activity,
    Pencil,
    Lock,
    Unlock,
    Loader2,
    Settings,
    RefreshCw,
  } from "@lucide/svelte";

  let loading = $state(true);
  let savingSettings = $state(false);
  let showTakeoverDialog = $state(false);
  let takeoverTarget = $state<string | null>(null);

  let settings = $state({
    realtime_enabled: true,
    presence_enabled: true,
    activity_feed_enabled: true,
    entry_locking_mode: "lease_takeover" as "lease_takeover" | "soft_warning" | "hard_lock",
    lease_timeout_seconds: 300,
    idle_timeout_seconds: 60,
  });

  $effect(() => {
    if (app.currentSpace) {
      loadSnapshot();
    }
  });

  async function loadSnapshot() {
    if (!app.currentSpace) return;
    loading = true;
    try {
      const { snapshot } = await collaborationApi.snapshot(app.currentSpace.slug);
      collaboration.hydrate(snapshot.users, snapshot.leases, snapshot.activity);
      settings = { ...snapshot.settings };
    } catch {
      toast.error("Failed to load collaboration state");
    } finally {
      loading = false;
    }
  }

  async function saveCollabSettings() {
    if (!app.currentSpace) return;
    savingSettings = true;
    try {
      const res = await collaborationApi.updateSettings(app.currentSpace.slug, settings);
      settings = { ...res.settings };
      toast.success("Collaboration settings saved");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to save collaboration settings");
    } finally {
      savingSettings = false;
    }
  }

  function requestTakeover(entryId: string) {
    takeoverTarget = entryId;
    showTakeoverDialog = true;
  }

  async function confirmTakeover() {
    if (!app.currentSpace || !takeoverTarget) return;
    const lease = collaboration.leases.find((item) => item.entry_id === takeoverTarget);
    if (!lease) return;
    try {
      await collaborationApi.acquireLease(
        app.currentSpace.slug,
        lease.collection_name,
        lease.entry_id,
        true,
      );
      toast.success(`You now have edit access to "${lease.entry_title}"`);
      showTakeoverDialog = false;
      navigate(`/content/${lease.collection_name}/${lease.entry_id}`);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to take over editing");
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

  function statusColor(status: string) {
    switch (status) {
      case "editing": return "bg-blue-500";
      case "idle": return "bg-amber-400";
      default: return "bg-green-500";
    }
  }
</script>

<div class="space-y-6">
  <div class="flex items-center justify-between">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight">Collaboration</h1>
      <p class="text-sm text-muted-foreground">
        Real-time presence, activity, and editing coordination
      </p>
    </div>
    <div class="flex items-center gap-2">
      <div class="flex items-center gap-1.5">
        {#if collaboration.connected}
          <Wifi class="size-4 text-green-600" />
          <span class="text-xs text-green-600">Connected</span>
        {:else}
          <WifiOff class="size-4 text-destructive" />
          <span class="text-xs text-destructive">Disconnected</span>
        {/if}
      </div>
      <Button variant="outline" size="sm" onclick={loadSnapshot} disabled={loading}>
        {#if loading}
          <Loader2 class="size-4 animate-spin" />
        {:else}
          <RefreshCw class="size-4" />
        {/if}
      </Button>
    </div>
  </div>

  <div class="grid gap-6 lg:grid-cols-3">
    <div class="space-y-6 lg:col-span-1">
      <Card.Root>
        <Card.Header class="pb-3">
          <div class="flex items-center justify-between">
            <Card.Title class="text-sm">
              <div class="flex items-center gap-2">
                <Users class="size-4" />
                Online Now
              </div>
            </Card.Title>
            <Badge variant="secondary" class="text-[10px]">{collaboration.users.length}</Badge>
          </div>
        </Card.Header>
        <Card.Content class="space-y-3">
          {#if collaboration.users.length === 0}
            <p class="text-xs text-muted-foreground">No one else is active in this space right now.</p>
          {:else}
            {#each collaboration.users as user}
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
                  <p class="truncate text-sm font-medium">{user.name}</p>
                  <p class="truncate text-[10px] text-muted-foreground">{user.location_label}</p>
                </div>
                <span class="text-[10px] text-muted-foreground">{timeAgo(user.last_seen)}</span>
              </div>
            {/each}
          {/if}
        </Card.Content>
      </Card.Root>

      {#if collaboration.leases.length > 0}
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
            {#each collaboration.leases as lease}
              <div class="rounded-lg border border-amber-200 bg-amber-50 p-3 dark:border-amber-800 dark:bg-amber-950/20">
                <div class="flex items-start justify-between gap-3">
                  <div>
                    <p class="text-sm font-medium">{lease.entry_title}</p>
                    <p class="text-xs text-muted-foreground">
                      Locked by <span class="font-medium">{lease.user_name}</span> &middot; {timeAgo(lease.acquired_at)}
                    </p>
                  </div>
                  <Button
                    variant="outline"
                    size="sm"
                    class="text-xs"
                    onclick={() => requestTakeover(lease.entry_id)}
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
            <Switch bind:checked={settings.realtime_enabled} />
          </div>
          <div class="flex items-center justify-between">
            <div>
              <span class="text-sm font-medium">Show presence</span>
              <p class="text-[10px] text-muted-foreground">See who is active in the space</p>
            </div>
            <Switch bind:checked={settings.presence_enabled} />
          </div>
          <div class="flex items-center justify-between">
            <div>
              <span class="text-sm font-medium">Activity feed</span>
              <p class="text-[10px] text-muted-foreground">Show live editorial activity</p>
            </div>
            <Switch bind:checked={settings.activity_feed_enabled} />
          </div>
          <div class="space-y-2">
            <span class="text-sm font-medium">Entry locking mode</span>
            <select
              class="w-full rounded-md border bg-background px-3 py-2 text-sm"
              bind:value={settings.entry_locking_mode}
            >
              <option value="lease_takeover">Lease + takeover</option>
              <option value="soft_warning">Soft warning</option>
              <option value="hard_lock">Hard lock</option>
            </select>
          </div>
          <div class="grid gap-3 sm:grid-cols-2">
            <label class="space-y-1 text-sm">
              <span class="font-medium">Lease timeout</span>
              <input
                class="w-full rounded-md border bg-background px-3 py-2 text-sm"
                type="number"
                min="30"
                step="30"
                bind:value={settings.lease_timeout_seconds}
              />
            </label>
            <label class="space-y-1 text-sm">
              <span class="font-medium">Idle timeout</span>
              <input
                class="w-full rounded-md border bg-background px-3 py-2 text-sm"
                type="number"
                min="15"
                step="15"
                bind:value={settings.idle_timeout_seconds}
              />
            </label>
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
            <div class="flex items-center gap-1.5">
              <div class="size-2 animate-pulse rounded-full bg-green-500"></div>
              <span class="text-xs text-muted-foreground">Live</span>
            </div>
          </div>
        </Card.Header>
        <Card.Content>
          {#if collaboration.activity.length === 0}
            <p class="text-sm text-muted-foreground">No activity yet for this space.</p>
          {:else}
            <div class="space-y-1">
              {#each collaboration.activity as event}
                <div class="group flex items-start gap-3 rounded-lg px-2 py-2.5 transition-colors hover:bg-muted/50">
                  <div class="mt-0.5 flex size-7 shrink-0 items-center justify-center rounded-full bg-muted">
                    <Pencil class="size-3.5 text-muted-foreground" />
                  </div>
                  <div class="min-w-0 flex-1">
                    <p class="text-sm">
                      <span class="font-medium">{event.user}</span>
                      {" "}{event.action}{" "}
                      {#if event.target}
                        {#if event.target_path}
                          <button
                            class="font-medium text-primary hover:underline"
                            onclick={() => navigate(event.target_path!)}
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
          {/if}
        </Card.Content>
      </Card.Root>
    </div>
  </div>
</div>

<AlertDialog.Root bind:open={showTakeoverDialog}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>Take over editing?</AlertDialog.Title>
      <AlertDialog.Description>
        Another editor currently holds this entry lease. Taking over will force their editor into a stale state and stop further autosaves until they reload.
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
