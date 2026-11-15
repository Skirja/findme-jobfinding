import type {
	AdminContentSummary,
	AdminPaymentMethod,
	AdminPlan,
	AdminReport,
	AdminSubscriptionStatus,
	AdminTransactionStatus,
	AnalyticsFilter,
	AnalyticsMetric,
	AnalyticsPoint,
	ContentFilter,
	ContentStatus,
	ContentType,
	DeletePlanResult,
	ReportAction,
	ReportFilter,
	ReportStatus,
	ReportTargetType,
	SubscriptionFilter,
	TransactionFilter,
	AdminJob,
	AdminModerationStatus,
	AdminOrganizationType,
	AdminUser,
	AdminUserRole,
	JobFilter,
	LogFilter,
	ModerationAction,
	ModerationEntityType,
	OrganizationFilter,
	UserAction,
	UserFilter,
	UserSort,
	UserStatusFilter
} from './types';

/** Page size of every admin table (the contract allows at most 100). */
export const ADMIN_PER_PAGE = 20;
/** Bounds of the email search (`GET /admin/users` `q`: 1..100). */
export const Q_MAX = 100;
/** The contract's `page` is an int32. */
const MAX_PAGE = 2_147_483_647;

export const ROLES: AdminUserRole[] = ['seeker', 'employer', 'campus', 'admin'];
export const USER_STATUSES: UserStatusFilter[] = ['active', 'suspended', 'banned', 'deleted'];
export const USER_SORTS: UserSort[] = [
	'created_at:desc',
	'created_at:asc',
	'last_login_at:desc',
	'email:asc'
];
export const ORGANIZATION_TYPES: AdminOrganizationType[] = ['company', 'campus'];
export const MODERATION_STATUSES: AdminModerationStatus[] = [
	'pending',
	'approved',
	'flagged',
	'rejected'
];
export const LOG_ACTIONS: ModerationAction[] = [
	'suspend',
	'ban',
	'restore',
	'delete',
	'verify',
	'reject',
	'approve',
	'flag',
	'review',
	'dismiss',
	'resolve'
];
export const ENTITY_TYPES: ModerationEntityType[] = [
	'user',
	'organization',
	'job',
	'report',
	'company_review'
];

const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

/** Whether a value is a uuid (the id filters are `format: uuid`). */
export function isUuid(v: string): boolean {
	return UUID.test(v);
}

type Params = Pick<URLSearchParams, 'get'>;

function oneOf<T extends string>(v: string | null, values: readonly T[]): T | null {
	return values.find((x) => x === v) ?? null;
}

function pageOf(sp: Params): number {
	const v = sp.get('page');
	if (v === null || !/^\d{1,10}$/.test(v)) return 1;
	const n = Number(v);
	return n >= 1 && n <= MAX_PAGE ? n : 1;
}

function uuidOf(sp: Params, key: string): string {
	const v = (sp.get(key) ?? '').trim();
	return isUuid(v) ? v.toLowerCase() : '';
}

/** The search string as sent: trimmed and cut to the contract's 100 characters. */
export function cleanQ(q: string): string {
	return [...q.trim()].slice(0, Q_MAX).join('').trim();
}

/** "?a=b" of a query, or "" when it is empty. */
export function queryString(sp: URLSearchParams): string {
	const s = sp.toString();
	return s ? `?${s}` : '';
}

// ---- Users (FR-702) ----

export function emptyUserFilter(): UserFilter {
	return { role: null, status: null, q: '', sort: 'created_at:desc', page: 1 };
}

/** Reads the user filters from the URL; a value the contract would refuse is dropped. */
export function parseUserFilter(sp: Params): UserFilter {
	return {
		role: oneOf(sp.get('role'), ROLES),
		status: oneOf(sp.get('status'), USER_STATUSES),
		q: cleanQ(sp.get('q') ?? ''),
		sort: oneOf(sp.get('sort'), USER_SORTS) ?? 'created_at:desc',
		page: pageOf(sp)
	};
}

/** The URL query of the user filters; defaults are left out. */
export function userFilterToSearch(f: UserFilter): URLSearchParams {
	const sp = new URLSearchParams();
	if (f.role) sp.set('role', f.role);
	if (f.status) sp.set('status', f.status);
	const q = cleanQ(f.q);
	if (q) sp.set('q', q);
	if (f.sort !== 'created_at:desc') sp.set('sort', f.sort);
	if (f.page > 1) sp.set('page', String(f.page));
	return sp;
}

