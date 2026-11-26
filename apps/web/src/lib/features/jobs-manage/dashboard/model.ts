import type { Organization, VerificationStatus } from '#lib/features/organization/types.js';
import type { MyJobsMeta, PublishEntitlements } from '../types';

/**
 * The status model of the employer dashboard (UI-05, H-07, design doc §B.9). Everything is
 * derived from data the existing endpoints return; a value they do not give stays `null` and its
 * card or item is left out, never filled with a guessed number.
 */

export type JobStatusCounts = MyJobsMeta['status_counts'];

export type OnboardingKey = 'profile' | 'verification' | 'first_job' | 'team';
export type OnboardingState = 'done' | 'in_review' | 'todo';

export interface OnboardingStep {
	key: OnboardingKey;
	state: OnboardingState;
	/** Unlocalized path of the page where the step is done. */
	href: string;
}

export interface OnboardingInput {
	organization: Pick<Organization, 'description' | 'logo_url' | 'verification_status'>;
	counts: JobStatusCounts;
	/** Members of the organization, or null while unknown. */
	members: number | null;
	/** Pending invitations, or null when unknown (only managers may read them). */
	invitations: number | null;
}

/**
 * The "Mulai di FINDME" checklist: profile, verification, first published job, a teammate. The
 * teammate step is left out while the member count is unknown (and no invitation shows it done).
 */
export function onboardingSteps(input: OnboardingInput): OnboardingStep[] {
	const { organization: o, counts } = input;
	const profile = Boolean(o.description?.trim()) && Boolean(o.logo_url);
	const published = counts.active + counts.closed + counts.expired > 0;
	const invited = (input.invitations ?? 0) > 0;
	const team = (input.members ?? 0) > 1 || invited;
	const teamKnown = input.members !== null || invited;
	const verification: OnboardingState =
		o.verification_status === 'verified'
			? 'done'
			: o.verification_status === 'pending'
				? 'in_review'
				: 'todo';
	return [
		{ key: 'profile', state: profile ? 'done' : 'todo', href: '/employer/organization' },
		{ key: 'verification', state: verification, href: '/employer/organization#verification' },
		{
			key: 'first_job',
			state: published ? 'done' : 'todo',
			href: counts.draft > 0 ? '/employer/jobs?status=draft' : '/employer/jobs/new'
		},
		...(teamKnown
			? [
					{
						key: 'team' as const,
						state: team ? ('done' as const) : ('todo' as const),
						href: '/employer/organization#members'
					}
				]
			: [])
	];
}

export function onboardingProgress(steps: OnboardingStep[]): {
	done: number;
	total: number;
	percent: number;
} {
	const done = steps.filter((s) => s.state === 'done').length;
	const total = steps.length;
	return { done, total, percent: total === 0 ? 0 : Math.round((done / total) * 100) };
}

/** Job posts the organization can still publish (FR-304), or "unlimited" on the campus plan. */
export function postsRemaining(
	e: Pick<
		PublishEntitlements,
		'unlimited_posts' | 'subscription_posts_remaining' | 'post_credits_remaining'
	>
): number | 'unlimited' {
	if (e.unlimited_posts) return 'unlimited';
	return e.subscription_posts_remaining + e.post_credits_remaining;
}

export type ActionItem =
	| { kind: 'unreviewed'; count: number; title: string; href: string }
	| { kind: 'drafts'; count: number; href: string }
	| { kind: 'quota'; href: string }
	| { kind: 'verification_rejected'; href: string };

export interface ActionInput {
	/** Applicants still "submitted" (not reviewed) per job, from `meta.total` of each list. */
	unreviewed: { job: { id: string; title: string }; count: number }[];
	counts: JobStatusCounts;
	/** Posts left, "unlimited", or null when unknown. */
	posts: number | 'unlimited' | null;
	verification: VerificationStatus;
}

/** "Perlu tindakan": what waits for the employer, most applicants first, each with its link. */
export function needsAction(input: ActionInput): ActionItem[] {
	const items: ActionItem[] = input.unreviewed
		.filter((u) => u.count > 0)
		.sort((a, b) => b.count - a.count)
		.map((u) => ({
			kind: 'unreviewed' as const,
			count: u.count,
			title: u.job.title,
			href: `/employer/applicants/${u.job.id}?status=submitted`
		}));
	if (input.counts.draft > 0) {
		items.push({ kind: 'drafts', count: input.counts.draft, href: '/employer/jobs?status=draft' });
	}
	if (input.posts === 0) items.push({ kind: 'quota', href: '/employer/billing' });
	if (input.verification === 'rejected') {
		items.push({ kind: 'verification_rejected', href: '/employer/organization#verification' });
	}
	return items;
}
