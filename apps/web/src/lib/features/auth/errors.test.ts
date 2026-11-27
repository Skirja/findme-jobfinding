import { describe, expect, it } from 'vitest';
import { ApiError } from '#lib/api/errors.js';
import { m } from '#lib/paraglide/messages.js';
import {
	authErrorMessage,
	oauthErrorMessage,
	registerFieldMessage,
	serverFieldMessage
} from './errors';

const err = (code: string, retryAfter: number | null = null) =>
	new ApiError({ status: 400, code, message: 'server text', retryAfter });

// TC-AUTH-104, TC-AUTH-117 (web): Auth error codes become user messages.
describe('authErrorMessage', () => {
	it('maps every Auth code to its own message', () => {
		const codes = [
			'INVALID_CREDENTIALS',
			'ACCOUNT_UNAVAILABLE',
			'EMAIL_ALREADY_EXISTS',
			'PASSWORD_TOO_WEAK',
			'TOKEN_INVALID'
		];
		const msgs = codes.map((c) => authErrorMessage(err(c)));
		expect(new Set(msgs).size).toBe(codes.length);
		expect(msgs).not.toContain(authErrorMessage(err('OTHER')));
	});
	it('shows the Retry-After seconds', () => {
		expect(authErrorMessage(err('RATE_LIMITED', 42))).toContain('42');
		expect(authErrorMessage(err('RATE_LIMITED'))).not.toContain('{seconds}');
	});
	it('never echoes unknown errors', () => {
		expect(authErrorMessage(new Error('stack trace'))).not.toContain('stack');
	});
});

describe('oauthErrorMessage and serverFieldMessage', () => {
	it('knows the OAuth redirect codes only', () => {
		expect(oauthErrorMessage('oauth_state_invalid')).toBeTruthy();
		expect(oauthErrorMessage('age_confirmation_required')).toBeTruthy();
		expect(oauthErrorMessage('constructor')).toBeNull();
		expect(oauthErrorMessage(null)).toBeNull();
	});
	it('translates the wrong current password', () => {
		expect(serverFieldMessage('current_password', 'incorrect')).toBeTruthy();
		expect(serverFieldMessage('email', 'x')).toBeNull();
	});
});

// TC-UX-312 (U3, auth-comms-03): the field errors the server sends for registration (API §4.1,
// §1.4: schema codes such as `format`/`maxLength`, domain codes such as `too_weak`/`required`)
// are shown translated, never as the server's English text.
describe('TC-UX-312 registerFieldMessage', () => {
	it.each([
		['email', 'format', m.auth_v_email_invalid()],
		['email', 'required', m.auth_v_required()],
		['email', 'maxLength', m.auth_v_too_long()],
		['full_name', 'required', m.auth_v_required()],
		['full_name', 'minLength', m.auth_v_required()],
		['full_name', 'maxLength', m.auth_v_too_long()],
		['password', 'too_weak', m.auth_err_password_weak()],
		['password', 'too_long', m.auth_v_password_too_long()],
		['password', 'maxLength', m.auth_v_password_too_long()],
		['password', 'minLength', m.auth_v_password_too_short()],
		['role', 'not_allowed', m.auth_v_role_required()],
		['role', 'enum', m.auth_v_role_required()],
		['age_confirmed', 'required', m.auth_v_age_required()],
		['terms_accepted', 'required', m.auth_v_terms_required()]
	])('TC-UX-312 %s/%s is translated', (field, code, message) => {
		expect(registerFieldMessage(field, code)).toBe(message);
	});

	it('TC-UX-312 an unknown code still gets a translated message for its field', () => {
		expect(registerFieldMessage('email', 'pattern')).toBe(m.auth_v_email_invalid());
		expect(registerFieldMessage('full_name', 'weird')).toBe(m.auth_v_required());
	});

	it('TC-UX-312 a field the form does not have gets no field message', () => {
		expect(registerFieldMessage('', 'invalid')).toBeNull();
		expect(registerFieldMessage('nickname', 'required')).toBeNull();
	});
});

// TC-UX-312, TC-AUTH-113 (U7, auth-comms-03): `POST /auth/change-password` reports the new
// password under `new_password` (API §4.x, account_handlers passwordErr), with the same codes
// as registration; the form shows them translated, never the server's English text.
describe('TC-UX-312 change-password field errors', () => {
	it.each([
		['new_password', 'too_weak', m.auth_err_password_weak()],
		['new_password', 'too_long', m.auth_v_password_too_long()],
		['new_password', 'maxLength', m.auth_v_password_too_long()],
		['new_password', 'minLength', m.auth_v_password_too_short()],
		['current_password', 'incorrect', m.auth_err_current_password()],
		['current_password', 'required', m.auth_v_required()]
	])('TC-UX-312 %s/%s is translated', (field, code, message) => {
		expect(serverFieldMessage(field, code)).toBe(message);
	});
});
