<script lang="ts">
	import { RadioGroup as RadioGroupPrimitive } from 'bits-ui';
	import CircleIcon from '@lucide/svelte/icons/circle';
	import { cn } from '#lib/components/ui/merge.js';
	import type { WithoutChildrenOrChild } from '#lib/utils.js';

	let {
		ref = $bindable(null),
		class: className,
		...restProps
	}: WithoutChildrenOrChild<RadioGroupPrimitive.ItemProps> = $props();
</script>

<RadioGroupPrimitive.Item
	bind:ref
	data-slot="radio-group-item"
	class={cn(
		'group/radio-group-item peer relative flex aspect-square size-5 shrink-0 rounded-full border-2 border-on-surface-variant outline-hidden transition-colors duration-(--dur-effects-fast) ease-effects',
		/* 44px square hit area (TC-UX-104; insets count from inside the 2px border) and a 40px circular state layer around the 20px control (M3). */
		'before:pointer-events-none before:absolute before:-inset-3 before:rounded-full before:bg-on-surface before:opacity-0 before:transition-opacity before:duration-(--dur-effects-fast) before:ease-effects after:absolute after:-inset-3.5 hover:before:opacity-8 focus-visible:before:opacity-10 active:before:opacity-10 data-checked:before:bg-primary',
		'focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring focus-visible:outline-solid',
		'disabled:cursor-not-allowed disabled:border-on-surface/38 disabled:before:hidden',
		'aria-invalid:border-destructive data-checked:border-primary disabled:data-checked:border-on-surface/38',
		className
	)}
	{...restProps}
>
	{#snippet children({ checked })}
		<div data-slot="radio-group-indicator" class="flex size-full items-center justify-center">
			{#if checked}
				<CircleIcon
					class="absolute top-1/2 left-1/2 size-2.5 -translate-x-1/2 -translate-y-1/2 rounded-full fill-primary text-primary group-data-disabled/radio-group-item:fill-on-surface/38 group-data-disabled/radio-group-item:text-on-surface/38"
				/>
			{/if}
		</div>
	{/snippet}
</RadioGroupPrimitive.Item>
