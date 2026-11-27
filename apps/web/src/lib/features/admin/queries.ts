import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
import { api } from '#lib/api/index.js';
import {
	analyticsQuery,
	contentQuery,
	isUuid,
	jobQuery,
	logQuery,
	organizationQuery,
	reportQuery,
	subscriptionQuery,
	transactionQuery,
	userQuery
} from './params';
import type {
	AdminContent,
	AdminContentSummary,
	AdminPlan,
	AdminReport,
	AdminSubscription,
	AdminTransaction,
	AnalyticsFilter,
	ContentFilter,
	CreateContentRequest,
	CreatePlanRequest,
	DeletePlanResult,
	PlatformAnalytics,
	ReportFilter,
	ResolveReportRequest,
	SubscriptionFilter,
	TransactionFilter,
	AdminDashboard,
	AdminJob,
	AdminOrganization,
	AdminPage,
	AdminUser,
	JobFilter,
	LogFilter,
	ModerationLog,
	OrganizationFilter,
	UserFilter
} from './types';

export const adminKeys = {
	all: ['admin'] as const,
	dashboard: ['admin', 'dashboard'] as const,
	users: ['admin', 'users'] as const,
	userList: (f: UserFilter) =>
		['admin', 'users', 'list', f.role, f.status, f.q, f.sort, f.page] as const,
	user: (id: string) => ['admin', 'users', 'detail', id] as const,
	organizations: (f: OrganizationFilter) => ['admin', 'organizations', f.type, f.page] as const,
	jobs: (f: JobFilter) => ['admin', 'jobs', f.status, f.organizationId, f.page] as const,
	logs: (f: LogFilter) =>
		['admin', 'logs', f.action, f.entityType, f.adminId, f.adminEmail, f.entityId, f.page] as const,
	reports: (f: ReportFilter) => ['admin', 'reports', f.status, f.targetType, f.page] as const,
	analytics: (f: AnalyticsFilter) => ['admin', 'analytics', f.metric, f.start, f.end] as const,
	subscriptions: (f: SubscriptionFilter) =>
		['admin', 'subscriptions', f.status, f.planId, f.organizationId, f.page] as const,
	transactions: (f: TransactionFilter) =>
		['admin', 'transactions', f.status, f.method, f.organizationId, f.from, f.to, f.page] as const,
	plans: ['admin', 'plans'] as const,
	contents: ['admin', 'content', 'list'] as const,
	contentList: (f: ContentFilter) =>
		['admin', 'content', 'list', f.type, f.status, f.q, f.page] as const,
	content: (id: string) => ['admin', 'content', 'detail', id] as const
};

/** Refresh period of the verification queue, under the 5-minute life of its presigned URLs. */
export const REVIEW_URL_REFRESH_MS = 4 * 60_000;

function data<T>(res: { data?: { data: T } }): T {
	if (!res.data) throw new Error('empty admin response');
	return res.data.data;
}

function paged<T>(res: { data?: { data: T[]; meta: AdminPage<T>['meta'] } }): AdminPage<T> {
	if (!res.data) throw new Error('empty admin response');
	return { items: res.data.data, meta: res.data.meta };
}

/** Whether two query keys differ only by their last entry (the page). */
function samePagedList(a: readonly unknown[], b: readonly unknown[]): boolean {
	return a.length === b.length && a.slice(0, -1).every((v, i) => v === b[i]);
}

/** Keeps the previous page on screen while the next page of the same list loads. */
function keepPage<T>(key: readonly unknown[]) {
	return (prev: T | undefined, prevQuery?: { queryKey: readonly unknown[] }) =>
		prevQuery && samePagedList(prevQuery.queryKey, key) ? prev : undefined;
}

/** `GET /admin/dashboard` (FR-701). */
export function createDashboardQuery() {
	return createQuery(() => ({
		queryKey: adminKeys.dashboard,
		queryFn: async (): Promise<AdminDashboard> => data(await api.GET('/admin/dashboard'))
	}));
}

/** `GET /admin/users` (FR-702). */
export function createUsersQuery(filter: () => UserFilter) {
	return createQuery(() => {
		const f = filter();
		const key = adminKeys.userList(f);
		return {
			queryKey: key,
			queryFn: async (): Promise<AdminPage<AdminUser>> =>
				paged(await api.GET('/admin/users', { params: { query: userQuery(f) } })),
			placeholderData: keepPage<AdminPage<AdminUser>>(key)
		};
	});
}

