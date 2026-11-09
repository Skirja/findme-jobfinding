import { isApiError } from '#lib/api/errors.js';
import { m } from '#lib/paraglide/messages.js';

/** A user-facing message for a failed User call (API §15 codes). */
export function profileErrorMessage(err: unknown): string {
	if (!isApiError(err)) return m.profile_err_generic();
	switch (err.code) {
		case 'INVALID_FILE':
			return m.profile_err_invalid_file();
		case 'UPLOAD_NOT_FOUND':
			return m.profile_err_upload_expired();
		case 'LIMIT_REACHED':
			return m.profile_err_limit();
		case 'DUPLICATE_RESOURCE':
			return m.profile_err_duplicate();
		case 'PARSE_NOT_RETRYABLE':
			return m.profile_err_not_retryable();
		case 'NOT_FOUND':
			return m.profile_err_not_found();
		case 'ROLE_NOT_ALLOWED':
			return m.state_forbidden_body();
		case 'RATE_LIMITED':
			return err.retryAfter === null
				? m.profile_err_rate_limited_short()
				: m.profile_err_rate_limited({ seconds: err.retryAfter });
		case 'VALIDATION_FAILED':
			return m.state_form_error();
		default:
			return m.profile_err_generic();
	}
}

const FIELD_CODES: Record<string, () => string> = {
	required: m.profile_v_required,
	date_range: m.profile_v_end_date,
	must_be_null: m.profile_v_end_date,
	out_of_range: m.profile_v_out_of_range,
	invalid_format: m.profile_v_invalid,
	invalid_value: m.profile_v_invalid,
	invalid_url: m.profile_v_url,
	salary_range: m.profile_v_salary_range,
	not_found: m.profile_v_invalid
};

/** Translates a server field error code (domain codes of the User service). */
export function fieldMessage(code: string, fallback: string): string {
	return Object.hasOwn(FIELD_CODES, code) ? FIELD_CODES[code]() : fallback;
}

/** Safe resume parse failure codes (ERD §5.7) to a message. */
export function parseErrorMessage(code: string | null): string {
	switch (code) {
		case 'NO_TEXT':
			return m.profile_resume_err_no_text();
		case 'UNREADABLE':
			return m.profile_resume_err_unreadable();
		case 'STORAGE_UNAVAILABLE':
			return m.profile_resume_err_storage();
		case 'TIMEOUT':
			return m.profile_resume_err_timeout();
		default:
			return m.profile_resume_err_generic();
	}
}
