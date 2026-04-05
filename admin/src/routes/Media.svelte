<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import {
    ASSET_TRANSFORM_PRESETS,
    assetsApi,
    assetSupportsTransforms,
    assetUrl,
    type Asset,
    type AssetTransformPresetKey,
  } from "$lib/api/assets";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import * as Dialog from "$lib/components/ui/dialog";
  import * as AlertDialog from "$lib/components/ui/alert-dialog";
  import { Badge } from "$lib/components/ui/badge";
  import {
    Upload,
    Search,
    Image,
    FileText,
    Film,
    Music,
    File as FileIcon,
    Loader2,
    Trash2,
    Copy,
    ExternalLink,
    FolderOpen,
    FolderPlus,
    CheckSquare,
    Save,
    Info,
    ChevronRight,
    Home,
    Wand2,
    Link2,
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

  // Metadata editing
  let editOriginalName = $state("");
  let editAltText = $state("");
  let editFolderPath = $state("");
  let savingAlt = $state(false);
  let transformPreset = $state<AssetTransformPresetKey>("detail");
  let transformWidth = $state("960");
  let transformFormat = $state<"original" | "jpeg" | "png">("original");

  // Bulk selection
  let bulkMode = $state(false);
  let selectedIds = $state<Set<string>>(new Set());
  let bulkDeleting = $state(false);
  let bulkMoving = $state(false);

  // Folders
  let currentFolder = $state("all");
  let newFolderPath = $state("");
  let customFolders = $state<string[]>([]);

  // Upload dialog
  let showUploadDialog = $state(false);
  let pendingFiles = $state<File[]>([]);
  let uploadFolderPath = $state("");
  let uploadNameOverride = $state("");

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
    if (currentFolder === "root") {
      result = result.filter((a) => !a.folder_path);
    } else if (currentFolder !== "all") {
      result = result.filter((a) => a.folder_path === currentFolder);
    }
    return result;
  });

  let allFolderPaths = $derived.by(() => {
    const seen = new Set<string>();
    const out: string[] = [];

    const register = (folderPath?: string) => {
      const normalized = normalizeFolderPath(folderPath ?? "");
      if (!normalized) return;

      let cursor = "";
      for (const segment of normalized.split("/")) {
        cursor = cursor ? `${cursor}/${segment}` : segment;
        if (seen.has(cursor)) continue;
        seen.add(cursor);
        out.push(cursor);
      }
    };

    for (const folder of customFolders) register(folder);
    for (const asset of assets) register(asset.folder_path);

    return out.sort((left, right) => left.localeCompare(right));
  });

  let childFolders = $derived.by(() => {
    const base = currentFolder === "all" || currentFolder === "root" ? "" : currentFolder;
    const children = new Map<string, { path: string; label: string; directCount: number; totalCount: number }>();

    for (const folder of allFolderPaths) {
      const parent = getParentFolder(folder);
      if (parent !== base) continue;

      const label = folder.split("/").at(-1) ?? folder;
      children.set(folder, {
        path: folder,
        label,
        directCount: assets.filter((asset) => asset.folder_path === folder).length,
        totalCount: assets.filter((asset) => isAssetInFolderTree(asset, folder)).length,
      });
    }

    return [...children.values()].sort((left, right) => left.label.localeCompare(right.label));
  });

  let breadcrumbs = $derived.by(() => {
    if (currentFolder === "all") {
      return [{ key: "all", label: "All Files" }];
    }

    const out = [{ key: "root", label: "Root" }];
    if (currentFolder === "root") return out;

    let cursor = "";
    for (const segment of currentFolder.split("/")) {
      cursor = cursor ? `${cursor}/${segment}` : segment;
      out.push({ key: cursor, label: segment });
    }
    return out;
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

  let selectedPreviewUrl = $derived.by(() => {
    if (!selectedAsset) return "";
    if (!assetSupportsTransforms(selectedAsset)) {
      return assetUrl(selectedAsset);
    }
    return assetUrl(selectedAsset, { preset: transformPreset });
  });

  let customTransformUrl = $derived.by(() => {
    if (!selectedAsset) return "";
    const width = Number.parseInt(transformWidth, 10);
    return assetUrl(selectedAsset, {
      width: Number.isFinite(width) && width > 0 ? width : undefined,
      format: transformFormat,
    });
  });

  let activeUploadTargetLabel = $derived.by(() => {
    if (uploadFolderPath === "" || uploadFolderPath === "root") return "Root";
    return uploadFolderPath;
  });

  let currentFolderUploadTarget = $derived.by(() => {
    if (currentFolder === "all" || currentFolder === "root") return "";
    return currentFolder;
  });

  function openUploadDialog(files: FileList | File[]) {
    const fileArr = Array.from(files);
    if (fileArr.length === 0) return;

    pendingFiles = fileArr;
    uploadFolderPath = currentFolderUploadTarget;
    uploadNameOverride = fileArr.length === 1 ? fileArr[0].name : "";
    showUploadDialog = true;
  }

  async function performUpload(files: File[], folderPath: string, originalName?: string) {
    if (!app.currentSpace || files.length === 0) return;
    uploading = true;
    uploadProgress = 0;

    let uploaded = 0;
    const uploadFolder = normalizeFolderPath(folderPath);
    const trimmedOverride = originalName?.trim();
    for (const file of files) {
      try {
        await assetsApi.upload(app.currentSpace.slug, file, {
          folderPath: uploadFolder,
          originalName: files.length === 1 ? trimmedOverride : undefined,
        });
        uploaded++;
        uploadProgress = Math.round((uploaded / files.length) * 100);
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

  async function confirmUpload() {
    if (pendingFiles.length === 0) return;
    await performUpload(pendingFiles, uploadFolderPath, uploadNameOverride);
    pendingFiles = [];
    uploadFolderPath = currentFolderUploadTarget;
    uploadNameOverride = "";
    showUploadDialog = false;
  }

  function handleUploadClick() {
    const input = document.createElement("input");
    input.type = "file";
    input.multiple = true;
    input.onchange = () => {
      if (input.files) openUploadDialog(input.files);
    };
    input.click();
  }

  function handleDrop(e: DragEvent) {
    e.preventDefault();
    dragOver = false;
    if (e.dataTransfer?.files) {
      void performUpload(Array.from(e.dataTransfer.files), currentFolderUploadTarget);
    }
  }

  function copyUrl(asset: Asset, url = assetUrl(asset)) {
    navigator.clipboard.writeText(`${window.location.origin}${url}`);
    toast.success("URL copied to clipboard");
  }

  function copyTransformUrl(url: string) {
    navigator.clipboard.writeText(`${window.location.origin}${url}`);
    toast.success("URL copied to clipboard");
  }

  function openUrl(url: string) {
    window.open(url, "_blank", "noopener,noreferrer");
  }

  async function handleDelete() {
    if (!selectedAsset) return;
    deleting = true;
    try {
      if (!app.currentSpace) return;
      await assetsApi.delete(app.currentSpace.slug, selectedAsset.id);
      toast.success("Asset deleted");
      showDeleteDialog = false;
      showDetail = false;
      selectedAsset = null;
      await loadAssets();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to delete asset");
    } finally {
      deleting = false;
    }
  }

  function toggleBulkSelect(id: string) {
    const next = new Set(selectedIds);
    if (next.has(id)) next.delete(id);
    else next.add(id);
    selectedIds = next;
  }

  async function handleBulkDelete() {
    if (selectedIds.size === 0) return;
    if (!app.currentSpace) return;
    bulkDeleting = true;
    try {
      const failures: string[] = [];
      const failedIds = new Set<string>();
      for (const id of selectedIds) {
        try {
          await assetsApi.delete(app.currentSpace.slug, id);
        } catch (err) {
          failedIds.add(id);
          failures.push(err instanceof Error ? err.message : `Failed to delete asset ${id}`);
        }
      }

      await loadAssets();
      if (failures.length === 0) {
        toast.success(`Deleted ${selectedIds.size} asset${selectedIds.size === 1 ? "" : "s"}`);
        selectedIds = new Set();
        bulkMode = false;
        return;
      }

      toast.error(failures[0]);
      if (failures.length < selectedIds.size) {
        toast.success(`Deleted ${selectedIds.size - failures.length} asset${selectedIds.size - failures.length === 1 ? "" : "s"}`);
      }
      selectedIds = failedIds;
    } finally {
      bulkDeleting = false;
    }
  }

  function normalizeFolderPath(value: string): string {
    return value
      .trim()
      .replaceAll("\\", "/")
      .replace(/^\/+|\/+$/g, "")
      .split("/")
      .map((part) =>
        part
          .trim()
          .toLowerCase()
          .replace(/[^a-z0-9_-]+/g, "-")
          .replace(/^-+|-+$/g, ""),
      )
      .filter(Boolean)
      .join("/");
  }

  function getParentFolder(folderPath: string): string {
    const parts = folderPath.split("/");
    if (parts.length <= 1) return "";
    return parts.slice(0, -1).join("/");
  }

  function isAssetInFolderTree(asset: Asset, folderPath: string): boolean {
    const value = asset.folder_path?.trim();
    return value === folderPath || value?.startsWith(`${folderPath}/`) === true;
  }

  function getFolderCreateTarget(): string {
    if (currentFolder === "all" || currentFolder === "root") return "";
    return currentFolder;
  }

  function resolveNewFolderPath(input: string): string {
    const normalized = normalizeFolderPath(input);
    if (!normalized) return "";

    const base = getFolderCreateTarget();
    if (!base || normalized.includes("/")) return normalized;
    return `${base}/${normalized}`;
  }

  async function saveAssetMetadata() {
    if (!selectedAsset || !app.currentSpace) return;
    savingAlt = true;
    try {
      const normalizedFolder = normalizeFolderPath(editFolderPath);
      const res = await assetsApi.update(app.currentSpace.slug, selectedAsset.id, {
        original_name: editOriginalName.trim(),
        alt_text: editAltText.trim(),
        folder_path: normalizedFolder,
      });
      selectedAsset = res.asset;
      editOriginalName = res.asset.original_name;
      editAltText = res.asset.alt_text ?? "";
      editFolderPath = res.asset.folder_path ?? "";
      if (normalizedFolder) {
        customFolders = Array.from(new Set([...customFolders, normalizedFolder]));
      }
      await loadAssets();
      toast.success("Asset details saved");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to save asset details");
    } finally {
      savingAlt = false;
    }
  }

  async function moveSelectedToFolder(folderPath: string) {
    if (!app.currentSpace || selectedIds.size === 0) return;
    bulkMoving = true;
    try {
      const normalizedFolder = normalizeFolderPath(folderPath);
      await Promise.all(
        [...selectedIds].map((id) =>
          assetsApi.update(app.currentSpace!.slug, id, { folder_path: normalizedFolder }),
        ),
      );
      if (normalizedFolder) {
        customFolders = Array.from(new Set([...customFolders, normalizedFolder]));
      }
      toast.success(`Moved ${selectedIds.size} asset${selectedIds.size === 1 ? "" : "s"}`);
      await loadAssets();
      selectedIds = new Set();
      bulkMode = false;
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to move selected assets");
    } finally {
      bulkMoving = false;
    }
  }

  function createFolder() {
    const normalized = resolveNewFolderPath(newFolderPath);
    if (!normalized) {
      toast.error("Folder name is required");
      return;
    }
    customFolders = Array.from(new Set([...customFolders, normalized]));
    currentFolder = normalized;
    newFolderPath = "";
    toast.success(`Folder "${normalized}" ready`);
  }

  function openDetail(asset: Asset) {
    selectedAsset = asset;
    editOriginalName = asset.original_name;
    editAltText = asset.alt_text ?? "";
    editFolderPath = asset.folder_path ?? "";
    transformPreset = "detail";
    transformWidth = "960";
    transformFormat = "original";
    showDetail = true;
  }

  function openFolder(folderPath: string) {
    currentFolder = folderPath || "root";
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

  <!-- Folder browser -->
  <div class="space-y-3 rounded-lg border bg-muted/30 p-3">
    <div class="flex flex-wrap items-center gap-2">
      <FolderOpen class="size-4 shrink-0 text-muted-foreground" />
      {#each breadcrumbs as crumb, index}
        <button
          class="inline-flex items-center gap-1 rounded-md px-2 py-1 text-sm transition-colors {currentFolder === crumb.key
            ? 'bg-background font-medium shadow-sm'
            : 'text-muted-foreground hover:text-foreground'}"
          onclick={() => (currentFolder = crumb.key)}
        >
          {#if index === 0 && crumb.key === "all"}
            <Home class="size-3.5" />
          {/if}
          {crumb.label}
        </button>
        {#if index < breadcrumbs.length - 1}
          <ChevronRight class="size-3.5 text-muted-foreground" />
        {/if}
      {/each}
      {#if currentFolder !== "all"}
        <Button variant="ghost" size="sm" class="h-7" onclick={() => (currentFolder = "all")}>
          View all
        </Button>
      {/if}
    </div>

    <div class="flex flex-wrap items-center gap-2">
      <Button
        variant={currentFolder === "root" ? "default" : "outline"}
        size="sm"
        onclick={() => (currentFolder = "root")}
      >
        Root
        <span class="ml-1 text-[10px] text-muted-foreground">
          {assets.filter((asset) => !asset.folder_path).length}
        </span>
      </Button>
      {#if childFolders.length > 0}
        {#each childFolders as folder}
          <button
            class="inline-flex items-center gap-2 rounded-md border bg-background px-3 py-1.5 text-sm transition-colors hover:border-primary/40 hover:text-foreground"
            onclick={() => openFolder(folder.path)}
          >
            <FolderOpen class="size-3.5 text-muted-foreground" />
            <span>{folder.label}</span>
            <span class="text-[10px] text-muted-foreground">
              {folder.directCount} direct
            </span>
            <span class="text-[10px] text-muted-foreground">
              {folder.totalCount} total
            </span>
          </button>
        {/each}
      {:else if currentFolder !== "all"}
        <p class="text-xs text-muted-foreground">No child folders here yet.</p>
      {/if}
    </div>

    <div class="flex flex-wrap items-center gap-2">
      <Input
        class="h-8 w-44 text-xs"
        placeholder={currentFolder === "all" || currentFolder === "root" ? "new-folder" : "child-folder"}
        bind:value={newFolderPath}
        onkeydown={(event) => {
          if (event.key === "Enter") {
            event.preventDefault();
            createFolder();
          }
        }}
      />
      <Button variant="outline" size="sm" class="h-8" onclick={createFolder}>
        <FolderPlus class="mr-1.5 size-3.5" />
        Create folder
      </Button>
      <p class="text-xs text-muted-foreground">
        Use a simple name to create a child folder here, or a slash path to create nested folders directly.
      </p>
    </div>
  </div>

  <!-- Bulk actions bar -->
  {#if bulkMode && selectedIds.size > 0}
    <div class="flex items-center gap-3 rounded-lg border bg-muted/50 px-4 py-2">
      <span class="text-sm font-medium">{selectedIds.size} selected</span>
      <Button
        variant="outline"
        size="sm"
        onclick={() => moveSelectedToFolder(currentFolder === "all" || currentFolder === "root" ? "" : currentFolder)}
        disabled={bulkMoving}
      >
        <FolderOpen class="mr-1.5 size-3.5" />
        {bulkMoving
          ? "Moving..."
          : currentFolder === "all"
            ? "Move to root"
            : currentFolder === "root"
              ? "Move to root"
              : `Move to ${currentFolder}`}
      </Button>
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
        <p class="text-lg font-semibold">Drop files to upload to {currentFolderUploadTarget || "root"}</p>
        <p class="text-sm text-muted-foreground">
          Drag-and-drop uploads immediately into the folder you are viewing.
        </p>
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
        {:else if currentFolder !== "all"}
          This folder does not have any files yet. Upload here or move assets into it.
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
                src={assetSupportsTransforms(asset)
                  ? assetUrl(asset, { preset: "thumb" })
                  : assetUrl(asset)}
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
            <div class="flex items-center justify-between gap-2">
              <p class="text-[10px] text-muted-foreground">
                {formatBytes(asset.size_bytes)}
              </p>
              {#if asset.folder_path}
                <Badge variant="outline" class="max-w-[90px] truncate text-[9px]">
                  {asset.folder_path}
                </Badge>
              {/if}
            </div>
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
              src={selectedPreviewUrl}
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

        <!-- Metadata editing -->
        <div class="space-y-3">
          <div class="space-y-2">
            <label for="original-name" class="text-sm font-medium">File name</label>
            <Input
              id="original-name"
              placeholder="hero-banner.jpg"
              bind:value={editOriginalName}
            />
          </div>

          {#if isImage(selectedAsset)}
            <div class="space-y-2">
              <label for="alt-text" class="text-sm font-medium">Alt text</label>
              <Input
                id="alt-text"
                placeholder="Describe this image for accessibility"
                bind:value={editAltText}
                class="flex-1"
              />
            </div>
          {/if}

          <div class="space-y-2">
            <label for="folder-path" class="text-sm font-medium">Folder</label>
            <Input
              id="folder-path"
              placeholder="product-shots/homepage"
              bind:value={editFolderPath}
            />
            <p class="text-xs text-muted-foreground">
              Use nested paths with slashes. Leave empty to keep the asset in root.
            </p>
          </div>

          <Button
            variant="outline"
            size="sm"
            onclick={saveAssetMetadata}
            disabled={savingAlt}
          >
            {#if savingAlt}
              <Loader2 class="mr-2 size-4 animate-spin" />
              Saving...
            {:else}
              <Save class="mr-2 size-4" />
              Save details
            {/if}
          </Button>
        </div>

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
            <span class="text-muted-foreground">Folder</span>
            <span>{selectedAsset.folder_path || "Root"}</span>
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
            Delete protection is now enforced on the backend. If an entry still references this
            asset, deletion will be blocked until the content is updated.
          </p>
        </div>

        {#if isImage(selectedAsset)}
          {@const assetForTransforms = selectedAsset}
          <div class="space-y-3 rounded-lg border bg-muted/20 p-3">
            <div class="flex items-center gap-2 text-sm font-medium">
              <Wand2 class="size-4 text-muted-foreground" />
              Image transforms
            </div>

            {#if assetSupportsTransforms(assetForTransforms)}
              <div class="grid gap-3 sm:grid-cols-2">
                {#each ASSET_TRANSFORM_PRESETS as preset}
                  <div class="overflow-hidden rounded-lg border bg-background">
                    <div class="aspect-[4/3] bg-muted">
                      <img
                        src={assetUrl(assetForTransforms, { preset: preset.key })}
                        alt={`${assetForTransforms.original_name} ${preset.label}`}
                        class="size-full object-cover"
                        loading="lazy"
                      />
                    </div>
                    <div class="space-y-2 p-3">
                      <div class="flex items-center justify-between">
                        <div>
                          <p class="text-sm font-medium">{preset.label}</p>
                          <p class="text-xs text-muted-foreground">{preset.width}px wide</p>
                        </div>
                        <Badge variant={transformPreset === preset.key ? "default" : "outline"}>
                          {preset.key}
                        </Badge>
                      </div>
                      <div class="flex gap-2">
                        <Button
                          variant="outline"
                          size="sm"
                          class="flex-1"
                          onclick={() => {
                            transformPreset = preset.key;
                            transformWidth = String(preset.width);
                          }}
                        >
                          Preview
                        </Button>
                        <Button
                          variant="outline"
                          size="sm"
                          onclick={() => copyTransformUrl(assetUrl(assetForTransforms, { preset: preset.key }))}
                        >
                          <Link2 class="size-3.5" />
                        </Button>
                        <Button
                          variant="outline"
                          size="sm"
                          onclick={() => openUrl(assetUrl(assetForTransforms, { preset: preset.key }))}
                        >
                          <ExternalLink class="size-3.5" />
                        </Button>
                      </div>
                    </div>
                  </div>
                {/each}
              </div>

              <div class="space-y-3 rounded-lg border bg-background p-3">
                <div class="flex flex-wrap items-end gap-3">
                  <div class="space-y-1">
                    <label for="custom-width" class="text-xs font-medium text-muted-foreground">
                      Custom width
                    </label>
                    <Input id="custom-width" class="w-28" bind:value={transformWidth} />
                  </div>
                  <div class="space-y-1">
                    <label for="custom-format" class="text-xs font-medium text-muted-foreground">
                      Output format
                    </label>
                    <select
                      id="custom-format"
                      bind:value={transformFormat}
                      class="flex h-10 rounded-md border border-input bg-background px-3 py-2 text-sm"
                    >
                      <option value="original">Original format</option>
                      <option value="jpeg">JPEG</option>
                      <option value="png">PNG</option>
                    </select>
                  </div>
                  <Button variant="outline" size="sm" onclick={() => copyTransformUrl(customTransformUrl)}>
                    Copy custom URL
                  </Button>
                  <Button variant="outline" size="sm" onclick={() => openUrl(customTransformUrl)}>
                    Open custom
                  </Button>
                </div>
                <div class="overflow-hidden rounded-lg border bg-muted">
                  <img
                    src={customTransformUrl}
                    alt={`${assetForTransforms.original_name} custom transform`}
                    class="mx-auto max-h-56 object-contain"
                    loading="lazy"
                  />
                </div>
                <p class="text-xs text-muted-foreground">
                  Presets and width-based variants use stable query URLs while the original upload remains immutable.
                </p>
              </div>
            {:else}
              <p class="text-xs text-muted-foreground">
                Transforms are available for JPEG and PNG uploads. SVG, GIF, video, and audio files keep their original delivery path.
              </p>
            {/if}
          </div>
        {/if}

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
            href={assetUrl(selectedAsset)}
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

<Dialog.Root bind:open={showUploadDialog}>
  <Dialog.Content class="sm:max-w-lg">
    <Dialog.Header>
      <Dialog.Title>Upload files</Dialog.Title>
      <Dialog.Description>
        Review the destination folder before uploading. You can also rename a single file here.
      </Dialog.Description>
    </Dialog.Header>

    <div class="space-y-4">
      <div class="rounded-lg border bg-muted/20 p-3">
        <p class="text-sm font-medium">
          {pendingFiles.length} file{pendingFiles.length === 1 ? "" : "s"} ready to upload
        </p>
        <p class="mt-1 text-xs text-muted-foreground">
          Destination: {activeUploadTargetLabel}
        </p>
      </div>

      <div class="space-y-2">
        <label for="upload-folder-path" class="text-sm font-medium">Target folder</label>
        <Input
          id="upload-folder-path"
          placeholder="product-shots/homepage"
          bind:value={uploadFolderPath}
        />
        <p class="text-xs text-muted-foreground">
          Leave empty to upload into root. The current open folder is preselected for convenience.
        </p>
      </div>

      {#if pendingFiles.length === 1}
        <div class="space-y-2">
          <label for="upload-name-override" class="text-sm font-medium">File name</label>
          <Input
            id="upload-name-override"
            bind:value={uploadNameOverride}
          />
          <p class="text-xs text-muted-foreground">
            Rename the asset before upload if you want cleaner media names.
          </p>
        </div>
      {:else if pendingFiles.length > 1}
        <div class="rounded-lg border bg-muted/20 p-3 text-xs text-muted-foreground">
          Batch uploads keep each file’s current name so we don’t accidentally rename the wrong asset.
        </div>
      {/if}

      {#if pendingFiles.length > 0}
        <div class="space-y-2">
          <p class="text-sm font-medium">Upload queue</p>
          <div class="max-h-48 space-y-2 overflow-y-auto rounded-lg border p-3">
            {#each pendingFiles as file}
              <div class="flex items-center justify-between gap-3 text-sm">
                <span class="truncate">{file.name}</span>
                <span class="shrink-0 text-xs text-muted-foreground">
                  {formatBytes(file.size)}
                </span>
              </div>
            {/each}
          </div>
        </div>
      {/if}
    </div>

    <Dialog.Footer>
      <Button
        variant="outline"
        onclick={() => {
          if (uploading) return;
          showUploadDialog = false;
          pendingFiles = [];
          uploadFolderPath = currentFolderUploadTarget;
          uploadNameOverride = "";
        }}
      >
        Cancel
      </Button>
      <Button onclick={confirmUpload} disabled={uploading || pendingFiles.length === 0}>
        {#if uploading}
          <Loader2 class="mr-2 size-4 animate-spin" />
          Uploading {uploadProgress}%
        {:else}
          <Upload class="mr-2 size-4" />
          Start upload
        {/if}
      </Button>
    </Dialog.Footer>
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