/** `GET /admin/users/{user_id}` (FR-703). */
export function createUserQuery(id: () => string) {
	return createQuery(() => ({
		queryKey: adminKeys.user(id()),
		queryFn: async (): Promise<AdminUser> =>
			data(await api.GET('/admin/users/{user_id}', { params: { path: { user_id: id() } } })),
		// A malformed id in the URL is shown as not found without asking the server.
		enabled: isUuid(id())
	}));
}

/** The account mutations of FR-704..FR-707, each answering the account after the change. */
export type UserMutation =
	| { kind: 'suspend'; id: string; body: { reason: string; duration_days: number } }
	| { kind: 'ban'; id: string; body: { reason: string } }
	| { kind: 'restore'; id: string }
	| { kind: 'delete'; id: string };

async function mutateUser(v: UserMutation): Promise<AdminUser> {
	const path = { user_id: v.id };
	switch (v.kind) {
		case 'suspend':
			return data(
				await api.POST('/admin/users/{user_id}/suspend', { params: { path }, body: v.body })
			);
		case 'ban':
			return data(await api.POST('/admin/users/{user_id}/ban', { params: { path }, body: v.body }));
		case 'restore':
			return data(await api.POST('/admin/users/{user_id}/restore', { params: { path } }));
		default:
			return data(await api.DELETE('/admin/users/{user_id}', { params: { path } }));
	}
}

/**
 * Suspend, ban, restore or delete an account. The detail takes the answer at once; the lists,
 * the dashboard and the log are read again.
 */
export function createUserAction() {
	const client = useQueryClient();
	return createMutation(() => ({
		mutationFn: mutateUser,
		onSuccess: (user: AdminUser) => {
			client.setQueryData(adminKeys.user(user.id), user);
		},
		onSettled: () => client.invalidateQueries({ queryKey: adminKeys.all })
	}));
}

/** `GET /admin/organizations/pending` (FR-708). */
export function createPendingOrganizationsQuery(filter: () => OrganizationFilter) {
	return createQuery(() => {
		const f = filter();
		const key = adminKeys.organizations(f);
		return {
			queryKey: key,
			queryFn: async (): Promise<AdminPage<AdminOrganization>> =>
				paged(
					await api.GET('/admin/organizations/pending', {
						params: { query: organizationQuery(f) }
					})
				),
			placeholderData: keepPage<AdminPage<AdminOrganization>>(key),
			// Logo and photo URLs are presigned for 5 minutes: read the queue again before they
			// expire so the review material stays visible. The interval stops in a background tab:
			// a tab that comes back reads the queue again at once (like the campus evidence).
			staleTime: REVIEW_URL_REFRESH_MS,
			refetchInterval: REVIEW_URL_REFRESH_MS,
			refetchOnWindowFocus: true
		};
	});
}

/** The verification decisions of FR-709 and FR-710. */
export type OrganizationDecision =
	| { kind: 'verify'; id: string; body: { note: string | null } }
	| { kind: 'reject'; id: string; body: { reason: string } };

/** Verify or reject an organization; the queue, the dashboard and the log are read again. */
export function createOrganizationDecision() {
	const client = useQueryClient();
	return createMutation(() => ({
		mutationFn: async (v: OrganizationDecision): Promise<AdminOrganization> => {
			const path = { organization_id: v.id };
			return v.kind === 'verify'
				? data(
						await api.POST('/admin/organizations/{organization_id}/verify', {
							params: { path },
							body: v.body
						})
					)
				: data(
						await api.POST('/admin/organizations/{organization_id}/reject', {
							params: { path },
							body: v.body
						})
					);
		},
		onSettled: () => client.invalidateQueries({ queryKey: adminKeys.all })
	}));
}

/** `GET /admin/jobs` (FR-711). */
export function createAdminJobsQuery(filter: () => JobFilter) {
	return createQuery(() => {
		const f = filter();
		const key = adminKeys.jobs(f);
		return {
			queryKey: key,
			queryFn: async (): Promise<AdminPage<AdminJob>> =>
				paged(await api.GET('/admin/jobs', { params: { query: jobQuery(f) } })),
			placeholderData: keepPage<AdminPage<AdminJob>>(key)
		};
	});
}

