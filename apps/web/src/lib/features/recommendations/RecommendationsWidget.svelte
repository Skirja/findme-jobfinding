<script lang="ts">
	import { resolve } from '$app/paths';
	import SparklesIcon from '@lucide/svelte/icons/sparkles';
	import { toast } from 'svelte-sonner';
	import { ErrorState, Loading } from '#lib/components/state/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { recommendationErrorMessage } from './errors';
	import { createDismissRecommendation, createRecommendationsQuery } from './queries';
	import RecommendationCard from './RecommendationCard.svelte';
	import { DEFAULT_MIN_SCORE } from './schemas';
	import type { Recommendation } from './types';

	/** The seeker dashboard widget: the three best recommendations (FR-601). */
	const WIDGET_LIMIT = 3;
	const list = createRecommendationsQuery(() => ({
		limit: WIDGET_LIMIT,
		min_score: DEFAULT_MIN_SCORE
	}));
	const dismiss = createDismissRecommendation();
	const items = $derived(list.data?.pages[0]?.items ?? []);

	function onDismiss(rec: Recommendation) {
		dismiss.mutate(rec, {
			onSuccess: () => toast.success(m.rec_dismissed()),
			onError: (err) => toast.error(recommendationErrorMessage(err))
		});
	}
</script>

<section
	class="flex flex-col gap-3 rounded-xl border p-4"
	aria-labelledby="rec-widget-title"
	data-testid="rec-widget"
>
	<div class="flex flex-wrap items-center justify-between gap-2">
		<h2 id="rec-widget-title" class="flex items-center gap-2 text-lg font-semibold">
			<SparklesIcon class="size-5 text-primary" aria-hidden="true" />
			{m.rec_nav()}
		</h2>
		<a
			href={resolve(localized('/seeker/recommendations'))}
			class={buttonVariants({ variant: 'link', class: 'min-h-11 px-0 sm:min-h-8' })}
			>{m.rec_view_all()}</a
		>
	</div>
	{#if list.isPending}
		<Loading rows={3} />
	{:else if list.isError}
		<ErrorState title={recommendationErrorMessage(list.error)} retry={() => list.refetch()} />
	{:else if items.length === 0}
		<p class="text-sm text-muted-foreground" data-testid="rec-widget-empty">
			{m.rec_widget_empty()}
		</p>
	{:else}
		<ul class="-mx-4 flex flex-col divide-y border-t">
			{#each items as rec (rec.id)}
				<li>
					<RecommendationCard
						{rec}
						{onDismiss}
						compact
						dismissing={dismiss.isPending && dismiss.variables?.id === rec.id}
					/>
				</li>
			{/each}
		</ul>
	{/if}
</section>
