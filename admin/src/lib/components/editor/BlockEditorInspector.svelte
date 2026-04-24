<script lang="ts">
  import { X } from "@lucide/svelte";
  import { extensionPlaceholderDescription } from "$lib/editor/extension-nodes";
  import type {
    BlockEditorGridAction,
    BlockEditorSelectedExtensionBlock,
    BlockEditorSelectedImage,
    BlockEditorTableAction,
  } from "$lib/editor/document-editor-contract";

  let {
    tableSelected = false,
    gridSelected = false,
    selectedGridColumns = 0,
    ongridaction,
    ontableaction,
    selectedExtensionBlock = null,
    onextensionattrchange,
    onremoveextensionblock,
    selectedImageAttrs = null,
    onimagealtchange,
    onopenimagepicker,
    onremoveimage,
    onclose,
  }: {
    tableSelected?: boolean;
    gridSelected?: boolean;
    selectedGridColumns?: number;
    ongridaction?: (action: BlockEditorGridAction) => void;
    ontableaction?: (action: BlockEditorTableAction) => void;
    selectedExtensionBlock?: BlockEditorSelectedExtensionBlock | null;
    onextensionattrchange?: (key: string, value: string) => void;
    onremoveextensionblock?: () => void;
    selectedImageAttrs?: BlockEditorSelectedImage | null;
    onimagealtchange?: (alt: string) => void;
    onopenimagepicker?: () => void;
    onremoveimage?: () => void;
    onclose?: () => void;
  } = $props();

  function keepEditorSelection(event: MouseEvent) {
    event.preventDefault();
  }
</script>

