import type { QueryClient } from '@tanstack/svelte-query';
import { api } from '#lib/api/index.js';
import { readRememberedLocale, rememberLocale } from '#lib/i18n.js';
import { baseLocale, getLocale, isLocale, setLocale, type Locale } from '#lib/paraglide/runtime.js';
import { session } from '#lib/session.svelte.js';
import { profileQueryOptions } from './queries';

/**
 * FR-1202: the UI language is stored in the user's profile when signed in.
 * - Choosing a language in the switcher saves it to the profile (best effort: the switch
 *   itself never waits on a failing API).
 * - After sign-in, a browser without an explicit choice adopts the profile's language, but
 *   only on an unprefixed (Indonesian) URL: an explicit /en URL always wins (TDD §7.1). A new
 *   profile says 'id' by default, so this never moves an English visitor to Indonesian.
 * Admins have no profile (API §5.1), so nothing is synced for them.
 */
const SAVE_TIMEOUT_MS = 3000;

function hasProfile(): boolean {
	return session.status === 'authenticated' && session.role !== null && session.role !== 'admin';
}

/** Saves the language to the profile; resolves when done, failed or timed out. */
export async function saveLanguagePreference(locale: Locale): Promise<void> {
	if (!hasProfile()) return;
	const save = api.PATCH('/users/profile', { body: { language: locale } }).then(
		() => undefined,
		() => undefined
	);
	const timeout = new Promise<void>((resolve) => setTimeout(resolve, SAVE_TIMEOUT_MS));
	await Promise.race([save, timeout]);
}

/** Decides the locale to switch to after sign-in, or null to stay. */
export function profileLocaleTarget(
	profileLanguage: string,
	current: Locale,
	remembered: Locale | null
): Locale | null {
	if (remembered !== null || current !== baseLocale) return null;
	if (!isLocale(profileLanguage) || profileLanguage === current) return null;
	return profileLanguage;
}

/**
 * Applies the profile language once per signed-in user when the browser has no choice. The
 * profile is read through the query cache, so the profile page reuses the response.
 */
export async function applyProfileLanguage(client: QueryClient): Promise<void> {
	if (!hasProfile() || readRememberedLocale() !== null || getLocale() !== baseLocale) return;
	try {
		const profile = await client.fetchQuery(profileQueryOptions);
		const target = profileLocaleTarget(profile.language, getLocale(), null);
		if (target) {
			rememberLocale(target);
			setLocale(target);
		}
	} catch {
		// No profile yet (just registered) or offline: keep the current language.
	}
}
