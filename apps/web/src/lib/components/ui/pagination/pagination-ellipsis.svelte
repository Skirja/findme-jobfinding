<script lang="ts">
	import MoreHorizontalIcon from '@lucide/svelte/icons/more-horizontal';
	import { cn } from '#lib/components/ui/merge.js';
	import type { WithElementRef, WithoutChildren } from '#lib/utils.js';
	import type { HTMLAttributes } from 'svelte/elements';

	let {
		ref = $bindable(null),
		class: className,
		...restProps
	}: WithoutChildren<WithElementRef<HTMLAttributes<HTMLSpanElement>>> = $props();
</script>

<span
	bind:this={ref}
	aria-hidden="true"
	data-slot="pagination-ellipsis"
	class={cn(
		"flex size-10 items-center justify-center text-on-surface-variant [&_svg:not([class*='size-'])]:size-4",
		className
	)}
	{...restProps}
>
	<MoreHorizontalIcon />
</span>
