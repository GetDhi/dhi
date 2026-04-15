<script lang="ts">
  import { onMount } from "svelte";
  import { Editor } from "@tiptap/core";
  import { common, createLowlight } from "lowlight";
  import AssetPicker from "$lib/components/media/AssetPicker.svelte";
  import type { Asset } from "$lib/api/assets";
  import { assetUrl } from "$lib/api/assets";
  import type { ExtensionBlockType } from "$lib/api/extensions";
  import EditorToolbar from "./EditorToolbar.svelte";
  import SlashMenu from "./SlashMenu.svelte";
  import type { DocumentCollabSession } from "$lib/collaboration/document-collab";
  import { ySyncPluginKey } from "@tiptap/y-tiptap";
  import {
    extensionPlaceholderDescription,
  } from "$lib/editor/extension-blocks";
  import {
    emptyGridColumn,
    normalizeLegacyGridMarkup,
    reviewAnchorPluginKey,
    type ExtensionEditorNodeType,
  } from "$lib/editor/tiptap-document-extensions";
  import {
    applySelectionReplacementToEditor,
    buildDocumentEditorExtensions,
    deleteSelectedGrid,
    deleteSelectedExtensionBlock,
    focusEditorSelection,
    getSelectedGridContext,
    executeSlashCommand,
    insertAssetImageIntoEditor,
    performTableAction,
    readEditorSurfaceSnapshot,
    removeSelectedImageFromEditor,
    insertGridIntoEditor,
    replaceGridSelection,
    replaceSelectedImageInEditor,
    type TableAction,
    updateSelectedImageAltInEditor,
    updateSelectedExtensionNodeAttrs,
  } from "$lib/editor/tiptap-document-runtime";

  let {
    content = "",
    onchange,
    onselectionchange,
    onapplyresult,
    onreviewanchorclick,
    placeholder = "Start writing, or type / for commands...",
    customBlocks = [],
    allowedBlocks = undefined,
    focusSelection = null,
    applySelectionReplacement = null,
    reviewAnchors = [],
    collaborationSession = null,
  }: {
    content: string;
    onchange?: (html: string, origin?: "local" | "remote") => void;
    onselectionchange?: (selection: { kind: "text_selection"; from: number; to: number; quote: string } | null) => void;
    onapplyresult?: (result: { requestKey: string; success: boolean; message?: string }) => void;
    onreviewanchorclick?: (threadId: string) => void;
    placeholder?: string;
    customBlocks?: ExtensionBlockType[];
    allowedBlocks?: string[];
    focusSelection?: { from: number; to: number; requestKey: string } | null;
    applySelectionReplacement?: { from: number; to: number; text: string; expectedQuote?: string; requestKey: string } | null;
    reviewAnchors?: Array<{ id: string; from: number; to: number; status: "open" | "resolved"; suggestionState?: "pending" | "applied"; active?: boolean; quote?: string }>;
    collaborationSession?: DocumentCollabSession | null;
  } = $props();

  let editorElement: HTMLDivElement | undefined = $state();
  let editor: Editor | undefined = $state();
  let wordCount = $state(0);
  let readingTime = $state("0 min");
  let showAssetPicker = $state(false);
  let selectedImageAttrs = $state<{ src: string; alt?: string; assetId?: string } | null>(null);
  let selectedExtensionBlock = $state<{
    nodeType: ExtensionEditorNodeType;
    nodePos: number;
    attrs: Record<string, unknown>;
    definition: ExtensionBlockType | null;
    supportLevel?: "complete" | "partial" | "unsupported";
  } | null>(null);
  let tableSelected = $state(false);
  let gridSelected = $state(false);
  let selectedGridColumns = $state(0);

  // Slash menu state
  let showSlashMenu = $state(false);
  let slashMenuPos = $state({ x: 0, y: 0 });
  let internalContent = $state("");
  let appliedFocusSelectionKey = $state("");
  let appliedReplacementKey = $state("");
  let initializedCollabKey = $state("");
  let allowedBlockSet = $derived(new Set((allowedBlocks ?? []).map((item) => item.toLowerCase())));

  const lowlight = createLowlight(common);

  function createEditor() {
    if (!editorElement) return;
    const normalizedContent = normalizeLegacyGridMarkup(content || "");
    internalContent = normalizedContent;

    editor = new Editor({
      element: editorElement,
      extensions: buildDocumentEditorExtensions({
        placeholder,
        lowlight,
        collaborationSession,
      }),
      content: normalizedContent || "",
      editorProps: {
        attributes: {
          class:
            "editor-document max-w-none min-h-[320px] px-8 py-8 focus:outline-none",
        },
        handleKeyDown: (_view, event) => {
          if (event.key === "/" && editor && editor.state.selection.empty) {
            const { from } = editor.state.selection;
            const textBefore = editor.state.doc.textBetween(
              Math.max(0, from - 1),
              from,
            );
            // Only show slash menu at start of line or after whitespace
            if (from === 1 || textBefore === "" || /\s/.test(textBefore)) {
              setTimeout(() => {
                const coords = editor!.view.coordsAtPos(from);
                slashMenuPos = { x: coords.left, y: coords.bottom + 4 };
                showSlashMenu = true;
              }, 0);
            }
          }
          return false;
        },
        handleClick: (_view, _pos, event) => {
          const target = event.target instanceof HTMLElement
            ? event.target.closest<HTMLElement>("[data-review-anchor-id]")
            : null;
          const threadId = target?.dataset.reviewAnchorId?.trim() ?? "";
          if (threadId) {
            onreviewanchorclick?.(threadId);
          }
          return false;
        },
      },
      onUpdate: ({ editor: ed, transaction }) => {
        const html = ed.getHTML();
        internalContent = html;
        const origin = collaborationSession && transaction.getMeta(ySyncPluginKey) ? "remote" : "local";
        onchange?.(html, origin);
        syncEditorSurfaceState(ed);
      },
      onSelectionUpdate: ({ editor: ed }) => {
        syncEditorSurfaceState(ed);
      },
    });

    initializedCollabKey = collaborationSession?.sessionKey ?? "";
    syncEditorSurfaceState(editor);
  }

  onMount(() => {
    createEditor();
    return () => {
      editor?.destroy();
    };
  });

  $effect(() => {
    const nextCollabKey = collaborationSession?.sessionKey ?? "";
    if (!editorElement) return;
    if (!editor) return;
    if (nextCollabKey === initializedCollabKey) return;
    editor.destroy();
    editor = undefined;
    createEditor();
  });

  $effect(() => {
    if (!editor) return;
    const nextContent = normalizeLegacyGridMarkup(content || "");
    if (nextContent === internalContent) return;
    editor.commands.setContent(nextContent, { emitUpdate: false });
    internalContent = nextContent;
    syncEditorSurfaceState(editor);
  });

  $effect(() => {
    if (!editor || !focusSelection || !focusSelection.requestKey) return;
    if (focusSelection.requestKey === appliedFocusSelectionKey) return;
    appliedFocusSelectionKey = focusSelection.requestKey;
    focusEditorSelection(editor, focusSelection);
  });

  $effect(() => {
    if (!editor || !applySelectionReplacement || !applySelectionReplacement.requestKey) return;
    if (applySelectionReplacement.requestKey === appliedReplacementKey) return;
    appliedReplacementKey = applySelectionReplacement.requestKey;
    const result = applySelectionReplacementToEditor(editor, applySelectionReplacement);
    onapplyresult?.({
      requestKey: applySelectionReplacement.requestKey,
      success: result.success,
      message: result.message,
    });
  });

  $effect(() => {
    if (!editor) return;
    editor.view.dispatch(editor.state.tr.setMeta(reviewAnchorPluginKey, reviewAnchors));
  });

  function openImagePicker() {
    if (!isBlockAllowed("image")) return;
    showSlashMenu = false;
    showAssetPicker = true;
  }

  function syncEditorSurfaceState(ed: Editor) {
    const snapshot = readEditorSurfaceSnapshot(ed, customBlocks);
    wordCount = snapshot.wordCount;
    readingTime = snapshot.readingTime;
    selectedImageAttrs = snapshot.selectedImageAttrs;
    selectedExtensionBlock = snapshot.selectedExtensionBlock;
    tableSelected = snapshot.tableSelected;
    gridSelected = snapshot.gridSelected;
    selectedGridColumns = snapshot.selectedGridColumns;
    onselectionchange?.(snapshot.reviewSelection);
  }

  function insertAssetImage(asset: Asset) {
    if (!editor) return;
    const alt = asset.alt_text?.trim() || asset.original_name;
    insertAssetImageIntoEditor(editor, {
      src: assetUrl(asset),
      alt,
      assetId: asset.id,
    });
    showAssetPicker = false;
  }

  function replaceSelectedImage(asset: Asset) {
    if (!editor) return;
    const alt = asset.alt_text?.trim() || asset.original_name;
    replaceSelectedImageInEditor(editor, {
      src: assetUrl(asset),
      alt,
      assetId: asset.id,
    });
    showAssetPicker = false;
  }

  function updateSelectedImageAlt(alt: string) {
    selectedImageAttrs = selectedImageAttrs
      ? { ...selectedImageAttrs, alt }
      : selectedImageAttrs;
    if (!editor) return;
    updateSelectedImageAltInEditor(editor, alt);
  }

  function updateSelectedExtensionAttr(key: string, value: string) {
    if (!editor || !selectedExtensionBlock) return;
    if (selectedExtensionBlock.nodeType === "extensionPlaceholder") return;
    const nextAttrs = {
      ...selectedExtensionBlock.attrs,
      [key]: value,
    };
    selectedExtensionBlock = {
      ...selectedExtensionBlock,
      attrs: nextAttrs,
    };
    updateSelectedExtensionNodeAttrs(
      editor,
      selectedExtensionBlock.nodePos,
      selectedExtensionBlock.nodeType,
      nextAttrs,
    );
  }

  function removeSelectedExtensionBlock() {
    if (!editor || !selectedExtensionBlock) return;
    if (!deleteSelectedExtensionBlock(editor, selectedExtensionBlock)) return;
    selectedExtensionBlock = null;
  }

  function removeSelectedImage() {
    if (editor) {
      removeSelectedImageFromEditor(editor);
    }
    selectedImageAttrs = null;
  }

  function insertGrid(columns = 2) {
    if (!isBlockAllowed("grid")) return;
    if (!editor) return;
    insertGridIntoEditor(editor, columns);
  }

  function gridAction(action: "addColumn" | "removeColumn" | "deleteGrid") {
    if (!editor) return;

    switch (action) {
      case "addColumn":
        if (!replaceGridSelection(editor, (columns, context) => {
          if (columns.length >= 4) {
            return null;
          }
          const insertionIndex = Math.min(columns.length, context.columnIndex + 1);
          const nextColumns = [...columns];
          nextColumns.splice(insertionIndex, 0, emptyGridColumn(insertionIndex));
          return {
            columns: nextColumns,
            focusColumnIndex: insertionIndex,
          };
        })) return;
        syncEditorSurfaceState(editor);
        break;
      case "removeColumn":
        if (!replaceGridSelection(editor, (columns, context) => {
          if (columns.length <= 2) {
            return null;
          }
          const removalIndex = Math.max(0, Math.min(context.columnIndex, columns.length - 1));
          const nextColumns = columns.filter((_, index) => index !== removalIndex);
          return {
            columns: nextColumns,
            focusColumnIndex: Math.max(0, removalIndex - 1),
          };
        })) return;
        syncEditorSurfaceState(editor);
        break;
      case "deleteGrid": {
        if (!deleteSelectedGrid(editor)) return;
        syncEditorSurfaceState(editor);
        break;
      }
    }
  }

  function tableAction(action: TableAction) {
    if (!editor) return;
    performTableAction(editor, action);
  }

  function handleSlashCommand(command: string) {
    showSlashMenu = false;
    if (!editor) return;
    const result = executeSlashCommand(editor, command, {
      customBlocks,
      isBlockAllowed,
    });
    switch (result.kind) {
      case "open_image_picker":
        showAssetPicker = true;
        return;
      case "handled":
      case "blocked":
      case "unhandled":
        return;
    }
  }

  function isBlockAllowed(blockType: string): boolean {
    if (!allowedBlocks || allowedBlocks.length === 0) return true;
    return allowedBlockSet.has(blockType.toLowerCase());
  }
