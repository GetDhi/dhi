<script lang="ts">
  import { formatTime as regionalFormatTime } from "$lib/regional/index.svelte";
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import { Separator } from "$lib/components/ui/separator";
  import * as Card from "$lib/components/ui/card";
  import * as Tabs from "$lib/components/ui/tabs";
  import * as Select from "$lib/components/ui/select";
  import {
    Code,
    Play,
    Copy,
    Terminal,
    Globe,
    Clock,
    CheckCircle,
    XCircle,
    ChevronRight,
    Search,
    Loader2,
    Send,
    Braces,
    FileText,
    Zap,
    Bug,
    Database,
    RefreshCw,
  } from "@lucide/svelte";

  let activeTab = $state("explorer");

  // --- API Explorer ---
  interface ApiEndpoint {
    method: "GET" | "POST" | "PUT" | "PATCH" | "DELETE";
    path: string;
    description: string;
    category: string;
    params?: { name: string; type: string; required: boolean }[];
  }

  const apiEndpoints: ApiEndpoint[] = [
    // Auth
    {
      method: "POST",
      path: "/api/auth/login",
      description: "Authenticate with email and password",
      category: "Auth",
    },
    {
      method: "POST",
      path: "/api/auth/logout",
      description: "End the current session",
      category: "Auth",
    },
    {
      method: "GET",
      path: "/api/auth/me",
      description: "Get current authenticated user",
      category: "Auth",
    },
    {
      method: "PATCH",
      path: "/api/auth/profile",
      description: "Update user profile",
      category: "Auth",
    },
    // Spaces
    { method: "GET", path: "/api/spaces", description: "List all spaces", category: "Spaces" },
    { method: "POST", path: "/api/spaces", description: "Create a new space", category: "Spaces" },
    {
      method: "GET",
      path: "/api/spaces/{space}",
      description: "Get space details",
      category: "Spaces",
      params: [{ name: "space", type: "string", required: true }],
    },
    // Collections
    {
      method: "GET",
      path: "/api/spaces/{space}/collections",
      description: "List collections in a space",
      category: "Collections",
      params: [{ name: "space", type: "string", required: true }],
    },
    {
      method: "POST",
      path: "/api/spaces/{space}/collections",
      description: "Create a collection",
      category: "Collections",
    },
    {
      method: "GET",
      path: "/api/spaces/{space}/collections/{collection}",
      description: "Get collection schema",
      category: "Collections",
    },
    // Content
    {
      method: "GET",
      path: "/api/spaces/{space}/content/{collection}",
      description: "List entries",
      category: "Content",
      params: [
        { name: "page", type: "number", required: false },
        { name: "limit", type: "number", required: false },
        { name: "status", type: "string", required: false },
      ],
    },
    {
      method: "POST",
      path: "/api/spaces/{space}/content/{collection}",
      description: "Create entry",
      category: "Content",
    },
    {
      method: "GET",
      path: "/api/spaces/{space}/content/{collection}/{id}",
      description: "Get entry by ID",
      category: "Content",
    },
    {
      method: "PUT",
      path: "/api/spaces/{space}/content/{collection}/{id}",
      description: "Update entry",
      category: "Content",
    },
    {
      method: "DELETE",
      path: "/api/spaces/{space}/content/{collection}/{id}",
      description: "Delete entry",
      category: "Content",
    },
    // Assets
    {
      method: "GET",
      path: "/api/spaces/{space}/assets",
      description: "List assets",
      category: "Assets",
    },
    {
      method: "POST",
      path: "/api/spaces/{space}/assets",
      description: "Upload asset",
      category: "Assets",
    },
    // Members
    {
      method: "GET",
      path: "/api/spaces/{space}/members",
      description: "List members",
      category: "Members",
    },
    {
      method: "POST",
      path: "/api/spaces/{space}/members",
      description: "Invite member",
      category: "Members",
    },
    // Webhooks
    {
      method: "GET",
      path: "/api/spaces/{space}/webhooks",
      description: "List webhooks",
      category: "Automation",
    },
    {
      method: "POST",
      path: "/api/spaces/{space}/webhooks",
      description: "Create webhook",
      category: "Automation",
    },
  ];

  let explorerSearch = $state("");
  let explorerCategory = $state("");
  let categories = [...new Set(apiEndpoints.map((e) => e.category))];

  let filteredEndpoints = $derived.by(() => {
    let result = apiEndpoints;
    if (explorerCategory) result = result.filter((e) => e.category === explorerCategory);
    if (explorerSearch.trim()) {
      const q = explorerSearch.toLowerCase();
      result = result.filter(
        (e) => e.path.toLowerCase().includes(q) || e.description.toLowerCase().includes(q),
      );
    }
    return result;
  });

  let selectedEndpoint = $state<ApiEndpoint | null>(null);
  let tryItMethod = $state("GET");
  let tryItUrl = $state("");
  let tryItBody = $state("");
  let tryItResponse = $state("");
  let tryItStatus = $state(0);
  let trying = $state(false);

  function selectEndpoint(ep: ApiEndpoint) {
    selectedEndpoint = ep;
    tryItMethod = ep.method;
    const space = app.currentSpace?.slug ?? "my-space";
    tryItUrl = ep.path
      .replace("{space}", space)
      .replace("{collection}", "posts")
      .replace("{id}", "entry-id");
    tryItBody = ep.method === "GET" || ep.method === "DELETE" ? "" : "{\n  \n}";
    tryItResponse = "";
    tryItStatus = 0;
  }

  async function tryEndpoint() {
    trying = true;
    tryItResponse = "";
    try {
      const opts: RequestInit = {
        method: tryItMethod,
        credentials: "include",
        headers: { "Content-Type": "application/json" },
      };
      if (tryItBody && tryItMethod !== "GET" && tryItMethod !== "DELETE") {
        opts.body = tryItBody;
      }
      const res = await fetch(tryItUrl, opts);
      tryItStatus = res.status;
      const text = await res.text();
      try {
        tryItResponse = JSON.stringify(JSON.parse(text), null, 2);
      } catch {
        tryItResponse = text;
      }
    } catch (err) {
      tryItResponse = `Error: ${err instanceof Error ? err.message : "Request failed"}`;
      tryItStatus = 0;
    } finally {
      trying = false;
    }
  }

  function methodColor(method: string): string {
    switch (method) {
      case "GET":
        return "text-green-600 bg-green-500/10";
      case "POST":
        return "text-blue-600 bg-blue-500/10";
      case "PUT":
        return "text-amber-600 bg-amber-500/10";
      case "PATCH":
        return "text-purple-600 bg-purple-500/10";
      case "DELETE":
        return "text-red-600 bg-red-500/10";
      default:
        return "text-muted-foreground bg-muted";
    }
  }

  // --- GraphQL Playground ---
  let graphqlQuery = $state(`query {
  spaces {
    slug
    name
    collections {
      name
      label
      schema {
        fields {
          name
          type
        }
      }
    }
  }
}`);
  let graphqlVariables = $state("{\n  \n}");
  let graphqlResult = $state("");
  let runningGraphql = $state(false);

  async function runGraphql() {
    runningGraphql = true;
    // Prototype: simulate GraphQL response
    await new Promise((r) => setTimeout(r, 600));
    graphqlResult = JSON.stringify(
      {
        data: {
          spaces: [
            {
              slug: app.currentSpace?.slug ?? "demo",
              name: app.currentSpace?.name ?? "Demo Space",
              collections: app.collections.map((c) => ({
                name: c.name,
                label: c.label,
                schema: {
                  fields: (c.schema?.fields ?? []).map((f) => ({ name: f.name, type: f.type })),
                },
              })),
            },
          ],
        },
      },
      null,
      2,
    );
    runningGraphql = false;
  }

  // --- Request Log ---
  interface RequestLog {
    id: string;
    method: string;
    path: string;
    status: number;
    duration: number;
    timestamp: string;
    requestBody?: string;
    responseBody?: string;
  }

  let requestLogs = $state<RequestLog[]>([
    {
      id: "r1",
      method: "GET",
      path: "/api/spaces/demo/collections",
      status: 200,
      duration: 24,
      timestamp: new Date(Date.now() - 5000).toISOString(),
    },
    {
      id: "r2",
      method: "GET",
      path: "/api/spaces/demo/content/posts?page=1&limit=20",
      status: 200,
      duration: 67,
      timestamp: new Date(Date.now() - 12000).toISOString(),
    },
    {
      id: "r3",
      method: "POST",
      path: "/api/spaces/demo/content/posts",
      status: 201,
      duration: 142,
      timestamp: new Date(Date.now() - 30000).toISOString(),
      requestBody: '{"data":{"title":"New Post"}}',
    },
    {
      id: "r4",
      method: "GET",
      path: "/api/spaces/demo/assets?page=1",
      status: 200,
      duration: 35,
      timestamp: new Date(Date.now() - 45000).toISOString(),
    },
    {
      id: "r5",
      method: "DELETE",
      path: "/api/spaces/demo/content/posts/old-entry",
      status: 404,
      duration: 18,
      timestamp: new Date(Date.now() - 60000).toISOString(),
    },
    {
      id: "r6",
      method: "PATCH",
      path: "/api/auth/profile",
      status: 200,
      duration: 89,
      timestamp: new Date(Date.now() - 120000).toISOString(),
    },
  ]);

  let selectedLog = $state<RequestLog | null>(null);

  // --- Debug Panel ---
  interface DebugLog {
    id: string;
    level: "info" | "warn" | "error" | "debug";
    message: string;
    timestamp: string;
    source: string;
  }

  let debugLogs = $state<DebugLog[]>([
    {
      id: "d1",
      level: "info",
      message: "Server started on :8080",
      timestamp: new Date(Date.now() - 3600000).toISOString(),
      source: "server",
    },
    {
      id: "d2",
      level: "info",
      message: "Database connection established",
      timestamp: new Date(Date.now() - 3599000).toISOString(),
      source: "database",
    },
    {
      id: "d3",
      level: "debug",
      message: "Auto-migration applied: 003_add_versions_table",
      timestamp: new Date(Date.now() - 3598000).toISOString(),
      source: "database",
    },
    {
      id: "d4",
      level: "info",
      message: "Session restored for user john@example.com",
      timestamp: new Date(Date.now() - 1800000).toISOString(),
      source: "auth",
    },
    {
      id: "d5",
      level: "warn",
      message: "Slow query detected: SELECT * FROM entries WHERE ... (234ms)",
      timestamp: new Date(Date.now() - 300000).toISOString(),
      source: "database",
    },
    {
      id: "d6",
      level: "error",
      message: "Webhook delivery failed: https://example.com/hook (timeout)",
      timestamp: new Date(Date.now() - 120000).toISOString(),
      source: "webhooks",
    },
    {
      id: "d7",
      level: "info",
      message: "Asset uploaded: hero.jpg (2.4MB)",
      timestamp: new Date(Date.now() - 60000).toISOString(),
      source: "assets",
    },
    {
      id: "d8",
      level: "debug",
      message: "Cache hit for collection schema: posts",
      timestamp: new Date(Date.now() - 30000).toISOString(),
      source: "cache",
    },
  ]);

  let debugFilter = $state("");
  let debugTab = $state<"logs" | "events">("logs");

  let filteredDebugLogs = $derived(
    debugFilter ? debugLogs.filter((l) => l.level === debugFilter) : debugLogs,
  );

  // --- Event Bus Viewer ---
  interface SystemEvent {
    id: string;
    event: string;
    source: string;
    payload: string;
    timestamp: string;
  }

  let systemEvents = $state<SystemEvent[]>([
    {
      id: "ev1",
      event: "entry.created",
      source: "content",
      payload: '{"collection":"posts","entry_id":"abc123","title":"New Post"}',
      timestamp: new Date(Date.now() - 5000).toISOString(),
    },
    {
      id: "ev2",
      event: "webhook.triggered",
      source: "automation",
      payload: '{"webhook_id":"wh1","url":"https://example.com/hook","status":200}',
      timestamp: new Date(Date.now() - 15000).toISOString(),
    },
    {
      id: "ev3",
      event: "entry.updated",
      source: "content",
      payload: '{"collection":"posts","entry_id":"def456","fields_changed":["title","body"]}',
      timestamp: new Date(Date.now() - 30000).toISOString(),
    },
    {
      id: "ev4",
      event: "asset.uploaded",
      source: "assets",
      payload: '{"filename":"hero.jpg","size":245000,"mime":"image/jpeg"}',
      timestamp: new Date(Date.now() - 60000).toISOString(),
    },
    {
      id: "ev5",
      event: "entry.published",
      source: "content",
      payload: '{"collection":"pages","entry_id":"ghi789","slug":"about"}',
      timestamp: new Date(Date.now() - 120000).toISOString(),
    },
    {
      id: "ev6",
      event: "member.invited",
      source: "auth",
      payload: '{"email":"jane@example.com","role":"editor"}',
      timestamp: new Date(Date.now() - 300000).toISOString(),
    },
    {
      id: "ev7",
      event: "flow.executed",
      source: "automation",
      payload: '{"flow_id":"f1","trigger":"entry.published","actions_run":2}',
      timestamp: new Date(Date.now() - 600000).toISOString(),
    },
    {
      id: "ev8",
      event: "entry.deleted",
      source: "content",
      payload: '{"collection":"posts","entry_id":"old1"}',
      timestamp: new Date(Date.now() - 900000).toISOString(),
    },
    {
      id: "ev9",
      event: "webhook.failed",
      source: "automation",
      payload: '{"webhook_id":"wh2","url":"https://broken.com/hook","error":"timeout"}',
      timestamp: new Date(Date.now() - 1200000).toISOString(),
    },
    {
      id: "ev10",
      event: "cache.cleared",
      source: "cache",
      payload: '{"scope":"collections","reason":"schema_update"}',
      timestamp: new Date(Date.now() - 1800000).toISOString(),
    },
  ]);

  let eventFilter = $state("");
  let filteredEvents = $derived(
    eventFilter
      ? systemEvents.filter((e) => e.event.includes(eventFilter) || e.source.includes(eventFilter))
      : systemEvents,
  );
  let expandedEventId = $state<string | null>(null);

  function eventColor(event: string): string {
    if (event.includes("created") || event.includes("published")) return "text-green-600";
    if (event.includes("updated") || event.includes("executed")) return "text-blue-600";
    if (event.includes("deleted") || event.includes("failed")) return "text-red-500";
    if (event.includes("webhook") || event.includes("flow")) return "text-purple-600";
    return "text-muted-foreground";
  }

  function levelColor(level: string) {
    switch (level) {
      case "info":
        return "text-blue-600";
      case "warn":
        return "text-amber-600";
      case "error":
        return "text-red-500";
      case "debug":
        return "text-muted-foreground";
      default:
        return "text-foreground";
    }
  }

  function formatTime(iso: string) {
    return regionalFormatTime(iso, undefined, true);
  }
