import {
	baseLocale,
	extractLocaleFromUrl,
	isLocale,
	isServer,
	localizeHref,
	overwriteGetLocale,
	type Locale
} from '#lib/paraglide/runtime.js';

/**
 * Locale while prerendering. The app has no `hooks.server.ts` (ADR-0004), so Paraglide's
 * server middleware cannot set it; the (marketing) layout load sets it from the URL instead.
 * Safe because SvelteKit prerenders one page at a time (`prerender.concurrency` = 1).
 */
let renderLocale: Locale = baseLocale;
if (isServer) overwriteGetLocale(() => renderLocale);

/**
 * localStorage key for the language the visitor picked in the switcher. Only an explicit
 * choice is stored here; merely visiting an `/en` URL never changes it. `static/locale-choice.js`
 * writes the same key for a switcher click that comes before hydration.
 */
export const LOCALE_CHOICE_KEY = 'findme-locale';

export function localeFromUrl(url: URL): Locale {
	return extractLocaleFromUrl(url.href) ?? baseLocale;
}

/** Sets the locale used by `m.*()` for the page being prerendered. No-op in the browser. */
export function syncRenderLocale(url: URL): void {
	if (isServer) renderLocale = localeFromUrl(url);
}

export function rememberLocale(locale: Locale): void {
	try {
		localStorage.setItem(LOCALE_CHOICE_KEY, locale);
	} catch {
		// Storage can be disabled; the URL still carries the locale.
	}
}

export function readRememberedLocale(): Locale | null {
	try {
		const value = localStorage.getItem(LOCALE_CHOICE_KEY);
		return value !== null && isLocale(value) ? value : null;
	} catch {
		return null;
	}
}

/**
 * Where to send a visitor whose remembered choice differs from an unprefixed (Indonesian) URL.
 * An explicit `/en` URL always wins. Returns null when no redirect is needed.
 */
export function localeRedirectTarget(url: URL, remembered: Locale | null): string | null {
	const current = localeFromUrl(url);
	if (!remembered || remembered === current || current !== baseLocale) return null;
	return localizeHref(url.pathname + url.search + url.hash, { locale: remembered });
}
