<script lang="ts">
  import { Button } from "$lib/components/ui/button";
  import * as Popover from "$lib/components/ui/popover";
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
    Sigma,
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
    Paperclip,
    Table,
    Columns2,
    PlaySquare,
    AlignLeft,
    AlignCenter,
    AlignRight,
    Palette,
    Undo2,
    Redo2,
    Unlink,
  } from "@lucide/svelte";

  let {
    state: toolbarState,
    onaction,
    currentTextColor = null,
    currentBackgroundColor = null,
    onsettextcolor,
    oncleartextcolor,
    onsetbackgroundcolor,
    onclearbackgroundcolor,
    oninsertemoji,
  }: {
    state: BlockEditorToolbarState;
    currentTextColor?: string | null;
    currentBackgroundColor?: string | null;
    onaction?: (action: BlockEditorToolbarAction) => void;
    onsettextcolor?: (color: string) => void;
    oncleartextcolor?: () => void;
    onsetbackgroundcolor?: (color: string) => void;
    onclearbackgroundcolor?: () => void;
    oninsertemoji?: (shortcode: string) => void;
  } = $props();

  const textColorSwatches = [
    { label: "Slate", value: "#0f172a" },
    { label: "Blue", value: "#2563eb" },
    { label: "Emerald", value: "#059669" },
    { label: "Amber", value: "#d97706" },
    { label: "Rose", value: "#e11d48" },
    { label: "Violet", value: "#7c3aed" },
  ];

  const backgroundColorSwatches = [
    { label: "Lemon", value: "#fef08a" },
    { label: "Mint", value: "#dcfce7" },
    { label: "Sky", value: "#dbeafe" },
    { label: "Peach", value: "#fed7aa" },
    { label: "Lavender", value: "#ede9fe" },
    { label: "Blush", value: "#ffe4e6" },
  ];

  const emojiChoices = [
    { label: "Smile", shortcode: "smile", value: "😄" },
    { label: "Sparkles", shortcode: "sparkles", value: "✨" },
    { label: "Rocket", shortcode: "rocket", value: "🚀" },
    { label: "Fire", shortcode: "fire", value: "🔥" },
    { label: "Bulb", shortcode: "bulb", value: "💡" },
    { label: "Books", shortcode: "books", value: "📚" },
    { label: "Check", shortcode: "white_check_mark", value: "✅" },
    { label: "Warning", shortcode: "warning", value: "⚠️" },
  ];

  let colorPopoverOpen = $state(false);
  let emojiPopoverOpen = $state(false);

  const actionIcons = {
    undo: Undo2,
    redo: Redo2,
    bold: Bold,
    italic: Italic,
    underline: Underline,
    strike: Strikethrough,
    highlight: Highlighter,
    inlineMath: Sigma,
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
    insertTwitch: PlaySquare,
    insertFile: Paperclip,
    insertTable: Table,
    insertGrid: Columns2,
  } satisfies Partial<Record<BlockEditorToolbarAction, typeof Bold>>;

  const actionLabels = {
    undo: "Undo",
    redo: "Redo",
    bold: "Bold",
    italic: "Italic",
    underline: "Underline",
    strike: "Strikethrough",
    highlight: "Highlight",
    mention: "Mention",
    inlineMath: "Inline math",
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
    insertAudio: "Insert audio",
    insertFile: "Insert file",
    insertTwitch: "Insert Twitch embed",
    insertTable: "Insert table",
    insertGrid: "Insert grid",
  } satisfies Record<BlockEditorToolbarAction, string>;

  function isVisible(action: BlockEditorToolbarAction): boolean {
    return toolbarState.visible[action] ?? true;
  }

  function isActive(action: BlockEditorToolbarAction): boolean {
    return toolbarState.active[action] ?? false;
  }

  function isDisabled(action: BlockEditorToolbarAction): boolean {
    return toolbarState.disabled[action] ?? false;
  }

  let visibleHeadingActions = $derived(BLOCK_EDITOR_HEADING_ACTIONS.filter(isVisible));
  let visibleFormatActions = $derived(BLOCK_EDITOR_FORMAT_ACTIONS.filter(isVisible));
  let visibleBlockActions = $derived(BLOCK_EDITOR_BLOCK_ACTIONS.filter(isVisible));
  let visibleAlignmentActions = $derived(BLOCK_EDITOR_ALIGNMENT_ACTIONS.filter(isVisible));
  let visibleInsertActions = $derived(BLOCK_EDITOR_INSERT_ACTIONS.filter(isVisible));
  let showLinkControl = $derived(isVisible("toggleLink"));
  let showColorControl = $derived(visibleFormatActions.length > 0);
  let showEmojiControl = $derived(visibleFormatActions.length > 0);
  let showInlineSection = $derived(
    visibleFormatActions.length > 0 || showLinkControl || showColorControl || showEmojiControl,
  );

  function iconFor(action: BlockEditorToolbarAction) {
    const icon = actionIcons[action as keyof typeof actionIcons];
    return icon ?? Bold;
  }

  function keepEditorSelection(event: MouseEvent) {
    event.preventDefault();
  }

  function applyTextColor(color: string) {
    onsettextcolor?.(color);
    colorPopoverOpen = false;
  }

  function applyBackgroundColor(color: string) {
    onsetbackgroundcolor?.(color);
    colorPopoverOpen = false;
  }

  function insertEmoji(shortcode: string) {
    oninsertemoji?.(shortcode);
    emojiPopoverOpen = false;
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

  {#if showInlineSection}
    {#each visibleFormatActions as action (action)}
      <Button
        variant="ghost"
        size="sm"
        class="size-8 p-0 {isActive(action) ? 'bg-muted' : ''}"
        onmousedown={keepEditorSelection}
        onclick={() => onaction?.(action)}
        aria-label={actionLabels[action]}
      >
        {#if action === "mention"}
          <span class="text-sm font-semibold">@</span>
        {:else}
          {@const Icon = iconFor(action)}
          <Icon class="size-4" />
        {/if}
      </Button>
    {/each}

    {#if showLinkControl}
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
    {/if}

    {#if showColorControl}
      <Popover.Root bind:open={colorPopoverOpen}>
        <Popover.Trigger>
          <Button
            variant="ghost"
            size="sm"
            class={`relative size-8 p-0 ${(currentTextColor || currentBackgroundColor) ? "bg-muted" : ""}`}
            onmousedown={keepEditorSelection}
            aria-label="Text and background color"
          >
            <Palette class="size-4" />
            {#if currentTextColor || currentBackgroundColor}
              <span class="absolute -bottom-0.5 left-1/2 h-1.5 w-4 -translate-x-1/2 rounded-full border border-background/80"
                style={`background: linear-gradient(90deg, ${currentTextColor ?? "transparent"} 0 50%, ${currentBackgroundColor ?? "transparent"} 50% 100%);`}
              ></span>
            {/if}
          </Button>
        </Popover.Trigger>
        <Popover.Content class="w-64 space-y-4 p-3" align="start">
          <div class="space-y-2">
            <div class="flex items-center justify-between gap-3">
              <div>
                <p class="text-sm font-medium">Text color</p>
                <p class="text-xs text-muted-foreground">Apply a restrained palette without turning content into page design.</p>
              </div>
              <button
                type="button"
                class="text-xs text-muted-foreground hover:text-foreground"
                onmousedown={keepEditorSelection}
                onclick={() => {
                  oncleartextcolor?.();
                  colorPopoverOpen = false;
                }}
              >
                Clear
              </button>
            </div>
            <div class="grid grid-cols-6 gap-2">
              {#each textColorSwatches as swatch}
                <button
                  type="button"
                  class={`flex aspect-square items-center justify-center rounded-full border transition-transform hover:scale-105 ${currentTextColor === swatch.value ? "border-foreground ring-2 ring-primary/20" : "border-border/70"}`}
                  style={`background:${swatch.value};`}
                  aria-label={`Set text color ${swatch.label}`}
                  title={swatch.label}
                  onmousedown={keepEditorSelection}
                  onclick={() => applyTextColor(swatch.value)}
                ></button>
              {/each}
            </div>
          </div>

          <div class="space-y-2">
            <div class="flex items-center justify-between gap-3">
              <div>
                <p class="text-sm font-medium">Background color</p>
                <p class="text-xs text-muted-foreground">Soft fill for selected text when highlight is too opinionated.</p>
              </div>
              <button
                type="button"
                class="text-xs text-muted-foreground hover:text-foreground"
                onmousedown={keepEditorSelection}
                onclick={() => {
                  onclearbackgroundcolor?.();
                  colorPopoverOpen = false;
                }}
              >
                Clear
              </button>
            </div>
            <div class="grid grid-cols-6 gap-2">
              {#each backgroundColorSwatches as swatch}
                <button
                  type="button"
                  class={`flex aspect-square items-center justify-center rounded-full border transition-transform hover:scale-105 ${currentBackgroundColor === swatch.value ? "border-foreground ring-2 ring-primary/20" : "border-border/70"}`}
                  style={`background:${swatch.value};`}
                  aria-label={`Set background color ${swatch.label}`}
                  title={swatch.label}
                  onmousedown={keepEditorSelection}
                  onclick={() => applyBackgroundColor(swatch.value)}
                ></button>
              {/each}
            </div>
          </div>
        </Popover.Content>
      </Popover.Root>
    {/if}

    {#if showEmojiControl}
      <Popover.Root bind:open={emojiPopoverOpen}>
        <Popover.Trigger>
          <Button
            variant="ghost"
            size="sm"
            class="size-8 p-0"
            onmousedown={keepEditorSelection}
            aria-label="Insert emoji"
          >
            <span class="text-base leading-none">😊</span>
          </Button>
        </Popover.Trigger>
        <Popover.Content class="w-56 p-3" align="start">
          <div class="space-y-3">
            <div>
              <p class="text-sm font-medium">Emoji</p>
              <p class="text-xs text-muted-foreground">Insert a common emoji, or keep typing shortcodes like <code>:sparkles:</code>.</p>
            </div>
            <div class="grid grid-cols-4 gap-2">
              {#each emojiChoices as emoji}
                <button
                  type="button"
                  class="flex h-10 items-center justify-center rounded-xl border border-border/70 bg-background text-lg transition-colors hover:bg-muted"
                  aria-label={`Insert ${emoji.label}`}
                  title={emoji.label}
                  onmousedown={keepEditorSelection}
                  onclick={() => insertEmoji(emoji.shortcode)}
                >
                  {emoji.value}
                </button>
              {/each}
            </div>
          </div>
        </Popover.Content>
      </Popover.Root>
    {/if}
  {/if}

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
      <Button
        variant="ghost"
        size="sm"
        class="size-8 p-0"
        onmousedown={keepEditorSelection}
        onclick={() => onaction?.(action)}
        aria-label={actionLabels[action]}
      >
        {#if action === "insertAudio"}
          <span class="text-sm leading-none">♪</span>
        {:else}
          {@const Icon = iconFor(action)}
          <Icon class="size-4" />
        {/if}
      </Button>
    {/each}
  {/if}
  </div>
</div>
