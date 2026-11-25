import { z } from 'zod';
import { m } from '#lib/paraglide/messages.js';
import type { CreateReportRequest, ReportReason, ReportTarget } from './types';

/** `CreateReportRequest.description`: at most 1000 characters. */
export const DESCRIPTION_MAX = 1000;

/** Characters as the server counts them (code points). */
export function charCount(s: string): number {
	return [...s].length;
}

/**
 * The report dialog (ADR-0030 §1): a reason and optional details. The reason starts empty
 * (U3, public-16): the reporter must choose one, nothing is preselected for them.
 */
export const reportSchema = z.object({
	reason: z
		.enum(['', 'spam', 'inappropriate', 'fraud', 'other'], { error: () => m.report_v_reason() })
		.refine((r) => r.length > 0, { error: () => m.report_v_reason() }),
	description: z.string().refine((s) => charCount(s.trim()) <= DESCRIPTION_MAX, {
		error: () => m.report_v_description({ max: DESCRIPTION_MAX })
	})
});

export type ReportForm = z.infer<typeof reportSchema>;

/** A report the reporter has not filled in yet: no reason chosen, no details. */
export function emptyReport(): ReportForm {
	return { reason: '', description: '' };
}

/** The report body as sent: the description trimmed and left out when blank. */
export function reportBody(
	target: Pick<ReportTarget, 'type' | 'id'>,
	f: { reason: ReportReason; description: string }
): CreateReportRequest {
	const description = f.description.trim();
	return {
		target_type: target.type,
		target_id: target.id,
		reason: f.reason,
		...(description ? { description } : {})
	};
}
