import { redirect } from '@sveltejs/kit';
import { localizeHref } from '#lib/paraglide/runtime.js';
import { localeFromUrl } from '#lib/i18n.js';
import { session, type Role } from '#lib/session.svelte.js';

/** `/login?next=<current path>` in the locale of the current URL. */
export function loginHref(url: URL): string {
	const login = localizeHref('/login', { locale: localeFromUrl(url) });
	return `${login}?next=${encodeURIComponent(url.pathname + url.search)}`;
}

/**
 * Guard for a role area's `+layout.ts` (TDD §7.2): waits for the session bootstrap, sends
 * anonymous visitors to login, and reports whether the signed-in role may see the area.
 * This only shapes the UI; every API call is authorized again by the services.
 */
export async function requireRole(url: URL, ...roles: Role[]): Promise<{ allowed: boolean }> {
	await session.bootstrap();
	if (session.status !== 'authenticated') redirect(307, loginHref(url));
	return { allowed: session.hasRole(...roles) };
}
