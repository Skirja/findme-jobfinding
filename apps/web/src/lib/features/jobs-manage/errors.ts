import type { SuperValidated } from 'sveltekit-superforms';
import { isApiError } from '#lib/api/errors.js';
import { submitError as showSubmitError } from '#lib/forms/submit.js';
import { m } from '#lib/paraglide/messages.js';

/** A user-facing message for a failed job call (API §15 codes). */
export function jobErrorMessage(err: unknown): string {
	if (!isApiError(err)) return m.jobs_err_generic();
	switch (err.code) {
		case 'ENTITLEMENT_REQUIRED':
			return m.jobs_err_entitlement();
		case 'FORBIDDEN':
			return m.jobs_err_premium();
		case 'INVALID_STATE':
			return m.jobs_err_invalid_state();
		case 'NOT_FOUND':
			return m.jobs_err_not_found();
		case 'ORGANIZATION_NOT_FOUND':
			return m.jobs_err_no_organization();
		case 'ROLE_NOT_ALLOWED':
			return m.jobs_err_role();
		case 'SERVICE_UNAVAILABLE':
			return m.jobs_err_unavailable();
		case 'RATE_LIMITED':
			return err.retryAfter === null
				? m.state_error_rate_limited_short()
				: m.state_error_rate_limited({ seconds: err.retryAfter });
		case 'VALIDATION_FAILED':
			return m.state_form_error();
		default:
			return m.jobs_err_generic();
	}
}

const FIELD_CODES: Record<string, () => string> = {
	required: m.jobs_v_required,
	too_short: m.jobs_v_too_short,
	out_of_range: m.jobs_v_out_of_range,
	invalid_value: m.jobs_v_invalid,
	past_date: m.jobs_v_deadline_past
};

/** Translates a server field error code of the job API. */
export function jobFieldMessage(code: string, fallback: string): string {
	return Object.hasOwn(FIELD_CODES, code) ? FIELD_CODES[code]() : fallback;
}

/** Shows a failed job save on a superform (see `#lib/forms/submit`). */
export function submitError<T extends Record<string, unknown>>(
	form: SuperValidated<T>,
	err: unknown
): string | null {
	return showSubmitError(form, err, { field: jobFieldMessage, request: jobErrorMessage });
}

/**
 * The messages of a list field (the skill pickers). Client validation puts them on
 * `_errors` of the array; a server error set with `setError(form, 'required_skills', ...)`
 * is a plain string array. Errors of single entries are not shown here (the ids come from
 * the picker).
 */
export function listErrors(value: unknown): string[] {
	if (Array.isArray(value)) return value.filter((v): v is string => typeof v === 'string');
	if (value && typeof value === 'object' && '_errors' in value) {
		const own = (value as { _errors?: unknown })._errors;
		return Array.isArray(own) ? own.filter((v): v is string => typeof v === 'string') : [];
	}
	return [];
}
