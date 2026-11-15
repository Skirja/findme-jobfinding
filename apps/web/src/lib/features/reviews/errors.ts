import { isApiError } from '#lib/api/errors.js';
import { m } from '#lib/paraglide/messages.js';
import type { Role, SessionStatus } from '#lib/session.svelte.js';
import { BODY_MAX, BODY_MIN, TITLE_MAX } from './schemas';
import type { ReviewBlock, ReviewerView } from './types';

/**
 * What the review area offers (ADR-0032 §7): the form to a seeker, a sign-in link to a
 * visitor, nothing to other roles (or while the session is still being restored).
 */
export function reviewerView(s: { status: SessionStatus; role: Role | null }): ReviewerView {
	if (s.status === 'anonymous') return 'sign_in';
	if (s.status === 'authenticated' && s.role === 'seeker') return 'form';
	return 'none';
}

/**
 * A refusal that replaces the form: `403 FORBIDDEN` (no offered application at the company,
 * ADR-0032 §1) or `409 DUPLICATE_RESOURCE` (already reviewed, §2). Null for anything else.
 */
export function reviewBlock(err: unknown): ReviewBlock | null {
	if (!isApiError(err)) return null;
	if (err.status === 403 && err.code === 'FORBIDDEN') return 'not_eligible';
	if (err.status === 409 && err.code === 'DUPLICATE_RESOURCE') return 'duplicate';
	return null;
}

export function reviewBlockMessage(b: ReviewBlock): string {
	return b === 'not_eligible' ? m.review_blocked_not_eligible() : m.review_blocked_duplicate();
}

/** A user-facing message of a failed review submit (API §15 codes). */
export function reviewErrorMessage(err: unknown): string {
	if (!isApiError(err)) return m.review_err_generic();
	switch (err.code) {
		case 'RATE_LIMITED':
			return err.retryAfter === null
				? m.review_err_rate_limited_short()
				: m.review_err_rate_limited({ seconds: err.retryAfter });
		case 'NOT_FOUND':
			return m.review_err_not_found();
		case 'VALIDATION_FAILED':
			return m.state_form_error();
		default:
			return m.review_err_generic();
	}
}

const LIMIT_CODES = new Set(['required', 'too_short', 'too_long', 'out_of_range', 'invalid']);

/**
 * Translates a server field error of the review form; an unknown field or code keeps the
 * server's message.
 */
export function reviewFieldMessage(field: string, code: string, fallback: string): string {
	if (!LIMIT_CODES.has(code)) return fallback;
	if (field === 'body') return m.review_v_body({ min: BODY_MIN, max: BODY_MAX });
	if (field === 'title') return m.review_v_title({ max: TITLE_MAX });
	if (field.startsWith('rating_')) return m.review_v_rating();
	return fallback;
}
