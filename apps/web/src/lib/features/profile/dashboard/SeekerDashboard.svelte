<script lang="ts">
	import { tick } from 'svelte';
	import { isApiError } from '#lib/api/index.js';
	import PageHeader from '#lib/components/shell/PageHeader.svelte';
	import { ErrorState, Loading } from '#lib/components/state/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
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
	 * hidden; the choice is remembered in this browser only.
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

<PageHeader
	title={m.area_seeker_title()}
	description={firstName ? m.seeker_dash_greeting({ name: firstName }) : m.seeker_dash_intro()}
/>

<div class="flex flex-col gap-4">
	{#if profile.isPending}
		<Loading variant="card" rows={2} />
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

	{#if profile.data}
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
