import { z } from 'zod';
import { m } from '#lib/paraglide/messages.js';

/**
 * Zod schemas mirroring `contracts/openapi/user/profile-schemas.yaml` (API §5). Optional text
 * fields are strings in the form; an empty string is sent as `null` (clears the field). The
 * server checks every rule again and answers `422` with field errors.
 */

const text = (max: number) =>
	z
		.string()
		.trim()
		.max(max, { error: () => m.profile_v_too_long() });
const requiredText = (max: number) =>
	z
		.string()
		.trim()
		.min(1, { error: () => m.profile_v_required() })
		.max(max, { error: () => m.profile_v_too_long() });

/** `YYYY-MM-DD` from an `<input type="date">`. */
const isoDate = z.string().regex(/^\d{4}-\d{2}-\d{2}$/, { error: () => m.profile_v_date() });

export const PHONE_PATTERN = /^\+62[0-9]{8,13}$/;

export const basicsSchema = z.object({
	full_name: requiredText(255),
	headline: text(255),
	bio: text(2000),
	phone: z
		.string()
		.trim()
		.refine((v) => v === '' || PHONE_PATTERN.test(v), { error: () => m.profile_v_phone() }),
	location_city: text(100),
	location_province: text(100),
	github: text(255),
	linkedin: text(255),
	twitter: text(255),
	website: text(255)
});
export type BasicsForm = z.infer<typeof basicsSchema>;

export const employmentTypes = [
	'full_time',
	'part_time',
	'contract',
	'freelance',
	'internship'
] as const;
export const experienceLevels = ['internship', 'entry_level'] as const;

const salary = z
	.string()
	.trim()
	.refine((v) => v === '' || /^\d{1,15}$/.test(v), { error: () => m.profile_v_salary() });

export const preferencesSchema = z
	.object({
		employment_type: z.array(z.enum(employmentTypes)).max(5),
		experience_level: z.array(z.enum(experienceLevels)).max(2),
		salary_min: salary,
		salary_max: salary,
		remote: z.enum(['any', 'yes', 'no']),
		industries: text(1100).refine(
			(v) => splitList(v).length <= 10 && splitList(v).every((i) => i.length <= 100),
			{ error: () => m.profile_v_industries() }
		),
		talent_pool: z.boolean().default(false)
	})
	.refine(
		(v) =>
			v.salary_min === '' || v.salary_max === '' || Number(v.salary_max) >= Number(v.salary_min),
		{ path: ['salary_max'], error: () => m.profile_v_salary_range() }
	);
export type PreferencesForm = z.infer<typeof preferencesSchema>;

export const degrees = ['SMA/SMK', 'D3', 'S1', 'S2'] as const;

/** Shared date rule of educations and experiences (domain `checkDates`). */
function datesValid(v: { start_date: string; end_date: string; is_current: boolean }) {
	if (v.is_current) return v.end_date === '';
	return v.end_date !== '' && v.end_date >= v.start_date;
}

export const educationSchema = z
	.object({
		institution: requiredText(255),
		degree: z.enum(degrees, { error: () => m.profile_v_required() }),
		field_of_study: text(255),
		gpa: z
			.string()
			.trim()
			.refine((v) => v === '' || (/^[0-4](\.[0-9]{1,2})?$/.test(v) && Number(v) <= 4), {
				error: () => m.profile_v_gpa()
			}),
		start_date: isoDate,
		end_date: z.string(),
		is_current: z.boolean(),
		description: text(2000)
	})
	.refine(datesValid, { path: ['end_date'], error: () => m.profile_v_end_date() });
export type EducationForm = z.infer<typeof educationSchema>;

export const experienceTypes = ['internship', 'full_time', 'part_time', 'freelance'] as const;

export const experienceSchema = z
	.object({
		company_name: requiredText(255),
		position: requiredText(255),
		employment_type: z.enum(experienceTypes, { error: () => m.profile_v_required() }),
		start_date: isoDate,
		end_date: z.string(),
		is_current: z.boolean(),
		description: text(2000),
		// One achievement per line.
		achievements: z
			.string()
			.refine((v) => splitLines(v).length <= 10 && splitLines(v).every((a) => a.length <= 255), {
				error: () => m.profile_v_achievements()
			})
	})
	.refine(datesValid, { path: ['end_date'], error: () => m.profile_v_end_date() });
export type ExperienceForm = z.infer<typeof experienceSchema>;

export const portfolioTypes = ['github', 'behance', 'linkedin', 'website', 'other'] as const;

export const portfolioSchema = z.object({
	title: requiredText(255),
	url: z
		.string()
		.trim()
		.max(500, { error: () => m.profile_v_too_long() })
		.refine(isWebUrl, { error: () => m.profile_v_url() }),
	type: z.enum(portfolioTypes, { error: () => m.profile_v_required() }),
	description: text(2000)
});
export type PortfolioForm = z.infer<typeof portfolioSchema>;

/** An absolute http(s) URL with a host, as the server requires (FR-210). */
export function isWebUrl(value: string): boolean {
	try {
		const u = new URL(value);
		return (u.protocol === 'http:' || u.protocol === 'https:') && u.hostname !== '';
	} catch {
		return false;
	}
}

export function splitLines(value: string): string[] {
	return value
		.split('\n')
		.map((s) => s.trim())
		.filter(Boolean);
}

export function splitList(value: string): string[] {
	return value
		.split(',')
		.map((s) => s.trim())
		.filter(Boolean);
}

/** Form string to API value: empty means null. */
export function orNull(value: string): string | null {
	const v = value.trim();
	return v === '' ? null : v;
}
