<script lang="ts">
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { formatDate, formatIDR } from '#lib/features/billing/format.js';
	import { m } from '#lib/paraglide/messages.js';
	import JobDescription from './JobDescription.svelte';
	import { employmentLabel, formatLocalDate, levelLabel } from './labels';
	import type { Job } from './types';

	/** A read-only view of a closed or expired job (FR-305): its content and key facts. */
	let { job }: { job: Job } = $props();
	const locale = getLocale();

	function money(v: number | null): string {
		if (v === null) return '-';
		return job.currency === 'IDR' ? formatIDR(v, locale) : `${job.currency} ${v}`;
	}

	/** Type and level, once when both read the same (an internship is both). */
	function typeAndLevel(j: Job): string {
		const type = employmentLabel(j.employment_type);
		const level = levelLabel(j.experience_level);
		return type === level ? type : `${type} · ${level}`;
	}

	const skills = (list: Job['required_skills']) =>
		list.map((s) => s.name ?? m.jobs_skill_unknown()).join(', ') || '-';
</script>

<section class="flex flex-col gap-4 rounded-xl border p-4" aria-label={m.jobs_summary_title()}>
	<dl class="grid gap-x-6 gap-y-2 text-sm sm:grid-cols-2">
		<div>
			<dt class="text-muted-foreground">{m.jobs_field_employment_type()}</dt>
			<dd>
				{typeAndLevel(job)}
			</dd>
		</div>
		<div>
			<dt class="text-muted-foreground">{m.jobs_field_category()}</dt>
			<dd>{job.category?.name ?? m.jobs_field_category_none()}</dd>
		</div>
		<div>
			<dt class="text-muted-foreground">{m.jobs_section_location()}</dt>
			<dd>
				{[job.location_city, job.location_province].filter(Boolean).join(', ') ||
					m.jobs_location_unset()}{job.is_remote ? ` · ${m.jobs_remote()}` : ''}
			</dd>
		</div>
		<div>
			<dt class="text-muted-foreground">{m.jobs_summary_salary()}</dt>
			<dd>
				{job.salary_min === null && job.salary_max === null
					? m.jobs_summary_salary_none()
					: `${money(job.salary_min)} – ${money(job.salary_max)}`}
			</dd>
		</div>
		<div>
			<dt class="text-muted-foreground">{m.jobs_field_deadline()}</dt>
			<dd>{formatDate(job.application_deadline, locale)}</dd>
		</div>
		<div>
			<dt class="text-muted-foreground">{m.jobs_summary_posted()}</dt>
			<dd>{job.posted_at ? formatLocalDate(job.posted_at, locale) : '-'}</dd>
		</div>
		<div>
			<dt class="text-muted-foreground">{m.jobs_summary_closed()}</dt>
			<dd>{job.closed_at ? formatLocalDate(job.closed_at, locale) : '-'}</dd>
		</div>
		<div class="sm:col-span-2">
			<dt class="text-muted-foreground">{m.jobs_field_required_skills()}</dt>
			<dd>{skills(job.required_skills)}</dd>
		</div>
		<div class="sm:col-span-2">
			<dt class="text-muted-foreground">{m.jobs_field_nice_skills()}</dt>
			<dd>{skills(job.nice_to_have_skills)}</dd>
		</div>
	</dl>
	<h2 class="font-semibold">{m.jobs_field_description()}</h2>
	<JobDescription text={job.description} />
	{#if job.requirements}
		<h2 class="font-semibold">{m.jobs_field_requirements()}</h2>
		<JobDescription text={job.requirements} />
	{/if}
</section>
