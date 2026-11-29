import { isApiError } from '#lib/api/errors.js';
import type { ErrorMessages } from '#lib/forms/submit.js';
import { m } from '#lib/paraglide/messages.js';
import { NAME_MAX } from './limits';

function rateLimited(retryAfter: number | null): string {
	return retryAfter === null
		? m.state_error_rate_limited_short()
		: m.state_error_rate_limited({ seconds: retryAfter });
}

/** A message for a failed save or unsave (FR-351, FR-352). */
export function saveErrorMessage(err: unknown): string {
	if (!isApiError(err)) return m.saved_err_generic();
	switch (err.code) {
		case 'NOT_FOUND':
			return m.saved_err_job_gone();
		case 'ROLE_NOT_ALLOWED':
			return m.saved_err_role();
		case 'RATE_LIMITED':
			return rateLimited(err.retryAfter);
		default:
			return m.saved_err_generic();
	}
}

/** A message for a failed saved-search call (FR-354, FR-356). */
export function searchErrorMessage(err: unknown): string {
	if (!isApiError(err)) return m.saved_err_generic();
	switch (err.code) {
		case 'LIMIT_REACHED':
			return m.saved_err_search_limit();
		case 'NOT_FOUND':
			return m.saved_err_search_gone();
		case 'ROLE_NOT_ALLOWED':
			return m.saved_err_role();
		case 'RATE_LIMITED':
			return rateLimited(err.retryAfter);
		case 'VALIDATION_FAILED':
			return m.saved_err_filters();
		default:
			return m.saved_err_generic();
	}
}

const FIELD_CODES: Record<string, () => string> = {
	required: m.saved_v_name_required,
	out_of_range: () => m.saved_v_name_long({ max: NAME_MAX })
};

/** How the saved-search form words server errors; filter errors are form-level. */
export const searchFormMessages: ErrorMessages = {
	field: (code, fallback) => FIELD_CODES[code]?.() ?? fallback,
	request: searchErrorMessage
};
