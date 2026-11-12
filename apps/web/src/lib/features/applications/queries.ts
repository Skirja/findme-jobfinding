import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
import { api } from '#lib/api/index.js';
import { applicantsQuery, myApplicationsQuery, rangeQuery, validRange } from './params';
import type {
	ApplicantPage,
	ApplicantsFilter,
	ApplicationCreated,
	ApplicationStatusChange,
	ApplyRequest,
	DateRange,
	FunnelAnalytics,
	ListingAnalytics,
	MyApplicationDetail,
	MyApplicationPage,
	MyApplicationsFilter,
	OrganizationAnalytics,
	TargetStatus
} from './types';

export const appKeys = {
	all: ['applications'] as const,
	mine: ['applications', 'mine'] as const,
	myList: (f: MyApplicationsFilter) => ['applications', 'mine', f.status, f.sort, f.page] as const,
	detail: (id: string) => ['applications', 'detail', id] as const,
	applicants: (jobId: string) => ['applications', 'applicants', jobId] as const,
	applicantList: (jobId: string, f: ApplicantsFilter) =>
		[
			'applications',
			'applicants',
			jobId,
			f.status,
			f.sort,
			f.skillId,
			f.minAtsScore,
			f.badgeSkillId,
			f.page
		] as const,
	analytics: ['analytics'] as const
};

function data<T>(res: { data?: { data: T } }): T {
	if (!res.data) throw new Error('empty application response');
	return res.data.data;
}

/**
 * Whether two query keys differ only by their last entry (the page): paging keeps the current
 * page on screen while the next one loads, another filter never shows the previous rows.
 */
export function samePagedList(a: readonly unknown[], b: readonly unknown[]): boolean {
	return a.length === b.length && a.slice(0, -1).every((v, i) => v === b[i]);
}

function keepPage<T>(key: readonly unknown[]) {
	return (prev: T | undefined, prevQuery?: { queryKey: readonly unknown[] }) =>
		prevQuery && samePagedList(prevQuery.queryKey, key) ? prev : undefined;
}

/** `GET /applications` (FR-334): the seeker's applications, filtered, sorted and paged. */
export function createMyApplicationsQuery(filter: () => MyApplicationsFilter) {
	return createQuery(() => {
		const f = filter();
		const key = appKeys.myList(f);
		return {
			queryKey: key,
			queryFn: async (): Promise<MyApplicationPage> => {
				const res = await api.GET('/applications', {
					params: { query: myApplicationsQuery(f) }
				});
				if (!res.data) throw new Error('empty application response');
				return { items: res.data.data, meta: res.data.meta };
			},
			placeholderData: keepPage<MyApplicationPage>(key),
			refetchOnWindowFocus: true
		};
	});
}

/**
 * `GET /applications?job_id=` (FR-333): the seeker's application to one job, or null, so the
 * job page shows "already applied" after a reload.
 */
export function createApplicationForJobQuery(jobId: () => string, enabled: () => boolean) {
	return createQuery(() => {
		const id = jobId();
		return {
			queryKey: [...appKeys.mine, 'job', id] as const,
			queryFn: async (): Promise<{ id: string } | null> => {
				const res = await api.GET('/applications', {
					params: { query: { job_id: id, per_page: 1 } }
				});
				if (!res.data) throw new Error('empty application response');
				const first = res.data.data[0];
				return first ? { id: first.id } : null;
			},
			enabled: enabled() && id !== ''
		};
	});
}

/** `GET /applications/{application_id}` (FR-335). */
export function createMyApplicationQuery(id: () => string) {
	return createQuery(() => {
		const appId = id();
		return {
			queryKey: appKeys.detail(appId),
			queryFn: async (): Promise<MyApplicationDetail> =>
				data(
					await api.GET('/applications/{application_id}', {
						params: { path: { application_id: appId } }
					})
				),
			enabled: appId !== '',
			refetchOnWindowFocus: true
		};
	});
}

