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
    Type,
    Undo2,
    Redo2,
    Unlink,
    PlusCircle,
  } from "@lucide/svelte";

  let insertPopoverOpen = $state(false);
  let {
    state: toolbarState,
    onaction,
    currentTextColor = null,
    currentBackgroundColor = null,
    currentFontFamily = null,
    currentFontSize = null,
    currentLineHeight = null,
    onsettextcolor,
    oncleartextcolor,
    onsetbackgroundcolor,
    onclearbackgroundcolor,
    onsetfontfamily,
    onclearfontfamily,
    onsetfontsize,
    onclearfontsize,
    onsetlineheight,
    onclearlineheight,
    oninsertemoji,
  }: {
    state: BlockEditorToolbarState;
    currentTextColor?: string | null;
    currentBackgroundColor?: string | null;
    currentFontFamily?: string | null;
    currentFontSize?: string | null;
    currentLineHeight?: string | null;
    onaction?: (action: BlockEditorToolbarAction) => void;
    onsettextcolor?: (color: string) => void;
    oncleartextcolor?: () => void;
    onsetbackgroundcolor?: (color: string) => void;
    onclearbackgroundcolor?: () => void;
    onsetfontfamily?: (fontFamily: string) => void;
    onclearfontfamily?: () => void;
    onsetfontsize?: (fontSize: string) => void;
    onclearfontsize?: () => void;
    onsetlineheight?: (lineHeight: string) => void;
    onclearlineheight?: () => void;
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

  const fontFamilyOptions = [
    { label: "Default", value: null, preview: "Theme default" },
    { label: "Serif", value: `Georgia, "Times New Roman", serif`, preview: "Editorial serif" },
    { label: "Mono", value: `ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, "Liberation Mono", "Courier New", monospace`, preview: "Technical mono" },
  ];

  const fontSizeOptions = [
    { label: "Default", value: null },
    { label: "S", value: "14px" },
    { label: "M", value: "16px" },
    { label: "L", value: "18px" },
    { label: "XL", value: "20px" },
    { label: "2XL", value: "24px" },
  ];

  const lineHeightOptions = [
    { label: "Default", value: null },
    { label: "Tight", value: "1.4" },
    { label: "Normal", value: "1.6" },
    { label: "Relaxed", value: "1.8" },
    { label: "Loose", value: "2" },
  ];

  let typographyPopoverOpen = $state(false);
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
    insertAudio: Paperclip,
    insertEmbed: PlaySquare,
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
    insertEmbed: "Insert embed",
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
  let visiblePrimaryFormatActions = $derived(visibleFormatActions.filter((action) => action === "bold" || action === "italic"));
  let visibleTextMenuActions = $derived([
    ...visibleFormatActions.filter((action) => action !== "bold" && action !== "italic"),
    ...BLOCK_EDITOR_ALIGNMENT_ACTIONS.filter(isVisible),
  ]);
  let visibleBlockActions = $derived(BLOCK_EDITOR_BLOCK_ACTIONS.filter(isVisible));
  let visibleListActions = $derived(visibleBlockActions.filter((action) => action === "bulletList" || action === "orderedList" || action === "taskList"));
  let visibleInsertMenuActions = $derived([
    ...visibleBlockActions.filter((action) => action !== "bulletList" && action !== "orderedList" && action !== "taskList"),
    ...BLOCK_EDITOR_INSERT_ACTIONS.filter(isVisible),
  ]);
  let showLinkControl = $derived(isVisible("toggleLink"));
  let showTypographyControl = $derived(visibleFormatActions.length > 0);
  let showColorControl = $derived(visibleFormatActions.length > 0);
  let showEmojiControl = $derived(visibleFormatActions.length > 0);
  let showInlineSection = $derived(
    visiblePrimaryFormatActions.length > 0 || showLinkControl || showTypographyControl || showColorControl || showEmojiControl,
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

  function applyFontFamily(fontFamily: string | null) {
    if (fontFamily) {
      onsetfontfamily?.(fontFamily);
    } else {
      onclearfontfamily?.();
    }
  }

  function applyFontSize(fontSize: string | null) {
    if (fontSize) {
      onsetfontsize?.(fontSize);
    } else {
      onclearfontsize?.();
    }
  }

  function applyLineHeight(lineHeight: string | null) {
    if (lineHeight) {
      onsetlineheight?.(lineHeight);
    } else {
      onclearlineheight?.();
    }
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
    {#each visiblePrimaryFormatActions as action (action)}
      <Button
        variant="ghost"
        size="sm"
        class="size-8 p-0 {isActive(action) ? 'bg-muted' : ''}"
        onmousedown={keepEditorSelection}
        onclick={() => onaction?.(action)}
        aria-label={actionLabels[action]}
      >
        {@const Icon = iconFor(action)}
        <Icon class="size-4" />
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

    {#if showTypographyControl}
      <Popover.Root bind:open={typographyPopoverOpen}>
        <Popover.Trigger>
          {#snippet child({ props })}
          <Button {...props}
            variant="ghost"
            size="sm"
            class={`relative size-8 p-0 ${(currentFontFamily || currentFontSize || currentLineHeight) ? "bg-muted" : ""}`}
            onmousedown={keepEditorSelection}
            aria-label="Text formatting"
          >
            <Type class="size-4" />
            {#if currentFontFamily || currentFontSize || currentLineHeight}
              <span class="absolute -bottom-0.5 left-1/2 h-1.5 w-4 -translate-x-1/2 rounded-full bg-primary/30"></span>
            {/if}
          </Button>
          {/snippet}
        </Popover.Trigger>
        <Popover.Content class="w-80 space-y-4 p-3" align="start">
          {#if visibleTextMenuActions.length > 0}
            <div class="space-y-2">
              <p class="text-sm font-medium">Text</p>
              <div class="grid grid-cols-4 gap-2">
                {#each visibleTextMenuActions as action (action)}
                  <button
                    type="button"
                    class={`flex h-9 items-center justify-center rounded-md border text-sm transition-colors hover:bg-muted ${isActive(action) ? "border-foreground bg-muted" : "border-border/70 bg-background"}`}
                    onmousedown={keepEditorSelection}
                    onclick={() => onaction?.(action)}
                    aria-label={actionLabels[action]}
                    title={actionLabels[action]}
                  >
                    {#if action === "mention"}
                      <span class="font-semibold">@</span>
                    {:else}
                      {@const Icon = iconFor(action)}
                      <Icon class="size-4" />
                    {/if}
                  </button>
                {/each}
              </div>
            </div>
          {/if}
          <div class="space-y-2">
            <div class="flex items-center justify-between gap-3">
              <div>
                <p class="text-sm font-medium">Font family</p>
                <p class="text-xs text-muted-foreground">A restrained set of editorial accents for inline emphasis.</p>
              </div>
              <button
                type="button"
                class="text-xs text-muted-foreground hover:text-foreground"
                onmousedown={keepEditorSelection}
                onclick={() => applyFontFamily(null)}
              >
                Clear
              </button>
            </div>
            <div class="grid grid-cols-3 gap-2">
              {#each fontFamilyOptions as option}
                <button
                  type="button"
                  class={`rounded-xl border px-3 py-2 text-left transition-colors hover:bg-muted ${currentFontFamily === option.value || (!currentFontFamily && option.value === null) ? "border-foreground bg-muted" : "border-border/70 bg-background"}`}
                  onmousedown={keepEditorSelection}
                  onclick={() => applyFontFamily(option.value)}
                >
                  <span class="block text-sm font-medium">{option.label}</span>
                  <span class="block text-xs text-muted-foreground">{option.preview}</span>
                </button>
              {/each}
            </div>
          </div>

          <div class="space-y-2">
            <div class="flex items-center justify-between gap-3">
              <div>
                <p class="text-sm font-medium">Font size</p>
                <p class="text-xs text-muted-foreground">A compact scale for emphasis without turning content into a layout canvas.</p>
              </div>
              <button
                type="button"
                class="text-xs text-muted-foreground hover:text-foreground"
                onmousedown={keepEditorSelection}
                onclick={() => applyFontSize(null)}
              >
                Clear
              </button>
            </div>
            <div class="grid grid-cols-6 gap-2">
              {#each fontSizeOptions as option}
                <button
                  type="button"
                  class={`rounded-xl border px-2 py-2 text-center text-sm transition-colors hover:bg-muted ${currentFontSize === option.value || (!currentFontSize && option.value === null) ? "border-foreground bg-muted" : "border-border/70 bg-background"}`}
                  onmousedown={keepEditorSelection}
                  onclick={() => applyFontSize(option.value)}
                >
                  {option.label}
                </button>
              {/each}
            </div>
          </div>

          <div class="space-y-2">
            <div class="flex items-center justify-between gap-3">
              <div>
                <p class="text-sm font-medium">Line height</p>
                <p class="text-xs text-muted-foreground">Give selected text a tighter or looser rhythm when it really helps readability.</p>
              </div>
              <button
                type="button"
                class="text-xs text-muted-foreground hover:text-foreground"
                onmousedown={keepEditorSelection}
                onclick={() => applyLineHeight(null)}
              >
                Clear
              </button>
            </div>
            <div class="grid grid-cols-5 gap-2">
              {#each lineHeightOptions as option}
                <button
                  type="button"
                  class={`rounded-xl border px-2 py-2 text-center text-sm transition-colors hover:bg-muted ${currentLineHeight === option.value || (!currentLineHeight && option.value === null) ? "border-foreground bg-muted" : "border-border/70 bg-background"}`}
                  onmousedown={keepEditorSelection}
                  onclick={() => applyLineHeight(option.value)}
                >
                  {option.label}
                </button>
              {/each}
            </div>
          </div>
        </Popover.Content>
      </Popover.Root>
    {/if}

    {#if showColorControl}
      <Popover.Root bind:open={colorPopoverOpen}>
        <Popover.Trigger>
          {#snippet child({ props })}
          <Button {...props}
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
          {/snippet}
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
          {#snippet child({ props })}
          <Button {...props}
            variant="ghost"
            size="sm"
            class="size-8 p-0"
            onmousedown={keepEditorSelection}
            aria-label="Insert emoji"
          >
            <span class="text-base leading-none">😊</span>
          </Button>
          {/snippet}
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

  {#if visibleListActions.length > 0}
    <Separator orientation="vertical" class="mx-1 h-6" />
  {/if}

  {#each visibleListActions as action (action)}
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

  {#if visibleInsertMenuActions.length > 0}
    <Separator orientation="vertical" class="mx-1 h-6" />
    <Popover.Root bind:open={insertPopoverOpen}>
      <Popover.Trigger>
        {#snippet child({ props })}
        <Button {...props}
          variant="ghost"
          size="sm"
          class="h-8 gap-1.5 px-2 text-xs"
          onmousedown={keepEditorSelection}
          aria-label="Insert"
        >
          <PlusCircle class="size-4" />
          Insert
        </Button>
        {/snippet}
      </Popover.Trigger>
      <Popover.Content class="w-56 p-2" align="start">
        <div class="grid gap-1">
          {#each visibleInsertMenuActions as action (action)}
            <button
              type="button"
              class="flex items-center gap-2 rounded-md px-2 py-1.5 text-left text-sm hover:bg-muted"
              onmousedown={keepEditorSelection}
              onclick={() => { insertPopoverOpen = false; onaction?.(action); }}
            >
              {#if action === "insertAudio"}
                <span class="flex size-4 items-center justify-center text-sm leading-none">♪</span>
              {:else}
                {@const Icon = iconFor(action)}
                <Icon class="size-4" />
              {/if}
              <span>{actionLabels[action]}</span>
            </button>
          {/each}
        </div>
      </Popover.Content>
    </Popover.Root>
  {/if}

  </div>
</div>
