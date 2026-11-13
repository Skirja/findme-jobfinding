import type { SuperValidated } from 'sveltekit-superforms';
import { isApiError } from '#lib/api/errors.js';
import { applyValidationErrors } from '#lib/forms/validation.js';
import { m } from '#lib/paraglide/messages.js';
import { DURATION_MAX, DURATION_MIN, REASON_MAX } from './schemas';

/**
 * Whether an admin call was refused because the caller is not an admin (`403
 * ROLE_NOT_ALLOWED`). Any other `403` (for example `FORBIDDEN` from the service that owns
 * the data) is an error of that call, shown where the call failed, not the whole-page
 * forbidden state.
 */
export function isRoleRefused(err: unknown): boolean {
	return isApiError(err) && err.status === 403 && err.code === 'ROLE_NOT_ALLOWED';
}

/** Whether the account, organization or job does not exist (or no longer). */
export function isNotFound(err: unknown): boolean {
	return isApiError(err) && err.status === 404;
}

/** A user-facing message of a failed admin call (API §15 codes). */
export function adminErrorMessage(err: unknown): string {
	if (!isApiError(err)) return m.admin_err_generic();
	switch (err.code) {
		case 'ROLE_NOT_ALLOWED':
		case 'FORBIDDEN':
			return m.state_forbidden_body();
		case 'NOT_FOUND':
			return m.admin_err_not_found();
		case 'INVALID_STATE':
			return m.admin_err_invalid_state();
		case 'RATE_LIMITED':
			return err.retryAfter === null
				? m.admin_err_rate_limited_short()
				: m.admin_err_rate_limited({ seconds: err.retryAfter });
		case 'SERVICE_UNAVAILABLE':
			return m.admin_err_unavailable();
		case 'VALIDATION_FAILED':
			return m.state_form_error();
		default:
			return m.admin_err_generic();
	}
}

/** Translates a server field error (`{field, code}`) of the admin forms. */
export function adminFieldMessage(field: string, code: string, fallback: string): string {
	if (field === 'duration_days') {
		return m.admin_v_duration({ min: DURATION_MIN, max: DURATION_MAX });
	}
	if (code === 'required') return m.admin_v_reason_required();
	if (code === 'out_of_range' || code === 'too_long') {
		return m.admin_v_reason_long({ max: REASON_MAX });
	}
	return fallback;
}

/**
 * Shows a failed admin action on a superform: the field errors of a `422` land on their
 * fields (translated); anything else (`409`, `404`, `403`, ...) becomes the returned
 * form-level message. The form is marked invalid so what the admin typed stays.
 */
export function submitError<T extends Record<string, unknown>>(
	form: SuperValidated<T>,
	err: unknown
): string | null {
	form.valid = false;
	if (isApiError(err) && err.errors.length > 0) {
		applyValidationErrors(
			form,
			err.errors.map((e) => ({ ...e, message: adminFieldMessage(e.field, e.code, e.message) }))
		);
		return null;
	}
	return adminErrorMessage(err);
}
