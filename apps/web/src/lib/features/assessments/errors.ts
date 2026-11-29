import { isApiError } from '#lib/api/errors.js';
import { m } from '#lib/paraglide/messages.js';

/** A message for a failed assessment call (ADR-0026 §3, ADR-0024 §3). */
export function assessmentErrorMessage(err: unknown): string {
	if (!isApiError(err)) return m.assess_err_generic();
	switch (err.code) {
		case 'ASSESSMENT_ALREADY_PASSED':
			return m.assess_err_already_passed();
		case 'MAX_ATTEMPTS_REACHED':
			return m.assess_err_max_attempts();
		case 'SESSION_NOT_ACTIVE':
			return m.assess_err_session();
		case 'ASSESSMENT_TIME_EXPIRED':
			return m.assess_err_expired();
		case 'AI_SERVICE_ERROR':
			return m.assess_err_provider();
		case 'SERVICE_UNAVAILABLE':
			return err.retryAfter === null
				? m.assess_err_busy_short()
				: m.assess_err_busy({ seconds: err.retryAfter });
		case 'RATE_LIMITED':
			return err.retryAfter === null
				? m.state_error_rate_limited_short()
				: m.state_error_rate_limited({ seconds: err.retryAfter });
		case 'NOT_FOUND':
			return m.assess_err_not_found();
		case 'VALIDATION_FAILED':
			return m.assess_err_invalid();
		case 'ROLE_NOT_ALLOWED':
			return m.assess_err_role();
		case 'NETWORK_ERROR':
			return m.assess_err_network();
		default:
			return m.assess_err_generic();
	}
}

/** The session can no longer be submitted: it was closed or its time ran out. */
export function isSessionGone(err: unknown): boolean {
	return (
		isApiError(err) && (err.code === 'SESSION_NOT_ACTIVE' || err.code === 'ASSESSMENT_TIME_EXPIRED')
	);
}

/** The assessment cannot start: it is passed or has no attempt left. */
export function isStartRefused(err: unknown): boolean {
	return (
		isApiError(err) &&
		(err.code === 'ASSESSMENT_ALREADY_PASSED' || err.code === 'MAX_ATTEMPTS_REACHED')
	);
}
