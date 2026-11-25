// Cold-load splash (design doc §B.2 "Global", §Z P0-6). The markup is in src/app.html, the
// styles in static/splash.css, and static/splash.js shows it only on the SPA fallback (never
// over prerendered content). The root layout calls hideSplash() once the app has mounted.

/** Length of the fade-out; static/splash.css uses the same value. */
export const SPLASH_FADE_MS = 150;

const REDUCED_MOTION = '(prefers-reduced-motion: reduce)';

/** Fades the splash out and removes it; safe to call when there is none. */
export function hideSplash(): void {
	const splash = document.getElementById('splash');
	if (!splash) return;
	if (splash.dataset.state !== 'on' || window.matchMedia(REDUCED_MOTION).matches) {
		splash.remove();
		return;
	}
	splash.dataset.state = 'leaving';
	const remove = () => splash.remove();
	splash.addEventListener('transitionend', remove, { once: true });
	// transitionend never fires when the transition does not run (hidden tab, no CSS yet).
	setTimeout(remove, SPLASH_FADE_MS + 50);
}
