import { isApiError } from '#lib/api/errors.js';
import { m } from '#lib/paraglide/messages.js';

/** A user-facing message for a failed notification call (API §15 codes). */
export function notifErrorMessage(err: unknown): string {
	if (!isApiError(err)) return m.notif_err_generic();
	switch (err.code) {
		case 'NOT_FOUND':
			return m.notif_err_not_found();
		case 'RATE_LIMITED':
			return err.retryAfter === null
				? m.state_error_rate_limited_short()
				: m.state_error_rate_limited({ seconds: err.retryAfter });
		case 'VALIDATION_FAILED':
			return m.state_form_error();
		default:
			return m.notif_err_generic();
	}
}
