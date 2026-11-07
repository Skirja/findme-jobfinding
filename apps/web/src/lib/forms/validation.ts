import { setError, type SuperValidated } from 'sveltekit-superforms';
import type { ValidationError } from '#lib/api/errors.js';

/** `salary_range.min` and `educations[0].school` both belong to the top-level field before `.`/`[`. */
function rootField(path: string): string {
	return path.split(/[.[]/, 1)[0];
}

/**
 * Shows the server's `errors[]` (`{field, code, message}`, API §1.4) on a superform. Dotted and
 * indexed paths land on the nested field; errors for fields the form does not have become
 * form-level errors.
 */
export function applyValidationErrors<T extends Record<string, unknown>>(
	form: SuperValidated<T>,
	errors: readonly ValidationError[]
): void {
	for (const e of errors) {
		const root = rootField(e.field);
		if (root !== '' && Object.hasOwn(form.data, root)) {
			setError(form, e.field as never, e.message, { overwrite: false });
		} else {
			setError(form, e.message, { overwrite: false });
		}
	}
}
