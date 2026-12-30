<script lang="ts">
	import { createModalBackdrop } from "../modal-backdrop";
	import { Dialog as DialogPrimitive } from "bits-ui";
	import DialogPortal from "./dialog-portal.svelte";
	import type { Snippet } from "svelte";
	import * as Dialog from "./index.js";
	import { cn, type WithoutChildrenOrChild } from "$lib/utils.js";
	import type { ComponentProps } from "svelte";
	import { Button } from "$lib/components/ui/button/index.js";
	import XIcon from '@lucide/svelte/icons/x';

	let {
		ref = $bindable(null),
		class: className,
		portalProps,
		onInteractOutside,
		interactOutsideBehavior = "close",
		children,
		showCloseButton = true,
		...restProps
	}: WithoutChildrenOrChild<DialogPrimitive.ContentProps> & {
		portalProps?: WithoutChildrenOrChild<ComponentProps<typeof DialogPortal>>;
		children: Snippet;
		showCloseButton?: boolean;
	} = $props();
	let backdropClose: HTMLButtonElement | null = $state(null);
	const backdrop = createModalBackdrop({
		close: () => backdropClose?.click(),
		behavior: () => interactOutsideBehavior,
		onInteractOutside: (event) => onInteractOutside?.(event),
	});
</script>

<DialogPortal {...portalProps}>
	<Dialog.Overlay onpointerdown={backdrop.onpointerdown} onclick={backdrop.onclick} />
	<DialogPrimitive.Content
		bind:ref
		data-slot="dialog-content"
		class={cn(
			"bg-popover text-popover-foreground data-open:animate-in data-closed:animate-out data-closed:fade-out-0 data-open:fade-in-0 data-closed:zoom-out-95 data-open:zoom-in-95 ring-foreground/10 fixed top-1/2 left-1/2 z-[calc(60+var(--bits-dialog-depth,0)*20)] flex min-h-0 min-w-0 flex-col max-h-[calc(100dvh-2rem)] w-full max-w-[calc(100%-2rem)] -translate-x-1/2 -translate-y-1/2 gap-4 overflow-hidden overscroll-contain rounded-xl p-6 text-sm ring-1 duration-100 outline-none sm:max-w-md",
			className
		)}
		{onInteractOutside}
		{interactOutsideBehavior}
		{...restProps}
	>
		{@render children?.()}
		<DialogPrimitive.Close bind:ref={backdropClose} class="hidden" tabindex={-1} aria-hidden="true" />
		{#if showCloseButton}
			<DialogPrimitive.Close data-slot="dialog-close">
				{#snippet child({ props })}
					<Button variant="ghost" class="absolute top-4 right-4" size="icon-sm" {...props}>
						<XIcon  />
						<span class="sr-only">Close</span>
					</Button>
				{/snippet}
			</DialogPrimitive.Close>
		{/if}
	</DialogPrimitive.Content>
</DialogPortal>

<style>
	/* A native form participates in the same header/body/footer flex layout. */
	:global([data-slot="dialog-content"] > form) {
		display: flex;
		flex: 1 1 auto;
		flex-direction: column;
		min-height: 0;
		min-width: 0;
		gap: 1rem;
	}
</style>
