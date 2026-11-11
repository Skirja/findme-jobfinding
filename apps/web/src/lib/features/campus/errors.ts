import { isApiError } from '#lib/api/errors.js';
import type { ErrorMessages } from '#lib/forms/submit.js';
import { m } from '#lib/paraglide/messages.js';
import { REASON_MAX, REASON_MIN, STUDENT_NUMBER_MAX, STUDENT_NUMBER_MIN } from './schemas';
import { EVIDENCE_MAX_MB, type EvidenceProblem } from './upload';

function rateLimited(retryAfter: number | null): string {
	return retryAfter === null
		? m.campus_err_rate_limited_short()
		: m.campus_err_rate_limited({ seconds: retryAfter });
}

/** A message for a failed affiliation request (FR-803). */
export function affiliationErrorMessage(err: unknown): string {
	if (!isApiError(err)) return m.campus_err_generic();
	switch (err.code) {
		case 'DUPLICATE_RESOURCE':
			return m.campus_err_duplicate();
		case 'LIMIT_REACHED':
			return m.campus_err_limit();
		case 'INVALID_FILE':
			return m.campus_err_evidence();
		case 'UPLOAD_NOT_FOUND':
			return m.campus_err_upload_expired();
		case 'ROLE_NOT_ALLOWED':
			return m.campus_err_role();
		case 'SERVICE_UNAVAILABLE':
			return m.campus_err_unavailable();
		case 'RATE_LIMITED':
			return rateLimited(err.retryAfter);
		case 'VALIDATION_FAILED':
			return m.campus_err_validation();
		default:
			return m.campus_err_generic();
	}
}

/** A message for a failed verify, reject or evidence download (FR-803). */
export function decisionErrorMessage(err: unknown): string {
	if (!isApiError(err)) return m.campus_err_generic();
	switch (err.code) {
		case 'INVALID_STATE':
			return m.campus_err_decided();
		case 'NOT_FOUND':
			return m.campus_err_not_found();
		case 'SERVICE_UNAVAILABLE':
			return m.campus_err_unavailable();
		case 'RATE_LIMITED':
			return rateLimited(err.retryAfter);
		case 'VALIDATION_FAILED':
			return m.campus_err_validation();
		default:
			return m.campus_err_generic();
	}
}

const FIELD_CODES: Record<string, () => string> = {
	required: m.campus_v_number_required,
	out_of_range: () =>
		m.campus_v_number_length({ min: STUDENT_NUMBER_MIN, max: STUDENT_NUMBER_MAX }),
	invalid_format: m.campus_v_number_format,
	not_found: m.campus_v_campus_not_found
};

/** How the affiliation form words server field errors. */
export const affiliationFormMessages: ErrorMessages = {
	field: (code, fallback) => FIELD_CODES[code]?.() ?? fallback,
	request: affiliationErrorMessage
};

const REASON_CODES: Record<string, () => string> = {
	required: m.campus_v_reason_required,
	out_of_range: () => m.campus_v_reason_length({ min: REASON_MIN, max: REASON_MAX })
};

/** How the reject form words server field errors. */
export const rejectFormMessages: ErrorMessages = {
	field: (code, fallback) => REASON_CODES[code]?.() ?? fallback,
	request: decisionErrorMessage
};

/** A message for a file refused before the upload. */
export function evidenceProblemMessage(p: EvidenceProblem): string {
	switch (p) {
		case 'type':
			return m.campus_evidence_bad_type();
		case 'size':
			return m.campus_evidence_too_big({ mb: EVIDENCE_MAX_MB });
		case 'empty':
			return m.campus_evidence_empty();
	}
}
