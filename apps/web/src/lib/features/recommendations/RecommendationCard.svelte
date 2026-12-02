<script lang="ts">
	import { resolve } from '$app/paths';
	import EyeOffIcon from '@lucide/svelte/icons/eye-off';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { placeLabel, salaryRange } from '#lib/features/job-search/format.js';
	import OrgLogo from '#lib/features/job-search/OrgLogo.svelte';
	import { typeAndLevel } from '#lib/features/jobs-manage/labels.js';
	import VerifiedBadge from '#lib/features/organization/VerifiedBadge.svelte';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import MatchBadge from './MatchBadge.svelte';
	import ReasonsPopover from './ReasonsPopover.svelte';
	import SkillGapDialog from './SkillGapDialog.svelte';
	import type { Recommendation } from './types';

	/**
	 * One recommended job (FR-601–FR-605): score, matched and gap skills, the reasons in a
	 * popover and a dismiss button (the owner hides it with an undo window, seeker-18). `compact`
	 * hides the skills, for the dashboard widget.
	 */
	let {
		rec,
		onDismiss,
		compact = false
	}: {
		rec: Recommendation;
		onDismiss: (rec: Recommendation) => void;
		compact?: boolean;
	} = $props();

	const locale = getLocale();
	/** Before the place and the salary: the no-break space keeps the dot off a line start. */
	const SEP = '\u00a0· ';
	const job = $derived(rec.job);
	const place = $derived(placeLabel(job.location_city, job.location_province, job.is_remote));
	const salary = $derived(salaryRange(job.salary_min, job.salary_max, 'IDR', locale));
</script>

<article class="flex flex-col gap-3 p-4" data-testid="rec-card" data-rec-id={rec.id}>
	<div class="flex items-start gap-3 sm:gap-4">
		<OrgLogo url={job.organization.logo_url} name={job.organization.name} decorative />
		<div class="flex min-w-0 flex-1 flex-col gap-1">
			<div class="flex items-start gap-2">
				<a
					class="mr-auto min-w-0 font-semibold break-words hover:underline"
					href={resolve(localized(`/jobs/${job.slug}`))}
					data-testid="rec-title">{job.title}</a
				>
				<MatchBadge score={rec.match_score} />
			</div>
			<p class="flex flex-wrap items-center gap-x-2 gap-y-1 text-sm text-muted-foreground">
				<span>{job.organization.name}</span>
				{#if job.organization.verified}
					<VerifiedBadge type={job.organization.type} />
				{/if}
				{#if job.visibility === 'campus_only'}
					<Badge variant="outline" data-testid="rec-campus-only">{m.rec_campus_only()}</Badge>
				{/if}
			</p>
			<p class="text-sm text-muted-foreground">
				{typeAndLevel(job.employment_type, job.experience_level)}{place ? SEP + place : ''}{salary
					? SEP + salary
					: ''}
			</p>
		</div>
	</div>

	{#if !compact && (rec.matched_skills.length > 0 || rec.gap_skills.length > 0)}
		<div class="flex flex-col gap-2 text-sm">
			{#if rec.matched_skills.length > 0}
				<div class="flex flex-wrap items-center gap-1.5" data-testid="rec-matched">
					<span class="mr-1 text-xs font-medium text-muted-foreground"
						>{m.rec_matched_skills()}</span
					>
					{#each rec.matched_skills as skill (skill)}
						<Badge variant="secondary">{skill}</Badge>
					{/each}
				</div>
			{/if}
			{#if rec.gap_skills.length > 0}
				<div class="flex flex-wrap items-center gap-1.5" data-testid="rec-gap">
					<span class="mr-1 text-xs font-medium text-muted-foreground">{m.rec_gap_skills()}</span>
					{#each rec.gap_skills as skill (skill)}
						<Badge variant="outline">{skill}</Badge>
					{/each}
				</div>
			{/if}
		</div>
	{/if}

	<div class="flex flex-wrap items-center gap-2">
		<ReasonsPopover reasons={rec.match_reasons} />
		{#if !compact}
			<SkillGapDialog jobId={job.id} title={job.title} />
		{/if}
		<Button
			variant="ghost"
			size="sm"
			class="min-h-11 text-muted-foreground sm:min-h-8"
			aria-label={m.rec_dismiss_aria({ title: job.title })}
			onclick={() => onDismiss(rec)}
			data-testid="rec-dismiss"
		>
			<EyeOffIcon class="size-4" aria-hidden="true" />
			{m.rec_dismiss()}
		</Button>
	</div>
</article>