/** The job decisions of FR-712 and FR-713. */
export type JobDecision =
	| { kind: 'approve'; id: string }
	| {
			kind: 'remove';
			id: string;
			body: { action: 'flag' | 'remove'; reason: string; notify_employer: boolean };
	  };

/** Approve, flag or remove a job; the queue, the dashboard and the log are read again. */
export function createJobDecision() {
	const client = useQueryClient();
	return createMutation(() => ({
		mutationFn: async (v: JobDecision): Promise<AdminJob> => {
			const path = { job_id: v.id };
			return v.kind === 'approve'
				? data(await api.POST('/admin/jobs/{job_id}/approve', { params: { path } }))
				: data(await api.POST('/admin/jobs/{job_id}/remove', { params: { path }, body: v.body }));
		},
		onSettled: () => client.invalidateQueries({ queryKey: adminKeys.all })
	}));
}

/** `GET /admin/moderation-logs` (FR-721). */
export function createLogsQuery(filter: () => LogFilter) {
	return createQuery(() => {
		const f = filter();
		const key = adminKeys.logs(f);
		return {
			queryKey: key,
			queryFn: async (): Promise<AdminPage<ModerationLog>> =>
				paged(await api.GET('/admin/moderation-logs', { params: { query: logQuery(f) } })),
			placeholderData: keepPage<AdminPage<ModerationLog>>(key)
		};
	});
}

// ---- S18 (ADR-0030) ----

/** `GET /admin/reports` (FR-714). */
export function createReportsQuery(filter: () => ReportFilter) {
	return createQuery(() => {
		const f = filter();
		const key = adminKeys.reports(f);
		return {
			queryKey: key,
			queryFn: async (): Promise<AdminPage<AdminReport>> =>
				paged(await api.GET('/admin/reports', { params: { query: reportQuery(f) } })),
			placeholderData: keepPage<AdminPage<AdminReport>>(key)
		};
	});
}

/**
 * `POST /admin/reports/{report_id}/resolve` (FR-715). The side action may change accounts
 * or jobs too, so every admin list, the dashboard and the log are read again.
 */
export function createResolveReport() {
	const client = useQueryClient();
	return createMutation(() => ({
		mutationFn: async (v: { id: string; body: ResolveReportRequest }): Promise<AdminReport> =>
			data(
				await api.POST('/admin/reports/{report_id}/resolve', {
					params: { path: { report_id: v.id } },
					body: v.body
				})
			),
		onSettled: () => client.invalidateQueries({ queryKey: adminKeys.all })
	}));
}

/** `GET /admin/analytics` (FR-716); not sent while the range is invalid. */
export function createAnalyticsQuery(filter: () => AnalyticsFilter, enabled: () => boolean) {
	return createQuery(() => {
		const f = filter();
		return {
			queryKey: adminKeys.analytics(f),
			queryFn: async (): Promise<PlatformAnalytics> =>
				data(await api.GET('/admin/analytics', { params: { query: analyticsQuery(f) } })),
			enabled: enabled()
		};
	});
}

/** `GET /admin/subscriptions` (FR-717). */
export function createSubscriptionsQuery(filter: () => SubscriptionFilter) {
	return createQuery(() => {
		const f = filter();
		const key = adminKeys.subscriptions(f);
		return {
			queryKey: key,
			queryFn: async (): Promise<AdminPage<AdminSubscription>> =>
				paged(await api.GET('/admin/subscriptions', { params: { query: subscriptionQuery(f) } })),
			placeholderData: keepPage<AdminPage<AdminSubscription>>(key)
		};
	});
}

/** `GET /admin/transactions` (FR-718); not sent while `from` is after `to`. */
export function createTransactionsQuery(filter: () => TransactionFilter, enabled: () => boolean) {
	return createQuery(() => {
		const f = filter();
		const key = adminKeys.transactions(f);
		return {
			queryKey: key,
			queryFn: async (): Promise<AdminPage<AdminTransaction>> =>
				paged(await api.GET('/admin/transactions', { params: { query: transactionQuery(f) } })),
			placeholderData: keepPage<AdminPage<AdminTransaction>>(key),
			enabled: enabled()
		};
	});
}