/** `GET /admin/users` query of the filters. */
export function userQuery(f: UserFilter) {
	const q = cleanQ(f.q);
	return {
		...(f.role ? { role: f.role } : {}),
		...(f.status ? { status: f.status } : {}),
		...(q ? { q } : {}),
		sort: f.sort,
		page: f.page,
		per_page: ADMIN_PER_PAGE
	};
}

/** Whether a user filter narrows the list (the empty state then offers to clear it). */
export function isUserFiltered(f: UserFilter): boolean {
	return f.role !== null || f.status !== null || cleanQ(f.q) !== '';
}

/**
 * The actions an admin may take on an account (ADR-0029 §2): none on an admin account, the
 * caller itself or a deleted account; suspend and ban from active or suspended; restore from
 * suspended or banned; delete while not deleted. The server checks every rule again.
 */
export function userActions(u: AdminUser, selfId: string | null): UserAction[] {
	if (u.role === 'admin' || u.id === selfId || u.deleted_at !== null) return [];
	const out: UserAction[] = [];
	if (u.status === 'active' || u.status === 'suspended') out.push('suspend', 'ban');
	if (u.status === 'suspended' || u.status === 'banned') out.push('restore');
	out.push('delete');
	return out;
}

// ---- Organizations (FR-708) ----

export function emptyOrganizationFilter(): OrganizationFilter {
	return { type: null, page: 1 };
}

export function parseOrganizationFilter(sp: Params): OrganizationFilter {
	return { type: oneOf(sp.get('type'), ORGANIZATION_TYPES), page: pageOf(sp) };
}

export function organizationFilterToSearch(f: OrganizationFilter): URLSearchParams {
	const sp = new URLSearchParams();
	if (f.type) sp.set('type', f.type);
	if (f.page > 1) sp.set('page', String(f.page));
	return sp;
}

/** `GET /admin/organizations/pending` query of the filters. */
export function organizationQuery(f: OrganizationFilter) {
	return { ...(f.type ? { type: f.type } : {}), page: f.page, per_page: ADMIN_PER_PAGE };
}

/** Only an absolute http(s) website is linked; anything else is shown as text. */
export function safeWebsite(raw: string | null): string | null {
	if (!raw) return null;
	try {
		const u = new URL(raw);
		return u.protocol === 'https:' || u.protocol === 'http:' ? u.href : null;
	} catch {
		return null;
	}
}

// ---- Jobs (FR-711..FR-713) ----

export function emptyJobFilter(): JobFilter {
	return { status: null, organizationId: '', page: 1 };
}

export function parseJobFilter(sp: Params): JobFilter {
	return {
		status: oneOf(sp.get('status'), MODERATION_STATUSES),
		organizationId: uuidOf(sp, 'organization_id'),
		page: pageOf(sp)
	};
}

export function jobFilterToSearch(f: JobFilter): URLSearchParams {
	const sp = new URLSearchParams();
	if (f.status) sp.set('status', f.status);
	if (f.organizationId) sp.set('organization_id', f.organizationId);
	if (f.page > 1) sp.set('page', String(f.page));
	return sp;
}

/** `GET /admin/jobs` query of the filters. */
export function jobQuery(f: JobFilter) {
	return {
		...(f.status ? { status: f.status } : {}),
		...(f.organizationId ? { organization_id: f.organizationId } : {}),
		page: f.page,
		per_page: ADMIN_PER_PAGE
	};
}

/** Approve applies to a pending or flagged job (FR-712). */
export function canApprove(j: Pick<AdminJob, 'moderation_status'>): boolean {
	return j.moderation_status === 'pending' || j.moderation_status === 'flagged';
}

/** Flag or remove applies to any job not already removed (FR-713). */
export function canRemove(j: Pick<AdminJob, 'moderation_status'>): boolean {
	return j.moderation_status !== 'rejected';
}

/**
 * Flag applies to a pending or approved job: a flagged job is not flagged again, so the
 * employer is not told twice (ADR-0029 §5). Remove stays available for it.
 */
export function canFlag(j: Pick<AdminJob, 'moderation_status'>): boolean {
	return j.moderation_status === 'pending' || j.moderation_status === 'approved';
}

// ---- Logs (FR-721) ----

export function emptyLogFilter(): LogFilter {
	return { action: null, entityType: null, adminId: '', entityId: '', page: 1 };
}

export function parseLogFilter(sp: Params): LogFilter {
	return {
		action: oneOf(sp.get('action'), LOG_ACTIONS),
		entityType: oneOf(sp.get('entity_type'), ENTITY_TYPES),
		adminId: uuidOf(sp, 'admin_id'),
		entityId: uuidOf(sp, 'entity_id'),
		page: pageOf(sp)
	};
}

