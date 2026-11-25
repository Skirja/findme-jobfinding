<script lang="ts">
	// The shimmer (::after) is in routes/layout.css, so the skeleton adds no stylesheet of its own.
	import { cn } from '#lib/components/ui/merge.js';
	import type { WithElementRef, WithoutChildren } from '#lib/utils.js';
	import type { HTMLAttributes } from 'svelte/elements';

	let {
		ref = $bindable(null),
		class: className,
		...restProps
	}: WithoutChildren<WithElementRef<HTMLAttributes<HTMLDivElement>>> = $props();
</script>

<div
	bind:this={ref}
	data-slot="skeleton"
	class={cn('relative overflow-hidden rounded-shape-sm bg-surface-container-highest', className)}
	{...restProps}
></div>

