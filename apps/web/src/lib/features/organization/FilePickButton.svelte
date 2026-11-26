<script lang="ts">
	import type { Snippet } from 'svelte';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import { cn } from '#lib/utils.js';

	/**
	 * A file picker that looks like an outline button and is one tab stop (employer-14): the
	 * visually hidden file input sits inside its label, so the label's text names the input and
	 * Enter or Space on it opens the picker. The focus ring is drawn on the label.
	 */
	let {
		label,
		accept,
		disabled = false,
		onchange,
		children
	}: {
		label: string;
		accept: string;
		disabled?: boolean;
		onchange: (event: Event & { currentTarget: HTMLInputElement }) => unknown;
		/** An optional leading icon. */
		children?: Snippet;
	} = $props();
</script>

<label
	class={cn(
		buttonVariants({ variant: 'outline', size: 'sm' }),
		'w-fit cursor-pointer has-[:focus-visible]:outline-2 has-[:focus-visible]:outline-offset-2 has-[:focus-visible]:outline-ring has-[:focus-visible]:outline-solid',
		'has-[:disabled]:pointer-events-none has-[:disabled]:cursor-default has-[:disabled]:border-on-surface/12 has-[:disabled]:text-on-surface/38'
	)}
>
	<input type="file" class="sr-only" {accept} {disabled} {onchange} />
	{@render children?.()}
	{label}
</label>
