import { z } from 'zod';
import { m } from '#lib/paraglide/messages.js';
import type {
	EmploymentType,
	ExperienceLevel,
	Job,
	JobCreate,
	JobUpdate,
	PickedSkill,
	Visibility
} from './types';

/**
 * Zod schema mirroring `contracts/openapi/job/jobs-schemas.yaml` `JobCreate` (API §6.6,
 * FR-301, FR-310). Optional texts are strings in the form and are sent as `null` when empty;
 * numbers bound to `<input type="number">` are `number | null`. The server checks every rule
 * again and answers `422` with field errors.
 */

export const EMPLOYMENT_TYPES = [
	'internship',
	'full_time',
	'part_time',
	'contract',
	'freelance'
] as const satisfies readonly EmploymentType[];
export const EXPERIENCE_LEVELS = [
	'internship',
	'entry_level'
] as const satisfies readonly ExperienceLevel[];

/** Who sees a job (FR-802): everyone, or the verified students of one campus. */
export const VISIBILITIES = ['public', 'campus_only'] as const satisfies readonly Visibility[];

/** Character and list limits of the contract. */
export const LIMITS = {
	titleMin: 5,
	titleMax: 255,
	descriptionMin: 50,
	descriptionMax: 20000,
	requirementsMax: 10000,
	locationMax: 100,
	skillsMax: 20
} as const;

/** Today's date in Asia/Jakarta as `YYYY-MM-DD`: a deadline may not be before it (FR-310). */
export function jakartaToday(now: Date = new Date()): string {
	return new Intl.DateTimeFormat('en-CA', {
		timeZone: 'Asia/Jakarta',
		year: 'numeric',
		month: '2-digit',
		day: '2-digit'
	}).format(now);
}

const optionalText = (max: number) =>
	z
		.string()
		.trim()
		.max(max, { error: () => m.jobs_v_too_long() });

const wholeNumber = () =>
	z.number({ error: () => m.jobs_v_number() }).int({ error: () => m.jobs_v_number() });

// A salary field reports text that is not an amount as NaN (employer-08).
const money = z
	.number({ error: () => m.jobs_v_amount() })
	.int({ error: () => m.jobs_v_amount() })
	.min(0, { error: () => m.jobs_v_amount() })
	.max(Number.MAX_SAFE_INTEGER, { error: () => m.jobs_v_amount() })
	.nullable();

const skills = z.array(z.object({ id: z.uuid(), name: z.string() })).max(LIMITS.skillsMax, {
	error: () => m.jobs_v_too_many_skills({ max: LIMITS.skillsMax })
});

const isoDate = z.string().refine((v) => v === '' || /^\d{4}-\d{2}-\d{2}$/.test(v), {
	error: () => m.jobs_v_date()
});

export const jobSchema = z
	.object({
		title: z
			.string()
			.trim()
			.min(LIMITS.titleMin, { error: () => m.jobs_v_title_min({ min: LIMITS.titleMin }) })
			.max(LIMITS.titleMax, { error: () => m.jobs_v_too_long() }),
		description: z
			.string()
			.trim()
			.min(LIMITS.descriptionMin, {
				error: () => m.jobs_v_description_min({ min: LIMITS.descriptionMin })
			})
			.max(LIMITS.descriptionMax, { error: () => m.jobs_v_too_long() }),
		requirements: optionalText(LIMITS.requirementsMax),
		employment_type: z.enum(EMPLOYMENT_TYPES),
		experience_level: z.enum(EXPERIENCE_LEVELS),
		category_id: z.string(),
		location_city: optionalText(LIMITS.locationMax),
		location_province: optionalText(LIMITS.locationMax),
		is_remote: z.boolean(),
		salary_min: money,
		salary_max: money,
		currency: z
			.string()
			.trim()
			.regex(/^[A-Z]{3}$/, { error: () => m.jobs_v_currency() }),
		duration_months: wholeNumber()
			.min(1, { error: () => m.jobs_v_duration() })
			.max(60, { error: () => m.jobs_v_duration() })
			.nullable(),
		start_date: isoDate,
		application_deadline: isoDate.refine((v) => v === '' || v >= jakartaToday(), {
			error: () => m.jobs_v_deadline_past()
		}),
		experience_years_min: wholeNumber()
			.min(0, { error: () => m.jobs_v_experience() })
			.max(50, { error: () => m.jobs_v_experience() }),
		required_skills: skills,
		nice_to_have_skills: skills,
		is_featured: z.boolean(),
		is_sponsored: z.boolean(),
		// FR-802: a campus_only job names its audience campus (set at creation).
		visibility: z.enum(VISIBILITIES),
		audience_organization_id: z.string(),
		audience_name: z.string()
	})
	.refine((v) => v.visibility === 'public' || v.audience_organization_id !== '', {
		path: ['audience_organization_id'],
		error: () => m.jobs_v_audience_required()
	})
	.refine((v) => v.salary_min === null || v.salary_max === null || v.salary_min <= v.salary_max, {
		path: ['salary_min'],
		error: () => m.jobs_v_salary_range()
	})
	.refine((v) => !v.nice_to_have_skills.some((s) => v.required_skills.some((r) => r.id === s.id)), {
		path: ['nice_to_have_skills'],
		error: () => m.jobs_v_skill_twice()
	});