<div class="space-y-3">
  {#if tableSelected || gridSelected}
    <section class="rounded-2xl border border-border/80 bg-background/96 shadow-xl backdrop-blur-sm">
      <div class="flex items-start justify-between gap-3 border-b border-border/70 px-4 py-3">
        <div>
          <p class="text-[11px] font-semibold uppercase tracking-[0.16em] text-muted-foreground">
            {gridSelected ? "Grid tools" : "Table tools"}
          </p>
          <p class="mt-1 text-sm text-foreground/85">
            {#if gridSelected}
              {selectedGridColumns || 2} columns selected. Adjust layout without leaving the document.
            {:else}
              Quick table actions for the current selection.
            {/if}
          </p>
        </div>
        <button
          class="inline-flex size-8 items-center justify-center rounded-xl border border-input bg-background text-muted-foreground hover:bg-accent hover:text-foreground"
          aria-label="Close tools"
          onmousedown={keepEditorSelection}
          onclick={() => onclose?.()}
        >
          <X class="size-4" />
        </button>
      </div>

      {#if gridSelected}
        <div class="grid gap-2 p-3 sm:grid-cols-2">
          <button
            class="inline-flex h-9 items-center justify-center rounded-xl border border-input bg-background px-3 text-sm font-medium hover:bg-accent hover:text-accent-foreground disabled:cursor-not-allowed disabled:opacity-50"
            onmousedown={keepEditorSelection}
            onclick={() => ongridaction?.("addColumn")}
            disabled={selectedGridColumns >= 4}
          >
            Add column
          </button>
          <button
            class="inline-flex h-9 items-center justify-center rounded-xl border border-input bg-background px-3 text-sm font-medium hover:bg-accent hover:text-accent-foreground disabled:cursor-not-allowed disabled:opacity-50"
            onmousedown={keepEditorSelection}
            onclick={() => ongridaction?.("removeColumn")}
            disabled={selectedGridColumns <= 2}
          >
            Remove column
          </button>
          <button
            class="inline-flex h-9 items-center justify-center rounded-xl border border-input bg-background px-3 text-sm font-medium text-destructive hover:bg-destructive/10 sm:col-span-2"
            onmousedown={keepEditorSelection}
            onclick={() => ongridaction?.("deleteGrid")}
          >
            Remove grid
          </button>
        </div>
      {:else}
        <div class="grid gap-2 p-3 sm:grid-cols-2">
          <button class="inline-flex h-9 items-center justify-center rounded-xl border border-input bg-background px-3 text-sm font-medium hover:bg-accent hover:text-accent-foreground" onmousedown={keepEditorSelection} onclick={() => ontableaction?.("addRowBefore")}>Row above</button>
          <button class="inline-flex h-9 items-center justify-center rounded-xl border border-input bg-background px-3 text-sm font-medium hover:bg-accent hover:text-accent-foreground" onmousedown={keepEditorSelection} onclick={() => ontableaction?.("addRowAfter")}>Row below</button>
          <button class="inline-flex h-9 items-center justify-center rounded-xl border border-input bg-background px-3 text-sm font-medium hover:bg-accent hover:text-accent-foreground" onmousedown={keepEditorSelection} onclick={() => ontableaction?.("addColumnBefore")}>Column left</button>
          <button class="inline-flex h-9 items-center justify-center rounded-xl border border-input bg-background px-3 text-sm font-medium hover:bg-accent hover:text-accent-foreground" onmousedown={keepEditorSelection} onclick={() => ontableaction?.("addColumnAfter")}>Column right</button>
          <button class="inline-flex h-9 items-center justify-center rounded-xl border border-input bg-background px-3 text-sm font-medium hover:bg-accent hover:text-accent-foreground" onmousedown={keepEditorSelection} onclick={() => ontableaction?.("toggleHeaderRow")}>Toggle header</button>
          <button class="inline-flex h-9 items-center justify-center rounded-xl border border-input bg-background px-3 text-sm font-medium hover:bg-accent hover:text-accent-foreground" onmousedown={keepEditorSelection} onclick={() => ontableaction?.("deleteRow")}>Delete row</button>
          <button class="inline-flex h-9 items-center justify-center rounded-xl border border-input bg-background px-3 text-sm font-medium hover:bg-accent hover:text-accent-foreground" onmousedown={keepEditorSelection} onclick={() => ontableaction?.("deleteColumn")}>Delete column</button>
          <button class="inline-flex h-9 items-center justify-center rounded-xl border border-input bg-background px-3 text-sm font-medium text-destructive hover:bg-destructive/10" onmousedown={keepEditorSelection} onclick={() => ontableaction?.("deleteTable")}>Remove table</button>
        </div>
      {/if}
    </section>
  {/if}

  {#if selectedExtensionBlock}
    <section class="rounded-2xl border border-border/80 bg-background/96 shadow-xl backdrop-blur-sm">
      <div class="flex items-start justify-between gap-3 border-b border-border/70 px-4 py-3">
        <div>
          <p class="text-[11px] font-semibold uppercase tracking-[0.16em] text-muted-foreground">Node settings</p>
          <p class="mt-1 text-sm text-foreground">{selectedExtensionBlock.displayLabel}</p>
        </div>
        <div class="flex items-center gap-2">
          <button
            class="inline-flex h-8 items-center rounded-xl border border-input bg-background px-3 text-xs font-medium text-destructive hover:bg-destructive/10"
            onmousedown={keepEditorSelection}
            onclick={() => onremoveextensionblock?.()}
          >
            Remove
          </button>
          <button
            class="inline-flex size-8 items-center justify-center rounded-xl border border-input bg-background text-muted-foreground hover:bg-accent hover:text-foreground"
            aria-label="Close settings"
            onmousedown={keepEditorSelection}
            onclick={() => onclose?.()}
          >
            <X class="size-4" />
          </button>
        </div>
      </div>

      <div class="space-y-3 p-4">
        {#if selectedExtensionBlock.kind === "placeholder"}
          <div class="rounded-xl border border-amber-300/60 bg-amber-50/80 px-4 py-3 text-sm text-amber-950">
            <p class="font-medium">
              {selectedExtensionBlock.supportLevel === "partial" ? "Read-only partial support" : "Read-only unsupported node"}
            </p>
            <p class="mt-1 text-xs leading-5 text-amber-900/85">
              {selectedExtensionBlock.attrs.description || extensionPlaceholderDescription(selectedExtensionBlock.supportLevel ?? "unsupported")}
            </p>
          </div>
        {:else if selectedExtensionBlock.kind === "callout"}
          <div class="grid gap-3">
            <label class="grid gap-1 text-xs font-medium text-muted-foreground">
              Tone
              <select
                class="flex h-9 w-full rounded-xl border border-input bg-background px-3 py-2 text-sm text-foreground"
                value={String(selectedExtensionBlock.attrs.tone ?? "info")}
                onchange={(event) => onextensionattrchange?.("tone", event.currentTarget.value)}
              >
                <option value="info">Info</option>
                <option value="success">Success</option>
                <option value="warning">Warning</option>
                <option value="danger">Danger</option>
              </select>
            </label>
            <label class="grid gap-1 text-xs font-medium text-muted-foreground">
              Title
              <input
                class="flex h-9 w-full rounded-xl border border-input bg-background px-3 py-2 text-sm text-foreground"
                value={String(selectedExtensionBlock.attrs.title ?? "")}
                oninput={(event) => onextensionattrchange?.("title", event.currentTarget.value)}
              />
            </label>
            <label class="grid gap-1 text-xs font-medium text-muted-foreground">
              Body
              <textarea
                rows="4"
                class="w-full rounded-xl border border-input bg-background px-3 py-2 text-sm text-foreground"
                value={String(selectedExtensionBlock.attrs.body ?? "")}
                oninput={(event) => onextensionattrchange?.("body", event.currentTarget.value)}
              ></textarea>
            </label>
          </div>
        {:else if selectedExtensionBlock.kind === "button"}
          <div class="grid gap-3">
            <label class="grid gap-1 text-xs font-medium text-muted-foreground">
              Label
              <input
                class="flex h-9 w-full rounded-xl border border-input bg-background px-3 py-2 text-sm text-foreground"
                value={String(selectedExtensionBlock.attrs.label ?? "")}
                oninput={(event) => onextensionattrchange?.("label", event.currentTarget.value)}
              />
            </label>
            <label class="grid gap-1 text-xs font-medium text-muted-foreground">
              URL
              <input
                class="flex h-9 w-full rounded-xl border border-input bg-background px-3 py-2 text-sm text-foreground"
                value={String(selectedExtensionBlock.attrs.url ?? "/")}
                oninput={(event) => onextensionattrchange?.("url", event.currentTarget.value)}
              />
            </label>
            <label class="grid gap-1 text-xs font-medium text-muted-foreground">
              Variant
              <select
                class="flex h-9 w-full rounded-xl border border-input bg-background px-3 py-2 text-sm text-foreground"
                value={String(selectedExtensionBlock.attrs.variant ?? "primary")}
                onchange={(event) => onextensionattrchange?.("variant", event.currentTarget.value)}
              >
                <option value="primary">Primary</option>
                <option value="secondary">Secondary</option>
                <option value="ghost">Ghost</option>
              </select>
            </label>
          </div>
        {/if}
      </div>
    </section>
  {/if}

  {#if selectedImageAttrs}
    <section class="rounded-2xl border border-border/80 bg-background/96 shadow-xl backdrop-blur-sm">
      <div class="flex items-start justify-between gap-3 border-b border-border/70 px-4 py-3">
        <div>
          <p class="text-[11px] font-semibold uppercase tracking-[0.16em] text-muted-foreground">Image settings</p>
          <p class="mt-1 text-sm text-foreground">
            {selectedImageAttrs.assetId ? `Asset ${selectedImageAttrs.assetId}` : "External image"}
          </p>
        </div>
        <button
          class="inline-flex size-8 items-center justify-center rounded-xl border border-input bg-background text-muted-foreground hover:bg-accent hover:text-foreground"
          aria-label="Close settings"
          onmousedown={keepEditorSelection}
          onclick={() => onclose?.()}
        >
          <X class="size-4" />
        </button>
      </div>
      <div class="space-y-3 p-4">
        <label class="grid gap-1 text-xs font-medium text-muted-foreground">
          Alt text
          <input
            class="flex h-9 w-full rounded-xl border border-input bg-background px-3 py-2 text-sm"
            value={selectedImageAttrs.alt ?? ""}
            oninput={(event) => onimagealtchange?.(event.currentTarget.value)}
          />
        </label>
        <div class="flex flex-wrap gap-2">
          <button
            class="inline-flex h-9 items-center rounded-xl border border-input bg-background px-3 text-sm font-medium hover:bg-accent hover:text-accent-foreground"
            onmousedown={keepEditorSelection}
            onclick={() => onopenimagepicker?.()}
          >
            Replace image
          </button>
          <button
            class="inline-flex h-9 items-center rounded-xl border border-input bg-background px-3 text-sm font-medium text-destructive hover:bg-destructive/10"
            onmousedown={keepEditorSelection}
            onclick={() => onremoveimage?.()}
          >
            Remove
          </button>
        </div>
      </div>
    </section>
  {/if}
</div>
