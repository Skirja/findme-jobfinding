import { isApiError } from '#lib/api/errors.js';
import { m } from '#lib/paraglide/messages.js';
import { IMAGE_MAX_BYTES, type ImageKind, type ImageProblem } from './upload';

/** A user-facing message for a failed organization call (API §15 codes). */
export function orgErrorMessage(err: unknown): string {
	if (!isApiError(err)) return m.org_err_generic();
	switch (err.code) {
		case 'INVALID_FILE':
			return m.org_err_invalid_file();
		case 'UPLOAD_NOT_FOUND':
			return m.org_err_upload_expired();
		case 'LIMIT_REACHED':
			return m.org_err_photo_limit();
		case 'DUPLICATE_RESOURCE':
			return m.org_err_already_member();
		case 'INVALID_STATE':
			return m.org_err_invalid_state();
		case 'INVITE_INVALID':
			return m.org_err_invite_invalid();
		case 'ORGANIZATION_NOT_FOUND':
			return m.org_err_no_organization();
		case 'NOT_FOUND':
			return m.org_err_not_found();
		case 'FORBIDDEN':
			return m.org_err_forbidden();
		case 'ROLE_NOT_ALLOWED':
			return m.org_err_role();
		case 'RATE_LIMITED':
			return err.retryAfter === null
				? m.state_error_rate_limited_short()
				: m.state_error_rate_limited({ seconds: err.retryAfter });
		case 'VALIDATION_FAILED':
			return m.state_form_error();
		default:
			return m.org_err_generic();
	}
}

const FIELD_CODES: Record<string, () => string> = {
	required: m.org_v_required,
	out_of_range: m.org_v_out_of_range,
	invalid_value: m.org_v_invalid,
	invalid_url: m.org_v_url
};

/** Translates a server field error code of the Job service. */
export function orgFieldMessage(code: string, fallback: string): string {
	return Object.hasOwn(FIELD_CODES, code) ? FIELD_CODES[code]() : fallback;
}

/** The message for an image rejected before upload. */
export function imageProblemMessage(kind: ImageKind, problem: ImageProblem): string {
	switch (problem) {
		case 'empty':
			return m.org_file_empty();
		case 'size':
			return m.org_file_size({ max: Math.round(IMAGE_MAX_BYTES[kind] / (1024 * 1024)) });
		default:
			return m.org_file_type();
	}
}
