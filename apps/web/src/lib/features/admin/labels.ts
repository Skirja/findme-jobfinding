import { formatDateTime, formatIDR } from '#lib/features/billing/format.js';
import { statusLabel as verificationLabel } from '#lib/features/organization/labels.js';
import type { VerificationStatus } from '#lib/features/organization/types.js';
import { m } from '#lib/paraglide/messages.js';
import type {
	AdminGrowth,
	AdminPaymentMethod,
	AdminSubscriptionStatus,
	AdminTransactionPurpose,
	AdminTransactionStatus,
	AnalyticsMetric,
	ContentStatus,
	ContentType,
	ReportAction,
	ReportStatus,
	ReportTargetType,
	AdminModerationStatus,
	AdminOrganizationType,
	AdminUser,
	AdminUserRole,
	ModerationAction,
	ModerationEntityType,
	UserSort,
	UserStatusFilter
} from './types';

type Variant = 'default' | 'secondary' | 'outline' | 'destructive';

const ROLE: Record<AdminUserRole, () => string> = {
	seeker: m.auth_role_seeker,
	employer: m.auth_role_employer,
	campus: m.auth_role_campus,
	admin: m.admin_role_admin
};

export function roleLabel(r: AdminUserRole): string {
	return ROLE[r]();
}

const USER_STATUS: Record<UserStatusFilter, () => string> = {
	active: m.admin_user_status_active,
	suspended: m.admin_user_status_suspended,
	banned: m.admin_user_status_banned,
	deleted: m.admin_user_status_deleted
};

export function userStatusLabel(s: UserStatusFilter): string {
	return USER_STATUS[s]();
}

/** The status an account shows: a deleted account reads "deleted" whatever its last status. */
export function displayStatus(u: Pick<AdminUser, 'status' | 'deleted_at'>): UserStatusFilter {
	return u.deleted_at !== null ? 'deleted' : u.status;
}

export function userStatusVariant(s: UserStatusFilter): Variant {
	switch (s) {
		case 'active':
			return 'secondary';
		case 'suspended':
			return 'outline';
		default:
			return 'destructive';
	}
}

const SORT: Record<UserSort, () => string> = {
	'created_at:desc': m.admin_sort_newest,
	'created_at:asc': m.admin_sort_oldest,
	'last_login_at:desc': m.admin_sort_last_login,
	'email:asc': m.admin_sort_email
};

export function sortLabel(s: UserSort): string {
	return SORT[s]();
}

export function organizationTypeLabel(t: AdminOrganizationType): string {
	return t === 'company' ? m.admin_org_type_company() : m.admin_org_type_campus();
}

const MODERATION: Record<AdminModerationStatus, () => string> = {
	pending: m.admin_moderation_pending,
	approved: m.admin_moderation_approved,
	flagged: m.admin_moderation_flagged,
	rejected: m.admin_moderation_rejected
};

export function moderationLabel(s: AdminModerationStatus): string {
	return MODERATION[s]();
}

export function moderationVariant(s: AdminModerationStatus): Variant {
	switch (s) {
		case 'approved':
			return 'secondary';
		case 'pending':
			return 'outline';
		case 'flagged':
			return 'default';
		default:
			return 'destructive';
	}
}

const ACTION: Record<ModerationAction, () => string> = {
	approve: m.admin_action_approve,
	reject: m.admin_action_reject,
	suspend: m.admin_action_suspend,
	ban: m.admin_action_ban,
	verify: m.admin_action_verify,
	delete: m.admin_action_delete,
	restore: m.admin_action_restore,
	flag: m.admin_action_flag,
	review: m.admin_action_review,
	dismiss: m.admin_action_dismiss,
	resolve: m.admin_action_resolve
};

export function actionLabel(a: ModerationAction): string {
	return ACTION[a]();
}

const ENTITY: Record<ModerationEntityType, () => string> = {
	user: m.admin_entity_user,
	organization: m.admin_entity_organization,
	job: m.admin_entity_job,
	report: m.admin_entity_report,
	company_review: m.admin_entity_company_review
};

export function entityLabel(e: ModerationEntityType): string {
	return ENTITY[e]();
}

