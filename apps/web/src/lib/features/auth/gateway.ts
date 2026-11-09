import { createApiClient } from '#lib/api/client.js';
import { isApiError } from '#lib/api/errors.js';
import type { AuthGateway, SessionUser } from '#lib/session.svelte.js';

/**
 * The Auth calls of the session (API §4.3, §4.4, §4.12). Each call gets its own client whose
 * only token is the one passed in, so the bootstrap never waits on itself and never depends on
 * the session state it is building.
 */
export function createHttpGateway(
	options: { baseUrl?: string; fetch?: typeof fetch } = {}
): AuthGateway {
	const client = (token: string | null) =>
		createApiClient({
			...options,
			auth: { getAccessToken: () => token, refresh: async () => false }
		});

	return {
		async refresh() {
			try {
				const { data } = await client(null).POST('/auth/refresh');
				return data ? { accessToken: data.data.access_token } : null;
			} catch (err) {
				if (isApiError(err) && (err.status === 401 || err.status === 403)) return null;
				throw err;
			}
		},
		async me(accessToken) {
			const { data } = await client(accessToken).GET('/auth/me');
			if (!data) throw new Error('empty /auth/me response');
			const u = data.data;
			const user: SessionUser = {
				id: u.id,
				email: u.email,
				role: u.role,
				email_verified: u.email_verified
			};
			return user;
		},
		async logout(accessToken) {
			await client(accessToken).POST('/auth/logout');
		}
	};
}
