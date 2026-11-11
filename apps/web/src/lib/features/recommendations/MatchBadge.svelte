<script lang="ts">
	import { m } from '#lib/paraglide/messages.js';
	import { scoreBand, scoreText } from './labels';

	/** The match score (FR-602) as a coloured pill. */
	let { score }: { score: number } = $props();
	const band = $derived(scoreBand(score));
	const text = $derived(scoreText(score));
</script>

<span
	class={[
		'inline-flex shrink-0 items-center rounded-full px-2.5 py-1 text-xs font-semibold whitespace-nowrap',
		band === 'high' && 'bg-primary text-primary-foreground',
		band === 'medium' && 'bg-secondary text-secondary-foreground',
		band === 'low' && 'border text-muted-foreground'
	]}
>
	<span aria-hidden="true" data-testid="rec-score">{m.rec_match({ score: text })}</span>
	<span class="sr-only">{m.rec_match_aria({ score: text })}</span>
</span>
