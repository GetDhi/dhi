<script lang="ts">
  let {
    characterCount = 0,
    wordCount = 0,
    readingTime = "0 min",
    showUploadHint = false,
    invisibleCharactersVisible = false,
    ontoggleinvisiblecharacters,
  }: {
    characterCount?: number;
    wordCount?: number;
    readingTime?: string;
    showUploadHint?: boolean;
    invisibleCharactersVisible?: boolean;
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
