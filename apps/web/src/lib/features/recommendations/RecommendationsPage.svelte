<script lang="ts">
	import { replaceState } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { toast } from 'svelte-sonner';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import { formatLocalDate } from '#lib/features/jobs-manage/labels.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { recommendationErrorMessage } from './errors';
	import { createDismissRecommendation, createRecommendationsQuery } from './queries';
	import RecommendationCard from './RecommendationCard.svelte';
	import { DEFAULT_LIMIT, MIN_SCORE_OPTIONS, parseMinScore } from './schemas';
	import type { Recommendation } from './types';

	/**
	 * The seeker's job recommendations (FR-601–FR-607): best match first, filtered by a minimum
	 * score kept in `?min_score=`, with "load more" over the cursor pages.
	 */
	let minScore = $state(parseMinScore(page.url.searchParams.get('min_score')));
	const list = createRecommendationsQuery(() => ({ limit: DEFAULT_LIMIT, min_score: minScore }));
	const dismiss = createDismissRecommendation();
	const locale = getLocale();

	const items = $derived(list.data?.pages.flatMap((p) => p.items) ?? []);
	const updated = $derived(items[0]?.generated_at ?? null);

	function setMinScore(score: number) {
		minScore = score;
		replaceState(resolve(localized(`/seeker/recommendations?min_score=${score}`)), {});
	}

	function onDismiss(rec: Recommendation) {
		dismiss.mutate(rec, {
			onSuccess: () => toast.success(m.rec_dismissed()),
			onError: (err) => toast.error(recommendationErrorMessage(err))
		});
	}
</script>

<svelte:head>
	<title>{m.rec_title()} | FINDME</title>
</svelte:head>

<div class="mx-auto flex w-full max-w-5xl flex-col gap-6">
	<div class="flex flex-col gap-1">
		<h1 class="text-3xl font-extrabold tracking-tight">{m.rec_title()}</h1>
		<p class="text-muted-foreground">{m.rec_subtitle()}</p>
	</div>

	<div
		class="flex flex-wrap items-center gap-2"
		role="group"
		aria-label={m.rec_min_score_label()}
		data-testid="rec-min-score"
	>
		<span class="text-sm font-medium">{m.rec_min_score_label()}</span>
		{#each MIN_SCORE_OPTIONS as option (option)}
			<Button
				variant={minScore === option ? 'default' : 'outline'}
				size="sm"
				class="min-h-11 sm:min-h-8"
				aria-pressed={minScore === option}
				onclick={() => setMinScore(option)}
			>
				{option === 0 ? m.rec_min_score_all() : m.rec_min_score_option({ score: option })}
			</Button>
		{/each}
	</div>

	{#if list.isPending}
		<Loading rows={5} />
	{:else if list.isError}
		<ErrorState title={recommendationErrorMessage(list.error)} retry={() => list.refetch()} />
	{:else if items.length === 0}
		{#if minScore > 0}
			<Empty
				title={m.rec_empty_filtered_title()}
				description={m.rec_empty_filtered({ score: minScore })}
			>
				{#snippet action()}
					<Button variant="outline" onclick={() => setMinScore(0)}>{m.rec_show_all_scores()}</Button
					>
				{/snippet}
			</Empty>
		{:else}
			<Empty title={m.rec_empty_title()} description={m.rec_empty_body()}>
				{#snippet action()}
					<a href={resolve(localized('/seeker/profile'))} class={buttonVariants()}
						>{m.rec_complete_profile()}</a
					>
				{/snippet}
			</Empty>
		{/if}
	{:else}
		{#if updated}
			<p class="text-xs text-muted-foreground" data-testid="rec-updated">
				{m.rec_updated({ date: formatLocalDate(updated, locale) })}
			</p>
		{/if}
		<ul
			class="flex flex-col divide-y rounded-xl border"
			aria-label={m.rec_title()}
			data-testid="rec-list"
		>
			{#each items as rec (rec.id)}
				<li>
					<RecommendationCard
						{rec}
						{onDismiss}
						dismissing={dismiss.isPending && dismiss.variables?.id === rec.id}
					/>
				</li>
			{/each}
		</ul>
		{#if list.hasNextPage}
			<div class="flex justify-center">
				<Button
					variant="outline"
					class="min-h-11"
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
