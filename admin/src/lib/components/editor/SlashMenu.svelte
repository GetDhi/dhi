<script lang="ts">
  import { onMount } from "svelte";
  import {
    Pilcrow,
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
    MessageSquare,
    MousePointerClick,
  } from "@lucide/svelte";
  import type { ExtensionBlockType } from "$lib/api/extensions";
  import { extensionBlockSupportLevel } from "$lib/editor/extension-blocks";

  let {
    x,
    y,
    customBlocks = [],
    allowedBlocks = undefined,
    onselect,
    onclose,
  }: {
    x: number;
    y: number;
    customBlocks?: ExtensionBlockType[];
    allowedBlocks?: string[];
    onselect: (command: string) => void;
    onclose: () => void;
  } = $props();

  let menuRef: HTMLDivElement | undefined = $state();
  let filter = $state("");
  let selectedIndex = $state(0);

  const coreCommands = [
    {
      id: "paragraph",
      label: "Paragraph",
      description: "Plain text block",
      icon: Pilcrow,
    },
    {
      id: "heading1",
      label: "Heading 1",
      description: "Large section heading",
      icon: Heading1,
    },
    {
      id: "heading2",
      label: "Heading 2",
      description: "Medium section heading",
      icon: Heading2,
    },
    {
      id: "heading3",
      label: "Heading 3",
      description: "Small section heading",
      icon: Heading3,
    },
    {
      id: "bulletList",
      label: "Bullet List",
      description: "Unordered list",
      icon: List,
    },
    {
      id: "orderedList",
      label: "Numbered List",
      description: "Ordered list",
      icon: ListOrdered,
    },
    {
      id: "taskList",
      label: "Task List",
      description: "Checklist with checkboxes",
      icon: ListChecks,
    },
    {
      id: "blockquote",
      label: "Quote",
      description: "Blockquote",
      icon: Quote,
    },
    {
      id: "codeBlock",
      label: "Code Block",
      description: "Syntax highlighted code",
      icon: CodeSquare,
    },
    {
      id: "horizontalRule",
      label: "Divider",
      description: "Horizontal rule",
      icon: Minus,
    },
    {
      id: "image",
      label: "Image",
      description: "Embed an image",
      icon: ImagePlus,
    },
    {
      id: "table",
      label: "Table",
      description: "Insert a table",
      icon: Table,
    },
    {
      id: "grid",
      label: "Grid",
      description: "Responsive multi-column layout",
      icon: Columns2,
    },
  ];

  let commands = $derived([
    ...coreCommands,
    ...customBlocks
      .filter((block) => extensionBlockSupportLevel(block) === "complete")
      .map((block) => ({
        id: block.key,
        label: block.editor_label || block.name,
        description: block.description,
        icon: block.style === "button" ? MousePointerClick : MessageSquare,
      })),
  ]);

  let filtered = $derived(
    filter
      ? commands.filter(
          (c) =>
            c.label.toLowerCase().includes(filter.toLowerCase()) ||
            c.description.toLowerCase().includes(filter.toLowerCase()),
        )
      : commands,
  );
  let visibleCommands = $derived(
    !allowedBlocks || allowedBlocks.length === 0
      ? filtered
      : filtered.filter((command) => allowedBlocks.includes(commandToBlockType(command.id))),
  );

  // Reset selection when filtered list changes
  $effect(() => {
    void filtered;
    selectedIndex = 0;
  });

  onMount(() => {
    function handleKeydown(e: KeyboardEvent) {
      if (e.key === "Escape") {
        onclose();
        return;
      }
      if (e.key === "ArrowDown") {
        if (visibleCommands.length === 0) return;
        e.preventDefault();
        selectedIndex = (selectedIndex + 1) % visibleCommands.length;
        return;
      }
      if (e.key === "ArrowUp") {
        if (visibleCommands.length === 0) return;
        e.preventDefault();
        selectedIndex =
          (selectedIndex - 1 + visibleCommands.length) % visibleCommands.length;
        return;
      }
      if (e.key === "Enter") {
        e.preventDefault();
        if (visibleCommands[selectedIndex]) {
          onselect(visibleCommands[selectedIndex].id);
        }
        return;
      }
      // Capture typing for filter (ignore special keys)
      if (e.key === "Backspace") {
        if (filter.length === 0) {
          onclose();
        } else {
          filter = filter.slice(0, -1);
        }
        return;
      }
      if (e.key.length === 1 && !e.ctrlKey && !e.metaKey) {
        filter += e.key;
      }
    }

    function handleClick(e: MouseEvent) {
      if (menuRef && !menuRef.contains(e.target as Node)) {
        onclose();
      }
    }

    document.addEventListener("keydown", handleKeydown, true);
    document.addEventListener("mousedown", handleClick);
    return () => {
      document.removeEventListener("keydown", handleKeydown, true);
      document.removeEventListener("mousedown", handleClick);
    };
  });

  function commandToBlockType(command: string): string {
    switch (command) {
      case "heading1":
      case "heading2":
      case "heading3":
        return "heading";
      case "bulletList":
      case "orderedList":
      case "taskList":
        return "list";
      case "blockquote":
        return "quote";
      case "codeBlock":
        return "code";
      case "horizontalRule":
        return "divider";
      default:
        return command;
    }
  }
</script>

<div
  bind:this={menuRef}
  class="fixed z-50 w-64 rounded-lg border bg-popover p-1 shadow-lg"
  style="left: {x}px; top: {y}px;"
  role="listbox"
  aria-label="Insert block"
>
  {#if filter}
    <div class="mb-1 px-2 py-1 text-xs text-muted-foreground">
      Filter: {filter}
    </div>
  {/if}
  {#if visibleCommands.length === 0}
    <div class="px-2 py-4 text-center text-sm text-muted-foreground">
      No matching blocks
    </div>
  {:else}
    {#each visibleCommands as command, i (command.id)}
      <button
        class="flex w-full items-center gap-3 rounded-md px-2 py-1.5 text-left text-sm transition-colors {i ===
        selectedIndex
          ? 'bg-accent text-accent-foreground'
          : 'hover:bg-accent/50'}"
        role="option"
        aria-selected={i === selectedIndex}
        onclick={() => onselect(command.id)}
        onmouseenter={() => (selectedIndex = i)}
      >
        <div
          class="flex size-8 shrink-0 items-center justify-center rounded border bg-background"
        >
          <command.icon class="size-4" />
        </div>
        <div class="min-w-0">
          <p class="font-medium">{command.label}</p>
          <p class="truncate text-xs text-muted-foreground">
            {command.description}
          </p>
        </div>
      </button>
    {/each}
  {/if}
</div>
