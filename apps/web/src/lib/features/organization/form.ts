import type { SuperValidated } from 'sveltekit-superforms';
import { submitError as showSubmitError } from '#lib/forms/submit.js';
import { orgErrorMessage, orgFieldMessage } from './errors';

/** Shows a failed organization save on a superform (see `#lib/forms/submit`). */
export function submitError<T extends Record<string, unknown>>(
	form: SuperValidated<T>,
	err: unknown
): string | null {
	return showSubmitError(form, err, { field: orgFieldMessage, request: orgErrorMessage });
}
