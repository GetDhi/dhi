<script lang="ts">
  import { untrack } from "svelte";
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import { formatDateTime } from "$lib/regional/index.svelte";
  import { staticExportApi, type StaticBuild, type ExportRoute, type DeployTarget, type Deployment } from "$lib/api/static-export";
  import { extensionsApi, type ExtensionNodeType } from "$lib/api/extensions";
  import { extensionNodeSupportMode, extensionNodeSupportModeLabel } from "$lib/editor/extension-nodes";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import * as Tabs from "$lib/components/ui/tabs";
  import * as Dialog from "$lib/components/ui/dialog";
  import { Download, Play, Plus, Pencil, Trash2, Loader2, ExternalLink, CheckCircle, XCircle } from "@lucide/svelte";

  let slug = $derived(app.currentSpace?.slug ?? "");
  let canExport = $derived(!!app.currentSpace?.capabilities?.export_data);
  let canDeploy = $derived(canExport && !!app.currentSpace?.capabilities?.manage_site);
  let activeTab = $state("export");
  let routes = $state<ExportRoute[]>([]);
  let selected = $state<string[]>([]);
  let routeSearch = $state("");
  let routesLoading = $state(true);
  let routeError = $state("");
  let builds = $state<StaticBuild[]>([]);
  let buildTotal = $state(0);
  let targets = $state<DeployTarget[]>([]);
  let deployments = $state<Deployment[]>([]);
  let deploymentTotal = $state(0);
  let dataLoading = $state(true);
  let dataError = $state("");
  let siteURL = $state("");
  let sitemap = $state(true);
  let starting = $state(false);
  let buildError = $state("");
  let downloadID = $state("");
  let downloadError = $state("");
  let historyKind = $state("builds");
  let historyPage = $state(1);
  let historyBuilds = $state<StaticBuild[]>([]);
  let historyDeployments = $state<Deployment[]>([]);
  let historyTotal = $state(0);
  let historyLoading = $state(false);
  let historyError = $state("");
  let historyRequest = 0;
  let nodes = $state<ExtensionNodeType[]>([]);
  let compatibilityLoading = $state(false);
  let compatibilityError = $state("");
  let showTarget = $state(false);
  const blankTarget = (): DeployTarget => ({ id: "", name: "", provider: "cloudflare", project: "", account: "", site_url: "", token: "" });
  let editing = $state<DeployTarget>(blankTarget());
  let saving = $state(false);
  let targetError = $state("");
  let confirmation = $state<{ kind: "deploy" | "target" | "build"; target?: DeployTarget; build?: StaticBuild } | null>(null);
  let confirming = $state(false);
  let confirmError = $state("");
  let selectedBuild = $state("");
  let historicalBuild = $state<StaticBuild | null>(null);
  let generation = 0;
  let historyRefresh = $state(0);
  let visibleRoutes = $derived(routes.filter((r) => `${r.path} ${r.kind}`.toLowerCase().includes(routeSearch.toLowerCase())));
  let latest = $derived(builds[0]);
  let running = $derived(builds.some((b) => b.status === "building"));
  let successful = $derived([...builds.filter((b) => b.status === "success"), ...(historicalBuild && !builds.some((b) => b.id === historicalBuild?.id) ? [historicalBuild] : [])]);
  let chosenBuild = $derived(successful.find((b) => b.id === selectedBuild));
  let pending = $derived(running || deployments.some((d) => d.status === "deploying"));
  let compatibilityIssues = $derived(nodes.filter((n) => extensionNodeSupportMode(n, "export") !== "native"));
  const providerName = (p: string) => ({ cloudflare: "Cloudflare Workers", netlify: "Netlify", vercel: "Vercel" })[p] ?? p;
  const message = (e: unknown) => e instanceof Error ? e.message : "Something went wrong. Try again.";
  const size = (v: number) => v < 1024 ? `${v} B` : v < 1048576 ? `${(v / 1024).toFixed(1)} KB` : `${(v / 1048576).toFixed(1)} MB`;
  const statusLabel = (s: string) => ({ building: "Building", deploying: "Deploying", success: "Complete", error: "Failed" })[s] ?? s;
  const sameURL = (a: string, b: string) => a.replace(/\/+$/, "") === b.replace(/\/+$/, "");

  $effect(() => {
    const space = slug;
    const allowed = canExport;
    const manage = canDeploy;
    generation++;
    const current = generation;
    untrack(() => {
      routes = []; selected = []; builds = []; targets = []; deployments = [];
      historyBuilds = []; historyDeployments = []; historyTotal = 0; historyPage = 1;
      selectedBuild = ""; historicalBuild = null; siteURL = ""; sitemap = true; routeSearch = ""; starting = false; saving = false; confirming = false; downloadID = "";
      showTarget = false; confirmation = null; buildError = ""; downloadError = "";
      dataError = ""; routeError = ""; compatibilityError = ""; nodes = [];
      activeTab = "export";
      if (space && allowed) {
        siteURL = "";
        void loadRoutes(space, current);
        void loadData(space, current, manage, true);
        void loadCompatibility(space, current);
      }
    });
    return () => { generation++; };
  });

  async function loadRoutes(space = slug, current = generation) {
    routesLoading = true; routeError = "";
    try {
      const res = await staticExportApi.routes(space);
      if (current !== generation) return;
      const wasLoaded = routes.length > 0;
      const previous = new Set(selected);
      routes = res.routes;
      selected = routes.filter((r) => !wasLoaded || previous.has(r.path)).map((r) => r.path);
    } catch (e) { if (current === generation) routeError = message(e); }
    finally { if (current === generation) routesLoading = false; }
  }
  async function loadData(space = slug, current = generation, manage = canDeploy, initial = false) {
    if (initial) dataLoading = true;
    const results = await Promise.allSettled([staticExportApi.builds(space), staticExportApi.deployments(space), manage ? staticExportApi.targets(space) : Promise.resolve({ targets: [] as DeployTarget[] })]);
    if (current !== generation) return;
    const errors: string[] = [];
    const [b, d, t] = results;
    if (b.status === "fulfilled") { builds = b.value.builds; buildTotal = b.value.total; } else errors.push(message(b.reason));
    if (d.status === "fulfilled") { deployments = d.value.deployments; deploymentTotal = d.value.total; } else errors.push(message(d.reason));
    if (t.status === "fulfilled") targets = t.value.targets; else errors.push(message(t.reason));
    dataError = [...new Set(errors)].join(" "); dataLoading = false;
    if (!selectedBuild || !successful.some((item) => item.id === selectedBuild)) selectedBuild = successful[0]?.id ?? "";
  }
  async function loadCompatibility(space = slug, current = generation) {
    compatibilityLoading = true; compatibilityError = "";
    try { const res = await extensionsApi.list(space); if (current === generation) nodes = res.extensions.filter((e) => e.installed && e.enabled).flatMap((e) => e.node_types ?? []); }
    catch (e) { if (current === generation) compatibilityError = message(e); }
    finally { if (current === generation) compatibilityLoading = false; }
  }
  $effect(() => {
    if (!pending || dataError) return;
    const space = slug, current = generation, manage = canDeploy;
    let stopped = false;
    let timer: ReturnType<typeof setTimeout>;
    async function poll() {
      await loadData(space, current, manage);
      if (!stopped && current === generation) { historyRefresh++; timer = setTimeout(poll, 2000); }
    }
    timer = setTimeout(poll, 2000);
    return () => { stopped = true; clearTimeout(timer); };
  });
  $effect(() => {
    if (activeTab !== "history" || !slug || !canExport) return;
    const space = slug, page = historyPage, kind = historyKind, current = generation;
    historyRefresh;
    untrack(() => { void loadHistory(space, current, page, kind); });
  });
  async function loadHistory(space = slug, current = generation, page = historyPage, kind = historyKind) {
    const request = ++historyRequest;
    historyLoading = true; historyError = "";
    try {
      if (kind === "builds") { const res = await staticExportApi.builds(space, page); if (request !== historyRequest || current !== generation) return; historyBuilds = res.builds; historyTotal = res.total; }
      else { const res = await staticExportApi.deployments(space, page); if (request !== historyRequest || current !== generation) return; historyDeployments = res.deployments; historyTotal = res.total; }
      if (page > 1 && (page - 1) * 20 >= historyTotal) historyPage = Math.max(1, Math.ceil(historyTotal / 20));
    } catch (e) { if (request === historyRequest && current === generation) historyError = message(e); }
    finally { if (request === historyRequest && current === generation) historyLoading = false; }
  }
  async function startBuild() {
    const space = slug, current = generation;
    starting = true; buildError = "";
    try {
      const res = await staticExportApi.build(space, { site_url: siteURL, include_assets: true, sitemap, routes: selected });
      if (current !== generation) return;
      builds = [res.build, ...builds].slice(0, 20); buildTotal++; historyRefresh++;
    } catch (e) { if (current === generation) buildError = message(e); }
    finally { if (current === generation) starting = false; }
  }
  async function download(b: StaticBuild) {
    const current = generation; downloadID = b.id; downloadError = "";
    try { await staticExportApi.download(slug, b.id); }
    catch (e) { if (current === generation) downloadError = message(e); }
    finally { if (current === generation) downloadID = ""; }
  }
  function openTarget(target?: DeployTarget) { editing = target ? { ...target, token: "" } : { ...blankTarget(), site_url: siteURL }; targetError = ""; showTarget = true; }
  async function saveTarget() {
    const space = slug, current = generation;
    saving = true; targetError = "";
    try {
      await staticExportApi.saveTarget(space, editing);
      if (current !== generation) return;
      showTarget = false; editing = blankTarget(); toast.success("Deployment target saved"); await loadData(space, current);
    } catch (e) { if (current === generation) targetError = message(e); }
    finally { if (current === generation) saving = false; }
  }
  function confirm(kind: "deploy" | "target" | "build", target?: DeployTarget, build?: StaticBuild) { confirmation = { kind, target, build }; confirmError = ""; }
  async function perform() {
    if (!confirmation) return;
    const action = confirmation, space = slug, current = generation;
    confirming = true; confirmError = "";
    try {
      if (action.kind === "deploy" && action.target && action.build) await staticExportApi.deploy(space, action.target.id, action.build.id);
      if (action.kind === "target" && action.target) await staticExportApi.deleteTarget(space, action.target.id);
      if (action.kind === "build" && action.build) await staticExportApi.deleteBuild(space, action.build.id);
      if (current !== generation) return;
      confirmation = null; await loadData(space, current); historyRefresh++;
    } catch (e) { if (current === generation) confirmError = message(e); }
    finally { if (current === generation) confirming = false; }
  }
