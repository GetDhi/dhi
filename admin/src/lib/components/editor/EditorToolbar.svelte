<script lang="ts">
  import { Button } from "$lib/components/ui/button";
  import { Separator } from "$lib/components/ui/separator";
  import {
    BLOCK_EDITOR_ALIGNMENT_ACTIONS,
    BLOCK_EDITOR_BLOCK_ACTIONS,
    BLOCK_EDITOR_FORMAT_ACTIONS,
    BLOCK_EDITOR_HEADING_ACTIONS,
    BLOCK_EDITOR_INSERT_ACTIONS,
    type BlockEditorToolbarAction,
    type BlockEditorToolbarState,
  } from "$lib/editor/document-editor-contract";
  import {
    Bold,
    Italic,
    Underline,
    Strikethrough,
    Highlighter,
    Subscript,
    Superscript,
    Code,
    Link,
    Heading1,
    Heading2,
    Heading3,
    List,
    ListOrdered,
    ListChecks,
    Quote,
    CodeSquare,
    Minus,
    ImagePlus,
    Table,
    Columns2,
    AlignLeft,
    AlignCenter,
    AlignRight,
    Undo2,
    Redo2,
    Unlink,
  } from "@lucide/svelte";

  let {
    state,
    onaction,
  }: {
    state: BlockEditorToolbarState;
    onaction?: (action: BlockEditorToolbarAction) => void;
  } = $props();

  const actionIcons = {
    undo: Undo2,
    redo: Redo2,
    bold: Bold,
    italic: Italic,
    underline: Underline,
    strike: Strikethrough,
    highlight: Highlighter,
    subscript: Subscript,
    superscript: Superscript,
    inlineCode: Code,
    toggleLink: Link,
    alignLeft: AlignLeft,
    alignCenter: AlignCenter,
    alignRight: AlignRight,
    heading1: Heading1,
    heading2: Heading2,
    heading3: Heading3,
    bulletList: List,
    orderedList: ListOrdered,
    taskList: ListChecks,
    blockquote: Quote,
    codeBlock: CodeSquare,
    divider: Minus,
    insertImage: ImagePlus,
    insertTable: Table,
    insertGrid: Columns2,
  } satisfies Record<BlockEditorToolbarAction, typeof Bold>;

  const actionLabels = {
    undo: "Undo",
    redo: "Redo",
    bold: "Bold",
    italic: "Italic",
    underline: "Underline",
    strike: "Strikethrough",
    highlight: "Highlight",
    subscript: "Subscript",
    superscript: "Superscript",
    inlineCode: "Inline code",
    toggleLink: "Add link",
    alignLeft: "Align left",
    alignCenter: "Align center",
    alignRight: "Align right",
    heading1: "Heading 1",
    heading2: "Heading 2",
    heading3: "Heading 3",
    bulletList: "Bullet list",
    orderedList: "Ordered list",
    taskList: "Task list",
    blockquote: "Blockquote",
    codeBlock: "Code block",
    divider: "Divider",
    insertImage: "Insert image",
    insertTable: "Insert table",
    insertGrid: "Insert grid",
  } satisfies Record<BlockEditorToolbarAction, string>;

  function isVisible(action: BlockEditorToolbarAction): boolean {
    return state.visible[action] ?? true;
  }

  function isActive(action: BlockEditorToolbarAction): boolean {
    return state.active[action] ?? false;
  }

  function isDisabled(action: BlockEditorToolbarAction): boolean {
    return state.disabled[action] ?? false;
  }

  let visibleHeadingActions = $derived(BLOCK_EDITOR_HEADING_ACTIONS.filter(isVisible));
  let visibleBlockActions = $derived(BLOCK_EDITOR_BLOCK_ACTIONS.filter(isVisible));
  let visibleAlignmentActions = $derived(BLOCK_EDITOR_ALIGNMENT_ACTIONS.filter(isVisible));
  let visibleInsertActions = $derived(BLOCK_EDITOR_INSERT_ACTIONS.filter(isVisible));

  function iconFor(action: BlockEditorToolbarAction) {
    return actionIcons[action];
  }

  function keepEditorSelection(event: MouseEvent) {
    event.preventDefault();
  }
