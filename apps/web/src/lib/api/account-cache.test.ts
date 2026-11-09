import { describe, expect, it, vi } from 'vitest';
import { QueryClient, QueryObserver } from '@tanstack/svelte-query';
import { accountCacheGuard, forgetAccount } from './account-cache';

// TC-ORG-226 (web): cached organization and member data never outlives the account.
describe('accountCacheGuard', () => {
	it('clears on logout and on a different account, not on the first sign-in', () => {
		const clear = vi.fn();
		const seen = accountCacheGuard({ clear });
		seen(null);
		seen('a');
		expect(clear).toHaveBeenCalledTimes(1);
		seen('a');
		expect(clear).toHaveBeenCalledTimes(1);
		seen(null);
		expect(clear).toHaveBeenCalledTimes(2);
		seen('b');
		expect(clear).toHaveBeenCalledTimes(3);
	});
	it('arms on the first value without clearing', () => {
		const clear = vi.fn();
		const seen = accountCacheGuard({ clear });
		seen('a');
		expect(clear).not.toHaveBeenCalled();
		seen('b');
		expect(clear).toHaveBeenCalledTimes(1);
	});
});

// TC-NOTIF-902 (web): an account switch forgets the old data but keeps mounted observers
// (the header bell) attached, so they refetch for the new account at once.
describe('forgetAccount', () => {
	it('drops inactive queries, resets and refetches active ones', async () => {
		const client = new QueryClient();
		client.setQueryData(['inactive'], 'old-inactive');
		let calls = 0;
		const observer = new QueryObserver(client, {
			queryKey: ['active'],
			queryFn: async () => `fresh-${++calls}`
		});
		const unsubscribe = observer.subscribe(() => {});
		await vi.waitFor(() => expect(observer.getCurrentResult().data).toBe('fresh-1'));

		forgetAccount(client, true);
		expect(client.getQueryData(['inactive'])).toBeUndefined();
		await vi.waitFor(() => expect(observer.getCurrentResult().data).toBe('fresh-2'));
		expect(client.getQueryCache().find({ queryKey: ['active'] })).toBeDefined();
		unsubscribe();
	});
	it('clears everything without refetching when signed out', async () => {
		const client = new QueryClient();
		const queryFn = vi.fn(async () => 'data');
		const observer = new QueryObserver(client, { queryKey: ['active'], queryFn });
		const unsubscribe = observer.subscribe(() => {});
		await vi.waitFor(() => expect(queryFn).toHaveBeenCalledTimes(1));
		forgetAccount(client, false);
		expect(client.getQueryCache().getAll()).toHaveLength(0);
		await new Promise((r) => setTimeout(r, 20));
		expect(queryFn).toHaveBeenCalledTimes(1);
		unsubscribe();
	});
});
