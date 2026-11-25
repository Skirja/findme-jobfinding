<script lang="ts">
	import StarIcon from '@lucide/svelte/icons/star';
	import { starsLabel } from './labels';

	/** A read-only 1-5 star rating; a fractional value fills to the nearest whole star. */
	let { value, size = 'sm' }: { value: number; size?: 'sm' | 'lg' } = $props();

	const filled = $derived(Math.round(value));
</script>

<span class="inline-flex items-center gap-0.5" role="img" aria-label={starsLabel(filled)}>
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
