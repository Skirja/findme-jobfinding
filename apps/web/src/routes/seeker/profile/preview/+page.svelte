<script lang="ts">
	import { resolve } from '$app/paths';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import { ErrorState, Loading } from '#lib/components/state/index.js';
	import PublicProfileView from '#lib/features/profile/PublicProfileView.svelte';
	import { createBadgesQuery } from '#lib/features/assessments/queries.js';
	import { toPublicProfile } from '#lib/features/profile/preview.js';
	import {
		createEducationsQuery,
		createExperiencesQuery,
		createPortfoliosQuery,
		createProfileQuery,
		createUserSkillsQuery
	} from '#lib/features/profile/queries.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';

	const profile = createProfileQuery();
	const skills = createUserSkillsQuery();
	const educations = createEducationsQuery();
	const experiences = createExperiencesQuery();
	const portfolios = createPortfoliosQuery();
	const badges = createBadgesQuery();
	const queries = [profile, skills, educations, experiences, portfolios, badges];
	const pending = $derived(queries.some((q) => q.isPending));
	const failed = $derived(queries.find((q) => q.isError));
</script>

<svelte:head>
	<title>{m.profile_preview_title()} | FINDME</title>
</svelte:head>

<div class="mx-auto flex w-full max-w-3xl flex-col gap-6">
	<div class="flex flex-col gap-3 rounded-lg border bg-muted/40 p-4 sm:flex-row sm:items-center">
		<p class="flex-1 text-sm text-muted-foreground">{m.profile_preview_note()}</p>
		<a
			href={resolve(localized('/seeker/profile'))}
			class={buttonVariants({ variant: 'outline', size: 'sm' })}
		>
			{m.profile_back_to_editor()}
		</a>
	</div>
	{#if pending}
		<Loading variant="detail" rows={6} />
	{:else if failed}
		<ErrorState error={failed.error} retry={() => queries.forEach((q) => q.refetch())} />
	{:else if profile.data}
		<PublicProfileView
			profile={toPublicProfile(
				profile.data,
				skills.data ?? [],
				educations.data ?? [],
				experiences.data ?? [],
				portfolios.data ?? [],
				badges.data ?? []
			)}
		/>
	{/if}
</div>
