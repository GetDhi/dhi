<script lang="ts">
  import { formatDateTime as regionalFormatDateTime } from "$lib/regional/index.svelte";
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import { extensionsApi, type ExtensionNodeType } from "$lib/api/extensions";
  import {
    BUILTIN_DOCUMENT_NODE_DEFINITIONS,
    builtinDocumentNodeSurfaceSummary,
  } from "$lib/editor/document-node-support";
  import {
    extensionNodeSupportLabel,
    extensionNodeSupportLevel,
    extensionNodeSupportMode,
    extensionNodeSupportModeLabel,
  } from "$lib/editor/extension-nodes";
  import {
    auditExtensionNodes,
    extensionLevelSummary,
    extensionSupportLevelBadgeVariant,
    extensionSurfaceAuditSummary,
    extensionSurfaceModeCount,
    extensionSurfaceSummary,
  } from "$lib/editor/extension-support-audit";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import { Badge } from "$lib/components/ui/badge";
  import { Separator } from "$lib/components/ui/separator";
  import * as Card from "$lib/components/ui/card";
  import * as Tabs from "$lib/components/ui/tabs";
  import * as Select from "$lib/components/ui/select";
  import * as Switch from "$lib/components/ui/switch";
  import * as Dialog from "$lib/components/ui/dialog";
  import {
    Download,
    Play,
    Settings,
    Globe,
    FolderArchive,
    Loader2,
    CheckCircle,
    XCircle,
    Clock,
    FileText,
    Code,
    Rocket,
    ExternalLink,
    Link2,
    Plus,
    Trash2,
    Copy,
    RotateCcw,
    Package,
  } from "@lucide/svelte";

  let activeTab = $state("export");
  let extensionNodes = $state<ExtensionNodeType[]>([]);
  let extensionSummaryLoading = $state(false);

  // --- Export Configuration ---
  let outputFormat = $state("html");
  let includeAssets = $state(true);
  let minifyOutput = $state(true);
  let generateSitemap = $state(true);
  let customBasePath = $state("/");

  // Route selection
  interface ExportRoute {
    path: string;
    collection: string;
    type: "collection" | "single" | "custom";
    enabled: boolean;
  }

  let exportRoutes = $state<ExportRoute[]>([
    { path: "/", collection: "", type: "single", enabled: true },
    ...app.collections.map((c) => ({
      path: `/${c.name}`,
      collection: c.name,
      type: "collection" as const,
      enabled: true,
    })),
  ]);

  let customRoutePath = $state("");

  function addCustomRoute() {
    if (!customRoutePath.trim()) return;
    exportRoutes = [
      ...exportRoutes,
      { path: customRoutePath.trim(), collection: "", type: "custom", enabled: true },
    ];
    customRoutePath = "";
  }

  function removeRoute(path: string) {
    exportRoutes = exportRoutes.filter((r) => r.path !== path);
  }

  // --- Build Status ---
  type BuildStatus = "idle" | "building" | "success" | "error";
  let buildStatus = $state<BuildStatus>("idle");
  let buildProgress = $state(0);
  let buildLog = $state<string[]>([]);
  let buildResult = $state<{
    pages: number;
    assets: number;
    size: string;
    duration: string;
  } | null>(null);

  async function startBuild() {
    buildStatus = "building";
    buildProgress = 0;
    buildLog = [];
    buildResult = null;

    const steps = [
      "Initializing build...",
      "Resolving routes...",
      `Found ${exportRoutes.filter((r) => r.enabled).length} routes to export`,
      "Fetching collection data...",
      "Rendering pages...",
      "Processing assets...",
      includeAssets ? "Copying media files..." : "Skipping assets (disabled)",
      minifyOutput ? "Minifying HTML/CSS/JS..." : "Skipping minification",
      generateSitemap ? "Generating sitemap.xml..." : "Skipping sitemap",
      "Creating ZIP archive...",
      "Build complete!",
    ];

    for (let i = 0; i < steps.length; i++) {
      await new Promise((r) => setTimeout(r, 300 + Math.random() * 400));
      buildLog = [...buildLog, steps[i]];
      buildProgress = Math.round(((i + 1) / steps.length) * 100);
    }

    buildStatus = "success";
    buildResult = {
      pages: exportRoutes.filter((r) => r.enabled).length * 3,
      assets: includeAssets ? 24 : 0,
      size: "2.4 MB",
      duration: "3.2s",
    };
  }

  function downloadBuild() {
    toast.info("Download not available in prototype mode");
  }

  // --- Build History ---
  interface BuildHistoryItem {
    id: string;
    status: "success" | "error";
    pages: number;
    size: string;
    duration: string;
    triggeredBy: string;
    timestamp: string;
  }

  let buildHistory = $state<BuildHistoryItem[]>([
    {
      id: "b1",
      status: "success",
      pages: 42,
      size: "2.1 MB",
      duration: "2.8s",
      triggeredBy: "Manual",
      timestamp: new Date(Date.now() - 86400000).toISOString(),
    },
    {
      id: "b2",
      status: "success",
      pages: 38,
      size: "1.9 MB",
      duration: "2.5s",
      triggeredBy: "Auto (webhook)",
      timestamp: new Date(Date.now() - 172800000).toISOString(),
    },
    {
      id: "b3",
      status: "error",
      pages: 0,
      size: "—",
      duration: "0.4s",
      triggeredBy: "Manual",
      timestamp: new Date(Date.now() - 604800000).toISOString(),
    },
  ]);

  // --- Deploy Integrations ---
  interface DeployTarget {
    id: string;
    name: string;
    provider: "netlify" | "vercel" | "s3" | "custom";
    configured: boolean;
    webhookUrl: string;
    lastDeployed?: string;
  }

  let deployTargets = $state<DeployTarget[]>([
    {
      id: "d1",
      name: "Production",
      provider: "vercel",
      configured: true,
      webhookUrl: "https://api.vercel.com/v1/integrations/deploy/prj_xxx",
      lastDeployed: new Date(Date.now() - 86400000).toISOString(),
    },
    {
      id: "d2",
      name: "Staging",
      provider: "netlify",
      configured: true,
      webhookUrl: "https://api.netlify.com/build_hooks/abc123",
      lastDeployed: new Date(Date.now() - 172800000).toISOString(),
    },
  ]);

  let showAddDeploy = $state(false);
  let newDeployName = $state("");
  let newDeployProvider = $state("vercel");
  let newDeployWebhook = $state("");
  let deploying = $state<string | null>(null);

  function addDeployTarget() {
    if (!newDeployName || !newDeployWebhook) return;
    deployTargets = [
      ...deployTargets,
      {
        id: `d${Date.now()}`,
        name: newDeployName,
        provider: newDeployProvider as DeployTarget["provider"],
        configured: true,
        webhookUrl: newDeployWebhook,
      },
    ];
    showAddDeploy = false;
    newDeployName = "";
    newDeployProvider = "vercel";
    newDeployWebhook = "";
    toast.success("Deploy target added");
  }

  async function triggerDeploy(target: DeployTarget) {
    deploying = target.id;
    await new Promise((r) => setTimeout(r, 1000));
    const idx = deployTargets.findIndex((t) => t.id === target.id);
    if (idx >= 0) deployTargets[idx].lastDeployed = new Date().toISOString();
    deploying = null;
    toast.success(`Deploy triggered for ${target.name}`);
  }

  function removeDeployTarget(id: string) {
    deployTargets = deployTargets.filter((t) => t.id !== id);
    toast.success("Deploy target removed");
  }

  function providerIcon(provider: string) {
    switch (provider) {
      case "vercel":
        return "V";
      case "netlify":
        return "N";
      case "s3":
        return "S3";
      default:
        return "W";
    }
  }

  function formatDate(iso: string) {
    return regionalFormatDateTime(iso);
  }

  let extensionAudit = $derived(auditExtensionNodes(extensionNodes));
  let exportAuditSummary = $derived(
    extensionSurfaceSummary(extensionAudit, "export", "Export render"),
  );
  let restoreAuditSummary = $derived(extensionSurfaceSummary(extensionAudit, "restore"));
  let exportFallbackCount = $derived(
    extensionSurfaceModeCount(extensionAudit, "export", "fallback"),
  );
  let restoreFallbackCount = $derived(
    extensionSurfaceModeCount(extensionAudit, "restore", "fallback"),
  );
  let exportMissingCount = $derived(extensionSurfaceModeCount(extensionAudit, "export", "none"));
  let restoreMissingCount = $derived(extensionSurfaceModeCount(extensionAudit, "restore", "none"));
  let nonNativeExportNodes = $derived(
    extensionNodes.filter(
      (node) =>
        extensionNodeSupportMode(node, "export") !== "native" ||
        extensionNodeSupportMode(node, "restore") !== "native",
    ),
  );

  $effect(() => {
    if (app.currentSpace?.slug) {
      void loadExtensionSummary();
    }
  });

  async function loadExtensionSummary() {
    extensionSummaryLoading = true;
    try {
      const res = await extensionsApi.list(app.currentSpace!.slug);
      extensionNodes = (res.extensions ?? [])
        .filter((extension) => extension.installed && extension.enabled)
        .flatMap((extension) => extension.node_types ?? []);
    } catch {
      extensionNodes = [];
    } finally {
      extensionSummaryLoading = false;
    }
  }
