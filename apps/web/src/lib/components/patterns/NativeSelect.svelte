<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { HTMLSelectAttributes } from 'svelte/elements';
	import ChevronDownIcon from '@lucide/svelte/icons/chevron-down';
	import { cn } from '#lib/utils.js';
	import { selectClass } from './field';

	type Option = { value: string; label: string; disabled?: boolean };

	let {
		value = $bindable(),
		ref = $bindable(null),
		options = [],
		placeholder,
		class: className,
		children,
		...restProps
	}: Omit<HTMLSelectAttributes, 'value' | 'children'> & {
		value?: string;
		ref?: HTMLSelectElement | null;
		/** The choices; use `children` instead for option groups. */
		options?: Option[];
		/** A first, empty option ("Pilih…") for a value that is not chosen yet. */
		placeholder?: string;
		/** Classes for the wrapper, which carries the width. */
		class?: string;
		children?: Snippet;
	} = $props();

	function exposeRef(node: HTMLSelectElement) {
		ref = node;
		return () => (ref = null);
	}
</script>

<div class={cn('relative w-full', className)}>
	<select
		{@attach exposeRef}
		bind:value
		class={selectClass}
		data-slot="native-select"
		{...restProps}
	>
		{#if placeholder !== undefined}
			<option value="">{placeholder}</option>
		{/if}
		{#each options as option (option.value)}
			<option value={option.value} disabled={option.disabled}>{option.label}</option>
		{/each}
		{@render children?.()}
	</select>
	<ChevronDownIcon
		class="pointer-events-none absolute top-1/2 right-3 size-4 -translate-y-1/2 text-on-surface-variant"
		aria-hidden="true"
	/>
</div>
