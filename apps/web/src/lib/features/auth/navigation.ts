import { goto } from '$app/navigation';
import { resolve } from '$app/paths';
import { redirect } from '@sveltejs/kit';
import type { Path } from '$app/types';
import { localized } from '#lib/nav.js';
import { session, type Role } from '#lib/session.svelte.js';
import { homeFor, safeNext } from './next';

/** Comma-separated OAuth providers enabled at build time (`VITE_FINDME_OAUTH_PROVIDERS`). */
export const oauthProviders: ('google' | 'linkedin')[] = (
	import.meta.env.VITE_FINDME_OAUTH_PROVIDERS ?? ''
)
	.split(',')
	.map((p: string) => p.trim())
	.filter((p: string): p is 'google' | 'linkedin' => p === 'google' || p === 'linkedin');

/**
 * Where to go after a sign-in: the validated `next` (already locale-prefixed, it comes from
 * the current URL) or the role's area in the current locale.
 */
export function afterSignIn(next: string | null, role: Role): string {
	return safeNext(next) ?? localized(homeFor(role));
}

export function goAfterSignIn(next: string | null, role: Role): Promise<void> {
	return goto(resolve(afterSignIn(next, role) as Path), { replaceState: true });
}

/** Page load for login and register: a signed-in visitor goes straight to their area. */
export async function redirectIfSignedIn(url: URL): Promise<void> {
	await session.bootstrap();
	if (session.status === 'authenticated' && session.role) {
		redirect(307, afterSignIn(url.searchParams.get('next'), session.role));
	}
}

/**
 * The OAuth start URL (API §4.9). It is a top-level navigation, not an API call, so it is a
 * plain link to the gateway.
 */
export function oauthStartHref(
	provider: 'google' | 'linkedin',
	options: { role?: string; next?: string | null; ageConfirmed: boolean }
): string {
	const q = new URLSearchParams();
	if (options.role) q.set('role', options.role);
	const next = safeNext(options.next ?? null);
	if (next) q.set('next', next);
	if (options.ageConfirmed) q.set('age_confirmed', 'true');
	const query = q.toString();
	return `/api/v1/auth/oauth/${provider}${query ? `?${query}` : ''}`;
}
