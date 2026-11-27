import { isApiError } from '#lib/api/errors.js';
import { m } from '#lib/paraglide/messages.js';

/** A message for a failed skill gap against a job: a 404 means the job is no longer open. */
export function skillGapErrorMessage(err: unknown): string {
	return isApiError(err) && err.code === 'NOT_FOUND'
		? m.rec_gap_err_gone()
		: recommendationErrorMessage(err);
}

/** A message for a failed recommendations call (ADR-0025 §5, §8). */
export function recommendationErrorMessage(err: unknown): string {
	if (!isApiError(err)) return m.rec_err_generic();
	switch (err.code) {
		case 'SERVICE_UNAVAILABLE':
			return err.retryAfter === null
				? m.rec_err_busy_short()
				: m.rec_err_busy({ seconds: err.retryAfter });
		case 'RATE_LIMITED':
			return err.retryAfter === null
				? m.state_error_rate_limited_short()
				: m.state_error_rate_limited({ seconds: err.retryAfter });
		case 'NOT_FOUND':
			return m.rec_err_gone();
		case 'ROLE_NOT_ALLOWED':
			return m.rec_err_role();
		case 'NETWORK_ERROR':
			return m.rec_err_network();
		default:
			return m.rec_err_generic();
	}
}
