import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
import { api } from '#lib/api/index.js';
import type {
	AffiliationStatus,
	CampusDashboard,
	CampusPage,
	CampusStats,
	CampusStudent,
	CampusStudentPage,
	Download,
	StudentAffiliation
} from './types';

/** Page size of the campus student list and the campus directory (API §1.6). */
export const CAMPUS_PER_PAGE = 20;

export const campusKeys = {
	all: ['campus'] as const,
	mine: ['campus', 'affiliations'] as const,
	directory: (q: string) => ['campus', 'directory', q] as const,
	dashboard: ['campus', 'dashboard'] as const,
	stats: ['campus', 'stats'] as const,
	students: ['campus', 'students'] as const,
	studentPage: (status: AffiliationStatus | 'all', q: string, page: number) =>
		['campus', 'students', status, q, page] as const,
	evidence: (id: string) => ['campus', 'evidence', id] as const
};

function data<T>(res: { data?: { data: T } }): T {
	if (!res.data) throw new Error('empty campus response');
	return res.data.data;
}

/** `GET /users/student-affiliations` (FR-803): the seeker's requests, newest first. */
export function createMyAffiliationsQuery() {
	return createQuery(() => ({
		queryKey: campusKeys.mine,
		queryFn: async (): Promise<StudentAffiliation[]> =>
			data(await api.GET('/users/student-affiliations'))
	}));
}

/** `GET /organizations/campuses` (public): the first page of campuses matching `q`. */
export function createCampusDirectoryQuery(q: () => string) {
	return createQuery(() => {
		const term = q().trim();
		return {
			queryKey: campusKeys.directory(term),
			queryFn: async (): Promise<CampusPage> => {
				const res = await api.GET('/organizations/campuses', {
					params: { query: { q: term || undefined, per_page: CAMPUS_PER_PAGE } }
				});
				if (!res.data) throw new Error('empty campus response');
				return { items: res.data.data, meta: res.data.meta };
			},
			placeholderData: (prev: CampusPage | undefined) => prev,
			staleTime: 60_000
		};
	});
}

/** The body of `POST /users/student-affiliations`. */
export interface AffiliationBody {
	campus_organization_id: string;
	student_number: string;
	academic_email: string | null;
	evidence_object_key: string;
}

/** `POST /users/student-affiliations` (FR-803). */
export function createSubmitAffiliation() {
	const client = useQueryClient();
	return createMutation(() => ({
		mutationFn: async (body: AffiliationBody): Promise<StudentAffiliation> =>
			data(await api.POST('/users/student-affiliations', { body })),
		onSuccess: () => client.invalidateQueries({ queryKey: campusKeys.mine })
	}));
}

/** `GET /campus/dashboard` (FR-801); `enabled` waits for the caller's organization. */
export function createCampusDashboardQuery(enabled: () => boolean = () => true) {
	return createQuery(() => ({
		enabled: enabled(),
		queryKey: campusKeys.dashboard,
		queryFn: async (): Promise<CampusDashboard> => data(await api.GET('/campus/dashboard'))
	}));
}

/** `GET /organizations/me/campus-stats` (FR-801, FR-805); `enabled` as above. */
export function createCampusStatsQuery(enabled: () => boolean = () => true) {
	return createQuery(() => ({
		enabled: enabled(),
		queryKey: campusKeys.stats,
		queryFn: async (): Promise<CampusStats> => data(await api.GET('/organizations/me/campus-stats'))
	}));
}

/** `GET /campus/students` (FR-801, FR-803): one page, by status and name or number. */
export function createCampusStudentsQuery(
	args: () => { status: AffiliationStatus | 'all'; q: string; page: number }
) {
	return createQuery(() => {
		const { status, q, page } = args();
		const term = q.trim();
		return {
			queryKey: campusKeys.studentPage(status, term, page),
			queryFn: async (): Promise<CampusStudentPage> => {
				const res = await api.GET('/campus/students', {
					params: {
						query: {
							status: status === 'all' ? undefined : status,
							q: term || undefined,
							page,
							per_page: CAMPUS_PER_PAGE
						}
					}
				});
				if (!res.data) throw new Error('empty campus response');
				return { items: res.data.data, meta: res.data.meta };
			},
			placeholderData: (prev: CampusStudentPage | undefined) => prev
		};
	});
}

/** Verify or reject a pending affiliation (FR-803). */
export function createDecideAffiliation() {
	const client = useQueryClient();
	return createMutation(() => ({
		mutationFn: async (v: {
			id: string;
			decision: 'verify' | 'reject';
			reason?: string;
		}): Promise<CampusStudent> => {
			const params = { path: { affiliation_id: v.id } };
			if (v.decision === 'verify') {
				return data(
					await api.POST('/campus/student-affiliations/{affiliation_id}/verify', { params })
				);
			}
			return data(
				await api.POST('/campus/student-affiliations/{affiliation_id}/reject', {
					params,
					body: { reason: v.reason ?? '' }
				})
			);
		},
		onSettled: () => {
			client.invalidateQueries({ queryKey: campusKeys.students });
			client.invalidateQueries({ queryKey: campusKeys.dashboard });
			client.invalidateQueries({ queryKey: campusKeys.stats });
		}
	}));
}

/**
 * The presigned evidence URL lives 5 minutes (API.md, S10); it is fetched again a minute before.
 * The interval does not tick while the tab is in the background, so a tab shown again after the
 * URL went stale fetches it at once.
 */
const EVIDENCE_FRESH_MS = 4 * 60_000;

/**
 * `GET /campus/student-affiliations/{id}/evidence` (FR-803): the presigned download of the
 * evidence of the open student, while the detail shows it. The URL is never cached past its
 * lifetime: it refetches before it expires, and is dropped as soon as the detail closes.
 */
export function createEvidenceQuery(id: () => string) {
	return createQuery(() => {
		const affiliation = id();
		return {
			enabled: affiliation !== '',
			queryKey: campusKeys.evidence(affiliation),
			queryFn: async (): Promise<Download> =>
				data(
					await api.GET('/campus/student-affiliations/{affiliation_id}/evidence', {
						params: { path: { affiliation_id: affiliation } }
					})
				),
			staleTime: EVIDENCE_FRESH_MS,
			refetchInterval: EVIDENCE_FRESH_MS,
			refetchOnWindowFocus: true,
			gcTime: 0,
			retry: false
		};
	});
}
