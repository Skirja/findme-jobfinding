import { z } from 'zod';
import { m } from '#lib/paraglide/messages.js';

/** `ModerationReason` and the verify note (contracts/openapi/admin/schemas.yaml): 1..500. */
export const REASON_MAX = 500;
/** `SuspendUserRequest.duration_days`: 1..365. */
export const DURATION_MIN = 1;
export const DURATION_MAX = 365;
/** The duration the suspend form starts with. */
export const DEFAULT_DURATION = 7;

/** Characters as the server counts them (code points; an emoji is one). */
export function charCount(s: string): number {
	return [...s].length;
}

/**
 * A required reason, mirroring `ModerationReason`: not blank after trimming and at most 500
 * characters as sent (the form sends it trimmed).
 */
const reason = z
	.string()
	.refine((s) => s.trim() !== '', { error: () => m.admin_v_reason_required() })
	.refine((s) => charCount(s.trim()) <= REASON_MAX, {
		error: () => m.admin_v_reason_long({ max: REASON_MAX })
	});

/** FR-704 `SuspendUserRequest`: a reason and a whole number of days in 1..365. */
export const suspendSchema = z.object({
	reason,
	duration_days: z
		.number({ error: () => m.admin_v_duration({ min: DURATION_MIN, max: DURATION_MAX }) })
		.int({ error: () => m.admin_v_duration({ min: DURATION_MIN, max: DURATION_MAX }) })
		.min(DURATION_MIN, {
			error: () => m.admin_v_duration({ min: DURATION_MIN, max: DURATION_MAX })
		})
		.max(DURATION_MAX, {
			error: () => m.admin_v_duration({ min: DURATION_MIN, max: DURATION_MAX })
		})
});

/** FR-705 `BanUserRequest`, FR-710 `RejectOrganizationRequest`: a required reason. */
export const reasonSchema = z.object({ reason });

/** FR-709 `VerifyOrganizationRequest`: an optional note of at most 500 characters. */
export const verifySchema = z.object({
	note: z.string().refine((s) => charCount(s.trim()) <= REASON_MAX, {
		error: () => m.admin_v_reason_long({ max: REASON_MAX })
	})
});

/** FR-713 `RemoveJobRequest`: flag or remove, a required reason, and the employer notice. */
export const removeJobSchema = z.object({
	action: z.enum(['flag', 'remove']),
	reason,
	notify_employer: z.boolean()
});

export type SuspendForm = z.infer<typeof suspendSchema>;
export type ReasonForm = z.infer<typeof reasonSchema>;
export type VerifyForm = z.infer<typeof verifySchema>;
export type RemoveJobForm = z.infer<typeof removeJobSchema>;

/** The suspend body as sent: the reason trimmed. */
export function suspendBody(f: SuspendForm) {
	return { reason: f.reason.trim(), duration_days: f.duration_days };
}

/** A ban or reject body as sent: the reason trimmed. */
export function reasonBody(f: ReasonForm) {
	return { reason: f.reason.trim() };
}

/** The verify body as sent: the note trimmed, and null when blank. */
export function verifyBody(f: VerifyForm) {
	const note = f.note.trim();
	return { note: note === '' ? null : note };
}

/** The remove body as sent (the contract's defaults are sent explicitly). */
export function removeJobBody(f: RemoveJobForm) {
	return { action: f.action, reason: f.reason.trim(), notify_employer: f.notify_employer };
}
