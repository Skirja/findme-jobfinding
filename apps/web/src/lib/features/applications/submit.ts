import type { SuperValidated } from 'sveltekit-superforms';
import { submitError as showSubmitError } from '#lib/forms/submit.js';
import { applyErrorMessage, applyFieldMessage } from './errors';

// Apart from `./errors`: the apply panel shows on the public job page, which loads the
// Superforms helpers only with the apply form (NFR-107).

/** Shows a failed apply on the superform (see `#lib/forms/submit`). */
export function submitError<T extends Record<string, unknown>>(
	form: SuperValidated<T>,
	err: unknown
): string | null {
	return showSubmitError(form, err, { field: applyFieldMessage, request: applyErrorMessage });
}
