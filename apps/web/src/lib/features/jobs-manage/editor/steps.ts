import { m } from '#lib/paraglide/messages.js';
import { jobSchema, type JobForm } from '../schemas';

/** A field of the job form that is validated and sent (`audience_name` only labels a campus). */
export type JobField = Exclude<keyof JobForm, 'audience_name'>;

export type StepId = 'basics' | 'details' | 'compensation' | 'target' | 'review';

export interface Step {
	id: StepId;
	label: () => string;
	/** The form fields this step edits, in screen order. */
	fields: readonly JobField[];
}

/**
 * The steps of the job editor (design doc §B.11): one Superforms form split into Dasar, Detail,
 * Kompensasi, Target and Tinjau. The first step holds everything a draft needs (title and
 * description) and what job seekers read first, so a draft can be saved from it.
 */
export const STEPS: readonly Step[] = [
	{
		id: 'basics',
		label: m.jobs_step_basics,
		fields: [
			'title',
			'employment_type',
			'experience_level',
			'location_city',
			'location_province',
			'is_remote',
			'description',
			'requirements'
		]
	},
	{
		id: 'details',
		label: m.jobs_step_details,
		fields: ['category_id', 'experience_years_min', 'required_skills', 'nice_to_have_skills']
	},
	{
		id: 'compensation',
		label: m.jobs_step_compensation,
		fields: [
			'salary_min',
			'salary_max',
			'currency',
			'duration_months',
			'start_date',
			'application_deadline'
		]
	},
	{
		id: 'target',
		label: m.jobs_step_target,
		fields: ['visibility', 'audience_organization_id', 'is_featured', 'is_sponsored']
	},
	{ id: 'review', label: m.jobs_step_review, fields: [] }
];

const ORDER: readonly JobField[] = STEPS.flatMap((s) => s.fields);

/** The index of the step that edits `field`. */
export function stepOf(field: JobField): number {
	return STEPS.findIndex((s) => s.fields.includes(field));
}

/** The fields the schema refuses in `data`, in step and screen order. */
export function invalidFields(data: JobForm): JobField[] {
	const result = jobSchema.safeParse(data);
	if (result.success) return [];
	const bad = new Set(result.error.issues.map((i) => String(i.path[0])));
	return ORDER.filter((f) => bad.has(f));
}

/** Whether step `index` may be opened: every step before it is valid. */
export function reachable(index: number, invalid: readonly JobField[]): boolean {
	return invalid.every((f) => stepOf(f) >= index);
}
