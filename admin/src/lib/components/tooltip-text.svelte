<script lang="ts">
	import * as Tooltip from "$lib/components/ui/tooltip/index.js";
	import { cn } from "$lib/utils.js";

	let {
		text = "",
		tag = "span",
		class: className,
		side = "top",
		align = "center",
		tooltipClass = "",
	}: {
		text?: string;
		tag?: string;
		class?: string;
		side?: "top" | "right" | "bottom" | "left";
		align?: "start" | "center" | "end";
		tooltipClass?: string;
	} = $props();

	let content = $derived(text?.trim() ?? "");
</script>

{#if content}
	<Tooltip.Root>
		<Tooltip.Trigger>
			{#snippet child({ props })}
				<svelte:element this={tag} {...props} class={cn(className)}>
					{content}
				</svelte:element>
			{/snippet}
		</Tooltip.Trigger>
		<Tooltip.Content {side} {align} class={cn("max-w-sm whitespace-normal break-words", tooltipClass)}>
			{content}
		</Tooltip.Content>
	</Tooltip.Root>
{:else}
	<svelte:element this={tag} class={cn(className)}>
		{text}
	</svelte:element>
{/if}
