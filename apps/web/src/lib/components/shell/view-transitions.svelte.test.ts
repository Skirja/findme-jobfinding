import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { OnNavigate } from '$app/navigation';

// TC-UX-207 (U2, UI-19, TDD §7.8): page transitions are same-document View Transitions started
// from onNavigate. None runs on the first load, under prefers-reduced-motion, without the API,
// or when only the query or hash of the same page changes; input during one skips it.

const kit = vi.hoisted(() => ({ callbacks: [] as ((n: OnNavigate) => unknown)[] }));

vi.mock('$app/navigation', () => ({
	onNavigate: (callback: (n: OnNavigate) => unknown) => {
		kit.callbacks.push(callback);
	}
}));

const { setupViewTransitions, PAGE_TRANSITION_MS } = await import('./view-transitions');

type FakeTransition = {
	finished: Promise<void>;
	ready: Promise<void>;
	updateCallbackDone: Promise<void>;
	skipTransition: ReturnType<typeof vi.fn>;
};

let started: FakeTransition[];
let finish: () => void;
let reduced: boolean;

function navigation(
	from: string | null,
	to: string,
	type: OnNavigate['type'] = 'link'
): OnNavigate {
	const target = (href: string) => ({
		url: new URL(href, 'http://localhost'),
		params: {},
		route: { id: new URL(href, 'http://localhost').pathname }
	});
	return {
		from: from === null ? null : target(from),
		to: target(to),
		type,
		willUnload: false,
		delta: undefined,
		complete: Promise.resolve()
	} as unknown as OnNavigate;
}

function navigate(n: OnNavigate): unknown {
	const callback = kit.callbacks.at(-1);
	if (!callback) throw new Error('setupViewTransitions registered no onNavigate callback');
	return callback(n);
}

beforeEach(() => {
	kit.callbacks.length = 0;
	started = [];
	reduced = false;
	let resolveFinished!: () => void;
	const finished = new Promise<void>((resolve) => (resolveFinished = resolve));
	finish = resolveFinished;
	Object.defineProperty(document, 'startViewTransition', {
		configurable: true,
		writable: true,
		value: vi.fn((update: () => Promise<void> | void) => {
			const done = Promise.resolve().then(update);
			const transition: FakeTransition = {
				finished,
				ready: done,
				updateCallbackDone: done,
				skipTransition: vi.fn()
			};
			started.push(transition);
			return transition;
		})
	});
	vi.spyOn(window, 'matchMedia').mockImplementation(
		(query: string) =>
			({
				matches: /prefers-reduced-motion:\s*reduce/.test(query) ? reduced : false,
				media: query,
				addEventListener: () => {},
				removeEventListener: () => {}
			}) as unknown as MediaQueryList
	);
	setupViewTransitions();
});

afterEach(() => {
	finish();
	// Drop the own stub so the native prototype method (if any) shows through again.
	delete (document as { startViewTransition?: unknown }).startViewTransition;
	vi.restoreAllMocks();
});

describe('TC-UX-207 setupViewTransitions', () => {
	it('TC-UX-207 a page transition lasts at most 250 ms', () => {
		expect(PAGE_TRANSITION_MS).toBeLessThanOrEqual(250);
	});

	it('TC-UX-207 runs a view transition between two pages and waits for the DOM update', async () => {
		const result = navigate(navigation('/seeker', '/seeker/applications'));
		expect(result).toBeInstanceOf(Promise);
		await result;
		expect(started).toHaveLength(1);
		await started[0].updateCallbackDone;
	});

	it('TC-UX-207 skips the first load (no previous page)', () => {
		expect(navigate(navigation(null, '/jobs'))).toBeUndefined();
		expect(started).toHaveLength(0);
	});

	it('TC-UX-207 skips under prefers-reduced-motion', () => {
		reduced = true;
		expect(navigate(navigation('/seeker', '/jobs'))).toBeUndefined();
		expect(started).toHaveLength(0);
	});

	it('TC-UX-207 skips when the browser has no View Transition API', () => {
		Object.defineProperty(document, 'startViewTransition', {
			configurable: true,
			writable: true,
			value: undefined
		});
		expect(navigate(navigation('/seeker', '/jobs'))).toBeUndefined();
	});

	it('TC-UX-207 skips a query or hash change on the same page', () => {
		expect(navigate(navigation('/jobs?q=go', '/jobs?q=go&page=2'))).toBeUndefined();
		expect(navigate(navigation('/jobs', '/jobs?selected=abc'))).toBeUndefined();
		expect(navigate(navigation('/help', '/help#faq'))).toBeUndefined();
		expect(started).toHaveLength(0);
	});

	it('TC-UX-207 still transitions between two pages of the same route', async () => {
		await navigate(navigation('/jobs/frontend-intern', '/jobs/backend-intern'));
		expect(started).toHaveLength(1);
	});

	it('TC-UX-207 a key press or pointer press during the transition skips it', async () => {
		await navigate(navigation('/seeker', '/jobs'));
		expect(started).toHaveLength(1);
		document.dispatchEvent(new KeyboardEvent('keydown', { key: 'a' }));
		expect(started[0].skipTransition).toHaveBeenCalledTimes(1);

		await navigate(navigation('/jobs', '/seeker'));
		document.dispatchEvent(new PointerEvent('pointerdown'));
		expect(started[1].skipTransition).toHaveBeenCalledTimes(1);
	});

	it('TC-UX-207 stops listening for input once the transition has finished', async () => {
		await navigate(navigation('/seeker', '/jobs'));
		finish();
		await started[0].finished;
		await Promise.resolve();
		document.dispatchEvent(new KeyboardEvent('keydown', { key: 'a' }));
		expect(started[0].skipTransition).not.toHaveBeenCalled();
	});
});
