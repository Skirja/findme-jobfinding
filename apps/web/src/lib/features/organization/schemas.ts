import { z } from 'zod';
import { isWebUrl, orNull, splitLines } from '#lib/features/profile/schemas.js';
import { m } from '#lib/paraglide/messages.js';
import type { AcademicMetadata, CultureUpdate, OrganizationType } from './types';

/**
 * Zod schemas mirroring `contracts/openapi/job/organizations-schemas.yaml` (API §6.1). Text
 * fields are strings in the form; an empty optional field is sent as `null`. Lists are typed
 * one entry per line. The server checks every rule again and answers `422` with field errors.
 */

const text = (max: number) =>
	z
		.string()
		.trim()
		.max(max, { error: () => m.org_v_too_long() });

/**
 * Optional whole number from an `<input type="number">`: Svelte binds such an input as a number,
 * or null while it is empty, so the form value is `number | null` like the contract's
 * `integer | null`.
 */
const count = (min: number) =>
	z
		.number({ error: () => m.org_v_out_of_range() })
		.int({ error: () => m.org_v_out_of_range() })
		.min(min, { error: () => m.org_v_out_of_range() })
		.max(2_147_483_647, { error: () => m.org_v_out_of_range() })
		.nullable();

/** One entry per line: at most max entries of at most len characters, no duplicates. */
const lines = (max: number, len: number) =>
	z
		.string()
		.refine((v) => splitLines(v).length <= max, { error: () => m.org_v_too_many({ max }) })
		.refine((v) => splitLines(v).every((s) => s.length <= len), {
			error: () => m.org_v_too_long()
		})
		.refine(
			(v) => {
				const list = splitLines(v).map((s) => s.toLowerCase());
				return new Set(list).size === list.length;
			},
			{ error: () => m.org_v_duplicate() }
		);

export const organizationSchema = z.object({
	name: z
		.string()
		.trim()
		.min(2, { error: () => m.org_v_name() })
		.max(255, { error: () => m.org_v_too_long() }),
	description: text(5000),
	industry: text(100),
	website: z
		.string()
		.trim()
		.max(500, { error: () => m.org_v_too_long() })
		.refine((v) => v === '' || isWebUrl(v), { error: () => m.org_v_url() }),
	location_city: text(100),
	location_province: text(100),
	employee_count: count(1)
});
export type OrganizationForm = z.infer<typeof organizationSchema>;

/** The API body of the organization form; company-only fields are left out for a campus. */
export function organizationBody(type: OrganizationType, d: OrganizationForm) {
	const common = {
		name: d.name.trim(),
		description: orNull(d.description),
		website: orNull(d.website),
		location_city: orNull(d.location_city),
		location_province: orNull(d.location_province)
	};
	if (type === 'campus') return common;
	return {
		...common,
		industry: orNull(d.industry),
		employee_count: d.employee_count
	};
}

export const cultureSchema = z.object({
	values: lines(20, 100),
	description: text(2000),
	benefits: lines(30, 150)
});
export type CultureForm = z.infer<typeof cultureSchema>;

export function cultureBody(d: CultureForm): Required<CultureUpdate> {
	return {
		culture: { values: splitLines(d.values), description: orNull(d.description) },
		benefits: splitLines(d.benefits)
	};
}

export const academicSchema = z.object({
	accreditation: text(50),
	faculties: lines(50, 150),
	study_programs: lines(200, 150),
	student_count: count(0)
});
export type AcademicForm = z.infer<typeof academicSchema>;

export function academicBody(d: AcademicForm): AcademicMetadata {
	return {
		accreditation: orNull(d.accreditation),
		faculties: splitLines(d.faculties),
		study_programs: splitLines(d.study_programs),
		student_count: d.student_count
	};
}

export const inviteSchema = z.object({
	email: z
		.string()
		.trim()
		.min(1, { error: () => m.org_v_required() })
		.max(255, { error: () => m.org_v_too_long() })
		.pipe(z.email({ error: () => m.org_v_email() })),
	role: z.enum(['hr', 'recruiter', 'campus_admin', 'staff'], { error: () => m.org_v_required() })
});
export type InviteForm = z.infer<typeof inviteSchema>;
