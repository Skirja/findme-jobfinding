<script lang="ts">
	import { Checkbox as CheckboxPrimitive } from 'bits-ui';
	import CheckIcon from '@lucide/svelte/icons/check';
	import MinusIcon from '@lucide/svelte/icons/minus';
	import { cn } from '#lib/components/ui/merge.js';
	import type { WithoutChildrenOrChild } from '#lib/utils.js';

	let {
		ref = $bindable(null),
		checked = $bindable(false),
		indeterminate = $bindable(false),
		class: className,
		...restProps
	}: WithoutChildrenOrChild<CheckboxPrimitive.RootProps> = $props();
</script>

<CheckboxPrimitive.Root
	bind:ref
	data-slot="checkbox"
	class={cn(
		'peer relative flex size-[18px] shrink-0 items-center justify-center rounded-[2px] border-2 border-on-surface-variant text-primary-foreground outline-hidden transition-colors duration-(--dur-effects-fast) ease-effects',
		/* 44px square hit area (TC-UX-104; insets count from inside the 2px border) and a 40px circular state layer around the 18px box (M3). */
		'before:pointer-events-none before:absolute before:-inset-[13px] before:rounded-full before:bg-on-surface before:opacity-0 before:transition-opacity before:duration-(--dur-effects-fast) before:ease-effects after:absolute after:-inset-[15px] hover:before:opacity-8 focus-visible:before:opacity-10 active:before:opacity-10 data-checked:before:bg-primary',
		'focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring focus-visible:outline-solid',
		'group-has-disabled/field:opacity-38 disabled:cursor-not-allowed disabled:border-on-surface/38 disabled:before:hidden',
		'aria-invalid:border-destructive aria-invalid:data-checked:border-destructive aria-invalid:data-checked:bg-destructive',
		'data-[state=indeterminate]:border-primary data-[state=indeterminate]:bg-primary data-checked:border-primary data-checked:bg-primary disabled:data-checked:border-transparent disabled:data-checked:bg-on-surface/38',
		className
	)}
	bind:checked
	bind:indeterminate
	{...restProps}
>
	{#snippet children({ checked, indeterminate })}
		<div
			data-slot="checkbox-indicator"
			class="grid place-content-center text-current transition-none [&>svg]:size-3.5"
		>
			{#if checked}
				<CheckIcon />
			{:else if indeterminate}
				<MinusIcon />
			{/if}
		</div>
	{/snippet}
</CheckboxPrimitive.Root>
