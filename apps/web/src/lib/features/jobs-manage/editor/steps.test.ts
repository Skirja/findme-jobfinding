import { describe, expect, it } from 'vitest';
import { m } from '#lib/paraglide/messages.js';
import { createBody, jobInitial, jobSchema, updateBody } from '../schemas';
import { STEPS, invalidFields, reachable, stepOf } from './steps';

// TC-UX-504 (U5, design doc §B.11): the job editor is one form split into five steps (Dasar,
// Detail, Kompensasi, Target, Tinjau). Every field belongs to exactly one step, so a failed save
// can open the step of the first invalid field; a step opens once every step before it is valid.

const valid = () => ({
	...jobInitial(),
	title: 'Frontend Intern',
	description: 'x'.repeat(50)
});

describe('TC-UX-504 job editor steps', () => {
	it('TC-UX-504 lists the five steps in order, the review last and without fields', () => {
		expect(STEPS.map((s) => s.id)).toEqual([
			'basics',
			'details',
			'compensation',
			'target',
			'review'
		]);
		expect(STEPS.at(-1)?.fields).toEqual([]);
	});

	it('TC-UX-504 puts every form field in exactly one step', () => {
		const placed = STEPS.flatMap((s) => s.fields as readonly string[]);
		// audience_name only labels the chosen campus; it is never validated or sent.
		expect([...placed].sort()).toEqual(
			Object.keys(jobSchema.shape)
				.filter((k) => k !== 'audience_name')
				.sort()
		);
		expect(new Set(placed).size).toBe(placed.length);
	});

	it('TC-UX-504 the required title and description are on the first step', () => {
		expect(stepOf('title')).toBe(0);
		expect(stepOf('description')).toBe(0);
		expect(stepOf('salary_min')).toBe(2);
		expect(stepOf('audience_organization_id')).toBe(3);
	});

	it('TC-UX-504 reports the invalid fields in step order', () => {
		expect(invalidFields(valid())).toEqual([]);
		expect(invalidFields(jobInitial())).toEqual(['title', 'description']);
		expect(invalidFields({ ...valid(), salary_min: 10, salary_max: 5, title: 'Dev' })).toEqual([
			'title',
			'salary_min'
		]);
	});

	it('TC-UX-504 a step is reachable once the steps before it are valid', () => {
		const empty = invalidFields(jobInitial());
		expect(reachable(0, empty)).toBe(true);
		expect(reachable(1, empty)).toBe(false);
		const range = invalidFields({ ...valid(), salary_min: 10, salary_max: 5 });
		expect(reachable(2, range)).toBe(true);
		expect(reachable(3, range)).toBe(false);
		expect(reachable(4, invalidFields(valid()))).toBe(true);
	});
});

// employer-08: the duration is asked for internships only, so another type never sends one;
// a salary typed as something other than an amount asks for an amount.
describe('TC-UX-504 compensation fields', () => {
	it('TC-UX-504 sends the duration for an internship only', () => {
		const internship = { ...valid(), employment_type: 'internship' as const, duration_months: 6 };
		expect(createBody(internship).duration_months).toBe(6);
		const fullTime = { ...internship, employment_type: 'full_time' as const };
		expect(createBody(fullTime).duration_months).toBeNull();
		expect(updateBody(fullTime).duration_months).toBeNull();
	});

	it('TC-UX-504 a salary that is not an amount asks for one', () => {
		const r = jobSchema.safeParse({ ...valid(), salary_min: Number.NaN });
		expect(r.success).toBe(false);
		expect(r.error?.issues.find((i) => i.path[0] === 'salary_min')?.message).toBe(
			m.jobs_v_amount()
		);
	});
});
