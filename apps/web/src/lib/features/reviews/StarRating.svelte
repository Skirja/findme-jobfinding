<script lang="ts">
	import StarIcon from '@lucide/svelte/icons/star';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { ratingLabel, starsLabel } from './labels';

	/**
	 * A read-only 1-5 star rating. The stars fill to the nearest whole star; the accessible
	 * name says the value as shown (public-21): a whole rating as "4 of 5 stars", an average
	 * with its decimal, and no rating (null) as "not rated yet".
	 */
	let { value, size = 'sm' }: { value: number | null; size?: 'sm' | 'lg' } = $props();

	const filled = $derived(value === null ? 0 : Math.round(value));
	const label = $derived(
		value !== null && Number.isInteger(value) ? starsLabel(value) : ratingLabel(value, getLocale())
	);
</script>

<span class="inline-flex items-center gap-0.5" role="img" aria-label={label}>
	{#each [1, 2, 3, 4, 5] as n (n)}
		<StarIcon
			aria-hidden="true"
			class={[
				size === 'lg' ? 'size-5' : 'size-4',
				n <= filled ? 'fill-brand-orange text-tertiary' : 'text-muted-foreground/40'
			]}
		/>
	{/each}
</span>
