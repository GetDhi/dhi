<script lang="ts">
  import { app } from "$lib/stores/app.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import {
    assetsApi,
    assetSupportsTransforms,
    assetUrl,
    type Asset,
  } from "$lib/api/assets";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import * as Dialog from "$lib/components/ui/dialog";
  import {
    Search,
    Upload,
    Image,
    FileText,
    Film,
    Music,
    Loader2,
    Check,
  } from "@lucide/svelte";

  let {
    open = false,
    onopenchange,
    onselect,
    filter: filterType,
  }: {
    open?: boolean;
    onopenchange?: (open: boolean) => void;
    onselect: (asset: Asset) => void;
    filter?: "image" | "video" | "audio" | "document" | "file";
  } = $props();

  let assets: Asset[] = $state([]);
  let loading = $state(false);
  let searchQuery = $state("");
  let uploading = $state(false);
  let selectedId = $state("");
  let loadError = $state("");
  let loadRequest = 0;

  $effect(() => {
    if (open && app.currentSpace) {
      selectedId="";searchQuery="";
      loadAssets();
    }
  });

  async function loadAssets() {
    const slug=app.currentSpace?.slug;if(!slug)return;
    const request=++loadRequest;loading=true;loadError="";
    try {const res=await assetsApi.list(slug);if(request!==loadRequest || app.currentSpace?.slug!==slug)return;assets=res.assets??[];}
    catch(err){if(request===loadRequest)loadError=err instanceof Error?err.message:"Unable to load files";}
    finally{if(request===loadRequest)loading=false;}
  }

  let filteredAssets = $derived.by(() => {
    let result = assets;
    if (filterType) {
      if (filterType === "file") {
        result = result.filter(
          (a) =>
            !a.content_type.startsWith("image/") &&
            !a.content_type.startsWith("video/") &&
            !a.content_type.startsWith("audio/"),
        );
      } else if (filterType === "document") {
        result = result.filter(
          (a) =>
            a.content_type.startsWith("application/") ||
            a.content_type.startsWith("text/"),
        );
      } else {
        result = result.filter((a) => a.content_type.startsWith(`${filterType}/`));
      }
    }
    if (searchQuery) {
      const q = searchQuery.toLowerCase();
      result = result.filter(
        (a) =>
          a.original_name.toLowerCase().includes(q) ||
          a.filename.toLowerCase().includes(q),
      );
    }
    return result;
  });

  function isImage(asset: Asset): boolean {
    return asset.content_type.startsWith("image/");
  }

  function getFileIcon(contentType: string) {
    if (contentType.startsWith("image/")) return Image;
    if (contentType.startsWith("video/")) return Film;
    if (contentType.startsWith("audio/")) return Music;
    return FileText;
  }

  function formatBytes(bytes: number): string {
    if (bytes < 1024) return `${bytes} B`;
    if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
    return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
  }

  async function handleUpload() {
    if (!app.currentSpace) return;
    const input = document.createElement("input");
    input.type = "file";
    input.multiple = false;
    if (filterType === "image") input.accept = "image/*";
    if (filterType === "video") input.accept = "video/*";
    if (filterType === "audio") input.accept = "audio/*";
    if (filterType === "document" || filterType === "file") input.accept = ".pdf,.doc,.docx,.xls,.xlsx,.ppt,.pptx,.txt,.rtf,.zip,.csv,.md,application/*,text/*";
    input.onchange = async () => {
      if (!input.files?.length) return;
      uploading = true;
      try {
        const res = await assetsApi.upload(
          app.currentSpace!.slug,
          input.files[0],
          {},
        );
        toast.success("File uploaded");
        await loadAssets();
        // Auto-select the newly uploaded asset
        selectedId = res.asset.id;
      } catch {
        toast.error("Upload failed");
      } finally {
        uploading = false;
      }
    };
    input.click();
  }

  function confirmSelection() {
    const asset = assets.find((a) => a.id === selectedId);
    if (asset) {
      onselect(asset);
      onopenchange?.(false);
      selectedId = "";
      searchQuery = "";
    }
  }
</script>

<Dialog.Root open={open} onOpenChange={(nextOpen) => onopenchange?.(nextOpen)}>
  <Dialog.Content class="sm:max-w-2xl">
    <Dialog.Header>
      <Dialog.Title>Select asset</Dialog.Title>
      <Dialog.Description>
        Choose a file from the media library or upload a new one.
      </Dialog.Description>
    </Dialog.Header>

    <!-- Toolbar -->
    <Dialog.Body>
      <div class="flex items-center gap-2">
        <div class="relative flex-1">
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
        {#if app.currentSpace?.capabilities?.manage_assets}<Button variant="outline" size="sm" onclick={handleUpload} disabled={uploading}>
          {#if uploading}
            <Loader2 class="mr-2 size-4 animate-spin" />
            Uploading
          {:else}
            <Upload class="mr-2 size-4" />
            Upload
          {/if}
        </Button>
        {/if}
      </div>

      <!-- Grid -->
      <div >
        {#if loading}
          <div class="grid grid-cols-4 gap-3">
            {#each Array(8) as _}
              <div class="aspect-square animate-pulse rounded-lg bg-muted"></div>
            {/each}
          </div>
        {:else if loadError}<div role="alert" class="space-y-3 py-8 text-center"><p class="text-sm text-destructive">{loadError}</p><Button size="sm" variant="outline" onclick={loadAssets}>Try again</Button></div>
        {:else if filteredAssets.length === 0}
          <div class="py-12 text-center text-sm text-muted-foreground">
            {searchQuery ? "No files match your search" : "No files available"}
          </div>
        {:else}
          <div class="grid grid-cols-4 gap-3">
            {#each filteredAssets as asset (asset.id)}
              <button
                class="group relative overflow-hidden rounded-lg border text-left transition-all {selectedId ===
                asset.id
                  ? 'ring-2 ring-primary'
                  : 'hover:ring-2 hover:ring-muted-foreground/30'}"
                onclick={() => (selectedId = asset.id)}
                ondblclick={confirmSelection}
              >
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
                    <Icon class="size-8 text-muted-foreground" />
                  </div>
                {/if}
                <div class="p-1.5">
                  <p class="truncate text-[10px]">{asset.original_name}</p>
                  <p class="text-[10px] text-muted-foreground">
                    {formatBytes(asset.size_bytes)}
                  </p>
                </div>
                {#if selectedId === asset.id}
                  <div
                    class="absolute right-1 top-1 rounded-full bg-primary p-0.5"
                  >
                    <Check class="size-3 text-primary-foreground" />
                  </div>
                {/if}
              </button>
            {/each}
          </div>
        {/if}
      </div>
    </Dialog.Body>

    <Dialog.Footer>
      <Button variant="outline" onclick={() => onopenchange?.(false)}>
        Cancel
      </Button>
      <Button onclick={confirmSelection} disabled={!selectedId || loading || !!loadError}>
        Select
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>