export type JobForm = z.infer<typeof jobSchema>;

function picked(list: Job['required_skills'] | undefined): PickedSkill[] {
	return (list ?? []).map((s) => ({ id: s.id, name: s.name ?? '' }));
}

/** A campus that a campus_only job is aimed at. */
export interface Audience {
	id: string;
	name: string;
}

/**
 * The editor's starting values: an empty draft, or the job being edited. `campus` fixes a new
 * job to campus_only for that campus (a campus organization posts only for itself, FR-802).
 */
export function jobInitial(job?: Job, campus?: Audience): JobForm {
	return {
		visibility: job?.visibility ?? (campus ? 'campus_only' : 'public'),
		audience_organization_id: job?.audience_organization_id ?? campus?.id ?? '',
		audience_name: campus?.name ?? '',
		title: job?.title ?? '',
		description: job?.description ?? '',
		requirements: job?.requirements ?? '',
		employment_type: job?.employment_type ?? 'internship',
		experience_level: job?.experience_level ?? 'internship',
		category_id: job?.category?.id ?? '',
		location_city: job?.location_city ?? '',
		location_province: job?.location_province ?? '',
		is_remote: job?.is_remote ?? false,
		salary_min: job?.salary_min ?? null,
		salary_max: job?.salary_max ?? null,
		currency: job?.currency ?? 'IDR',
		duration_months: job?.duration_months ?? null,
		start_date: job?.start_date ?? '',
		application_deadline: job?.application_deadline ?? '',
		experience_years_min: job?.experience_years_min ?? 0,
		required_skills: picked(job?.required_skills),
		nice_to_have_skills: picked(job?.nice_to_have_skills),
		is_featured: job?.is_featured ?? false,
		is_sponsored: job?.is_sponsored ?? false
	};
}

const orNull = (v: string): string | null => (v.trim() === '' ? null : v.trim());

/** The fields create and update share. */
function fields(f: JobForm) {
	return {
		title: f.title.trim(),
		description: f.description.trim(),
		requirements: orNull(f.requirements),
		employment_type: f.employment_type,
		experience_level: f.experience_level,
		category_id: orNull(f.category_id),
		location_city: orNull(f.location_city),
		location_province: orNull(f.location_province),
		is_remote: f.is_remote,
		salary_min: f.salary_min,
		salary_max: f.salary_max,
		currency: f.currency.trim(),
		// Only an internship has a duration (employer-08); the editor asks for it only then.
		duration_months: f.employment_type === 'internship' ? f.duration_months : null,
		start_date: orNull(f.start_date),
		application_deadline: orNull(f.application_deadline),
		experience_years_min: f.experience_years_min,
		required_skills: f.required_skills.map((s) => s.id),
		nice_to_have_skills: f.nice_to_have_skills.map((s) => s.id),
		is_featured: f.is_featured,
		is_sponsored: f.is_sponsored
	};
}

/**
 * `POST /jobs` body: a public job, or a campus_only job with its audience campus (FR-802).
 */
export function createBody(f: JobForm): JobCreate {
	if (f.visibility === 'campus_only') {
		return {
			...fields(f),
			visibility: 'campus_only',
			audience_organization_id: f.audience_organization_id
		};
	}
	return { ...fields(f), visibility: 'public' };
}

/** `PATCH /jobs/{id}` body: every editor field, so the job matches the form. */
export function updateBody(f: JobForm): JobUpdate {
	return fields(f);
}