export function logFilterToSearch(f: LogFilter): URLSearchParams {
	const sp = new URLSearchParams();
	if (f.action) sp.set('action', f.action);
	if (f.entityType) sp.set('entity_type', f.entityType);
	if (f.adminId) sp.set('admin_id', f.adminId);
	if (f.entityId) sp.set('entity_id', f.entityId);
	if (f.page > 1) sp.set('page', String(f.page));
	return sp;
}

/** `GET /admin/moderation-logs` query of the filters. */
export function logQuery(f: LogFilter) {
	return {
		...(f.action ? { action: f.action } : {}),
		...(f.entityType ? { entity_type: f.entityType } : {}),
		...(f.adminId ? { admin_id: f.adminId } : {}),
		...(f.entityId ? { entity_id: f.entityId } : {}),
		page: f.page,
		per_page: ADMIN_PER_PAGE
	};
}

/** One changed field of a log entry: `key: old → new`. */
export interface LogChange {
	key: string;
	from: string | null;
	to: string | null;
}

function show(v: unknown): string | null {
	if (v === undefined || v === null) return null;
	if (typeof v === 'string' || typeof v === 'number' || typeof v === 'boolean') return String(v);
	return JSON.stringify(v);
}

/**
 * The fields of a log entry's old and new values (statuses only, ADR-0029 §7), in the order
 * they first appear; a field missing on one side shows as null.
 */
export function logChanges(
	oldValue: Record<string, unknown> | null,
	newValue: Record<string, unknown> | null
): LogChange[] {
	const o = oldValue ?? {};
	const n = newValue ?? {};
	const keys = [...new Set([...Object.keys(o), ...Object.keys(n)])];
	return keys.map((key) => ({ key, from: show(o[key]), to: show(n[key]) }));
}

/** The admin page of a log entry's entity: only accounts have a detail page. */
export function entityHref(type: ModerationEntityType, id: string): string | null {
	return type === 'user' && isUuid(id) ? `/admin/users/${id}` : null;
}

// ---- Reports (FR-714, FR-715, ADR-0030 §2-§3) ----

export const REPORT_STATUSES: ReportStatus[] = ['pending', 'reviewed', 'resolved', 'dismissed'];
export const REPORT_TARGET_TYPES: ReportTargetType[] = [
	'user',
	'organization',
	'job',
	'message',
	'company_review'
];

export function emptyReportFilter(): ReportFilter {
	return { status: null, targetType: null, page: 1 };
}

export function parseReportFilter(sp: Params): ReportFilter {
	return {
		status: oneOf(sp.get('status'), REPORT_STATUSES),
		targetType: oneOf(sp.get('target_type'), REPORT_TARGET_TYPES),
		page: pageOf(sp)
	};
}

export function reportFilterToSearch(f: ReportFilter): URLSearchParams {
	const sp = new URLSearchParams();
	if (f.status) sp.set('status', f.status);
	if (f.targetType) sp.set('target_type', f.targetType);
	if (f.page > 1) sp.set('page', String(f.page));
	return sp;
}

/** `GET /admin/reports` query of the filters. */
export function reportQuery(f: ReportFilter) {
	return {
		...(f.status ? { status: f.status } : {}),
		...(f.targetType ? { target_type: f.targetType } : {}),
		page: f.page,
		per_page: ADMIN_PER_PAGE
	};
}

const TARGET_ACTIONS: Record<ReportTargetType, ReportAction[]> = {
	user: ['suspend_user', 'ban_user'],
	job: ['remove_job', 'flag_job'],
	organization: [],
	message: [],
	company_review: []
};

/**
 * The actions of a report (ADR-0030 §3): `review` only while pending; `warn`, the target's
 * own actions and `dismiss` while pending or reviewed; nothing once resolved or dismissed.
 * The server checks every rule again.
 */
export function reportActions(r: Pick<AdminReport, 'target_type' | 'status'>): ReportAction[] {
	if (r.status !== 'pending' && r.status !== 'reviewed') return [];
	return [
		...(r.status === 'pending' ? (['review'] as const) : []),
		'warn',
		...TARGET_ACTIONS[r.target_type],
		'dismiss'
	];
}

/** The admin page of a reported target: only accounts have one. */
export function reportTargetHref(type: ReportTargetType, id: string): string | null {
	return type === 'user' && isUuid(id) ? `/admin/users/${id}` : null;
}

// ---- Dates (UTC calendar days, `YYYY-MM-DD`) ----

const DAY = /^\d{4}-\d{2}-\d{2}$/;