</script>

<div class="space-y-6">
  <div>
    <h1 class="text-2xl font-semibold tracking-tight">Developer Tools</h1>
    <p class="text-sm text-muted-foreground">
      API explorer, GraphQL playground, and debugging tools
    </p>
  </div>

  <Tabs.Root bind:value={activeTab}>
    <Tabs.List class="admin-sticky-bar">
      <Tabs.Trigger value="explorer">
        <Globe class="mr-1.5 size-4" />
        API Explorer
      </Tabs.Trigger>
      <Tabs.Trigger value="graphql">
        <Braces class="mr-1.5 size-4" />
        GraphQL
      </Tabs.Trigger>
      <Tabs.Trigger value="requests">
        <Send class="mr-1.5 size-4" />
        Request Log
      </Tabs.Trigger>
      <Tabs.Trigger value="debug">
        <Bug class="mr-1.5 size-4" />
        Debug
      </Tabs.Trigger>
    </Tabs.List>

    <!-- API Explorer -->
    <Tabs.Content value="explorer" class="pt-4">
      <div class="grid gap-6 lg:grid-cols-5">
        <!-- Endpoint list -->
        <div class="space-y-3 lg:col-span-2">
          <div class="flex gap-2">
            <div class="relative flex-1">
              <Search
                class="absolute left-2.5 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground"
              />
              <Input
                placeholder="Filter endpoints..."
                class="h-8 pl-8 text-xs"
                bind:value={explorerSearch}
              />
            </div>
          </div>
          <div class="flex flex-wrap gap-1">
            <button
              class="rounded-full px-2 py-0.5 text-[10px] {!explorerCategory
                ? 'bg-primary text-primary-foreground'
                : 'bg-muted text-muted-foreground'}"
              onclick={() => (explorerCategory = "")}
            >
              All
            </button>
            {#each categories as cat}
              <button
                class="rounded-full px-2 py-0.5 text-[10px] {explorerCategory === cat
                  ? 'bg-primary text-primary-foreground'
                  : 'bg-muted text-muted-foreground'}"
                onclick={() => (explorerCategory = cat)}
              >
                {cat}
              </button>
            {/each}
          </div>

          <div class="max-h-[60vh] space-y-1 overflow-y-auto">
            {#each filteredEndpoints as ep}
              <button
                class="flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-left text-sm transition-colors hover:bg-muted/50 {selectedEndpoint?.path ===
                  ep.path && selectedEndpoint?.method === ep.method
                  ? 'bg-accent'
                  : ''}"
                onclick={() => selectEndpoint(ep)}
              >
                <span
                  class="shrink-0 rounded px-1.5 py-0.5 font-mono text-[10px] font-bold {methodColor(
                    ep.method,
                  )}"
                >
                  {ep.method}
                </span>
                <span class="min-w-0 truncate font-mono text-xs">{ep.path}</span>
              </button>
            {/each}
          </div>
        </div>

        <!-- Try it panel -->
        <div class="space-y-4 lg:col-span-3">
          {#if selectedEndpoint}
            <Card.Root>
              <Card.Header class="pb-3">
                <div class="flex items-center gap-2">
                  <Badge class={methodColor(selectedEndpoint.method)}>
                    {selectedEndpoint.method}
                  </Badge>
                  <code class="text-sm">{selectedEndpoint.path}</code>
                </div>
                <Card.Description>{selectedEndpoint.description}</Card.Description>
              </Card.Header>
              <Card.Content class="space-y-3">
                {#if selectedEndpoint.params}
                  <div>
                    <p class="mb-1.5 text-xs font-medium text-muted-foreground">Parameters</p>
                    <div class="rounded-md border text-xs">
                      {#each selectedEndpoint.params as param}
                        <div class="flex items-center gap-3 border-b px-3 py-1.5 last:border-0">
                          <code class="font-medium">{param.name}</code>
                          <span class="text-muted-foreground">{param.type}</span>
                          {#if param.required}
                            <Badge variant="outline" class="text-[9px]">required</Badge>
                          {/if}
                        </div>
                      {/each}
                    </div>
                  </div>
                {/if}

                <Separator />

                <!-- Try it -->
                <div class="space-y-2">
                  <p class="text-xs font-medium">Try it</p>
                  <div class="flex gap-2">
                    <Input bind:value={tryItUrl} class="font-mono text-xs" />
                    <Button size="sm" onclick={tryEndpoint} disabled={trying}>
                      {#if trying}
                        <Loader2 class="mr-1 size-3 animate-spin" />
                      {:else}
                        <Play class="mr-1 size-3" />
                      {/if}
                      Send
                    </Button>
                  </div>
                </div>

                {#if tryItMethod !== "GET" && tryItMethod !== "DELETE"}
                  <div class="space-y-2">
                    <p class="text-xs font-medium">Request Body</p>
                    <textarea
                      class="h-24 w-full rounded-md border bg-muted/30 p-3 font-mono text-xs"
                      bind:value={tryItBody}></textarea>
                  </div>
                {/if}

                {#if tryItResponse}
                  <div class="space-y-2">
                    <div class="flex items-center gap-2">
                      <p class="text-xs font-medium">Response</p>
                      <Badge
                        variant={tryItStatus >= 200 && tryItStatus < 300
                          ? "default"
                          : "destructive"}
                        class="text-[10px]"
                      >
                        {tryItStatus || "Error"}
                      </Badge>
                      <Button
                        variant="ghost"
                        size="sm"
                        class="ml-auto h-6"
                        onclick={() => {
                          navigator.clipboard.writeText(tryItResponse);
                          toast.success("Copied");
                        }}
                      >
                        <Copy class="size-3" />
                      </Button>
                    </div>
                    <pre
                      class="max-h-64 overflow-auto rounded-md border bg-muted/30 p-3 font-mono text-xs">{tryItResponse}</pre>
                  </div>
                {/if}
              </Card.Content>
            </Card.Root>
          {:else}
            <Card.Root>
              <Card.Content class="flex flex-col items-center justify-center py-16">
                <Globe class="mb-3 size-10 text-muted-foreground/30" />
                <p class="text-sm text-muted-foreground">
                  Select an endpoint to view details and try it
                </p>
              </Card.Content>
            </Card.Root>
          {/if}
        </div>
      </div>
    </Tabs.Content>

    <!-- GraphQL Playground -->
    <Tabs.Content value="graphql" class="space-y-4 pt-4">
      <div class="grid gap-4 lg:grid-cols-2">
        <!-- Query editor -->
        <Card.Root>
          <Card.Header class="pb-2">
            <div class="flex items-center justify-between">
              <Card.Title class="text-sm">Query</Card.Title>
              <Button size="sm" onclick={runGraphql} disabled={runningGraphql}>
                {#if runningGraphql}
                  <Loader2 class="mr-1 size-3 animate-spin" />
                {:else}
                  <Play class="mr-1 size-3" />
                {/if}
                Run
              </Button>
            </div>
          </Card.Header>
          <Card.Content>
            <textarea
              class="h-64 w-full rounded-md border bg-muted/30 p-3 font-mono text-xs"
              bind:value={graphqlQuery}
              spellcheck={false}></textarea>
            <div class="mt-2">
              <p class="mb-1 text-xs font-medium text-muted-foreground">Variables</p>
              <textarea
                class="h-16 w-full rounded-md border bg-muted/30 p-3 font-mono text-xs"
                bind:value={graphqlVariables}
                spellcheck={false}></textarea>
            </div>
          </Card.Content>
        </Card.Root>

        <!-- Results -->
        <Card.Root>
          <Card.Header class="pb-2">
            <div class="flex items-center justify-between">
              <Card.Title class="text-sm">Result</Card.Title>
              {#if graphqlResult}
                <Button
                  variant="ghost"
                  size="sm"
                  onclick={() => {
                    navigator.clipboard.writeText(graphqlResult);
                    toast.success("Copied");
                  }}
                >
                  <Copy class="size-3" />
                </Button>
              {/if}
            </div>
          </Card.Header>
          <Card.Content>
            {#if graphqlResult}
              <pre
                class="h-80 overflow-auto rounded-md border bg-muted/30 p-3 font-mono text-xs">{graphqlResult}</pre>
            {:else}
              <div class="flex h-80 items-center justify-center rounded-md border bg-muted/30">
                <p class="text-sm text-muted-foreground">Run a query to see results</p>
              </div>
            {/if}
          </Card.Content>
        </Card.Root>
      </div>

      <Card.Root class="border-dashed">
        <Card.Content class="py-3">
          <p class="text-center text-xs text-muted-foreground">
            GraphQL playground is a prototype. The actual GraphQL API endpoint will be available
            when the backend supports it.
          </p>
        </Card.Content>
      </Card.Root>
    </Tabs.Content>

    <!-- Request Log -->
    <Tabs.Content value="requests" class="space-y-4 pt-4">
      <div class="flex items-center justify-between">
        <p class="text-sm text-muted-foreground">Recent API calls from this session</p>
        <Button
          variant="outline"
          size="sm"
          onclick={() => {
            requestLogs = [];
            toast.info("Log cleared");
          }}
        >
          Clear
        </Button>
      </div>

      <div class="rounded-lg border">
        <div
          class="flex items-center gap-4 border-b px-4 py-2 text-xs font-medium text-muted-foreground"
        >
          <span class="w-16">Method</span>
          <span class="flex-1">Path</span>
          <span class="w-16 text-right">Status</span>
          <span class="w-16 text-right">Time</span>
          <span class="w-20 text-right">When</span>
        </div>
        {#each requestLogs as log}
          <button
            class="flex w-full items-center gap-4 px-4 py-2 text-left text-sm transition-colors hover:bg-muted/50 {selectedLog?.id ===
            log.id
              ? 'bg-accent'
              : ''}"
            onclick={() => (selectedLog = selectedLog?.id === log.id ? null : log)}
          >
            <span
              class="w-16 shrink-0 rounded px-1.5 py-0.5 text-center font-mono text-[10px] font-bold {methodColor(
                log.method,
              )}"
            >
              {log.method}
            </span>
            <span class="flex-1 truncate font-mono text-xs">{log.path}</span>
            <span class="w-16 text-right">
              <Badge
                variant={log.status >= 200 && log.status < 300
                  ? "default"
                  : log.status >= 400
                    ? "destructive"
                    : "secondary"}
                class="text-[10px]"
              >
                {log.status}
              </Badge>
            </span>
            <span class="w-16 text-right font-mono text-xs text-muted-foreground">
              {log.duration}ms
            </span>
            <span class="w-20 text-right text-xs text-muted-foreground">
              {formatTime(log.timestamp)}
            </span>
          </button>
          {#if selectedLog?.id === log.id}
            <div class="border-t bg-muted/30 px-4 py-3">
              {#if log.requestBody}
                <div class="mb-2">
                  <p class="text-[10px] font-medium text-muted-foreground">Request Body</p>
                  <pre class="mt-1 rounded bg-muted p-2 font-mono text-xs">{log.requestBody}</pre>
                </div>
              {/if}
              <div>
                <p class="text-[10px] font-medium text-muted-foreground">Response</p>
                <pre class="mt-1 rounded bg-muted p-2 font-mono text-xs">{log.responseBody ??
                    "(not captured)"}</pre>
              </div>
            </div>
          {/if}
        {/each}
      </div>
    </Tabs.Content>

    <!-- Debug Panel -->
    <Tabs.Content value="debug" class="space-y-4 pt-4">
      <!-- Inner toggle: Logs vs Events -->
      <div class="flex items-center justify-between">
        <div class="flex items-center gap-2">
          <div class="flex rounded-lg border p-1">
            <button
              class="rounded-md px-3 py-1 text-xs transition-colors {debugTab === 'logs'
                ? 'bg-primary text-primary-foreground'
                : 'text-muted-foreground hover:text-foreground'}"
              onclick={() => (debugTab = "logs")}
            >
              Server Logs
            </button>
            <button
              class="rounded-md px-3 py-1 text-xs transition-colors {debugTab === 'events'
                ? 'bg-primary text-primary-foreground'
                : 'text-muted-foreground hover:text-foreground'}"
              onclick={() => (debugTab = "events")}
            >
              Event Bus
            </button>
          </div>
        </div>
        <div class="flex items-center gap-2">
          <div class="flex items-center gap-1.5 text-xs text-muted-foreground">
            <div class="size-2 animate-pulse rounded-full bg-green-500"></div>
            Streaming
          </div>
          <Button variant="outline" size="sm" onclick={() => toast.info("Refreshed")}>
            <RefreshCw class="size-3" />
          </Button>
        </div>
      </div>

      {#if debugTab === "logs"}
        <!-- Log level filter -->
        <div class="flex items-center gap-2">
          <span class="text-sm text-muted-foreground">Filter:</span>
          {#each ["", "info", "warn", "error", "debug"] as const as level}
            <button
              class="rounded-full px-2.5 py-0.5 text-[10px] transition-colors {debugFilter === level
                ? 'bg-primary text-primary-foreground'
                : 'bg-muted text-muted-foreground'}"
              onclick={() => (debugFilter = level)}
            >
              {level || "All"}
            </button>
          {/each}
        </div>

        <Card.Root>
          <Card.Content class="p-0">
            <div class="max-h-[60vh] overflow-y-auto font-mono text-xs">
              {#each filteredDebugLogs as log}
                <div class="flex items-start gap-3 border-b px-4 py-2 hover:bg-muted/30">
                  <span class="shrink-0 text-muted-foreground">{formatTime(log.timestamp)}</span>
                  <span
                    class="w-12 shrink-0 text-right font-bold uppercase {levelColor(log.level)}"
                  >
                    {log.level}
                  </span>
                  <span
                    class="shrink-0 rounded bg-muted px-1.5 py-0.5 text-[10px] text-muted-foreground"
                  >
                    {log.source}
                  </span>
                  <span class="min-w-0 flex-1 break-all">{log.message}</span>
                </div>
              {/each}
            </div>
          </Card.Content>
        </Card.Root>
      {:else}
        <!-- Event Bus Viewer -->
        <div class="flex items-center gap-2">
          <span class="text-sm text-muted-foreground">Filter:</span>
          <div class="relative flex-1 max-w-xs">
            <Search
              class="absolute left-2.5 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground"
            />
            <Input
              placeholder="Filter events..."
              class="h-7 pl-8 text-xs"
              bind:value={eventFilter}
            />
          </div>
        </div>

        <Card.Root>
          <Card.Content class="p-0">
            <div class="max-h-[60vh] overflow-y-auto font-mono text-xs">
              {#each filteredEvents as ev (ev.id)}
                <button
                  class="flex w-full items-start gap-3 border-b px-4 py-2 text-left transition-colors hover:bg-muted/30 {expandedEventId ===
                  ev.id
                    ? 'bg-accent/30'
                    : ''}"
                  onclick={() => (expandedEventId = expandedEventId === ev.id ? null : ev.id)}
                >
                  <span class="shrink-0 text-muted-foreground">{formatTime(ev.timestamp)}</span>
                  <span class="shrink-0 font-bold {eventColor(ev.event)}">
                    {ev.event}
                  </span>
                  <span
                    class="shrink-0 rounded bg-muted px-1.5 py-0.5 text-[10px] text-muted-foreground"
                  >
                    {ev.source}
                  </span>
                  <span class="min-w-0 flex-1 truncate text-muted-foreground">
                    {ev.payload.slice(0, 60)}{ev.payload.length > 60 ? "..." : ""}
                  </span>
                </button>
                {#if expandedEventId === ev.id}
                  <div class="border-b bg-muted/30 px-4 py-3">
                    <p class="mb-1 text-[10px] font-medium text-muted-foreground">Payload</p>
                    <pre class="rounded bg-muted p-2 font-mono text-xs">{JSON.stringify(
                        JSON.parse(ev.payload),
                        null,
                        2,
                      )}</pre>
                  </div>
                {/if}
              {/each}
              {#if filteredEvents.length === 0}
                <div class="flex items-center justify-center py-8 text-sm text-muted-foreground">
                  No events match the filter
                </div>
              {/if}
            </div>
          </Card.Content>
        </Card.Root>
      {/if}

      <!-- Stats -->
      <div class="grid gap-4 sm:grid-cols-4">
        <Card.Root>
          <Card.Content class="py-3 text-center">
            <p class="text-lg font-bold">47ms</p>
            <p class="text-[10px] text-muted-foreground">Avg query time</p>
          </Card.Content>
        </Card.Root>
        <Card.Root>
          <Card.Content class="py-3 text-center">
            <p class="text-lg font-bold">12</p>
            <p class="text-[10px] text-muted-foreground">Active connections</p>
          </Card.Content>
        </Card.Root>
        <Card.Root>
          <Card.Content class="py-3 text-center">
            <p class="text-lg font-bold">1.2MB</p>
            <p class="text-[10px] text-muted-foreground">Memory usage</p>
          </Card.Content>
        </Card.Root>
        <Card.Root>
          <Card.Content class="py-3 text-center">
            <p class="text-lg font-bold">99.9%</p>
            <p class="text-[10px] text-muted-foreground">Uptime</p>
          </Card.Content>
        </Card.Root>
      </div>
    </Tabs.Content>
  </Tabs.Root>
</div>
