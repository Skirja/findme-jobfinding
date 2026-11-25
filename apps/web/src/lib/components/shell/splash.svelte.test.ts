import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import splashScript from '../../../../static/splash.js?raw';
import { SPLASH_FADE_MS, hideSplash } from './splash';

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
