import {
	baseLocale,
	extractLocaleFromCookie,
	extractLocaleFromUrl,
	isServer,
	localizeHref,
	overwriteGetLocale,
	type Locale
} from '#lib/paraglide/runtime.js';

/**
 * Locale while prerendering. The app has no `hooks.server.ts` (ADR-0004), so Paraglide's
 * server middleware cannot set it; the root layout load sets it from the URL instead.
 * Safe because SvelteKit prerenders one page at a time (`prerender.concurrency` = 1).
 */
let renderLocale: Locale = baseLocale;
if (isServer) overwriteGetLocale(() => renderLocale);

export function localeFromUrl(url: URL): Locale {
	return extractLocaleFromUrl(url.href) ?? baseLocale;
}

/** Sets the locale used by `m.*()` for the page being prerendered. No-op in the browser. */
export function syncRenderLocale(url: URL): void {
	if (isServer) renderLocale = localeFromUrl(url);
}

/**
 * On a visitor's first page load, the locale they chose last time (cookie) wins over an
 * unprefixed URL. Returns the URL to redirect to, or null.
 */
export function preferredLocaleRedirect(url: URL): string | null {
	if (isServer) return null;
	const remembered = extractLocaleFromCookie();
	if (!remembered || remembered === localeFromUrl(url)) return null;
	if (localeFromUrl(url) !== baseLocale) return null; // an explicit /en URL always wins
	return localizeHref(url.pathname + url.search + url.hash, { locale: remembered });
}
