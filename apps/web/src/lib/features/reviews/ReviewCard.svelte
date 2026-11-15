<script lang="ts">
	import BadgeCheckIcon from '@lucide/svelte/icons/badge-check';
	import ReportButton from '#lib/features/report/ReportButton.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { ratingCategoryLabel } from './labels';
	import { RATING_KEYS } from './schemas';
	import StarRating from './StarRating.svelte';
	import { formatReviewDate } from './summary';
	import type { PublicCompanyReview } from './types';

	/**
	 * An approved review (FR-1102). The author is never shown (ADR-0032 §4); the "Report"
	 * action (ADR-0030 §10) is offered to signed-in users.
	 */
	let { review }: { review: PublicCompanyReview } = $props();

	const locale = $derived(getLocale());
	const categories = RATING_KEYS.filter((k) => k !== 'rating_overall');
</script>

<article class="flex min-w-0 flex-col gap-3 rounded-xl border p-4" data-testid="review-card">
	<header class="flex flex-col gap-1">
		<div class="flex flex-wrap items-center gap-x-3 gap-y-1">
			<StarRating value={review.rating_overall} />
			{#if review.title}
				<h3 class="font-semibold break-words" data-testid="review-title">{review.title}</h3>
			{/if}
		</div>
		<p class="flex flex-wrap items-center gap-x-2 text-xs text-muted-foreground">
			<span class="inline-flex items-center gap-1">
				<BadgeCheckIcon class="size-3.5" aria-hidden="true" />
				{m.review_verified_author()}
			</span>
			<span aria-hidden="true">·</span>
			<time datetime={review.created_at}>{formatReviewDate(review.created_at, locale)}</time>
		</p>
	</header>

	<p class="text-sm break-words whitespace-pre-line" data-testid="review-body">{review.body}</p>

	<dl class="flex flex-wrap gap-x-6 gap-y-2 text-sm">
		{#each categories as key (key)}
			<div class="flex items-center gap-2">
				<dt class="text-muted-foreground">{ratingCategoryLabel(key)}</dt>
				<dd><StarRating value={review[key]} /></dd>
			</div>
		{/each}
	</dl>

	<div class="flex justify-end">
		<ReportButton target={{ type: 'company_review', id: review.id }} />
	</div>
</article>
