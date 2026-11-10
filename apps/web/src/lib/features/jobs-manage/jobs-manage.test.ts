import { describe, expect, it } from 'vitest';
import { createBody, jakartaToday, jobInitial, jobSchema, updateBody } from './schemas';
import { listErrors } from './errors';
import { jobKeys, sameList } from './queries';
import { blocks } from './text';

const valid = () => ({
	...jobInitial(),
	title: 'Frontend Intern',
	description: 'x'.repeat(50)
});

function fieldsOf(input: unknown): string[] {
	const r = jobSchema.safeParse(input);
	return r.success ? [] : r.error.issues.map((i) => String(i.path[0]));
}

describe('jobSchema (TC-JOB-310)', () => {
	it('accepts the limits exactly', () => {
		expect(fieldsOf({ ...valid(), title: '  Devop ' })).toEqual([]);
	});

	it('requires 5 title and 50 description characters without surrounding spaces', () => {
		expect(fieldsOf({ ...valid(), title: '  Dev  ' })).toContain('title');
		expect(fieldsOf({ ...valid(), description: ` ${'x'.repeat(49)} ` })).toContain('description');
	});

	it('refuses a deadline before today in Asia/Jakarta and accepts today', () => {
		const today = jakartaToday();
		const y = new Date(`${today}T00:00:00Z`);
		y.setUTCDate(y.getUTCDate() - 1);
		expect(fieldsOf({ ...valid(), application_deadline: y.toISOString().slice(0, 10) })).toContain(
			'application_deadline'
		);
		expect(fieldsOf({ ...valid(), application_deadline: today })).toEqual([]);
	});

	it('checks the salary range, currency and skills', () => {
		expect(fieldsOf({ ...valid(), salary_min: 10, salary_max: 5 })).toContain('salary_min');
		expect(fieldsOf({ ...valid(), currency: 'idr' })).toContain('currency');
		const s = { id: '0192a3b4-0000-7000-8000-000000000001', name: 'Svelte' };
		expect(fieldsOf({ ...valid(), required_skills: [s], nice_to_have_skills: [s] })).toContain(
			'nice_to_have_skills'
		);
	});
});

describe('jakartaToday', () => {
	it('uses the WIB calendar day', () => {
		// 18:00 UTC is already the next day in Jakarta (UTC+7).
		expect(jakartaToday(new Date('2026-11-09T18:00:00Z'))).toBe('2026-11-10');
		expect(jakartaToday(new Date('2026-11-09T16:59:00Z'))).toBe('2026-11-09');
	});
});

describe('bodies (TC-JOB-301, TC-JOB-302)', () => {
	it('sends empty optional texts as null and skills as ids', () => {
		const f = {
			...valid(),
			location_city: '  ',
			required_skills: [{ id: 'a', name: 'A' }]
		};
		const c = createBody(f);
		expect(c.visibility).toBe('public');
		expect(c.location_city).toBeNull();
		expect(c.category_id).toBeNull();
		expect(c.required_skills).toEqual(['a']);
		expect(updateBody(f)).not.toHaveProperty('visibility');
	});
});

describe('blocks', () => {
	it('splits paragraphs and bullet lists', () => {
		expect(blocks('Intro line\nsecond\n\n- one\n- two\nAfter')).toEqual([
			{ kind: 'paragraph', text: 'Intro line\nsecond' },
			{ kind: 'list', items: ['one', 'two'] },
			{ kind: 'paragraph', text: 'After' }
		]);
	});

	it('keeps markup as text', () => {
		expect(blocks('<script>x</script>')).toEqual([
			{ kind: 'paragraph', text: '<script>x</script>' }
		]);
	});
});

describe('listErrors', () => {
	it('reads client _errors and server string arrays', () => {
		expect(listErrors({ _errors: ['Too many'] })).toEqual(['Too many']);
		expect(listErrors(['Unknown skill'])).toEqual(['Unknown skill']);
		expect(listErrors(undefined)).toEqual([]);
		expect(listErrors({ 0: { id: ['bad'] } })).toEqual([]);
	});
});

describe('sameList (TC-JOB-306)', () => {
	it('keeps the placeholder only for another page of the same status and sort', () => {
		const key = jobKeys.list('draft', 'posted_at:desc', 1);
		expect(sameList(key, 'draft', 'posted_at:desc')).toBe(true);
		expect(sameList(key, 'active', 'posted_at:desc')).toBe(false);
		expect(sameList(key, 'draft', 'application_count:desc')).toBe(false);
		expect(sameList(jobKeys.list(null, 'posted_at:desc', 2), null, 'posted_at:desc')).toBe(true);
	});
});
