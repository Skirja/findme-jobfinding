import { describe, expect, it, vi } from 'vitest';
import { accountCacheGuard } from './account-cache';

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
