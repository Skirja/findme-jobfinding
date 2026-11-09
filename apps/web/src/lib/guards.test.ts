import { isHttpError, isRedirect } from '@sveltejs/kit';
import { describe, expect, it } from 'vitest';
import { loginHref, requireRoleFor } from './guards';
import { Session, type AuthGateway, type SessionUser } from './session.svelte';

/** A gateway with no session: refresh always answers 401. */
const anonymous: AuthGateway = {
	refresh: async () => null,
	me: async () => {
		throw new Error('no session');
	},
	logout: async () => undefined
};

function sessionAs(role: SessionUser['role']): Session {
	const gateway: AuthGateway = {
		refresh: async () => ({ accessToken: 'at' }),
		me: async () => ({ id: 'u1', email: 'u@example.test', role, email_verified: true }),
		logout: async () => undefined
	};
	return new Session(gateway);
}

async function outcome(p: Promise<unknown>): Promise<unknown> {
	try {
		await p;
		return 'allowed';
	} catch (e) {
		return e;
	}
}

describe('area guards', () => {
	it('lets the matching role through', async () => {
		const result = await outcome(
			requireRoleFor(sessionAs('employer'), new URL('http://x.test/employer'), ['employer'])
		);
		expect(result).toBe('allowed');
	});

	it('fails with 403 for a signed-in user with another role', async () => {
		const result = await outcome(
			requireRoleFor(sessionAs('seeker'), new URL('http://x.test/admin'), ['admin'])
		);
		expect(isHttpError(result, 403)).toBe(true);
	});

	it('redirects anonymous visitors to login with next, keeping the locale', async () => {
		const url = new URL('http://x.test/en/campus?tab=students');
		const result = await outcome(requireRoleFor(new Session(anonymous), url, ['campus']));
		expect(isRedirect(result)).toBe(true);
		expect(isRedirect(result) && result.status).toBe(307);
		expect(isRedirect(result) && result.location).toBe(loginHref(url));
		expect(loginHref(url)).toBe('/en/login?next=%2Fen%2Fcampus%3Ftab%3Dstudents');
	});

	it('builds an unprefixed login URL for Indonesian pages', () => {
		expect(loginHref(new URL('http://x.test/seeker'))).toBe('/login?next=%2Fseeker');
	});
});
