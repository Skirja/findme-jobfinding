<script lang="ts">
	import VerifiedStudentBadge from '#lib/features/campus/VerifiedStudentBadge.svelte';
	import { resolve } from '$app/paths';
	import { isApiError } from '#lib/api/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import { ErrorState, Loading } from '#lib/components/state/index.js';
	import AvatarUpload from '#lib/features/profile/AvatarUpload.svelte';
	import BasicsForm from '#lib/features/profile/BasicsForm.svelte';
	import CompletenessMeter from '#lib/features/profile/CompletenessMeter.svelte';
	import EducationForm from '#lib/features/profile/EducationForm.svelte';
	import EntryList from '#lib/features/profile/EntryList.svelte';
	import ExperienceForm from '#lib/features/profile/ExperienceForm.svelte';
	import PortfolioForm from '#lib/features/profile/PortfolioForm.svelte';
	import ResumeManager from '#lib/features/profile/ResumeManager.svelte';
	import SectionCard from '#lib/features/profile/SectionCard.svelte';
	import SkillsSection from '#lib/features/profile/SkillsSection.svelte';
	import VideoCvSection from '#lib/features/profile/VideoCvSection.svelte';
	import BadgesSection from '#lib/features/assessments/BadgesSection.svelte';
	import { periodOf } from '#lib/features/profile/form.js';
	import { employmentLabel, portfolioLabel } from '#lib/features/profile/labels.js';
	import {
		createDeleteEducation,
		createDeleteExperience,
		createDeletePortfolio,
		createEducationsQuery,
		createExperiencesQuery,
		createPortfoliosQuery,
		createProfileQuery
	} from '#lib/features/profile/queries.js';
	import { localized } from '#lib/nav.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { m } from '#lib/paraglide/messages.js';

	const profile = createProfileQuery();
	const educations = createEducationsQuery();
	const experiences = createExperiencesQuery();
	const portfolios = createPortfoliosQuery();
	const deleteEducation = createDeleteEducation();
	const deleteExperience = createDeleteExperience();
	const deletePortfolio = createDeletePortfolio();
	const locale = getLocale();

	function period(start: string, end: string | null, current: boolean): string {
		return periodOf(start, end, current, locale, m.profile_present());
	}
</script>

<svelte:head>
	<title>{m.profile_title()} | FINDME</title>
</svelte:head>

<div class="mx-auto flex w-full max-w-4xl flex-col gap-6">
	<div class="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
		<div class="flex flex-col gap-1">
			<h1 class="text-3xl font-extrabold tracking-tight">{m.profile_title()}</h1>
			<p class="text-muted-foreground">{m.profile_subtitle()}</p>
		</div>
		<div class="flex gap-2">
			<a
				href={resolve(localized('/seeker/settings'))}
				class={buttonVariants({ variant: 'outline' })}
			>
				{m.profile_nav_settings()}
			</a>
			<a
				href={resolve(localized('/seeker/profile/preview'))}
				class={buttonVariants({ variant: 'outline' })}
			>
				{m.profile_preview_link()}
			</a>
		</div>
	</div>

	{#if profile.isPending}
		<Loading rows={6} />
	{:else if profile.isError}
		<ErrorState
			error={profile.error}
			title={isApiError(profile.error) && profile.error.code === 'PROFILE_NOT_FOUND'
				? m.profile_not_ready()
				: undefined}
			retry={() => profile.refetch()}
		/>
	{:else if profile.data}
		{@const p = profile.data}
		{#if p.verified_campuses.length > 0}
			<div class="flex flex-wrap gap-2">
				<VerifiedStudentBadge campuses={p.verified_campuses} />
			</div>
		{/if}
		<SectionCard title={m.profile_basics_title()}>
			{#snippet action()}
				<div class="w-full sm:w-56"><CompletenessMeter value={p.profile_completeness} /></div>
			{/snippet}
			<div class="flex flex-col gap-6">
				<AvatarUpload url={p.avatar_url} name={p.full_name} />
				<BasicsForm profile={p} />
			</div>
		</SectionCard>

		<EntryList
			id="experiences"
			title={m.profile_exp_title()}
			empty={m.profile_exp_empty()}
			items={experiences.data}
			pending={experiences.isPending}
			error={experiences.error}
			retry={() => experiences.refetch()}
			remove={(id) => deleteExperience.mutateAsync(id)}
		>
			{#snippet item(e)}
				<p class="font-semibold">{e.position} · {e.company_name}</p>
				<p class="text-sm text-muted-foreground">
					{employmentLabel(e.employment_type)} · {period(e.start_date, e.end_date, e.is_current)}
				</p>
			{/snippet}
			{#snippet form(entry, done)}
				<ExperienceForm {entry} onDone={done} />
			{/snippet}
		</EntryList>

		<EntryList
			id="educations"
			title={m.profile_edu_title()}
			empty={m.profile_edu_empty()}
			items={educations.data}
			pending={educations.isPending}
			error={educations.error}
			retry={() => educations.refetch()}
			remove={(id) => deleteEducation.mutateAsync(id)}
		>
			{#snippet item(e)}
				<p class="font-semibold">{e.institution}</p>
				<p class="text-sm text-muted-foreground">
					{e.degree}{e.field_of_study ? ` · ${e.field_of_study}` : ''} · {period(
						e.start_date,
						e.end_date,
						e.is_current
					)}
				</p>
			{/snippet}
			{#snippet form(entry, done)}
				<EducationForm {entry} onDone={done} />
			{/snippet}
		</EntryList>

		<SkillsSection />
		<BadgesSection />
		<ResumeManager />

		<EntryList
			id="portfolios"
			title={m.profile_port_title()}
			empty={m.profile_port_empty()}
			items={portfolios.data}
			pending={portfolios.isPending}
			error={portfolios.error}
			retry={() => portfolios.refetch()}
			remove={(id) => deletePortfolio.mutateAsync(id)}
		>
			{#snippet item(e)}
				<a
					href={e.url}
					target="_blank"
					rel="external noopener noreferrer"
					class="font-semibold hover:underline">{e.title}</a
				>
				<p class="text-sm text-muted-foreground">{portfolioLabel(e.type)}</p>
			{/snippet}
			{#snippet form(entry, done)}
				<PortfolioForm {entry} onDone={done} />
			{/snippet}
		</EntryList>

		<VideoCvSection />
	{/if}
</div>