/** `GET /admin/plans` (FR-719): every plan, offered or not. */
export function createAdminPlansQuery() {
	return createQuery(() => ({
		queryKey: adminKeys.plans,
		queryFn: async (): Promise<AdminPlan[]> => data(await api.GET('/admin/plans'))
	}));
}

/** The plan changes of FR-719. */
export type PlanMutation =
	| { kind: 'create'; body: CreatePlanRequest }
	| { kind: 'update'; id: string; body: CreatePlanRequest };

/** Create or update a plan; the plan list and the subscription tables are read again. */
export function createPlanSave() {
	const client = useQueryClient();
	return createMutation(() => ({
		mutationFn: async (v: PlanMutation): Promise<AdminPlan> =>
			v.kind === 'create'
				? data(await api.POST('/admin/plans', { body: v.body }))
				: data(
						await api.PATCH('/admin/plans/{plan_id}', {
							params: { path: { plan_id: v.id } },
							body: v.body
						})
					),
		onSettled: () => client.invalidateQueries({ queryKey: adminKeys.plans })
	}));
}

/** `DELETE /admin/plans/{plan_id}`: deleted, or only deactivated when it has history. */
export function createPlanDelete() {
	const client = useQueryClient();
	return createMutation(() => ({
		mutationFn: async (id: string): Promise<DeletePlanResult> =>
			data(await api.DELETE('/admin/plans/{plan_id}', { params: { path: { plan_id: id } } })),
		onSettled: () => client.invalidateQueries({ queryKey: adminKeys.plans })
	}));
}

/** `GET /admin/content` (FR-720). */
export function createContentListQuery(filter: () => ContentFilter) {
	return createQuery(() => {
		const f = filter();
		const key = adminKeys.contentList(f);
		return {
			queryKey: key,
			queryFn: async (): Promise<AdminPage<AdminContentSummary>> =>
				paged(await api.GET('/admin/content', { params: { query: contentQuery(f) } })),
			placeholderData: keepPage<AdminPage<AdminContentSummary>>(key)
		};
	});
}

/** `GET /admin/content/{content_id}` (FR-720), for the editor. */
export function createContentQuery(id: () => string) {
	return createQuery(() => ({
		queryKey: adminKeys.content(id()),
		queryFn: async (): Promise<AdminContent> =>
			data(
				await api.GET('/admin/content/{content_id}', { params: { path: { content_id: id() } } })
			),
		// A malformed id in the URL is shown as not found without asking the server.
		enabled: isUuid(id())
	}));
}

/** The content changes of FR-720. */
export type ContentMutation =
	| { kind: 'create'; body: CreateContentRequest }
	| { kind: 'update'; id: string; body: CreateContentRequest }
	| { kind: 'publish'; id: string };

/** Create, update or publish content; the editor takes the answer, the list is read again. */
export function createContentSave() {
	const client = useQueryClient();
	return createMutation(() => ({
		mutationFn: async (v: ContentMutation): Promise<AdminContent> => {
			if (v.kind === 'create') return data(await api.POST('/admin/content', { body: v.body }));
			const path = { content_id: v.id };
			return v.kind === 'update'
				? data(await api.PATCH('/admin/content/{content_id}', { params: { path }, body: v.body }))
				: data(await api.POST('/admin/content/{content_id}/publish', { params: { path } }));
		},
		onSuccess: (c: AdminContent) => client.setQueryData(adminKeys.content(c.id), c),
		onSettled: () => client.invalidateQueries({ queryKey: adminKeys.contents })
	}));
}

/** `DELETE /admin/content/{content_id}` (soft delete). */
export function createContentDelete() {
	const client = useQueryClient();
	return createMutation(() => ({
		mutationFn: async (id: string): Promise<string> => {
			await api.DELETE('/admin/content/{content_id}', { params: { path: { content_id: id } } });
			return id;
		},
		onSuccess: (id: string) => client.removeQueries({ queryKey: adminKeys.content(id) }),
		onSettled: () => client.invalidateQueries({ queryKey: adminKeys.contents })
	}));
}