/** Whether v is a real calendar day written as `YYYY-MM-DD`. */
export function isDay(v: string): boolean {
	if (!DAY.test(v)) return false;
	const d = new Date(`${v}T00:00:00Z`);
	return !Number.isNaN(d.getTime()) && d.toISOString().slice(0, 10) === v;
}

/** Today in UTC, the day the server compares with. */
export function todayUTC(now: Date = new Date()): string {
	return now.toISOString().slice(0, 10);
}

/** The day n days after (or before, for a negative n) a day. */
export function addDays(day: string, n: number): string {
	const d = new Date(`${day}T00:00:00Z`);
	d.setUTCDate(d.getUTCDate() + n);
	return d.toISOString().slice(0, 10);
}

/** Days from a to b, inclusive of both. */
function spanDays(a: string, b: string): number {
	return Math.round((Date.parse(`${b}T00:00:00Z`) - Date.parse(`${a}T00:00:00Z`)) / 86_400_000) + 1;
}

function dayOf(sp: Params, key: string): string {
	const v = (sp.get(key) ?? '').trim();
	return isDay(v) ? v : '';
}

// ---- Analytics (FR-716, ADR-0030 §5) ----

export const METRICS: AnalyticsMetric[] = ['users', 'jobs', 'applications', 'revenue'];
/** The longest range the server answers, in days (inclusive). */
export const ANALYTICS_MAX_DAYS = 366;
/** The default range: the 30 days ending on the last day. */
const DEFAULT_SPAN = 30;

/** The server's defaults: users, the 30 days ending today. */
export function defaultAnalyticsFilter(today: string): AnalyticsFilter {
	return { metric: 'users', start: addDays(today, -(DEFAULT_SPAN - 1)), end: today };
}

/**
 * Reads the analytics filter from the URL; a value that is not a metric or a day falls back
 * to the default. A valid but out-of-rule range is kept, so the page can say why.
 */
export function parseAnalyticsFilter(sp: Params, today: string): AnalyticsFilter {
	const end = dayOf(sp, 'end_date') || today;
	return {
		metric: oneOf(sp.get('metric'), METRICS) ?? 'users',
		start: dayOf(sp, 'start_date') || addDays(end, -(DEFAULT_SPAN - 1)),
		end
	};
}

/** The URL query of the analytics filter; defaults are left out. */
export function analyticsFilterToSearch(f: AnalyticsFilter, today: string): URLSearchParams {
	const d = defaultAnalyticsFilter(today);
	const sp = new URLSearchParams();
	if (f.metric !== d.metric) sp.set('metric', f.metric);
	if (f.start !== d.start || f.end !== d.end) {
		sp.set('start_date', f.start);
		sp.set('end_date', f.end);
	}
	return sp;
}

/** Why the server would refuse a range (`422`), or null when it is valid. */
export function analyticsRangeError(
	f: AnalyticsFilter,
	today: string
): 'order' | 'future' | 'too_long' | null {
	if (f.start > f.end) return 'order';
	if (f.end > today) return 'future';
	if (spanDays(f.start, f.end) > ANALYTICS_MAX_DAYS) return 'too_long';
	return null;
}

/** `GET /admin/analytics` query of the filter. */
export function analyticsQuery(f: AnalyticsFilter) {
	return { metric: f.metric, start_date: f.start, end_date: f.end };
}

/** A point of the chart: the day as a UTC date; null (no stats row) stays a gap. */
export interface ChartPoint {
	date: Date;
	value: number | null;
}

export function chartPoints(series: AnalyticsPoint[]): ChartPoint[] {
	return series.map((p) => ({ date: new Date(`${p.date}T00:00:00Z`), value: p.value }));
}

// ---- Billing (FR-717..FR-719, ADR-0030 §7) ----

export const SUBSCRIPTION_STATUSES: AdminSubscriptionStatus[] = [
	'pending',
	'active',
	'suspended',
	'expired',
	'cancelled'
];
export const TRANSACTION_STATUSES: AdminTransactionStatus[] = ['pending', 'success', 'failed'];
export const PAYMENT_METHODS: AdminPaymentMethod[] = ['qris', 'va', 'card', 'ewallet'];

export function emptySubscriptionFilter(): SubscriptionFilter {
	return { status: null, planId: '', organizationId: '', page: 1 };
}

export function parseSubscriptionFilter(sp: Params): SubscriptionFilter {
	return {
		status: oneOf(sp.get('status'), SUBSCRIPTION_STATUSES),
		planId: uuidOf(sp, 'plan_id'),
		organizationId: uuidOf(sp, 'organization_id'),
		page: pageOf(sp)
	};
}

