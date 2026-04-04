<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import { assetsApi, type Asset } from "$lib/api/assets";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import * as Dialog from "$lib/components/ui/dialog";
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
  import { Badge } from "$lib/components/ui/badge";
  import { Switch } from "$lib/components/ui/switch";
  import {
    Upload,
    Search,
    Image,
    FileText,
    Film,
    Music,
    File as FileIcon,
    X,
    Loader2,
    Trash2,
    Copy,
    ExternalLink,
    FolderOpen,
    CheckSquare,
    Save,
    Info,
  } from "@lucide/svelte";

  let assets: Asset[] = $state([]);
  let loading = $state(true);
  let uploading = $state(false);
  let uploadProgress = $state(0);
  let searchQuery = $state("");
  let activeFilter = $state("all");
  let dragOver = $state(false);

  // Detail panel
  let selectedAsset = $state<Asset | null>(null);
  let showDetail = $state(false);

  // Delete
  let showDeleteDialog = $state(false);
  let deleting = $state(false);

  // Alt text editing
  let editAltText = $state("");
  let savingAlt = $state(false);

  // Bulk selection
  let bulkMode = $state(false);
  let selectedIds = $state<Set<string>>(new Set());
  let bulkDeleting = $state(false);

  // Folders (prototype)
  let currentFolder = $state("all");
  const FOLDERS = [
    { key: "all", label: "All Files" },
    { key: "images", label: "Images" },
    { key: "documents", label: "Documents" },
    { key: "uploads", label: "Uploads" },
  ];

  const FILE_FILTERS = [
    { value: "all", label: "All" },
    { value: "image", label: "Images" },
    { value: "document", label: "Documents" },
    { value: "video", label: "Video" },
    { value: "audio", label: "Audio" },
  ];

  $effect(() => {
    if (app.currentSpace) {
      loadAssets();
    }
  });

  async function loadAssets() {
    if (!app.currentSpace) return;
    loading = true;
    try {
      const res = await assetsApi.list(app.currentSpace.slug);
      assets = res.assets ?? [];
    } catch {
      toast.error("Failed to load media");
    } finally {
      loading = false;
    }
  }

  let filteredAssets = $derived.by(() => {
    let result = assets;
    if (searchQuery) {
      const q = searchQuery.toLowerCase();
      result = result.filter(
        (a) =>
          a.original_name.toLowerCase().includes(q) ||
          a.filename.toLowerCase().includes(q),
      );
    }
    if (activeFilter !== "all") {
      result = result.filter((a) => getFileCategory(a.content_type) === activeFilter);
    }
    return result;
  });

  function getFileCategory(contentType: string): string {
    if (contentType.startsWith("image/")) return "image";
    if (contentType.startsWith("video/")) return "video";
    if (contentType.startsWith("audio/")) return "audio";
    return "document";
  }

  function getFileIcon(contentType: string) {
    const cat = getFileCategory(contentType);
    if (cat === "image") return Image;
    if (cat === "video") return Film;
    if (cat === "audio") return Music;
    return FileText;
  }

  function formatBytes(bytes: number): string {
    if (bytes < 1024) return `${bytes} B`;
    if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
    return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
  }

  function isImage(asset: Asset): boolean {
    return asset.content_type.startsWith("image/");
  }

  function getAssetUrl(asset: Asset): string {
    return asset.url.startsWith("/") ? asset.url : `/${asset.url}`;
  }

  async function handleFiles(files: FileList | File[]) {
    if (!app.currentSpace) return;
    const fileArr = Array.from(files);
    if (fileArr.length === 0) return;

    uploading = true;
    uploadProgress = 0;

    let uploaded = 0;
    for (const file of fileArr) {
      try {
        await assetsApi.upload(app.currentSpace.slug, file);
        uploaded++;
        uploadProgress = Math.round((uploaded / fileArr.length) * 100);
      } catch {
        toast.error(`Failed to upload ${file.name}`);
      }
    }

    uploading = false;
    if (uploaded > 0) {
      toast.success(`${uploaded} file${uploaded > 1 ? "s" : ""} uploaded`);
      await loadAssets();
    }
  }

  function handleUploadClick() {
    const input = document.createElement("input");
    input.type = "file";
    input.multiple = true;
    input.onchange = () => {
      if (input.files) handleFiles(input.files);
    };
    input.click();
  }

  function handleDrop(e: DragEvent) {
    e.preventDefault();
    dragOver = false;
    if (e.dataTransfer?.files) {
      handleFiles(e.dataTransfer.files);
    }
  }

  function copyUrl(asset: Asset) {
    const url = `${window.location.origin}${getAssetUrl(asset)}`;
    navigator.clipboard.writeText(url);
    toast.success("URL copied to clipboard");
  }

  async function handleDelete() {
    if (!selectedAsset) return;
    deleting = true;
    toast.info("Asset delete API not yet available on the backend.");
    deleting = false;
    showDeleteDialog = false;
  }

  function toggleBulkSelect(id: string) {
    const next = new Set(selectedIds);
    if (next.has(id)) next.delete(id);
    else next.add(id);
    selectedIds = next;
  }

  async function handleBulkDelete() {
    if (selectedIds.size === 0) return;
    bulkDeleting = true;
    toast.info(`Bulk delete (${selectedIds.size} assets) — API not yet available.`);
    bulkDeleting = false;
    selectedIds = new Set();
    bulkMode = false;
  }

  function saveAltText() {
    savingAlt = true;
    toast.info("Alt text update will be saved once the backend supports asset updates.");
    savingAlt = false;
  }

  function openDetail(asset: Asset) {
    selectedAsset = asset;
    editAltText = (asset as Record<string, unknown>).alt_text as string ?? "";
    showDetail = true;
  }
