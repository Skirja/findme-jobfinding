import { isApiError } from '#lib/api/errors.js';
import { m } from '#lib/paraglide/messages.js';

/** What went wrong, in terms a person can act on (API §15 status classes). */
export type ErrorKind =
	| 'offline'
	| 'unauthorized'
	| 'forbidden'
	| 'not_found'
	| 'conflict'
	| 'invalid'
	| 'rate_limited'
	| 'server'
	| 'unknown';

function browserOffline(): boolean {
	return globalThis.navigator?.onLine === false;
}

/**
 * Classifies a failed call by its HTTP status and code. Anything that is not an `ApiError`
 * (a raw exception, a string) is `unknown`: its text is never shown.
 */
export function errorKind(error: unknown): ErrorKind {
	if (browserOffline()) return 'offline';
	if (!isApiError(error)) return 'unknown';
	if (error.status === 0 || error.code === 'NETWORK_ERROR') return 'offline';
	if (error.status === 401) return 'unauthorized';
	if (error.status === 403) return 'forbidden';
	if (error.status === 404) return 'not_found';
	if (error.status === 409) return 'conflict';
	if (error.status === 400 || error.status === 422) return 'invalid';
	if (error.status === 429) return 'rate_limited';
	if (error.status >= 500) return 'server';
	return 'unknown';
}

export interface ErrorMessageOptions {
	/**
	 * The message for a failure that cannot be classified. It defaults to the page-load text of
	 * `ErrorState`; a failed action passes `m.state_error_action()` instead.
	 */
	fallback?: string;
}

/**
 * A humane message for a failed call. The server's `message` is developer text and is never
 * returned (TC-UX-106); features with their own codes keep their own `*ErrorMessage` helpers.
 */
export function errorMessage(error: unknown, options: ErrorMessageOptions = {}): string {
	switch (errorKind(error)) {
		case 'offline':
			return m.state_error_offline();
		case 'unauthorized':
			return m.state_error_unauthorized();
		case 'forbidden':
			return m.state_error_forbidden();
		case 'not_found':
			return m.state_error_not_found();
		case 'conflict':
			return m.state_error_conflict();
		case 'invalid':
			return m.state_error_invalid();
		case 'rate_limited': {
			const seconds = isApiError(error) ? error.retryAfter : null;
			return seconds === null
				? m.state_error_rate_limited_short()
				: m.state_error_rate_limited({ seconds });
		}
		case 'server':
			return m.state_error_server();
		default:
			return options.fallback ?? m.state_error_body();
	}
}