</script>

<div class="overflow-x-auto border-b">
  <div
    class="flex min-w-max items-center gap-0.5 px-2 py-1.5"
    role="toolbar"
    aria-label="Editor formatting"
  >
  {#each ["undo", "redo"] as action (action)}
    {@const toolbarAction = action as BlockEditorToolbarAction}
    {@const Icon = iconFor(toolbarAction)}
    <Button
      variant="ghost"
      size="sm"
      class="size-8 p-0"
      onmousedown={keepEditorSelection}
      onclick={() => onaction?.(toolbarAction)}
      disabled={isDisabled(toolbarAction)}
      aria-label={actionLabels[toolbarAction]}
    >
      <Icon class="size-4" />
    </Button>
  {/each}

  {#if visibleBlockActions.length > 0}
    <Separator orientation="vertical" class="mx-1 h-6" />
  {/if}

  {#each visibleHeadingActions as action (action)}
    {@const Icon = iconFor(action)}
    <Button
      variant="ghost"
      size="sm"
      class="size-8 p-0 {isActive(action) ? 'bg-muted' : ''}"
      onmousedown={keepEditorSelection}
      onclick={() => onaction?.(action)}
      aria-label={actionLabels[action]}
    >
      <Icon class="size-4" />
    </Button>
  {/each}

  {#if visibleHeadingActions.length > 0}
    <Separator orientation="vertical" class="mx-1 h-6" />
  {/if}

  {#each BLOCK_EDITOR_FORMAT_ACTIONS as action (action)}
    {@const Icon = iconFor(action)}
    <Button
      variant="ghost"
      size="sm"
      class="size-8 p-0 {isActive(action) ? 'bg-muted' : ''}"
      onmousedown={keepEditorSelection}
      onclick={() => onaction?.(action)}
      aria-label={actionLabels[action]}
    >
      <Icon class="size-4" />
    </Button>
  {/each}

  <Button
    variant="ghost"
    size="sm"
    class="size-8 p-0 {isActive('toggleLink') ? 'bg-muted' : ''}"
    onmousedown={keepEditorSelection}
    onclick={() => onaction?.("toggleLink")}
    aria-label={isActive("toggleLink") ? "Remove link" : actionLabels.toggleLink}
  >
    {#if isActive("toggleLink")}
      <Unlink class="size-4" />
    {:else}
      <Link class="size-4" />
    {/if}
  </Button>

  {#if visibleAlignmentActions.length > 0}
    <Separator orientation="vertical" class="mx-1 h-6" />
    {#each visibleAlignmentActions as action (action)}
      {@const Icon = iconFor(action)}
      <Button
        variant="ghost"
        size="sm"
        class="size-8 p-0 {isActive(action) ? 'bg-muted' : ''}"
        onmousedown={keepEditorSelection}
        onclick={() => onaction?.(action)}
        aria-label={actionLabels[action]}
      >
        <Icon class="size-4" />
      </Button>
    {/each}
  {/if}

  <Separator orientation="vertical" class="mx-1 h-6" />

  {#each visibleBlockActions as action (action)}
    {@const Icon = iconFor(action)}
    <Button
      variant="ghost"
      size="sm"
      class="size-8 p-0 {isActive(action) ? 'bg-muted' : ''}"
      onmousedown={keepEditorSelection}
      onclick={() => onaction?.(action)}
      aria-label={actionLabels[action]}
    >
      <Icon class="size-4" />
    </Button>
  {/each}

  {#if visibleInsertActions.length > 0}
    <Separator orientation="vertical" class="mx-1 h-6" />
    {#each visibleInsertActions as action (action)}
      {@const Icon = iconFor(action)}
      <Button
        variant="ghost"
        size="sm"
        class="size-8 p-0"
        onmousedown={keepEditorSelection}
        onclick={() => onaction?.(action)}
        aria-label={actionLabels[action]}
      >
        <Icon class="size-4" />
      </Button>
    {/each}
  {/if}
  </div>
</div>
