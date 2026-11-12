import { describe, expect, it } from 'vitest';
import { ApiError } from '#lib/api/errors.js';
import { applyErrorMessage, isAlreadyApplied, isNoResume } from './errors';
import {
	APPLICANTS_PER_PAGE,
	MY_PER_PAGE,
	applicantsQuery,
	myApplicationsQuery,
	rangeQuery,
	validRange,
	validScore
} from './params';
import { newIdempotencyKey } from './idempotency';
import { samePagedList } from './queries';
import { applyBody, applySchema, charCount, COVER_LETTER_MAX } from './schemas';
import { bulkFailedIds, commonTargets, isFinal, nextStatuses, timeline } from './status';

const RESUME = '0192a3b4-0000-7000-8000-000000000001';

function fieldsOf(input: unknown): string[] {
	const r = applySchema.safeParse(input);
	return r.success ? [] : r.error.issues.map((i) => String(i.path[0]));
}

describe('applySchema (TC-JOB-331)', () => {
	it('requires a resume id', () => {
		expect(fieldsOf({ resume_id: '', cover_letter: '' })).toContain('resume_id');
		expect(fieldsOf({ resume_id: 'not-a-uuid', cover_letter: '' })).toContain('resume_id');
		expect(fieldsOf({ resume_id: RESUME, cover_letter: '' })).toEqual([]);
	});

	it('accepts a cover letter of exactly 5000 characters and refuses 5001', () => {
		expect(COVER_LETTER_MAX).toBe(5000);
		expect(fieldsOf({ resume_id: RESUME, cover_letter: 'x'.repeat(5000) })).toEqual([]);
		expect(fieldsOf({ resume_id: RESUME, cover_letter: 'x'.repeat(5001) })).toContain(
			'cover_letter'
		);
	});

	it('counts an emoji as one character, like the server', () => {
		expect(charCount('😀a')).toBe(2);
		expect(fieldsOf({ resume_id: RESUME, cover_letter: '😀'.repeat(5000) })).toEqual([]);
		expect(fieldsOf({ resume_id: RESUME, cover_letter: '😀'.repeat(5001) })).toContain(
			'cover_letter'
		);
	});

	it('sends a blank cover letter as null', () => {
		expect(applyBody({ resume_id: RESUME, cover_letter: '   ' })).toEqual({
			resume_id: RESUME,
			cover_letter: null
		});
		expect(applyBody({ resume_id: RESUME, cover_letter: 'Hello' }).cover_letter).toBe('Hello');
	});
});

describe('apply errors (TC-JOB-332, TC-JOB-333)', () => {
	it('recognizes a duplicate application', () => {
		const dup = new ApiError({ status: 409, code: 'ALREADY_APPLIED', message: 'x' });
		expect(isAlreadyApplied(dup)).toBe(true);
		expect(isAlreadyApplied(new ApiError({ status: 409, code: 'CONFLICT', message: 'x' }))).toBe(
			false
		);
	});

	it('recognizes a seeker without a resume on quick apply', () => {
		const none = new ApiError({
			status: 422,
			code: 'VALIDATION_FAILED',
			message: 'x',
			errors: [{ field: 'resume_id', code: 'required', message: 'Required' }]
		});
		expect(isNoResume(none)).toBe(true);
		expect(applyErrorMessage(none).length).toBeGreaterThan(0);
	});

	it('words the apply limit with Retry-After', () => {
		const limited = new ApiError({
			status: 429,
			code: 'APPLICATION_LIMIT_REACHED',
			message: 'x',
			retryAfter: 42
		});
		expect(applyErrorMessage(limited)).toContain('42');
	});
});

describe('myApplicationsQuery (TC-JOB-334)', () => {
	it('sends no status for all and keeps sort and page', () => {
		expect(myApplicationsQuery({ status: null, sort: 'applied_at:desc', page: 1 })).toEqual({
			sort: 'applied_at:desc',
			page: 1,
			per_page: MY_PER_PAGE
		});
		expect(
			myApplicationsQuery({ status: 'interview', sort: 'status_updated_at:desc', page: 3 })
		).toEqual({ status: 'interview', sort: 'status_updated_at:desc', page: 3, per_page: 10 });
	});
});

describe('applicantsQuery (TC-JOB-336)', () => {
	const base = {
		status: null,
		sort: 'applied_at:desc' as const,
		skillId: null,
		minAtsScore: null,
		badgeSkillId: null,
		page: 1
	};

	it('sends only the filters that are set', () => {
		expect(applicantsQuery(base)).toEqual({
			sort: 'applied_at:desc',
			page: 1,
			per_page: APPLICANTS_PER_PAGE
		});
		expect(
			applicantsQuery({
				...base,
				status: 'shortlisted',
				sort: 'ats_score:desc',
				skillId: RESUME,
				minAtsScore: 0,
				page: 2
			})
		).toEqual({
			status: 'shortlisted',
			sort: 'ats_score:desc',
			skill_id: RESUME,
			min_ats_score: 0,
			page: 2,
			per_page: 20
		});
		expect(APPLICANTS_PER_PAGE).toBeLessThanOrEqual(50);
	});

	it('leaves out a score outside 0..100 or not whole', () => {
		expect(validScore(100)).toBe(true);
		expect(validScore(101)).toBe(false);
		expect(validScore(-1)).toBe(false);
		expect(validScore(50.5)).toBe(false);
		expect(applicantsQuery({ ...base, minAtsScore: 101 })).not.toHaveProperty('min_ats_score');
	});

	// TC-JOB-340 (web): the badge filter sends `badge_skill_id` (applicants holding an AI skill
	// badge for that skill) next to the ATS sort and minimum score.
	it('sends the badge skill filter when set', () => {
		expect(applicantsQuery(base)).not.toHaveProperty('badge_skill_id');
		expect(
			applicantsQuery({ ...base, sort: 'ats_score:desc', minAtsScore: 70, badgeSkillId: RESUME })
		).toEqual({
			sort: 'ats_score:desc',
			min_ats_score: 70,
			badge_skill_id: RESUME,
			page: 1,
			per_page: APPLICANTS_PER_PAGE
		});
	});
});

