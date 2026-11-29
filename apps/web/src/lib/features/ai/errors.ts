import { isApiError } from '#lib/api/errors.js';
import type { ErrorMessages } from '#lib/forms/submit.js';
import { m } from '#lib/paraglide/messages.js';
import { ROLE_MAX, ROLE_MIN } from './schemas';

/** A message for a failed AI call (ADR-0024 §3). */
export function aiErrorMessage(err: unknown): string {
	if (!isApiError(err)) return m.ai_err_generic();
	switch (err.code) {
		case 'SERVICE_UNAVAILABLE':
			return err.retryAfter === null
				? m.ai_err_busy_short()
				: m.ai_err_busy({ seconds: err.retryAfter });
		case 'AI_SERVICE_ERROR':
			return m.ai_err_provider();
		case 'RATE_LIMITED':
			return err.retryAfter === null
				? m.state_error_rate_limited_short()
				: m.state_error_rate_limited({ seconds: err.retryAfter });
		case 'NOT_FOUND':
			return m.ai_err_resume_gone();
		case 'ROLE_NOT_ALLOWED':
			return m.ai_err_role();
		case 'VALIDATION_FAILED':
			return err.errors.some((e) => e.code === 'unreadable')
				? m.ai_err_unreadable()
				: m.ai_err_generic();
		case 'NETWORK_ERROR':
			return m.ai_err_network();
		default:
			return m.ai_err_generic();
	}
}

const ROLE_CODES: Record<string, () => string> = {
	required: m.ai_v_role_required,
	too_short: () => m.ai_v_role_short({ min: ROLE_MIN }),
	too_long: () => m.ai_v_role_long({ max: ROLE_MAX }),
	invalid: m.ai_v_role_invalid,
	// Codes of the OpenAPI request validator (the schema keyword that failed).
	minLength: m.ai_v_role_required,
	maxLength: () => m.ai_v_role_long({ max: ROLE_MAX })
};

/** How the career guide form words server errors. */
export const careerFormMessages: ErrorMessages = {
	field: (code, fallback) => ROLE_CODES[code]?.() ?? fallback,
	request: aiErrorMessage
};

/** How the analyzer form words server errors; an unreadable file is a form-level message. */
export const analyzeFormMessages: ErrorMessages = {
	field: (code, fallback) => (code === 'unreadable' ? m.ai_err_unreadable() : fallback),
	request: aiErrorMessage
};
