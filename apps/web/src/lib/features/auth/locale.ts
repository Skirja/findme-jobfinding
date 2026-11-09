import { getLocale } from '#lib/paraglide/runtime.js';

/**
 * Headers for Auth calls that send an email (register, forgot password, resend verification):
 * Auth picks the email language from `Accept-Language`, so send the UI locale rather than the
 * browser's preference.
 */
export function mailLocaleHeaders(): { 'Accept-Language': string } {
	return { 'Accept-Language': getLocale() };
}
