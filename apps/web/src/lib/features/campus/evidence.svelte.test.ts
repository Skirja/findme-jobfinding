import { focusManager, QueryObserver, type QueryObserverOptions } from '@tanstack/svelte-query';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { createQueryClient } from '#lib/api/query.js';

// TC-UX-601 (U6, design doc §B.13): the evidence of the open student is a presigned URL that
// lives 5 minutes. It is fetched again before it expires, and a tab that was in the background
// past that lifetime fetches it again as soon as it is back, instead of showing an expired URL
// until the next interval tick.

const fx = vi.hoisted(() => ({ calls: 0 }));

vi.mock('#lib/api/index.js', () => ({
	api: {
		GET: vi.fn(async () => {
			fx.calls += 1;
			return { data: { data: { url: `https://s3.test/ktm-${fx.calls}`, expires_at: '' } } };
		})
	}
}));
// The options the page hands to TanStack, observed here without a component.
vi.mock('@tanstack/svelte-query', async (importOriginal) => ({
	...(await importOriginal<object>()),
	createQuery: (options: () => unknown) => options()
}));

const { createEvidenceQuery } = await import('./queries');

const MINUTE = 60_000;

describe('TC-UX-601 evidence URL refresh', () => {
	beforeEach(() => {
		vi.useFakeTimers();
		fx.calls = 0;
		focusManager.setFocused(true);
	});
	afterEach(() => {
		focusManager.setFocused(undefined);
		vi.useRealTimers();
	});

	function observe() {
		const client = createQueryClient();
		// Like QueryClientProvider: a mounted client follows the tab's focus.
		client.mount();
		const options = createEvidenceQuery(() => 'aff-1') as unknown as QueryObserverOptions;
		const observer = new QueryObserver(client, options);
		const unsubscribe = observer.subscribe(() => {});
		const stop = () => {
			unsubscribe();
			client.unmount();
		};
		return { observer, stop };
	}

	it('fetches the URL again before it expires while the tab is shown', async () => {
		const { stop } = observe();
		await vi.advanceTimersByTimeAsync(0);
		expect(fx.calls).toBe(1);
		await vi.advanceTimersByTimeAsync(4 * MINUTE + 1);
		expect(fx.calls).toBe(2);
		stop();
	});

	it('fetches a new URL as soon as a tab hidden past its lifetime is shown again', async () => {
		const { observer, stop } = observe();
		await vi.advanceTimersByTimeAsync(0);
		expect(fx.calls).toBe(1);

		focusManager.setFocused(false);
		await vi.advanceTimersByTimeAsync(6 * MINUTE);
		focusManager.setFocused(true);
		await vi.advanceTimersByTimeAsync(0);

		expect(fx.calls).toBe(2);
		expect(observer.getCurrentResult().data).toEqual({
			url: 'https://s3.test/ktm-2',
			expires_at: ''
		});
		stop();
	});
});
