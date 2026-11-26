import { describe, expect, it } from 'vitest';
import { needsAction, onboardingProgress, onboardingSteps, postsRemaining } from './model';

// TC-UX-501 (U5, UI-05, H-07, employer-02, design doc §B.9): the employer dashboard derives its
// status from the existing endpoints only. The onboarding checklist reads the organization, the
// job status counts and the members; "Perlu tindakan" lists real counts with their links; a
// number the contract does not give stays unknown (null), never a guessed 0.

const counts = (c: Partial<Record<'draft' | 'active' | 'closed' | 'expired', number>> = {}) => ({
	draft: 0,
	active: 0,
	closed: 0,
	expired: 0,
	...c
});

const org = (o: Partial<{ description: string | null; logo_url: string | null }> = {}) => ({
	description: null,
	logo_url: null,
	verification_status: 'unverified' as const,
	...o
});

describe('TC-UX-501 onboarding checklist from real data', () => {
	it('TC-UX-501 lists the four steps in order, none done for a new organization', () => {
		const steps = onboardingSteps({
			organization: org(),
			counts: counts(),
			members: 1,
			invitations: 0
		});
		expect(steps.map((s) => s.key)).toEqual(['profile', 'verification', 'first_job', 'team']);
		expect(steps.map((s) => s.state)).toEqual(['todo', 'todo', 'todo', 'todo']);
		expect(onboardingProgress(steps)).toEqual({ done: 0, total: 4, percent: 0 });
	});

	it('TC-UX-501 the profile step needs both a description and a logo', () => {
		const only = (o: Parameters<typeof org>[0]) =>
			onboardingSteps({ organization: org(o), counts: counts(), members: 1, invitations: 0 })[0]
				.state;
		expect(only({ description: 'Kami membangun produk.' })).toBe('todo');
		expect(only({ logo_url: 'https://cdn.example/logo.png' })).toBe('todo');
		expect(only({ description: '   ', logo_url: 'https://cdn.example/logo.png' })).toBe('todo');
		expect(only({ description: 'Kami membangun.', logo_url: 'https://cdn.example/l.png' })).toBe(
			'done'
		);
	});

	it('TC-UX-501 verification is done only when verified; pending is in review', () => {
		const state = (status: 'unverified' | 'pending' | 'verified' | 'rejected') =>
			onboardingSteps({
				organization: { ...org(), verification_status: status },
				counts: counts(),
				members: 1,
				invitations: 0
			})[1].state;
		expect(state('unverified')).toBe('todo');
		expect(state('rejected')).toBe('todo');
		expect(state('pending')).toBe('in_review');
		expect(state('verified')).toBe('done');
	});

	it('TC-UX-501 the first job counts a published job (active, closed or expired), not a draft', () => {
		const state = (c: Parameters<typeof counts>[0]) =>
			onboardingSteps({ organization: org(), counts: counts(c), members: 1, invitations: 0 })[2]
				.state;
		expect(state({ draft: 3 })).toBe('todo');
		expect(state({ active: 1 })).toBe('done');
		expect(state({ closed: 1 })).toBe('done');
		expect(state({ expired: 1 })).toBe('done');
	});

	it('TC-UX-501 a teammate is a second member or a pending invitation; unknown is not done', () => {
		const state = (members: number | null, invitations: number | null) =>
			onboardingSteps({ organization: org(), counts: counts(), members, invitations }).find(
				(s) => s.key === 'team'
			)?.state;
		expect(state(1, 0)).toBe('todo');
		expect(state(2, 0)).toBe('done');
		expect(state(1, 1)).toBe('done');
		expect(state(1, null)).toBe('todo');
		expect(state(null, 1)).toBe('done');
	});

	it('TC-UX-501 an unknown member count leaves the teammate step out instead of guessing it', () => {
		const steps = onboardingSteps({
			organization: org(),
			counts: counts(),
			members: null,
			invitations: null
		});
		expect(steps.map((s) => s.key)).toEqual(['profile', 'verification', 'first_job']);
	});

	it('TC-UX-501 progress counts done steps as a whole percentage', () => {
		const steps = onboardingSteps({
			organization: { description: 'x', logo_url: 'y', verification_status: 'pending' },
			counts: counts({ active: 2 }),
			members: 1,
			invitations: 0
		});
		expect(onboardingProgress(steps)).toEqual({ done: 2, total: 4, percent: 50 });
	});
});

describe('TC-UX-501 posts remaining', () => {
	const ent = (e: Partial<{ unlimited_posts: boolean; sub: number; credits: number }>) => ({
		unlimited_posts: e.unlimited_posts ?? false,
		subscription_posts_remaining: e.sub ?? 0,
		post_credits_remaining: e.credits ?? 0
	});

	it('TC-UX-501 adds the subscription posts and the post credits', () => {
		expect(postsRemaining(ent({ sub: 2, credits: 1 }))).toBe(3);
		expect(postsRemaining(ent({}))).toBe(0);
	});

	it('TC-UX-501 the campus partnership plan is unlimited, never a number', () => {
		expect(postsRemaining(ent({ unlimited_posts: true, sub: 0 }))).toBe('unlimited');
	});
});

describe('TC-UX-501 needs action', () => {
	const job = (id: string, title: string) => ({ id, title });

	it('TC-UX-501 lists unreviewed applicants per job (most first), drafts, quota and a rejection', () => {
		const items = needsAction({
			unreviewed: [
				{ job: job('j1', 'Data Analyst'), count: 3 },
				{ job: job('j2', 'Backend Engineer'), count: 12 },
				{ job: job('j3', 'Desainer'), count: 0 }
			],
			counts: counts({ draft: 2 }),
			posts: 0,
			verification: 'rejected'
		});
		expect(items).toEqual([
			{
				kind: 'unreviewed',
				count: 12,
				title: 'Backend Engineer',
				href: '/employer/applicants/j2?status=submitted'
			},
			{
				kind: 'unreviewed',
				count: 3,
				title: 'Data Analyst',
				href: '/employer/applicants/j1?status=submitted'
			},
			{ kind: 'drafts', count: 2, href: '/employer/jobs?status=draft' },
			{ kind: 'quota', href: '/employer/billing' },
			{ kind: 'verification_rejected', href: '/employer/organization#verification' }
		]);
	});

	it('TC-UX-501 lists nothing when nothing waits, and never a quota item for an unknown or unlimited quota', () => {
		const base = {
			unreviewed: [],
			counts: counts({ active: 4 }),
			verification: 'verified' as const
		};
		expect(needsAction({ ...base, posts: 5 })).toEqual([]);
		expect(needsAction({ ...base, posts: 'unlimited' })).toEqual([]);
		expect(needsAction({ ...base, posts: null })).toEqual([]);
	});
});
