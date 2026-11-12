import { describe, expect, it } from 'vitest';
import { ApiError } from '#lib/api/errors.js';
import { inviteFieldMessage, isNoTalentPlan, isRoleRefused } from './errors';
import {
	canApply,
	invitableJobs,
	jakartaToday,
	canRespond,
	emptyFilter,
	isFiltered,
	talentQuery,
	TALENT_PER_PAGE,
	scoreFieldInvalid,
	validScore
} from './params';
import { inviteMessage, inviteSchema, MESSAGE_MAX } from './schemas';
import type { CandidateInvitation } from './types';

const JOB = '0192a3b4-0000-7000-8000-000000000001';

function invitation(over: Partial<CandidateInvitation> = {}): CandidateInvitation {
	return {
		id: '0192a3b4-0000-7000-8000-0000000000aa',
		job: { id: JOB, slug: 'data-analyst-intern', title: 'Data Analyst Intern', status: 'active' },
		organization: { id: 'o', name: 'Nusantara Talenta', slug: 'nusantara-talenta', logo_url: null },
		message: null,
		status: 'sent',
		applied: false,
		created_at: '2026-11-12T08:00:00Z',
		expires_at: '2026-12-12T08:00:00Z',
		...over
	};
}

describe('TC-JOB-361 talent search query', () => {
	it('sends only the filters that are set', () => {
		expect(talentQuery(emptyFilter())).toEqual({ page: 1, per_page: TALENT_PER_PAGE });
		expect(isFiltered(emptyFilter())).toBe(false);
	});

	it('trims and bounds text, and maps every filter of the contract', () => {
		const q = talentQuery({
			q: '  budi  ',
			skill: { id: 's1', name: 'Svelte' },
			badgeSkill: { id: 's2', name: 'Go' },
			minAtsScore: 70,
			city: ' Jakarta ',
			employmentType: 'internship',
			experienceLevel: 'entry_level',
			page: 3
		});
		expect(q).toEqual({
			q: 'budi',
			skill_id: 's1',
			badge_skill_id: 's2',
			min_ats_score: 70,
			location_city: 'Jakarta',
			employment_type: 'internship',
			experience_level: 'entry_level',
			page: 3,
			per_page: TALENT_PER_PAGE
		});
		expect(talentQuery({ ...emptyFilter(), q: 'x'.repeat(150) }).q).toHaveLength(100);
	});

	it('drops blank text and an invalid score', () => {
		const f = { ...emptyFilter(), q: '   ', city: ' ', minAtsScore: 101 };
		expect(talentQuery(f)).toEqual({ page: 1, per_page: TALENT_PER_PAGE });
		expect(isFiltered(f)).toBe(false);
		expect(validScore(0)).toBe(true);
		expect(validScore(100)).toBe(true);
		expect(validScore(-1)).toBe(false);
		expect(validScore(50.5)).toBe(false);
		expect(validScore(null)).toBe(false);
	});

	it('lets a cleared score field search again after an invalid value', () => {
		expect(scoreFieldInvalid(150)).toBe(true);
		expect(scoreFieldInvalid(-5)).toBe(true);
		expect(scoreFieldInvalid(null)).toBe(false);
		expect(scoreFieldInvalid(undefined)).toBe(false);
		expect(scoreFieldInvalid(80)).toBe(false);
	});
});

describe('TC-JOB-362 invite form', () => {
	it('requires a job and bounds the trimmed message', () => {
		expect(inviteSchema.safeParse({ job_id: '', message: '' }).success).toBe(false);
		expect(inviteSchema.safeParse({ job_id: JOB, message: '' }).success).toBe(true);
		expect(inviteSchema.safeParse({ job_id: JOB, message: 'a'.repeat(MESSAGE_MAX) }).success).toBe(
			true
		);
		expect(
			inviteSchema.safeParse({ job_id: JOB, message: 'a'.repeat(MESSAGE_MAX + 1) }).success
		).toBe(false);
		expect(
			inviteSchema.safeParse({ job_id: JOB, message: `  ${'a'.repeat(MESSAGE_MAX)}  ` }).success
		).toBe(true);
	});

	it('sends a blank message as null and trims the rest', () => {
		expect(inviteMessage({ job_id: JOB, message: '   ' })).toBeNull();
		expect(inviteMessage({ job_id: JOB, message: ' Halo ' })).toBe('Halo');
	});

	it('translates the server field codes of the job', () => {
		for (const code of ['not_found', 'not_open', 'not_eligible', 'out_of_range']) {
			expect(inviteFieldMessage(code, 'fallback')).not.toBe('fallback');
		}
		expect(inviteFieldMessage('weird', 'fallback')).toBe('fallback');
	});
});

describe('TC-JOB-362 invitable jobs', () => {
	it('leaves out rejected jobs and jobs past their deadline in Jakarta', () => {
		const jobs = [
			{ id: 'a', moderation_status: 'approved', application_deadline: null },
			{ id: 'b', moderation_status: 'approved', application_deadline: '2026-11-12' },
			{ id: 'c', moderation_status: 'approved', application_deadline: '2026-11-11' },
			{ id: 'd', moderation_status: 'rejected', application_deadline: null }
		];
		expect(invitableJobs(jobs, '2026-11-12').map((j) => j.id)).toEqual(['a', 'b']);
		// 2026-11-11 18:00 UTC is already 12 November in Jakarta.
		expect(jakartaToday(new Date('2026-11-11T18:00:00Z'))).toBe('2026-11-12');
	});
});

describe('TC-JOB-363 plan gate', () => {
	it('tells the plan refusal from the role refusal', () => {
		const plan = new ApiError({ status: 403, code: 'FORBIDDEN', message: 'plan' });
		const role = new ApiError({ status: 403, code: 'ROLE_NOT_ALLOWED', message: 'role' });
		expect(isNoTalentPlan(plan)).toBe(true);
		expect(isNoTalentPlan(role)).toBe(false);
		expect(isRoleRefused(role)).toBe(true);
		expect(isNoTalentPlan(new Error('x'))).toBe(false);
	});
});

describe('TC-JOB-362 seeker invitations', () => {
	it('offers the answer only for a sent invitation', () => {
		expect(canRespond(invitation())).toBe(true);
		for (const status of ['accepted', 'declined', 'expired'] as const) {
			expect(canRespond(invitation({ status }))).toBe(false);
		}
	});

	it('offers to apply only to an active job not applied to, unless declined or expired', () => {
		expect(canApply(invitation())).toBe(true);
		expect(canApply(invitation({ status: 'accepted' }))).toBe(true);
		expect(canApply(invitation({ applied: true }))).toBe(false);
		expect(canApply(invitation({ status: 'declined' }))).toBe(false);
		expect(canApply(invitation({ status: 'expired' }))).toBe(false);
		expect(canApply(invitation({ job: { ...invitation().job, status: 'closed' } }))).toBe(false);
	});
});
