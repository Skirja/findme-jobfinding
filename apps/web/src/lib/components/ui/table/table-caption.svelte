<script lang="ts">
	import { cn } from '#lib/components/ui/merge.js';
	import type { WithElementRef } from '#lib/utils.js';
	import type { HTMLAttributes } from 'svelte/elements';

	let {
		ref = $bindable(null),
		class: className,
		children,
		...restProps
	}: WithElementRef<HTMLAttributes<HTMLElement>> = $props();
</script>

<caption
	bind:this={ref}
	data-slot="table-caption"
	class={cn('mt-4 text-body-sm text-on-surface-variant', className)}
	{...restProps}
>
	{@render children?.()}
</caption>
