import type { SuperValidated } from 'sveltekit-superforms';
import { isApiError } from '#lib/api/errors.js';
import { applyValidationErrors } from './validation';

/** How a feature words server errors: field codes and whole-request failures. */
export interface ErrorMessages {
	/** Translates a field error code; `fallback` is the server's message. */
	field: (code: string, fallback: string) => string;
	/** The form-level message of a failed call. */
	request: (err: unknown) => string;
}

/**
 * Shows a failed save on a superform: field errors of a `422` land on their fields (translated),
 * anything else becomes the returned form-level message. The form is marked invalid so
 * Superforms keeps what the user typed.
 */
export function submitError<T extends Record<string, unknown>>(
	form: SuperValidated<T>,
	err: unknown,
	messages: ErrorMessages
): string | null {
	form.valid = false;
	if (isApiError(err) && err.errors.length > 0) {
		applyValidationErrors(
			form,
			err.errors.map((e) => ({ ...e, message: messages.field(e.code, e.message) }))
		);
		return null;
	}
	return messages.request(err);
}
