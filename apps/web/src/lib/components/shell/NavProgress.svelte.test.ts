import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { flushSync } from 'svelte';
import { cdp } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { m } from '#lib/paraglide/messages.js';
import '../../../routes/layout.css';
import { fakeNavigating } from './nav-progress.testing.svelte';

// TC-UX-207 (U2, T13, §B.2 "Global"): the navigation progress indicator under the top bar
// appears only once a navigation has lasted 150 ms, is a labelled progressbar, and leaves as
// soon as the navigation ends.

vi.mock('$app/state', async () => {
	const fixture = await import('./nav-progress.testing.svelte');
	return { navigating: fixture.fakeNavigating };
});

const { default: NavProgress } = await import('./NavProgress.svelte');

function startNavigation() {
	fakeNavigating.from = { url: new URL('http://localhost/seeker') };
	fakeNavigating.to = { url: new URL('http://localhost/jobs') };
	fakeNavigating.type = 'link';
	flushSync();
}

function endNavigation() {
	fakeNavigating.from = null;
	fakeNavigating.to = null;
	fakeNavigating.type = null;
	flushSync();
}

function bar() {
	return document.querySelector('[role="progressbar"]');
}

beforeEach(() => {
	vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
	endNavigation();
});

afterEach(() => {
	endNavigation();
	vi.useRealTimers();
});

describe('TC-UX-207 NavProgress', () => {
	it('TC-UX-207 stays hidden while nothing is navigating', () => {
		render(NavProgress);
		vi.advanceTimersByTime(1000);
		flushSync();
		expect(bar()).toBeNull();
	});

	it('TC-UX-207 stays hidden for the first 149 ms of a navigation', () => {
		render(NavProgress);
		startNavigation();
		vi.advanceTimersByTime(149);
		flushSync();
		expect(bar()).toBeNull();
	});

	it('TC-UX-207 shows a labelled progressbar after 150 ms', () => {
		render(NavProgress);
		startNavigation();
		vi.advanceTimersByTime(150);
		flushSync();
		const progress = bar();
		expect(progress).not.toBeNull();
		expect(progress?.getAttribute('aria-label')).toBe(m.shell_loading_page());
	});

	it('TC-UX-207 a navigation that ends before 150 ms never shows it', () => {
		render(NavProgress);
		startNavigation();
		vi.advanceTimersByTime(100);
		endNavigation();
		vi.advanceTimersByTime(500);
		flushSync();
		expect(bar()).toBeNull();
	});

	it('TC-UX-207 hides as soon as the navigation ends', () => {
		render(NavProgress);
		startNavigation();
		vi.advanceTimersByTime(200);
		flushSync();
		expect(bar()).not.toBeNull();
		endNavigation();
		expect(bar()).toBeNull();
	});

	it('TC-UX-207 the wavy indicator moves only with transform and falls back to a plain bar', () => {
		render(NavProgress);
		startNavigation();
		vi.advanceTimersByTime(150);
		flushSync();
		const progress = bar() as HTMLElement;
		expect(progress.querySelector('svg')).not.toBeNull();
		expect(progress.getBoundingClientRect().height).toBe(4);
		for (const animation of progress.getAnimations({ subtree: true })) {
			const keyframes = (animation.effect as KeyframeEffect).getKeyframes();
			for (const frame of keyframes) {
				const animated = Object.keys(frame).filter(
					(k) => !['offset', 'computedOffset', 'easing', 'composite'].includes(k)
				);
				expect(animated.every((k) => k === 'transform' || k === 'opacity')).toBe(true);
			}
		}
	});
});

describe('TC-UX-207 NavProgress under reduced motion', () => {
	const media = (value: string) =>
		cdp().send('Emulation.setEmulatedMedia', {
			features: [{ name: 'prefers-reduced-motion', value }]
		});

	afterEach(async () => {
		await media('');
	});

	it('TC-UX-207 the bar pulses its opacity instead of sitting full and still', async () => {
		await media('reduce');
		expect(window.matchMedia('(prefers-reduced-motion: reduce)').matches).toBe(true);
		render(NavProgress);
		startNavigation();
		vi.advanceTimersByTime(150);
		flushSync();
		const progress = bar() as HTMLElement;
		const running = progress
			.getAnimations({ subtree: true })
			.filter((a) => (a.effect as KeyframeEffect).target?.checkVisibility());
		expect(running.length, 'no animation runs on the visible bar').toBeGreaterThan(0);
		for (const animation of running) {
			const frames = (animation.effect as KeyframeEffect).getKeyframes();
			const animated = new Set(
				frames.flatMap((f) =>
					Object.keys(f).filter(
						(k) => !['offset', 'computedOffset', 'easing', 'composite'].includes(k)
					)
				)
			);
			expect([...animated]).toEqual(['opacity']);
		}
	});
});
