import { isApiError } from '#lib/api/errors.js';
import { m } from '#lib/paraglide/messages.js';
import { DESCRIPTION_MAX } from './schemas';
import type { ReportTarget, ReportViewer } from './types';

/**
 * Whether the viewer is offered "Report" (ADR-0030 §10): signed in, and not the target's
 * owner (the account itself, a member of the organization, or of the job's organization).
 */
export function canReport(viewer: ReportViewer, target: ReportTarget): boolean {
	if (!viewer.signedIn) return false;
	switch (target.type) {
		case 'user':
			return viewer.userId !== target.id;
		case 'organization':
			return viewer.organizationId !== target.id;
		case 'job':
			return viewer.organizationId !== target.organizationId;
		default:
			return true;
	}
}

/** A user-facing message of a failed report (API §15 codes). */
export function reportErrorMessage(err: unknown): string {
	if (!isApiError(err)) return m.report_err_generic();
	switch (err.code) {
		case 'ALREADY_REPORTED':
			return m.report_err_already();
		case 'RATE_LIMITED':
			return err.retryAfter === null
				? m.report_err_rate_limited_short()
				: m.report_err_rate_limited({ seconds: err.retryAfter });
		case 'VALIDATION_FAILED':
			// A `user` report on oneself is refused on `target_id` (ADR-0030 §1).
			return err.errors.some((e) => e.field === 'target_id')
				? m.report_err_self()
				: m.state_form_error();
		default:
			return m.report_err_generic();
	}
}

/** Translates a server field error of the report dialog. */
export function reportFieldMessage(field: string, code: string, fallback: string): string {
	if (field === 'description') return m.report_v_description({ max: DESCRIPTION_MAX });
	if (field === 'reason' && (code === 'required' || code === 'invalid')) return m.report_v_reason();
	return fallback;
}
