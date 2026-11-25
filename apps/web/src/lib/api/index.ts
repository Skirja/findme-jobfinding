import { session } from '#lib/session.svelte.js';
import { createApiClient } from './client';

/** The app-wide typed API client. Always use this instead of `fetch` (AGENTS.md §4). */
export const api = createApiClient({
	auth: {
		getAccessToken: () => session.accessToken,
		refresh: () => session.refresh(),
		ready: () => session.ready(),
		readsAsGuest: () => session.readsAsGuest()
	}
});

export { ApiError, isApiError, type ValidationError } from './errors';
