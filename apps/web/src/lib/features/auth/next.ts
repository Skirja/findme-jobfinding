import type { Role } from '#lib/session.svelte.js';
import { selfServiceRoles, type SelfServiceRole } from './schemas';

/** Auth pages that must never be the target of a post-login redirect. */
const AUTH_PAGES = /^(?:\/en)?\/(?:login|register|oauth\/callback)(?:[/?#]|$)/;

/**
 * The `next` query value when it is a same-origin path, else null. Mirrors the server rule
 * (API §4.9): it must start with a single `/` and hold no backslash or control character, so
 * a crafted link can never send the user to another site after login.
 */
export function safeNext(next: string | null | undefined): string | null {
	if (!next || next.length > 2048 || !next.startsWith('/') || next.startsWith('//')) return null;
	for (const ch of next) {
		const code = ch.charCodeAt(0);
		if (ch === '\\' || code < 0x20 || code === 0x7f) return null;
	}
	if (AUTH_PAGES.test(next)) return null;
	return next;
}

/** The landing area of each role (TDD §7.2). */
export function homeFor(role: Role): string {
	return `/${role}`;
}

/** The `role` query value when it is a self-service role (`/register?role=employer`), else null. */
export function roleParam(raw: string | null | undefined): SelfServiceRole | null {
	return selfServiceRoles.find((role) => role === raw) ?? null;
}

/**
 * A link to an auth page (`/login`, `/register`, already localized) that carries the guest
 * funnel along (H-03): the role to preselect and the page to return to. Unsafe values are
 * dropped rather than passed on.
 */
export function authLink(
	path: string,
	params: { next?: string | null; role?: string | null }
): string {
	const q = new URLSearchParams();
	const role = roleParam(params.role);
	if (role) q.set('role', role);
	const next = safeNext(params.next);
	if (next) q.set('next', next);
	const query = q.toString();
	return query ? `${path}?${query}` : path;
}
