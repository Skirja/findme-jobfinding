import type { QueryClient } from '@tanstack/svelte-query';

/**
 * Query keys are not scoped by user (`['organization', 'me']`, `['profile', 'me']`…), so the
 * cache must not outlive the account it was filled for: on a shared device the next account
 * would first see the previous one's data. The returned function is fed the signed-in user id
 * (null when signed out) and clears the cache whenever it changes from a known value; the
 * first value only arms it, so the initial sign-in keeps queries made during bootstrap.
 */
export function accountCacheGuard(
	client: Pick<QueryClient, 'clear'>
): (userId: string | null) => void {
	let current: string | null | undefined;
	return (userId) => {
		if (current !== undefined && userId !== current) client.clear();
		current = userId;
	};
}
