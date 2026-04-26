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
    Paperclip,
    Table,
    Columns2,
    ChevronDown,
    PlaySquare,
    Sigma,
    MessageSquare,
    MousePointerClick,
  } from "@lucide/svelte";
  import type { ExtensionNodeType } from "$lib/api/extensions";
  import {
    buildBlockEditorCommandDefinitions,
    isBlockEditorCommandAllowed,
    type BlockEditorCommandDefinition,
    type BlockEditorSlashCommandId,
  } from "$lib/editor/document-editor-contract";

  let {
    x,
    y,
    customNodes = [],
    allowedNodes = undefined,
    onselect,
    onclose,
  }: {
    x: number;
    y: number;
    customNodes?: ExtensionNodeType[];
    allowedNodes?: string[];
    onselect: (command: BlockEditorSlashCommandId) => void;
    onclose: () => void;
  } = $props();

  let menuRef: HTMLDivElement | undefined = $state();
  let listRef: HTMLDivElement | undefined = $state();
  let menuLeft = $state(12);
  let menuTop = $state(12);
  let filter = $state("");
  let selectedIndex = $state(0);
  const groupLabels = {
    basic: "Basic",
    lists: "Lists",
    media: "Media & embeds",
    layout: "Layout",
    custom: "Custom nodes",
  } satisfies Record<BlockEditorCommandDefinition["group"], string>;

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
    audio: Paperclip,
    file: Paperclip,
    embed: PlaySquare,
    table: Table,
    grid: Columns2,
    details: ChevronDown,
    youtube: PlaySquare,
    twitch: PlaySquare,
    mermaid: Sigma,
    blockMath: Sigma,
    callout: MessageSquare,
    button: MousePointerClick,
  } satisfies Record<BlockEditorCommandDefinition["icon"], typeof Pilcrow>;

  let commands = $derived(buildBlockEditorCommandDefinitions(customNodes));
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
    filtered.map((command) => ({
      command,
      allowed: isBlockEditorCommandAllowed(command.id, allowedNodes),
    })),
  );
  let visibleCommandCount = $derived(visibleCommands.length);
  let enabledCommandCount = $derived(visibleCommands.filter((item) => item.allowed).length);
  let hasBlockedCommands = $derived(enabledCommandCount < visibleCommandCount);

  function firstAllowedIndex(items: typeof visibleCommands) {
    const index = items.findIndex((item) => item.allowed);
    return index >= 0 ? index : 0;
  }

  function iconFor(command: BlockEditorCommandDefinition) {
    return commandIcons[command.icon];
  }

  function updateMenuPlacement() {
    if (!menuRef || typeof window === "undefined") return;
    const viewportPadding = 12;
    const menuWidth = menuRef.offsetWidth || 256;
    const menuHeight = menuRef.offsetHeight || 320;
    const maxLeft = Math.max(viewportPadding, window.innerWidth - menuWidth - viewportPadding);
    menuLeft = Math.min(Math.max(viewportPadding, x), maxLeft);

    const belowTop = y;
    const belowBottom = belowTop + menuHeight;
    const aboveTop = y - menuHeight - 8;
    const canOpenBelow = belowBottom <= window.innerHeight - viewportPadding;
    const canOpenAbove = aboveTop >= viewportPadding;

    if (!canOpenBelow && canOpenAbove) {
      menuTop = aboveTop;
      return;
    }

    const maxTop = Math.max(viewportPadding, window.innerHeight - menuHeight - viewportPadding);
    menuTop = Math.min(Math.max(viewportPadding, belowTop), maxTop);
  }

  function keepEditorSelection(event: MouseEvent) {
    event.preventDefault();
  }

  $effect(() => {
    visibleCommandCount;
    selectedIndex = firstAllowedIndex(visibleCommands);
  });

  $effect(() => {
    x;
    y;
    filter;
    visibleCommandCount;
    updateMenuPlacement();
  });

  $effect(() => {
    selectedIndex;
    visibleCommandCount;
    const activeOption = listRef?.querySelector<HTMLElement>(`[data-command-index="${selectedIndex}"]`);
    activeOption?.scrollIntoView({ block: "nearest" });
  });

  onMount(() => {
    function handleKeydown(event: KeyboardEvent) {
      if (event.key === "Escape") {
        event.preventDefault();
        onclose();
        return;
      }
      if (event.key === "Tab") {
        if (!visibleCommands[selectedIndex]?.allowed) return;
        event.preventDefault();
        onselect(visibleCommands[selectedIndex].command.id);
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
        if (visibleCommands[selectedIndex]?.allowed) {
          onselect(visibleCommands[selectedIndex].command.id);
        }
        return;
      }
      if (event.key === "Backspace") {
        event.preventDefault();
        if (filter.length === 0) {
          onclose();
        } else {
          filter = filter.slice(0, -1);
        }
        return;
      }
      if (event.key.length === 1 && !event.ctrlKey && !event.metaKey && !event.altKey) {
        event.preventDefault();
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
    window.addEventListener("resize", updateMenuPlacement);
    return () => {
      document.removeEventListener("keydown", handleKeydown, true);
      document.removeEventListener("mousedown", handleClick);
      window.removeEventListener("resize", updateMenuPlacement);
    };
  });
</script>

<div
  bind:this={menuRef}
  class="fixed z-50 w-[min(20rem,calc(100vw-1.5rem))] overflow-hidden rounded-2xl border border-border/70 bg-popover/98 shadow-2xl backdrop-blur"
  style="left: {menuLeft}px; top: {menuTop}px;"
  role="listbox"
  aria-label="Insert node"
>
  <div class="border-b border-border/70 bg-muted/40 px-3 py-2.5">
    <div class="flex items-center justify-between gap-3">
      <div class="min-w-0">
        <p class="text-[11px] font-semibold uppercase tracking-[0.16em] text-muted-foreground">Insert node</p>
        <p class="mt-1 text-sm text-foreground">
          {filter ? `/${filter}` : "Type to filter or use arrow keys"}
        </p>
      </div>
      <div class="rounded-full border border-border/70 bg-background px-2 py-1 text-[10px] font-medium text-muted-foreground">
        {enabledCommandCount} available
      </div>
    </div>
    {#if hasBlockedCommands}
      <p class="mt-2 text-xs text-muted-foreground">
        Some nodes are unavailable because this field does not allow them yet.
      </p>
    {/if}
  </div>

  <div bind:this={listRef} class="max-h-[min(24rem,calc(100vh-7rem))] overflow-y-auto p-1.5">
    {#if visibleCommands.length === 0}
      <div class="px-3 py-8 text-center text-sm text-muted-foreground">
        No matching nodes
      </div>
    {:else}
      {#each visibleCommands as item, index (item.command.id)}
        {@const command = item.command}
        {@const Icon = iconFor(command)}
        {@const showGroupLabel = index === 0 || visibleCommands[index - 1]?.command.group !== command.group}
        {#if showGroupLabel}
          <div class="px-3 pb-1 pt-2 text-[11px] font-semibold uppercase tracking-[0.14em] text-muted-foreground">
            {groupLabels[command.group]}
          </div>
        {/if}
        <button
          class={`flex w-full items-start gap-3 rounded-xl px-3 py-2.5 text-left text-sm transition-colors ${
            index === selectedIndex
              ? "bg-accent text-accent-foreground"
              : item.allowed
                ? "hover:bg-accent/50"
                : "opacity-65"
          }`}
          role="option"
          aria-selected={index === selectedIndex}
          aria-disabled={!item.allowed}
          data-command-index={index}
          onmousedown={keepEditorSelection}
          onclick={() => {
            if (!item.allowed) return;
            onselect(command.id);
          }}
          onmouseenter={() => (selectedIndex = index)}
        >
          <span class={`mt-0.5 flex size-8 shrink-0 items-center justify-center rounded-lg border ${index === selectedIndex ? "border-transparent bg-background/70 text-foreground" : "border-border/70 bg-background text-muted-foreground"}`}>
            <Icon class="size-4 shrink-0" />
          </span>
          <span class="min-w-0">
            <span class="flex items-center gap-2">
              <span class="font-medium">{command.label}</span>
              {#if !item.allowed}
                <span class="rounded-full border border-border/70 px-2 py-0.5 text-[10px] font-medium uppercase tracking-[0.08em] text-muted-foreground">
                  Not enabled
                </span>
              {/if}
            </span>
            <span class="mt-0.5 block text-xs leading-5 text-muted-foreground">
              {#if item.allowed}
                {command.description}
              {:else}
                Enable this node in the document field or collection whitelist to use it here.
              {/if}
            </span>
          </span>
        </button>
      {/each}
    {/if}
  </div>
  <div class="border-t border-border/70 bg-muted/30 px-3 py-2 text-[11px] text-muted-foreground">
    Paste or drop files anywhere in the document to upload them.
  </div>
</div>
