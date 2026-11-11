import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
import { api } from '#lib/api/index.js';
import { getLocale } from '#lib/paraglide/runtime.js';
import type { CareerPath, HistoryPage, ResumeAnalysis } from './types';

/** Page size of the AI history lists (contract default; ADR-0024 §9). */
export const HISTORY_PER_PAGE = 10;

export const aiKeys = {
	all: ['ai'] as const,
	analyses: ['ai', 'analyses'] as const,
	analysisPage: (page: number) => ['ai', 'analyses', 'page', page] as const,
	analysis: (id: string) => ['ai', 'analyses', 'one', id] as const,
	paths: ['ai', 'paths'] as const,
	pathPage: (page: number) => ['ai', 'paths', 'page', page] as const,
	path: (id: string) => ['ai', 'paths', 'one', id] as const
};

/** The generated text is written in the UI language (ADR-0024 §6). */
function languageHeaders(): { 'Accept-Language': string } {
	return { 'Accept-Language': getLocale() };
}

function data<T>(res: { data?: { data: T } }): T {
	if (!res.data) throw new Error('empty AI response');
	return res.data.data;
}

/** `GET /ai/resume-analyses` (FR-616): a page of the seeker's analyses, newest first. */
export function createAnalysesQuery(page: () => number) {
	return createQuery(() => {
		const p = page();
		return {
			queryKey: aiKeys.analysisPage(p),
			queryFn: async (): Promise<HistoryPage<ResumeAnalysis>> => {
				const res = await api.GET('/ai/resume-analyses', {
					params: { query: { page: p, per_page: HISTORY_PER_PAGE } }
				});
				if (!res.data) throw new Error('empty AI response');
				return { items: res.data.data, meta: res.data.meta };
			},
			placeholderData: (prev: HistoryPage<ResumeAnalysis> | undefined) => prev
		};
	});
}

/** `GET /ai/resume-analyses/{id}` (FR-616): one analysis, for a link from the history. */
export function createAnalysisQuery(id: () => string | null) {
	return createQuery(() => {
		const v = id();
		return {
			queryKey: aiKeys.analysis(v ?? ''),
			enabled: v !== null,
			queryFn: async (): Promise<ResumeAnalysis> =>
				data(
					await api.GET('/ai/resume-analyses/{analysis_id}', {
						params: { path: { analysis_id: v ?? '' } }
					})
				)
		};
	});
}

/** `POST /ai/resume-analyze` (FR-611–FR-617). */
export function createAnalyzeResume() {
	const client = useQueryClient();
	return createMutation(() => ({
		mutationFn: async (resumeId: string): Promise<ResumeAnalysis> =>
			data(
				await api.POST('/ai/resume-analyze', {
					body: { resume_id: resumeId },
					params: { header: languageHeaders() }
				})
			),
		onSuccess: (a) => {
			client.setQueryData(aiKeys.analysis(a.id), a);
			return client.invalidateQueries({ queryKey: aiKeys.analyses });
		}
	}));
}

/** `GET /ai/career-paths` (FR-625): a page of the seeker's career paths, newest first. */
export function createCareerPathsQuery(page: () => number) {
	return createQuery(() => {
		const p = page();
		return {
			queryKey: aiKeys.pathPage(p),
			queryFn: async (): Promise<HistoryPage<CareerPath>> => {
				const res = await api.GET('/ai/career-paths', {
					params: { query: { page: p, per_page: HISTORY_PER_PAGE } }
				});
				if (!res.data) throw new Error('empty AI response');
				return { items: res.data.data, meta: res.data.meta };
			},
			placeholderData: (prev: HistoryPage<CareerPath> | undefined) => prev
		};
	});
}

/** `GET /ai/career-paths/{id}` (FR-625). */
export function createCareerPathQuery(id: () => string | null) {
	return createQuery(() => {
		const v = id();
		return {
			queryKey: aiKeys.path(v ?? ''),
			enabled: v !== null,
			queryFn: async (): Promise<CareerPath> =>
				data(
					await api.GET('/ai/career-paths/{career_path_id}', {
						params: { path: { career_path_id: v ?? '' } }
					})
				)
		};
	});
}

/** `POST /ai/career-guide` (FR-621–FR-625). */
export function createCareerGuide() {
	const client = useQueryClient();
	return createMutation(() => ({
		mutationFn: async (targetRole: string): Promise<CareerPath> =>
			data(
				await api.POST('/ai/career-guide', {
					body: { target_role: targetRole },
					params: { header: languageHeaders() }
				})
			),
		onSuccess: (p) => {
			client.setQueryData(aiKeys.path(p.id), p);
			return client.invalidateQueries({ queryKey: aiKeys.paths });
		}
	}));
}
