<script lang="ts">
  import type { Editor } from "@tiptap/core";
  import { Button } from "$lib/components/ui/button";
  import { Separator } from "$lib/components/ui/separator";
  import {
    Bold,
    Italic,
    Underline,
    Strikethrough,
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
    Undo2,
    Redo2,
    Unlink,
  } from "@lucide/svelte";

  let {
    editor,
    oninsertimage,
    oninsertgrid,
    allowedBlocks = undefined,
  }: {
    editor: Editor;
    oninsertimage?: () => void;
    oninsertgrid?: () => void;
    allowedBlocks?: string[];
  } = $props();

  // Force re-render on editor state changes
  let version = $state(0);
  $effect(() => {
    const handler = () => version++;
    editor.on("selectionUpdate", handler);
    editor.on("transaction", handler);
    return () => {
      editor.off("selectionUpdate", handler);
      editor.off("transaction", handler);
    };
  });

  function toggleLink() {
    if (editor.isActive("link")) {
      editor.chain().focus().unsetLink().run();
    } else {
      const url = prompt("URL:");
      if (url) {
        editor.chain().focus().setLink({ href: url }).run();
      }
    }
  }

  function insertImage() {
    if (oninsertimage) {
      oninsertimage();
      return;
    }
    const url = prompt("Image URL:");
    if (url) {
      editor.chain().focus().setImage({ src: url }).run();
    }
  }

  function insertTable() {
    editor
      .chain()
      .focus()
      .insertTable({ rows: 3, cols: 3, withHeaderRow: true })
      .run();
  }

  function insertGrid() {
    oninsertgrid?.();
  }

  // Ensure version is accessed so toolbar reactively updates
  function isActive(name: string, attrs?: Record<string, unknown>): boolean {
    void version;
    return editor.isActive(name, attrs);
  }

  function canUndo(): boolean {
    void version;
    return editor.can().undo();
  }

  function canRedo(): boolean {
    void version;
    return editor.can().redo();
  }

  interface ToolbarItem {
    icon: typeof Bold;
    label: string;
    action: () => void;
    active?: () => boolean;
    disabled?: () => boolean;
  }

  const formatItems: ToolbarItem[] = [
    {
      icon: Bold,
      label: "Bold",
      action: () => editor.chain().focus().toggleBold().run(),
      active: () => isActive("bold"),
    },
    {
      icon: Italic,
      label: "Italic",
      action: () => editor.chain().focus().toggleItalic().run(),
      active: () => isActive("italic"),
    },
    {
      icon: Underline,
      label: "Underline",
      action: () => editor.chain().focus().toggleUnderline().run(),
      active: () => isActive("underline"),
    },
    {
      icon: Strikethrough,
      label: "Strikethrough",
      action: () => editor.chain().focus().toggleStrike().run(),
      active: () => isActive("strike"),
    },
    {
      icon: Code,
      label: "Inline code",
      action: () => editor.chain().focus().toggleCode().run(),
      active: () => isActive("code"),
    },
  ];

  const headingItems: ToolbarItem[] = [
    {
      icon: Heading1,
      label: "Heading 1",
      action: () => editor.chain().focus().toggleHeading({ level: 1 }).run(),
      active: () => isActive("heading", { level: 1 }),
    },
    {
      icon: Heading2,
      label: "Heading 2",
      action: () => editor.chain().focus().toggleHeading({ level: 2 }).run(),
      active: () => isActive("heading", { level: 2 }),
    },
    {
      icon: Heading3,
      label: "Heading 3",
      action: () => editor.chain().focus().toggleHeading({ level: 3 }).run(),
      active: () => isActive("heading", { level: 3 }),
    },
  ];

  const blockItems: ToolbarItem[] = [
    {
      icon: List,
      label: "Bullet list",
      action: () => editor.chain().focus().toggleBulletList().run(),
      active: () => isActive("bulletList"),
    },
    {
      icon: ListOrdered,
      label: "Ordered list",
      action: () => editor.chain().focus().toggleOrderedList().run(),
      active: () => isActive("orderedList"),
    },
    {
      icon: ListChecks,
      label: "Task list",
      action: () => editor.chain().focus().toggleTaskList().run(),
      active: () => isActive("taskList"),
    },
    {
      icon: Quote,
      label: "Blockquote",
      action: () => editor.chain().focus().toggleBlockquote().run(),
      active: () => isActive("blockquote"),
    },
    {
      icon: CodeSquare,
      label: "Code block",
      action: () => editor.chain().focus().toggleCodeBlock().run(),
      active: () => isActive("codeBlock"),
    },
    {
      icon: Minus,
      label: "Divider",
      action: () => editor.chain().focus().setHorizontalRule().run(),
    },
  ];

  let visibleHeadingItems = $derived(isBlockAllowed("heading") ? headingItems : []);
  let visibleBlockItems = $derived(
    blockItems.filter((item) => {
      switch (item.label) {
        case "Bullet list":
        case "Ordered list":
        case "Task list":
          return isBlockAllowed("list");
        case "Blockquote":
          return isBlockAllowed("quote");
        case "Code block":
          return isBlockAllowed("code");
        case "Divider":
          return isBlockAllowed("divider");
        default:
          return true;
      }
    }),
  );

  function isBlockAllowed(blockType: string): boolean {
    if (!allowedBlocks || allowedBlocks.length === 0) return true;
    return allowedBlocks.includes(blockType);
  }
