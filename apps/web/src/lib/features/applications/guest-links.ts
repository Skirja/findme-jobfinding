import { authLink } from '#lib/features/auth/next.js';
import { localized, type LocalizedPath } from '#lib/nav.js';

/**
 * Where a visitor goes to apply for or save a job (H-03, design doc §B.5): sign up as a job
 * seeker, or log in. Both carry `next` (an in-app path such as the job page) through the shared
 * `authLink`, so the visitor lands back there afterwards; an unsafe `next` is left out.
 */
export function guestLinks(next: string): { register: LocalizedPath; login: LocalizedPath } {
	return {
		register: authLink(localized('/register'), { next, role: 'seeker' }) as LocalizedPath,
		login: authLink(localized('/login'), { next }) as LocalizedPath
	};
}
