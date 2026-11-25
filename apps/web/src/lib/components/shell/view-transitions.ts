// Page transitions (UI-19, TDD §7.8, design doc §A.6 "Fade through"): a same-document View
// Transition around every in-app navigation between two pages. The CSS (fade-out 90 ms, then
// fade + scale 0.92 → 1 in 210 ms, 250 ms in all) is the "U2 view transitions" section of
// src/routes/layout.css. The top app bar and the role navigation carry the fixed names
// `app-header` and `app-nav` and do not animate, so only the page content fades through.
import { onNavigate, type OnNavigate } from '$app/navigation';

/** Longest page transition (UI-19); the CSS in layout.css keeps to it. */
export const PAGE_TRANSITION_MS = 250;

const REDUCED_MOTION = '(prefers-reduced-motion: reduce)';

/** Input that cancels a running transition, so the page answers at once (INP). */
const INPUT_EVENTS = ['keydown', 'pointerdown'] as const;

function wantsTransition(navigation: OnNavigate): boolean {
	const { from, to } = navigation;
	// First load: the app has no previous page to transition from.
	if (!from || !to) return false;
	if (typeof document.startViewTransition !== 'function') return false;
	if (window.matchMedia(REDUCED_MOTION).matches) return false;
	// Only the query or the hash changed: the same page updates in place (filters, tabs, panes).
	return from.url.pathname !== to.url.pathname;
}

/** Skips the transition on the first key or pointer press, until it has finished. */
function skipOnInput(transition: ViewTransition): void {
	const skip = () => {
		stop();
		transition.skipTransition();
	};
	const stop = () => {
		for (const type of INPUT_EVENTS) document.removeEventListener(type, skip, true);
	};
	for (const type of INPUT_EVENTS) document.addEventListener(type, skip, true);
	transition.finished.then(stop, stop);
	// A skipped or failed transition rejects these; the page itself has already updated.
	transition.ready.catch(() => undefined);
	transition.updateCallbackDone.catch(() => undefined);
}

/**
 * Registers the page transition; call it once while the root layout initialises. SvelteKit
 * calls onNavigate after the next page's data has loaded, so nothing is awaited inside the
 * transition except the DOM update itself.
 */
export function setupViewTransitions(): void {
	onNavigate((navigation) => {
		if (!wantsTransition(navigation)) return;
		return new Promise<void>((resolve) => {
			const transition = document.startViewTransition(async () => {
				resolve();
				await navigation.complete;
			});
			skipOnInput(transition);
		});
	});
}
