// Cold-load splash (design doc §B.2 "Global", §Z P0-6). The markup is in src/app.html, the
// styles in static/splash.css, and static/splash.js shows it only on the SPA fallback (never
// over prerendered content). The root layout calls hideSplash() once the app has mounted.

/** Length of the fade-out; static/splash.css uses the same value. */
export const SPLASH_FADE_MS = 150;

/**
 * How long a switched-on splash stays transparent before it fades in (static/splash.css,
 * `animation-delay` of `.splash[data-state='on']`; ADR-0037 Amendment U3 decision 4).
 */
export const SPLASH_DELAY_MS = 1000;

/**
 * Once the delayed splash has started to show, it stays at least this long, so a load that
 * ends just after the delay does not blink a half-faded splash in and out.
 */
export const SPLASH_MIN_SHOWN_MS = 400;

const REDUCED_MOTION = '(prefers-reduced-motion: reduce)';

/**
 * How long the delayed splash has been showing, from `data-on-at` (the `performance.now()` at
 * which static/splash.js switched it on). Negative while it still waits; null when it is not
 * delayed (a hinted browser shows it at once) or the time is unknown.
 */
function shownFor(splash: HTMLElement): number | null {
	if (splash.hasAttribute('data-hint')) return null;
	const onAt = Number(splash.dataset.onAt);
	if (!splash.dataset.onAt || !Number.isFinite(onAt)) return null;
	return performance.now() - onAt - SPLASH_DELAY_MS;
}

/** Fades the splash out and removes it; safe to call more than once. */
function leave(splash: HTMLElement): void {
	if (!splash.isConnected || splash.dataset.state !== 'on') return;
	if (window.matchMedia(REDUCED_MOTION).matches) {
		splash.remove();
		return;
	}
	splash.dataset.state = 'leaving';
	const remove = () => splash.remove();
	splash.addEventListener('transitionend', remove, { once: true });
	// transitionend never fires when the transition does not run (hidden tab, no CSS yet).
	setTimeout(remove, SPLASH_FADE_MS + 50);
}

/**
 * Fades the splash out and removes it; safe to call when there is none. A delayed splash that
 * has started to show leaves only after {@link SPLASH_MIN_SHOWN_MS}.
 */
export function hideSplash(): void {
	const splash = document.getElementById('splash');
	if (!splash) return;
	if (splash.dataset.state !== 'on') {
		splash.remove();
		return;
	}
	const shown = shownFor(splash);
	if (shown !== null && shown >= 0 && shown < SPLASH_MIN_SHOWN_MS) {
		setTimeout(() => leave(splash), SPLASH_MIN_SHOWN_MS - shown);
		return;
	}
	leave(splash);
}
