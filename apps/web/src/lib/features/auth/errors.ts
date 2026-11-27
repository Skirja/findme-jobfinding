import { isApiError } from '#lib/api/errors.js';
import { m } from '#lib/paraglide/messages.js';

/** A user-facing message for a failed Auth call (API §15 codes). */
export function authErrorMessage(err: unknown): string {
	if (!isApiError(err)) return m.auth_err_generic();
	switch (err.code) {
		case 'INVALID_CREDENTIALS':
			return m.auth_err_invalid_credentials();
		case 'ACCOUNT_UNAVAILABLE':
			return m.auth_err_account_unavailable();
		case 'EMAIL_ALREADY_EXISTS':
			return m.auth_err_email_exists();
		case 'PASSWORD_TOO_WEAK':
			return m.auth_err_password_weak();
		case 'TOKEN_INVALID':
			return m.auth_err_token_invalid();
		case 'RATE_LIMITED':
			return err.retryAfter === null
				? m.auth_err_rate_limited_short()
				: m.auth_err_rate_limited({ seconds: err.retryAfter });
		default:
			return m.auth_err_generic();
	}
}

/**
 * Field errors of `POST /auth/change-password` (API §4, auth-comms-03), translated: the service
 * reports `current_password`/`incorrect` and the new password under `new_password` with the
 * registration codes (`too_weak`, `too_long`, or the schema's `minLength`/`maxLength`).
 */
export function serverFieldMessage(field: string, code: string): string | null {
	if (field === 'current_password') {
		if (code === 'incorrect') return m.auth_err_current_password();
		if (code === 'required') return m.auth_v_required();
		return null;
	}
	if (field === 'new_password' || field === 'password')
		return registerFieldMessage('password', code);
	return null;
}

/**
 * The field errors of `POST /auth/register` (API §4.1, §1.4), translated (auth-comms-03): the
 * schema check sends codes such as `format`, `minLength` or `maxLength`, the service `required`,
 * `too_weak`, `too_long` or `not_allowed`. An unknown code still gets its field's message; a
 * field the form does not have gets none (the caller shows the form-level message instead).
 */
export function registerFieldMessage(field: string, code: string): string | null {
	switch (field) {
		case 'email':
			if (code === 'required') return m.auth_v_required();
			if (code === 'maxLength') return m.auth_v_too_long();
			return m.auth_v_email_invalid();
		case 'full_name':
			return code === 'maxLength' ? m.auth_v_too_long() : m.auth_v_required();
		case 'password':
			if (code === 'too_long' || code === 'maxLength') return m.auth_v_password_too_long();
			if (code === 'minLength') return m.auth_v_password_too_short();
			return m.auth_err_password_weak();
		case 'role':
			return m.auth_v_role_required();
		case 'age_confirmed':
			return m.auth_v_age_required();
		case 'terms_accepted':
			return m.auth_v_terms_required();
		default:
			return null;
	}
}

const OAUTH_ERRORS: Record<string, () => string> = {
	oauth_invalid_request: m.auth_oauth_err_oauth_invalid_request,
	oauth_state_invalid: m.auth_oauth_err_oauth_state_invalid,
	oauth_denied: m.auth_oauth_err_oauth_denied,
	oauth_provider_error: m.auth_oauth_err_oauth_provider_error,
	account_unavailable: m.auth_oauth_err_account_unavailable,
	age_confirmation_required: m.auth_oauth_err_age_confirmation_required
};

/** The message for `/login?error=<code>` (API §4.10); unknown codes show nothing. */
export function oauthErrorMessage(code: string | null): string | null {
	if (!code || !Object.hasOwn(OAUTH_ERRORS, code)) return null;
	return OAUTH_ERRORS[code]();
}
