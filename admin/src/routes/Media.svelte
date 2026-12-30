<script lang="ts">
  import { formatDate as regionalFormatDate } from "$lib/regional/index.svelte";
  import { onMount } from "svelte";
  import { ToggleGroup } from "bits-ui";
  import * as Sheet from "$lib/components/ui/sheet";
  import * as Table from "$lib/components/ui/table";
  import * as DropdownMenu from "$lib/components/ui/dropdown-menu";
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import {
    ASSET_TRANSFORM_PRESETS,
    assetsApi,
    assetSupportsTransforms,
    assetUrl,
    type Asset,
    type MediaFolder,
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
    Clock,
    LayoutGrid,
    List,
    MoreHorizontal,
    ArrowRightLeft,
    Pencil,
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
  let currentFolder = $state("");
  let browserView = $state<"folders" | "recent">("folders");
  let layout = $state("grid");
  let sort = $state("newest");
  let folders = $state<MediaFolder[]>([]);
  let loadToken = 0;
  let loadedSpace = "";
  let loadError = $state("");
  const canManage = $derived(Boolean(app.currentSpace?.capabilities?.manage_assets));
  const searching = $derived(searchQuery.trim().length > 0);
  let showFolderDialog = $state(false);
  let editingFolder = $state<MediaFolder | null>(null);
  let folderParent = $state("");
  let folderBusy = $state(false);
  let deleteFolderTarget = $state<MediaFolder | null>(null);
  let showFolderDelete = $state(false);
  let showMoveDialog = $state(false);
  let moveTarget = $state("");
  let moveIDs = $state<string[]>([]);
  let showBulkDeleteDialog = $state(false);
  let newFolderPath = $state("");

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

  onMount(() => {
    readLocation();
    try {
      layout = localStorage.getItem("dhi:media-layout") === "list" ? "list" : "grid";
    } catch {
      /* Use grid when storage is unavailable. */
    }
    const changed = () => readLocation();
    window.addEventListener("popstate", changed);
    return () => window.removeEventListener("popstate", changed);
  });
  function readLocation() {
    const params = new URLSearchParams(window.location.search);
    browserView = params.get("view") === "recent" ? "recent" : "folders";
    if (browserView === "recent") sort = "newest";
    currentFolder = browserView === "recent" ? "" : (params.get("folder") ?? "");
    searchQuery = params.get("q") ?? "";
    selectedIds = new Set();
  }
  function saveLocation() {
    const url = new URL(window.location.href);
    for (const key of ["view", "folder", "q"]) url.searchParams.delete(key);
    if (browserView === "recent") url.searchParams.set("view", "recent");
    else if (currentFolder) url.searchParams.set("folder", currentFolder);
    if (searchQuery.trim()) url.searchParams.set("q", searchQuery.trim());
    if (url.href !== window.location.href) window.history.pushState(null, "", url);
  }
  function changeLayout(value: string) {
    if (!value) return;
    layout = value;
    try {
      localStorage.setItem("dhi:media-layout", value);
    } catch {
      /* Keep the layout for this visit. */
    }
  }
  $effect(() => {
    if (app.currentSpace) {
      const id = app.currentSpace.id;
      if (loadedSpace && loadedSpace !== id) {
        currentFolder = "";
        browserView = "folders";
        searchQuery = "";
        selectedIds = new Set();
        showDetail = false;
        showFolderDialog = false;
        showMoveDialog = false;
        showUploadDialog = false;
        saveLocation();
      }
      loadedSpace = id;
      void loadAssets();
    }
  });
  async function loadAssets() {
    const space = app.currentSpace;
    if (!space) return;
    const token = ++loadToken;
    loading = true;
    loadError = "";
    try {
      const [fileResponse, folderResponse] = await Promise.all([
        assetsApi.list(space.slug),
        assetsApi.folders(space.slug),
      ]);
      if (token !== loadToken || app.currentSpace?.id !== space.id) return;
      assets = fileResponse.assets ?? [];
      folders = folderResponse.folders ?? [];
      selectedIds = new Set(
        [...selectedIds].filter((id) => assets.some((asset) => asset.id === id)),
      );
      if (currentFolder && !folders.some((folder) => folder.path === currentFolder)) openFolder("");
    } catch (err) {
      if (token !== loadToken || app.currentSpace?.id !== space.id) return;
      loadError = err instanceof Error ? err.message : "Could not load media";
    } finally {
      if (token === loadToken) loading = false;
    }
  }
  const filteredAssets = $derived.by(() => {
    let result = [...assets];
    if (searching) {
      const q = searchQuery.trim().toLocaleLowerCase();
      result = result.filter(
        (asset) =>
          asset.original_name.toLocaleLowerCase().includes(q) ||
          asset.alt_text?.toLocaleLowerCase().includes(q),
      );
    } else if (browserView === "recent") {
      result.sort(
        (a, b) => Date.parse(b.created_at) - Date.parse(a.created_at) || a.id.localeCompare(b.id),
      );
      result = result.slice(0, 50);
    } else result = result.filter((asset) => (asset.folder_path ?? "") === currentFolder);
    if (activeFilter !== "all")
      result = result.filter((asset) => getFileCategory(asset.content_type) === activeFilter);
    const order = browserView === "recent" && !searching ? "newest" : sort;
    result.sort((a, b) =>
      order === "name"
        ? a.original_name.localeCompare(b.original_name)
        : order === "size"
          ? b.size_bytes - a.size_bytes
          : order === "oldest"
            ? Date.parse(a.created_at) - Date.parse(b.created_at)
            : Date.parse(b.created_at) - Date.parse(a.created_at) || a.id.localeCompare(b.id),
    );
    return result;
  });
  const allFolderPaths = $derived(
    folders.map((folder) => folder.path).sort((a, b) => a.localeCompare(b)),
  );
  const childFolders = $derived(
    browserView === "folders" && !searching
      ? folders
          .filter((folder) => getParentFolder(folder.path) === currentFolder)
          .sort((a, b) => a.path.localeCompare(b.path))
      : [],
  );
  const breadcrumbs = $derived.by(() => {
    const out = [{ key: "", label: "Media" }];
    if (browserView === "recent") return out;
    let cursor = "";
    for (const segment of currentFolder.split("/").filter(Boolean)) {
      cursor = cursor ? `${cursor}/${segment}` : segment;
      out.push({ key: cursor, label: segment });
    }
    return out;
  });
  function folderName(folder: MediaFolder) {
    return folder.path.split("/").at(-1) ?? folder.path;
  }
  function folderFileCount(folder: MediaFolder) {
    return assets.filter((asset) => isAssetInFolderTree(asset, folder.path)).length;
  }
  function openNewFolder() {
    editingFolder = null;
    newFolderPath = "";
    folderParent = currentFolder;
    showFolderDialog = true;
  }
  function editFolder(folder: MediaFolder) {
    editingFolder = folder;
    newFolderPath = folderName(folder);
    folderParent = getParentFolder(folder.path);
    showFolderDialog = true;
  }
  async function saveFolder() {
    const space = app.currentSpace;
    if (!space || !canManage || folderBusy) return;
    folderBusy = true;
    try {
      const response = editingFolder
        ? await assetsApi.updateFolder(
            space.slug,
            editingFolder.id,
            newFolderPath.trim(),
            folderParent,
          )
        : await assetsApi.createFolder(space.slug, newFolderPath.trim(), folderParent);
      if (app.currentSpace?.id !== space.id) return;
      if (
        editingFolder &&
        (currentFolder === editingFolder.path || currentFolder.startsWith(editingFolder.path + "/"))
      ) {
        currentFolder = response.folder.path + currentFolder.slice(editingFolder.path.length);
        saveLocation();
      }
      showFolderDialog = false;
      await loadAssets();
      toast.success(editingFolder ? "Folder updated" : "Folder created");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Could not save folder");
    } finally {
      folderBusy = false;
    }
  }
  async function removeFolder() {
    const folder = deleteFolderTarget,
      space = app.currentSpace;
    if (!folder || !space || folderBusy) return;
    folderBusy = true;
    try {
      await assetsApi.deleteFolder(space.slug, folder.id);
      if (app.currentSpace?.id !== space.id) return;
      showFolderDelete = false;
      await loadAssets();
      toast.success("Folder deleted");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Could not delete folder");
    } finally {
      folderBusy = false;
    }
  }
  function openMove(ids: string[]) {
    moveIDs = ids;
    moveTarget = currentFolder;
    showMoveDialog = true;
  }
  async function moveFiles() {
    const space = app.currentSpace;
    if (!space || bulkMoving) return;
    bulkMoving = true;
    try {
      await assetsApi.move(space.slug, moveIDs, moveTarget);
      if (app.currentSpace?.id !== space.id) return;
      showMoveDialog = false;
      selectedIds = new Set();
      await loadAssets();
      toast.success("Files moved");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Could not move files");
    } finally {
      bulkMoving = false;
    }
  }
  function openRecent() {
    bulkMode = false;
    sort = "newest";
    browserView = "recent";
    currentFolder = "";
    searchQuery = "";
    selectedIds = new Set();
    saveLocation();
  }
  function searchFiles(value: string) {
    searchQuery = value;
    selectedIds = new Set();
    const url = new URL(window.location.href);
    if (value.trim()) url.searchParams.set("q", value);
    else url.searchParams.delete("q");
    window.history.replaceState(null, "", url);
  }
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

  let currentFolderUploadTarget = $derived.by(() => {
    if (browserView === "recent") return "";
    return currentFolder;
  });

  function openUploadDialog(files: FileList | File[]) {
    if (!canManage || uploading) return;
    const fileArr = Array.from(files);
    if (fileArr.length === 0) return;

    pendingFiles = fileArr;
    uploadFolderPath = currentFolderUploadTarget;
    uploadNameOverride = fileArr.length === 1 ? fileArr[0].name : "";
    showUploadDialog = true;
  }

  async function performUpload(files: File[], folderPath: string, originalName?: string) {
    if (!app.currentSpace || files.length === 0) return files;
    uploading = true;
    uploadProgress = 0;

    let uploaded = 0;
    const failed: File[] = [];
    const uploadFolder = folderPath;
    const space = app.currentSpace;
    const trimmedOverride = originalName?.trim();
    for (const file of files) {
      try {
        await assetsApi.upload(space.slug, file, {
          folderPath: uploadFolder,
          originalName: files.length === 1 ? trimmedOverride : undefined,
        });
        uploaded++;
        uploadProgress = Math.round((uploaded / files.length) * 100);
      } catch {
        failed.push(file);
        toast.error(`Failed to upload ${file.name}`);
      }
    }

    uploading = false;
    if (uploaded > 0) {
      toast.success(`${uploaded} file${uploaded > 1 ? "s" : ""} uploaded`);
      await loadAssets();
    }
    return failed;
  }

  async function confirmUpload() {
    if (pendingFiles.length === 0) return;
    const failed = await performUpload(pendingFiles, uploadFolderPath, uploadNameOverride);
    pendingFiles = failed;
    if (failed.length > 0) return;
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
    if (canManage && !uploading && e.dataTransfer?.files) {
      openUploadDialog(e.dataTransfer.files);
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
      toast.error(deletionError(err));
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

  const allVisibleSelected = $derived(
    filteredAssets.length > 0 && filteredAssets.every((asset) => selectedIds.has(asset.id)),
  );
  function toggleSelectAll() {
    selectedIds = allVisibleSelected ? new Set() : new Set(filteredAssets.map((asset) => asset.id));
  }
  function activateRow(event: MouseEvent, activate: () => void) {
    if ((event.target as Element).closest('button, a, input, [role="menu"]')) return;
    activate();
  }
  function deletionError(error: unknown) {
    const message = error instanceof Error ? error.message : "Could not delete file";
    const references = message.match(/referenced by (\d+) (entries|entry)/);
    return references
      ? `Used by ${references[1]} ${references[2]}. Remove those references before deleting.`
      : message;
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
          failures.push(deletionError(err));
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
        toast.success(
          `Deleted ${selectedIds.size - failures.length} asset${selectedIds.size - failures.length === 1 ? "" : "s"}`,
        );
      }
      selectedIds = failedIds;
    } finally {
      bulkDeleting = false;
    }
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

  async function saveAssetMetadata() {
    if (!selectedAsset || !app.currentSpace) return;
    savingAlt = true;
    try {
      const normalizedFolder = editFolderPath;
      const res = await assetsApi.update(app.currentSpace.slug, selectedAsset.id, {
        original_name: editOriginalName.trim(),
        alt_text: editAltText.trim(),
        folder_path: normalizedFolder,
      });
      selectedAsset = res.asset;
      editOriginalName = res.asset.original_name;
      editAltText = res.asset.alt_text ?? "";
      editFolderPath = res.asset.folder_path ?? "";
      await loadAssets();
      toast.success("Asset details saved");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Failed to save asset details");
    } finally {
      savingAlt = false;
    }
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
    bulkMode = false;
    currentFolder = folderPath;
    browserView = "folders";
    searchQuery = "";
    selectedIds = new Set();
    showDetail = false;
    saveLocation();
  }
</script>

{#snippet FolderActions(folder: MediaFolder)}
  {#if canManage}
    <DropdownMenu.Root>
      <DropdownMenu.Trigger
        aria-label={`Actions for folder ${folderName(folder)}`}
        class="inline-flex size-8 shrink-0 items-center justify-center rounded-md hover:bg-muted"
      >
        <MoreHorizontal class="size-4" />
      </DropdownMenu.Trigger>
      <DropdownMenu.Content align="end">
        <DropdownMenu.Group>
          <DropdownMenu.Item onclick={() => editFolder(folder)}>
            <Pencil class="size-4" />Rename or move
          </DropdownMenu.Item>
          <DropdownMenu.Item
            onclick={() => {
              deleteFolderTarget = folder;
              showFolderDelete = true;
            }}
          >
            <Trash2 class="size-4" />Delete folder
          </DropdownMenu.Item>
        </DropdownMenu.Group>
      </DropdownMenu.Content>
    </DropdownMenu.Root>
  {/if}
{/snippet}

{#snippet FileActions(asset: Asset)}
  <DropdownMenu.Root>
    <DropdownMenu.Trigger
      aria-label={`Actions for ${asset.original_name}`}
      class="inline-flex size-8 shrink-0 items-center justify-center rounded-md hover:bg-muted"
    >
      <MoreHorizontal class="size-4" />
    </DropdownMenu.Trigger>
    <DropdownMenu.Content align="end">
      <DropdownMenu.Group>
        <DropdownMenu.Item onclick={() => openDetail(asset)}>
          <Info class="size-4" />Details
        </DropdownMenu.Item>
        <DropdownMenu.Item onclick={() => openFolder(asset.folder_path ?? "")}>
          <FolderOpen class="size-4" />Show in folder
        </DropdownMenu.Item>
        <DropdownMenu.Item onclick={() => copyUrl(asset)}>
          <Copy class="size-4" />Copy URL
        </DropdownMenu.Item>
        {#if canManage}
          <DropdownMenu.Item onclick={() => openMove([asset.id])}>
            <ArrowRightLeft class="size-4" />Move
          </DropdownMenu.Item>
          <DropdownMenu.Item onclick={() => openDetail(asset)}>
            <Pencil class="size-4" />Rename
          </DropdownMenu.Item>
          <DropdownMenu.Item
            onclick={() => {
              selectedAsset = asset;
              showDeleteDialog = true;
            }}
          >
            <Trash2 class="size-4" />Delete
          </DropdownMenu.Item>
        {/if}
      </DropdownMenu.Group>
    </DropdownMenu.Content>
  </DropdownMenu.Root>
{/snippet}

<div
  class="flex flex-col gap-5"
  ondragover={(e) => {
    if (canManage && e.dataTransfer?.types.includes("Files")) {
      e.preventDefault();
      dragOver = true;
    }
  }}
  ondragleave={(e) => {
    if (!e.currentTarget.contains(e.relatedTarget as Node)) dragOver = false;
  }}
  ondrop={handleDrop}
  role="region"
  aria-label="Media library"
>
  <div class="flex flex-wrap items-center justify-between gap-3">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight">Media</h1>
      <p class="text-sm text-muted-foreground">
        {assets.length} file{assets.length === 1 ? "" : "s"} in this space
      </p>
    </div>
    <div class="flex items-center gap-2">
      {#if canManage && browserView === "folders" && !searching}<Button
          variant="outline"
          onclick={openNewFolder}
          disabled={loading || uploading}
        >
          <FolderPlus data-icon="inline-start" />New folder
        </Button>{/if}
      <Button onclick={handleUploadClick} disabled={!canManage || uploading || loading}>
        <Upload data-icon="inline-start" />{uploading ? `Uploading ${uploadProgress}%` : "Upload"}
      </Button>
    </div>
  </div>
  <div class="flex flex-wrap items-center gap-3">
    <div class="relative min-w-48 flex-1 sm:max-w-sm">
      <Search
        class="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
      /><Input
        aria-label="Search media"
        placeholder="Search media across this space…"
        class="pl-9"
        value={searchQuery}
        oninput={(e) => searchFiles(e.currentTarget.value)}
      />
    </div>
    <select
      aria-label="File type"
      bind:value={activeFilter}
      onchange={() => (selectedIds = new Set())}
      class="h-9 rounded-md border border-input bg-background px-3 text-sm"
    >
      <option value="all">
        All file types
      </option>{#each FILE_FILTERS.filter((filter) => filter.value !== "all") as filter}<option
          value={filter.value}
        >
          {filter.label}
        </option>{/each}
    </select>
    {#if browserView !== "recent" || searching}<select
        aria-label="Sort files"
        bind:value={sort}
        class="h-9 rounded-md border border-input bg-background px-3 text-sm"
      >
        <option value="newest">Newest first</option><option value="oldest">
          Oldest first
        </option><option value="name">Name A–Z</option><option value="size">Largest first</option>
      </select>{/if}
    <ToggleGroup.Root
      type="single"
      value={layout}
      onValueChange={changeLayout}
      aria-label="View layout"
      class="ml-auto flex gap-1 rounded-md border p-1"
    >
      <ToggleGroup.Item
        value="grid"
        aria-label="Grid view"
        class="inline-flex size-7 items-center justify-center rounded data-[state=on]:bg-muted"
      >
        <LayoutGrid class="size-4" />
      </ToggleGroup.Item>
      <ToggleGroup.Item
        value="list"
        aria-label="List view"
        class="inline-flex size-7 items-center justify-center rounded data-[state=on]:bg-muted"
      >
        <List class="size-4" />
      </ToggleGroup.Item>
    </ToggleGroup.Root>
  </div>
  <div class="flex min-h-12 flex-wrap items-center justify-between gap-2 border-b pb-3">
    {#if bulkMode}
      <div class="flex items-center gap-2" role="region" aria-label="Selected files">
        <span class="text-sm font-medium" aria-live="polite">{selectedIds.size} selected</span>
        <Button variant="ghost" size="sm" onclick={toggleSelectAll}>
          {allVisibleSelected ? "Unselect all" : "Select all"}
        </Button>
      </div>
    {:else}<nav aria-label="Media path" class="flex min-w-0 flex-wrap items-center gap-1 text-sm">
        {#each breadcrumbs as crumb, index}
          {#if index > 0}<ChevronRight class="size-3.5 text-muted-foreground" />{/if}
          <button
            class="rounded px-1 py-1 hover:bg-muted"
            aria-current={browserView === "folders" && index === breadcrumbs.length - 1
              ? "page"
              : undefined}
            onclick={() => openFolder(crumb.key)}
          >
            {#if index === 0}<span class="font-medium">Media</span>{:else}{crumb.label}{/if}
          </button>
        {/each}
        {#if browserView === "recent"}<ChevronRight class="size-3.5 text-muted-foreground" /><span
            aria-current="page"
            class="font-medium"
          >
            Recent
          </span>{/if}
        {#if searching}<ChevronRight class="size-3.5 text-muted-foreground" /><span
            class="text-muted-foreground"
          >
            Search results across this space
          </span>{/if}
      </nav>{/if}
    <div class="flex items-center gap-2">
      {#if bulkMode}
        <Button
          variant="outline"
          size="sm"
          onclick={() => openMove([...selectedIds])}
          disabled={bulkMoving || selectedIds.size === 0}
        >
          <ArrowRightLeft data-icon="inline-start" />Move
        </Button>
        <Button
          variant="outline"
          size="sm"
          onclick={() => (showBulkDeleteDialog = true)}
          disabled={bulkDeleting || selectedIds.size === 0}
        >
          <Trash2 data-icon="inline-start" />Delete
        </Button>
      {:else}
        <Button
          variant={browserView === "recent" ? "secondary" : "ghost"}
          size="sm"
          onclick={openRecent}
        >
          <Clock data-icon="inline-start" />Recent
        </Button>{/if}
      {#if canManage}<Button
          variant={bulkMode ? "secondary" : "ghost"}
          size="sm"
          onclick={() => {
            bulkMode = !bulkMode;
            selectedIds = new Set();
          }}
          disabled={loading || (!bulkMode && filteredAssets.length === 0)}
        >
          <CheckSquare data-icon="inline-start" />{bulkMode ? "Done" : "Select"}
        </Button>{/if}
    </div>
  </div>
  {#if uploading}<p role="status" class="text-sm text-muted-foreground">
      Uploading {uploadProgress}% — keep this page open.
    </p>{/if}
  {#if dragOver}<div
      class="pointer-events-none fixed inset-0 z-40 flex items-center justify-center bg-background/90"
    >
      <div class="flex flex-col items-center gap-3 rounded-xl border-2 border-dashed p-12">
        <Upload class="size-10" />
        <p class="text-lg font-medium">Drop files to upload</p>
      </div>
    </div>{/if}
  {#if loading}
    <div class="flex justify-center py-16" role="status">
      <Loader2 class="size-6 animate-spin text-muted-foreground" /><span class="sr-only">
        Loading media
      </span>
    </div>
  {:else if loadError}
    <div role="alert" class="flex flex-col items-center gap-3 rounded-lg border py-12">
      <p>{loadError}</p>
      <Button variant="outline" onclick={loadAssets}>Try again</Button>
    </div>
  {:else if childFolders.length === 0 && filteredAssets.length === 0}
    <div
      class="flex flex-col items-center gap-3 rounded-lg border border-dashed px-4 py-16 text-center"
    >
      <FolderOpen class="size-10 text-muted-foreground" />
      <h2 class="font-medium">
        {searching || activeFilter !== "all"
          ? "No matching files"
          : browserView === "recent"
            ? "No recent uploads"
            : "This folder is empty"}
      </h2>
      {#if canManage && !searching && activeFilter === "all"}<Button
          variant="outline"
          onclick={handleUploadClick}
        >
          Upload files
        </Button>{/if}
    </div>
  {:else if layout === "list"}
    <div class="w-full overflow-x-auto">
      <Table.Root class="[&_th]:static">
        <Table.Header>
          <Table.Row>
            {#if bulkMode}<Table.Head class="w-10">
                <span class="sr-only">Selection</span>
              </Table.Head>{/if}<Table.Head>Name</Table.Head><Table.Head>
              Type
            </Table.Head><Table.Head>Size</Table.Head><Table.Head>Uploaded</Table.Head><Table.Head>
              Location
            </Table.Head><Table.Head><span class="sr-only">Actions</span></Table.Head>
          </Table.Row>
        </Table.Header>
        <Table.Body>
          {#each childFolders as folder (folder.id)}<Table.Row
              class="cursor-pointer"
              onclick={(event) => activateRow(event, () => openFolder(folder.path))}
            >
              {#if bulkMode}<Table.Cell></Table.Cell>{/if}<Table.Cell>
                <button
                  class="flex items-center gap-3 text-left font-medium hover:underline"
                  onclick={() => openFolder(folder.path)}
                >
                  <FolderOpen class="size-5 shrink-0 text-muted-foreground" />{folderName(folder)}
                </button>
              </Table.Cell><Table.Cell>Folder</Table.Cell><Table.Cell class="text-muted-foreground">
                {folderFileCount(folder)} file{folderFileCount(folder) === 1 ? "" : "s"}
              </Table.Cell><Table.Cell class="text-muted-foreground">—</Table.Cell><Table.Cell
                class="text-muted-foreground"
              >
                {getParentFolder(folder.path) || "Media"}
              </Table.Cell><Table.Cell class="w-10">{@render FolderActions(folder)}</Table.Cell>
            </Table.Row>{/each}
          {#each filteredAssets as asset (asset.id)}<Table.Row
              class="cursor-pointer"
              data-state={selectedIds.has(asset.id) ? "selected" : undefined}
              onclick={(event) =>
                activateRow(event, () =>
                  bulkMode ? toggleBulkSelect(asset.id) : openDetail(asset),
                )}
            >
              {#if bulkMode}<Table.Cell>
                  <input
                    type="checkbox"
                    aria-label={`Select ${asset.original_name}`}
                    checked={selectedIds.has(asset.id)}
                    onchange={() => toggleBulkSelect(asset.id)}
                  />
                </Table.Cell>{/if}<Table.Cell>
                <button
                  class="flex min-w-0 items-center gap-3 text-left font-medium hover:underline"
                  onclick={() => (bulkMode ? toggleBulkSelect(asset.id) : openDetail(asset))}
                >
                  {#if isImage(asset)}<img
                      src={assetSupportsTransforms(asset)
                        ? assetUrl(asset, { preset: "thumb" })
                        : assetUrl(asset)}
                      alt=""
                      class="size-9 shrink-0 rounded border bg-muted object-contain"
                      loading="lazy"
                    />{:else}{@const Icon = getFileIcon(asset.content_type)}<Icon
                      class="size-8 shrink-0 text-muted-foreground"
                    />{/if}<span class="max-w-64 truncate">{asset.original_name}</span>
                </button>
              </Table.Cell><Table.Cell class="text-muted-foreground">
                {getFileCategory(asset.content_type)}
              </Table.Cell><Table.Cell class="whitespace-nowrap text-muted-foreground">
                {formatBytes(asset.size_bytes)}
              </Table.Cell><Table.Cell class="whitespace-nowrap text-muted-foreground">
                {regionalFormatDate(asset.created_at)}
              </Table.Cell><Table.Cell>
                <button
                  class="max-w-52 truncate text-left text-sm text-muted-foreground hover:text-foreground hover:underline"
                  onclick={() => openFolder(asset.folder_path ?? "")}
                >
                  {asset.folder_path
                    ? `Media / ${asset.folder_path.split("/").join(" / ")}`
                    : "Media"}
                </button>
              </Table.Cell><Table.Cell class="w-10">{@render FileActions(asset)}</Table.Cell>
            </Table.Row>{/each}
        </Table.Body>
      </Table.Root>
    </div>
  {:else}
    {#if childFolders.length > 0}
      <div class="flex flex-col gap-3">
        <h2 class="text-sm font-medium text-muted-foreground">Folders</h2>
        <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
          {#each childFolders as folder (folder.id)}<div
              class="flex items-center gap-2 rounded-lg border p-3"
            >
              <button
                class="flex min-w-0 flex-1 items-center gap-3 text-left"
                onclick={() => openFolder(folder.path)}
              >
                <FolderOpen class="size-6 shrink-0 text-muted-foreground" /><span class="min-w-0">
                  <span class="block truncate text-sm font-medium">{folderName(folder)}</span><span
                    class="block text-xs text-muted-foreground"
                  >
                    {folderFileCount(folder)} file{folderFileCount(folder) === 1 ? "" : "s"}
                  </span>
                </span>
              </button>{@render FolderActions(folder)}
            </div>{/each}
        </div>
      </div>
    {/if}
    {#if filteredAssets.length > 0}<div class="flex flex-col gap-3">
        {#if childFolders.length > 0}<h2 class="text-sm font-medium text-muted-foreground">
            Files
          </h2>{/if}
        <div class="grid grid-cols-2 gap-4 md:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5">
          {#each filteredAssets as asset (asset.id)}<article
              class="group min-w-0 overflow-hidden rounded-lg border bg-background {selectedIds.has(
                asset.id,
              )
                ? 'ring-2 ring-primary'
                : ''}"
            >
              <div class="relative">
                {#if bulkMode}<input
                    type="checkbox"
                    class="absolute left-2 top-2 size-4"
                    aria-label={`Select ${asset.original_name}`}
                    checked={selectedIds.has(asset.id)}
                    onchange={() => toggleBulkSelect(asset.id)}
                  />{/if}<button
                  aria-label={`Open ${asset.original_name}`}
                  class="flex aspect-[4/3] w-full items-center justify-center bg-muted/40 p-3"
                  onclick={() => (bulkMode ? toggleBulkSelect(asset.id) : openDetail(asset))}
                >
                  {#if isImage(asset)}<img
                      src={assetSupportsTransforms(asset)
                        ? assetUrl(asset, { preset: "thumb" })
                        : assetUrl(asset)}
                      alt={asset.alt_text || asset.original_name}
                      class="size-full object-contain"
                      loading="lazy"
                    />{:else}{@const Icon = getFileIcon(asset.content_type)}<Icon
                      class="size-12 text-muted-foreground"
                    />{/if}
                </button>
              </div>
              <div class="flex items-start gap-1 px-3 py-2">
                <button
                  class="min-w-0 flex-1 text-left"
                  onclick={() => (bulkMode ? toggleBulkSelect(asset.id) : openDetail(asset))}
                >
                  <span class="block truncate text-sm font-medium" title={asset.original_name}>
                    {asset.original_name}
                  </span><span class="block text-xs text-muted-foreground">
                    {formatBytes(asset.size_bytes)}{#if browserView === "recent" || searching}
                      · {regionalFormatDate(asset.created_at)}{/if}
                  </span>
                </button>{@render FileActions(asset)}
              </div>
            </article>{/each}
        </div>
      </div>{/if}
  {/if}
</div>

<!-- Asset detail dialog -->
<Sheet.Root bind:open={showDetail}>
  <Sheet.Content
    side="right"
    class="p-5 data-[side=right]:w-full data-[side=right]:sm:max-w-xl"
    aria-describedby={undefined}
  >
    <Sheet.Header class="p-0 pr-10">
      <Sheet.Title class="truncate">
        {selectedAsset?.original_name ?? "Asset"}
      </Sheet.Title>
    </Sheet.Header>

    <Sheet.Body>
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
            <div class="flex items-center justify-center rounded-lg border bg-muted py-12">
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
                disabled={!canManage}
                bind:value={editOriginalName}
              />
            </div>

            {#if isImage(selectedAsset)}
              <div class="space-y-2">
                <label for="alt-text" class="text-sm font-medium">Alt text</label>
                <Input
                  id="alt-text"
                  placeholder="Describe this image for accessibility"
                  disabled={!canManage}
                  bind:value={editAltText}
                  class="flex-1"
                />
              </div>
            {/if}

            <div class="space-y-2">
              <label for="folder-path" class="text-sm font-medium">Folder</label>
              <select
                id="folder-path"
                aria-label="File folder"
                class="h-9 w-full rounded-md border border-input bg-background px-3 text-sm"
                bind:value={editFolderPath}
                disabled={!canManage}
              >
                <option value="">Media</option>{#each allFolderPaths as path}<option value={path}>
                    Media / {path.split("/").join(" / ")}
                  </option>{/each}
              </select>
            </div>

            <Button
              variant="outline"
              size="sm"
              onclick={saveAssetMetadata}
              disabled={savingAlt || !canManage}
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
                {regionalFormatDate(selectedAsset.created_at)}
              </span>
            </div>
            <div class="flex justify-between">
              <span class="text-muted-foreground">ID</span>
              <span class="font-mono text-xs">
                {selectedAsset.id}
              </span>
            </div>
          </div>

          {#if assetSupportsTransforms(selectedAsset)}
            {@const assetForTransforms = selectedAsset}
            <div class="space-y-3 rounded-lg border bg-muted/20 p-3">
              <div class="flex items-center gap-2 text-sm font-medium">
                <Wand2 class="size-4 text-muted-foreground" />
                Image transforms
              </div>

              <div class="grid gap-3 sm:grid-cols-2">
                {#each ASSET_TRANSFORM_PRESETS as preset}
                  <div class="min-w-0 overflow-hidden rounded-lg border bg-background">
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
                      <div class="flex items-center gap-1">
                        <Button
                          variant="outline"
                          size="sm"
                          class="min-w-0 flex-1"
                          onclick={() => {
                            transformPreset = preset.key;
                            transformWidth = String(preset.width);
                          }}
                        >
                          Preview
                        </Button>
                        <Button
                          variant="outline"
                          size="icon-sm"
                          aria-label={`Copy ${preset.label} URL`}
                          title="Copy URL"
                          onclick={() =>
                            copyTransformUrl(assetUrl(assetForTransforms, { preset: preset.key }))}
                        >
                          <Link2 class="size-3.5" />
                        </Button>
                        <Button
                          variant="outline"
                          size="icon-sm"
                          aria-label={`Open ${preset.label} in new tab`}
                          title="Open in new tab"
                          onclick={() =>
                            openUrl(assetUrl(assetForTransforms, { preset: preset.key }))}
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
                  <Button
                    variant="outline"
                    size="sm"
                    onclick={() => copyTransformUrl(customTransformUrl)}
                  >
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
                  Presets and width-based variants use stable query URLs while the original upload
                  remains immutable.
                </p>
              </div>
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
              aria-label="Delete file"
              disabled={!canManage}
              onclick={() => (showDeleteDialog = true)}
            >
              <Trash2 class="size-4" />
            </Button>
          </div>
        </div>
      {/if}
    </Sheet.Body>
  </Sheet.Content>
</Sheet.Root>

<Dialog.Root bind:open={showUploadDialog}>
  <Dialog.Content class="sm:max-w-lg" aria-describedby={undefined}>
    <Dialog.Header>
      <Dialog.Title>Upload files</Dialog.Title>
    </Dialog.Header>

    <Dialog.Body>
      <div class="space-y-4">
        <div class="rounded-lg border bg-muted/20 p-3">
          <p class="text-sm font-medium">
            {pendingFiles.length} file{pendingFiles.length === 1 ? "" : "s"} ready to upload
          </p>
        </div>

        <div class="space-y-2">
          <label for="upload-folder-path" class="text-sm font-medium">Target folder</label>
          <select
            id="upload-folder-path"
            class="h-9 w-full rounded-md border border-input bg-background px-3 text-sm"
            bind:value={uploadFolderPath}
            disabled={uploading}
          >
            <option value="">Media</option>{#each allFolderPaths as path}<option value={path}>
                Media / {path.split("/").join(" / ")}
              </option>{/each}
          </select>
        </div>

        {#if pendingFiles.length === 1}
          <div class="space-y-2">
            <label for="upload-name-override" class="text-sm font-medium">File name</label>
            <Input id="upload-name-override" bind:value={uploadNameOverride} />
          </div>
        {/if}

        {#if pendingFiles.length > 0}
          <div class="space-y-2">
            <p class="text-sm font-medium">Upload queue</p>
            <div class="space-y-2 rounded-lg border p-3">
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
    </Dialog.Body>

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
    </AlertDialog.Header>
    <AlertDialog.Body>
      <AlertDialog.Description>
          Are you sure you want to delete "{selectedAsset?.original_name}"? This cannot be undone.
        </AlertDialog.Description>
    </AlertDialog.Body>
    <AlertDialog.Footer>
      <AlertDialog.Cancel>Cancel</AlertDialog.Cancel>
      <AlertDialog.Action variant="destructive" onclick={handleDelete} disabled={deleting}>
        {deleting ? "Deleting..." : "Delete"}
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>

<Dialog.Root bind:open={showFolderDialog}>
  <Dialog.Content class="sm:max-w-md">
    <Dialog.Header>
      <Dialog.Title>
        {editingFolder ? "Edit folder" : "New folder"}
      </Dialog.Title><Dialog.Description>
        {editingFolder
          ? "Contents move with the folder."
          : `Location: ${currentFolder ? `Media / ${currentFolder}` : "Media"}`}
      </Dialog.Description>
    </Dialog.Header>
    <form
      onsubmit={(e) => {
        e.preventDefault();
        void saveFolder();
      }}
    >
      <Dialog.Body>
        <div class="flex flex-col gap-2">
          <label for="new-media-folder" class="text-sm font-medium">Folder name</label><Input
            id="new-media-folder"
            bind:value={newFolderPath}
            required
            maxlength={255}
            placeholder="Folder name"
            disabled={folderBusy}
          />
        </div>
        {#if editingFolder}<div class="flex flex-col gap-2">
            <label for="folder-parent" class="text-sm font-medium">Location</label><select
              id="folder-parent"
              class="h-9 w-full rounded-md border border-input bg-background px-3 text-sm"
              bind:value={folderParent}
              disabled={folderBusy}
            >
              <option value="">
                Media
              </option>{#each allFolderPaths.filter((path) => path !== editingFolder?.path && !path.startsWith((editingFolder?.path ?? "") + "/")) as path}<option
                  value={path}
                >
                  Media / {path.split("/").join(" / ")}
                </option>{/each}
            </select>
          </div>{/if}
      </Dialog.Body>
      <Dialog.Footer>
        <Button
          type="button"
          variant="outline"
          onclick={() => (showFolderDialog = false)}
          disabled={folderBusy}
        >
          Cancel
        </Button><Button type="submit" disabled={folderBusy || !newFolderPath.trim()}>
          {folderBusy ? "Saving…" : editingFolder ? "Save folder" : "Create folder"}
        </Button>
      </Dialog.Footer>
    </form>
  </Dialog.Content>
</Dialog.Root>

<Dialog.Root bind:open={showMoveDialog}>
  <Dialog.Content class="sm:max-w-md">
    <Dialog.Header>
      <Dialog.Title>
        Move {moveIDs.length === 1 ? "file" : `${moveIDs.length} files`}
      </Dialog.Title><Dialog.Description>
        File URLs and content references stay the same.
      </Dialog.Description>
    </Dialog.Header>
    <Dialog.Body>
      <div class="flex flex-col gap-2">
        <label for="move-destination" class="text-sm font-medium">Destination folder</label><select
          id="move-destination"
          class="h-9 w-full rounded-md border border-input bg-background px-3 text-sm"
          bind:value={moveTarget}
          disabled={bulkMoving}
        >
          <option value="">Media</option>{#each allFolderPaths as path}<option value={path}>
              Media / {path.split("/").join(" / ")}
            </option>{/each}
        </select>
      </div>
    </Dialog.Body>
    <Dialog.Footer>
      <Button variant="outline" onclick={() => (showMoveDialog = false)} disabled={bulkMoving}>
        Cancel
      </Button><Button onclick={moveFiles} disabled={bulkMoving}>
        {bulkMoving ? "Moving…" : "Move files"}
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

<AlertDialog.Root bind:open={showFolderDelete}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>Delete folder</AlertDialog.Title>
    </AlertDialog.Header>
    <AlertDialog.Body>
      <AlertDialog.Description>
          {#if deleteFolderTarget && (folderFileCount(deleteFolderTarget) > 0 || folders.some( (folder) => folder.path.startsWith(deleteFolderTarget!.path + "/") ))}This
            folder still contains files or subfolders. Move or delete its contents first.{:else}Delete
            “{deleteFolderTarget ? folderName(deleteFolderTarget) : ""}”?{/if}
        </AlertDialog.Description>
    </AlertDialog.Body>
    <AlertDialog.Footer>
      <AlertDialog.Cancel disabled={folderBusy}>Cancel</AlertDialog.Cancel><Button
        variant="destructive"
        onclick={removeFolder}
        disabled={folderBusy ||
          !deleteFolderTarget ||
          folderFileCount(deleteFolderTarget) > 0 ||
          folders.some((folder) => folder.path.startsWith(deleteFolderTarget!.path + "/"))}
      >
        {folderBusy ? "Deleting…" : "Delete folder"}
      </Button>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>

<AlertDialog.Root bind:open={showBulkDeleteDialog}>
  <AlertDialog.Content>
    <AlertDialog.Header>
      <AlertDialog.Title>Delete selected files</AlertDialog.Title>
    </AlertDialog.Header>
    <AlertDialog.Body>
      <AlertDialog.Description>
          Delete {selectedIds.size} selected file{selectedIds.size === 1 ? "" : "s"}? This cannot be
          undone.
        </AlertDialog.Description>
    </AlertDialog.Body>
    <AlertDialog.Footer>
      <AlertDialog.Cancel>Cancel</AlertDialog.Cancel><AlertDialog.Action
        variant="destructive"
        onclick={() => {
          showBulkDeleteDialog = false;
          void handleBulkDelete();
        }}
      >
        Delete files
      </AlertDialog.Action>
    </AlertDialog.Footer>
  </AlertDialog.Content>
</AlertDialog.Root>
