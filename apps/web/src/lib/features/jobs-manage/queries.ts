import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
import { api } from '#lib/api/index.js';
import type {
	Job,
	JobCategory,
	JobCreate,
	JobStatus,
	JobUpdate,
	MyJobPage,
	MyJobsSort,
	PublishEntitlements
} from './types';

export const jobKeys = {
	all: ['jobs-manage'] as const,
	lists: ['jobs-manage', 'list'] as const,
	list: (status: JobStatus | null, sort: MyJobsSort, page: number) =>
		['jobs-manage', 'list', status, sort, page] as const,
	job: (id: string) => ['jobs-manage', 'job', id] as const,
	entitlements: ['jobs-manage', 'entitlements'] as const,
	categories: ['categories'] as const
};

/** Page size of the my-jobs table. */
export const PER_PAGE = 10;

function data<T>(res: { data?: { data: T } }): T {
	if (!res.data) throw new Error('empty job response');
	return res.data.data;
}

/** `GET /jobs/my` (FR-306): one page, filtered by status and sorted. */
export function createMyJobsQuery(
	params: () => { status: JobStatus | null; sort: MyJobsSort; page: number }
) {
	return createQuery(() => {
		const p = params();
		return {
			queryKey: jobKeys.list(p.status, p.sort, p.page),
			queryFn: async (): Promise<MyJobPage> => {
				const res = await api.GET('/jobs/my', {
					params: {
						query: {
							...(p.status ? { status: p.status } : {}),
							sort: p.sort,
							page: p.page,
							per_page: PER_PAGE
						}
					}
				});
				if (!res.data) throw new Error('empty job response');
				return { items: res.data.data, meta: res.data.meta };
			},
			// Paging keeps the current page on screen while the next one loads; another status
			// or sort never shows the previous list's jobs (same rule as the notification list).
			placeholderData: (
				prev: MyJobPage | undefined,
				prevQuery?: { queryKey: readonly unknown[] }
			) => (prevQuery && sameList(prevQuery.queryKey, p.status, p.sort) ? prev : undefined),
			refetchOnWindowFocus: true
		};
	});
}

/** Whether a my-jobs query key has the same status and sort (any page). */
export function sameList(
	key: readonly unknown[],
	status: JobStatus | null,
	sort: MyJobsSort
): boolean {
	return (
		key[0] === jobKeys.lists[0] &&
		key[1] === jobKeys.lists[1] &&
		key[2] === status &&
		key[3] === sort
	);
}

/** `GET /jobs/{job_id}` for the editor. */
export function createJobQuery(id: () => string) {
	return createQuery(() => {
		const jobId = id();
		return {
			queryKey: jobKeys.job(jobId),
			queryFn: async (): Promise<Job> =>
				data(await api.GET('/jobs/{job_id}', { params: { path: { job_id: jobId } } })),
			enabled: jobId !== ''
		};
	});
}

/** `GET /categories` (public tree); it rarely changes. */
export function createCategoriesQuery() {
	return createQuery(() => ({
		queryKey: jobKeys.categories,
		queryFn: async (): Promise<JobCategory[]> => data(await api.GET('/categories')),
		staleTime: 60 * 60_000
	}));
}

/** `GET /jobs/entitlements`: posts left and premium flags (FR-304, FR-307, FR-308). */
export function createEntitlementsQuery(enabled: () => boolean = () => true) {
	return createQuery(() => ({
		queryKey: jobKeys.entitlements,
		queryFn: async (): Promise<PublishEntitlements> => data(await api.GET('/jobs/entitlements')),
		enabled: enabled(),
		staleTime: 0
	}));
}

/**
 * Every job change stores the returned job and refreshes the lists and the entitlements (a
 * publish consumes a post).
 */
function jobMutation<V>(fn: (v: V) => Promise<Job>) {
	const client = useQueryClient();
	return createMutation(() => ({
		mutationFn: fn,
		onSuccess: (j: Job) => client.setQueryData(jobKeys.job(j.id), j),
		onSettled: () =>
			Promise.all([
				client.invalidateQueries({ queryKey: jobKeys.lists }),
				client.invalidateQueries({ queryKey: jobKeys.entitlements })
			])
	}));
}

/** `POST /jobs` (FR-301). */
export function createCreateJob() {
	return jobMutation(async (body: JobCreate) => data(await api.POST('/jobs', { body })));
}

/** `PATCH /jobs/{job_id}` (FR-302). */
export function createUpdateJob() {
	return jobMutation(async (v: { id: string; body: JobUpdate }) =>
		data(await api.PATCH('/jobs/{job_id}', { params: { path: { job_id: v.id } }, body: v.body }))
	);
}

/** `POST /jobs/{job_id}/publish` (FR-304). */
export function createPublishJob() {
	return jobMutation(async (id: string) =>
		data(await api.POST('/jobs/{job_id}/publish', { params: { path: { job_id: id } } }))
	);
}

/** `POST /jobs/{job_id}/close` (FR-305). */
export function createCloseJob() {
	return jobMutation(async (id: string) =>
		data(await api.POST('/jobs/{job_id}/close', { params: { path: { job_id: id } } }))
	);
}

/** `POST /jobs/{job_id}/duplicate` (FR-309). */
export function createDuplicateJob() {
	return jobMutation(async (id: string) =>
		data(await api.POST('/jobs/{job_id}/duplicate', { params: { path: { job_id: id } } }))
	);
}

/** `DELETE /jobs/{job_id}` (FR-303). */
export function createDeleteJob() {
	const client = useQueryClient();
	return createMutation(() => ({
		mutationFn: async (id: string) => {
			await api.DELETE('/jobs/{job_id}', { params: { path: { job_id: id } } });
			return id;
		},
		onSuccess: (id: string) => client.removeQueries({ queryKey: jobKeys.job(id) }),
		onSettled: () => client.invalidateQueries({ queryKey: jobKeys.lists })
	}));
}
