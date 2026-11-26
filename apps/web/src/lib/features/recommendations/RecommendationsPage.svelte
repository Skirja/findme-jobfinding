<script lang="ts">
	import { resolve } from '$app/paths';
	import { EmptyJobs, EmptySearch } from '#lib/components/illustrations/index.js';
	import PageHeader from '#lib/components/shell/PageHeader.svelte';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import { formatLocalDate } from '#lib/features/jobs-manage/labels.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { urlState } from '#lib/url-state.svelte.js';
	import { recommendationErrorMessage } from './errors';
	import { createHiddenRecommendations } from './hide.svelte';
	import { createRecommendationsQuery } from './queries';
	import RecommendationCard from './RecommendationCard.svelte';
	import { DEFAULT_LIMIT, MIN_SCORE_OPTIONS, minScoreParam } from './schemas';
	import type { Recommendation } from './types';

	/**
	 * The seeker's job recommendations (FR-601–FR-607): best match first, filtered by a minimum
	 * score kept in `?min_score=` (TDD §7.5), with "load more" over the cursor pages. Hiding one
	 * (FR-605) can be undone for 5 s (seeker-18).
	 */
	const view = urlState({ min_score: minScoreParam });
	const minScore = $derived(view.values.min_score);
	const list = createRecommendationsQuery(() => ({ limit: DEFAULT_LIMIT, min_score: minScore }));
	const hidden = createHiddenRecommendations();
	const locale = getLocale();

	const items = $derived(
		(list.data?.pages.flatMap((p) => p.items) ?? []).filter((r) => !hidden.has(r.id))
	);
	const updated = $derived(items[0]?.generated_at ?? null);

	function setMinScore(score: number) {
		void view.set({ min_score: score });
	}

	function onDismiss(rec: Recommendation) {
		void hidden.hide(rec, items, 'h1');
	}
</script>

<svelte:head>
	<title>{m.rec_title()} | FINDME</title>
</svelte:head>

<div class="mx-auto flex w-full max-w-5xl flex-col gap-4">
	<PageHeader title={m.rec_title()} description={m.rec_subtitle()} />

	<div
		class="flex flex-wrap items-center gap-2"
		role="group"
		aria-label={m.rec_min_score_label()}
		data-testid="rec-min-score"
	>
		<span class="text-label-lg text-on-surface">{m.rec_min_score_label()}</span>
		{#each MIN_SCORE_OPTIONS as option (option)}
			<Button
				variant={minScore === option ? 'default' : 'outline'}
				size="sm"
				class="max-sm:min-h-11"
				aria-pressed={minScore === option}
				onclick={() => setMinScore(option)}
			>
				{option === 0 ? m.rec_min_score_all() : m.rec_min_score_option({ score: option })}
			</Button>
		{/each}
	</div>

	{#if list.isPending}
		<Loading variant="list" rows={5} />
	{:else if list.isError}
		<ErrorState title={recommendationErrorMessage(list.error)} retry={() => list.refetch()} />
	{:else if items.length === 0}
		{#if minScore > 0}
			<Empty
				title={m.rec_empty_filtered_title()}
				description={m.rec_empty_filtered({ score: minScore })}
			>
				{#snippet illustration()}<EmptySearch />{/snippet}
				{#snippet action()}
					<Button variant="outline" onclick={() => setMinScore(0)}>{m.rec_show_all_scores()}</Button
					>
				{/snippet}
			</Empty>
		{:else}
			<Empty title={m.rec_empty_title()} description={m.rec_empty_body()}>
				{#snippet illustration()}<EmptyJobs />{/snippet}
				{#snippet action()}
					<a href={resolve(localized('/seeker/profile'))} class={buttonVariants()}
						>{m.rec_complete_profile()}</a
					>
				{/snippet}
			</Empty>
		{/if}
	{:else}
		{#if updated}
			<p class="text-body-sm text-on-surface-variant" data-testid="rec-updated">
				{m.rec_updated({ date: formatLocalDate(updated, locale) })}
			</p>
		{/if}
		<ul
			class="flex flex-col divide-y divide-outline-variant rounded-shape-lg border border-outline-variant"
			aria-label={m.rec_title()}
			data-testid="rec-list"
		>
			{#each items as rec (rec.id)}
				<li>
					<RecommendationCard {rec} {onDismiss} />
				</li>
			{/each}
		</ul>
		{#if list.hasNextPage}
			<div class="flex justify-center">
				<Button
					variant="outline"
					class="max-sm:min-h-11"
					disabled={list.isFetchingNextPage}
					onclick={() => list.fetchNextPage()}
					data-testid="rec-load-more"
				>
					{list.isFetchingNextPage ? m.rec_loading_more() : m.rec_load_more()}
				</Button>
			</div>
		{/if}
	{/if}
</div>
