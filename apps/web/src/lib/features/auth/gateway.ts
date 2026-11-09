import { createApiClient } from '#lib/api/client.js';
import { isApiError } from '#lib/api/errors.js';
import type { AuthGateway, SessionUser } from '#lib/session.svelte.js';

/**
 * The Auth calls of the session (API §4.3, §4.4, §4.12). They use their own clients whose only
 * token is the one passed in, so the bootstrap never waits on itself and never depends on the
 * session state it is building.
 */
export function createHttpGateway(
	options: { baseUrl?: string; fetch?: typeof fetch; retryDelayMs?: number } = {}
): AuthGateway {
	const { retryDelayMs = 300, ...clientOptions } = options;
	const client = (token: string | null) =>
		createApiClient({
			...clientOptions,
			auth: { getAccessToken: () => token, refresh: async () => false }
		});
	// Refresh runs on every page load and token expiry, so its client is built once.
	const anonymous = client(null);

	return {
		async refresh() {
			for (let attempt = 0; ; attempt++) {
				try {
					const { data } = await anonymous.POST('/auth/refresh');
					return data ? { accessToken: data.data.access_token } : null;
				} catch (err) {
					if (isApiError(err) && (err.status === 401 || err.status === 403)) return null;
					// Another tab rotated the cookie a moment ago (API §4.3); its response carries the
					// successor cookie, so retry shortly instead of treating it as a logout.
					if (isApiError(err) && err.code === 'REFRESH_IN_PROGRESS' && attempt < 3) {
						await new Promise((resolve) => setTimeout(resolve, retryDelayMs));
						continue;
					}
					throw err;
				}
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
