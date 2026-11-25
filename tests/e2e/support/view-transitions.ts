import type { Page } from '@playwright/test';

export type ViewTransitionLog = {
	/** How many times document.startViewTransition ran. */
	calls: number;
	/** The end time (delay + duration) of every ::view-transition animation, in ms. */
	ends: number[];
	/** The view-transition names seen in the pseudo-elements ("root" included). */
	names: string[];
};

/**
 * Wraps document.startViewTransition before the app starts (TC-UX-207, UI-19, ADR-0037
 * decision 9). It counts the transitions and records, once each is ready, the end time of
 * every ::view-transition animation and the names in use. The log starts empty on every
 * document load; `reset` empties it without a reload.
 */
export async function watchViewTransitions(page: Page) {
	await page.addInitScript(() => {
		const w = window as unknown as { __vt: ViewTransitionLog };
		w.__vt = { calls: 0, ends: [], names: [] };
		const proto = Document.prototype as unknown as {
			startViewTransition?: (...args: unknown[]) => { ready: Promise<void> };
		};
		const original = proto.startViewTransition;
		if (!original) return;
		proto.startViewTransition = function (this: Document, ...args: unknown[]) {
			const vt = original.apply(this, args);
			w.__vt.calls++;
			vt.ready
				.then(() => {
					for (const a of document.getAnimations()) {
						const effect = a.effect as KeyframeEffect | null;
						const pseudo = effect?.pseudoElement ?? '';
						if (!pseudo.startsWith('::view-transition')) continue;
						w.__vt.ends.push(Number(effect?.getComputedTiming().endTime ?? 0));
						const name = /\(([^)]+)\)/.exec(pseudo)?.[1];
						if (name && !w.__vt.names.includes(name)) w.__vt.names.push(name);
					}
				})
				.catch(() => undefined);
			return vt;
		};
	});
	return {
		read: () =>
			page.evaluate(() => (window as unknown as { __vt: ViewTransitionLog }).__vt),
		reset: () =>
			page.evaluate(() => {
				(window as unknown as { __vt: ViewTransitionLog }).__vt = {
					calls: 0,
					ends: [],
					names: []
				};
			})
	};
}

/**
 * Holds back the JavaScript of the next page for `ms`, so the navigation is slow: the built
 * route nodes of the static app, or the route modules served by the Vite dev server.
 */
export async function slowRouteModules(page: Page, ms: number) {
	await page.route(
		(url) => /\/_app\/immutable\/nodes\/|\/src\/routes\//.test(url.pathname),
		async (route) => {
			await new Promise((r) => setTimeout(r, ms));
			await route.continue();
		}
	);
}

/**
 * Starts recording whether the navigation progress bar, the `progressbar` labelled `name`
 * (`m.shell_loading_page()`), became visible (checked every frame); the returned function
 * stops the recording and answers. Other progress bars, such as a page's own completeness
 * meter on the page the navigation leaves, are not the navigation indicator and do not count.
 */
export async function recordProgressBar(
	page: Page,
	name: string
): Promise<() => Promise<boolean>> {
	await page.evaluate((label) => {
		const w = window as unknown as { __bar: boolean; __watch: boolean };
		w.__bar = false;
		w.__watch = true;
		const tick = () => {
			if (!w.__watch) return;
			for (const el of document.querySelectorAll('[role="progressbar"]')) {
				if (el.getAttribute('aria-label') !== label) continue;
				if (el.checkVisibility({ opacityProperty: true, visibilityProperty: true })) w.__bar = true;
			}
			requestAnimationFrame(tick);
		};
		requestAnimationFrame(tick);
	}, name);
	return () =>
		page.evaluate(() => {
			const w = window as unknown as { __bar: boolean; __watch: boolean };
			w.__watch = false;
			return w.__bar;
		});
}
