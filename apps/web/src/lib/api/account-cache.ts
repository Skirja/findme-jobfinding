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

/**
 * Forgets every cached result of the previous account. Signed out, the whole cache is cleared:
 * nothing may refetch without a session. Signed in to another account, mounted observers stay
 * attached: `QueryClient.clear()` would destroy active queries too, silently cancelling their
 * fetch and leaving a component that stays mounted across the switch (the header's
 * notification bell) on a removed query until its next poll. So inactive queries and
 * mutations are dropped, and active ones are reset to their initial state (the old data is
 * gone) and refetched for the new account.
 */
export function forgetAccount(
	client: Pick<QueryClient, 'clear' | 'removeQueries' | 'resetQueries' | 'getMutationCache'>,
	signedIn: boolean
): void {
	if (!signedIn) {
		client.clear();
		return;
	}
	client.getMutationCache().clear();
	client.removeQueries({ type: 'inactive' });
	void client.resetQueries({ type: 'active' });
}