export function subscriptionFilterToSearch(f: SubscriptionFilter): URLSearchParams {
	const sp = new URLSearchParams();
	if (f.status) sp.set('status', f.status);
	if (f.planId) sp.set('plan_id', f.planId);
	if (f.organizationId) sp.set('organization_id', f.organizationId);
	if (f.page > 1) sp.set('page', String(f.page));
	return sp;
}

/** `GET /admin/subscriptions` query of the filters. */
export function subscriptionQuery(f: SubscriptionFilter) {
	return {
		...(f.status ? { status: f.status } : {}),
		...(f.planId ? { plan_id: f.planId } : {}),
		...(f.organizationId ? { organization_id: f.organizationId } : {}),
		page: f.page,
		per_page: ADMIN_PER_PAGE
	};
}

export function emptyTransactionFilter(): TransactionFilter {
	return { status: null, method: null, organizationId: '', from: '', to: '', page: 1 };
}

export function parseTransactionFilter(sp: Params): TransactionFilter {
	return {
		status: oneOf(sp.get('status'), TRANSACTION_STATUSES),
		method: oneOf(sp.get('payment_method'), PAYMENT_METHODS),
		organizationId: uuidOf(sp, 'organization_id'),
		from: dayOf(sp, 'from'),
		to: dayOf(sp, 'to'),
		page: pageOf(sp)
	};
}

export function transactionFilterToSearch(f: TransactionFilter): URLSearchParams {
	const sp = new URLSearchParams();
	if (f.status) sp.set('status', f.status);
	if (f.method) sp.set('payment_method', f.method);
	if (f.organizationId) sp.set('organization_id', f.organizationId);
	if (f.from) sp.set('from', f.from);
	if (f.to) sp.set('to', f.to);
	if (f.page > 1) sp.set('page', String(f.page));
	return sp;
}

/** `from` after `to` is refused by the server (`422`), so it is not sent. */
export function transactionRangeInvalid(f: Pick<TransactionFilter, 'from' | 'to'>): boolean {
	return f.from !== '' && f.to !== '' && f.from > f.to;
}

/** `GET /admin/transactions` query of the filters. */
export function transactionQuery(f: TransactionFilter) {
	return {
		...(f.status ? { status: f.status } : {}),
		...(f.method ? { payment_method: f.method } : {}),
		...(f.organizationId ? { organization_id: f.organizationId } : {}),
		...(f.from ? { from: f.from } : {}),
		...(f.to ? { to: f.to } : {}),
		page: f.page,
		per_page: ADMIN_PER_PAGE
	};
}

/** The plan Payment never lets an admin change or delete (ADR-0030 §7). */
export const PROTECTED_PLAN_SLUG = 'campus-partnership';

export function isProtectedPlan(p: Pick<AdminPlan, 'slug'>): boolean {
	return p.slug === PROTECTED_PLAN_SLUG;
}

/** What `DELETE /admin/plans/{id}` did: removed the plan, or only stopped offering it. */
export function deletePlanOutcome(r: DeletePlanResult): 'deleted' | 'deactivated' {
	return r.deleted ? 'deleted' : 'deactivated';
}

// ---- CMS (FR-720, ADR-0030 §8) ----

export const CONTENT_TYPES: ContentType[] = ['page', 'blog', 'faq', 'terms', 'privacy'];
export const CONTENT_STATUSES: ContentStatus[] = ['draft', 'published', 'archived'];

export function emptyContentFilter(): ContentFilter {
	return { type: null, status: null, q: '', page: 1 };
}

export function parseContentFilter(sp: Params): ContentFilter {
	return {
		type: oneOf(sp.get('type'), CONTENT_TYPES),
		status: oneOf(sp.get('status'), CONTENT_STATUSES),
		q: cleanQ(sp.get('q') ?? ''),
		page: pageOf(sp)
	};
}

export function contentFilterToSearch(f: ContentFilter): URLSearchParams {
	const sp = new URLSearchParams();
	if (f.type) sp.set('type', f.type);
	if (f.status) sp.set('status', f.status);
	const q = cleanQ(f.q);
	if (q) sp.set('q', q);
	if (f.page > 1) sp.set('page', String(f.page));
	return sp;
}

/** `GET /admin/content` query of the filters. */
export function contentQuery(f: ContentFilter) {
	const q = cleanQ(f.q);
	return {
		...(f.type ? { type: f.type } : {}),
		...(f.status ? { status: f.status } : {}),
		...(q ? { q } : {}),
		page: f.page,
		per_page: ADMIN_PER_PAGE
	};
}

/** Publish applies to a draft or archived item; a published one is `409`. */
export function canPublish(c: Pick<AdminContentSummary, 'status'>): boolean {
	return c.status !== 'published';
}
