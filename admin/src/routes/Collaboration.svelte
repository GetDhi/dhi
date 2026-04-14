<script lang="ts">
  import { spacesApi, type CollectionEditorSettings } from "$lib/api/spaces";
  import { app } from "$lib/stores/app.svelte";
  import { collaboration } from "$lib/stores/collaboration.svelte";
  import {
    collaborationApi,
    type DocumentRealtimeSummary,
    type DocumentStateSummary,
    type DocumentSessionStateNotice,
    type PresenceUser,
  } from "$lib/api/collaboration";
  import {
    collaborationActivityCounts,
    collaborationActivityLabel,
    collaborationActivityMode,
    collaborationEntryHref,
    leadCollaborator,
    type CollaborationActivityMode,
  } from "$lib/collaboration/presence";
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
    Search,
    ArrowUpRight,
    FolderLock,
  } from "@lucide/svelte";

  type CollectionLockingPolicy = CollectionEditorSettings["locking_policy"];
  type EffectiveLockingMode = "lease_takeover" | "soft_warning" | "hard_lock";
  type SessionFilter = "all" | CollaborationActivityMode | "shared";
  type PresenceFilter = "all" | CollaborationActivityMode;

  function initialSessionFilter(): SessionFilter {
    if (typeof window === "undefined") return "all";
    const value = (new URLSearchParams(window.location.search).get("session_filter") ?? "").trim().toLowerCase();
    if (value === "review" || value === "compare" || value === "source" || value === "write" || value === "entry" || value === "shared") {
      return value;
    }
    return "all";
  }

  let loading = $state(true);
  let savingSettings = $state(false);
  let savingCollection = $state<string | null>(null);
  let showTakeoverDialog = $state(false);
  let takeoverTarget = $state<string | null>(null);
  let collectionSearch = $state("");
  let collectionFilter = $state<"all" | "overrides" | "active">("all");
  let presenceFilter = $state<PresenceFilter>("all");
  let sessionFilter = $state<SessionFilter>(initialSessionFilter());
  let sessionCollectionFilter = $state(
    typeof window === "undefined" ? "" : (new URLSearchParams(window.location.search).get("session_collection") ?? "").trim(),
  );
  let collectionDraftPolicies = $state<Record<string, CollectionLockingPolicy>>({});
  let documentStateSummary = $state<DocumentStateSummary>({
    persisted_count: 0,
    collections: [],
    recent: [],
  });
  let documentRealtimeSummary = $state<DocumentRealtimeSummary>({
    active_count: 0,
    healthy_count: 0,
    pending_count: 0,
    stale_count: 0,
    degraded_count: 0,
    sessions: [],
  });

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

  $effect(() => {
    if (!app.currentSpace) return;
    collectionDraftPolicies = Object.fromEntries(
      app.collections.map((collection) => [
        collection.name,
        collection.settings.editor.locking_policy ?? "inherit",
      ]),
    );
  });

  let canManageCollections = $derived(Boolean(app.currentSpace?.capabilities?.manage_collections));
  let canOverrideLocks = $derived(Boolean(app.currentSpace?.capabilities?.override_locks));
  let presenceSummaryCards = $derived.by(() => {
    const users = collaboration.users;
    return [
      {
        key: "all" as const,
        label: "Everyone",
        description: "All active people in this space",
        count: users.length,
      },
      {
        key: "review" as const,
        label: "Reviewing",
        description: "People reviewing fields or threads",
        count: users.filter((user) => collaborationActivityMode(user) === "review").length,
      },
      {
        key: "compare" as const,
        label: "Comparing",
        description: "People actively comparing drafts",
        count: users.filter((user) => collaborationActivityMode(user) === "compare").length,
      },
      {
        key: "source" as const,
        label: "Source",
        description: "People editing in source mode",
        count: users.filter((user) => collaborationActivityMode(user) === "source").length,
      },
      {
        key: "write" as const,
        label: "Writing",
        description: "People actively writing in documents",
        count: users.filter((user) => collaborationActivityMode(user) === "write").length,
      },
    ];
  });
  let visiblePresenceUsers = $derived.by(() =>
    collaboration.users.filter((user) => presenceFilter === "all" || collaborationActivityMode(user) === presenceFilter),
  );

  function collectionLabel(name: string): string {
    return app.collections.find((collection) => collection.name === name)?.label ?? name;
  }

  function fieldLabel(collectionName: string | undefined, fieldName: string | undefined): string {
    if (!collectionName || !fieldName) return fieldName ?? "Document";
    const collection = app.collections.find((item) => item.name === collectionName);
    return collection?.schema?.fields?.find((field) => field.name === fieldName)?.label ?? fieldName;
  }

  function localeLabel(locale?: string): string {
    if (!locale?.trim()) return "Shared";
    const localized = app.currentSpace?.site?.localization?.locales?.find((item) => item.code === locale);
    return localized?.label ?? locale.toUpperCase();
  }

  function documentPresenceLabel(user: (typeof collaboration.users)[number]): string {
    const labels = [
      fieldLabel(user.collection, user.field_name),
      localeLabel(user.locale),
    ].filter(Boolean);
    return labels.join(" · ");
  }

  function openSharedDraftNotice(notice: DocumentSessionStateNotice) {
    const params = new URLSearchParams();
    params.set("collab_field", notice.field_name);
    navigate(`/content/${notice.collection_name}/${notice.entry_id}?${params.toString()}`);
  }

  function realtimeSessionHealth(sessionKey: string) {
    return documentRealtimeSummary.sessions.find((session) => session.session_key === sessionKey) ?? null;
  }

  function realtimeHealthTone(status?: string) {
    switch (status) {
      case "healthy":
        return "default";
      case "pending":
        return "outline";
      case "stale":
      case "degraded":
        return "secondary";
      default:
        return "outline";
    }
  }

  function realtimeHealthLabel(status?: string) {
    switch (status) {
      case "healthy":
        return "Healthy";
      case "pending":
        return "Pending checkpoint";
      case "stale":
        return "Stale checkpoint";
      case "degraded":
        return "Degraded";
      default:
        return "Unknown";
    }
  }

  function openDocumentSession(session: {
    collection: string;
    entryId: string;
    leadUser: PresenceUser | null;
    users: PresenceUser[];
  }) {
    if (!session.collection || !session.entryId) return;
    navigate(collaborationEntryHref(session.collection, session.entryId, session.leadUser));
  }

  function lockingModeLabel(mode: EffectiveLockingMode): string {
    switch (mode) {
      case "soft_warning":
        return "Soft warning";
      case "hard_lock":
        return "Hard lock";
      default:
        return "Lease + takeover";
    }
  }

  function lockingPolicyLabel(mode: CollectionLockingPolicy): string {
    return mode === "inherit" ? "Inherit space" : lockingModeLabel(mode);
  }

  function lockingTone(mode: EffectiveLockingMode): string {
    switch (mode) {
      case "soft_warning":
        return "border-emerald-200 bg-emerald-50 text-emerald-700 dark:border-emerald-900/60 dark:bg-emerald-950/20 dark:text-emerald-300";
      case "hard_lock":
        return "border-rose-200 bg-rose-50 text-rose-700 dark:border-rose-900/60 dark:bg-rose-950/20 dark:text-rose-300";
      default:
        return "border-amber-200 bg-amber-50 text-amber-700 dark:border-amber-900/60 dark:bg-amber-950/20 dark:text-amber-300";
    }
  }

  function effectiveCollectionMode(policy: CollectionLockingPolicy): EffectiveLockingMode {
    return policy === "inherit" ? settings.entry_locking_mode : policy;
  }

  function hasUnsavedCollectionPolicy(collectionName: string): boolean {
    const collection = app.collections.find((item) => item.name === collectionName);
    if (!collection) return false;
    return (
      (collectionDraftPolicies[collectionName] ?? "inherit")
      !== (collection.settings.editor.locking_policy ?? "inherit")
    );
  }

  let collectionRows = $derived.by(() => {
    const query = collectionSearch.trim().toLowerCase();
    return app.collections
      .map((collection) => {
        const configuredMode = collectionDraftPolicies[collection.name]
          ?? collection.settings.editor.locking_policy
          ?? "inherit";
        const effectiveMode = effectiveCollectionMode(configuredMode);
        const leases = collaboration.leases.filter((lease) => lease.collection_name === collection.name);
        const activeEditors = new Set(leases.map((lease) => lease.user_id)).size;
        return {
          collection,
          configuredMode,
          effectiveMode,
          leases,
          activeEditors,
          hasOverride: configuredMode !== "inherit",
          hasUnsavedChanges: hasUnsavedCollectionPolicy(collection.name),
        };
      })
      .filter((row) => {
        if (collectionFilter === "overrides" && !row.hasOverride && !row.hasUnsavedChanges) return false;
        if (collectionFilter === "active" && row.leases.length === 0) return false;
        if (!query) return true;
        const target = `${row.collection.label} ${row.collection.name} ${row.collection.settings.editor.workflow_profile}`.toLowerCase();
        return target.includes(query);
      })
      .sort((a, b) => {
        if (b.leases.length !== a.leases.length) return b.leases.length - a.leases.length;
        if (a.effectiveMode !== b.effectiveMode) {
          const weight = { hard_lock: 3, lease_takeover: 2, soft_warning: 1 };
          return weight[b.effectiveMode] - weight[a.effectiveMode];
        }
        return a.collection.label.localeCompare(b.collection.label);
      });
  });

  let collectionOverview = $derived.by(() => {
    const rows = app.collections.map((collection) => {
      const configuredMode = collectionDraftPolicies[collection.name]
        ?? collection.settings.editor.locking_policy
        ?? "inherit";
      const effectiveMode = effectiveCollectionMode(configuredMode);
      return {
        configuredMode,
        effectiveMode,
        leaseCount: collaboration.leases.filter((lease) => lease.collection_name === collection.name).length,
      };
    });
    return {
      overrides: rows.filter((row) => row.configuredMode !== "inherit").length,
      inheriting: rows.filter((row) => row.configuredMode === "inherit").length,
      hardLockCollections: rows.filter((row) => row.effectiveMode === "hard_lock").length,
      softWarningCollections: rows.filter((row) => row.effectiveMode === "soft_warning").length,
      activeCollections: rows.filter((row) => row.leaseCount > 0).length,
    };
  });

  let activeDocumentSessions = $derived.by(() => {
    return collaboration.documentSessions.map((session) => ({
      key: session.key,
      collection: session.collection ?? "",
      collectionLabel: collectionLabel(session.collection ?? ""),
      entryId: session.entry_id ?? "",
      entryLabel: session.entry_label || "Entry",
      fieldLabel: fieldLabel(session.collection, session.field_name),
      localeLabel: localeLabel(session.locale),
      users: session.users,
      lastSeen: session.last_seen,
      leadUser: leadCollaborator(session.users),
      mode: collaborationActivityMode(leadCollaborator(session.users) ?? session.users[0]),
      isShared: session.shared || session.users.length > 1,
      health: realtimeSessionHealth(session.key),
    }));
  });

  let sessionSummaryCards = $derived.by(() => {
    const sessions = activeDocumentSessions;
    return [
      {
        key: "all" as const,
        label: "All sessions",
        description: "Every active document session in the space",
        count: sessions.length,
      },
      {
        key: "review" as const,
        label: "Review sessions",
        description: "People actively reviewing fields or threads",
        count: sessions.filter((session) => session.mode === "review").length,
      },
      {
        key: "compare" as const,
        label: "Compare sessions",
        description: "Reviewers actively comparing draft changes",
        count: sessions.filter((session) => session.mode === "compare").length,
      },
      {
        key: "source" as const,
        label: "Source sessions",
        description: "Editors working in source mode",
        count: sessions.filter((session) => session.mode === "source").length,
      },
      {
        key: "shared" as const,
        label: "Shared sessions",
        description: "Document sessions with more than one active collaborator",
        count: sessions.filter((session) => session.isShared).length,
      },
    ];
  });

  let realtimeHealthCards = $derived.by(() => [
    {
      label: "Healthy",
      description: "Sessions with fresh CRDT checkpoints",
      count: documentRealtimeSummary.healthy_count,
    },
    {
      label: "Pending",
      description: "Active sessions waiting for their first checkpoint",
      count: documentRealtimeSummary.pending_count,
    },
    {
      label: "Stale",
      description: "Sessions whose checkpoints are aging while people are still active",
      count: documentRealtimeSummary.stale_count,
    },
    {
      label: "Degraded",
      description: "Sessions whose checkpoint freshness suggests fallback recovery may be safer",
      count: documentRealtimeSummary.degraded_count,
    },
  ]);

  let visibleDocumentSessions = $derived.by(() =>
    activeDocumentSessions.filter((session) => {
      if (sessionCollectionFilter && session.collection !== sessionCollectionFilter) return false;
      if (sessionFilter === "shared") return session.isShared;
      if (sessionFilter !== "all" && session.mode !== sessionFilter) return false;
      return true;
    }),
  );
  let documentStateCards = $derived.by(() => [
    {
      label: "Persisted drafts",
      description: "Collaborative draft states currently saved across visible collections",
      count: documentStateSummary.persisted_count,
    },
    {
      label: "Collections with drafts",
      description: "Collections that currently have at least one persisted collaborative draft",
      count: documentStateSummary.collections.length,
    },
    {
      label: "Recent draft updates",
      description: "Latest shared-draft changes observed across the space",
      count: documentStateSummary.recent.length,
    },
  ]);

  async function loadSnapshot() {
    if (!app.currentSpace) return;
    loading = true;
    try {
      const { snapshot } = await collaborationApi.snapshot(app.currentSpace.slug);
      collaboration.hydrate(snapshot.users, snapshot.document_sessions ?? [], snapshot.leases, snapshot.activity);
      settings = { ...snapshot.settings };
      documentStateSummary = {
        persisted_count: snapshot.document_states?.persisted_count ?? 0,
        collections: snapshot.document_states?.collections ?? [],
        recent: snapshot.document_states?.recent ?? [],
      };
      documentRealtimeSummary = {
        active_count: snapshot.document_realtime?.active_count ?? 0,
        healthy_count: snapshot.document_realtime?.healthy_count ?? 0,
        pending_count: snapshot.document_realtime?.pending_count ?? 0,
        stale_count: snapshot.document_realtime?.stale_count ?? 0,
        degraded_count: snapshot.document_realtime?.degraded_count ?? 0,
        sessions: snapshot.document_realtime?.sessions ?? [],
      };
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
    if (!canOverrideLocks) return;
    takeoverTarget = entryId;
    showTakeoverDialog = true;
  }

  async function saveCollectionLockingPolicy(collectionName: string) {
    if (!app.currentSpace) return;
    const collection = app.collections.find((item) => item.name === collectionName);
    if (!collection) return;
    const lockingPolicy = collectionDraftPolicies[collectionName] ?? "inherit";
    savingCollection = collectionName;
    try {
      await spacesApi.updateCollection(app.currentSpace.slug, collection.name, {
        label: collection.label,
        schema: collection.schema,
        settings: {
          ...collection.settings,
          editor: {
            ...collection.settings.editor,
            locking_policy: lockingPolicy,
          },
        },
      });
      await app.loadCollections();
      await loadSnapshot();
      toast.success(`Saved locking policy for ${collection.label}`);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to save collection locking policy");
    } finally {
      savingCollection = null;
    }
  }

  async function confirmTakeover() {
    if (!canOverrideLocks) {
      toast.error("Lock override access is required to take over editing");
      return;
    }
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
            <Badge variant="secondary" class="text-[10px]">{visiblePresenceUsers.length}</Badge>
          </div>
        </Card.Header>
        <Card.Content class="space-y-3">
          <div class="grid gap-2 sm:grid-cols-2">
            {#each presenceSummaryCards as card}
              <button
                class="rounded-lg border bg-muted/20 px-3 py-3 text-left transition-colors hover:bg-muted/40 {presenceFilter === card.key ? 'border-primary bg-primary/5' : ''}"
                onclick={() => (presenceFilter = card.key)}
              >
                <div class="flex items-start justify-between gap-3">
                  <div>
                    <p class="text-sm font-medium text-foreground">{card.label}</p>
                    <p class="mt-1 text-[11px] leading-5 text-muted-foreground">{card.description}</p>
                  </div>
                  <Badge variant={presenceFilter === card.key ? "default" : "outline"}>{card.count}</Badge>
                </div>
              </button>
            {/each}
          </div>
          {#if visiblePresenceUsers.length === 0}
            <p class="text-xs text-muted-foreground">No one else is active in this space right now.</p>
          {:else}
            {#each visiblePresenceUsers as user}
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
                  {#if user.document_session}
                    <div class="mt-1 flex flex-wrap items-center gap-1">
                      <Badge variant="secondary" class="text-[10px]">{collaborationActivityLabel(user)}</Badge>
                      <Badge variant="outline" class="text-[10px]">{documentPresenceLabel(user)}</Badge>
                      <Badge variant="secondary" class="text-[10px]">{collectionLabel(user.collection ?? "")}</Badge>
                      {#if user.thread_id}
                        <Badge variant="outline" class="text-[10px]">Focused thread</Badge>
                      {/if}
                    </div>
                  {/if}
                </div>
                <span class="text-[10px] text-muted-foreground">{timeAgo(user.last_seen)}</span>
              </div>
            {/each}
          {/if}
        </Card.Content>
      </Card.Root>

      <Card.Root>
        <Card.Header class="pb-3">
          <div class="flex items-center justify-between">
            <Card.Title class="text-sm">
              <div class="flex items-center gap-2">
                <Pencil class="size-4" />
                Active Document Sessions
              </div>
            </Card.Title>
            <Badge variant="secondary" class="text-[10px]">{visibleDocumentSessions.length}</Badge>
          </div>
        </Card.Header>
        <Card.Content class="space-y-3">
          <div class="grid gap-2 sm:grid-cols-2 xl:grid-cols-3">
            {#each sessionSummaryCards as card}
              <button
                class="rounded-lg border bg-muted/20 px-3 py-3 text-left transition-colors hover:bg-muted/40 {sessionFilter === card.key ? 'border-primary bg-primary/5' : ''}"
                onclick={() => (sessionFilter = card.key)}
              >
                <div class="flex items-start justify-between gap-3">
                  <div>
                    <p class="text-sm font-medium text-foreground">{card.label}</p>
                    <p class="mt-1 text-[11px] leading-5 text-muted-foreground">{card.description}</p>
                  </div>
                  <Badge variant={sessionFilter === card.key ? "default" : "outline"}>{card.count}</Badge>
                </div>
              </button>
            {/each}
          </div>
          <div class="grid gap-2 sm:grid-cols-2 xl:grid-cols-4">
            {#each realtimeHealthCards as card}
              <div class="rounded-lg border bg-muted/20 px-3 py-3">
                <div class="flex items-start justify-between gap-3">
                  <div>
                    <p class="text-sm font-medium text-foreground">{card.label}</p>
                    <p class="mt-1 text-[11px] leading-5 text-muted-foreground">{card.description}</p>
                  </div>
                  <Badge variant="outline">{card.count}</Badge>
                </div>
              </div>
            {/each}
          </div>
          {#if sessionCollectionFilter}
            <div class="flex flex-wrap items-center gap-2 rounded-lg border bg-muted/20 px-3 py-2 text-[11px] text-muted-foreground">
              <Badge variant="secondary">Collection focus</Badge>
              <span>Showing document sessions for <span class="font-medium text-foreground">{collectionLabel(sessionCollectionFilter)}</span>.</span>
              <Button variant="ghost" size="sm" class="h-7 px-2 text-xs" onclick={() => (sessionCollectionFilter = "")}>
                Clear
              </Button>
            </div>
          {/if}
          {#if visibleDocumentSessions.length === 0}
            <p class="text-xs text-muted-foreground">No one is actively inside a document field right now.</p>
          {:else}
            {#each visibleDocumentSessions.slice(0, 8) as session}
              <div class="rounded-lg border px-3 py-3">
                <div class="flex flex-wrap items-center justify-between gap-2">
                  <div>
                    <div class="flex flex-wrap items-center gap-2">
                      <p class="text-sm font-medium text-foreground">{session.fieldLabel}</p>
                      <Badge variant="secondary" class="text-[10px]">{collaborationActivityLabel(session.leadUser ?? session.users[0])}</Badge>
                      {#if session.health}
                        <Badge variant={realtimeHealthTone(session.health.health_status)} class="text-[10px]">
                          {realtimeHealthLabel(session.health.health_status)}
                        </Badge>
                      {/if}
                      {#if session.isShared}
                        <Badge variant="outline" class="text-[10px]">Shared</Badge>
                      {/if}
                    </div>
                    <p class="text-[11px] text-muted-foreground">{session.collectionLabel} · {session.localeLabel}</p>
                  </div>
                  <div class="flex items-center gap-2">
                    <Badge variant="outline">{session.users.length} active</Badge>
                    <Button
                      variant="outline"
                      size="sm"
                      class="text-xs"
                      onclick={() => openDocumentSession(session)}
                    >
                      <ArrowUpRight class="mr-1 size-3" />
                      Open
                    </Button>
                  </div>
                </div>
                <p class="mt-2 line-clamp-2 text-[11px] text-muted-foreground">{session.entryLabel}</p>
                {#if session.health?.health_message}
                  <p class="mt-2 text-[11px] leading-5 text-muted-foreground">
                    {session.health.health_message}
                  </p>
                {/if}
                <div class="mt-3 flex flex-wrap items-center gap-2">
                  {#if session.health?.checkpoint_updated_at}
                    <Badge variant="outline" class="text-[10px]">
                      Checkpoint {session.health.checkpoint_last_seq ?? 0}
                    </Badge>
                  {/if}
                  {#each session.users.slice(0, 4) as user}
                    <div class="flex items-center gap-2 rounded-full border bg-muted/30 px-2.5 py-1 text-[11px]">
                      <Avatar.Root class="size-5">
                        <Avatar.Fallback class="text-[10px]">
                          {user.name.charAt(0).toUpperCase()}
                        </Avatar.Fallback>
                      </Avatar.Root>
                      <span class="font-medium text-foreground">{user.name}</span>
                      <span>{collaborationActivityLabel(user)}</span>
                    </div>
                  {/each}
                  {#if session.users.length > 4}
                    <Badge variant="outline" class="text-[10px]">+{session.users.length - 4} more</Badge>
                  {/if}
                </div>
              </div>
            {/each}
          {/if}
        </Card.Content>
      </Card.Root>

      <Card.Root>
        <Card.Header class="pb-3">
          <div class="flex items-center justify-between">
            <Card.Title class="text-sm">
              <div class="flex items-center gap-2">
                <RefreshCw class="size-4" />
                Shared Draft States
              </div>
            </Card.Title>
            <Badge variant="secondary" class="text-[10px]">{documentStateSummary.persisted_count}</Badge>
          </div>
        </Card.Header>
        <Card.Content class="space-y-3">
          <div class="grid gap-2 sm:grid-cols-2 xl:grid-cols-3">
            {#each documentStateCards as card}
              <div class="rounded-lg border bg-muted/20 px-3 py-3">
                <div class="flex items-start justify-between gap-3">
                  <div>
                    <p class="text-sm font-medium text-foreground">{card.label}</p>
                    <p class="mt-1 text-[11px] leading-5 text-muted-foreground">{card.description}</p>
                  </div>
                  <Badge variant="outline">{card.count}</Badge>
                </div>
              </div>
            {/each}
          </div>
          {#if documentStateSummary.collections.length > 0}
            <div class="flex flex-wrap items-center gap-2">
              {#each documentStateSummary.collections.slice(0, 6) as row}
                <Badge variant="secondary" class="text-[10px]">
                  {collectionLabel(row.collection_name)} · {row.count}
                </Badge>
              {/each}
              {#if documentStateSummary.collections.length > 6}
                <Badge variant="outline" class="text-[10px]">
                  +{documentStateSummary.collections.length - 6} more collections
                </Badge>
              {/if}
            </div>
          {/if}
          {#if documentStateSummary.recent.length === 0}
            <p class="text-xs text-muted-foreground">No persisted collaborative draft states are currently stored.</p>
          {:else}
            {#each documentStateSummary.recent.slice(0, 8) as notice}
              <div class="rounded-lg border px-3 py-3">
                <div class="flex flex-wrap items-center justify-between gap-2">
                  <div>
                    <div class="flex flex-wrap items-center gap-2">
                      <p class="text-sm font-medium text-foreground">{fieldLabel(notice.collection_name, notice.field_name)}</p>
                      <Badge variant="secondary" class="text-[10px]">{collectionLabel(notice.collection_name)}</Badge>
                      <Badge variant="outline" class="text-[10px]">{localeLabel(notice.locale)}</Badge>
                      <Badge variant="outline" class="text-[10px]">v{notice.version}</Badge>
                    </div>
                    <p class="mt-1 text-[11px] text-muted-foreground">
                      {notice.updated_by_name?.trim() || "A collaborator"} updated this shared draft {timeAgo(notice.updated_at)}.
                    </p>
                  </div>
                  <Button variant="outline" size="sm" class="text-xs" onclick={() => openSharedDraftNotice(notice)}>
                    <ArrowUpRight class="mr-1 size-3" />
                    Open
                  </Button>
                </div>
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
                  {#if canOverrideLocks}
                    <Button
                      variant="outline"
                      size="sm"
                      class="text-xs"
                      onclick={() => requestTakeover(lease.entry_id)}
                    >
                      <Unlock class="mr-1 size-3" />
                      Take over
                    </Button>
                  {/if}
                </div>
              </div>
            {/each}
            {#if !canOverrideLocks}
              <p class="text-[11px] text-muted-foreground">
                Your role can monitor active locks here, but only roles with lock override access can force takeovers.
              </p>
            {/if}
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

  <Card.Root>
    <Card.Header class="space-y-4">
      <div class="flex flex-col gap-3 lg:flex-row lg:items-start lg:justify-between">
        <div>
          <Card.Title>
            <div class="flex items-center gap-2">
              <FolderLock class="size-4" />
              Collection Locking Policies
            </div>
          </Card.Title>
          <Card.Description>
            Review effective locking across collections, override space defaults where needed, and spot active editing pressure.
          </Card.Description>
        </div>
        <div class="grid gap-2 sm:grid-cols-2 xl:grid-cols-5">
          <div class="rounded-lg border bg-muted/30 px-3 py-2">
            <p class="text-[11px] font-medium uppercase tracking-wide text-muted-foreground">Space default</p>
            <p class="mt-1 text-sm font-semibold">{lockingModeLabel(settings.entry_locking_mode)}</p>
          </div>
          <div class="rounded-lg border bg-muted/30 px-3 py-2">
            <p class="text-[11px] font-medium uppercase tracking-wide text-muted-foreground">Overrides</p>
            <p class="mt-1 text-sm font-semibold">{collectionOverview.overrides}</p>
          </div>
          <div class="rounded-lg border bg-muted/30 px-3 py-2">
            <p class="text-[11px] font-medium uppercase tracking-wide text-muted-foreground">Hard lock</p>
            <p class="mt-1 text-sm font-semibold">{collectionOverview.hardLockCollections}</p>
          </div>
          <div class="rounded-lg border bg-muted/30 px-3 py-2">
            <p class="text-[11px] font-medium uppercase tracking-wide text-muted-foreground">Soft warning</p>
            <p class="mt-1 text-sm font-semibold">{collectionOverview.softWarningCollections}</p>
          </div>
          <div class="rounded-lg border bg-muted/30 px-3 py-2">
            <p class="text-[11px] font-medium uppercase tracking-wide text-muted-foreground">Active now</p>
            <p class="mt-1 text-sm font-semibold">{collectionOverview.activeCollections}</p>
          </div>
        </div>
      </div>

      <div class="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
        <div class="relative max-w-md flex-1">
          <Search class="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
          <input
            class="w-full rounded-md border bg-background py-2 pl-9 pr-3 text-sm"
            placeholder="Search collections, profiles, or locking posture"
            bind:value={collectionSearch}
          />
        </div>
        <div class="flex flex-wrap items-center gap-2">
          <Button
            variant={collectionFilter === "all" ? "default" : "outline"}
            size="sm"
            onclick={() => (collectionFilter = "all")}
          >
            All collections
          </Button>
          <Button
            variant={collectionFilter === "overrides" ? "default" : "outline"}
            size="sm"
            onclick={() => (collectionFilter = "overrides")}
          >
            Overrides
          </Button>
          <Button
            variant={collectionFilter === "active" ? "default" : "outline"}
            size="sm"
            onclick={() => (collectionFilter = "active")}
          >
            Active edits
          </Button>
        </div>
      </div>
    </Card.Header>
    <Card.Content class="space-y-4">
      {#if collectionRows.length === 0}
        <div class="rounded-lg border border-dashed px-4 py-10 text-center">
          <p class="text-sm font-medium">No matching collections</p>
          <p class="mt-1 text-xs text-muted-foreground">
            Try clearing the search or filter to see the full collaboration posture for this space.
          </p>
        </div>
      {:else}
        <div class="space-y-3">
          {#each collectionRows as row}
            <div class="rounded-xl border p-4">
              <div class="flex flex-col gap-4 xl:flex-row xl:items-start xl:justify-between">
                <div class="min-w-0 flex-1 space-y-3">
                  <div class="flex flex-wrap items-center gap-2">
                    <h3 class="text-sm font-semibold">{row.collection.label}</h3>
                    <Badge variant="outline" class="text-[10px] uppercase tracking-wide">
                      {row.collection.name}
                    </Badge>
                    <Badge variant="secondary" class="text-[10px] uppercase tracking-wide">
                      {row.collection.settings.editor.workflow_profile}
                    </Badge>
                    {#if row.hasUnsavedChanges}
                      <Badge class="text-[10px] uppercase tracking-wide">Unsaved</Badge>
                    {/if}
                  </div>

                  <div class="flex flex-wrap gap-2">
                    <div class={`inline-flex items-center gap-2 rounded-full border px-3 py-1 text-xs font-medium ${lockingTone(row.effectiveMode)}`}>
                      <Lock class="size-3.5" />
                      Effective: {lockingModeLabel(row.effectiveMode)}
                    </div>
                    <Badge variant="outline" class="text-xs">
                      Configured: {lockingPolicyLabel(row.configuredMode)}
                    </Badge>
                    <Badge variant="outline" class="text-xs">
                      {row.leases.length} active lock{row.leases.length === 1 ? "" : "s"}
                    </Badge>
                    <Badge variant="outline" class="text-xs">
                      {row.activeEditors} active editor{row.activeEditors === 1 ? "" : "s"}
                    </Badge>
                  </div>

                  <div class="grid gap-2 text-xs text-muted-foreground lg:grid-cols-3">
                    <p>
                      <span class="font-medium text-foreground">Workspace:</span>
                      {" "}{row.collection.settings.editor.default_workspace}
                    </p>
                    <p>
                      <span class="font-medium text-foreground">Review:</span>
                      {" "}{row.collection.settings.editor.review_policy}
                    </p>
                    <p>
                      <span class="font-medium text-foreground">Contribution:</span>
                      {" "}{row.collection.settings.editor.contribution_mode}
                    </p>
                  </div>

                  {#if row.leases.length > 0}
                    <div class="rounded-lg border bg-muted/20 p-3">
                      <p class="mb-2 text-xs font-medium text-foreground">Active editing pressure</p>
                      <div class="space-y-2">
                        {#each row.leases.slice(0, 3) as lease}
                          <div class="flex items-center justify-between gap-3 text-xs">
                            <div class="min-w-0">
                              <p class="truncate font-medium text-foreground">{lease.entry_title}</p>
                              <p class="truncate text-muted-foreground">
                                {lease.user_name} · {timeAgo(lease.renewed_at)}
                              </p>
                            </div>
                            <div class="flex items-center gap-1">
                              <Button
                                variant="ghost"
                                size="sm"
                                class="h-7 px-2 text-xs"
                                onclick={() => navigate(`/content/${lease.collection_name}/${lease.entry_id}`)}
                              >
                                Open
                              </Button>
                              {#if canOverrideLocks}
                                <Button
                                  variant="ghost"
                                  size="sm"
                                  class="h-7 px-2 text-xs"
                                  onclick={() => requestTakeover(lease.entry_id)}
                                >
                                  Take over
                                </Button>
                              {/if}
                            </div>
                          </div>
                        {/each}
                        {#if row.leases.length > 3}
                          <p class="text-[11px] text-muted-foreground">
                            +{row.leases.length - 3} more active lock{row.leases.length - 3 === 1 ? "" : "s"}
                          </p>
                        {/if}
                      </div>
                    </div>
                  {:else if row.effectiveMode === "hard_lock"}
                    <p class="text-xs text-muted-foreground">
                      Hard lock is enabled for this collection. Only one editor can actively control an entry at a time.
                    </p>
                  {:else if row.effectiveMode === "soft_warning"}
                    <p class="text-xs text-muted-foreground">
                      Soft warning is active here. Editors can work in parallel, with presence used as the primary coordination signal.
                    </p>
                  {/if}
                </div>

                <div class="w-full xl:w-[20rem]">
                  <div class="rounded-lg border bg-muted/20 p-3">
                    <div class="space-y-3">
                      <label class="space-y-1 text-sm">
                        <span class="font-medium">Collection locking policy</span>
                        <select
                          class="w-full rounded-md border bg-background px-3 py-2 text-sm"
                          bind:value={collectionDraftPolicies[row.collection.name]}
                          disabled={!canManageCollections || savingCollection === row.collection.name}
                        >
                          <option value="inherit">Inherit space default ({lockingModeLabel(settings.entry_locking_mode)})</option>
                          <option value="lease_takeover">Lease + takeover</option>
                          <option value="soft_warning">Soft warning</option>
                          <option value="hard_lock">Hard lock</option>
                        </select>
                      </label>
                      <p class="text-xs text-muted-foreground">
                        Use overrides for collections that need stricter or lighter coordination than the rest of the space.
                      </p>
                      <div class="flex flex-wrap gap-2">
                        <Button
                          size="sm"
                          class="flex-1"
                          disabled={!canManageCollections || savingCollection === row.collection.name || !row.hasUnsavedChanges}
                          onclick={() => saveCollectionLockingPolicy(row.collection.name)}
                        >
                          {#if savingCollection === row.collection.name}
                            <Loader2 class="mr-2 size-3 animate-spin" />
                          {/if}
                          Save policy
                        </Button>
                        <Button
                          variant="outline"
                          size="sm"
                          onclick={() => navigate(`/settings/collections/${row.collection.name}`)}
                        >
                          <Settings class="mr-1 size-3.5" />
                          Configure
                        </Button>
                        <Button
                          variant="outline"
                          size="sm"
                          onclick={() => navigate(`/content/${row.collection.name}`)}
                        >
                          <ArrowUpRight class="mr-1 size-3.5" />
                          Open content
                        </Button>
                      </div>
                    {#if !canManageCollections}
                      <p class="text-[11px] text-muted-foreground">
                        You can review effective locking here, but only collection managers can change overrides.
                      </p>
                    {/if}
                    {#if !canOverrideLocks}
                      <p class="text-[11px] text-muted-foreground">
                        Takeover actions stay hidden until your role is granted lock override access.
                      </p>
                    {/if}
                  </div>
                </div>
              </div>
              </div>
            </div>
          {/each}
        </div>
      {/if}
    </Card.Content>
  </Card.Root>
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
      <AlertDialog.Action onclick={confirmTakeover} disabled={!canOverrideLocks}>
        Take over
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>
