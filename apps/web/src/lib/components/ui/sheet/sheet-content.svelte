<script lang="ts" module>
	export type Side = 'top' | 'right' | 'bottom' | 'left';
</script>

<script lang="ts">
	import { m } from '#lib/paraglide/messages.js';
	import { Dialog as SheetPrimitive } from 'bits-ui';
	import XIcon from '@lucide/svelte/icons/x';
	import { Button } from '#lib/components/ui/button/index.js';
	import { wrapTab } from '#lib/components/patterns/focus-wrap.js';
	import { cn } from '#lib/components/ui/merge.js';
	import type { WithoutChildrenOrChild } from '#lib/utils.js';
	import SheetOverlay from './sheet-overlay.svelte';
	import SheetPortal from './sheet-portal.svelte';
	import type { Snippet } from 'svelte';
	import type { ComponentProps } from 'svelte';

	let {
		ref = $bindable(null),
		class: className,
		side = 'right',
		showCloseButton = true,
		portalProps,
		children,
		onkeydown,
		...restProps
	}: WithoutChildrenOrChild<SheetPrimitive.ContentProps> & {
		portalProps?: WithoutChildrenOrChild<ComponentProps<typeof SheetPortal>>;
		side?: Side;
		showCloseButton?: boolean;
		children: Snippet;
	} = $props();
</script>

<SheetPortal {...portalProps}>
	<SheetOverlay />
	<SheetPrimitive.Content
		bind:ref
		data-slot="sheet-content"
		data-side={side}
		class={cn(
			'fixed z-50 flex flex-col gap-4 bg-surface-container-low bg-clip-padding text-body-md text-on-surface shadow-e1 outline-hidden data-[side=bottom]:inset-x-0 data-[side=bottom]:bottom-0 data-[side=bottom]:h-auto data-[side=bottom]:max-h-[90dvh] data-[side=bottom]:rounded-t-shape-xl data-[side=bottom]:pb-[env(safe-area-inset-bottom)] data-[side=left]:inset-y-4 data-[side=left]:left-4 data-[side=left]:w-3/4 data-[side=left]:rounded-shape-lg data-[side=right]:inset-y-4 data-[side=right]:right-4 data-[side=right]:w-3/4 data-[side=right]:rounded-shape-lg data-[side=top]:inset-x-0 data-[side=top]:top-0 data-[side=top]:h-auto data-[side=top]:rounded-b-shape-xl data-[side=left]:sm:max-w-sm data-[side=right]:sm:max-w-sm data-open:animate-in data-open:duration-(--dur-medium4) data-open:ease-emph-decel data-open:fade-in-0 motion-safe:data-[side=bottom]:data-open:slide-in-from-bottom-10 motion-safe:data-[side=left]:data-open:slide-in-from-left-10 motion-safe:data-[side=right]:data-open:slide-in-from-right-10 motion-safe:data-[side=top]:data-open:slide-in-from-top-10 data-closed:animate-out data-closed:duration-(--dur-short4) data-closed:ease-emph-accel data-closed:fade-out-0 motion-safe:data-[side=bottom]:data-closed:slide-out-to-bottom-10 motion-safe:data-[side=left]:data-closed:slide-out-to-left-10 motion-safe:data-[side=right]:data-closed:slide-out-to-right-10 motion-safe:data-[side=top]:data-closed:slide-out-to-top-10',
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
			<SheetPrimitive.Close data-slot="sheet-close">
				{#snippet child({ props })}
					<Button variant="ghost" class="absolute top-3 right-3" size="icon" {...props}>
						<XIcon />
						<span class="sr-only">{m.common_close()}</span>
					</Button>
				{/snippet}
			</SheetPrimitive.Close>
		{/if}
	</SheetPrimitive.Content>
</SheetPortal>
