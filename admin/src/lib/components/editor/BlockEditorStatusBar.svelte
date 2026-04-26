<script lang="ts">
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
    <button
      type="button"
      class={`rounded-full border px-2.5 py-1 transition-colors ${vimEnabled ? "border-primary/40 bg-primary/10 text-foreground" : "border-border/70 hover:bg-muted hover:text-foreground"}`}
      onclick={() => ontogglevimmode?.()}
    >
      {vimEnabled ? "Disable Vim" : "Enable Vim"}
    </button>
    {#if vimEnabled}
      <span class="rounded-full border border-primary/30 bg-primary/8 px-2.5 py-1 font-medium tracking-[0.14em] text-foreground">
        {vimMode === "normal" ? "NORMAL" : "INSERT"}
      </span>
    {/if}
    <button
      type="button"
      class={`rounded-full border px-2.5 py-1 transition-colors ${invisibleCharactersVisible ? "border-primary/40 bg-primary/10 text-foreground" : "border-border/70 hover:bg-muted hover:text-foreground"}`}
      onclick={() => ontoggleinvisiblecharacters?.()}
    >
      {invisibleCharactersVisible ? "Hide invisibles" : "Show invisibles"}
    </button>
    {#if showUploadHint}
      <span class="hidden md:inline">Paste or drop files to upload</span>
    {/if}
    <span>{readingTime}</span>
  </div>
</div>
