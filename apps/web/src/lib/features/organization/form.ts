import type { SuperValidated } from 'sveltekit-superforms';
import { isApiError } from '#lib/api/index.js';
import { applyValidationErrors } from '#lib/forms/validation.js';
import { orgErrorMessage, orgFieldMessage } from './errors';

/**
 * Shows a failed save on a superform: field errors of a `422` land on their fields
 * (translated), anything else becomes the returned form-level message.
 */
export function submitError<T extends Record<string, unknown>>(
	form: SuperValidated<T>,
	err: unknown
): string | null {
	form.valid = false;
	if (isApiError(err) && err.errors.length > 0) {
		applyValidationErrors(
			form,
			err.errors.map((e) => ({ ...e, message: orgFieldMessage(e.code, e.message) }))
		);
		return null;
	}
	return orgErrorMessage(err);
}
