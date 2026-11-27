<script lang="ts">
	import { untrack } from 'svelte';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { isApiError } from '#lib/api/index.js';
	import PageHeader from '#lib/components/shell/PageHeader.svelte';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import { ErrorState, Loading } from '#lib/components/state/index.js';
	import BadgesSection from '#lib/features/assessments/BadgesSection.svelte';
	import VerifiedStudentBadge from '#lib/features/campus/VerifiedStudentBadge.svelte';
	import { localized } from '#lib/nav.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { m } from '#lib/paraglide/messages.js';
	import AvatarUpload from './AvatarUpload.svelte';
	import BasicsForm from './BasicsForm.svelte';
	import CompletenessMeter from './CompletenessMeter.svelte';
	import EducationForm from './EducationForm.svelte';
	import EntryList from './EntryList.svelte';
	import ExperienceForm from './ExperienceForm.svelte';
	import { periodOf } from './form';
	import { employmentLabel, portfolioLabel } from './labels';
	import PortfolioForm from './PortfolioForm.svelte';
	import ProfileSectionNav from './ProfileSectionNav.svelte';
	import {
		createDeleteEducation,
		createDeleteExperience,
		createDeletePortfolio,
		createEducationsQuery,
		createExperiencesQuery,
		createPortfoliosQuery,
		createProfileQuery
	} from './queries';
	import ResumeManager from './ResumeManager.svelte';
	import SectionCard from './SectionCard.svelte';
	import { PROFILE_SECTIONS, nextAfterUpload, sectionProgress } from './sections';
	import SkillsSection from './SkillsSection.svelte';
	import VideoCvSection from './VideoCvSection.svelte';

	/**
	 * The seeker's profile editor (UI-08, design §B.7): the section navigation with scrollspy, the
	 * basics, the CVs right after them, then experience, education, skills, badges, portfolio and
	 * the video CV. Section ids are the anchors other pages link to.
	 */
	const profile = createProfileQuery();
	const educations = createEducationsQuery();
	const experiences = createExperiencesQuery();
	const portfolios = createPortfoliosQuery();
	const deleteEducation = createDeleteEducation();
	const deleteExperience = createDeleteExperience();
	const deletePortfolio = createDeletePortfolio();
	const locale = getLocale();

	/** The page to return to after a CV upload (seeker-13), when it is a safe same-origin path. */
	const next = $derived(nextAfterUpload(page.url.searchParams));

	const sections = $derived.by(() => {
		const p = profile.data;
		const progress = p
			? sectionProgress(p.profile_completeness_items ?? [], p.profile_completeness)
			: new Map();
		return PROFILE_SECTIONS.map((s) => ({
			id: s.id,
			label: s.label(),
			progress: progress.get(s.id)
		}));
	});

	function period(start: string, end: string | null, current: boolean): string {
		return periodOf(start, end, current, locale, m.profile_present());
	}

	// The sections render once the profile has loaded, after the router has already tried to
	// scroll to the hash (`#resumes` from an "Unggah CV" link, `#skills`, …): scroll to it then.
	// Only a section's own id counts, so a hand-edited fragment (`#%`, …) is simply ignored.
	function revealHash() {
		const hash = untrack(() => page.url.hash).slice(1);
		const section = PROFILE_SECTIONS.find((s) => s.id === hash);
		if (section) document.getElementById(section.id)?.scrollIntoView({ block: 'start' });
	}
</script>

<svelte:head>
	<title>{m.profile_title()} | FINDME</title>
</svelte:head>

<div class="flex w-full flex-col">
	<PageHeader title={m.profile_title()} description={m.profile_subtitle()}>
		{#snippet actions()}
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
		{/snippet}
	</PageHeader>

	{#if profile.isPending}
		<Loading variant="detail" rows={6} />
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
		<div
			{@attach revealHash}
			class="flex flex-col gap-4 lg:grid lg:grid-cols-[14rem_minmax(0,1fr)] lg:items-start lg:gap-8"
		>
			<ProfileSectionNav {sections} completeness={p.profile_completeness} />
			<div class="flex min-w-0 flex-col gap-6">
				{#if p.verified_campuses.length > 0}
					<div class="flex flex-wrap gap-2">
						<VerifiedStudentBadge campuses={p.verified_campuses} />
					</div>
				{/if}
				<SectionCard id="basics" title={m.profile_basics_title()}>
					{#snippet action()}
						<div class="w-full sm:w-56"><CompletenessMeter value={p.profile_completeness} /></div>
					{/snippet}
					<div class="flex flex-col gap-6">
						<AvatarUpload url={p.avatar_url} name={p.full_name} />
						<BasicsForm profile={p} />
					</div>
				</SectionCard>

				<ResumeManager {next} />

				<EntryList
					id="experiences"
					title={m.profile_exp_title()}
					empty={m.profile_exp_empty()}
					addLabel={m.profile_exp_add()}
					deleteTitle={m.profile_exp_delete_title()}
					items={experiences.data}
					pending={experiences.isPending}
					error={experiences.error}
					retry={() => experiences.refetch()}
					nameOf={(e) => `${e.position} · ${e.company_name}`}
					remove={(id) => deleteExperience.mutateAsync(id)}
				>
					{#snippet item(e)}
						<p class="font-semibold">{e.position} · {e.company_name}</p>
						<p class="text-body-md text-on-surface-variant">
							{employmentLabel(e.employment_type)} · {period(
								e.start_date,
								e.end_date,
								e.is_current
							)}
						</p>
					{/snippet}
					{#snippet form(entry, controls)}
						<ExperienceForm {entry} {controls} />
					{/snippet}
				</EntryList>

				<EntryList
					id="educations"
					title={m.profile_edu_title()}
					empty={m.profile_edu_empty()}
					addLabel={m.profile_edu_add()}
					deleteTitle={m.profile_edu_delete_title()}
					items={educations.data}
					pending={educations.isPending}
					error={educations.error}
					retry={() => educations.refetch()}
					nameOf={(e) => e.institution}
					remove={(id) => deleteEducation.mutateAsync(id)}
				>
					{#snippet item(e)}
						<p class="font-semibold">{e.institution}</p>
						<p class="text-body-md text-on-surface-variant">
							{e.degree}{e.field_of_study ? ` · ${e.field_of_study}` : ''} · {period(
								e.start_date,
								e.end_date,
								e.is_current
							)}
						</p>
					{/snippet}
					{#snippet form(entry, controls)}
						<EducationForm {entry} {controls} />
					{/snippet}
				</EntryList>

				<SkillsSection />
				<BadgesSection />

				<EntryList
					id="portfolios"
					title={m.profile_port_title()}
					empty={m.profile_port_empty()}
					addLabel={m.profile_port_add()}
					deleteTitle={m.profile_port_delete_title()}
					items={portfolios.data}
					pending={portfolios.isPending}
					error={portfolios.error}
					retry={() => portfolios.refetch()}
					nameOf={(e) => e.title}
					remove={(id) => deletePortfolio.mutateAsync(id)}
				>
					{#snippet item(e)}
						<a
							href={e.url}
							target="_blank"
							rel="external noopener noreferrer"
							class="font-semibold hover:underline">{e.title}</a
						>
						<p class="text-body-md text-on-surface-variant">{portfolioLabel(e.type)}</p>
					{/snippet}
					{#snippet form(entry, controls)}
						<PortfolioForm {entry} {controls} />
					{/snippet}
				</EntryList>

				<VideoCvSection />
			</div>
		</div>
	{/if}
</div>
