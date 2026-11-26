<script lang="ts">
	import PencilIcon from '@lucide/svelte/icons/pencil';
	import { Button } from '#lib/components/ui/button/index.js';
	import { formatDate } from '#lib/features/billing/format.js';
	import { placeLabel, salaryRange } from '#lib/features/job-search/format.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { typeAndLevel, visibilityLabel } from '../labels';
	import { createCategoriesQuery } from '../queries';
	import type { JobForm } from '../schemas';
	import { STEPS } from './steps';

	/**
	 * Step "Tinjau" of the job editor: every input grouped by its step, each group with "Ubah"
	 * to go back to that step, before the draft is saved or published.
	 */
	let { data, onEdit }: { data: JobForm; onEdit: (step: number) => void } = $props();

	const locale = getLocale();
	const categories = createCategoriesQuery();
	const none = m.jobs_review_none();

	function amount(v: number | null): number | null {
		return v === null || Number.isNaN(v) ? null : v;
	}

	const category = $derived.by(() => {
		for (const c of categories.data ?? []) {
			if (c.id === data.category_id) return c.name;
			const child = c.children.find((k) => k.id === data.category_id);
			if (child) return child.name;
		}
		return m.jobs_field_category_none();
	});
	const skills = (list: JobForm['required_skills']) =>
		list.map((s) => s.name || m.jobs_skill_unknown()).join(', ') || none;
	const excerpt = $derived(
		data.description.trim().length > 160
			? `${data.description.trim().slice(0, 160)}…`
			: data.description.trim() || none
	);

	type Row = { label: string; value: string };
	const groups = $derived<Row[][]>([
		[
			{ label: m.jobs_field_title(), value: data.title.trim() || none },
			{
				label: m.jobs_field_employment_type(),
				value: typeAndLevel(data.employment_type, data.experience_level)
			},
			{
				label: m.jobs_section_location(),
				value: placeLabel(data.location_city, data.location_province, data.is_remote) ?? none
			},
			{ label: m.jobs_field_description(), value: excerpt }
		],
		[
			{ label: m.jobs_field_category(), value: category },
			{ label: m.jobs_field_experience_years(), value: String(data.experience_years_min ?? 0) },
			{ label: m.jobs_field_required_skills(), value: skills(data.required_skills) },
			{ label: m.jobs_field_nice_skills(), value: skills(data.nice_to_have_skills) }
		],
		[
			{
				label: m.jobs_summary_salary(),
				value:
					salaryRange(amount(data.salary_min), amount(data.salary_max), data.currency, locale) ??
					m.jobs_summary_salary_none()
			},
			...(data.employment_type === 'internship'
				? [{ label: m.jobs_field_duration(), value: String(data.duration_months ?? none) }]
				: []),
			{
				label: m.jobs_field_start_date(),
				value: data.start_date ? formatDate(data.start_date, locale) : none
			},
			{
				label: m.jobs_field_deadline(),
				value: data.application_deadline ? formatDate(data.application_deadline, locale) : none
			}
		],
		[
			{
				label: m.jobs_section_audience(),
				value:
					data.visibility === 'campus_only' && data.audience_name
						? `${visibilityLabel('campus_only')} · ${data.audience_name}`
						: visibilityLabel(data.visibility)
			},
			{
				label: m.jobs_section_premium(),
				value:
					[
						data.is_featured ? m.jobs_badge_featured() : '',
						data.is_sponsored ? m.jobs_badge_sponsored() : ''
					]
						.filter(Boolean)
						.join(', ') || none
			}
		]
	]);
</script>

<p class="text-body-md text-on-surface-variant">{m.jobs_review_intro()}</p>
<div class="flex flex-col gap-3">
	{#each groups as rows, i (STEPS[i].id)}
		<section
			class="flex flex-col gap-3 rounded-shape-lg border border-outline-variant p-4"
			aria-labelledby="review-{STEPS[i].id}"
		>
			<div class="flex items-center justify-between gap-2">
				<h3 id="review-{STEPS[i].id}" class="text-title-md text-on-surface">
					{STEPS[i].label()}
				</h3>
				<Button variant="ghost" size="sm" onclick={() => onEdit(i)}>
					<PencilIcon aria-hidden="true" />
					{m.jobs_review_edit({ step: STEPS[i].label() })}
				</Button>
			</div>
			<dl class="grid gap-x-6 gap-y-2 text-body-md sm:grid-cols-[12rem_1fr]">
				{#each rows as row (row.label)}
					<dt class="text-on-surface-variant">{row.label}</dt>
					<dd class="break-words whitespace-pre-line text-on-surface">{row.value}</dd>
				{/each}
			</dl>
		</section>
	{/each}
</div>
