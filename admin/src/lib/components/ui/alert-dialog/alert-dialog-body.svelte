<script lang="ts">
	import type { HTMLAttributes } from "svelte/elements";
	import { cn, type WithElementRef } from "$lib/utils.js";

	let { ref = $bindable(null), class: className, children, ...restProps }:
		WithElementRef<HTMLAttributes<HTMLDivElement>> = $props();
</script>

<!-- Expanded control hit targets must not make the whole form pan horizontally. -->
<!-- svelte-ignore a11y_no_noninteractive_tabindex (The scroll region must support keyboard scrolling.) -->
<div
	bind:this={ref}
	data-slot="alert-dialog-body"
	tabindex="0"
	class={cn("min-h-0 min-w-0 flex-auto overflow-x-hidden overflow-y-auto overscroll-contain [scrollbar-gutter:stable] focus-visible:outline-2 focus-visible:outline-ring focus-visible:-outline-offset-2", className)}
	{...restProps}
>
	<div class="flex min-w-0 flex-col gap-4">
		{@render children?.()}
	</div>
</div>
