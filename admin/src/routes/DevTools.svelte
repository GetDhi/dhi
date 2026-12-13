<script lang="ts">
  import { untrack } from "svelte";
  import { auth } from "$lib/stores/auth.svelte";
  import { app } from "$lib/stores/app.svelte";
  import { api } from "$lib/api/client";
  import { automationApi, type AuditLog } from "$lib/api/automation";
  import {
    type ApiEndpoint,
    type RequestLog,
    pretty,
    parameters,
    graphExample,
    localApiUrl,
  } from "$lib/api/devtools";
  import { formatDateTime, settings } from "$lib/regional/index.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import * as Tabs from "$lib/components/ui/tabs";
  import Pagination from "$lib/components/AutomationHistoryPagination.svelte";
  import {
    Search,
    Play,
    Copy,
    Loader2,
    RefreshCw,
    ChevronLeft,
  } from "@lucide/svelte";

  let tab = $state("explorer");
  let endpoints = $state<ApiEndpoint[]>([]);
  let catalogLoading = $state(true);
  let catalogError = $state("");
  let catalogRetry = $state(0);
  let search = $state("");
  let category = $state("");
  let method = $state("");
  let endpointPage = $state(1);
  let endpointLimit = $state(25);
  let selected = $state<ApiEndpoint | null>(null);
  let url = $state("");
  let body = $state("{}");
  let file = $state<File | null>(null);
  let bearer = $state("");
  let authMode = $state("session");
  let confirmed = $state(false);
  let running = $state(false);
  let response = $state("");
  let responseError = $state("");
  let status = $state(0);
  let duration = $state(0);
  let responseHeaders = $state("");
  let download = $state("");
  let graphQuery = $state(
    "query {\n  schemaListSpaces {\n    status\n    body\n  }\n}",
  );
  let graphVariables = $state("{}");
  let operationName = $state("");
  let graphResponse = $state("");
  let graphError = $state("");
  let graphStatus = $state(0);
  let graphDuration = $state(0);
  let graphRunning = $state(false);
  let graphConfirmed = $state(false);
  let graphSelection = $state("");
  let requestPage = $state(1);
  let requestLimit = $state(25);
  let requestSearch = $state("");
  let requestMethod = $state("");
  let requestStatus = $state("");
  let requests = $state<RequestLog[]>([]);
  let requestTotal = $state(0);
  let requestsLoading = $state(false);
  let requestsError = $state("");
  let requestRetry = $state(0);
  let startedAt = $state("");
  let requestDetail = $state<RequestLog | null>(null);
  let debugTab = $state("runtime");
  let runtime = $state<Record<
    string,
    { enabled: boolean; status: string; poll_interval: string }
  > | null>(null);
  let health = $state("");
  let checkedAt = $state("");
  let debugLoading = $state(false);
  let debugError = $state("");
  let debugRetry = $state(0);
  let events = $state<AuditLog[]>([]);
  let eventSearch = $state("");
  let eventAction = $state("");
  let eventActions = $state<string[]>([]);
  let eventPage = $state(1);
  let eventLimit = $state(25);
  let eventTotal = $state(0);
  let eventDetail = $state<AuditLog | null>(null);
  let canAudit = $derived(!!app.currentSpace?.capabilities?.view_audit_logs);
  let categories = $derived(
    [...new Set(endpoints.map((e) => e.category))].sort(),
  );
  let graphEndpoints = $derived(endpoints.filter((e) => e.graphql));
  let filtered = $derived(
    endpoints.filter(
      (e) =>
        (!category || e.category === category) &&
        (!method || e.method === method) &&
        `${e.path} ${e.description} ${e.operation ?? ""} ${e.category} ${e.method}`
          .toLowerCase()
          .includes(search.trim().toLowerCase()),
    ),
  );
  let visible = $derived(
    filtered.slice(
      (endpointPage - 1) * endpointLimit,
      endpointPage * endpointLimit,
    ),
  );
  let upload = $derived(
    selected?.method === "POST" && selected.path.endsWith("/assets"),
  );
  let mutating = $derived(!!selected && selected.method !== "GET");
  let liveAction = $derived(!!selected?.mutation);
  let executable = $derived(
    !selected || authMode === "bearer" || canExecute(selected),
  );
  let graphMutation = $derived(
    /\bmutation\b/.test(graphQuery.replace(/#[^\n]*/g, "")),
  );
  let cancelRun: AbortController | null = null;
  let cancelGraph: AbortController | null = null;

  $effect(() => {
    const space = app.currentSpace?.slug;
    untrack(() => {
      cancelRun?.abort();
      cancelGraph?.abort();
      cancelRun = null;
      cancelGraph = null;
      running = false;
      graphRunning = false;
      selected = null;
      response = "";
      responseError = "";
      graphResponse = "";
      graphError = "";
      requests = [];
      requestTotal = 0;
      events = [];
      eventTotal = 0;
      requestDetail = null;
      eventDetail = null;
      requestPage = 1;
      eventPage = 1;
      confirmed = false;
      graphConfirmed = false;
      if (download) URL.revokeObjectURL(download);
      download = "";
      graphVariables = "{}";
      graphSelection = "";
      operationName = "";
      graphQuery =
        "query {\n  schemaListSpaces {\n    status\n    body\n  }\n}";
    });
  });
  $effect(() => {
    const space = app.currentSpace?.slug;
    catalogRetry;
    let current = true;
    endpoints = [];
    catalogError = "";
    catalogLoading = !!space;
    if (space)
      api
        .get<{ endpoints: ApiEndpoint[] }>(
          `/spaces/${encodeURIComponent(space)}/dev-tools/apis`,
        )
        .then((result) => {
          if (current) endpoints = result.endpoints;
        })
        .catch((error) => {
          if (current) catalogError = message(error);
        })
        .finally(() => {
          if (current) catalogLoading = false;
        });
    return () => {
      current = false;
    };
  });
  $effect(() => {
    search;
    category;
    method;
    endpointLimit;
    endpointPage = 1;
  });
  $effect(() => {
    requestSearch;
    requestMethod;
    requestStatus;
    requestLimit;
    requestPage = 1;
    requestDetail = null;
  });
  $effect(() => {
    eventSearch;
    eventAction;
    eventLimit;
    eventPage = 1;
    eventDetail = null;
  });
  $effect(() => {
    if (!canAudit) {
      if (tab === "requests") tab = "explorer";
      debugTab = "runtime";
      requestDetail = null;
      eventDetail = null;
    }
  });
  $effect(() => {
    const space = app.currentSpace?.slug;
    const active = tab === "requests" && canAudit;
    const query = new URLSearchParams({
      page: String(requestPage),
      limit: String(requestLimit),
      search: requestSearch,
      method: requestMethod,
      status: requestStatus,
    });
    requestRetry;
    let current = true;
    if (!space || !active) {
      requestsLoading = false;
      return;
    }
    requestsLoading = true;
    requestsError = "";
    const timer = setTimeout(() => {
      api
        .get<{
          logs: RequestLog[];
          total: number;
          page: number;
          started_at: string;
        }>(`/spaces/${encodeURIComponent(space)}/dev-tools/requests?${query}`)
        .then((result) => {
          if (current) {
            requests = result.logs;
            requestTotal = result.total;
            requestPage = result.page;
            startedAt = result.started_at;
          }
        })
        .catch((error) => {
          if (current) requestsError = message(error);
        })
        .finally(() => {
          if (current) requestsLoading = false;
        });
    }, 200);
    return () => {
      current = false;
      clearTimeout(timer);
    };
  });
  $effect(() => {
    const active = tab === "debug" && debugTab === "runtime";
    debugRetry;
    let current = true;
    if (!active) return;
    debugLoading = true;
    debugError = "";
    Promise.all([
      api.get<{ runtime: NonNullable<typeof runtime> }>("/runtime"),
      fetch("/health", { cache: "no-store" }).then(async (r) => {
        if (!r.ok) throw Error(`Health check failed (${r.status}).`);
        return r.json();
      }),
    ])
      .then(([result, check]) => {
        if (current) {
          runtime = result.runtime;
          health = check.status;
          checkedAt = new Date().toISOString();
        }
      })
      .catch((error) => {
        if (current) debugError = message(error);
      })
      .finally(() => {
        if (current) debugLoading = false;
      });
    return () => {
      current = false;
    };
  });
  $effect(() => {
    const space = app.currentSpace?.slug;
    const active = tab === "debug" && debugTab === "events" && canAudit;
    const query = {
      page: eventPage,
      limit: eventLimit,
      search: eventSearch,
      action: eventAction,
    };
    debugRetry;
    let current = true;
    if (!space || !active) return;
    debugLoading = true;
    debugError = "";
    const timer = setTimeout(() => {
      automationApi
        .listAuditLogs(space, query)
        .then((result) => {
          if (current) {
            events = result.logs ?? [];
            eventTotal = result.total;
            eventPage = result.page;
            eventActions = result.actions ?? [];
          }
        })
        .catch((error) => {
          if (current) debugError = message(error);
        })
        .finally(() => {
          if (current) debugLoading = false;
        });
    }, 200);
    return () => {
      current = false;
      clearTimeout(timer);
    };
  });
  $effect(() => () => {
    cancelRun?.abort();
    cancelGraph?.abort();
    if (download) URL.revokeObjectURL(download);
  });

  $effect(() => {
    url;
    body;
    file;
    confirmed = false;
  });
  $effect(() => {
    graphQuery;
    graphVariables;
    operationName;
    graphConfirmed = false;
  });

  function message(error: unknown) {
    return error instanceof Error
      ? error.message
      : "Request failed. Try again.";
  }
  function selectEndpoint(endpoint: ApiEndpoint) {
    cancelRun?.abort();
    cancelRun = null;
    running = false;
    selected = endpoint;
    url = endpoint.path
      .replace("{space}", encodeURIComponent(app.currentSpace?.slug ?? ""))
      .replace(
        "{collection}",
        encodeURIComponent(app.collections[0]?.name ?? "{collection}"),
      );
    body = "{}";
    file = null;
    confirmed = false;
    response = "";
    responseError = "";
    status = 0;
    responseHeaders = "";
    if (download) URL.revokeObjectURL(download);
    download = "";
  }
  function loadGraphExample(endpoint: ApiEndpoint) {
    const example = graphExample(
      endpoint,
      app.currentSpace?.slug ?? "",
      app.collections[0]?.name ?? "",
    );
    graphQuery = example.query;
    graphVariables = example.variables;
    graphConfirmed = false;
    graphSelection = endpoint.operation ?? "";
    operationName = "";
    graphResponse = "";
    graphError = "";
  }
  async function copy(value: string) {
    try {
      await navigator.clipboard.writeText(value);
      toast.success("Copied");
    } catch {
      toast.error("Could not copy. Select and copy the text.");
    }
  }
  function headers(): Record<string, string> {
    if (authMode === "bearer" && !bearer.trim())
      throw Error("Enter an API key.");
    return authMode === "bearer"
      ? { Authorization: `Bearer ${bearer.trim()}` }
      : {};
  }
  async function send() {
    if (!selected || running || !executable) return;
    const controller = new AbortController();
    cancelRun = controller;
    running = true;
    responseError = "";
    response = "";
    status = 0;
    responseHeaders = "";
    if (download) URL.revokeObjectURL(download);
    download = "";
    const start = performance.now();
    const timeout = setTimeout(
      () => controller.abort("Request timed out after 30 seconds."),
      30000,
    );
    try {
      const target = localApiUrl(url);
      if (liveAction && !confirmed)
        throw Error("Confirm the live request before sending.");
      const opts: RequestInit = {
        method: selected.method,
        headers: headers(),
        credentials: authMode === "bearer" ? "omit" : "same-origin",
        signal: controller.signal,
      };
      if (upload) {
        if (!file) throw Error("Choose a file to upload.");
        const form = new FormData();
        form.append("file", file);
        const fields = JSON.parse(body);
        if (!fields || Array.isArray(fields) || typeof fields !== "object")
          throw Error("Upload fields must be a JSON object.");
        for (const [name, value] of Object.entries(fields))
          form.append(name, String(value));
        opts.body = form;
      } else if (mutating && body.trim()) {
        JSON.parse(body);
        opts.body = body;
        (opts.headers as Record<string, string>)["Content-Type"] =
          "application/json";
      }
      const result = await fetch(target, opts);
      const blob = await result.blob();
      if (controller.signal.aborted) return;
      status = result.status;
      duration = Math.round(performance.now() - start);
      responseHeaders = [...result.headers]
        .map(([key, value]) => `${key}: ${value}`)
        .join("\n");
      if (
        !blob.type.startsWith("text/") &&
        !blob.type.includes("json") &&
        blob.size
      ) {
        download = URL.createObjectURL(blob);
        response = `${blob.type || "Binary response"} · ${blob.size.toLocaleString()} bytes`;
      } else {
        const text = await blob.text();
        if (controller.signal.aborted) return;
        try {
          response = pretty(JSON.parse(text));
        } catch {
          response = text || "(empty response)";
        }
      }
      if (!result.ok)
        responseError = `HTTP ${result.status} ${result.statusText}`;
    } catch (error) {
      if (cancelRun === controller)
        responseError = controller.signal.aborted
          ? String(controller.signal.reason ?? "Request cancelled.")
          : message(error);
    } finally {
      clearTimeout(timeout);
      if (cancelRun === controller) running = false;
    }
  }
  async function runGraph() {
    if (graphRunning) return;
    const controller = new AbortController();
    cancelGraph = controller;
    graphRunning = true;
    graphError = "";
    graphResponse = "";
    graphStatus = 0;
    const start = performance.now();
    const timeout = setTimeout(
      () => controller.abort("Request timed out after 30 seconds."),
      30000,
    );
    try {
      const variables = JSON.parse(graphVariables);
      if (
        !variables ||
        Array.isArray(variables) ||
        typeof variables !== "object"
      )
        throw Error("Variables must be a JSON object.");
      if (graphMutation && !graphConfirmed)
        throw Error("Confirm the live mutation before running.");
      const result = await fetch("/api/v1/graphql", {
        method: "POST",
        headers: { ...headers(), "Content-Type": "application/json" },
        credentials: authMode === "bearer" ? "omit" : "same-origin",
        body: JSON.stringify({
          query: graphQuery,
          variables,
          ...(operationName.trim()
            ? { operationName: operationName.trim() }
            : {}),
        }),
        signal: controller.signal,
      });
      const payload = await result.json();
      if (controller.signal.aborted) return;
      graphStatus = result.status;
      graphDuration = Math.round(performance.now() - start);
      graphResponse = pretty(payload);
      if (!result.ok || payload.errors?.length)
        graphError =
          payload.errors
            ?.map((e: { message: string }) => e.message)
            .join("\n") ??
          payload.error ??
          `HTTP ${result.status}`;
    } catch (error) {
      if (cancelGraph === controller)
        graphError = controller.signal.aborted
          ? String(controller.signal.reason ?? "Request cancelled.")
          : message(error);
    } finally {
      clearTimeout(timeout);
      if (cancelGraph === controller) graphRunning = false;
    }
  }
  function canExecute(endpoint: ApiEndpoint): boolean {
    const caps = app.currentSpace?.capabilities;
    const path = endpoint.path;
    const write = endpoint.method !== "GET";
    if (!caps) return false;
    if (path.startsWith("/api/v1/public/")) return true;
    if (path === "/api/v1/spaces" || path.startsWith("/api/v1/import/"))
      return true;
    if (path.endsWith("/view-preference")) return caps.read_admin;
    if (path.endsWith("/duplicate") && !path.includes("/auth/"))
      return caps.export_data;
    if (path.endsWith("/export")) return caps.export_data;
    if (path.includes("/static-export/")) {
      const deploy = /\/targets(?:\/|$)/.test(path);
      return caps.export_data && (!deploy || caps.manage_site);
    }
    if (!write && path.endsWith("/roles")) return true;
    if (!write && path.includes("/newsletter/"))
      return caps.manage_subscribers || caps.send_newsletters;
    if (path.includes("/auth/")) {
      if (
        /\/(policy|providers|organization)(\/|$)/.test(path) &&
        !path.endsWith("/organizations")
      )
        return !!auth.user?.is_owner;
      return true;
    }
    const rules: [RegExp, keyof typeof caps][] = [
      [/\/audit-logs|\/dev-tools\/requests/, "view_audit_logs"],
      [/\/(roles)(\/|$)/, "manage_roles"],
      [/\/(members|mfa-policy)(\/|$)/, "manage_members"],
      [/\/api-keys(\/|$)/, "manage_api_keys"],
      [/\/domains(\/|$)/, "manage_domains"],
      [/\/(webhooks|flows|automation)(\/|$)/, "manage_automation"],
      [/\/subscribers(\/|$)/, "manage_subscribers"],
      [/\/newsletter\//, write ? "send_newsletters" : "manage_subscribers"],
    ];
    for (const [pattern, capability] of rules)
      if (pattern.test(path)) return !!caps[capability];
    if (!write) return true;
    const writes: [RegExp, keyof typeof caps][] = [
      [/\/versions\/.*\/restore$/, "restore_versions"],
      [/\/schedule$/, "schedule_entries"],
      [/\/content\//, "manage_entries"],
      [/\/comments(\/|$)/, "moderate_comments"],
      [/\/assets(\/|$)/, "manage_assets"],
      [/\/domains(\/|$)/, "manage_domains"],
      [/\/(collections|forms)(\/|$)/, "manage_collections"],
      [/\/form-submissions(\/|$)/, "manage_entries"],
    ];
    for (const [pattern, capability] of writes)
      if (pattern.test(path)) return !!caps[capability];
    return !!caps.manage_site;
  }
  function methodClass(value: string) {
    return value === "GET"
      ? "text-emerald-700 dark:text-emerald-400"
      : value === "DELETE"
        ? "text-destructive"
        : "text-blue-700 dark:text-blue-400";
  }
</script>

{#snippet requestDetails(row: RequestLog)}
  <div class="space-y-2 border-t p-3">
    <div class="flex items-center justify-between gap-2">
      <h2 class="text-sm font-medium">Request details</h2>
      <Button variant="ghost" size="sm" onclick={() => (requestDetail = null)}>
        Close
      </Button>
    </div>
    <pre class="response">{pretty(row)}</pre>
  </div>
{/snippet}

<div class="min-w-0 space-y-4">
  <h1 class="text-2xl font-semibold tracking-tight">Developer Tools</h1>
  <Tabs.Root bind:value={tab}>
    <div class="overflow-x-auto">
      <Tabs.List
        class="admin-sticky-bar w-max min-w-full justify-start sm:min-w-0"
      >
        <Tabs.Trigger value="explorer">REST API</Tabs.Trigger>
        <Tabs.Trigger value="graphql">GraphQL</Tabs.Trigger>
        {#if canAudit}<Tabs.Trigger value="requests">
            Request log
          </Tabs.Trigger>{/if}
        <Tabs.Trigger value="debug">Debug</Tabs.Trigger>
      </Tabs.List>
    </div>

    {#if tab === "explorer" || tab === "graphql"}
      <div class="mt-4 flex flex-wrap items-center gap-2">
        <label for="dev-auth" class="text-xs text-muted-foreground">
          Authentication
        </label>
        <select id="dev-auth" class="control" bind:value={authMode}>
          <option value="session">Current session</option><option
            value="bearer"
          >
            API key
          </option>
        </select>
        {#if authMode === "bearer"}<Input
            type="password"
            aria-label="API key"
            autocomplete="off"
            placeholder="API key"
            bind:value={bearer}
            class="h-8 w-full sm:w-72"
          />{/if}
      </div>
    {/if}

    <Tabs.Content value="explorer" class="mt-4 space-y-3">
      <div
        class="grid min-w-0 gap-4 xl:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]"
      >
        <section
          aria-label="API endpoints"
          class="min-w-0 space-y-3 {selected ? 'hidden xl:block' : ''}"
        >
          <div class="flex flex-wrap gap-2">
            <div class="relative min-w-40 flex-1">
              <Search
                class="absolute left-2.5 top-2.5 size-3.5 text-muted-foreground"
              /><Input
                aria-label="Search endpoints"
                placeholder="Search endpoints"
                bind:value={search}
                class="h-8 pl-8"
              />
            </div>
            <select
              aria-label="Endpoint category"
              class="control max-w-full"
              bind:value={category}
            >
              <option value="">
                All categories
              </option>{#each categories as item}<option value={item}>
                  {item}
                </option>{/each}
            </select>
            <select
              aria-label="HTTP method"
              class="control"
              bind:value={method}
            >
              <option value="">
                All methods
              </option>{#each ["GET", "POST", "PUT", "PATCH", "DELETE"] as item}<option>
                  {item}
                </option>{/each}
            </select>
          </div>
          {#if catalogError}
            <div role="alert" class="error">
              {catalogError}
              <Button
                variant="outline"
                size="sm"
                onclick={() => catalogRetry++}
              >
                Retry
              </Button>
            </div>
          {/if}
          <div
            class="min-h-48 divide-y rounded-lg border xl:max-h-[62vh] xl:overflow-y-auto"
            aria-busy={catalogLoading}
          >
            {#if catalogLoading}<p
                role="status"
                class="p-6 text-sm text-muted-foreground"
              >
                Loading endpoints…
              </p>
            {:else}{#each visible as endpoint}
                <button
                  class="flex w-full items-start gap-2 px-3 py-2.5 text-left hover:bg-muted/50 {selected?.path ===
                    endpoint.path && selected?.method === endpoint.method
                    ? 'bg-accent'
                    : ''}"
                  aria-pressed={selected?.path === endpoint.path &&
                    selected?.method === endpoint.method}
                  onclick={() => selectEndpoint(endpoint)}
                >
                  <span
                    class="mt-0.5 w-14 shrink-0 font-mono text-xs font-semibold {methodClass(
                      endpoint.method,
                    )}"
                  >
                    {endpoint.method}
                  </span>
                  <span class="min-w-0">
                    <span class="block break-all font-mono text-xs">
                      {endpoint.path}
                    </span><span
                      class="mt-0.5 block text-xs text-muted-foreground"
                    >
                      {endpoint.description}
                    </span>
                  </span>
                </button>
              {:else}<p class="p-6 text-sm text-muted-foreground">
                  {catalogError
                    ? "Endpoints could not be loaded."
                    : "No endpoints match your filters."}
                </p>{/each}{/if}
          </div>
          <Pagination
            page={endpointPage}
            limit={endpointLimit}
            total={filtered.length}
            loading={catalogLoading}
            label="Endpoints"
            onPageChange={(p) => (endpointPage = p)}
            onLimitChange={(n) => (endpointLimit = n)}
          />
        </section>
        <section
          aria-label="Request editor"
          class="min-w-0 self-start rounded-lg border xl:sticky xl:top-20 {selected
            ? ''
            : 'hidden xl:block'}"
        >
          {#if selected}
            <div class="space-y-3 p-4">
              <Button
                variant="ghost"
                size="sm"
                class="xl:hidden"
                onclick={() => (selected = null)}
              >
                <ChevronLeft class="size-3.5" />Endpoints
              </Button>
              <div class="flex flex-wrap items-center justify-between gap-2">
                <h2 class="text-sm font-medium">{selected.description}</h2>
                {#if selected.graphql}<Button
                    variant="ghost"
                    size="sm"
                    onclick={() => {
                      loadGraphExample(selected!);
                      tab = "graphql";
                    }}
                  >
                    Open in GraphQL
                  </Button>{/if}
              </div>
              <form
                class="space-y-3"
                onsubmit={(event) => {
                  event.preventDefault();
                  send();
                }}
              >
                <label
                  class="block space-y-1 text-xs font-medium"
                  for="request-url"
                >
                  {selected.method} path<Input
                    id="request-url"
                    class="font-mono text-xs"
                    bind:value={url}
                    disabled={running}
                  />
                </label>
                {#if parameters(url).length}<p
                    class="text-xs text-muted-foreground"
                  >
                    Replace {parameters(url)
                      .map((name) => `{${name}}`)
                      .join(", ")} with real values. Add query parameters to filter
                    or paginate.
                  </p>{/if}
                {#if mutating && executable}
                  {#if upload}<label
                      class="block space-y-1 text-xs font-medium"
                    >
                      File<input
                        class="block w-full rounded-md border p-2"
                        type="file"
                        onchange={(e) =>
                          (file = e.currentTarget.files?.[0] ?? null)}
                        disabled={running}
                      />
                    </label>{/if}
                  <label
                    class="block space-y-1 text-xs font-medium"
                    for="request-body"
                  >
                    {upload ? "Upload fields (JSON)" : "JSON body"}
                  </label>
                  <textarea
                    id="request-body"
                    class="code-input min-h-40"
                    bind:value={body}
                    spellcheck="false"
                    disabled={running}></textarea>
                  {#if upload}<p class="text-xs text-muted-foreground">
                      Optional fields: folder_path, original_name.
                    </p>{/if}
                {/if}
                {#if liveAction && executable}
                  <label class="flex items-start gap-2 text-xs">
                    <input
                      type="checkbox"
                      class="mt-0.5"
                      bind:checked={confirmed}
                    />Send a live {selected.method} request. This may change data
                    or trigger actions.
                  </label>
                {/if}
                <div class="flex items-center gap-2">
                  {#if executable}<Button
                      type="submit"
                      size="sm"
                      disabled={running || (liveAction && !confirmed)}
                    >
                      {#if running}<Loader2
                          class="size-3.5 animate-spin"
                        />{:else}<Play class="size-3.5" />{/if}Send request
                    </Button>{:else}<p class="text-xs text-muted-foreground">
                      Your current role does not allow this operation.
                    </p>{/if}{#if running}<Button
                      variant="outline"
                      size="sm"
                      onclick={() => cancelRun?.abort("Request cancelled.")}
                    >
                      Cancel
                    </Button>{/if}
                </div>
              </form>
            </div>
            <div class="space-y-3 border-t p-4">
              <div class="flex items-center justify-between gap-2">
                <h3 class="text-xs font-medium">
                  Response {#if status}<span
                      class={status >= 400
                        ? "text-destructive"
                        : "text-emerald-700 dark:text-emerald-400"}
                    >
                      {status}
                    </span><span class="ml-2 text-muted-foreground">
                      {duration} ms
                    </span>{/if}
                </h3>
                {#if response}<Button
                    variant="ghost"
                    size="icon"
                    class="size-7"
                    aria-label="Copy response"
                    onclick={() => copy(response)}
                  >
                    <Copy class="size-3.5" />
                  </Button>{/if}
              </div>
              {#if responseError}<p
                  role="alert"
                  class="whitespace-pre-wrap break-words text-xs text-destructive"
                >
                  {responseError}
                </p>{/if}
              {#if running}<p
                  role="status"
                  class="text-sm text-muted-foreground"
                >
                  Sending request…
                </p>{:else if response}<pre
                  class="response">{response}</pre>{:else if !responseError}<p
                  class="text-sm text-muted-foreground"
                >
                  Send a request to view the response.
                </p>{/if}
              {#if download}<a
                  href={download}
                  download="api-response"
                  class="text-sm underline"
                >
                  Download response
                </a>{/if}
              {#if responseHeaders}<details>
                  <summary class="cursor-pointer text-xs text-muted-foreground">
                    Response headers
                  </summary>
                  <pre class="response mt-2">{responseHeaders}</pre>
                </details>{/if}
            </div>
          {:else}<p class="p-6 text-sm text-muted-foreground">
              Select an endpoint to send a request.
            </p>{/if}
        </section>
      </div>
    </Tabs.Content>

    <Tabs.Content value="graphql" class="mt-4 space-y-3">
      <div class="flex flex-wrap items-center gap-2">
        <code class="text-xs text-muted-foreground">POST /api/v1/graphql</code>
        <select
          aria-label="GraphQL operation"
          class="control min-w-0 max-w-full sm:ml-auto sm:max-w-96"
          value={graphSelection}
          disabled={catalogLoading || graphRunning}
          onchange={(e) => {
            const endpoint = graphEndpoints.find(
              (item) => item.operation === e.currentTarget.value,
            );
            if (endpoint) loadGraphExample(endpoint);
          }}
        >
          <option value="">
            Choose an operation…
          </option>{#each graphEndpoints as endpoint}<option
              value={endpoint.operation}
              disabled={authMode === "session" && !canExecute(endpoint)}
            >
              {endpoint.mutation ? "Mutation" : "Query"} · {endpoint.operation}
            </option>{/each}
        </select>
        <Button
          variant="outline"
          size="sm"
          disabled={graphRunning}
          onclick={() => {
            graphQuery =
              "query {\n  __schema {\n    queryType { fields { name description } }\n    mutationType { fields { name description } }\n  }\n}";
            graphVariables = "{}";
            graphSelection = "";
            operationName = "";
            graphConfirmed = false;
          }}
        >
          Explore schema
        </Button>
        <Button
          variant="ghost"
          size="sm"
          disabled={graphRunning}
          onclick={() => {
            graphQuery =
              "query Content($slug: String!) {\n  space(slug: $slug) {\n    name\n    collections {\n      name\n      label\n      schema { fields { name type required } }\n      entries(query: {page: 1, limit: 5}) {\n        total\n        entries { id slug status data }\n      }\n    }\n  }\n}";
            graphVariables = pretty({ slug: app.currentSpace?.slug ?? "" });
            graphSelection = "";
            operationName = "";
          }}
        >
          Content example
        </Button>
      </div>
      {#if catalogError}<div role="alert" class="error">
          {catalogError}<Button
            variant="outline"
            size="sm"
            onclick={() => catalogRetry++}
          >
            Retry catalog
          </Button>
        </div>{/if}
      <form
        class="grid min-w-0 gap-4 lg:grid-cols-2"
        onsubmit={(e) => {
          e.preventDefault();
          runGraph();
        }}
      >
        <div class="min-w-0 space-y-3">
          <label for="graphql-query" class="text-xs font-medium">
            Query or mutation
          </label>
          <textarea
            id="graphql-query"
            class="code-input min-h-64"
            bind:value={graphQuery}
            spellcheck="false"
            disabled={graphRunning}></textarea>
          <div class="flex items-center justify-between gap-2">
            <label for="graphql-variables" class="text-xs font-medium">
              Variables (JSON)
            </label><Input
              aria-label="Operation name"
              placeholder="Operation name (optional)"
              bind:value={operationName}
              class="h-8 max-w-56 text-xs"
              disabled={graphRunning}
            />
          </div>
          <textarea
            id="graphql-variables"
            class="code-input min-h-28"
            bind:value={graphVariables}
            spellcheck="false"
            disabled={graphRunning}></textarea>
          {#if graphMutation}<label class="flex items-start gap-2 text-xs">
              <input
                type="checkbox"
                class="mt-0.5"
                bind:checked={graphConfirmed}
              />Run a live mutation. This may change data or trigger actions.
            </label>{/if}
          <div class="flex items-center gap-2">
            <Button
              type="submit"
              size="sm"
              disabled={graphRunning ||
                !graphQuery.trim() ||
                (graphMutation && !graphConfirmed)}
            >
              {#if graphRunning}<Loader2
                  class="size-3.5 animate-spin"
                />{:else}<Play class="size-3.5" />{/if}Run operation
            </Button>{#if graphRunning}<Button
                variant="outline"
                size="sm"
                onclick={() => cancelGraph?.abort("Request cancelled.")}
              >
                Cancel
              </Button>{/if}
          </div>
          <p class="text-xs text-muted-foreground">
            Operations use REST permissions and return status and JSON body. Use
            query for search, filters, page, and limit. Uploads and binary
            responses use REST.
          </p>
        </div>
        <div class="min-w-0 self-start space-y-3 rounded-lg border p-4">
          <div class="flex items-center justify-between gap-2">
            <h2 class="text-sm font-medium">
              Result {#if graphStatus}<span
                  class="ml-2 text-xs text-muted-foreground"
                >
                  HTTP {graphStatus} · {graphDuration} ms
                </span>{/if}
            </h2>
            {#if graphResponse}<Button
                variant="ghost"
                size="icon"
                class="size-7"
                aria-label="Copy GraphQL result"
                onclick={() => copy(graphResponse)}
              >
                <Copy class="size-3.5" />
              </Button>{/if}
          </div>
          {#if graphError}<p
              role="alert"
              class="whitespace-pre-wrap break-words text-xs text-destructive"
            >
              {graphError}
            </p>{/if}
          {#if graphRunning}<p
              role="status"
              class="text-sm text-muted-foreground"
            >
              Running operation…
            </p>{:else if graphResponse}<pre
              class="response">{graphResponse}</pre>{:else if !graphError}<p
              class="text-sm text-muted-foreground"
            >
              Run an operation to view the result.
            </p>{/if}
        </div>
      </form>
    </Tabs.Content>

    <Tabs.Content value="requests" class="mt-4 space-y-3">
      {#if !canAudit}<p class="py-6 text-sm text-muted-foreground">
          You need audit log access to view requests for this space.
        </p>{:else}
        <div class="flex flex-wrap items-center gap-2">
          <Input
            aria-label="Search requests"
            placeholder="Search request paths"
            bind:value={requestSearch}
            class="h-8 min-w-40 flex-1 sm:max-w-80"
          />
          <select
            aria-label="Request method"
            class="control"
            bind:value={requestMethod}
          >
            <option value="">
              All methods
            </option>{#each ["GET", "POST", "PUT", "PATCH", "DELETE"] as item}<option>
                {item}
              </option>{/each}
          </select>
          <select
            aria-label="Request status"
            class="control"
            bind:value={requestStatus}
          >
            <option value="">All statuses</option><option value="2">
              2xx success
            </option><option value="3">3xx redirect</option><option value="4">
              4xx client error
            </option><option value="5">5xx server error</option>
          </select>
          <Button
            variant="outline"
            size="sm"
            disabled={requestsLoading}
            onclick={() => {
              requestDetail = null;
              requestRetry++;
            }}
          >
            <RefreshCw class="size-3.5" />Refresh
          </Button>
        </div>
        {#if requestsError}<div role="alert" class="error">
            {requestsError}<Button
              variant="outline"
              size="sm"
              onclick={() => requestRetry++}
            >
              Retry
            </Button>
          </div>{/if}
        <div
          class="min-h-48 overflow-x-auto rounded-lg border"
          aria-busy={requestsLoading}
        >
          <div class="divide-y sm:hidden">
            {#if requestsLoading}<p
                role="status"
                class="p-6 text-xs text-muted-foreground"
              >
                Loading requests…
              </p>
            {:else if requestsError}<p
                class="p-6 text-xs text-muted-foreground"
              >
                Requests could not be loaded.
              </p>
            {:else}{#each requests as row}<div>
                  <button
                    class="block w-full space-y-2 px-3 py-3 text-left text-xs hover:bg-muted/30"
                    aria-expanded={requestDetail?.id === row.id}
                    onclick={() =>
                      (requestDetail =
                        requestDetail?.id === row.id ? null : row)}
                  >
                    <span class="flex items-center justify-between gap-3">
                      <span
                        class="font-mono font-semibold {methodClass(
                          row.method,
                        )}"
                      >
                        {row.method}
                      </span>
                      <span class="flex items-center gap-3">
                        <span
                          class={row.status >= 400 ? "text-destructive" : ""}
                        >
                          {row.status}
                        </span><span class="text-muted-foreground">
                          {row.duration.toFixed(1)} ms
                        </span>
                      </span>
                    </span>
                    <span class="block break-all font-mono">{row.path}</span>
                    <time
                      datetime={row.timestamp}
                      title={settings().timezone}
                      class="block text-muted-foreground"
                    >
                      {formatDateTime(row.timestamp, undefined, true)}
                    </time>
                  </button>
                  {#if requestDetail?.id === row.id}{@render requestDetails(
                      row,
                    )}{/if}
                </div>{:else}<p class="p-6 text-xs text-muted-foreground">
                  No requests match. Send an API request or use another page in
                  this space, then refresh.
                </p>{/each}{/if}
          </div>
          <table class="hidden min-w-[640px] w-full text-left text-xs sm:table">
            <thead class="bg-muted/40 text-muted-foreground">
              <tr>
                <th class="px-3 py-2 font-medium">Request</th><th
                  class="px-3 py-2 font-medium"
                >
                  Status
                </th><th class="px-3 py-2 font-medium">Duration</th><th
                  class="px-3 py-2 font-medium"
                >
                  Time ({settings().timezone})
                </th>
              </tr>
            </thead><tbody class="divide-y">
              {#if requestsLoading}<tr>
                  <td colspan="4" class="p-6">
                    <p role="status">Loading requests…</p>
                  </td>
                </tr>{:else if requestsError}<tr>
                  <td colspan="4" class="p-6 text-muted-foreground">
                    Requests could not be loaded.
                  </td>
                </tr>{:else}{#each requests as row}<tr
                    class="hover:bg-muted/30"
                  >
                    <td class="min-w-56 max-w-96 px-3 py-2.5">
                      <button
                        class="text-left hover:underline"
                        aria-expanded={requestDetail?.id === row.id}
                        onclick={() =>
                          (requestDetail =
                            requestDetail?.id === row.id ? null : row)}
                      >
                        <span
                          class="mr-2 font-mono font-semibold {methodClass(
                            row.method,
                          )}"
                        >
                          {row.method}
                        </span><span class="break-all font-mono">
                          {row.path}
                        </span>
                      </button>
                    </td><td
                      class="px-3 py-2.5 {row.status >= 400
                        ? 'text-destructive'
                        : ''}"
                    >
                      {row.status}
                    </td><td class="whitespace-nowrap px-3 py-2.5">
                      {row.duration.toFixed(1)} ms
                    </td><td
                      class="whitespace-nowrap px-3 py-2.5 text-muted-foreground"
                    >
                      {formatDateTime(row.timestamp, undefined, true)}
                    </td>
                  </tr>{#if requestDetail?.id === row.id}<tr>
                      <td colspan="4">{@render requestDetails(row)}</td>
                    </tr>{/if}{:else}<tr>
                    <td colspan="4" class="p-6 text-muted-foreground">
                      No requests match. Send an API request or use another page
                      in this space, then refresh.
                    </td>
                  </tr>{/each}{/if}
            </tbody>
          </table>
        </div>
        <Pagination
          page={requestPage}
          limit={requestLimit}
          total={requestTotal}
          loading={requestsLoading}
          label="Requests"
          onPageChange={(p) => {
            requestPage = p;
            requestDetail = null;
          }}
          onLimitChange={(n) => (requestLimit = n)}
        />
        <p class="text-xs text-muted-foreground">
          Space API requests since {startedAt
            ? formatDateTime(startedAt)
            : "server startup"}. Up to 5,000 requests are retained across spaces
          until restart. Request bodies, query strings, and credentials are not
          recorded.
          <span class="sm:hidden">Times use {settings().timezone}.</span>
        </p>
      {/if}
    </Tabs.Content>

    <Tabs.Content value="debug" class="mt-4 space-y-3">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div class="flex items-center gap-1">
          <Button
            variant={debugTab === "runtime" ? "secondary" : "ghost"}
            size="sm"
            aria-pressed={debugTab === "runtime"}
            onclick={() => {
              debugTab = "runtime";
              debugError = "";
            }}
          >
            Runtime
          </Button>{#if canAudit}<Button
              variant={debugTab === "events" ? "secondary" : "ghost"}
              size="sm"
              aria-pressed={debugTab === "events"}
              onclick={() => {
                debugTab = "events";
                debugError = "";
              }}
            >
              Events
            </Button>{/if}
        </div>
        <Button
          variant="outline"
          size="sm"
          disabled={debugLoading}
          onclick={() => debugRetry++}
        >
          <RefreshCw class="size-3.5" />Refresh
        </Button>
      </div>
      {#if debugTab === "events" && canAudit}
        <div class="flex flex-wrap gap-2">
          <Input
            aria-label="Search events"
            placeholder="Search recorded events"
            bind:value={eventSearch}
            class="h-8 min-w-40 flex-1 sm:max-w-80"
          /><select
            aria-label="Event action"
            class="control max-w-full"
            bind:value={eventAction}
          >
            <option value="">
              All actions
            </option>{#each eventActions as action}<option>
                {action}
              </option>{/each}
          </select>
        </div>
      {/if}
      {#if debugError}<div role="alert" class="error">
          {debugError}<Button
            variant="outline"
            size="sm"
            onclick={() => debugRetry++}
          >
            Retry
          </Button>
        </div>{/if}
      <div class="min-h-40 divide-y rounded-lg border" aria-busy={debugLoading}>
        {#if debugLoading}<p
            role="status"
            class="p-6 text-sm text-muted-foreground"
          >
            Loading {debugTab === "runtime" ? "runtime status" : "events"}…
          </p>
        {:else if debugError}<p class="p-6 text-sm text-muted-foreground">
            {debugTab === "runtime" ? "Runtime status" : "Events"} could not be loaded.
          </p>
        {:else if debugTab === "runtime"}
          <div
            class="flex flex-wrap items-center justify-between gap-2 px-4 py-3 text-sm"
          >
            <span>HTTP server</span><span
              class={health === "ok"
                ? "text-emerald-700 dark:text-emerald-400"
                : "text-destructive"}
            >
              {health === "ok" ? "Healthy" : health || "Unknown"}
            </span>
          </div>
          {#each Object.entries(runtime ?? {}) as [key, worker]}<div
              class="flex flex-wrap items-center justify-between gap-2 px-4 py-3 text-sm"
            >
              <span>{key.replaceAll("_", " ")}</span><span
                class="flex flex-wrap items-center gap-3 text-xs"
              >
                <span>{worker.enabled ? worker.status : "Disabled"}</span><span
                  class="text-muted-foreground"
                >
                  Poll interval {worker.poll_interval}
                </span>
              </span>
            </div>{/each}
        {:else if canAudit}
          {#each events as event}<div>
              <button
                class="flex w-full flex-wrap items-center justify-between gap-2 px-3 py-3 text-left text-xs hover:bg-muted/40"
                aria-expanded={eventDetail?.id === event.id}
                onclick={() =>
                  (eventDetail = eventDetail?.id === event.id ? null : event)}
              >
                <span class="min-w-0">
                  <span class="font-mono font-medium">{event.action}</span><span
                    class="ml-2 break-all text-muted-foreground"
                  >
                    {event.resource_type}
                    {event.resource_id}
                  </span>
                </span><span class="text-muted-foreground">
                  {formatDateTime(event.created_at, undefined, true)}
                </span>
              </button>{#if eventDetail?.id === event.id}<div
                  class="space-y-2 border-t p-3"
                >
                  <div class="flex items-center justify-between gap-2">
                    <h2 class="text-sm font-medium">Event details</h2>
                    <Button
                      variant="ghost"
                      size="sm"
                      onclick={() => (eventDetail = null)}
                    >
                      Close
                    </Button>
                  </div>
                  <pre class="response">{pretty(event)}</pre>
                </div>{/if}
            </div>{:else}<p class="p-6 text-sm text-muted-foreground">
              No recorded events match your filters.
            </p>{/each}
        {/if}
      </div>
      {#if debugTab === "events" && canAudit}<Pagination
          page={eventPage}
          limit={eventLimit}
          total={eventTotal}
          loading={debugLoading}
          label="Events"
          onPageChange={(p) => {
            eventPage = p;
            eventDetail = null;
          }}
          onLimitChange={(n) => (eventLimit = n)}
        />
        <p class="text-xs text-muted-foreground">
          Persisted audit events for this space. Times use {settings()
            .timezone}.
        </p>{:else if checkedAt && !debugError}<p
          class="text-xs text-muted-foreground"
        >
          Checked {formatDateTime(checkedAt, undefined, true)} ({settings()
            .timezone}).
        </p>{/if}
    </Tabs.Content>
  </Tabs.Root>
</div>

<style>
  .control {
    height: 2rem;
    border: 1px solid var(--border);
    border-radius: 0.375rem;
    background: var(--background);
    padding: 0 0.5rem;
    font-size: 0.75rem;
  }
  .code-input {
    display: block;
    width: 100%;
    border: 1px solid var(--border);
    border-radius: 0.375rem;
    background: var(--background);
    padding: 0.75rem;
    font-family: var(--font-mono, monospace);
    font-size: 0.75rem;
    line-height: 1.6;
    resize: vertical;
  }
  .code-input:focus {
    outline: 2px solid var(--ring);
    outline-offset: 2px;
  }
  .response {
    max-height: 30rem;
    overflow: auto;
    border-radius: 0.375rem;
    background: var(--muted);
    padding: 0.75rem;
    white-space: pre-wrap;
    overflow-wrap: anywhere;
    font-size: 0.75rem;
    line-height: 1.6;
  }
  .error {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0.75rem;
    border: 1px solid var(--destructive);
    border-radius: 0.375rem;
    padding: 0.75rem;
    font-size: 0.875rem;
    color: var(--destructive);
  }
</style>
