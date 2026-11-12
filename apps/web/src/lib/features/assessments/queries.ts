import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
import { api } from '#lib/api/index.js';
import { profileKeys } from '#lib/features/profile/queries.js';
import { getLocale } from '#lib/paraglide/runtime.js';
import type { Answers, Assessment, AssessmentResult, AssessmentSession, Badge } from './types';

export const assessKeys = {
	all: ['assessments'] as const,
	list: (skillId: string | null) => ['assessments', 'list', skillId] as const,
	badges: ['assessments', 'badges'] as const
};

function data<T>(res: { data?: { data: T } }): T {
	if (!res.data) throw new Error('empty assessment response');
	return res.data.data;
}

/** `GET /ai/assessments` (FR-631, FR-636): one assessment per profile skill. */
export function createAssessmentsQuery(skillId: () => string | null) {
	return createQuery(() => {
		const id = skillId();
		return {
			queryKey: assessKeys.list(id),
			queryFn: async (): Promise<Assessment[]> =>
				data(
					await api.GET('/ai/assessments', {
						params: { query: id ? { skill_id: id } : {} }
					})
				)
		};
	});
}

/** `GET /ai/badges` (FR-637): the seeker's badges, newest first. */
export function createBadgesQuery() {
	return createQuery(() => ({
		queryKey: assessKeys.badges,
		queryFn: async (): Promise<Badge[]> => data(await api.GET('/ai/badges'))
	}));
}

/**
 * `POST /ai/assessments/{id}/start` (FR-632): opens a timed session, or returns the open one.
 * The questions are written in the UI language (ADR-0024 §6).
 */
export function createStartAssessment() {
	const client = useQueryClient();
	return createMutation(() => ({
		mutationFn: async (assessmentId: string): Promise<AssessmentSession> =>
			data(
				await api.POST('/ai/assessments/{assessment_id}/start', {
					params: {
						path: { assessment_id: assessmentId },
						header: { 'Accept-Language': getLocale() }
					}
				})
			),
		onSettled: () => client.invalidateQueries({ queryKey: assessKeys.all })
	}));
}

/**
 * `POST /ai/assessments/{id}/submit` (FR-633–FR-635): grades the open session. A pass verifies
 * the profile skill, so the profile's skills (and its preview) are read again too.
 */
export function createSubmitAssessment() {
	const client = useQueryClient();
	return createMutation(() => ({
		mutationFn: async (v: {
			assessmentId: string;
			sessionId: string;
			answers: Answers;
		}): Promise<AssessmentResult> =>
			data(
				await api.POST('/ai/assessments/{assessment_id}/submit', {
					params: { path: { assessment_id: v.assessmentId } },
					body: { session_id: v.sessionId, answers: v.answers }
				})
			),
		onSettled: () =>
			Promise.all([
				client.invalidateQueries({ queryKey: assessKeys.all }),
				client.invalidateQueries({ queryKey: profileKeys.skills })
			])
	}));
}