</script>

<div class="space-y-6">
  <div>
    <h1 class="text-2xl font-semibold tracking-tight">Static Export</h1>
    <p class="text-sm text-muted-foreground">
      Generate static sites from your content and deploy anywhere
    </p>
  </div>

  <Tabs.Root bind:value={activeTab}>
    <Tabs.List class="admin-sticky-bar">
      <Tabs.Trigger value="export">
        <Package class="mr-1.5 size-4" />
        Export
      </Tabs.Trigger>
      <Tabs.Trigger value="deploy">
        <Rocket class="mr-1.5 size-4" />
        Deploy
      </Tabs.Trigger>
      <Tabs.Trigger value="history">
        <Clock class="mr-1.5 size-4" />
        History
      </Tabs.Trigger>
    </Tabs.List>

    <!-- Export tab -->
    <Tabs.Content value="export" class="space-y-6 pt-4">
      <div class="grid gap-6 lg:grid-cols-3">
        <!-- Configuration -->
        <div class="space-y-4 lg:col-span-2">
          <!-- Output format -->
          <Card.Root>
            <Card.Header>
              <Card.Title class="text-sm">Output Configuration</Card.Title>
            </Card.Header>
            <Card.Content class="space-y-4">
              <div class="grid gap-4 sm:grid-cols-2">
                <div class="space-y-2">
                  <span class="text-sm font-medium">Output Format</span>
                  <Select.Root
                    type="single"
                    value={outputFormat}
                    onValueChange={(v) => {
                      if (v) outputFormat = v;
                    }}
                  >
                    <Select.Trigger>
                      {outputFormat === "html"
                        ? "Static HTML"
                        : outputFormat === "next"
                          ? "Next.js"
                          : "Hugo"}
                    </Select.Trigger>
                    <Select.Content>
                      <Select.Item value="html">Static HTML</Select.Item>
                      <Select.Item value="next">Next.js (Static Export)</Select.Item>
                      <Select.Item value="hugo">Hugo</Select.Item>
                    </Select.Content>
                  </Select.Root>
                </div>
                <div class="space-y-2">
                  <label for="base-path" class="text-sm font-medium">Base Path</label>
                  <Input
                    id="base-path"
                    bind:value={customBasePath}
                    placeholder="/"
                    class="font-mono"
                  />
                </div>
              </div>

              <Separator />

              <div class="space-y-3">
                <div class="flex items-center justify-between">
                  <div>
                    <span class="text-sm font-medium">Include assets</span>
                    <p class="text-[10px] text-muted-foreground">Bundle images and media files</p>
                  </div>
                  <Switch.Root bind:checked={includeAssets} />
                </div>
                <div class="flex items-center justify-between">
                  <div>
                    <span class="text-sm font-medium">Minify output</span>
                    <p class="text-[10px] text-muted-foreground">Compress HTML, CSS, and JS</p>
                  </div>
                  <Switch.Root bind:checked={minifyOutput} />
                </div>
                <div class="flex items-center justify-between">
                  <div>
                    <span class="text-sm font-medium">Generate sitemap</span>
                    <p class="text-[10px] text-muted-foreground">Create sitemap.xml for SEO</p>
                  </div>
                  <Switch.Root bind:checked={generateSitemap} />
                </div>
              </div>
            </Card.Content>
          </Card.Root>

          <!-- Routes -->
          <Card.Root>
            <Card.Header>
              <div class="flex items-center justify-between">
                <Card.Title class="text-sm">Routes to Export</Card.Title>
                <Badge variant="secondary" class="text-[10px]">
                  {exportRoutes.filter((r) => r.enabled).length} enabled
                </Badge>
              </div>
            </Card.Header>
            <Card.Content class="space-y-3">
              {#each exportRoutes as route}
                <div class="flex items-center gap-3">
                  <Switch.Root bind:checked={route.enabled} />
                  <code class="flex-1 text-sm">{route.path}</code>
                  <Badge variant="outline" class="text-[10px]">
                    {route.type}
                  </Badge>
                  {#if route.type === "custom"}
                    <Button
                      variant="ghost"
                      size="sm"
                      class="size-6 p-0"
                      onclick={() => removeRoute(route.path)}
                    >
                      <Trash2 class="size-3 text-destructive" />
                    </Button>
                  {/if}
                </div>
              {/each}

              <div class="flex gap-2 pt-2">
                <Input
                  placeholder="/custom-route"
                  bind:value={customRoutePath}
                  class="font-mono text-xs"
                  onkeydown={(e) => {
                    if (e.key === "Enter") addCustomRoute();
                  }}
                />
                <Button
                  variant="outline"
                  size="sm"
                  onclick={addCustomRoute}
                  disabled={!customRoutePath.trim()}
                >
                  <Plus class="mr-1 size-3" />
                  Add
                </Button>
              </div>
            </Card.Content>
          </Card.Root>

          <Card.Root>
            <Card.Header>
              <Card.Title class="text-sm">Content Compatibility</Card.Title>
            </Card.Header>
            <Card.Content class="space-y-3">
              <div class="rounded-lg border bg-muted/20 px-3 py-3 text-xs text-muted-foreground">
                <div class="flex flex-wrap items-center gap-2">
                  <p class="font-medium text-foreground">Built-in document nodes</p>
                  <Badge variant="default">{BUILTIN_DOCUMENT_NODE_DEFINITIONS.length} native</Badge>
                </div>
                <p class="mt-2 leading-5">
                  {builtinDocumentNodeSurfaceSummary()}.
                </p>
                <div class="mt-2 flex flex-wrap gap-2">
                  {#each BUILTIN_DOCUMENT_NODE_DEFINITIONS as node}
                    <Badge variant="outline" class="text-[10px]">{node.label}</Badge>
                  {/each}
                </div>
              </div>
              {#if extensionSummaryLoading}
                <div class="flex items-center gap-2 text-sm text-muted-foreground">
                  <Loader2 class="size-4 animate-spin" />
                  Checking enabled extension nodes…
                </div>
              {:else if extensionNodes.length === 0}
                <div
                  class="rounded-lg border border-dashed px-3 py-3 text-sm text-muted-foreground"
                >
                  No enabled extension nodes detected for this space. Static export will rely only
                  on the built-in document node contract above.
                </div>
              {:else}
                <div class="flex flex-wrap gap-2">
                  <Badge variant="default">{extensionAudit.complete} complete</Badge>
                  <Badge variant="secondary">{extensionAudit.partial} partial</Badge>
                  <Badge variant="outline">{extensionAudit.unsupported} unsupported</Badge>
                </div>
                {#if extensionLevelSummary(extensionAudit)}
                  <p class="text-xs text-muted-foreground">
                    {extensionLevelSummary(extensionAudit)}
                  </p>
                {/if}
                {#if extensionSurfaceAuditSummary(extensionAudit)}
                  <p class="text-xs text-muted-foreground">
                    {extensionSurfaceAuditSummary(extensionAudit)}
                  </p>
                {/if}
                <div class="flex flex-wrap gap-2 text-[10px]">
                  {#if exportAuditSummary}
                    <Badge variant="outline">{exportAuditSummary}</Badge>
                  {/if}
                  {#if restoreAuditSummary}
                    <Badge variant="outline">{restoreAuditSummary}</Badge>
                  {/if}
                </div>
                <p class="text-xs leading-5 text-muted-foreground">
                  Export preserves partial and unsupported extension nodes as explicit placeholders
                  instead of dropping them, so generated output stays honest about unsupported
                  content contracts.
                </p>
                {#if extensionAudit.partial > 0 || extensionAudit.unsupported > 0}
                  <div
                    class="rounded-lg border border-amber-300/60 bg-amber-50 px-3 py-3 text-xs text-amber-950"
                  >
                    <p class="font-medium">Review before shipping</p>
                    <p class="mt-1 leading-5 text-amber-900/85">
                      {extensionAudit.partial > 0
                        ? `${extensionAudit.partial} partial node type${extensionAudit.partial === 1 ? "" : "s"}`
                        : ""}
                      {extensionAudit.partial > 0 && extensionAudit.unsupported > 0 ? " and " : ""}
                      {extensionAudit.unsupported > 0
                        ? `${extensionAudit.unsupported} unsupported node type${extensionAudit.unsupported === 1 ? "" : "s"}`
                        : ""}
                      {" "}will export in preserved placeholder form, with
                      {" "}{exportFallbackCount} export placeholder surface{exportFallbackCount ===
                      1
                        ? ""
                        : "s"}
                      {#if exportMissingCount > 0}
                        {" "}and {exportMissingCount} missing export surface{exportMissingCount ===
                        1
                          ? ""
                          : "s"}
                      {/if}
                      .
                    </p>
                    {#if restoreFallbackCount > 0 || restoreMissingCount > 0}
                      <p class="mt-1 leading-5 text-amber-900/85">
                        Restore parity still depends on {restoreFallbackCount} placeholder restore surface{restoreFallbackCount ===
                        1
                          ? ""
                          : "s"}
                        {#if restoreMissingCount > 0}
                          {" "}and {restoreMissingCount} missing restore surface{restoreMissingCount ===
                          1
                            ? ""
                            : "s"}
                        {/if}
                        .
                      </p>
                    {/if}
                    <div class="mt-2 flex flex-wrap gap-2">
                      {#each nonNativeExportNodes as node}
                        <Badge
                          variant={extensionSupportLevelBadgeVariant(
                            extensionNodeSupportLevel(node),
                          )}
                          class="text-[10px]"
                        >
                          {node.editor_label || node.name}: {extensionNodeSupportLabel(
                            extensionNodeSupportLevel(node),
                          )}
                          {" "}· export {extensionNodeSupportModeLabel(
                            extensionNodeSupportMode(node, "export"),
                          ).toLowerCase()}
                          {" "}· restore {extensionNodeSupportModeLabel(
                            extensionNodeSupportMode(node, "restore"),
                          ).toLowerCase()}
                        </Badge>
                      {/each}
                    </div>
                  </div>
                {/if}
              {/if}
            </Card.Content>
          </Card.Root>
        </div>

        <!-- Build panel -->
        <div class="space-y-4">
          <Card.Root>
            <Card.Header>
              <Card.Title class="text-sm">Build</Card.Title>
            </Card.Header>
            <Card.Content class="space-y-4">
              {#if buildStatus === "idle"}
                <div class="flex flex-col items-center py-4">
                  <FolderArchive class="mb-3 size-10 text-muted-foreground/30" />
                  <p class="text-sm text-muted-foreground">Ready to build</p>
                </div>
                <Button class="w-full" onclick={startBuild}>
                  <Play class="mr-2 size-4" />
                  Start Build
                </Button>
              {:else if buildStatus === "building"}
                <div class="space-y-3">
                  <div class="flex items-center gap-2">
                    <Loader2 class="size-4 animate-spin text-primary" />
                    <span class="text-sm font-medium">Building...</span>
                    <span class="ml-auto text-sm font-mono text-muted-foreground">
                      {buildProgress}%
                    </span>
                  </div>
                  <div class="h-2 w-full rounded-full bg-muted">
                    <div
                      class="h-2 rounded-full bg-primary transition-all"
                      style="width: {buildProgress}%;"
                    ></div>
                  </div>
                  <div
                    class="max-h-40 overflow-y-auto rounded-md bg-muted/30 p-2 font-mono text-xs"
                  >
                    {#each buildLog as line}
                      <p class="text-muted-foreground">{line}</p>
                    {/each}
                  </div>
                </div>
              {:else if buildStatus === "success" && buildResult}
                <div class="flex flex-col items-center py-2">
                  <div
                    class="mb-3 flex size-12 items-center justify-center rounded-full bg-green-500/10"
                  >
                    <CheckCircle class="size-6 text-green-600" />
                  </div>
                  <p class="font-medium text-green-700 dark:text-green-400">Build successful</p>
                </div>

                <div class="grid grid-cols-2 gap-2">
                  <div class="rounded-md bg-muted px-3 py-2 text-center">
                    <p class="text-lg font-bold">{buildResult.pages}</p>
                    <p class="text-[10px] text-muted-foreground">Pages</p>
                  </div>
                  <div class="rounded-md bg-muted px-3 py-2 text-center">
                    <p class="text-lg font-bold">{buildResult.assets}</p>
                    <p class="text-[10px] text-muted-foreground">Assets</p>
                  </div>
                  <div class="rounded-md bg-muted px-3 py-2 text-center">
                    <p class="text-lg font-bold">{buildResult.size}</p>
                    <p class="text-[10px] text-muted-foreground">Total size</p>
                  </div>
                  <div class="rounded-md bg-muted px-3 py-2 text-center">
                    <p class="text-lg font-bold">{buildResult.duration}</p>
                    <p class="text-[10px] text-muted-foreground">Duration</p>
                  </div>
                </div>

                <div class="flex gap-2">
                  <Button class="flex-1" onclick={downloadBuild}>
                    <Download class="mr-2 size-4" />
                    Download ZIP
                  </Button>
                  <Button
                    variant="outline"
                    onclick={() => {
                      buildStatus = "idle";
                      buildResult = null;
                      buildLog = [];
                    }}
                  >
                    <RotateCcw class="size-4" />
                  </Button>
                </div>
              {:else if buildStatus === "error"}
                <div class="flex flex-col items-center py-4">
                  <div
                    class="mb-3 flex size-12 items-center justify-center rounded-full bg-red-500/10"
                  >
                    <XCircle class="size-6 text-red-500" />
                  </div>
                  <p class="font-medium text-red-500">Build failed</p>
                  <p class="mt-1 text-xs text-muted-foreground">Check the build log for details</p>
                </div>
                <Button variant="outline" class="w-full" onclick={() => (buildStatus = "idle")}>
                  Try again
                </Button>
              {/if}
            </Card.Content>
          </Card.Root>
        </div>
      </div>
    </Tabs.Content>

    <!-- Deploy tab -->
    <Tabs.Content value="deploy" class="space-y-4 pt-4">
      <div class="flex items-center justify-between">
        <p class="text-sm text-muted-foreground">
          Configure deploy targets to automatically publish your static site.
        </p>
        <Button onclick={() => (showAddDeploy = true)}>
          <Plus class="mr-2 size-4" />
          Add target
        </Button>
      </div>

      {#if deployTargets.length === 0}
        <Card.Root>
          <Card.Content class="flex flex-col items-center justify-center py-16">
            <Rocket class="mb-4 size-12 text-muted-foreground/50" />
            <h2 class="mb-1 text-lg font-semibold">No deploy targets</h2>
            <p class="mb-4 text-sm text-muted-foreground">
              Add a deploy target to publish your static site.
            </p>
            <Button onclick={() => (showAddDeploy = true)}>
              <Plus class="mr-2 size-4" />
              Add deploy target
            </Button>
          </Card.Content>
        </Card.Root>
      {:else}
        <div class="space-y-3">
          {#each deployTargets as target}
            <Card.Root>
              <Card.Content class="flex items-center justify-between py-4">
                <div class="flex items-center gap-4">
                  <div
                    class="flex size-10 items-center justify-center rounded-lg bg-muted font-bold text-sm"
                  >
                    {providerIcon(target.provider)}
                  </div>
                  <div>
                    <div class="flex items-center gap-2">
                      <p class="font-medium">{target.name}</p>
                      <Badge variant="outline" class="text-[10px] capitalize">
                        {target.provider}
                      </Badge>
                    </div>
                    <p class="text-xs text-muted-foreground">
                      {#if target.lastDeployed}
                        Last deployed {formatDate(target.lastDeployed)}
                      {:else}
                        Never deployed
                      {/if}
                    </p>
                  </div>
                </div>
                <div class="flex items-center gap-2">
                  <Button
                    size="sm"
                    disabled={deploying === target.id}
                    onclick={() => triggerDeploy(target)}
                  >
                    {#if deploying === target.id}
                      <Loader2 class="mr-1 size-3 animate-spin" />
                      Deploying...
                    {:else}
                      <Rocket class="mr-1 size-3" />
                      Deploy
                    {/if}
                  </Button>
                  <Button variant="ghost" size="sm" onclick={() => removeDeployTarget(target.id)}>
                    <Trash2 class="size-4 text-destructive" />
                  </Button>
                </div>
              </Card.Content>
            </Card.Root>
          {/each}
        </div>
      {/if}
    </Tabs.Content>

    <!-- History tab -->
    <Tabs.Content value="history" class="space-y-4 pt-4">
      {#if buildHistory.length === 0}
        <Card.Root>
          <Card.Content class="flex flex-col items-center justify-center py-12">
            <Clock class="mb-3 size-10 text-muted-foreground/50" />
            <p class="text-sm text-muted-foreground">No builds yet</p>
          </Card.Content>
        </Card.Root>
      {:else}
        <div class="space-y-2">
          {#each buildHistory as build}
            <Card.Root>
              <Card.Content class="flex items-center justify-between py-3">
                <div class="flex items-center gap-3">
                  {#if build.status === "success"}
                    <CheckCircle class="size-5 text-green-600" />
                  {:else}
                    <XCircle class="size-5 text-red-500" />
                  {/if}
                  <div>
                    <div class="flex items-center gap-2">
                      <p class="text-sm font-medium">
                        {build.status === "success" ? `${build.pages} pages` : "Build failed"}
                      </p>
                      <Badge
                        variant={build.status === "success" ? "default" : "destructive"}
                        class="text-[10px]"
                      >
                        {build.status}
                      </Badge>
                    </div>
                    <p class="text-xs text-muted-foreground">
                      {formatDate(build.timestamp)} &middot; {build.triggeredBy} &middot; {build.duration}
                    </p>
                  </div>
                </div>
                <div class="flex items-center gap-2 text-xs text-muted-foreground">
                  <span>{build.size}</span>
                  {#if build.status === "success"}
                    <Button
                      variant="ghost"
                      size="sm"
                      onclick={() =>
                        toast.info("Download not available for past builds in prototype")}
                    >
                      <Download class="size-3" />
                    </Button>
                  {/if}
                </div>
              </Card.Content>
            </Card.Root>
          {/each}
        </div>
      {/if}
    </Tabs.Content>
  </Tabs.Root>
</div>

<!-- Add Deploy Target Dialog -->
<Dialog.Root bind:open={showAddDeploy}>
  <Dialog.Content class="sm:max-w-md">
    <Dialog.Header>
      <Dialog.Title>Add Deploy Target</Dialog.Title>
      <Dialog.Description>
        Configure a webhook URL that triggers a deploy on your hosting platform.
      </Dialog.Description>
    </Dialog.Header>
    <form
      onsubmit={(e) => {
        e.preventDefault();
        addDeployTarget();
      }}
      class="space-y-4"
    >
      <div class="space-y-2">
        <label for="deploy-name" class="text-sm font-medium">Name</label>
        <Input id="deploy-name" placeholder="e.g. Production" bind:value={newDeployName} required />
      </div>
      <div class="space-y-2">
        <span class="text-sm font-medium">Provider</span>
        <Select.Root
          type="single"
          value={newDeployProvider}
          onValueChange={(v) => {
            if (v) newDeployProvider = v;
          }}
        >
          <Select.Trigger>
            {newDeployProvider === "vercel"
              ? "Vercel"
              : newDeployProvider === "netlify"
                ? "Netlify"
                : newDeployProvider === "s3"
                  ? "AWS S3"
                  : "Custom Webhook"}
          </Select.Trigger>
          <Select.Content>
            <Select.Item value="vercel">Vercel</Select.Item>
            <Select.Item value="netlify">Netlify</Select.Item>
            <Select.Item value="s3">AWS S3</Select.Item>
            <Select.Item value="custom">Custom Webhook</Select.Item>
          </Select.Content>
        </Select.Root>
      </div>
      <div class="space-y-2">
        <label for="deploy-webhook" class="text-sm font-medium">Webhook URL</label>
        <Input
          id="deploy-webhook"
          placeholder="https://api.vercel.com/v1/integrations/deploy/..."
          bind:value={newDeployWebhook}
          class="font-mono text-xs"
          required
        />
        <p class="text-xs text-muted-foreground">
          A POST request will be sent to this URL to trigger the deploy.
        </p>
      </div>
      <Dialog.Footer>
        <Button variant="outline" type="button" onclick={() => (showAddDeploy = false)}>
          Cancel
        </Button>
        <Button type="submit" disabled={!newDeployName || !newDeployWebhook}>Add target</Button>
      </Dialog.Footer>
    </form>
  </Dialog.Content>
</Dialog.Root>
