import { formatDateTime } from '#lib/features/billing/format.js';
import { statusLabel as verificationLabel } from '#lib/features/organization/labels.js';
import type { VerificationStatus } from '#lib/features/organization/types.js';
import { m } from '#lib/paraglide/messages.js';
import type {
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
	flag: m.admin_action_flag
};

export function actionLabel(a: ModerationAction): string {
	return ACTION[a]();
}

const ENTITY: Record<ModerationEntityType, () => string> = {
	user: m.admin_entity_user,
	organization: m.admin_entity_organization,
	job: m.admin_entity_job,
	report: m.admin_entity_report
};

export function entityLabel(e: ModerationEntityType): string {
	return ENTITY[e]();
}

const LOG_FIELD: Record<string, () => string> = {
	status: m.admin_logs_field_status,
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
		if (key === 'moderation_status' && isKeyOf(MODERATION, v)) return moderationLabel(v);
		if (key === 'verification_status' && isKeyOf(VERIFICATION, v)) return verificationLabel(v);
	}
	return logValueText(v, locale);
}

/** A total of the dashboard, or "—" when the figure is not available yet (null). */
export function formatCount(v: number | null, locale: string): string {
	return v === null ? '—' : new Intl.NumberFormat(locale === 'en' ? 'en-US' : 'id-ID').format(v);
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
