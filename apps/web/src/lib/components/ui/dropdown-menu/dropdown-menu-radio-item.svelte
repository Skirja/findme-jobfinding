<script lang="ts">
	import { DropdownMenu as DropdownMenuPrimitive } from 'bits-ui';
	import CheckIcon from '@lucide/svelte/icons/check';
	import { cn } from '#lib/components/ui/merge.js';
	import type { WithoutChild } from '#lib/utils.js';

	let {
		ref = $bindable(null),
		class: className,
		children: childrenProp,
		closeOnSelect = false,
		...restProps
	}: WithoutChild<DropdownMenuPrimitive.RadioItemProps> = $props();
</script>

<DropdownMenuPrimitive.RadioItem
	bind:ref
	{closeOnSelect}
	data-slot="dropdown-menu-radio-item"
	class={cn(
		"relative flex min-h-10 cursor-default items-center gap-2 rounded-shape-xs py-2 pr-8 pl-3 text-label-lg outline-hidden select-none focus:bg-on-surface/10 data-highlighted:bg-on-surface/10 data-inset:pl-9 max-sm:min-h-11 data-disabled:pointer-events-none data-disabled:opacity-38 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4",
		/* Selected item: 12px corner on secondary-container (§A.3 menu). */
		'data-[state=checked]:rounded-shape-md data-[state=checked]:bg-secondary-container data-[state=checked]:text-on-secondary-container',
		className
	)}
	{...restProps}
>
	{#snippet children({ checked })}
		<span
			class="pointer-events-none absolute right-2 flex items-center justify-center"
			data-slot="dropdown-menu-radio-item-indicator"
		>
			{#if checked}
				<CheckIcon />
			{/if}
		</span>
		{@render childrenProp?.({ checked })}
	{/snippet}
</DropdownMenuPrimitive.RadioItem>
