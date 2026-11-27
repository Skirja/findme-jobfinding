import type { SuperValidated } from 'sveltekit-superforms';
import { submitError as showSubmitError } from '#lib/forms/submit.js';
import { fieldMessage, profileErrorMessage } from './errors';

/** Shows a failed profile save on a superform (see `#lib/forms/submit`). */
export function submitError<T extends Record<string, unknown>>(
	form: SuperValidated<T>,
	err: unknown
): string | null {
	return showSubmitError(form, err, { field: fieldMessage, request: profileErrorMessage });
}

/** Up to two initials of a name, for avatar fallbacks. */
export function initialsOf(name: string): string {
	return name
		.split(/\s+/)
		.filter(Boolean)
		.slice(0, 2)
		.map((w) => w[0]?.toUpperCase())
		.join('');
}

/** "Jun 2025 – Aug 2025", or "– Sekarang" for a current entry. */
export function periodOf(
	start: string,
	end: string | null,
	current: boolean,
	locale: string,
	present: string
): string {
	return `${formatMonth(start, locale)} – ${current || !end ? present : formatMonth(end, locale)}`;
}

/** `2025-06-01` to a short localized month and year. */
export function formatMonth(iso: string | null, locale: string): string {
	if (!iso) return '';
	const d = new Date(`${iso}T00:00:00Z`);
	return new Intl.DateTimeFormat(locale === 'en' ? 'en-GB' : 'id-ID', {
		month: 'short',
		year: 'numeric',
		timeZone: 'UTC'
	}).format(d);
}
