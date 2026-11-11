import { z } from 'zod';
import { m } from '#lib/paraglide/messages.js';
import type { AffiliationBody } from './queries';

/**
 * Zod schemas mirroring `contracts/openapi/user/affiliations.yaml` (FR-803). The server checks
 * every rule again and answers `422` with field errors.
 */

export const STUDENT_NUMBER_MIN = 3;
export const STUDENT_NUMBER_MAX = 50;
export const EMAIL_MAX = 255;
export const REASON_MIN = 5;
export const REASON_MAX = 500;

const numberLength = () =>
	m.campus_v_number_length({ min: STUDENT_NUMBER_MIN, max: STUDENT_NUMBER_MAX });
const reasonLength = () => m.campus_v_reason_length({ min: REASON_MIN, max: REASON_MAX });

export const affiliationSchema = z.object({
	campus_organization_id: z.string().min(1, { error: () => m.campus_v_campus_required() }),
	// One message at a time: required, then length, then format.
	student_number: z
		.string()
		.trim()
		.superRefine((v, ctx) => {
			if (v === '') ctx.addIssue({ code: 'custom', message: m.campus_v_number_required() });
			else if (v.length < STUDENT_NUMBER_MIN || v.length > STUDENT_NUMBER_MAX)
				ctx.addIssue({ code: 'custom', message: numberLength() });
			else if (!/^[A-Za-z0-9][A-Za-z0-9./-]*$/.test(v))
				ctx.addIssue({ code: 'custom', message: m.campus_v_number_format() });
		}),
	academic_email: z
		.string()
		.trim()
		.max(EMAIL_MAX, { error: () => m.campus_v_email() })
		.refine((v) => v === '' || z.email().safeParse(v).success, {
			error: () => m.campus_v_email()
		})
});

export type AffiliationForm = z.infer<typeof affiliationSchema>;

export const affiliationInitial: AffiliationForm = {
	campus_organization_id: '',
	student_number: '',
	academic_email: ''
};

export const rejectSchema = z.object({
	reason: z
		.string()
		.trim()
		.superRefine((v, ctx) => {
			if (v === '') ctx.addIssue({ code: 'custom', message: m.campus_v_reason_required() });
			else if (v.length < REASON_MIN || v.length > REASON_MAX)
				ctx.addIssue({ code: 'custom', message: reasonLength() });
		})
});

export type RejectForm = z.infer<typeof rejectSchema>;

/** The `POST /users/student-affiliations` body of a valid form and an uploaded evidence key. */
export function affiliationBody(f: AffiliationForm, evidenceKey: string): AffiliationBody {
	const email = f.academic_email.trim();
	return {
		campus_organization_id: f.campus_organization_id,
		student_number: f.student_number.trim(),
		academic_email: email === '' ? null : email.toLowerCase(),
		evidence_object_key: evidenceKey
	};
}
