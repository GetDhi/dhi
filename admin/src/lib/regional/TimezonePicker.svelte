<script lang="ts">
  import { Combobox } from "bits-ui";
  import { Check, ChevronDown } from "@lucide/svelte";
  import { preferredTimezone, searchTimezones, timezoneOptions } from "./timezones";

  let { value = $bindable("UTC"), id }: { value?: string; id: string } = $props();
  let options = $state(timezoneOptions());
  let query = $state("");
  let open = $state(false);
  const selected = $derived(preferredTimezone(value));
  const label = $derived(options.find((option) => option.value === selected)?.label ?? value);
  const filtered = $derived(searchTimezones(options, query));
</script>

<Combobox.Root
  type="single"
  value={selected}
  onValueChange={(next) => {
    if (next) value = next;
  }}
  bind:open
  onOpenChange={(next) => {
    if (!next) query = "";
    if (next) options = timezoneOptions();
  }}
  inputValue={open && query ? query : label}
  items={options}
  allowDeselect={false}
>
  <div class="relative">
    <Combobox.Input
      {id}
      aria-label="Timezone"
      placeholder="Search country, city or UTC offset"
      onfocus={(event) => event.currentTarget.select()}
      oninput={(event) => {
        if (!open) options = timezoneOptions();
        open = true;
        query = event.currentTarget.value;
      }}
      class="border-input focus-visible:border-ring focus-visible:ring-ring/50 h-9 w-full min-w-0 rounded-md border bg-transparent py-1 pl-2.5 pr-9 text-sm shadow-xs outline-none focus-visible:ring-3"
    >
      {#snippet child({ props })}
        <input {...props} value={open ? query : label} />
      {/snippet}
    </Combobox.Input>
    <Combobox.Trigger
      aria-label="Show timezones"
      class="absolute inset-y-0 right-0 flex w-9 items-center justify-center text-muted-foreground"
    >
      <ChevronDown class="size-4" />
    </Combobox.Trigger>
  </div>
  <Combobox.Portal>
    <Combobox.Content
      sideOffset={4}
      align="start"
      class="bg-popover text-popover-foreground ring-foreground/10 z-50 max-h-80 w-(--bits-combobox-anchor-width) max-w-[calc(100vw-2rem)] overflow-y-auto rounded-md p-1 shadow-md ring-1"
    >
      <Combobox.Viewport>
        {#each filtered as option (option.value)}
          <Combobox.Item
            value={option.value}
            label={option.label}
            class="data-highlighted:bg-accent data-highlighted:text-accent-foreground relative cursor-default rounded-sm py-2 pl-2 pr-8 text-sm outline-none select-none"
          >
            {option.label}
            {#if option.value === selected}<Check class="absolute right-2 top-2.5 size-4" />{/if}
          </Combobox.Item>
        {:else}
          <p class="px-2 py-3 text-sm text-muted-foreground" role="status">No timezones found.</p>
        {/each}
      </Combobox.Viewport>
    </Combobox.Content>
  </Combobox.Portal>
</Combobox.Root>
