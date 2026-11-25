<script lang="ts">
	import StarIcon from '@lucide/svelte/icons/star';
	import { starsLabel } from './labels';

	/**
	 * A 1-5 star choice built on native radio buttons, so it works with the keyboard as any
	 * radio group does (Tab into it, arrow keys to change) and is announced as "n of 5 stars".
	 * 0 means nothing chosen yet. The surrounding fieldset gives the group its name, and
	 * `describedby` points the radios at its error.
	 */
	let {
		name,
		value = $bindable(0),
		describedby
	}: { name: string; value?: number; describedby?: string } = $props();

	let hover = $state(0);
	const shown = $derived(hover || value);
</script>

<div class="flex items-center gap-1" role="presentation" onmouseleave={() => (hover = 0)}>
	{#each [1, 2, 3, 4, 5] as n (n)}
		<label
			class="cursor-pointer rounded-md p-1 has-[:focus-visible]:ring-2 has-[:focus-visible]:ring-ring max-sm:p-2"
			onmouseenter={() => (hover = n)}
			data-testid="review-star-{name}-{n}"
		>
			<input
				type="radio"
				class="sr-only"
				{name}
				value={n}
				checked={value === n}
				onchange={() => {
					value = n;
					hover = 0;
				}}
				onkeydown={() => (hover = 0)}
				aria-label={starsLabel(n)}
				aria-describedby={describedby}
			/>
			<StarIcon
				aria-hidden="true"
				class={[
					'size-7 transition-colors',
					n <= shown ? 'fill-brand-orange text-tertiary' : 'text-on-surface-variant'
				]}
			/>
		</label>
	{/each}
</div>