</script>

<div class="min-w-0 space-y-4">
  <h1 class="text-2xl font-semibold tracking-tight">Static Export</h1>
  {#if !canExport}
    <p class="py-8 text-sm text-muted-foreground">You don’t have permission to export this site.</p>
  {:else}
    <Tabs.Root bind:value={activeTab}>
      <Tabs.List class="admin-sticky-bar" aria-label="Static export sections">
        <Tabs.Trigger value="export">Export</Tabs.Trigger>
        {#if canDeploy}<Tabs.Trigger value="deploy">Deploy</Tabs.Trigger>{/if}
        <Tabs.Trigger value="history">History</Tabs.Trigger>
      </Tabs.List>
      {#if dataError}
        <div role="alert" class="mt-3 flex flex-wrap items-center gap-2 rounded-md border border-destructive/30 p-3 text-sm">
          <span class="min-w-0 flex-1 text-destructive">{dataError}</span>
          <Button size="sm" variant="outline" onclick={() => loadData()}>Retry</Button>
        </div>
      {/if}
      {#if downloadError}<p role="alert" class="mt-3 text-sm text-destructive">{downloadError} <button class="underline" onclick={() => downloadError = ""}>Dismiss</button></p>{/if}

      <Tabs.Content value="export" class="min-w-0 pt-3">
            <form class="mb-5 max-w-4xl space-y-3" onsubmit={(e) => { e.preventDefault(); void startBuild(); }}>
              <div class="flex flex-wrap items-end gap-3">
                <div class="min-w-0 flex-1 basis-64 space-y-1.5">
                  <label for="export-url" class="text-sm font-medium">Destination site URL</label>
                  <Input id="export-url" type="url" bind:value={siteURL} placeholder="https://example.com/" required disabled={starting || running} aria-describedby="url-hint" />
                </div>
                <Button type="submit" disabled={starting || running || routesLoading || !!routeError || !!dataError || dataLoading || !selected.length}>
                  {#if starting || running}<Loader2 class="mr-2 size-4 animate-spin" />{:else}<Play class="mr-2 size-4" />{/if}
                  {starting ? "Starting…" : running ? "Building…" : "Build HTML ZIP"}
                </Button>
              </div>
              <p id="url-hint" class="text-xs text-muted-foreground">Used for links and the sitemap. Include a path if the site will live in a subdirectory.</p>
              <label class="flex w-fit items-center gap-2 text-sm"><input type="checkbox" bind:checked={sitemap} disabled={starting || running} /> Generate sitemap</label>
              {#if buildError}<p role="alert" class="text-sm text-destructive">{buildError}</p>{/if}
            </form>
        <div class="grid min-w-0 gap-6 xl:grid-cols-[minmax(0,1fr)_19rem]">
          <div class="min-w-0 space-y-5">
            <section aria-labelledby="routes-title" class="min-w-0 space-y-2">
              <div class="flex flex-wrap items-center justify-between gap-2">
                <h2 id="routes-title" class="text-sm font-medium">Published routes</h2>
                <Input aria-label="Search routes" placeholder="Search routes…" bind:value={routeSearch} class="h-8 w-full sm:w-56" />
              </div>
              <div class="overflow-hidden rounded-lg border" aria-busy={routesLoading}>
                <div class="flex items-center justify-between gap-3 border-b px-3 py-2 text-xs">
                  <label class="flex items-center gap-2"><input type="checkbox" aria-label="Select all matching routes" checked={visibleRoutes.length > 0 && visibleRoutes.every((r) => selected.includes(r.path))} indeterminate={visibleRoutes.some((r) => selected.includes(r.path)) && !visibleRoutes.every((r) => selected.includes(r.path))} disabled={routesLoading || starting || running || !visibleRoutes.length} onchange={(e) => { const visible = new Set(visibleRoutes.map((r) => r.path)); selected = e.currentTarget.checked ? [...new Set([...selected, ...visible])] : selected.filter((p) => !visible.has(p)); }} /> All matching routes</label>
                  <span class="shrink-0 text-muted-foreground">{selected.length} / {routes.length} selected</span>
                </div>
                <div class="max-h-[26rem] overflow-y-auto">
                  {#if routesLoading}<p role="status" class="flex items-center gap-2 p-6 text-sm text-muted-foreground"><Loader2 class="size-4 animate-spin" /> Loading published routes…</p>
                  {:else if routeError}<div role="alert" class="space-y-2 p-4 text-sm"><p class="text-destructive">{routeError}</p><Button size="sm" variant="outline" onclick={() => loadRoutes()}>Retry routes</Button></div>
                  {:else if !routes.length}<p class="p-6 text-sm text-muted-foreground">No public routes are available for this site.</p>
                  {:else if !visibleRoutes.length}<div class="p-6 text-sm text-muted-foreground">No matching routes. <button class="underline" onclick={() => routeSearch = ""}>Clear search</button></div>
                  {:else}
                    {#each visibleRoutes as route (route.path)}
                      <label class="flex min-w-0 cursor-pointer items-center gap-3 border-b px-3 py-2.5 last:border-0 hover:bg-muted/40">
                        <input type="checkbox" value={route.path} bind:group={selected} aria-label={`Export ${route.path}`} disabled={starting || running} />
                        <code class="min-w-0 flex-1 break-all text-xs">{route.path}</code>
                        <span class="shrink-0 text-xs text-muted-foreground">{route.kind}</span>
                      </label>
                    {/each}
                  {/if}
                </div>
              </div>
              {#if selected.length < routes.length}<p class="text-xs text-muted-foreground">Links to excluded pages remain in the exported content.</p>{/if}
            </section>

            <details class="border-t pt-3">
              <summary class="cursor-pointer text-sm font-medium">Content compatibility{compatibilityIssues.length ? ` · ${compatibilityIssues.length} to review` : ""}</summary>
              <div class="mt-3 space-y-2 text-sm text-muted-foreground">
                <p>Includes the public theme, published content, approved comments, and referenced local media. Search, forms, subscriptions, and comment submission require a running Dhi server and are omitted.</p>
                <p>External media and embeds keep their original URLs.</p>
                {#if compatibilityLoading}<p role="status">Checking extensions…</p>
                {:else if compatibilityError}<div role="alert"><p class="text-destructive">Could not check extensions: {compatibilityError}</p><Button variant="outline" size="sm" class="mt-2" onclick={() => loadCompatibility()}>Retry compatibility check</Button></div>
                {:else if !nodes.length}<p>No enabled extension node types.</p>
                {:else if !compatibilityIssues.length}<p>Enabled extension nodes declare native export support.</p>
                {:else}
                  <ul class="space-y-1">{#each compatibilityIssues as node}<li><span class="text-foreground">{node.editor_label || node.name}</span> · {extensionNodeSupportModeLabel(extensionNodeSupportMode(node, "export"))}</li>{/each}</ul>
                  <p>Review the exported pages for extension placeholders.</p>
                {/if}
              </div>
            </details>
          </div>
          <section aria-labelledby="latest-title" class={`order-first min-w-0 self-start rounded-lg border p-4 xl:order-last ${!latest && !dataLoading ? "hidden xl:block" : ""}`}>
            <div class="mb-3 flex items-center justify-between gap-2"><h2 id="latest-title" class="text-sm font-medium">Latest build</h2>{#if latest}{@render status(latest.status)}{/if}</div>
            {#if dataLoading}<p role="status" class="py-4 text-sm text-muted-foreground">Loading builds…</p>
            {:else if !latest}<p class="py-4 text-sm text-muted-foreground">No builds yet. Choose a destination URL and build your site.</p>
            {:else}
              <p class="break-all text-xs text-muted-foreground">{formatDateTime(latest.created_at)}</p>
              <p class="mt-2 break-all text-sm">{latest.options.site_url}</p>
              {#if latest.status === "building"}<p role="status" class="mt-3 flex items-center gap-2 text-sm"><Loader2 class="size-4 animate-spin" /> Rendering pages and bundling assets…</p>
              {:else if latest.status === "error"}<p role="alert" class="mt-3 break-words text-sm text-destructive">{latest.error}</p>
              {:else}
                <p class="mt-3 text-sm text-muted-foreground">{latest.pages} pages · {latest.assets} assets<br />{size(latest.size)} · {(latest.duration_ms / 1000).toFixed(1)}s</p>
                <Button class="mt-4 w-full" disabled={!!downloadID} onclick={() => download(latest)}>{#if downloadID === latest.id}<Loader2 class="mr-2 size-4 animate-spin" />{:else}<Download class="mr-2 size-4" />{/if}Download ZIP</Button>
                {#if canDeploy}<Button variant="outline" class="mt-2 w-full" onclick={() => { selectedBuild = latest.id; activeTab = "deploy"; }}>Deploy this build</Button>{/if}
              {/if}
              <Button variant="link" class="mt-2 h-auto px-0" onclick={() => { historyKind = "builds"; historyPage = 1; activeTab = "history"; }}>Build history</Button>
            {/if}
          </section>
        </div>
      </Tabs.Content>

      {#if canDeploy}
        <Tabs.Content value="deploy" class="min-w-0 space-y-4 pt-3">
          <div class="flex flex-wrap items-end justify-between gap-3">
            <div class="min-w-0 space-y-1.5">
              <label for="deploy-build" class="text-sm font-medium">Build to deploy</label>
              <select id="deploy-build" class="h-9 w-full max-w-full rounded-md border bg-background px-3 text-sm sm:w-96" bind:value={selectedBuild} disabled={!successful.length || dataLoading}>
                {#if !successful.length}<option value="">No successful builds</option>{/if}
                {#each successful as b}<option value={b.id}>{formatDateTime(b.created_at)} · {b.pages} pages</option>{/each}
              </select>
            </div>
            <Button onclick={() => openTarget()} disabled={dataLoading || !!dataError}><Plus class="mr-2 size-4" />Add target</Button>
          </div>
          {#if chosenBuild}<p class="break-all text-xs text-muted-foreground">{chosenBuild.options.site_url} · {size(chosenBuild.size)}</p>
          {:else if !dataLoading}<p class="text-sm text-muted-foreground">Build an HTML ZIP in Export before deploying.</p>{/if}
          {#if dataLoading}<p role="status" class="py-8 text-sm text-muted-foreground">Loading deployment targets…</p>
          {:else if !targets.length}<div class="rounded-lg border border-dashed px-4 py-8 text-center"><p class="text-sm font-medium">No deployment targets</p><p class="mt-1 text-sm text-muted-foreground">Connect an existing Cloudflare Worker, Netlify site, or Vercel project.</p></div>
          {:else}
            <div class="divide-y rounded-lg border">
              {#each targets as target (target.id)}
                {@const recent = deployments.find((d) => d.target_id === target.id)}
                {@const busy = recent?.status === "deploying"}
                {@const mismatch = chosenBuild && !sameURL(chosenBuild.options.site_url, target.site_url)}
                <div class="flex min-w-0 flex-wrap items-center gap-3 p-4">
                  <div class="min-w-0 flex-1 basis-56 space-y-1">
                    <div class="flex flex-wrap items-center gap-2"><h2 class="break-words text-sm font-medium">{target.name}</h2><span class="text-xs text-muted-foreground">{providerName(target.provider)}</span>{#if recent}{@render status(recent.status)}{/if}</div>
                    <p class="break-all text-xs text-muted-foreground">{target.project}{target.account ? ` · ${target.account}` : ""}</p>
                    <a href={target.site_url} target="_blank" rel="noreferrer" class="inline-flex max-w-full items-center gap-1 break-all text-sm underline underline-offset-2">{target.site_url}<ExternalLink class="size-3 shrink-0" /></a>
                    {#if recent}<p class="text-xs text-muted-foreground">{formatDateTime(recent.created_at)}</p>{/if}
                    {#if recent?.error}<p class="break-words text-sm text-destructive">{recent.error}</p>{/if}
                    {#if mismatch}<p class="text-xs text-muted-foreground">Build for this target’s URL first. <button class="underline" onclick={() => { siteURL = target.site_url; activeTab = "export"; }}>Use this URL</button></p>{/if}
                  </div>
                  <div class="flex shrink-0 items-center gap-1">
                    <Button size="sm" disabled={!chosenBuild || busy || mismatch || !!dataError} onclick={() => chosenBuild && confirm("deploy", target, chosenBuild)}>{#if busy}<Loader2 class="mr-1.5 size-4 animate-spin" />Deploying…{:else}Deploy{/if}</Button>
                    <Button size="icon" variant="ghost" aria-label={`Edit ${target.name}`} disabled={busy} onclick={() => openTarget(target)}><Pencil class="size-4" /></Button>
                    <Button size="icon" variant="ghost" aria-label={`Remove ${target.name}`} disabled={busy} onclick={() => confirm("target", target)}><Trash2 class="size-4" /></Button>
                  </div>
                </div>
              {/each}
            </div>
          {/if}
        </Tabs.Content>
      {/if}

      <Tabs.Content value="history" class="min-w-0 space-y-3 pt-3">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div class="flex items-center gap-2"><label for="history-kind" class="text-sm">Show</label><select id="history-kind" class="h-9 rounded-md border bg-background px-3 text-sm" bind:value={historyKind} onchange={() => historyPage = 1}><option value="builds">Builds</option><option value="deployments">Deployments</option></select></div>
          {#if historyLoading}<span role="status" class="flex items-center gap-2 text-xs text-muted-foreground"><Loader2 class="size-3.5 animate-spin" />Loading history…</span>{/if}
        </div>
        {#if historyError}<div role="alert" class="space-y-2 rounded-md border border-destructive/30 p-3"><p class="text-sm text-destructive">{historyError}</p><Button size="sm" variant="outline" onclick={() => loadHistory()}>Retry history</Button></div>
        {:else}
          <div class="divide-y rounded-lg border" aria-busy={historyLoading}>
            {#if historyKind === "builds"}
              {#each historyBuilds as b (b.id)}
                <div class="flex min-w-0 flex-wrap items-center gap-3 p-3 sm:p-4">
                  <div class="min-w-0 flex-1 basis-56 space-y-1">
                    <div class="flex flex-wrap items-center gap-2">{@render status(b.status)}<span class="text-sm">{b.status === "success" ? `${b.pages} pages · ${size(b.size)}` : `${b.options.routes.length} routes`}</span></div>
                    <p class="text-xs text-muted-foreground">{formatDateTime(b.created_at)} · {(b.duration_ms / 1000).toFixed(1)}s</p><p class="break-all text-xs text-muted-foreground">{b.options.site_url}</p>
                    {#if b.error}<p class="break-words text-sm text-destructive">{b.error}</p>{/if}
                    <details><summary class="w-fit cursor-pointer text-xs text-muted-foreground">Build settings</summary><div class="mt-2 space-y-1 text-xs"><p class="break-all font-mono">{b.id}</p><p>Media included · Sitemap {b.options.sitemap ? "on" : "off"}</p><ul class="max-h-40 overflow-auto font-mono">{#each b.options.routes as route}<li class="break-all">{route}</li>{/each}</ul></div></details>
                  </div>
                  <div class="flex shrink-0 items-center gap-1">
                    {#if b.status === "success"}<Button variant="outline" size="sm" disabled={!!downloadID} onclick={() => download(b)}>{#if downloadID === b.id}<Loader2 class="mr-1.5 size-4 animate-spin" />{:else}<Download class="mr-1.5 size-4" />{/if}ZIP</Button>{/if}
                    {#if b.status === "success" && canDeploy}<Button variant="outline" size="sm" onclick={() => { historicalBuild = b; selectedBuild = b.id; activeTab = "deploy"; }}>Deploy</Button>{/if}
                    {#if b.status === "error"}<Button variant="outline" size="sm" onclick={() => { siteURL = b.options.site_url; sitemap = b.options.sitemap; selected = b.options.routes.filter((p) => routes.some((r) => r.path === p)); activeTab = "export"; }}>Use settings</Button>{/if}
                    <Button variant="ghost" size="icon" aria-label={`Delete build ${formatDateTime(b.created_at)}`} disabled={b.status === "building" || deployments.some((d) => d.build_id === b.id && d.status === "deploying")} onclick={() => confirm("build", undefined, b)}><Trash2 class="size-4" /></Button>
                  </div>
                </div>
              {:else}<p class="px-4 py-10 text-center text-sm text-muted-foreground">{historyLoading ? "Loading builds…" : "No builds yet."}</p>{/each}
            {:else}
              {#each historyDeployments as d (d.id)}
                <div class="flex min-w-0 flex-wrap items-center gap-3 p-3 sm:p-4"><div class="min-w-0 flex-1 space-y-1"><div class="flex flex-wrap items-center gap-2"><span class="break-words text-sm font-medium">{d.target_name}</span>{@render status(d.status)}</div><p class="text-xs text-muted-foreground">{providerName(d.provider)} · {formatDateTime(d.created_at)}</p><p class="break-all font-mono text-xs text-muted-foreground">{d.build_id}</p>{#if d.error}<p class="break-words text-sm text-destructive">{d.error}</p>{/if}</div>{#if d.status === "success"}<a class="inline-flex items-center gap-1 text-sm underline" href={d.url} target="_blank" rel="noreferrer">Open site<ExternalLink class="size-3.5" /></a>{/if}</div>
              {:else}<p class="px-4 py-10 text-center text-sm text-muted-foreground">{historyLoading ? "Loading deployments…" : "No deployments yet."}</p>{/each}
            {/if}
          </div>
        {/if}
        <div class="flex flex-wrap items-center justify-between gap-2 text-xs text-muted-foreground"><span>{historyTotal} {historyKind} · Page {historyPage} of {Math.max(1, Math.ceil(historyTotal / 20))}</span><div class="flex gap-2"><Button size="sm" variant="outline" disabled={historyPage === 1 || historyLoading} onclick={() => historyPage--}>Previous</Button><Button size="sm" variant="outline" disabled={historyPage * 20 >= historyTotal || historyLoading} onclick={() => historyPage++}>Next</Button></div></div>
      </Tabs.Content>
    </Tabs.Root>
  {/if}
</div>

{#snippet status(value: string)}
  <Badge variant={value === "error" ? "destructive" : "secondary"} class="gap-1 text-xs">
    {#if value === "building" || value === "deploying"}<Loader2 class="size-3 animate-spin" />{:else if value === "success"}<CheckCircle class="size-3" />{:else}<XCircle class="size-3" />{/if}{statusLabel(value)}
  </Badge>
{/snippet}

<Dialog.Root bind:open={showTarget} onOpenChange={(open) => { if (!open) editing = blankTarget(); }}>
  <Dialog.Content showCloseButton={!saving} class="sm:max-w-lg" onInteractOutside={(e) => { if (saving) e.preventDefault(); }} onEscapeKeydown={(e) => { if (saving) e.preventDefault(); }}>
    <Dialog.Header><Dialog.Title>{editing.id ? "Edit deployment target" : "Add deployment target"}</Dialog.Title><Dialog.Description>Connect an existing hosting project. API tokens are stored encrypted and never returned.</Dialog.Description></Dialog.Header>
    <form onsubmit={(e) => { e.preventDefault(); void saveTarget(); }}>
      <Dialog.Body>
        <fieldset disabled={saving} class="min-w-0 space-y-3">
          <div class="space-y-1.5"><label for="target-name" class="text-sm font-medium">Name</label><Input id="target-name" bind:value={editing.name} placeholder="Production" maxlength={100} required /></div>
          <div class="space-y-1.5"><label for="target-provider" class="text-sm font-medium">Provider</label><select id="target-provider" class="h-9 w-full rounded-md border bg-background px-3 text-sm" bind:value={editing.provider} onchange={() => { editing.project = ""; editing.account = ""; editing.token = ""; }}><option value="cloudflare">Cloudflare Workers</option><option value="netlify">Netlify</option><option value="vercel">Vercel</option></select></div>
          <div class="grid gap-3 sm:grid-cols-2">
            <div class="min-w-0 space-y-1.5"><label for="target-project" class="text-sm font-medium">{editing.provider === "cloudflare" ? "Worker name" : "Project ID"}</label><Input id="target-project" bind:value={editing.project} placeholder={editing.provider === "cloudflare" ? "my-static-site" : editing.provider === "vercel" ? "prj_…" : "Project ID"} required /></div>
            {#if editing.provider !== "netlify"}<div class="min-w-0 space-y-1.5"><label for="target-account" class="text-sm font-medium">{editing.provider === "cloudflare" ? "Account ID" : "Team ID (optional)"}</label><Input id="target-account" bind:value={editing.account} required={editing.provider === "cloudflare"} /></div>{/if}
          </div>
          <div class="space-y-1.5"><label for="target-url" class="text-sm font-medium">Site URL</label><Input id="target-url" type="url" bind:value={editing.site_url} placeholder="https://example.com/" required /><p class="text-xs text-muted-foreground">Must match the URL used to build the export.</p></div>
          <div class="space-y-1.5"><label for="target-token" class="text-sm font-medium">API token{editing.id ? " (leave blank to keep)" : ""}</label><Input id="target-token" type="password" bind:value={editing.token} autocomplete="new-password" required={!editing.id} maxlength={4096} /><p class="text-xs text-muted-foreground">{editing.provider === "cloudflare" ? "Requires Workers Scripts: Edit for this account. Use a dedicated static-site Worker; deployment replaces its code and assets." : editing.provider === "netlify" ? "Use a personal access token with permission to deploy to this project." : "Use a token with deployment access to the project and team."}</p></div>
        </fieldset>
        {#if targetError}<p role="alert" class="text-sm text-destructive">{targetError}</p>{/if}
      </Dialog.Body>
      <Dialog.Footer><Button type="button" variant="outline" disabled={saving} onclick={() => showTarget = false}>Cancel</Button><Button type="submit" disabled={saving}>{#if saving}<Loader2 class="mr-2 size-4 animate-spin" />Saving…{:else}Save target{/if}</Button></Dialog.Footer>
    </form>
  </Dialog.Content>
</Dialog.Root>

<Dialog.Root open={!!confirmation} onOpenChange={(open) => { if (!open && !confirming) confirmation = null; }}>
  <Dialog.Content showCloseButton={!confirming} onInteractOutside={(e) => { if (confirming) e.preventDefault(); }} onEscapeKeydown={(e) => { if (confirming) e.preventDefault(); }}>
    <Dialog.Header>
      <Dialog.Title>{confirmation?.kind === "deploy" ? `Deploy to ${confirmation.target?.name}?` : confirmation?.kind === "target" ? "Remove deployment target?" : "Delete build?"}</Dialog.Title>
      <Dialog.Description>{confirmation?.kind === "deploy" ? `This publishes ${confirmation.build?.pages} pages to ${confirmation.target?.site_url} and replaces the current site${confirmation.target?.provider === "cloudflare" ? " and Worker code" : ""}.` : confirmation?.kind === "target" ? "Removes the saved connection and token. The hosted site and past deployment records remain." : "Permanently deletes this archive and its deployment history. The hosted site remains."}</Dialog.Description>
    </Dialog.Header>
    <Dialog.Body>
      {#if confirmError}<p role="alert" class="text-sm text-destructive">{confirmError}</p>{/if}
    </Dialog.Body>
    <Dialog.Footer><Button variant="outline" disabled={confirming} onclick={() => confirmation = null}>Cancel</Button><Button variant={confirmation?.kind === "deploy" ? "default" : "destructive"} disabled={confirming} onclick={perform}>{#if confirming}<Loader2 class="mr-2 size-4 animate-spin" />Working…{:else}{confirmation?.kind === "deploy" ? "Deploy build" : confirmation?.kind === "target" ? "Remove target" : "Delete build"}{/if}</Button></Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>
