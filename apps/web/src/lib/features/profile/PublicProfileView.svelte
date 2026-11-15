<script lang="ts">
	import BadgeCheckIcon from '@lucide/svelte/icons/badge-check';
	import MapPinIcon from '@lucide/svelte/icons/map-pin';
	import * as Avatar from '#lib/components/ui/avatar/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { m } from '#lib/paraglide/messages.js';
	import { initialsOf, periodOf } from './form';
	import { employmentLabel, levelLabel, portfolioLabel } from './labels';
	import SectionCard from './SectionCard.svelte';
	import VerifiedStudentBadge from '#lib/features/campus/VerifiedStudentBadge.svelte';
	import SkillBadgeItem from '#lib/features/assessments/SkillBadgeItem.svelte';
	import ReportButton from '#lib/features/report/ReportButton.svelte';
	import type { PublicProfile } from './types';

	/**
	 * The seeker profile as employer, campus and admin readers see it (FR-212, UI-08). It shows
	 * no contact data and no resume files, like `GET /users/{id}`.
	 */
	let { profile }: { profile: PublicProfile } = $props();

	const locale = getLocale();
	const initials = $derived(initialsOf(profile.full_name));

	function period(start: string, end: string | null, current: boolean): string {
		return periodOf(start, end, current, locale, m.profile_present());
	}
</script>

<article class="flex flex-col gap-6">
	<header class="flex flex-col items-start gap-4 sm:flex-row sm:items-center">
		<Avatar.Root class="size-24 text-2xl">
			{#if profile.avatar_url}
				<Avatar.Image src={profile.avatar_url} alt={profile.full_name} />
			{/if}
			<Avatar.Fallback>{initials}</Avatar.Fallback>
		</Avatar.Root>
		<div class="flex flex-col gap-1">
			<h1 class="text-3xl font-extrabold tracking-tight">{profile.full_name}</h1>
			{#if profile.verified_campuses.length > 0}
				<div class="flex flex-wrap gap-2">
					<VerifiedStudentBadge campuses={profile.verified_campuses} />
				</div>
			{/if}
			{#if profile.headline}
				<p class="text-lg text-muted-foreground">{profile.headline}</p>
			{/if}
			{#if profile.location_city}
				<p class="flex items-center gap-1 text-sm text-muted-foreground">
					<MapPinIcon class="size-4" aria-hidden="true" />{profile.location_city}
				</p>
			{/if}
		</div>
		<div class="sm:ml-auto">
			<ReportButton target={{ type: 'user', id: profile.user_id }} />
		</div>
	</header>

	{#if profile.bio}
		<p class="max-w-prose whitespace-pre-line">{profile.bio}</p>
	{/if}

	<SectionCard title={m.profile_skills_title()}>
		{#if profile.skills.length === 0}
			<p class="text-sm text-muted-foreground">{m.profile_skills_empty()}</p>
		{:else}
			<ul class="flex flex-wrap gap-2">
				{#each profile.skills as s (s.name)}
					<li>
						<Badge variant="secondary">
							{s.name} · {levelLabel(s.level)}
							{#if s.verified}
								<BadgeCheckIcon aria-label={m.profile_skills_verified()} />
							{/if}
						</Badge>
					</li>
				{/each}
			</ul>
		{/if}
	</SectionCard>

	<SectionCard title={m.assess_badges_title()}>
		{#if profile.skill_badges.length === 0}
			<p class="text-sm text-muted-foreground">{m.assess_public_badges_empty()}</p>
		{:else}
			<ul class="grid gap-3 sm:grid-cols-2" data-testid="public-skill-badges">
				{#each profile.skill_badges as b (b.assessment_id)}
					<li>
						<SkillBadgeItem name={b.skill.name} score={b.score} issuedAt={b.issued_at} />
					</li>
				{/each}
			</ul>
		{/if}
	</SectionCard>

	<SectionCard title={m.profile_exp_title()}>
		{#if profile.experiences.length === 0}
			<p class="text-sm text-muted-foreground">{m.profile_exp_empty()}</p>
		{:else}
			<ul class="flex flex-col gap-4">
				{#each profile.experiences as e (e.id)}
					<li>
						<p class="font-semibold">{e.position} · {e.company_name}</p>
						<p class="text-sm text-muted-foreground">
							{employmentLabel(e.employment_type)} · {period(
								e.start_date,
								e.end_date,
								e.is_current
							)}
						</p>
						{#if e.description}<p class="mt-1 text-sm whitespace-pre-line">{e.description}</p>{/if}
						{#if e.achievements.length > 0}
							<ul class="mt-1 list-disc ps-5 text-sm">
								{#each e.achievements as a, i (i)}<li>{a}</li>{/each}
							</ul>
						{/if}
					</li>
				{/each}
			</ul>
		{/if}
	</SectionCard>

	<SectionCard title={m.profile_edu_title()}>
		{#if profile.educations.length === 0}
			<p class="text-sm text-muted-foreground">{m.profile_edu_empty()}</p>
		{:else}
			<ul class="flex flex-col gap-4">
				{#each profile.educations as e (e.id)}
					<li>
						<p class="font-semibold">{e.institution}</p>
						<p class="text-sm text-muted-foreground">
							{e.degree}{e.field_of_study ? ` · ${e.field_of_study}` : ''} · {period(
								e.start_date,
								e.end_date,
								e.is_current
							)}{e.gpa ? ` · ${m.profile_field_gpa()} ${e.gpa}` : ''}
						</p>
					</li>
				{/each}
			</ul>
		{/if}
	</SectionCard>

	<SectionCard title={m.profile_port_title()}>
		{#if profile.portfolios.length === 0}
			<p class="text-sm text-muted-foreground">{m.profile_port_empty()}</p>
		{:else}
			<ul class="flex flex-col gap-3">
				{#each profile.portfolios as p (p.id)}
					<li>
						<a
							href={p.url}
							target="_blank"
							rel="external noopener noreferrer nofollow"
							class="font-semibold hover:underline">{p.title}</a
						>
						<span class="text-sm text-muted-foreground"> · {portfolioLabel(p.type)}</span>
						{#if p.description}<p class="text-sm">{p.description}</p>{/if}
					</li>
				{/each}
			</ul>
		{/if}
	</SectionCard>
</article>
