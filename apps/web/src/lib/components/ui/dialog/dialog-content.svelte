<script lang="ts">
	import { m } from '#lib/paraglide/messages.js';
	import { Dialog as DialogPrimitive } from 'bits-ui';
	import XIcon from '@lucide/svelte/icons/x';
	import { Button } from '#lib/components/ui/button/index.js';
	import { wrapTab } from '#lib/components/patterns/focus-wrap.js';
	import { cn } from '#lib/components/ui/merge.js';
	import type { WithoutChildrenOrChild } from '#lib/utils.js';
	import DialogOverlay from './dialog-overlay.svelte';
	import DialogPortal from './dialog-portal.svelte';
	import type { Snippet } from 'svelte';
	import type { ComponentProps } from 'svelte';

	let {
		ref = $bindable(null),
		class: className,
		portalProps,
		children,
		onkeydown,
		showCloseButton = true,
		...restProps
	}: WithoutChildrenOrChild<DialogPrimitive.ContentProps> & {
		portalProps?: WithoutChildrenOrChild<ComponentProps<typeof DialogPortal>>;
		children: Snippet;
		showCloseButton?: boolean;
	} = $props();
</script>

<DialogPortal {...portalProps}>
	<DialogOverlay />
	<DialogPrimitive.Content
		bind:ref
		data-slot="dialog-content"
		class={cn(
			'fixed top-1/2 left-1/2 z-50 grid w-full max-w-[calc(100%_-_2rem)] -translate-x-1/2 -translate-y-1/2 gap-4 rounded-shape-xl bg-surface-container-high p-6 text-body-md text-on-surface-variant shadow-e3 outline-hidden sm:max-w-sm data-open:animate-in data-open:duration-(--dur-medium2) data-open:ease-emph-decel data-open:fade-in-0 data-open:zoom-in-80 motion-reduce:data-open:zoom-in-100 data-closed:animate-out data-closed:duration-(--dur-short3) data-closed:ease-emph-accel data-closed:fade-out-0 data-closed:zoom-out-95 motion-reduce:data-closed:zoom-out-100',
			className
		)}
		{...restProps}
		onkeydown={(event) => {
			onkeydown?.(event);
			// Keeps Tab inside while an icon button's open tooltip pauses the focus trap (TC-UX-202).
			wrapTab(event);
		}}
	>
		{@render children?.()}
		{#if showCloseButton}
			<DialogPrimitive.Close data-slot="dialog-close">
				{#snippet child({ props })}
					<Button variant="ghost" class="absolute top-3 right-3" size="icon-sm" {...props}>
						<XIcon />
						<span class="sr-only">{m.common_close()}</span>
					</Button>
				{/snippet}
			</DialogPrimitive.Close>
		{/if}
	</DialogPrimitive.Content>
</DialogPortal>