const LOG_FIELD: Record<string, () => string> = {
	status: m.admin_logs_field_status,
	action: m.admin_logs_field_action,
	moderation_status: m.admin_logs_field_moderation_status,
	verification_status: m.admin_logs_field_verification_status,
	suspended_until: m.admin_logs_field_suspended_until,
	deleted_at: m.admin_logs_field_deleted_at
};

/** The label of a field of a log entry's old or new value; an unknown field shows its key. */
export function logFieldLabel(key: string): string {
	return Object.hasOwn(LOG_FIELD, key) ? LOG_FIELD[key]() : key;
}

// An RFC 3339 timestamp with a time zone, as the services write them.
const TIMESTAMP = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}(:\d{2}(\.\d+)?)?(Z|[+-]\d{2}:\d{2})$/;

/**
 * A value of a log entry's old or new value: a timestamp in the reader's time zone and
 * language, any other value as stored, and "—" for none.
 */
export function logValueText(v: string | null, locale: string): string {
	if (v === null) return '—';
	return TIMESTAMP.test(v) && !Number.isNaN(Date.parse(v)) ? formatDateTime(v, locale) : v;
}

/** Whether v is a key of map (an own key, so `toString` and the like are not). */
function isKeyOf<K extends string>(map: Record<K, unknown>, v: string): v is K {
	return Object.hasOwn(map, v);
}

// A company review's status is a log `status` too; `rejected` reads "Ditolak" here, not the
// "Dihapus" of a rejected job (pending is the report's "Menunggu", checked first).
const REVIEW_STATUS: Record<'approved' | 'rejected', () => string> = {
	approved: m.review_status_approved,
	rejected: m.review_status_rejected
};

const VERIFICATION: Record<VerificationStatus, true> = {
	unverified: true,
	pending: true,
	verified: true,
	rejected: true
};

/**
 * A value of a log entry's old or new value under its field: a known account, job
 * moderation or organization verification status in the reader's language, anything else
 * as {@link logValueText} shows it (an unknown status stays as stored).
 */
export function logValueLabel(key: string, v: string | null, locale: string): string {
	if (v !== null) {
		if (key === 'status' && isKeyOf(USER_STATUS, v)) return userStatusLabel(v);
		// A report decision (ADR-0030 §3): its status and the chosen action.
		if (key === 'status' && isKeyOf(REPORT_STATUS, v)) return reportStatusLabel(v);
		if (key === 'action' && isKeyOf(REPORT_ACTION, v)) return reportActionLabel(v);
		// A company review decision (ADR-0032 §5): pending, approved or rejected.
		if (key === 'status' && isKeyOf(REVIEW_STATUS, v)) return REVIEW_STATUS[v]();
		if (key === 'moderation_status' && isKeyOf(MODERATION, v)) return moderationLabel(v);
		if (key === 'verification_status' && isKeyOf(VERIFICATION, v)) return verificationLabel(v);
	}
	return logValueText(v, locale);
}

/** A total of the dashboard, or "—" when the figure is not available yet (null). */
export function formatCount(v: number | null, locale: string): string {
	return v === null ? '—' : new Intl.NumberFormat(locale === 'en' ? 'en-US' : 'id-ID').format(v);
}

// ---- S18 (ADR-0030) ----

const REPORT_STATUS: Record<ReportStatus, () => string> = {
	pending: m.admin_report_status_pending,
	reviewed: m.admin_report_status_reviewed,
	resolved: m.admin_report_status_resolved,
	dismissed: m.admin_report_status_dismissed
};

export function reportStatusLabel(s: ReportStatus): string {
	return REPORT_STATUS[s]();
}

export function reportStatusVariant(s: ReportStatus): Variant {
	switch (s) {
		case 'pending':
			return 'default';
		case 'reviewed':
			return 'outline';
		default:
			return 'secondary';
	}
}

const REPORT_ACTION: Record<ReportAction, () => string> = {
	review: m.admin_report_action_review,
	dismiss: m.admin_report_action_dismiss,
	warn: m.admin_report_action_warn,
	suspend_user: m.admin_report_action_suspend_user,
	ban_user: m.admin_report_action_ban_user,
	remove_job: m.admin_report_action_remove_job,
	flag_job: m.admin_report_action_flag_job
};

export function reportActionLabel(a: ReportAction): string {
	return REPORT_ACTION[a]();
}

