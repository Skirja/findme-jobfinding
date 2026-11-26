import { flushSync } from 'svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { DEGRADED_AFTER_MS, degraded } from './connection.svelte';

// auth-comms-06, FR-405 (TC-CHAT-405): the "Mode cadangan" state appears once the live
// connection has been down for DEGRADED_AFTER_MS, even while the socket keeps retrying.
describe('degraded', () => {
	beforeEach(() => vi.useFakeTimers());
	afterEach(() => vi.useRealTimers());

	it('turns on after the delay while the socket flips between connecting and closed', () => {
		const socket = $state({ state: 'connecting' as 'connecting' | 'closed' | 'open' });
		let down: { readonly current: boolean } = { current: false };
		const stop = $effect.root(() => {
			down = degraded(() => socket.state === 'open');
		});
		flushSync();
		for (let t = 0; t < DEGRADED_AFTER_MS; t += 250) {
			socket.state = socket.state === 'connecting' ? 'closed' : 'connecting';
			flushSync();
			vi.advanceTimersByTime(250);
		}
		flushSync();
		expect(down.current).toBe(true);
		stop();
	});

	it('stays off while the connection is live and clears once it is back', () => {
		const socket = $state({ state: 'open' as 'connecting' | 'closed' | 'open' });
		let down: { readonly current: boolean } = { current: false };
		const stop = $effect.root(() => {
			down = degraded(() => socket.state === 'open');
		});
		flushSync();
		vi.advanceTimersByTime(DEGRADED_AFTER_MS * 2);
		expect(down.current).toBe(false);

		socket.state = 'closed';
		flushSync();
		vi.advanceTimersByTime(DEGRADED_AFTER_MS - 1);
		expect(down.current).toBe(false);
		vi.advanceTimersByTime(1);
		flushSync();
		expect(down.current).toBe(true);

		socket.state = 'open';
		flushSync();
		expect(down.current).toBe(false);
		stop();
	});
});
