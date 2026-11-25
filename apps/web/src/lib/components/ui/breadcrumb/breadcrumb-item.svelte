<script lang="ts">
	import { cn } from '#lib/components/ui/merge.js';
	import type { WithElementRef } from '#lib/utils.js';
	import type { HTMLLiAttributes } from 'svelte/elements';

	let {
		ref = $bindable(null),
		class: className,
		children,
		...restProps
	}: WithElementRef<HTMLLiAttributes> = $props();
</script>

<li
	bind:this={ref}
	data-slot="breadcrumb-item"
	class={cn('inline-flex items-center gap-1', className)}
	{...restProps}
>
	{@render children?.()}
</li>
