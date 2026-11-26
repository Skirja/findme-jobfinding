<script lang="ts">
	import { untrack } from 'svelte';
	import JobDetailView from '#lib/features/job-search/JobDetailView.svelte';
	import type { JobDetail, JobOrganization } from '#lib/features/job-search/types.js';
	import { m } from '#lib/paraglide/messages.js';
	import { createCategoriesQuery } from '../queries';
	import type { JobForm } from '../schemas';
	import type { Job } from '../types';

	/**
	 * The live preview of the job editor (employer-23, design doc §B.11): the public job detail
	 * view built from the form, so the employer sees the job as job seekers will. It follows the
	 * input 150 ms after the last change (INP). The view's own actions (apply, share, links) are
	 * not meant to be used here, so the preview is inert and hidden from assistive tech: it is a
	 * picture of the page (its title and section headings would repeat the editor's), and the form
	 * next to it carries the same content. The note says so.
	 */
	let { data, organization, job }: { data: JobForm; organization: JobOrganization; job?: Job } =
		$props();

	const DEBOUNCE_MS = 150;
	const categories = createCategoriesQuery();
	let shown = $state<JobForm>(untrack(() => $state.snapshot(data) as JobForm));

	$effect(() => {
		const next = $state.snapshot(data) as JobForm;
		const timer = setTimeout(() => (shown = next), DEBOUNCE_MS);
		return () => clearTimeout(timer);
	});

	const orNull = (v: string) => (v.trim() === '' ? null : v.trim());
	const amount = (v: number | null) => (v === null || Number.isNaN(v) ? null : v);

	const category = $derived.by(() => {
		for (const c of categories.data ?? []) {
			if (c.id === shown.category_id) return { id: c.id, name: c.name, slug: c.slug };
			const child = c.children.find((k) => k.id === shown.category_id);
			if (child) return { id: child.id, name: child.name, slug: child.slug };
		}
		return null;
	});

	const detail = $derived<JobDetail>({
		id: job?.id ?? organization.id,
		slug: job?.slug ?? '',
		title: shown.title.trim() || m.jobs_field_title(),
		organization,
		description: shown.description,
		requirements: orNull(shown.requirements),
		employment_type: shown.employment_type,
		experience_level: shown.experience_level,
		location_city: orNull(shown.location_city),
		location_province: orNull(shown.location_province),
		is_remote: shown.is_remote,
		salary_min: amount(shown.salary_min),
		salary_max: amount(shown.salary_max),
		currency: shown.currency,
		duration_months: shown.employment_type === 'internship' ? shown.duration_months : null,
		start_date: orNull(shown.start_date),
		application_deadline: orNull(shown.application_deadline),
		experience_years_min: Number.isFinite(shown.experience_years_min)
			? shown.experience_years_min
			: 0,
		visibility: shown.visibility,
		audience_organization_id: orNull(shown.audience_organization_id),
		category,
		required_skills: shown.required_skills.map((s) => ({ id: s.id, name: s.name })),
		nice_to_have_skills: shown.nice_to_have_skills.map((s) => ({ id: s.id, name: s.name })),
		is_featured: shown.is_featured,
		is_sponsored: shown.is_sponsored,
		// The preview shows the job as it reads once published.
		status: 'active',
		view_count: job?.view_count ?? 0,
		application_count: job?.application_count ?? 0,
		posted_at: job?.posted_at ?? job?.created_at ?? new Date().toISOString(),
		closed_at: null,
		updated_at: job?.updated_at ?? new Date().toISOString(),
		is_saved: false,
		similar_jobs: []
	});
</script>

<div class="flex flex-col gap-3">
	<p class="text-body-md text-on-surface-variant">{m.jobs_preview_note()}</p>
	<div
		inert
		aria-hidden="true"
		data-testid="job-live-preview"
		class="rounded-shape-lg border border-outline-variant bg-surface p-4 [&_article]:grid-cols-1 [&_aside]:static"
	>
		<JobDetailView job={detail} url="" />
	</div>
</div>
