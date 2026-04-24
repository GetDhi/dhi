<script lang="ts">
  import {
    extensionPlaceholderDescription,
  } from "$lib/editor/extension-nodes";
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
  } = $props();

  function keepEditorSelection(event: MouseEvent) {
    event.preventDefault();
  }
</script>

{#if tableSelected || gridSelected}
  <div class="flex flex-wrap items-center gap-2 border-b bg-muted/20 px-4 py-3">
    {#if gridSelected}
      <div class="mr-2">
        <p class="text-xs font-medium text-muted-foreground">Grid layout</p>
        <p class="text-xs text-muted-foreground">
          {selectedGridColumns || 2} columns. Each column stores nested nodes.
        </p>
      </div>
      <button
        class="inline-flex h-8 items-center rounded-md border border-input bg-background px-3 text-xs font-medium hover:bg-accent hover:text-accent-foreground"
        onmousedown={keepEditorSelection}
        onclick={() => ongridaction?.("addColumn")}
        disabled={selectedGridColumns >= 4}
      >
        Add column
      </button>
      <button
        class="inline-flex h-8 items-center rounded-md border border-input bg-background px-3 text-xs font-medium hover:bg-accent hover:text-accent-foreground"
        onmousedown={keepEditorSelection}
        onclick={() => ongridaction?.("removeColumn")}
        disabled={selectedGridColumns <= 2}
      >
        Remove column
      </button>
      <button
        class="inline-flex h-8 items-center rounded-md border border-input bg-background px-3 text-xs font-medium text-destructive hover:bg-destructive/10"
        onmousedown={keepEditorSelection}
        onclick={() => ongridaction?.("deleteGrid")}
      >
        Remove grid
      </button>
    {:else}
      <p class="mr-2 text-xs font-medium text-muted-foreground">Table controls</p>
      <button
        class="inline-flex h-8 items-center rounded-md border border-input bg-background px-3 text-xs font-medium hover:bg-accent hover:text-accent-foreground"
        onmousedown={keepEditorSelection}
        onclick={() => ontableaction?.("addRowBefore")}
      >
        Row above
      </button>
      <button
        class="inline-flex h-8 items-center rounded-md border border-input bg-background px-3 text-xs font-medium hover:bg-accent hover:text-accent-foreground"
        onmousedown={keepEditorSelection}
        onclick={() => ontableaction?.("addRowAfter")}
      >
        Row below
      </button>
      <button
        class="inline-flex h-8 items-center rounded-md border border-input bg-background px-3 text-xs font-medium hover:bg-accent hover:text-accent-foreground"
        onmousedown={keepEditorSelection}
        onclick={() => ontableaction?.("addColumnBefore")}
      >
        Column left
      </button>
      <button
        class="inline-flex h-8 items-center rounded-md border border-input bg-background px-3 text-xs font-medium hover:bg-accent hover:text-accent-foreground"
        onmousedown={keepEditorSelection}
        onclick={() => ontableaction?.("addColumnAfter")}
      >
        Column right
      </button>
      <button
        class="inline-flex h-8 items-center rounded-md border border-input bg-background px-3 text-xs font-medium hover:bg-accent hover:text-accent-foreground"
        onmousedown={keepEditorSelection}
        onclick={() => ontableaction?.("toggleHeaderRow")}
      >
        Toggle header
      </button>
      <button
        class="inline-flex h-8 items-center rounded-md border border-input bg-background px-3 text-xs font-medium hover:bg-accent hover:text-accent-foreground"
        onmousedown={keepEditorSelection}
        onclick={() => ontableaction?.("deleteRow")}
      >
        Delete row
      </button>
      <button
        class="inline-flex h-8 items-center rounded-md border border-input bg-background px-3 text-xs font-medium hover:bg-accent hover:text-accent-foreground"
        onmousedown={keepEditorSelection}
        onclick={() => ontableaction?.("deleteColumn")}
      >
        Delete column
      </button>
      <button
        class="inline-flex h-8 items-center rounded-md border border-input bg-background px-3 text-xs font-medium text-destructive hover:bg-destructive/10"
        onmousedown={keepEditorSelection}
        onclick={() => ontableaction?.("deleteTable")}
      >
        Remove table
      </button>
    {/if}
  </div>
{/if}

{#if selectedExtensionBlock}
  <div class="flex flex-col gap-3 border-b bg-muted/20 px-4 py-3">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <div>
        <p class="text-xs font-medium text-muted-foreground">Extension node</p>
        <p class="text-xs text-muted-foreground">
          {selectedExtensionBlock.displayLabel}
        </p>
      </div>
      <button
        class="inline-flex h-8 items-center rounded-md border border-input bg-background px-3 text-xs font-medium text-destructive hover:bg-destructive/10"
        onmousedown={keepEditorSelection}
        onclick={() => onremoveextensionblock?.()}
      >
        Remove node
      </button>
    </div>

    {#if selectedExtensionBlock.kind === "placeholder"}
      <div class="rounded-lg border border-amber-300/60 bg-amber-50/80 px-4 py-3 text-sm text-amber-950">
        <p class="font-medium">
          {selectedExtensionBlock.supportLevel === "partial" ? "Read-only partial support" : "Read-only unsupported node"}
        </p>
        <p class="mt-1 text-xs leading-5 text-amber-900/85">
          {selectedExtensionBlock.attrs.description || extensionPlaceholderDescription(selectedExtensionBlock.supportLevel ?? "unsupported")}
        </p>
        <dl class="mt-3 grid gap-2 text-xs text-amber-950/90 md:grid-cols-2">
          <div>
            <dt class="font-medium uppercase tracking-[0.14em] text-amber-900/80">Node key</dt>
            <dd class="mt-1 break-all">{String(selectedExtensionBlock.extensionKey ?? "extension")}</dd>
          </div>
          <div>
            <dt class="font-medium uppercase tracking-[0.14em] text-amber-900/80">Editor status</dt>
            <dd class="mt-1">
              {selectedExtensionBlock.supportLevel === "partial" ? "Partially supported" : "Unsupported"}
            </dd>
          </div>
        </dl>
      </div>
    {:else if selectedExtensionBlock.kind === "callout"}
      <div class="grid gap-3 md:grid-cols-[minmax(0,180px)_minmax(0,1fr)]">
        <label class="grid gap-1 text-xs font-medium text-muted-foreground">
          Tone
          <select
            class="flex h-9 w-full rounded-md border border-input bg-background px-3 py-2 text-sm text-foreground"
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
            class="flex h-9 w-full rounded-md border border-input bg-background px-3 py-2 text-sm text-foreground"
            value={String(selectedExtensionBlock.attrs.title ?? "")}
            oninput={(event) => onextensionattrchange?.("title", event.currentTarget.value)}
          />
        </label>
      </div>
      <label class="grid gap-1 text-xs font-medium text-muted-foreground">
        Body
        <textarea
          rows="3"
          class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm text-foreground"
          value={String(selectedExtensionBlock.attrs.body ?? "")}
          oninput={(event) => onextensionattrchange?.("body", event.currentTarget.value)}
        ></textarea>
      </label>
    {:else if selectedExtensionBlock.kind === "button"}
      <div class="grid gap-3 md:grid-cols-2">
        <label class="grid gap-1 text-xs font-medium text-muted-foreground">
          Label
          <input
            class="flex h-9 w-full rounded-md border border-input bg-background px-3 py-2 text-sm text-foreground"
            value={String(selectedExtensionBlock.attrs.label ?? "")}
            oninput={(event) => onextensionattrchange?.("label", event.currentTarget.value)}
          />
        </label>
        <label class="grid gap-1 text-xs font-medium text-muted-foreground">
          URL
          <input
            class="flex h-9 w-full rounded-md border border-input bg-background px-3 py-2 text-sm text-foreground"
            value={String(selectedExtensionBlock.attrs.url ?? "/")}
            oninput={(event) => onextensionattrchange?.("url", event.currentTarget.value)}
          />
        </label>
      </div>
      <label class="grid gap-1 text-xs font-medium text-muted-foreground md:max-w-[220px]">
        Variant
        <select
          class="flex h-9 w-full rounded-md border border-input bg-background px-3 py-2 text-sm text-foreground"
          value={String(selectedExtensionBlock.attrs.variant ?? "primary")}
          onchange={(event) => onextensionattrchange?.("variant", event.currentTarget.value)}
        >
          <option value="primary">Primary</option>
          <option value="secondary">Secondary</option>
          <option value="ghost">Ghost</option>
        </select>
      </label>
    {/if}
  </div>
{/if}

{#if selectedImageAttrs}
  <div class="flex flex-wrap items-end gap-3 border-b bg-muted/20 px-4 py-3">
    <div class="min-w-[220px] flex-1 space-y-1">
      <label for="selected-image-alt" class="text-xs font-medium text-muted-foreground">
        Image alt text
      </label>
      <input
        id="selected-image-alt"
        class="flex h-9 w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
        value={selectedImageAttrs.alt ?? ""}
        oninput={(event) => onimagealtchange?.(event.currentTarget.value)}
      />
    </div>
    <div class="text-xs text-muted-foreground">
      {selectedImageAttrs.assetId ? `Asset ${selectedImageAttrs.assetId}` : "External image"}
    </div>
    <button
      class="inline-flex h-9 items-center rounded-md border border-input bg-background px-3 text-sm font-medium hover:bg-accent hover:text-accent-foreground"
      onmousedown={keepEditorSelection}
      onclick={() => onopenimagepicker?.()}
    >
      Replace image
    </button>
    <button
      class="inline-flex h-9 items-center rounded-md border border-input bg-background px-3 text-sm font-medium text-destructive hover:bg-destructive/10"
      onmousedown={keepEditorSelection}
      onclick={() => onremoveimage?.()}
    >
      Remove
    </button>
  </div>
{/if}
