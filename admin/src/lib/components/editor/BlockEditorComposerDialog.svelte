<script lang="ts">
  import { tick } from "svelte";
  import { Button } from "$lib/components/ui/button";
  import * as Dialog from "$lib/components/ui/dialog";
  import { Input } from "$lib/components/ui/input";
  import { Label } from "$lib/components/ui/label";
  import * as Select from "$lib/components/ui/select";
  import {
    normalizeEmbedInput,
    supportedEmbedProviderExample,
    supportedEmbedProviderLabel,
    supportedEmbedProviders,
    type SupportedEmbedProvider,
  } from "$lib/editor/embed-providers";
  import type { EditorDialogRequest } from "$lib/editor/tiptap-document-runtime";

  let {
    open = false,
    onopenchange,
    request = null,
    onsubmit,
    onremove,
  }: {
    open?: boolean;
    onopenchange?: (open: boolean) => void;
    request?: EditorDialogRequest | null;
    onsubmit?: (payload: { value: string; provider?: string }) => void;
    onremove?: () => void;
  } = $props();

  let draftValue = $state("");
  let embedProvider = $state<SupportedEmbedProvider>("codepen");
  let syncKey = $state("");
  let primaryField = $state<HTMLInputElement | HTMLTextAreaElement | null>(null);

  $effect(() => {
    const requestPos = request && "pos" in request ? request.pos : undefined;
    const requestProvider = request && "provider" in request ? request.provider : undefined;
    const nextKey = request
      ? `${request.kind}:${request.mode}:${requestPos ?? "new"}:${request.currentValue}:${requestProvider ?? ""}`
      : "";
    if (nextKey === syncKey) return;
    syncKey = nextKey;
    draftValue = request?.currentValue ?? "";
    if (request?.kind === "embed") {
      const normalized = draftValue ? normalizeEmbedInput(draftValue) : null;
      const candidate = (normalized?.provider
        ?? (request.provider as SupportedEmbedProvider | undefined)
        ?? "codepen");
      embedProvider = supportedEmbedProviders().includes(candidate)
        ? candidate
        : "codepen";
    }
  });

  $effect(() => {
    if (!open || !request) return;
    void tick().then(() => {
      primaryField?.focus();
      if (primaryField instanceof HTMLInputElement || primaryField instanceof HTMLTextAreaElement) {
        primaryField.select?.();
      }
    });
  });

  let dialogTitle = $derived.by(() => {
    if (!request) return "";
    switch (request.kind) {
      case "link":
        return request.mode === "edit" ? "Edit link" : "Add link";
      case "mention":
        return request.mode === "edit" ? "Edit mention" : "Insert mention";
      case "inlineMath":
        return request.mode === "edit" ? "Edit inline math" : "Insert inline math";
      case "blockMath":
        return request.mode === "edit" ? "Edit math block" : "Insert math block";
      case "embed":
        return request.mode === "edit" ? "Edit embed" : "Insert embed";
      case "youtube":
        return request.mode === "edit" ? "Edit YouTube video" : "Insert YouTube video";
      case "twitch":
        return request.mode === "edit" ? "Edit Twitch embed" : "Insert Twitch embed";
      case "mermaid":
        return request.mode === "edit" ? "Edit Mermaid diagram" : "Insert Mermaid diagram";
    }
  });

  let dialogDescription = $derived.by(() => {
    if (!request) return "";
    switch (request.kind) {
      case "link":
        return request.selectionText
          ? `Link the current selection without moving back to the toolbar later.`
          : "Paste the destination you want this link to open.";
      case "mention":
        return "Use a readable label now. We can layer richer mention lookups on top later.";
      case "inlineMath":
        return "Write the raw LaTeX source. Delimiters are not needed here.";
      case "blockMath":
        return "Write the block-level LaTeX source. Delimiters are not needed here.";
      case "embed":
        return "Choose a provider, then paste a supported URL. We’ll normalize it before saving.";
      case "youtube":
        return "Paste a YouTube URL and we’ll turn it into an embedded player.";
      case "twitch":
        return "Paste a Twitch video or clip URL and we’ll embed it in the document.";
      case "mermaid":
        return "Write Mermaid source directly here so multi-line diagrams are practical.";
    }
  });

  let validationMessage = $derived.by(() => {
    if (!request) return "No request";
    const nextValue = draftValue.trim();
    if (!nextValue) {
      switch (request.kind) {
        case "link":
          return "Add a URL to continue.";
        case "mention":
          return "Add a mention label to continue.";
        case "inlineMath":
        case "blockMath":
          return "Add LaTeX to continue.";
        case "embed":
          return "Paste an embed URL to continue.";
        case "youtube":
        case "twitch":
          return "Paste a URL to continue.";
        case "mermaid":
          return "Add Mermaid source to continue.";
      }
    }

    if (request.kind === "embed") {
      const normalized = normalizeEmbedInput(nextValue);
      if (!normalized) {
        return "That URL is not supported yet. Start with CodePen or GitHub Gist.";
      }
      if (normalized.provider !== embedProvider) {
        return `That URL looks like ${supportedEmbedProviderLabel(normalized.provider)}, not ${supportedEmbedProviderLabel(embedProvider)}.`;
      }
    }

    return "";
  });

  let canSubmit = $derived(Boolean(request) && !validationMessage);

  function slugifyMentionID(value: string) {
    const normalized = value
      .trim()
      .toLowerCase()
      .replace(/[^a-z0-9]+/g, "-")
      .replace(/^-+|-+$/g, "");
    return normalized || "mention";
  }

  function submit() {
    if (!request || !canSubmit) return;
    onsubmit?.({
      value: draftValue,
      provider: request.kind === "embed" ? embedProvider : undefined,
    });
  }

  function handleKeydown(event: KeyboardEvent) {
    if ((event.metaKey || event.ctrlKey) && event.key === "Enter") {
      event.preventDefault();
      submit();
    }
  }