</script>

<div class="rounded-lg border bg-background">
  {#if editor}
    <EditorToolbar {editor} {allowedBlocks} oninsertimage={openImagePicker} oninsertgrid={insertGrid} />
  {/if}

  {#if tableSelected || gridSelected}
    <div class="flex flex-wrap items-center gap-2 border-b bg-muted/20 px-4 py-3">
      {#if gridSelected}
        <div class="mr-2">
          <p class="text-xs font-medium text-muted-foreground">Grid layout</p>
          <p class="text-xs text-muted-foreground">
            {selectedGridColumns || 2} columns. Each column stores nested blocks.
          </p>
        </div>
        <button
          class="inline-flex h-8 items-center rounded-md border border-input bg-background px-3 text-xs font-medium hover:bg-accent hover:text-accent-foreground"
          onclick={() => gridAction("addColumn")}
          disabled={selectedGridColumns >= 4}
        >
          Add column
        </button>
        <button
          class="inline-flex h-8 items-center rounded-md border border-input bg-background px-3 text-xs font-medium hover:bg-accent hover:text-accent-foreground"
          onclick={() => gridAction("removeColumn")}
          disabled={selectedGridColumns <= 2}
        >
          Remove column
        </button>
        <button
          class="inline-flex h-8 items-center rounded-md border border-input bg-background px-3 text-xs font-medium text-destructive hover:bg-destructive/10"
          onclick={() => gridAction("deleteGrid")}
        >
          Remove grid
        </button>
      {:else}
        <p class="mr-2 text-xs font-medium text-muted-foreground">Table controls</p>
        <button
          class="inline-flex h-8 items-center rounded-md border border-input bg-background px-3 text-xs font-medium hover:bg-accent hover:text-accent-foreground"
          onclick={() => tableAction("addRowBefore")}
        >
          Row above
        </button>
        <button
          class="inline-flex h-8 items-center rounded-md border border-input bg-background px-3 text-xs font-medium hover:bg-accent hover:text-accent-foreground"
          onclick={() => tableAction("addRowAfter")}
        >
          Row below
        </button>
        <button
          class="inline-flex h-8 items-center rounded-md border border-input bg-background px-3 text-xs font-medium hover:bg-accent hover:text-accent-foreground"
          onclick={() => tableAction("addColumnBefore")}
        >
          Column left
        </button>
        <button
          class="inline-flex h-8 items-center rounded-md border border-input bg-background px-3 text-xs font-medium hover:bg-accent hover:text-accent-foreground"
          onclick={() => tableAction("addColumnAfter")}
        >
          Column right
        </button>
        <button
          class="inline-flex h-8 items-center rounded-md border border-input bg-background px-3 text-xs font-medium hover:bg-accent hover:text-accent-foreground"
          onclick={() => tableAction("toggleHeaderRow")}
        >
          Toggle header
        </button>
        <button
          class="inline-flex h-8 items-center rounded-md border border-input bg-background px-3 text-xs font-medium hover:bg-accent hover:text-accent-foreground"
          onclick={() => tableAction("deleteRow")}
        >
          Delete row
        </button>
        <button
          class="inline-flex h-8 items-center rounded-md border border-input bg-background px-3 text-xs font-medium hover:bg-accent hover:text-accent-foreground"
          onclick={() => tableAction("deleteColumn")}
        >
          Delete column
        </button>
        <button
          class="inline-flex h-8 items-center rounded-md border border-input bg-background px-3 text-xs font-medium text-destructive hover:bg-destructive/10"
          onclick={() => tableAction("deleteTable")}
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
          <p class="text-xs font-medium text-muted-foreground">Extension block</p>
          <p class="text-xs text-muted-foreground">
            {selectedExtensionBlock.definition?.editor_label || selectedExtensionBlock.definition?.name || selectedExtensionBlock.attrs.label || selectedExtensionBlock.attrs.extensionKey || "Custom block"}
          </p>
        </div>
        <button
          class="inline-flex h-8 items-center rounded-md border border-input bg-background px-3 text-xs font-medium text-destructive hover:bg-destructive/10"
          onclick={removeSelectedExtensionBlock}
        >
          Remove block
        </button>
      </div>

      {#if selectedExtensionBlock.nodeType === "extensionPlaceholder"}
        <div class="rounded-lg border border-amber-300/60 bg-amber-50/80 px-4 py-3 text-sm text-amber-950">
          <p class="font-medium">
            {selectedExtensionBlock.supportLevel === "partial" ? "Read-only partial support" : "Read-only unsupported block"}
          </p>
          <p class="mt-1 text-xs leading-5 text-amber-900/85">
            {selectedExtensionBlock.attrs.description || extensionPlaceholderDescription(selectedExtensionBlock.supportLevel ?? "unsupported")}
          </p>
          <dl class="mt-3 grid gap-2 text-xs text-amber-950/90 md:grid-cols-2">
            <div>
              <dt class="font-medium uppercase tracking-[0.14em] text-amber-900/80">Block key</dt>
              <dd class="mt-1 break-all">{String(selectedExtensionBlock.attrs.extensionKey ?? "extension")}</dd>
            </div>
            <div>
              <dt class="font-medium uppercase tracking-[0.14em] text-amber-900/80">Editor status</dt>
              <dd class="mt-1">
                {selectedExtensionBlock.supportLevel === "partial" ? "Partial support" : "Unsupported"}
              </dd>
            </div>
          </dl>
        </div>
      {:else if selectedExtensionBlock.nodeType === "extensionCallout"}
        <div class="grid gap-3 md:grid-cols-[minmax(0,180px)_minmax(0,1fr)]">
          <label class="grid gap-1 text-xs font-medium text-muted-foreground">
            Tone
            <select
              class="flex h-9 w-full rounded-md border border-input bg-background px-3 py-2 text-sm text-foreground"
              value={String(selectedExtensionBlock.attrs.tone ?? "info")}
              onchange={(event) => updateSelectedExtensionAttr("tone", event.currentTarget.value)}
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
              oninput={(event) => updateSelectedExtensionAttr("title", event.currentTarget.value)}
            />
          </label>
        </div>
        <label class="grid gap-1 text-xs font-medium text-muted-foreground">
          Body
          <textarea
            rows="3"
            class="w-full rounded-md border border-input bg-background px-3 py-2 text-sm text-foreground"
            value={String(selectedExtensionBlock.attrs.body ?? "")}
            oninput={(event) => updateSelectedExtensionAttr("body", event.currentTarget.value)}
          ></textarea>
        </label>
      {:else if selectedExtensionBlock.nodeType === "extensionButton"}
        <div class="grid gap-3 md:grid-cols-2">
          <label class="grid gap-1 text-xs font-medium text-muted-foreground">
            Label
            <input
              class="flex h-9 w-full rounded-md border border-input bg-background px-3 py-2 text-sm text-foreground"
              value={String(selectedExtensionBlock.attrs.label ?? "")}
              oninput={(event) => updateSelectedExtensionAttr("label", event.currentTarget.value)}
            />
          </label>
          <label class="grid gap-1 text-xs font-medium text-muted-foreground">
            URL
            <input
              class="flex h-9 w-full rounded-md border border-input bg-background px-3 py-2 text-sm text-foreground"
              value={String(selectedExtensionBlock.attrs.url ?? "/")}
              oninput={(event) => updateSelectedExtensionAttr("url", event.currentTarget.value)}
            />
          </label>
        </div>
        <label class="grid gap-1 text-xs font-medium text-muted-foreground md:max-w-[220px]">
          Variant
          <select
            class="flex h-9 w-full rounded-md border border-input bg-background px-3 py-2 text-sm text-foreground"
            value={String(selectedExtensionBlock.attrs.variant ?? "primary")}
            onchange={(event) => updateSelectedExtensionAttr("variant", event.currentTarget.value)}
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
          oninput={(event) => updateSelectedImageAlt(event.currentTarget.value)}
        />
      </div>
      <div class="text-xs text-muted-foreground">
        {selectedImageAttrs.assetId ? `Asset ${selectedImageAttrs.assetId}` : "External image"}
      </div>
      <button
        class="inline-flex h-9 items-center rounded-md border border-input bg-background px-3 text-sm font-medium hover:bg-accent hover:text-accent-foreground"
        onclick={openImagePicker}
      >
        Replace image
      </button>
      <button
        class="inline-flex h-9 items-center rounded-md border border-input bg-background px-3 text-sm font-medium text-destructive hover:bg-destructive/10"
        onclick={removeSelectedImage}
      >
        Remove
      </button>
    </div>
  {/if}

  <div bind:this={editorElement} class="relative"></div>

  {#if showSlashMenu}
    <SlashMenu
      x={slashMenuPos.x}
      y={slashMenuPos.y}
      {customBlocks}
      {allowedBlocks}
      onselect={handleSlashCommand}
      onclose={() => (showSlashMenu = false)}
    />
  {/if}

  <!-- Footer -->
  <div
    class="flex items-center justify-between border-t px-4 py-2 text-xs text-muted-foreground"
  >
    <span>{wordCount} words</span>
    <span>{readingTime}</span>
  </div>
</div>

<AssetPicker
  bind:open={showAssetPicker}
  filter="image"
  onselect={(asset) => {
    if (selectedImageAttrs) {
      replaceSelectedImage(asset);
      return;
    }
    insertAssetImage(asset);
  }}
/>