</script>

<div
  class="space-y-6"
  ondragover={(e) => {
    e.preventDefault();
    dragOver = true;
  }}
  ondragleave={() => (dragOver = false)}
  ondrop={handleDrop}
  role="region"
  aria-label="Media library"
>
  <!-- Header -->
  <div class="flex items-center justify-between">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight">Media</h1>
      <p class="text-sm text-muted-foreground">
        {assets.length} file{assets.length !== 1 ? "s" : ""}
      </p>
    </div>
    <div class="flex items-center gap-2">
      <Button
        variant={bulkMode ? "default" : "outline"}
        size="sm"
        onclick={() => {
          bulkMode = !bulkMode;
          if (!bulkMode) selectedIds = new Set();
        }}
      >
        <CheckSquare class="mr-1.5 size-4" />
        Select
      </Button>
      <Button onclick={handleUploadClick} disabled={uploading}>
        {#if uploading}
          <Loader2 class="mr-2 size-4 animate-spin" />
          Uploading {uploadProgress}%
        {:else}
          <Upload class="mr-2 size-4" />
          Upload
        {/if}
      </Button>
    </div>
  </div>

  <!-- Toolbar -->
  <div class="flex flex-wrap items-center gap-3">
    <div class="relative flex-1 sm:max-w-xs">
      <Search
        class="absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
      />
      <Input
        placeholder="Search files..."
        class="pl-9"
        value={searchQuery}
        oninput={(e) => (searchQuery = e.currentTarget.value)}
      />
    </div>
    <div class="flex rounded-lg border p-1">
      {#each FILE_FILTERS as filter}
        <button
          class="rounded-md px-3 py-1 text-sm transition-colors {activeFilter ===
          filter.value
            ? 'bg-primary text-primary-foreground'
            : 'text-muted-foreground hover:text-foreground'}"
          onclick={() => (activeFilter = filter.value)}
        >
          {filter.label}
        </button>
      {/each}
    </div>
  </div>

  <!-- Folder browser (prototype) -->
  <div class="flex items-center gap-2 overflow-x-auto rounded-lg border bg-muted/30 p-1">
    <FolderOpen class="ml-2 size-4 shrink-0 text-muted-foreground" />
    {#each FOLDERS as folder}
      <button
        class="rounded-md px-3 py-1 text-sm whitespace-nowrap transition-colors {currentFolder === folder.key
          ? 'bg-background font-medium shadow-sm'
          : 'text-muted-foreground hover:text-foreground'}"
        onclick={() => (currentFolder = folder.key)}
      >
        {folder.label}
      </button>
    {/each}
    <p class="ml-auto pr-2 text-[10px] text-muted-foreground">
      Folder organization is a prototype — all files shown from root.
    </p>
  </div>

  <!-- Bulk actions bar -->
  {#if bulkMode && selectedIds.size > 0}
    <div class="flex items-center gap-3 rounded-lg border bg-muted/50 px-4 py-2">
      <span class="text-sm font-medium">{selectedIds.size} selected</span>
      <Button
        variant="destructive"
        size="sm"
        onclick={handleBulkDelete}
        disabled={bulkDeleting}
      >
        <Trash2 class="mr-1.5 size-3.5" />
        {bulkDeleting ? "Deleting..." : "Delete selected"}
      </Button>
      <Button
        variant="ghost"
        size="sm"
        onclick={() => (selectedIds = new Set())}
      >
        Clear
      </Button>
    </div>
  {/if}

  <!-- Upload progress -->
  {#if uploading}
    <div class="rounded-lg border bg-muted/50 p-4">
      <div class="mb-2 flex items-center justify-between text-sm">
        <span>Uploading...</span>
        <span>{uploadProgress}%</span>
      </div>
      <div class="h-2 overflow-hidden rounded-full bg-muted">
        <div
          class="h-full rounded-full bg-primary transition-all"
          style="width: {uploadProgress}%"
        ></div>
      </div>
    </div>
  {/if}

  <!-- Drag overlay -->
  {#if dragOver}
    <div
      class="fixed inset-0 z-40 flex items-center justify-center bg-background/80 backdrop-blur-sm"
    >
      <div
        class="flex flex-col items-center gap-3 rounded-lg border-2 border-dashed border-primary p-12"
      >
        <Upload class="size-12 text-primary" />
        <p class="text-lg font-semibold">Drop files to upload</p>
      </div>
    </div>
  {/if}

  <!-- Content -->
  {#if loading}
    <div class="grid gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5">
      {#each Array(8) as _}
        <div class="aspect-square animate-pulse rounded-lg bg-muted"></div>
      {/each}
    </div>
  {:else if filteredAssets.length === 0}
    <div
      class="flex flex-col items-center justify-center rounded-lg border border-dashed py-16"
    >
      <FileIcon class="mb-4 size-12 text-muted-foreground/50" />
      <h2 class="mb-1 text-lg font-semibold">
        {#if searchQuery || activeFilter !== "all"}
          No files match your filters
        {:else}
          No media yet
        {/if}
      </h2>
      <p class="mb-6 max-w-sm text-center text-sm text-muted-foreground">
        {#if searchQuery || activeFilter !== "all"}
          Try adjusting your search or filter.
        {:else}
          Upload files by clicking the button or dragging them here.
        {/if}
      </p>
      {#if !searchQuery && activeFilter === "all"}
        <Button variant="outline" onclick={handleUploadClick}>
          <Upload class="mr-2 size-4" />
          Upload files
        </Button>
      {/if}
    </div>
  {:else}
    <div class="grid gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5">
      {#each filteredAssets as asset (asset.id)}
        <button
          class="group relative overflow-hidden rounded-lg border text-left transition-all hover:ring-2 hover:ring-primary {bulkMode && selectedIds.has(asset.id) ? 'ring-2 ring-primary' : ''}"
          onclick={() => {
            if (bulkMode) {
              toggleBulkSelect(asset.id);
            } else {
              openDetail(asset);
            }
          }}
        >
          {#if bulkMode}
            <div class="absolute left-2 top-2 z-10">
              <div class="flex size-5 items-center justify-center rounded border bg-background {selectedIds.has(asset.id) ? 'border-primary bg-primary' : 'border-input'}">
                {#if selectedIds.has(asset.id)}
                  <CheckSquare class="size-3 text-primary-foreground" />
                {/if}
              </div>
            </div>
          {/if}
          {#if isImage(asset)}
            <div class="aspect-square bg-muted">
              <img
                src={getAssetUrl(asset)}
                alt={asset.original_name}
                class="size-full object-cover"
                loading="lazy"
              />
            </div>
          {:else}
            {@const Icon = getFileIcon(asset.content_type)}
            <div
              class="flex aspect-square items-center justify-center bg-muted"
            >
              <Icon class="size-10 text-muted-foreground" />
            </div>
          {/if}
          <div class="p-2">
            <p class="truncate text-xs font-medium">
              {asset.original_name}
            </p>
            <p class="text-[10px] text-muted-foreground">
              {formatBytes(asset.size_bytes)}
            </p>
          </div>
        </button>
      {/each}
    </div>
  {/if}
</div>

<!-- Asset detail dialog -->
<Dialog.Root bind:open={showDetail}>
  <Dialog.Content class="sm:max-w-lg">
    <Dialog.Header>
      <Dialog.Title class="truncate">
        {selectedAsset?.original_name ?? "Asset"}
      </Dialog.Title>
    </Dialog.Header>

    {#if selectedAsset}
      <div class="space-y-4">
        <!-- Preview -->
        {#if isImage(selectedAsset)}
          <div class="overflow-hidden rounded-lg border bg-muted">
            <img
              src={getAssetUrl(selectedAsset)}
              alt={selectedAsset.original_name}
              class="mx-auto max-h-64 object-contain"
            />
          </div>
        {:else}
          {@const Icon = getFileIcon(selectedAsset.content_type)}
          <div
            class="flex items-center justify-center rounded-lg border bg-muted py-12"
          >
            <Icon class="size-16 text-muted-foreground" />
          </div>
        {/if}

        <!-- Alt text -->
        {#if isImage(selectedAsset)}
          <div class="space-y-2">
            <label for="alt-text" class="text-sm font-medium">Alt text</label>
            <div class="flex gap-2">
              <Input
                id="alt-text"
                placeholder="Describe this image for accessibility"
                bind:value={editAltText}
                class="flex-1"
              />
              <Button
                variant="outline"
                size="sm"
                onclick={saveAltText}
                disabled={savingAlt}
              >
                {#if savingAlt}
                  <Loader2 class="size-4 animate-spin" />
                {:else}
                  <Save class="size-4" />
                {/if}
              </Button>
            </div>
          </div>
        {/if}

        <!-- Metadata -->
        <div class="space-y-2 text-sm">
          <div class="flex justify-between">
            <span class="text-muted-foreground">File name</span>
            <span class="truncate pl-4 font-medium">
              {selectedAsset.original_name}
            </span>
          </div>
          <div class="flex justify-between">
            <span class="text-muted-foreground">Type</span>
            <span>{selectedAsset.content_type}</span>
          </div>
          <div class="flex justify-between">
            <span class="text-muted-foreground">Size</span>
            <span>{formatBytes(selectedAsset.size_bytes)}</span>
          </div>
          {#if selectedAsset.width && selectedAsset.height}
            <div class="flex justify-between">
              <span class="text-muted-foreground">Dimensions</span>
              <span>{selectedAsset.width} × {selectedAsset.height}</span>
            </div>
          {/if}
          <div class="flex justify-between">
            <span class="text-muted-foreground">Uploaded</span>
            <span>
              {new Date(selectedAsset.created_at).toLocaleDateString()}
            </span>
          </div>
          <div class="flex justify-between">
            <span class="text-muted-foreground">ID</span>
            <span class="font-mono text-xs">
              {selectedAsset.id}
            </span>
          </div>
        </div>

        <!-- Usage info -->
        <div class="rounded-lg border bg-muted/30 p-3">
          <div class="flex items-center gap-2 text-sm font-medium">
            <Info class="size-4 text-muted-foreground" />
            Usage
          </div>
          <p class="mt-1 text-xs text-muted-foreground">
            Asset usage tracking will be available once the backend supports querying entries
            that reference this asset. Currently, search for the asset ID in entry fields manually.
          </p>
        </div>

        <!-- Actions -->
        <div class="flex gap-2">
          <Button
            variant="outline"
            size="sm"
            class="flex-1"
            onclick={() => copyUrl(selectedAsset!)}
          >
            <Copy class="mr-2 size-4" />
            Copy URL
          </Button>
          <a
            href={getAssetUrl(selectedAsset)}
            target="_blank"
            rel="noopener noreferrer"
            class="inline-flex flex-1 items-center justify-center rounded-md border border-input bg-background px-3 py-1 text-sm font-medium hover:bg-accent hover:text-accent-foreground"
          >
            <ExternalLink class="mr-2 size-4" />
            Open
          </a>
          <Button
            variant="outline"
            size="sm"
            class="text-destructive hover:text-destructive"
            onclick={() => (showDeleteDialog = true)}
          >
            <Trash2 class="size-4" />
          </Button>
        </div>
      </div>
    {/if}
  </Dialog.Content>
</Dialog.Root>

<!-- Delete confirmation -->
<AlertDialog.Root bind:open={showDeleteDialog}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>Delete asset</AlertDialog.Title>
      <AlertDialog.Description>
        Are you sure you want to delete "{selectedAsset?.original_name}"? This
        cannot be undone.
      </AlertDialog.Description>
    </AlertDialog.Header>
    <AlertDialog.Footer>
      <AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
      <AlertDialog.Action
        class="bg-destructive text-destructive-foreground hover:bg-destructive/90"
        onclick={handleDelete}
        disabled={deleting}
      >
        {deleting ? "Deleting..." : "Delete"}
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>
