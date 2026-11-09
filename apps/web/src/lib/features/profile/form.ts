import type { SuperValidated } from 'sveltekit-superforms';
import { isApiError } from '#lib/api/index.js';
import { applyValidationErrors } from '#lib/forms/validation.js';
import { fieldMessage, profileErrorMessage } from './errors';

/**
 * Shows a failed save on a superform: field errors of a `422` land on their fields (translated),
 * anything else becomes the returned form-level message. The form is marked invalid so
 * Superforms keeps what the user typed.
 */
export function submitError<T extends Record<string, unknown>>(
	form: SuperValidated<T>,
	err: unknown
): string | null {
	form.valid = false;
	if (isApiError(err) && err.errors.length > 0) {
		applyValidationErrors(
			form,
			err.errors.map((e) => ({ ...e, message: fieldMessage(e.code, e.message) }))
		);
		return null;
	}
	return profileErrorMessage(err);
}

/** Native select styled like the shadcn input. */
export const selectClass =
	'h-8 w-full rounded-lg border border-input bg-transparent px-2.5 text-base outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 aria-invalid:border-destructive md:text-sm dark:bg-input/30';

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