</script>

<div
  class="flex flex-wrap items-center gap-0.5 border-b px-2 py-1.5"
  role="toolbar"
  aria-label="Editor formatting"
>
  <!-- Undo / Redo -->
  <Button
    variant="ghost"
    size="sm"
    class="size-8 p-0"
    onclick={() => editor.chain().focus().undo().run()}
    disabled={!canUndo()}
    aria-label="Undo"
  >
    <Undo2 class="size-4" />
  </Button>
  <Button
    variant="ghost"
    size="sm"
    class="size-8 p-0"
    onclick={() => editor.chain().focus().redo().run()}
    disabled={!canRedo()}
    aria-label="Redo"
  >
    <Redo2 class="size-4" />
  </Button>

  {#if visibleBlockItems.length > 0}
    <Separator orientation="vertical" class="mx-1 h-6" />
  {/if}

  <!-- Headings -->
  {#each visibleHeadingItems as item}
    <Button
      variant="ghost"
      size="sm"
      class="size-8 p-0 {item.active?.() ? 'bg-muted' : ''}"
      onclick={item.action}
      aria-label={item.label}
    >
      <item.icon class="size-4" />
    </Button>
  {/each}

  {#if visibleHeadingItems.length > 0}
    <Separator orientation="vertical" class="mx-1 h-6" />
  {/if}

  <!-- Inline formatting -->
  {#each formatItems as item}
    <Button
      variant="ghost"
      size="sm"
      class="size-8 p-0 {item.active?.() ? 'bg-muted' : ''}"
      onclick={item.action}
      aria-label={item.label}
    >
      <item.icon class="size-4" />
    </Button>
  {/each}

  <!-- Link -->
  <Button
    variant="ghost"
    size="sm"
    class="size-8 p-0 {isActive('link') ? 'bg-muted' : ''}"
    onclick={toggleLink}
    aria-label={isActive("link") ? "Remove link" : "Add link"}
  >
    {#if isActive("link")}
      <Unlink class="size-4" />
    {:else}
      <Link class="size-4" />
    {/if}
  </Button>

  <Separator orientation="vertical" class="mx-1 h-6" />

  <!-- Block types -->
  {#each visibleBlockItems as item}
    <Button
      variant="ghost"
      size="sm"
      class="size-8 p-0 {item.active?.() ? 'bg-muted' : ''}"
      onclick={item.action}
      aria-label={item.label}
    >
      <item.icon class="size-4" />
    </Button>
  {/each}

  <!-- Insert -->
  {#if isBlockAllowed("image") || isBlockAllowed("table") || isBlockAllowed("grid")}
    <Separator orientation="vertical" class="mx-1 h-6" />
    {#if isBlockAllowed("image")}
      <Button
        variant="ghost"
        size="sm"
        class="size-8 p-0"
        onclick={insertImage}
        aria-label="Insert image"
      >
        <ImagePlus class="size-4" />
      </Button>
    {/if}
    {#if isBlockAllowed("table")}
      <Button
        variant="ghost"
        size="sm"
        class="size-8 p-0"
        onclick={insertTable}
        aria-label="Insert table"
      >
        <Table class="size-4" />
      </Button>
    {/if}
    {#if isBlockAllowed("grid")}
      <Button
        variant="ghost"
        size="sm"
        class="size-8 p-0"
        onclick={insertGrid}
        aria-label="Insert grid"
      >
        <Columns2 class="size-4" />
      </Button>
    {/if}
  {/if}
</div>
