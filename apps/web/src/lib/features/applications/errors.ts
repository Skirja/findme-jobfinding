import type { SuperValidated } from 'sveltekit-superforms';
import { isApiError } from '#lib/api/errors.js';
import { submitError as showSubmitError } from '#lib/forms/submit.js';
import { m } from '#lib/paraglide/messages.js';

function rateLimited(retryAfter: number | null): string {
	return retryAfter === null
		? m.apps_err_rate_limited_short()
		: m.apps_err_rate_limited({ seconds: retryAfter });
}

/** Whether a failed apply means the seeker already applied to the job (FR-333). */
export function isAlreadyApplied(err: unknown): boolean {
	return isApiError(err) && err.code === 'ALREADY_APPLIED';
}

/** Whether a failed quick apply means the seeker has no resume yet. */
export function isNoResume(err: unknown): boolean {
	return (
		isApiError(err) &&
		err.code === 'VALIDATION_FAILED' &&
		err.errors.some((e) => e.field === 'resume_id' && e.code === 'required')
	);
}

/** A user-facing message for a failed apply or quick apply (FR-331..FR-333). */
export function applyErrorMessage(err: unknown): string {
	if (!isApiError(err)) return m.apps_err_generic();
	switch (err.code) {
		case 'ALREADY_APPLIED':
			return m.apps_err_already_applied();
		case 'IDEMPOTENCY_KEY_REUSED':
			return m.apps_err_retry();
		case 'ROLE_NOT_ALLOWED':
			return m.apps_err_role();
		case 'NOT_FOUND':
			return m.apps_err_job_closed();
		case 'INVALID_FILE':
			return m.apps_err_invalid_file();
		case 'APPLICATION_LIMIT_REACHED':
		case 'RATE_LIMITED':
			return rateLimited(err.retryAfter);
		case 'SERVICE_UNAVAILABLE':
			return m.apps_err_unavailable();
		case 'VALIDATION_FAILED':
			if (isNoResume(err)) return m.apps_err_no_resume();
			if (err.errors.some((e) => e.field === 'resume_id')) return m.apps_err_resume_not_found();
			return m.state_form_error();
		default:
			return m.apps_err_generic();
	}
}

const FIELD_CODES: Record<string, () => string> = {
	required: m.apps_v_resume_required,
	not_found: m.apps_err_resume_not_found,
	out_of_range: () => m.apps_v_cover_letter_long({ max: 5000 })
};

/** Translates a server field error code of the apply form. */
export function applyFieldMessage(code: string, fallback: string): string {
	return Object.hasOwn(FIELD_CODES, code) ? FIELD_CODES[code]() : fallback;
}

/** Shows a failed apply on the superform (see `#lib/forms/submit`). */
export function submitError<T extends Record<string, unknown>>(
	form: SuperValidated<T>,
	err: unknown
): string | null {
	return showSubmitError(form, err, { field: applyFieldMessage, request: applyErrorMessage });
}

/** A user-facing message for a failed tracker, pipeline or status call (FR-334..FR-339). */
export function appsErrorMessage(err: unknown): string {
	if (!isApiError(err)) return m.apps_err_generic();
	switch (err.code) {
		case 'INVALID_STATE':
			return m.apps_err_invalid_state();
		case 'NOT_FOUND':
			return m.apps_err_not_found();
		case 'ROLE_NOT_ALLOWED':
		case 'FORBIDDEN':
			return m.apps_err_forbidden();
		case 'RATE_LIMITED':
			return rateLimited(err.retryAfter);
		case 'SERVICE_UNAVAILABLE':
			return m.apps_err_unavailable();
		default:
			return m.apps_err_generic();
	}
}

/** Whether an analytics call failed because the plan has no analytics (upsell). */
export function isNoAnalyticsPlan(err: unknown): boolean {
	return isApiError(err) && err.code === 'FORBIDDEN';
}
