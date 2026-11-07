import { describe, expect, it } from 'vitest';
import { defaults } from 'sveltekit-superforms';
import { zod4 } from 'sveltekit-superforms/adapters';
import { z } from 'zod';
import { applyValidationErrors } from './validation';

const schema = z.object({ email: z.string(), name: z.string() });

describe('applyValidationErrors', () => {
	it('maps known fields onto the field errors', () => {
		const form = defaults(zod4(schema));
		applyValidationErrors(form, [
			{ field: 'email', code: 'invalid_format', message: 'Invalid email' },
			{ field: 'email', code: 'taken', message: 'Already registered' },
			{ field: 'name', code: 'required', message: 'Required' }
		]);
		expect(form.valid).toBe(false);
		expect(form.errors.email).toEqual(['Invalid email', 'Already registered']);
		expect(form.errors.name).toEqual(['Required']);
	});

	it('puts unknown fields on the form-level error', () => {
		const form = defaults(zod4(schema));
		applyValidationErrors(form, [{ field: 'organization_id', code: 'not_found', message: 'Gone' }]);
		expect(form.errors._errors).toEqual(['Gone']);
	});

	it('is a no-op for an empty list', () => {
		const form = defaults(zod4(schema));
		applyValidationErrors(form, []);
		expect(form.errors).toEqual({});
	});
});
