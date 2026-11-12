import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
import { api } from '#lib/api/index.js';
import type { MyJob } from '#lib/features/jobs-manage/types.js';
import { INVITATIONS_PER_PAGE, talentQuery } from './params';
import type {
	CandidateInvitation,
	InvitationAnswer,
	InvitationPage,
	SentInvitation,
	TalentFilter,
	TalentPage
} from './types';

export const talentKeys = {
	all: ['talent'] as const,
	search: (f: TalentFilter) =>
		[
			'talent',
			'search',
			f.q.trim(),
			f.skill?.id ?? null,
			f.badgeSkill?.id ?? null,
			f.minAtsScore,
			f.city.trim(),
			f.employmentType,
			f.experienceLevel,
			f.page
		] as const,
	openJobs: ['talent', 'open-jobs'] as const,
	invitations: ['talent', 'invitations'] as const,
	invitationPage: (page: number) => ['talent', 'invitations', page] as const
};

function data<T>(res: { data?: { data: T } }): T {
	if (!res.data) throw new Error('empty talent response');
	return res.data.data;
}

/** Whether two query keys differ only by their last entry (the page). */
function samePagedList(a: readonly unknown[], b: readonly unknown[]): boolean {
	return a.length === b.length && a.slice(0, -1).every((v, i) => v === b[i]);
}

function keepPage<T>(key: readonly unknown[]) {
	return (prev: T | undefined, prevQuery?: { queryKey: readonly unknown[] }) =>
		prevQuery && samePagedList(prevQuery.queryKey, key) ? prev : undefined;
}

/** `GET /talent-pool` (FR-361, FR-363): one page of opted-in candidates. */
export function createTalentSearchQuery(filter: () => TalentFilter) {
	return createQuery(() => {
		const f = filter();
		const key = talentKeys.search(f);
		return {
			queryKey: key,
			queryFn: async (): Promise<TalentPage> => {
				const res = await api.GET('/talent-pool', { params: { query: talentQuery(f) } });
				if (!res.data) throw new Error('empty talent response');
				return { items: res.data.data, meta: res.data.meta };
			},
			placeholderData: keepPage<TalentPage>(key),
			// A plan refusal or a role refusal does not change on a retry.
			retry: false
		};
	});
}

/**
 * The company's active jobs an invitation can name (`GET /jobs/my?status=active`, up to 100).
 * Loaded only while the invite dialog is open.
 */
export function createOpenJobsQuery(enabled: () => boolean) {
	return createQuery(() => ({
		queryKey: talentKeys.openJobs,
		queryFn: async (): Promise<MyJob[]> => {
			const res = await api.GET('/jobs/my', {
				params: { query: { status: 'active', per_page: 100 } }
			});
			if (!res.data) throw new Error('empty job response');
			return res.data.data;
		},
		// Read again on every opening, so a job published or closed meanwhile is current.
		staleTime: 0,
		enabled: enabled()
	}));
}

/** The result of an invitation: a new one, or the one already sent (idempotent). */
export interface InviteResult {
	invitation: SentInvitation;
	created: boolean;
}

/** `POST /talent-pool/{user_id}/invite` (FR-362). */
export function createInvite() {
	return createMutation(() => ({
		mutationFn: async (v: {
			userId: string;
			jobId: string;
			message: string | null;
		}): Promise<InviteResult> => {
			const res = await api.POST('/talent-pool/{user_id}/invite', {
				params: { path: { user_id: v.userId } },
				body: { job_id: v.jobId, message: v.message }
			});
			return { invitation: data(res), created: res.response.status === 201 };
		}
	}));
}

/** `GET /talent-pool/invitations` (FR-362): the seeker's invitations, newest first. */
export function createMyInvitationsQuery(page: () => number) {
	return createQuery(() => {
		const p = page();
		const key = talentKeys.invitationPage(p);
		return {
			queryKey: key,
			queryFn: async (): Promise<InvitationPage> => {
				const res = await api.GET('/talent-pool/invitations', {
					params: { query: { page: p, per_page: INVITATIONS_PER_PAGE } }
				});
				if (!res.data) throw new Error('empty talent response');
				return { items: res.data.data, meta: res.data.meta };
			},
			placeholderData: keepPage<InvitationPage>(key),
			refetchOnWindowFocus: true
		};
	});
}

/** `PATCH /talent-pool/invitations/{invitation_id}` (FR-362): accept or decline. */
export function createRespondInvitation() {
	const client = useQueryClient();
	return createMutation(() => ({
		mutationFn: async (v: { id: string; status: InvitationAnswer }): Promise<CandidateInvitation> =>
			data(
				await api.PATCH('/talent-pool/invitations/{invitation_id}', {
					params: { path: { invitation_id: v.id } },
					body: { status: v.status }
				})
			),
		onSettled: () => client.invalidateQueries({ queryKey: talentKeys.invitations })
	}));
}
