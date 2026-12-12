<script lang="ts">
  import { Combobox } from "bits-ui";
  import { Check, ChevronDown } from "@lucide/svelte";
  import { searchLanguages, type LanguageOption } from "./catalog";

  let {
    value,
    options,
    id,
    onchange,
  }: {
    value: string;
    options: LanguageOption[];
    id: string;
    onchange: (value: string) => void;
  } = $props();
  let query = $state("");
  let open = $state(false);
  const label = $derived(options.find((option) => option.code === value)?.label ?? "");
  const filtered = $derived(open && query.trim() ? searchLanguages(options, query) : []);
  const visible = $derived(filtered.slice(0, 30));
  const items = $derived(visible.map((option) => ({ value: option.code, label: option.label })));
</script>

<Combobox.Root
  type="single"
  {value}
  onValueChange={(next) => {
    if (next) onchange(next);
  }}
  bind:open
  onOpenChange={(next) => {
    if (!next) query = "";
  }}
  inputValue={open ? query : label}
  {items}
  allowDeselect={false}
>
  <div class="relative">
    <Combobox.Input
      {id}
      aria-label="Language"
      placeholder="Search languages or codes"
      onfocus={(event) => event.currentTarget.select()}
      oninput={(event) => {
        open = true;
        query = event.currentTarget.value;
      }}
      class="border-input focus-visible:border-ring focus-visible:ring-ring/50 h-9 w-full min-w-0 rounded-md border bg-transparent py-1 pl-2.5 pr-9 text-base shadow-xs outline-none focus-visible:ring-3 sm:text-sm"
    >
      {#snippet child({ props })}
        <input {...props} value={open ? query : label} />
      {/snippet}
    </Combobox.Input>
    <Combobox.Trigger
      aria-label="Show languages"
      class="absolute inset-y-0 right-0 flex w-9 items-center justify-center text-muted-foreground"
    >
      <ChevronDown class="size-4" />
    </Combobox.Trigger>
  </div>
  <Combobox.Portal>
    <Combobox.Content
      sideOffset={4}
      align="start"
      class="bg-popover text-popover-foreground ring-foreground/10 z-50 max-h-60 w-(--bits-combobox-anchor-width) max-w-[calc(100vw-2rem)] overflow-y-auto rounded-md p-1 shadow-md ring-1"
    >
      <Combobox.Viewport>
        {#if filtered.length > visible.length}
          <p class="px-2 py-3 text-sm text-muted-foreground" role="status">
            Keep typing to narrow results.
          </p>
        {/if}
        {#each visible as option (option.code)}
          <Combobox.Item
            value={option.code}
            label={option.label}
            aria-label={`${option.label} ${option.code}`}
            class="data-highlighted:bg-accent data-highlighted:text-accent-foreground relative cursor-default rounded-sm py-2 pl-2 pr-8 text-sm outline-none select-none"
          >
            {option.label}{" "}<span class="ml-1 text-xs text-muted-foreground">{option.code}</span>
            {#if option.code === value}<Check class="absolute right-2 top-2.5 size-4" />{/if}
          </Combobox.Item>
        {:else}
          <p class="px-2 py-3 text-sm text-muted-foreground" role="status">
            {query.trim() ? "No languages found." : "Type a language name or code."}
          </p>
        {/each}
      </Combobox.Viewport>
    </Combobox.Content>
  </Combobox.Portal>
</Combobox.Root>
