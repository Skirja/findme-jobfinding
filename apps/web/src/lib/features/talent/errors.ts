import type { SuperValidated } from 'sveltekit-superforms';
import { isApiError } from '#lib/api/errors.js';
import { submitError as showSubmitError } from '#lib/forms/submit.js';
import { m } from '#lib/paraglide/messages.js';
import { MESSAGE_MAX } from './schemas';

function rateLimited(retryAfter: number | null): string {
	return retryAfter === null
		? m.state_error_rate_limited_short()
		: m.state_error_rate_limited({ seconds: retryAfter });
}

/** Whether a talent call failed because the company's plan has no talent pool (FR-363). */
export function isNoTalentPlan(err: unknown): boolean {
	return isApiError(err) && err.status === 403 && err.code === 'FORBIDDEN';
}

/** Whether the caller's role cannot use the talent pool. */
export function isRoleRefused(err: unknown): boolean {
	return isApiError(err) && err.code === 'ROLE_NOT_ALLOWED';
}

/** A user-facing message of a failed talent or invitation call. */
export function talentErrorMessage(err: unknown): string {
	if (!isApiError(err)) return m.talent_err_generic();
	switch (err.code) {
		case 'FORBIDDEN':
			return m.talent_upsell_title();
		case 'ROLE_NOT_ALLOWED':
			return m.state_forbidden_body();
		case 'NOT_FOUND':
			return m.talent_err_candidate_gone();
		case 'INVALID_STATE':
			return m.talent_err_invalid_state();
		case 'RATE_LIMITED':
			return rateLimited(err.retryAfter);
		case 'SERVICE_UNAVAILABLE':
			return m.talent_err_unavailable();
		case 'VALIDATION_FAILED':
			return m.state_form_error();
		default:
			return m.talent_err_generic();
	}
}

const FIELD_CODES: Record<string, () => string> = {
	not_found: m.talent_err_job_not_found,
	not_open: m.talent_err_job_not_open,
	not_eligible: m.talent_err_job_not_eligible,
	out_of_range: () => m.talent_v_message_long({ max: MESSAGE_MAX }),
	required: m.talent_v_job_required
};

/** Translates a server field error code of the invite form. */
export function inviteFieldMessage(code: string, fallback: string): string {
	return Object.hasOwn(FIELD_CODES, code) ? FIELD_CODES[code]() : fallback;
}

/** Shows a failed invitation on the superform (see `#lib/forms/submit`). */
export function submitError<T extends Record<string, unknown>>(
	form: SuperValidated<T>,
	err: unknown
): string | null {
	return showSubmitError(form, err, { field: inviteFieldMessage, request: talentErrorMessage });
}
