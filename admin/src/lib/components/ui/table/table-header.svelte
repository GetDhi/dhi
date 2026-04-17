<script lang="ts">
	import { cn, type WithElementRef } from "$lib/utils.js";
	import type { HTMLAttributes } from "svelte/elements";

	let {
		ref = $bindable(null),
		class: className,
		children,
		...restProps
	}: WithElementRef<HTMLAttributes<HTMLTableSectionElement>> = $props();
</script>

<thead
	bind:this={ref}
	data-slot="table-header"
	class={cn("relative z-20 [&_tr]:border-b [&_tr]:bg-card/95 [&_tr]:backdrop-blur", className)}
	{...restProps}
>
	{@render children?.()}
</thead>
