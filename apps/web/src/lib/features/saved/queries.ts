import {
	createMutation,
	createQuery,
	useQueryClient,
	type QueryClient
} from '@tanstack/svelte-query';
import { api } from '#lib/api/index.js';
import { searchKeys } from '#lib/features/job-search/queries.js';
import type { JobDetail, SearchPage } from '#lib/features/job-search/types.js';
import type {
	SavedJobPage,
	SavedJobRef,
	SavedSearch,
	SavedSearchCreate,
	SavedSearchUpdate
} from './types';

/** Page size of the saved jobs (FR-353). */
export const SAVED_PER_PAGE = 20;

export const savedKeys = {
	all: ['saved'] as const,
	jobs: ['saved', 'jobs'] as const,
	jobPage: (page: number) => ['saved', 'jobs', page] as const,
	searches: ['saved', 'searches'] as const
};

function data<T>(res: { data?: { data: T } }): T {
	if (!res.data) throw new Error('empty saved response');
	return res.data.data;
}

/** `GET /saved-jobs` (FR-353): one page of the seeker's saved jobs, newest save first. */
export function createSavedJobsQuery(page: () => number) {
	return createQuery(() => {
		const p = page();
		return {
			queryKey: savedKeys.jobPage(p),
			queryFn: async (): Promise<SavedJobPage> => {
				const res = await api.GET('/saved-jobs', {
					params: { query: { page: p, per_page: SAVED_PER_PAGE } }
				});
				if (!res.data) throw new Error('empty saved response');
				return { items: res.data.data, meta: res.data.meta };
			},
			placeholderData: (prev: SavedJobPage | undefined) => prev,
			refetchOnWindowFocus: true
		};
	});
}

/** Sets `is_saved` of a job in every cached search page and job detail. */
function markSaved(client: QueryClient, jobId: string, saved: boolean) {
	client.setQueriesData<SearchPage>({ queryKey: [...searchKeys.all, 'list'] }, (page) =>
		page
			? {
					...page,
					items: page.items.map((j) => (j.id === jobId ? { ...j, is_saved: saved } : j))
				}
			: page
	);
	client.setQueriesData<JobDetail>({ queryKey: [...searchKeys.all, 'detail'] }, (job) =>
		job && job.id === jobId ? { ...job, is_saved: saved } : job
	);
}

/**
 * Save or unsave a job (FR-351, FR-352). Both calls are idempotent, so the bookmark shows the
 * new state at once and is put back only when the call fails.
 */
export function createToggleSaved() {
	const client = useQueryClient();
	return createMutation(() => ({
		mutationFn: async (v: { jobId: string; save: boolean }): Promise<SavedJobRef | null> => {
			const params = { path: { job_id: v.jobId } };
			if (v.save) return data(await api.POST('/jobs/{job_id}/save', { params }));
			await api.DELETE('/jobs/{job_id}/save', { params });
			return null;
		},
		onMutate: async (v) => {
			// A search or detail fetch already in flight must not land over the new state.
			await client.cancelQueries({ queryKey: searchKeys.all });
			markSaved(client, v.jobId, v.save);
		},
		onError: (_err, v) => markSaved(client, v.jobId, !v.save),
		onSettled: () =>
			Promise.all([
				client.invalidateQueries({ queryKey: savedKeys.jobs }),
				client.invalidateQueries({ queryKey: [...searchKeys.all, 'list'] })
			])
	}));
}

/** `GET /saved-searches` (FR-354, FR-356): all of the seeker's saved searches. */
export function createSavedSearchesQuery() {
	return createQuery(() => ({
		queryKey: savedKeys.searches,
		queryFn: async (): Promise<SavedSearch[]> => data(await api.GET('/saved-searches')),
		refetchOnWindowFocus: true
	}));
}

/** `POST /saved-searches` (FR-354). */
export function createCreateSavedSearch() {
	const client = useQueryClient();
	return createMutation(() => ({
		mutationFn: async (body: SavedSearchCreate): Promise<SavedSearch> =>
			data(await api.POST('/saved-searches', { body })),
		onSuccess: () => client.invalidateQueries({ queryKey: savedKeys.searches })
	}));
}

/** `PATCH /saved-searches/{id}` (FR-356). */
export function createUpdateSavedSearch() {
	const client = useQueryClient();
	return createMutation(() => ({
		mutationFn: async (v: { id: string; body: SavedSearchUpdate }): Promise<SavedSearch> =>
			data(
				await api.PATCH('/saved-searches/{id}', { params: { path: { id: v.id } }, body: v.body })
			),
		onSuccess: (s) =>
			client.setQueryData<SavedSearch[]>(savedKeys.searches, (list) =>
				list?.map((x) => (x.id === s.id ? s : x))
			),
		onError: () => client.invalidateQueries({ queryKey: savedKeys.searches })
	}));
}

/** `DELETE /saved-searches/{id}` (FR-356). */
export function createDeleteSavedSearch() {
	const client = useQueryClient();
	return createMutation(() => ({
		mutationFn: async (id: string): Promise<void> => {
			await api.DELETE('/saved-searches/{id}', { params: { path: { id } } });
		},
		onSettled: () => client.invalidateQueries({ queryKey: savedKeys.searches })
	}));
}
