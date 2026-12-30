<script lang="ts">
	import type { HTMLAttributes } from "svelte/elements";
	import { cn, type WithElementRef } from "$lib/utils.js";

	let {
		ref = $bindable(null),
		class: className,
		children,
		...restProps
	}: WithElementRef<HTMLAttributes<HTMLDivElement>> = $props();
</script>

<div
	bind:this={ref}
	data-slot="sheet-header"
	class={cn("min-w-0 shrink-0 [overflow-wrap:anywhere] gap-1.5 p-4 pr-14 flex flex-col", className)}
	{...restProps}
>
	{@render children?.()}
</div>
