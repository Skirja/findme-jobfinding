import { describe, expect, it } from 'vitest';
import { defaults } from 'sveltekit-superforms';
import { zod as zod4 } from 'sveltekit-superforms/adapters/zod4';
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

	it('maps dotted and indexed paths onto nested fields', () => {
		const nested = z.object({
			salary_range: z.object({ min: z.number(), max: z.number() }),
			educations: z.array(z.object({ school: z.string() }))
		});
		const form = defaults(
			{ salary_range: { min: 0, max: 0 }, educations: [{ school: '' }] },
			zod4(nested)
		);
		applyValidationErrors(form, [
			{ field: 'salary_range.min', code: 'range', message: 'Min must not exceed max' },
			{ field: 'educations[0].school', code: 'required', message: 'Required' }
		]);
		expect(form.errors.salary_range?.min).toEqual(['Min must not exceed max']);
		expect(form.errors.educations?.[0]?.school).toEqual(['Required']);
		expect(form.errors._errors).toBeUndefined();
	});

	it('does not treat inherited object keys as form fields', () => {
		const form = defaults(zod4(schema));
		applyValidationErrors(form, [{ field: 'constructor', code: 'x', message: 'Odd field' }]);
		expect(form.errors._errors).toEqual(['Odd field']);
	});

	it('is a no-op for an empty list', () => {
		const form = defaults(zod4(schema));
		applyValidationErrors(form, []);
		expect(form.errors).toEqual({});
	});
});
