<script lang="ts">
	import { cn } from '#lib/components/ui/merge.js';
	import type { WithElementRef, WithoutChildren } from '#lib/utils.js';
	import type { HTMLTextareaAttributes } from 'svelte/elements';

	let {
		ref = $bindable(null),
		value = $bindable(),
		class: className,
		'data-slot': dataSlot = 'textarea',
		...restProps
	}: WithoutChildren<WithElementRef<HTMLTextareaAttributes>> = $props();
</script>

<textarea
	bind:this={ref}
	data-slot={dataSlot}
	class={cn(
		'flex field-sizing-content min-h-16 w-full rounded-shape-xs border border-outline bg-transparent px-3 py-2 text-body-lg text-on-surface outline-hidden transition-colors duration-(--dur-effects-fast) ease-effects placeholder:text-on-surface-variant hover:border-on-surface focus-visible:border-primary focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring focus-visible:outline-solid disabled:cursor-not-allowed disabled:border-on-surface/12 disabled:text-on-surface/38 aria-invalid:border-destructive aria-invalid:focus-visible:outline-destructive md:text-body-md',
		className
	)}
	bind:value
	{...restProps}></textarea>
