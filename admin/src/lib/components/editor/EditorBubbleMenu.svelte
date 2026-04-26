<script lang="ts">
  import { Button } from "$lib/components/ui/button";
  import type {
    BlockEditorToolbarAction,
    BlockEditorToolbarState,
  } from "$lib/editor/document-editor-contract";
  import {
    Bold,
    Italic,
    Underline,
    Highlighter,
    Link,
    Unlink,
    Code,
    Sigma,
  } from "@lucide/svelte";

  let {
    state: toolbarState,
    onaction,
    element = $bindable<HTMLDivElement | undefined>(undefined),
  }: {
    state: BlockEditorToolbarState;
    onaction?: (action: BlockEditorToolbarAction) => void;
    element?: HTMLDivElement | undefined;
  } = $props();

  type BubbleMenuAction =
    | "bold"
    | "italic"
    | "underline"
    | "highlight"
    | "mention"
    | "inlineCode"
    | "inlineMath"
    | "toggleLink";

  const actions: BubbleMenuAction[] = [
    "bold",
    "italic",
    "underline",
    "highlight",
    "mention",
    "inlineCode",
    "inlineMath",
    "toggleLink",
  ];

  const actionIcons = {
    bold: Bold,
    italic: Italic,
    underline: Underline,
    highlight: Highlighter,
    inlineCode: Code,
    inlineMath: Sigma,
    toggleLink: Link,
  } satisfies Partial<Record<BubbleMenuAction, typeof Bold>>;

  const actionLabels = {
    bold: "Bold",
    italic: "Italic",
    underline: "Underline",
    highlight: "Highlight",
    mention: "Mention",
    inlineCode: "Inline code",
    inlineMath: "Inline math",
    toggleLink: "Add link",
  } satisfies Record<BubbleMenuAction, string>;

  function isVisible(action: BlockEditorToolbarAction) {
    return toolbarState.visible[action] ?? true;
  }

  function isActive(action: BlockEditorToolbarAction) {
    return toolbarState.active[action] ?? false;
  }

  function isDisabled(action: BlockEditorToolbarAction) {
    return toolbarState.disabled[action] ?? false;
  }

  function keepEditorSelection(event: MouseEvent) {
    event.preventDefault();
  }

  let visibleActions = $derived(actions.filter(isVisible));
</script>

<div
  bind:this={element}
  class="dhi-editor-bubble-menu flex items-center gap-1 rounded-2xl border border-border/80 bg-background/96 px-1.5 py-1.5 shadow-2xl backdrop-blur"
  style="visibility:hidden;opacity:0;position:fixed;left:0;top:0"
  data-has-actions={visibleActions.length > 0 ? "true" : "false"}
  aria-hidden={visibleActions.length > 0 ? "false" : "true"}
>
  {#each visibleActions as action (action)}
    <Button
      variant="ghost"
      size="sm"
      class={`size-8 rounded-xl p-0 ${isActive(action) ? "bg-accent text-accent-foreground" : ""}`}
      onmousedown={keepEditorSelection}
      onclick={() => onaction?.(action)}
      disabled={isDisabled(action)}
      aria-label={action === "toggleLink" && isActive("toggleLink") ? "Remove link" : actionLabels[action]}
    >
      {#if action === "mention"}
        <span class="text-sm font-semibold">@</span>
      {:else}
        {@const Icon = action === "toggleLink" && isActive("toggleLink") ? Unlink : actionIcons[action]}
        <Icon class="size-4" />
      {/if}
    </Button>
  {/each}
</div>
