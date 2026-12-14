<script lang="ts">
  import * as Popover from "$lib/components/ui/popover";
  import { Button } from "$lib/components/ui/button";
  import { Settings2 } from "@lucide/svelte";
  import type { VimEditorMode } from "$lib/editor/tiptap-document-runtime";

  let {
    characterCount = 0,
    wordCount = 0,
    readingTime = "0 min",
    vimEnabled = false,
    vimMode = "insert",
    showUploadHint = false,
    invisibleCharactersVisible = false,
    ontogglevimmode,
    ontoggleinvisiblecharacters,
  }: {
    characterCount?: number;
    wordCount?: number;
    readingTime?: string;
    vimEnabled?: boolean;
    vimMode?: VimEditorMode;
    showUploadHint?: boolean;
    invisibleCharactersVisible?: boolean;
    ontogglevimmode?: () => void;
    ontoggleinvisiblecharacters?: () => void;
  } = $props();
</script>

<div class="flex items-center justify-between border-t px-4 py-2 text-xs text-muted-foreground">
  <div class="flex items-center gap-4">
    <span>{characterCount} characters</span>
    <span>{wordCount} words</span>
  </div>
  <div class="flex items-center gap-4">
    {#if vimEnabled}
      <span class="font-medium text-foreground">
        {vimMode === "normal" ? "NORMAL" : "INSERT"}
      </span>
    {/if}
    {#if showUploadHint}
      <span class="hidden md:inline">Paste or drop files to upload</span>
    {/if}
    <span>{readingTime}</span>
    <Popover.Root>
      <Popover.Trigger>
        {#snippet child({ props })}
        <Button {...props} variant="ghost" size="icon-sm" aria-label="Editor options">
          <Settings2 class="size-3.5" />
        </Button>
        {/snippet}
      </Popover.Trigger>
      <Popover.Content align="end" class="w-52 p-2">
        <button
          type="button"
          class="flex w-full items-center justify-between rounded-md px-2 py-1.5 text-left text-xs hover:bg-muted hover:text-foreground"
          onclick={() => ontogglevimmode?.()}
        >
          <span>Vim mode</span>
          <span class="text-muted-foreground">{vimEnabled ? "On" : "Off"}</span>
        </button>
        <button
          type="button"
          class="flex w-full items-center justify-between rounded-md px-2 py-1.5 text-left text-xs hover:bg-muted hover:text-foreground"
          onclick={() => ontoggleinvisiblecharacters?.()}
        >
          <span>Invisible characters</span>
          <span class="text-muted-foreground">{invisibleCharactersVisible ? "On" : "Off"}</span>
        </button>
      </Popover.Content>
    </Popover.Root>
  </div>
</div>
