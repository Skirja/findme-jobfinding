<script lang="ts">
	import ArrowLeftIcon from '@lucide/svelte/icons/arrow-left';
	import { resolve } from '$app/paths';
	import { isApiError } from '#lib/api/errors.js';
	import { Empty, ErrorState, Forbidden, Loading } from '#lib/components/state/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import type { JobArea } from '#lib/features/jobs-manage/types.js';
	import PublicProfileView from '#lib/features/profile/PublicProfileView.svelte';
	import { createSeekerProfileQuery } from '#lib/features/profile/queries.js';
	import { m } from '#lib/paraglide/messages.js';
	import { backHref } from '#lib/url-state.svelte.js';

	/**
	 * An applicant's public profile as the job's organization sees it (FR-212, FR-638): the
	 * authorized read `GET /users/{user_id}` with skills, experience and the skill badges earned
	 * in AI assessments. Opened from the applicant list of one job; the back link returns to that
	 * list with the filters, page and view it was left on (`backHref`, H-02, TC-UX-503).
	 */
	let {
		jobId,
		userId,
		area = 'employer'
	}: { jobId: string; userId: string; area?: JobArea } = $props();

	const profile = createSeekerProfileQuery(() => userId);
	const back = $derived(resolve(backHref(`/${area}/applicants/${jobId}`)));
	const notFound = $derived(isApiError(profile.error) && profile.error.status === 404);
	const forbidden = $derived(isApiError(profile.error) && profile.error.status === 403);
</script>

<svelte:head>
	<title>{profile.data?.full_name ?? m.apps_profile_title()} | FINDME</title>
</svelte:head>

<div class="mx-auto flex w-full max-w-3xl flex-col gap-6">
	<a
		href={back}
		class="state-layer -ml-3 inline-flex min-h-10 w-fit items-center gap-2 rounded-shape-full px-3 text-label-lg text-primary max-sm:min-h-11"
		data-testid="applicant-profile-back"
	>
		<ArrowLeftIcon class="size-[18px]" aria-hidden="true" />
		{m.apps_back_to_applicants()}
	</a>

	{#if profile.isPending}
		<Loading variant="detail" rows={6} />
	{:else if forbidden}
		<Forbidden asPageHeading />
	{:else if notFound}
		<Empty
			title={m.apps_profile_not_found()}
			description={m.apps_profile_not_found_body()}
			headingLevel={1}
		>
			{#snippet action()}
				<a href={back} class={buttonVariants({ variant: 'outline' })}
					>{m.apps_back_to_applicants()}</a
				>
			{/snippet}
		</Empty>
	{:else if profile.isError}
		<ErrorState error={profile.error} retry={() => profile.refetch()} />
	{:else if profile.data}
		<PublicProfileView profile={profile.data} />
	{/if}
</div>
