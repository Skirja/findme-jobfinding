<script lang="ts">
	import { m } from '#lib/paraglide/messages.js';
	import { scoreBand, scoreBandLabel } from './labels';

	/** The ATS score as a ring gauge (FR-612). */
	let { score }: { score: number } = $props();

	const RADIUS = 52;
	const CIRCUMFERENCE = 2 * Math.PI * RADIUS;

	const value = $derived(Math.min(Math.max(score, 0), 100));
	const band = $derived(scoreBand(value));
	const offset = $derived(CIRCUMFERENCE * (1 - value / 100));
	const tone = $derived(
		band === 'good'
			? 'text-emerald-600 dark:text-emerald-400'
			: band === 'fair'
				? 'text-amber-500 dark:text-amber-400'
				: 'text-destructive'
	);
</script>

<div class="flex flex-col items-center gap-2" data-testid="ats-gauge">
	<svg
		viewBox="0 0 128 128"
		class="size-36"
		role="img"
		aria-label={`${m.ai_score_label()}: ${m.ai_score_of({ score: value })}, ${scoreBandLabel(band)}`}
	>
		<circle
			cx="64"
			cy="64"
			r={RADIUS}
			fill="none"
			stroke="currentColor"
			stroke-width="12"
			class="text-muted"
		/>
		<circle
			cx="64"
			cy="64"
			r={RADIUS}
			fill="none"
			stroke="currentColor"
			stroke-width="12"
			stroke-linecap="round"
			stroke-dasharray={CIRCUMFERENCE}
			stroke-dashoffset={offset}
			transform="rotate(-90 64 64)"
			class={tone}
		/>
		<text
			x="64"
			y="64"
			text-anchor="middle"
			dominant-baseline="central"
			class="fill-foreground text-3xl font-extrabold"
			data-testid="ats-score">{value}</text
		>
	</svg>
	<span class={['text-sm font-semibold', tone]}>{scoreBandLabel(band)}</span>
</div>
