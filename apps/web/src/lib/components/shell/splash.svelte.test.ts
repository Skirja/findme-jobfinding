import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import splashScript from '../../../../static/splash.js?raw';
import { SESSION_HINT_KEY } from '#lib/session.svelte.js';
import { SPLASH_DELAY_MS, SPLASH_FADE_MS, SPLASH_MIN_SHOWN_MS, hideSplash } from './splash';

// TC-UX-207 (U2, T13, §Z P0-6): the cold-load splash lives outside the app (static/splash.css
// and static/splash.js, no inline code under the CSP). It shows only on the SPA fallback,
// never over prerendered content, and the app removes it on mount with a fade of at most 200 ms.

let container: HTMLDivElement;
let splash: HTMLDivElement;

/** The body markup of app.html: the app container, then the splash. */
function mountDocument(prerendered: boolean) {
	container = document.createElement('div');
	container.style.display = 'contents';
	const start = document.createElement('script');
	start.type = 'text/plain';
	container.appendChild(start);
	if (prerendered) {
		const main = document.createElement('main');
		main.id = 'main';
		main.textContent = 'Mulai kariermu dari magang pertama';
		container.prepend(main);
	}
	splash = document.createElement('div');
	splash.id = 'splash';
	splash.className = 'splash';
	splash.setAttribute('aria-hidden', 'true');
	document.body.append(container, splash);
}

function runSplashScript() {
	// The same file app.html loads with `defer`; evaluated here against the test document.
	new Function(splashScript)();
}

let reduced = false;

beforeEach(() => {
	reduced = false;
	vi.spyOn(window, 'matchMedia').mockImplementation(
		(query: string) =>
			({
				matches: /prefers-reduced-motion:\s*reduce/.test(query) ? reduced : false,
				media: query,
				addEventListener: () => {},
				removeEventListener: () => {}
			}) as unknown as MediaQueryList
	);
});

afterEach(() => {
	container?.remove();
	document.getElementById('splash')?.remove();
	vi.restoreAllMocks();
	window.localStorage.removeItem(SESSION_HINT_KEY);
});

describe('TC-UX-207 splash', () => {
	it('TC-UX-207 static/splash.js shows the splash on the SPA fallback', () => {
		mountDocument(false);
		runSplashScript();
		expect(document.getElementById('splash')?.dataset.state).toBe('on');
	});

	it('TC-UX-207 static/splash.js removes the splash when prerendered content exists', () => {
		mountDocument(true);
		runSplashScript();
		expect(document.getElementById('splash')).toBeNull();
	});

	it('TC-UX-207 hideSplash fades the splash out within 200 ms and removes it', async () => {
		expect(SPLASH_FADE_MS).toBeLessThanOrEqual(200);
		mountDocument(false);
		runSplashScript();
		const started = performance.now();
		hideSplash();
		expect(splash.dataset.state).toBe('leaving');
		await expect.poll(() => document.getElementById('splash'), { timeout: 1000 }).toBeNull();
		expect(performance.now() - started).toBeLessThan(SPLASH_FADE_MS + 150);
	});

	it('TC-UX-207 hideSplash removes a splash that was never shown at once', () => {
		mountDocument(false);
		hideSplash();
		expect(document.getElementById('splash')).toBeNull();
	});

	it('TC-UX-207 hideSplash removes the splash at once under reduced motion', () => {
		reduced = true;
		mountDocument(false);
		runSplashScript();
		hideSplash();
		expect(document.getElementById('splash')).toBeNull();
	});

	it('TC-UX-207 hideSplash is safe when there is no splash', () => {
		expect(() => hideSplash()).not.toThrow();
		expect(document.getElementById('splash')).toBeNull();
	});
});

// TC-UX-203 (U3, UI-26, ADR-0037 decision 1 and Amendment U3): on a browser with the session
// hint the shell holds its frame behind the splash, so the splash must cover it from the first
// paint. static/splash.js marks that browser and splash.css drops the 1 s wait for it.
describe('TC-UX-203 splash on a browser with the session hint', () => {
	it('TC-UX-203 static/splash.js marks the splash of a hinted browser', () => {
		window.localStorage.setItem(SESSION_HINT_KEY, '1');
		mountDocument(false);
		runSplashScript();
		expect(splash.dataset.state).toBe('on');
		expect(splash.hasAttribute('data-hint')).toBe(true);
	});

	it('TC-UX-203 a browser without the hint gets the delayed splash', () => {
		mountDocument(false);
		runSplashScript();
		expect(splash.dataset.state).toBe('on');
		expect(splash.hasAttribute('data-hint')).toBe(false);
	});

	it('TC-UX-203 a blocked storage reads as no hint and never throws', () => {
		vi.spyOn(window, 'localStorage', 'get').mockImplementation(() => {
			throw new DOMException('blocked', 'SecurityError');
		});
		mountDocument(false);
		expect(() => runSplashScript()).not.toThrow();
		expect(splash.dataset.state).toBe('on');
		expect(splash.hasAttribute('data-hint')).toBe(false);
	});
});

// TC-NFR-807 (U3, NFR-107, ADR-0037 Amendment U3 decision 4): once the delayed splash has
// started to show, it stays for a minimum time, so a load that ends just after 1 s does not
// blink a half-faded splash in and out. Before 1 s, long after it, and on a hinted browser
// (shown at once, like before U3) it leaves at once.
describe('TC-NFR-807 the delayed splash never blinks', () => {
	/** Switches the splash on as static/splash.js does, `ago` ms before now. */
	function switchedOnAgo(ago: number, hinted = false) {
		window.localStorage.removeItem(SESSION_HINT_KEY);
		if (hinted) window.localStorage.setItem(SESSION_HINT_KEY, '1');
		mountDocument(false);
		const now = performance.now();
		vi.spyOn(performance, 'now').mockReturnValueOnce(now - ago);
		runSplashScript();
		vi.mocked(performance.now).mockRestore();
	}

	it('TC-NFR-807 stays at least the minimum once it has started to show', async () => {
		expect(SPLASH_MIN_SHOWN_MS).toBeGreaterThanOrEqual(300);
		switchedOnAgo(SPLASH_DELAY_MS + 50);
		const started = performance.now();
		hideSplash();
		expect(splash.dataset.state).toBe('on');
		await expect.poll(() => splash.dataset.state, { timeout: 2000 }).toBe('leaving');
		expect(performance.now() - started).toBeGreaterThanOrEqual(SPLASH_MIN_SHOWN_MS - 50 - 20);
		await expect.poll(() => document.getElementById('splash'), { timeout: 1000 }).toBeNull();
	});

	it('TC-NFR-807 leaves at once while it is still waiting to show', () => {
		switchedOnAgo(SPLASH_DELAY_MS - 300);
		hideSplash();
		expect(splash.dataset.state).toBe('leaving');
	});

	it('TC-NFR-807 leaves at once after it has shown for the minimum', () => {
		switchedOnAgo(SPLASH_DELAY_MS + SPLASH_MIN_SHOWN_MS + 100);
		hideSplash();
		expect(splash.dataset.state).toBe('leaving');
	});

	it('TC-NFR-807 on a hinted browser the splash shown at once leaves at once', () => {
		switchedOnAgo(SPLASH_DELAY_MS + 50, true);
		hideSplash();
		expect(splash.dataset.state).toBe('leaving');
	});
});