/** `GET /jobs/{job_id}/applicants` (FR-336). */
export function createApplicantsQuery(jobId: () => string, filter: () => ApplicantsFilter) {
	return createQuery(() => {
		const id = jobId();
		const f = filter();
		const key = appKeys.applicantList(id, f);
		return {
			queryKey: key,
			queryFn: async (): Promise<ApplicantPage> => {
				const res = await api.GET('/jobs/{job_id}/applicants', {
					params: { path: { job_id: id }, query: applicantsQuery(f) }
				});
				if (!res.data) throw new Error('empty application response');
				return { items: res.data.data, meta: res.data.meta };
			},
			placeholderData: keepPage<ApplicantPage>(key),
			enabled: id !== '',
			refetchOnWindowFocus: true
		};
	});
}

/**
 * Apply or quick apply (FR-331, FR-332) with an `Idempotency-Key`: a double click or a retry
 * with the same key replays the first `201` instead of failing with `409 ALREADY_APPLIED`.
 */
export function createApply() {
	const client = useQueryClient();
	return createMutation(() => ({
		mutationFn: async (v: {
			jobId: string;
			key: string;
			body: ApplyRequest | null;
		}): Promise<ApplicationCreated> => {
			const params = {
				path: { job_id: v.jobId },
				header: { 'Idempotency-Key': v.key }
			};
			return v.body
				? data(await api.POST('/jobs/{job_id}/apply', { params, body: v.body }))
				: data(await api.POST('/jobs/{job_id}/quick-apply', { params }));
		},
		onSuccess: () => client.invalidateQueries({ queryKey: appKeys.mine })
	}));
}

/** Refreshes the applicant lists and the analytics, whose funnel counts statuses. */
function useRefreshApplicants() {
	const client = useQueryClient();
	return () =>
		Promise.all([
			client.invalidateQueries({ queryKey: ['applications', 'applicants'] }),
			client.invalidateQueries({ queryKey: appKeys.analytics })
		]);
}

/** `PATCH /applications/{application_id}/status` (FR-337). */
export function createUpdateStatus() {
	const refresh = useRefreshApplicants();
	return createMutation(() => ({
		mutationFn: async (v: { id: string; status: TargetStatus }): Promise<ApplicationStatusChange> =>
			data(
				await api.PATCH('/applications/{application_id}/status', {
					params: { path: { application_id: v.id } },
					body: { status: v.status }
				})
			),
		onSettled: refresh
	}));
}

/** `PATCH /applications/bulk-status` (FR-339): all or nothing. */
export function createBulkStatus() {
	const refresh = useRefreshApplicants();
	return createMutation(() => ({
		mutationFn: async (v: {
			ids: string[];
			status: TargetStatus;
		}): Promise<ApplicationStatusChange[]> =>
			data(
				await api.PATCH('/applications/bulk-status', {
					body: { application_ids: v.ids, status: v.status }
				})
			),
		onSettled: refresh
	}));
}

/**
 * `GET /applications/{application_id}/resume`: a 5-minute presigned URL of the resume copy
 * stored at apply time (FR-341). Fetched on demand, never cached.
 */
export async function fetchResumeUrl(applicationId: string): Promise<string> {
	return data(
		await api.GET('/applications/{application_id}/resume', {
			params: { path: { application_id: applicationId } }
		})
	).url;
}

/** `GET /analytics/organization`: lifetime totals. */
export function createOrganizationAnalyticsQuery() {
	return createQuery(() => ({
		queryKey: [...appKeys.analytics, 'organization'] as const,
		queryFn: async (): Promise<OrganizationAnalytics> =>
			data(await api.GET('/analytics/organization'))
	}));
}

/** `GET /analytics/funnel` in the date range. */
export function createFunnelQuery(range: () => DateRange) {
	return createQuery(() => {
		const r = range();
		return {
			queryKey: [...appKeys.analytics, 'funnel', r.start, r.end] as const,
			queryFn: async (): Promise<FunnelAnalytics> =>
				data(await api.GET('/analytics/funnel', { params: { query: rangeQuery(r) } })),
			enabled: validRange(r)
		};
	});
}

/** `GET /analytics/listings` in the date range. */
export function createListingsQuery(range: () => DateRange) {
	return createQuery(() => {
		const r = range();
		return {
			queryKey: [...appKeys.analytics, 'listings', r.start, r.end] as const,
			queryFn: async (): Promise<ListingAnalytics[]> =>
				data(await api.GET('/analytics/listings', { params: { query: rangeQuery(r) } })),
			enabled: validRange(r)
		};
	});
}
