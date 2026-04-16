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
  import {
    buildBlockEditorCommandDefinitions,
    isBlockEditorCommandAllowed,
    type BlockEditorCommandDefinition,
    type BlockEditorSlashCommandId,
  } from "$lib/editor/document-editor-contract";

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
    onselect: (command: BlockEditorSlashCommandId) => void;
    onclose: () => void;
  } = $props();

  let menuRef: HTMLDivElement | undefined = $state();
  let filter = $state("");
  let selectedIndex = $state(0);

  const commandIcons = {
    paragraph: Pilcrow,
    heading1: Heading1,
    heading2: Heading2,
    heading3: Heading3,
    bulletList: List,
    orderedList: ListOrdered,
    taskList: ListChecks,
    blockquote: Quote,
    codeBlock: CodeSquare,
    horizontalRule: Minus,
    image: ImagePlus,
    table: Table,
    grid: Columns2,
    callout: MessageSquare,
    button: MousePointerClick,
  } satisfies Record<BlockEditorCommandDefinition["icon"], typeof Pilcrow>;

  let commands = $derived(buildBlockEditorCommandDefinitions(customBlocks));
  let filtered = $derived(
    filter
      ? commands.filter(
          (command) =>
            command.label.toLowerCase().includes(filter.toLowerCase()) ||
            command.description.toLowerCase().includes(filter.toLowerCase()),
        )
      : commands,
  );
  let visibleCommands = $derived(
    filtered.filter((command) => isBlockEditorCommandAllowed(command.id, allowedBlocks)),
  );

  function iconFor(command: BlockEditorCommandDefinition) {
    return commandIcons[command.icon];
  }

  $effect(() => {
    void filtered;
    selectedIndex = 0;
  });

  onMount(() => {
    function handleKeydown(event: KeyboardEvent) {
      if (event.key === "Escape") {
        onclose();
        return;
      }
      if (event.key === "ArrowDown") {
        if (visibleCommands.length === 0) return;
        event.preventDefault();
        selectedIndex = (selectedIndex + 1) % visibleCommands.length;
        return;
      }
      if (event.key === "ArrowUp") {
        if (visibleCommands.length === 0) return;
        event.preventDefault();
        selectedIndex =
          (selectedIndex - 1 + visibleCommands.length) % visibleCommands.length;
        return;
      }
      if (event.key === "Enter") {
        event.preventDefault();
        if (visibleCommands[selectedIndex]) {
          onselect(visibleCommands[selectedIndex].id);
        }
        return;
      }
      if (event.key === "Backspace") {
        if (filter.length === 0) {
          onclose();
        } else {
          filter = filter.slice(0, -1);
        }
        return;
      }
      if (event.key.length === 1 && !event.ctrlKey && !event.metaKey) {
        filter += event.key;
      }
    }

    function handleClick(event: MouseEvent) {
      if (menuRef && !menuRef.contains(event.target as Node)) {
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
    {#each visibleCommands as command, index (command.id)}
      {@const Icon = iconFor(command)}
      <button
        class="flex w-full items-center gap-3 rounded-md px-2 py-1.5 text-left text-sm transition-colors {index ===
        selectedIndex
          ? 'bg-accent text-accent-foreground'
          : 'hover:bg-accent/50'}"
        role="option"
        aria-selected={index === selectedIndex}
        onclick={() => onselect(command.id)}
        onmouseenter={() => (selectedIndex = index)}
      >
        <Icon class="size-4 shrink-0" />
        <div class="min-w-0">
          <div class="font-medium">{command.label}</div>
          <div class="truncate text-xs text-muted-foreground">{command.description}</div>
        </div>
      </button>
    {/each}
  {/if}
</div>
