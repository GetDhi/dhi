<script lang="ts">
  import { CalendarDays } from "@lucide/svelte";
  import { Input } from "$lib/components/ui/input";
  import { Button } from "$lib/components/ui/button";
  import { displayInput, parseInput, pickerDateTimeValue, settings } from "./index.svelte";
  let {
    value = $bindable(""),
    type = "date",
    onValueChange,
    disabled = false,
    id,
    required = false,
    class: className = "",
    "aria-label": ariaLabel,
  }: {
    value?: string;
    type?: "date" | "datetime-local";
    onValueChange?: (value: string) => void;
    disabled?: boolean;
    id?: string;
    required?: boolean;
    class?: string;
    "aria-label"?: string;
  } = $props();
  let picker: HTMLInputElement;
  let error = $state("");
  function openPicker() {
    // A blank datetime-local input can remain incomplete after choosing a date.
    // Seed its time in the site's timezone without changing the field on cancel.
    if (type === "datetime-local" && !nativeValue) {
      picker.value = pickerDateTimeValue(new Date().toISOString()).slice(0, 16);
    }
    picker.showPicker();
  }
  function change(next: string) {
    try {
      value = parseInput(next, type);
      error = "";
    } catch (err) {
      value = next;
      error = err instanceof Error ? err.message : "Enter a valid date.";
    }
    onValueChange?.(value);
  }
  const nativeValue = $derived(
    type === "date" ? (/^\d{4}-\d\d-\d\d$/.test(value) ? value : "") : pickerDateTimeValue(value),
  );
</script>

<div class={`min-w-0 ${className}`}>
  <div class="relative">
    <Input
      {id}
      {required}
      {disabled}
      aria-label={ariaLabel}
      aria-invalid={!!error}
      aria-describedby={error && id ? `${id}-error` : undefined}
      class="pr-10"
      value={displayInput(value, type)}
      placeholder={`${settings().date_format}${type === "datetime-local" ? (settings().time_format === "12h" ? " hh:mm AM/PM" : " HH:mm") : ""}`}
      title={type === "datetime-local" ? settings().timezone : undefined}
      oninput={(event) => change(event.currentTarget.value)}
    />
    <input
      bind:this={picker}
      {type}
      value={nativeValue}
      tabindex="-1"
      aria-hidden="true"
      {disabled}
      class="pointer-events-none absolute right-0 top-0 size-9 opacity-0"
      oninput={(event) => {
        change(event.currentTarget.value);
      }}
    />
    <Button
      variant="ghost"
      size="icon-sm"
      class="absolute right-0.5 top-0.5"
      aria-label={type === "date" ? "Choose date" : "Choose date and time"}
      {disabled}
      onclick={openPicker}
    >
      <CalendarDays />
    </Button>
  </div>
  {#if error}<p
      id={id ? `${id}-error` : undefined}
      class="mt-1 text-xs text-destructive"
      role="alert"
    >
      {error}
    </p>{/if}
</div>