</script>

<Dialog.Root open={open} onOpenChange={(nextOpen) => onopenchange?.(nextOpen)}>
  <Dialog.Content class="sm:max-w-xl">
    <Dialog.Header>
      <Dialog.Title>{dialogTitle}</Dialog.Title>
      <Dialog.Description>{dialogDescription}</Dialog.Description>
    </Dialog.Header>

    <Dialog.Body>
      {#if request}
        <form
          class="space-y-4"
          onsubmit={(event) => {
            event.preventDefault();
            submit();
          }}
        >
          {#if request.kind === "embed"}
            <div class="grid gap-4 sm:grid-cols-[12rem,1fr]">
              <div class="space-y-2">
                <Label for="editor-embed-provider">Provider</Label>
                <Select.Root
                  type="single"
                  value={embedProvider}
                  onValueChange={(value) => {
                    if (value) {
                      embedProvider = value as SupportedEmbedProvider;
                    }
                  }}
                >
                  <Select.Trigger id="editor-embed-provider" class="w-full">
                    {supportedEmbedProviderLabel(embedProvider)}
                  </Select.Trigger>
                  <Select.Content>
                    {#each supportedEmbedProviders() as provider}
                      <Select.Item value={provider}>
                        {supportedEmbedProviderLabel(provider)}
                      </Select.Item>
                    {/each}
                  </Select.Content>
                </Select.Root>
              </div>

              <div class="space-y-2">
                <Label for="editor-embed-url">Embed URL</Label>
                <Input
                  id="editor-embed-url"
                  bind:value={draftValue}
                  bind:ref={primaryField}
                  placeholder={supportedEmbedProviderExample(embedProvider)}
                  onkeydown={handleKeydown}
                />
                <p class="text-xs text-muted-foreground">
                  Example: <code>{supportedEmbedProviderExample(embedProvider)}</code>
                </p>
              </div>
            </div>
          {:else if request.kind === "mermaid"}
            <div class="space-y-2">
              <Label for="editor-mermaid-source">Mermaid source</Label>
              <textarea
                id="editor-mermaid-source"
                bind:value={draftValue}
                bind:this={primaryField}
                rows="10"
                onkeydown={handleKeydown}
                class="dark:bg-input/30 border-input focus-visible:border-ring focus-visible:ring-ring/50 min-h-48 w-full rounded-md border bg-transparent px-3 py-2 text-sm shadow-xs outline-none focus-visible:ring-3"
                placeholder={`flowchart TD\n  Start --> Review\n  Review --> Publish`}
              ></textarea>
              <p class="text-xs text-muted-foreground">
                Multi-line diagrams belong here, not in a browser prompt. Use <kbd class="rounded border px-1 py-0.5 text-[10px]">Ctrl</kbd>/<kbd class="rounded border px-1 py-0.5 text-[10px]">Cmd</kbd> + <kbd class="rounded border px-1 py-0.5 text-[10px]">Enter</kbd> to save quickly.
              </p>
            </div>
          {:else if request.kind === "blockMath"}
            <div class="space-y-2">
              <Label for="editor-block-math">LaTeX source</Label>
              <textarea
                id="editor-block-math"
                bind:value={draftValue}
                bind:this={primaryField}
                rows="6"
                onkeydown={handleKeydown}
                class="dark:bg-input/30 border-input focus-visible:border-ring focus-visible:ring-ring/50 min-h-32 w-full rounded-md border bg-transparent px-3 py-2 font-mono text-sm shadow-xs outline-none focus-visible:ring-3"
                placeholder={`\\int_0^1 x^2\\,dx = \\frac{1}{3}`}
              ></textarea>
            </div>
          {:else}
            <div class="space-y-2">
              <Label
                for={request.kind === "link"
                  ? "editor-link-value"
                  : request.kind === "mention"
                    ? "editor-mention-value"
                    : request.kind === "inlineMath"
                      ? "editor-inline-math-value"
                      : request.kind === "youtube"
                        ? "editor-youtube-value"
                        : "editor-twitch-value"}
              >
                {#if request.kind === "link"}
                  URL
                {:else if request.kind === "mention"}
                  Mention label
                {:else if request.kind === "inlineMath"}
                  LaTeX source
                {:else if request.kind === "youtube"}
                  YouTube URL
                {:else}
                  Twitch URL
                {/if}
              </Label>
              <Input
                id={request.kind === "link"
                  ? "editor-link-value"
                  : request.kind === "mention"
                    ? "editor-mention-value"
                    : request.kind === "inlineMath"
                      ? "editor-inline-math-value"
                      : request.kind === "youtube"
                        ? "editor-youtube-value"
                        : "editor-twitch-value"}
                bind:value={draftValue}
                bind:ref={primaryField}
                onkeydown={handleKeydown}
                placeholder={request.kind === "link"
                  ? "https://example.com"
                  : request.kind === "mention"
                    ? "Ada Lovelace"
                    : request.kind === "inlineMath"
                      ? "E = mc^2"
                      : request.kind === "youtube"
                        ? "https://www.youtube.com/watch?v=..."
                        : "https://www.twitch.tv/videos/..."}
              />
              {#if request.kind === "mention"}
                <p class="text-xs text-muted-foreground">
                  This will be saved as <code>@{draftValue.trim() || "mention"}</code> with ID <code>{slugifyMentionID(draftValue)}</code>.
                </p>
              {:else if request.kind === "link" && request.selectionText}
                <p class="text-xs text-muted-foreground">
                  The current selection <span class="font-medium text-foreground">“{request.selectionText}”</span> will use this link.
                </p>
              {:else if request.kind === "inlineMath"}
                <p class="text-xs text-muted-foreground">
                  Enter the raw LaTeX expression only. The editor handles rendering for you.
                </p>
              {/if}
            </div>
          {/if}

          {#if validationMessage}
            <div class="rounded-lg border border-amber-300/60 bg-amber-50 px-3 py-2 text-xs text-amber-950">
              {validationMessage}
            </div>
          {/if}
        </form>
      {/if}
    </Dialog.Body>

    <Dialog.Footer>
      {#if request?.kind === "link" && request.mode === "edit"}
        <Button variant="ghost" class="mr-auto text-destructive hover:text-destructive" onclick={() => onremove?.()}>
          Remove link
        </Button>
      {/if}
      <Button variant="outline" onclick={() => onopenchange?.(false)}>
        Cancel
      </Button>
      <Button onclick={submit} disabled={!canSubmit}>
        {request?.mode === "edit" ? "Save changes" : "Insert"}
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>