describe('samePagedList', () => {
	it('keeps the placeholder only for another page of the same filters', () => {
		expect(samePagedList(['a', 'x', 1], ['a', 'x', 2])).toBe(true);
		expect(samePagedList(['a', 'x', 1], ['a', 'y', 1])).toBe(false);
		expect(samePagedList(['a', 1], ['a', 'x', 1])).toBe(false);
	});
});

describe('nextStatuses (TC-JOB-337)', () => {
	it('moves forward, may skip stages and can always reject an open application', () => {
		expect(nextStatuses('submitted')).toEqual([
			'reviewed',
			'shortlisted',
			'interview',
			'offered',
			'rejected'
		]);
		expect(nextStatuses('shortlisted')).toEqual(['interview', 'offered', 'rejected']);
		expect(nextStatuses('interview')).toEqual(['offered', 'rejected']);
	});

	it('never moves back or to the same status', () => {
		expect(nextStatuses('interview')).not.toContain('reviewed');
		expect(nextStatuses('reviewed')).not.toContain('reviewed');
	});

	it('treats offered and rejected as final', () => {
		expect(nextStatuses('offered')).toEqual([]);
		expect(nextStatuses('rejected')).toEqual([]);
		expect(isFinal('offered')).toBe(true);
		expect(isFinal('interview')).toBe(false);
	});
});

describe('bulk status (TC-JOB-339)', () => {
	const ids = ['a', 'b', 'c'];

	it('offers only the targets valid for every selected applicant', () => {
		expect(commonTargets(['submitted', 'interview'])).toEqual(['offered', 'rejected']);
		expect(commonTargets(['submitted', 'offered'])).toEqual([]);
		expect(commonTargets([])).toEqual([]);
	});

	it('maps application_ids[i] errors of a 409 back to the rows', () => {
		const err = new ApiError({
			status: 409,
			code: 'INVALID_STATE',
			message: 'x',
			errors: [
				{ field: 'application_ids[2]', code: 'invalid_transition', message: 'x' },
				{ field: 'application_ids[0]', code: 'invalid_transition', message: 'x' },
				{ field: 'application_ids[0]', code: 'invalid_transition', message: 'x' },
				{ field: 'application_ids[9]', code: 'invalid_transition', message: 'x' },
				{ field: 'status', code: 'invalid', message: 'x' }
			]
		});
		expect(bulkFailedIds(err, ids)).toEqual(['c', 'a']);
	});

	it('names no rows for other failures', () => {
		expect(
			bulkFailedIds(new ApiError({ status: 404, code: 'NOT_FOUND', message: 'x' }), ids)
		).toEqual([]);
		expect(bulkFailedIds(new Error('x'), ids)).toEqual([]);
	});
});

describe('timeline (TC-JOB-335)', () => {
	const applied = '2026-11-01T08:00:00Z';
	const updated = '2026-11-05T08:00:00Z';

	it('never claims a stage between submitted and the current one (it may be skipped)', () => {
		const t = timeline('shortlisted', applied, updated);
		expect(t.map((s) => [s.status, s.state, s.date])).toEqual([
			['submitted', 'done', applied],
			['shortlisted', 'current', updated],
			['interview', 'upcoming', null],
			['offered', 'upcoming', null]
		]);
	});

	it('dates a fresh application with its apply time', () => {
		expect(timeline('submitted', applied, applied)[0]).toEqual({
			status: 'submitted',
			state: 'current',
			date: applied
		});
	});

	it('shows a rejected application as submitted then rejected', () => {
		expect(timeline('rejected', applied, updated)).toEqual([
			{ status: 'submitted', state: 'done', date: applied },
			{ status: 'rejected', state: 'current', date: updated }
		]);
	});
});

describe('analytics range', () => {
	it('accepts open bounds and refuses an end before the start', () => {
		expect(validRange({ start: '', end: '' })).toBe(true);
		expect(validRange({ start: '2026-11-01', end: '2026-11-01' })).toBe(true);
		expect(validRange({ start: '2026-11-02', end: '2026-11-01' })).toBe(false);
		expect(validRange({ start: '2026-1-1', end: '' })).toBe(false);
	});

	it('sends only the bounds that are set', () => {
		expect(rangeQuery({ start: '', end: '' })).toEqual({});
		expect(rangeQuery({ start: '2026-11-01', end: '' })).toEqual({ start_date: '2026-11-01' });
	});
});

describe('newIdempotencyKey (TC-JOB-333)', () => {
	const V4 = /^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/;

	it('builds a v4 uuid without crypto.randomUUID (plain http)', () => {
		const key = newIdempotencyKey({ getRandomValues: (a) => crypto.getRandomValues(a) });
		expect(key).toMatch(V4);
	});

	it('uses crypto.randomUUID where it exists', () => {
		expect(newIdempotencyKey()).toMatch(V4);
	});
});