const REPORT_TYPE: Record<ReportTargetType, () => string> = {
	user: m.admin_report_type_user,
	organization: m.admin_report_type_organization,
	job: m.admin_report_type_job,
	message: m.admin_report_type_message,
	company_review: m.admin_report_type_company_review
};

/**
 * The type of a report target as a label of its own, in sentence case (glossary §3): the type
 * caption of a row, the start of the detail sheet's description and the type filter. Inside a
 * sentence the lowercase `targetLabel` of the report feature is used.
 */
export function reportTypeLabel(t: ReportTargetType): string {
	return REPORT_TYPE[t]();
}

const METRIC: Record<AnalyticsMetric, () => string> = {
	users: m.admin_metric_users,
	jobs: m.admin_metric_jobs,
	applications: m.admin_metric_applications,
	revenue: m.admin_metric_revenue
};

export function metricLabel(metric: AnalyticsMetric): string {
	return METRIC[metric]();
}

/** A value of the analytics series: IDR for revenue, a count otherwise, "—" for no data. */
export function formatMetricValue(
	metric: AnalyticsMetric,
	v: number | null,
	locale: string
): string {
	if (v === null) return '—';
	return metric === 'revenue' ? formatIDR(v, locale) : formatCount(v, locale);
}

/** The three growth figures of the dashboard; each one is null on its own (ADR-0030 §6). */
export function growthFigures(g: AdminGrowth) {
	return [
		{ key: 'users', label: m.admin_growth_users, value: g?.users_growth ?? null },
		{ key: 'jobs', label: m.admin_growth_jobs, value: g?.jobs_growth ?? null },
		{
			key: 'applications',
			label: m.admin_growth_applications,
			value: g?.applications_growth ?? null
		}
	];
}

const TX_STATUS: Record<AdminTransactionStatus, () => string> = {
	pending: m.admin_tx_status_pending,
	success: m.admin_tx_status_success,
	failed: m.admin_tx_status_failed
};

export function transactionStatusLabel(s: AdminTransactionStatus): string {
	return TX_STATUS[s]();
}

export function transactionStatusVariant(s: AdminTransactionStatus): Variant {
	return s === 'success' ? 'secondary' : s === 'failed' ? 'destructive' : 'outline';
}

const PAY_METHOD: Record<AdminPaymentMethod, () => string> = {
	qris: m.admin_pay_method_qris,
	va: m.admin_pay_method_va,
	card: m.admin_pay_method_card,
	ewallet: m.admin_pay_method_ewallet
};

export function paymentMethodLabel(p: AdminPaymentMethod): string {
	return PAY_METHOD[p]();
}

export function purposeLabel(p: AdminTransactionPurpose): string {
	return p === 'subscription' ? m.admin_tx_purpose_subscription() : m.admin_tx_purpose_posts();
}

export function subscriptionVariant(s: AdminSubscriptionStatus): Variant {
	switch (s) {
		case 'active':
			return 'secondary';
		case 'pending':
		case 'suspended':
			return 'outline';
		default:
			return 'destructive';
	}
}

const CONTENT_TYPE: Record<ContentType, () => string> = {
	page: m.admin_content_type_page,
	blog: m.admin_content_type_blog,
	faq: m.admin_content_type_faq,
	terms: m.admin_content_type_terms,
	privacy: m.admin_content_type_privacy
};

export function contentTypeLabel(t: ContentType): string {
	return CONTENT_TYPE[t]();
}

const CONTENT_STATUS: Record<ContentStatus, () => string> = {
	draft: m.admin_content_status_draft,
	published: m.admin_content_status_published,
	archived: m.admin_content_status_archived
};

export function contentStatusLabel(s: ContentStatus): string {
	return CONTENT_STATUS[s]();
}

export function contentStatusVariant(s: ContentStatus): Variant {
	return s === 'published' ? 'secondary' : s === 'draft' ? 'outline' : 'default';
}

/** A growth percentage with its sign ("+12,5%"), or "—" when not available yet. */
export function formatGrowth(v: number | null | undefined, locale: string): string {
	if (v === null || v === undefined) return '—';
	return (
		new Intl.NumberFormat(locale === 'en' ? 'en-US' : 'id-ID', {
			maximumFractionDigits: 1,
			signDisplay: 'exceptZero'
		}).format(v) + '%'
	);
}
