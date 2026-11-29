<script lang="ts">
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { ratingCategoryLabel } from './labels';
	import StarRating from './StarRating.svelte';
	import { distributionRows, formatAverage } from './summary';
	import type { CompanyReviewSummary, RatingKey } from './types';

	/**
	 * The rating summary over every approved review (FR-1103, ADR-0032 §4): the overall
	 * average, the 1-5 distribution of the overall rating and the three category averages.
	 */
	let { summary }: { summary: CompanyReviewSummary } = $props();

	const locale = $derived(getLocale());
	const rows = $derived(distributionRows(summary));
	const categories: { key: RatingKey; avg: (s: CompanyReviewSummary) => number | null }[] = [
		{ key: 'rating_culture', avg: (s) => s.average_culture },
		{ key: 'rating_compensation', avg: (s) => s.average_compensation },
		{ key: 'rating_work_life_balance', avg: (s) => s.average_work_life_balance }
	];
</script>

<section
	class="grid gap-6 rounded-xl border p-4 sm:grid-cols-[auto_1fr] sm:p-6"
	aria-labelledby="review-summary-title"
	data-testid="review-summary"
>
	<h2 id="review-summary-title" class="sr-only">{m.review_summary_title()}</h2>
	<div class="flex flex-col items-center justify-center gap-1 sm:px-4">
		<p class="text-5xl font-extrabold tracking-tight" data-testid="review-average-overall">
			{formatAverage(summary.average_overall, locale)}
		</p>
		<StarRating value={summary.average_overall} size="lg" />
		<p class="text-sm text-muted-foreground" data-testid="review-count">
			{m.review_count({ count: summary.count })}
		</p>
	</div>

	<div class="flex min-w-0 flex-col gap-6 sm:flex-row">
		<dl class="flex min-w-0 flex-1 flex-col gap-1.5" aria-label={m.review_distribution()}>
			{#each rows as r (r.stars)}
				<div class="flex items-center gap-2 text-sm" data-testid="review-distribution-{r.stars}">
					<dt class="w-20 shrink-0 whitespace-nowrap text-muted-foreground">
						{m.review_stars_short({ count: r.stars })}
					</dt>
					<dd class="flex min-w-0 flex-1 items-center gap-2">
						<span
							class="h-2 min-w-0 flex-1 overflow-hidden rounded-full bg-muted"
							aria-hidden="true"
						>
							<span class="block h-full rounded-full bg-brand-orange" style:width="{r.percent}%"
							></span>
						</span>
						<span
							class="w-8 shrink-0 text-right tabular-nums"
							data-testid="review-distribution-count">{r.count}</span
						>
					</dd>
				</div>
			{/each}
		</dl>

		<dl class="flex flex-col gap-3 sm:w-56">
			{#each categories as c (c.key)}
				{@const avg = c.avg(summary)}
				<div class="flex flex-col gap-0.5" data-testid="review-category-{c.key}">
					<dt class="text-sm font-medium">{ratingCategoryLabel(c.key)}</dt>
					<dd class="flex items-center gap-2">
						<StarRating value={avg} />
						<span class="text-sm tabular-nums" data-testid="review-category-average"
							>{formatAverage(avg, locale)}</span
						>
					</dd>
				</div>
			{/each}
		</dl>
	</div>
</section>
