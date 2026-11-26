<script lang="ts">
	import { tick, type Snippet } from 'svelte';
	import { isApiError } from '#lib/api/index.js';
	import PageHeader from '#lib/components/shell/PageHeader.svelte';
	import { ErrorState } from '#lib/components/state/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Skeleton } from '#lib/components/ui/skeleton/index.js';
	import { createProfileQuery } from '#lib/features/profile/queries.js';
	import { m } from '#lib/paraglide/messages.js';
	import ActivitySummary from './ActivitySummary.svelte';
	import EarnedBadges from './EarnedBadges.svelte';
	import { browserStorage, createHiddenCards } from './hidden.svelte';
	import ProfileProgress from './ProfileProgress.svelte';

	/**
	 * The seeker dashboard's own content (UI-04, UI-27, design doc §B.6, audit T5, seeker-05,
	 * seeker-06, design-system-18): the page heading, profile progress with tier and missions,
	 * the application status and momentum, and the earned badges. Every gamification card can be
	 * hidden; the choice is remembered in this browser only. While the profile loads, skeletons
	 * shaped like the progress, missions and badges cards hold their place, so nothing below them
	 * moves when they arrive (NFR-107, TC-UX-203).
	 */
	const profile = createProfileQuery();
	const hidden = createHiddenCards(browserStorage);
	const restoreId = 'seeker-dashboard-restore';

	const firstName = $derived(profile.data?.full_name.trim().split(/\s+/)[0] ?? '');

	async function showAll() {
		hidden.showAll();
		await tick();
		document.querySelector<HTMLElement>('[data-dashboard-card] button')?.focus();
	}
</script>

{#snippet cardSkeleton(body: Snippet)}
	<div class="flex flex-col gap-4 rounded-shape-xl bg-surface-container-low p-5" aria-hidden="true">
		<div class="flex items-start justify-between gap-2">
			<Skeleton class="h-7 w-40" />
			<Skeleton class="h-8 w-20" />
		</div>
		{@render body()}
	</div>
{/snippet}

<PageHeader
	title={m.area_seeker_title()}
	description={firstName ? m.seeker_dash_greeting({ name: firstName }) : m.seeker_dash_intro()}
/>

<div class="flex flex-col gap-4">
	{#if profile.isPending}
		<div aria-busy="true" class="grid gap-4 lg:grid-cols-2" data-testid="dashboard-loading">
			<div role="status" aria-live="polite" class="sr-only">{m.state_loading()}</div>
			{#if !hidden.isHidden('progress')}
				{#snippet progressBody()}
					<div class="flex flex-wrap items-center gap-5">
						<Skeleton class="size-24 shrink-0 rounded-shape-full" />
						<div class="flex min-w-0 flex-1 flex-col gap-2">
							<Skeleton class="h-11 w-24" />
							<Skeleton class="h-6 w-1/2" />
							<Skeleton class="h-5 w-3/4" />
						</div>
					</div>
					<Skeleton class="h-10 w-44" />
				{/snippet}
				{@render cardSkeleton(progressBody)}
			{/if}
			{#if !hidden.isHidden('missions')}
				{#snippet missionsBody()}
					<Skeleton class="h-5 w-2/3" />
					<div class="flex flex-col gap-1">
						<Skeleton class="h-12 w-full rounded-shape-md" />
						<Skeleton class="h-12 w-full rounded-shape-md" />
						<Skeleton class="h-12 w-full rounded-shape-md" />
					</div>
				{/snippet}
				{@render cardSkeleton(missionsBody)}
			{/if}
		</div>
	{:else if profile.isError}
		<ErrorState
			error={profile.error}
			title={isApiError(profile.error) && profile.error.code === 'PROFILE_NOT_FOUND'
				? m.profile_not_ready()
				: undefined}
			retry={() => profile.refetch()}
		/>
	{:else}
		<ProfileProgress
			owner={profile.data.user_id}
			completeness={profile.data.profile_completeness}
			items={profile.data.profile_completeness_items}
			{hidden}
			{restoreId}
		/>
	{/if}

	<ActivitySummary {hidden} {restoreId} />

	{#if profile.isPending && !hidden.isHidden('badges')}
		{#snippet badgesBody()}
			<div class="flex flex-wrap gap-2">
				<Skeleton class="h-9 w-32 rounded-shape-full" />
				<Skeleton class="h-9 w-40 rounded-shape-full" />
			</div>
			<Skeleton class="h-5 w-28" />
		{/snippet}
		{@render cardSkeleton(badgesBody)}
	{:else if profile.data}
		<EarnedBadges
			completeness={profile.data.profile_completeness}
			campuses={profile.data.verified_campuses}
			{hidden}
			{restoreId}
		/>
	{/if}

	{#if hidden.hidden.length > 0}
		<Button id={restoreId} variant="ghost" class="w-fit" onclick={showAll}>
			{m.seeker_dash_show_hidden()}
		</Button>
	{/if}
</div>
