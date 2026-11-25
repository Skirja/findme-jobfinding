<script lang="ts">
	import { Dialog as SheetPrimitive } from 'bits-ui';
	import { cn } from '#lib/components/ui/merge.js';

	let {
		ref = $bindable(null),
		class: className,
		...restProps
	}: SheetPrimitive.OverlayProps = $props();
</script>

<SheetPrimitive.Overlay
	bind:ref
	data-slot="sheet-overlay"
	class={cn(
		'fixed inset-0 z-50 bg-black/32 data-open:animate-in data-open:duration-(--dur-medium2) data-open:fade-in-0 data-closed:animate-out data-closed:duration-(--dur-short4) data-closed:fade-out-0',
		className
	)}
	{...restProps}
/>
