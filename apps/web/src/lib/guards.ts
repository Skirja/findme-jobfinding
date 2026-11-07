import { error, redirect } from '@sveltejs/kit';
import { localizeHref } from '#lib/paraglide/runtime.js';
import { localeFromUrl } from '#lib/i18n.js';
import { session, type Role, type Session } from '#lib/session.svelte.js';

/** `/login?next=<current path>` in the locale of the current URL. */
export function loginHref(url: URL): string {
	const login = localizeHref('/login', { locale: localeFromUrl(url) });
	return `${login}?next=${encodeURIComponent(url.pathname + url.search)}`;
}

/**
 * Guard for a role area's `+layout.ts` (TDD §7.2): waits for the session bootstrap, sends
 * anonymous visitors to login, and fails with `403` for any other role (rendered by the root
 * `+error.svelte` as the Forbidden state).
 *
 * SvelteKit runs child loads in parallel with this one, so a child `load` that fetches data
 * must `await parent()` first. The API client also waits for the bootstrap before sending.
 * This only shapes the UI; every API call is authorized again by the services.
 */
export async function requireRoleFor(current: Session, url: URL, roles: Role[]): Promise<void> {
	await current.bootstrap();
	if (current.status !== 'authenticated') redirect(307, loginHref(url));
	if (!current.hasRole(...roles)) error(403, 'FORBIDDEN');
}

export function requireRole(url: URL, ...roles: Role[]): Promise<void> {
	return requireRoleFor(session, url, roles);
}
