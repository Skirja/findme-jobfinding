import { setError, type SuperValidated } from 'sveltekit-superforms';
import type { ValidationError } from '#lib/api/errors.js';

/**
 * Shows the server's `errors[]` (`{field, code, message}`, API §1.4) on a superform.
 * Errors for fields the form does not have become form-level errors.
 */
export function applyValidationErrors<T extends Record<string, unknown>>(
	form: SuperValidated<T>,
	errors: readonly ValidationError[]
): void {
	for (const e of errors) {
		if (e.field in form.data) {
			setError(form, e.field as never, e.message, { overwrite: false });
		} else {
			setError(form, e.message, { overwrite: false });
		}
	}
}
