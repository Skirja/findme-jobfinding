import { describe, expect, it } from 'vitest';
import { ApiError } from '#lib/api/errors.js';
import { authErrorMessage, oauthErrorMessage, serverFieldMessage } from './errors';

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
