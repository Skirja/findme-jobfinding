<script lang="ts">
	import { cn } from '#lib/components/ui/merge.js';
	import type { WithElementRef } from '#lib/utils.js';
	import type { HTMLInputAttributes, HTMLInputTypeAttribute } from 'svelte/elements';

	type InputType = Exclude<HTMLInputTypeAttribute, 'file'>;

	type Props = WithElementRef<
		Omit<HTMLInputAttributes, 'type'> &
			({ type: 'file'; files?: FileList } | { type?: InputType; files?: undefined })
	>;

	let {
		ref = $bindable(null),
		value = $bindable(),
		type,
		files = $bindable(),
		class: className,
		'data-slot': dataSlot = 'input',
		...restProps
	}: Props = $props();

	/** Text field (design §A.3, §A.5): 40px, 44px below `sm` (TC-UX-104), outline focus ring. */
	const fieldClass =
		'h-10 w-full min-w-0 rounded-shape-xs border border-outline bg-transparent px-3 py-1 text-body-lg text-on-surface transition-colors duration-(--dur-effects-fast) ease-effects outline-hidden file:inline-flex file:h-7 file:border-0 file:bg-transparent file:text-label-lg file:text-on-surface placeholder:text-on-surface-variant hover:border-on-surface focus-visible:border-primary focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring focus-visible:outline-solid disabled:pointer-events-none disabled:cursor-not-allowed disabled:border-on-surface/12 disabled:text-on-surface/38 aria-invalid:border-destructive aria-invalid:focus-visible:outline-destructive max-sm:min-h-11 md:text-body-md';
</script>

{#if type === 'file'}
	<input
		bind:this={ref}
		data-slot={dataSlot}
		class={cn(fieldClass, className)}
		type="file"
		bind:files
		bind:value
		{...restProps}
	/>
{:else}
	<input
		bind:this={ref}
		data-slot={dataSlot}
		class={cn(fieldClass, className)}
		{type}
		bind:value
		{...restProps}
	/>
{/if}
