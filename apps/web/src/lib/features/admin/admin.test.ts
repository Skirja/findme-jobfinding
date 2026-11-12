import { describe, expect, it } from 'vitest';
import { ApiError } from '#lib/api/errors.js';
import { formatDateTime } from '#lib/features/billing/format.js';
import { m } from '#lib/paraglide/messages.js';
import { adminErrorMessage, adminFieldMessage, isRoleRefused } from './errors';
import {
	displayStatus,
	formatCount,
	formatGrowth,
	logFieldLabel,
	logValueLabel,
	logValueText
} from './labels';
import {
	ADMIN_PER_PAGE,
	canApprove,
	canFlag,
	canRemove,
	cleanQ,
	emptyJobFilter,
	emptyLogFilter,
	emptyUserFilter,
	entityHref,
	isUserFiltered,
	jobFilterToSearch,
	jobQuery,
	logChanges,
	logFilterToSearch,
	logQuery,
	organizationFilterToSearch,
	organizationQuery,
	parseJobFilter,
	parseLogFilter,
	parseOrganizationFilter,
	parseUserFilter,
	safeWebsite,
	userActions,
	userFilterToSearch,
	userQuery
} from './params';
import {
	reasonBody,
	reasonSchema,
	REASON_MAX,
	removeJobBody,
	removeJobSchema,
	suspendBody,
	suspendSchema,
	verifyBody,
	verifySchema
} from './schemas';
import type { AdminUser } from './types';

const ID = '0192a3b4-0000-7000-8000-000000000001';
const SELF = '0192a3b4-0000-7000-8000-0000000000ad';

function user(over: Partial<AdminUser> = {}): AdminUser {
	return {
		id: ID,
		email: 'budi@example.test',
		role: 'seeker',
		status: 'active',
		email_verified: true,
		last_login_at: null,
		created_at: '2026-11-01T08:00:00Z',
		deleted_at: null,
		suspended_until: null,
		status_reason: null,
		...over
	};
}

// TC-ADMIN-704: the suspend body mirrors SuspendUserRequest (reason 1..500, days 1..365).
describe('TC-ADMIN-704 suspend form', () => {
	it('accepts the bounds', () => {
		expect(suspendSchema.safeParse({ reason: 'x', duration_days: 1 }).success).toBe(true);
		expect(
			suspendSchema.safeParse({ reason: 'x'.repeat(REASON_MAX), duration_days: 365 }).success
		).toBe(true);
	});

	it('refuses a blank, too long reason and an out-of-range or fractional duration', () => {
		expect(suspendSchema.safeParse({ reason: '   ', duration_days: 7 }).success).toBe(false);
		expect(
			suspendSchema.safeParse({ reason: 'x'.repeat(REASON_MAX + 1), duration_days: 7 }).success
		).toBe(false);
		expect(suspendSchema.safeParse({ reason: 'Spam', duration_days: 0 }).success).toBe(false);
		expect(suspendSchema.safeParse({ reason: 'Spam', duration_days: 366 }).success).toBe(false);
		expect(suspendSchema.safeParse({ reason: 'Spam', duration_days: 1.5 }).success).toBe(false);
		expect(suspendSchema.safeParse({ reason: 'Spam', duration_days: null }).success).toBe(false);
	});

	it('counts characters as code points and sends the reason trimmed', () => {
		expect(
			suspendSchema.safeParse({ reason: '😀'.repeat(REASON_MAX), duration_days: 7 }).success
		).toBe(true);
		expect(suspendBody({ reason: '  Spam  ', duration_days: 7 })).toEqual({
			reason: 'Spam',
			duration_days: 7
		});
	});
});

// TC-ADMIN-705, TC-ADMIN-710: ban and reject need a reason of 1..500 characters.
describe('TC-ADMIN-710 reason required', () => {
	it('refuses an empty or blank reason and accepts 1..500', () => {
		expect(reasonSchema.safeParse({ reason: '' }).success).toBe(false);
		expect(reasonSchema.safeParse({ reason: ' \n ' }).success).toBe(false);
		expect(reasonSchema.safeParse({ reason: 'NIB tidak valid' }).success).toBe(true);
		expect(reasonSchema.safeParse({ reason: 'x'.repeat(501) }).success).toBe(false);
		expect(reasonBody({ reason: ' NIB tidak valid ' })).toEqual({ reason: 'NIB tidak valid' });
	});
});

// TC-ADMIN-709: the verify note is optional (blank is sent as null) and at most 500.
describe('TC-ADMIN-709 verify note', () => {
	it('is optional and bounded', () => {
		expect(verifySchema.safeParse({ note: '' }).success).toBe(true);
		expect(verifySchema.safeParse({ note: 'x'.repeat(500) }).success).toBe(true);
		expect(verifySchema.safeParse({ note: 'x'.repeat(501) }).success).toBe(false);
		expect(verifyBody({ note: '   ' })).toEqual({ note: null });
		expect(verifyBody({ note: ' Dokumen sah ' })).toEqual({ note: 'Dokumen sah' });
	});
});

// TC-ADMIN-713: the remove body mirrors RemoveJobRequest (flag|remove, reason, notify).
describe('TC-ADMIN-713 remove job body', () => {
	it('takes flag or remove, a reason and the notice flag', () => {
		const ok = { action: 'remove' as const, reason: 'Spam', notify_employer: true };
		expect(removeJobSchema.safeParse(ok).success).toBe(true);
		expect(removeJobSchema.safeParse({ ...ok, action: 'flag' }).success).toBe(true);
		expect(removeJobSchema.safeParse({ ...ok, action: 'delete' }).success).toBe(false);
		expect(removeJobSchema.safeParse({ ...ok, reason: '  ' }).success).toBe(false);
		expect(removeJobSchema.safeParse({ ...ok, reason: 'x'.repeat(501) }).success).toBe(false);
		expect(removeJobSchema.safeParse({ ...ok, notify_employer: 'yes' }).success).toBe(false);
	});

	it('sends every field, the reason trimmed', () => {
		expect(
			removeJobBody({ action: 'flag', reason: ' Judul menyesatkan ', notify_employer: false })
		).toEqual({
			action: 'flag',
			reason: 'Judul menyesatkan',
			notify_employer: false
		});
	});

	it('offers approve for pending or flagged and remove until removed', () => {
		expect(canApprove({ moderation_status: 'pending' })).toBe(true);
		expect(canApprove({ moderation_status: 'flagged' })).toBe(true);
		expect(canApprove({ moderation_status: 'approved' })).toBe(false);
		expect(canApprove({ moderation_status: 'rejected' })).toBe(false);
		expect(canRemove({ moderation_status: 'approved' })).toBe(true);
		expect(canRemove({ moderation_status: 'flagged' })).toBe(true);
		expect(canRemove({ moderation_status: 'rejected' })).toBe(false);
	});

	it('offers flag only for a pending or approved job (ADR-0029 §5)', () => {
		expect(canFlag({ moderation_status: 'pending' })).toBe(true);
		expect(canFlag({ moderation_status: 'approved' })).toBe(true);
		expect(canFlag({ moderation_status: 'flagged' })).toBe(false);
		expect(canFlag({ moderation_status: 'rejected' })).toBe(false);
	});
});

// TC-ADMIN-702: the user filters live in the URL and map to the contract's query.
describe('TC-ADMIN-702 user filters', () => {
	it('sends only what is set', () => {
		expect(userQuery(emptyUserFilter())).toEqual({
			sort: 'created_at:desc',
			page: 1,
			per_page: ADMIN_PER_PAGE
		});
		expect(isUserFiltered(emptyUserFilter())).toBe(false);
		expect(userFilterToSearch(emptyUserFilter()).toString()).toBe('');
	});

	it('round-trips through the URL and drops values the contract refuses', () => {
		const f = {
			role: 'employer' as const,
			status: 'deleted' as const,
			q: ' budi@ ',
			sort: 'email:asc' as const,
			page: 3
		};
		const sp = userFilterToSearch(f);
		expect(parseUserFilter(sp)).toEqual({ ...f, q: 'budi@' });
		expect(userQuery(f)).toMatchObject({ role: 'employer', status: 'deleted', q: 'budi@' });
		expect(parseUserFilter(new URLSearchParams('role=root&status=x&sort=name&page=-2'))).toEqual(
			emptyUserFilter()
		);
		expect(cleanQ('x'.repeat(150))).toHaveLength(100);
	});
});

// TC-ADMIN-704..707: actions follow the account state; none on admins, oneself or the deleted.
describe('TC-ADMIN-706 user actions', () => {
	it('follows the state rules of ADR-0029', () => {
		expect(userActions(user(), SELF)).toEqual(['suspend', 'ban', 'delete']);
		expect(userActions(user({ status: 'suspended' }), SELF)).toEqual([
			'suspend',
			'ban',
			'restore',
			'delete'
		]);
		expect(userActions(user({ status: 'banned' }), SELF)).toEqual(['restore', 'delete']);
	});

	it('offers nothing on an admin, the caller or a deleted account', () => {
		expect(userActions(user({ role: 'admin' }), SELF)).toEqual([]);
		expect(userActions(user({ id: SELF }), SELF)).toEqual([]);
		expect(userActions(user({ deleted_at: '2026-11-10T00:00:00Z' }), SELF)).toEqual([]);
		expect(displayStatus(user({ deleted_at: '2026-11-10T00:00:00Z' }))).toBe('deleted');
		expect(displayStatus(user({ status: 'banned' }))).toBe('banned');
	});
});

// TC-ADMIN-708, TC-ADMIN-711, TC-ADMIN-721: queue and log filters.
describe('TC-ADMIN-721 queue and log filters', () => {
	it('maps the organization type', () => {
		const f = parseOrganizationFilter(new URLSearchParams('type=campus&page=2'));
		expect(f).toEqual({ type: 'campus', page: 2 });
		expect(organizationQuery(f)).toEqual({ type: 'campus', page: 2, per_page: ADMIN_PER_PAGE });
		expect(organizationFilterToSearch(f).toString()).toBe('type=campus&page=2');
		expect(parseOrganizationFilter(new URLSearchParams('type=school')).type).toBeNull();
	});

	it('maps the moderation status and keeps only a uuid organization', () => {
		const f = parseJobFilter(new URLSearchParams(`status=flagged&organization_id=${ID}`));
		expect(jobQuery(f)).toEqual({
			status: 'flagged',
			organization_id: ID,
			page: 1,
			per_page: ADMIN_PER_PAGE
		});
		expect(parseJobFilter(jobFilterToSearch(f))).toEqual(f);
		expect(parseJobFilter(new URLSearchParams('organization_id=abc')).organizationId).toBe('');
		expect(jobQuery(emptyJobFilter())).toEqual({ page: 1, per_page: ADMIN_PER_PAGE });
	});

	it('maps every log filter', () => {
		const f = parseLogFilter(
			new URLSearchParams(`action=suspend&entity_type=user&admin_id=${SELF}&entity_id=${ID}`)
		);
		expect(logQuery(f)).toEqual({
			action: 'suspend',
			entity_type: 'user',
			admin_id: SELF,
			entity_id: ID,
			page: 1,
			per_page: ADMIN_PER_PAGE
		});
		expect(parseLogFilter(logFilterToSearch(f))).toEqual(f);
		expect(logQuery(emptyLogFilter())).toEqual({ page: 1, per_page: ADMIN_PER_PAGE });
		expect(parseLogFilter(new URLSearchParams('action=hack&entity_type=x')).action).toBeNull();
	});

	it('shows old → new per field', () => {
		expect(logChanges({ status: 'active' }, { status: 'suspended', suspended: true })).toEqual([
			{ key: 'status', from: 'active', to: 'suspended' },
			{ key: 'suspended', from: null, to: 'true' }
		]);
		expect(logChanges(null, null)).toEqual([]);
		expect(entityHref('user', ID)).toBe(`/admin/users/${ID}`);
		expect(entityHref('job', ID)).toBeNull();
	});
});

// TC-ADMIN-721: known fields of a log entry get a label, timestamps are localized.
describe('TC-ADMIN-721 log values', () => {
	it('labels known fields and falls back to the key', () => {
		expect(logFieldLabel('status')).toBe(m.admin_logs_field_status());
		expect(logFieldLabel('moderation_status')).toBe(m.admin_logs_field_moderation_status());
		expect(logFieldLabel('verification_status')).toBe(m.admin_logs_field_verification_status());
		expect(logFieldLabel('suspended_until')).toBe(m.admin_logs_field_suspended_until());
		expect(logFieldLabel('deleted_at')).toBe(m.admin_logs_field_deleted_at());
		expect(logFieldLabel('something_else')).toBe('something_else');
		expect(logFieldLabel('toString')).toBe('toString');
	});

	it('formats timestamps and keeps other values', () => {
		const at = '2026-12-13T10:15:30.123456Z';
		expect(logValueText(at, 'en')).toBe(formatDateTime(at, 'en'));
		expect(logValueText(at, 'id')).toBe(formatDateTime(at, 'id'));
		expect(logValueText(at, 'en')).not.toContain('T10:15');
		expect(logValueText('2026-12-13T17:15:30+07:00', 'en')).toBe(
			formatDateTime('2026-12-13T17:15:30+07:00', 'en')
		);
		expect(logValueText('suspended', 'en')).toBe('suspended');
		expect(logValueText('2026-12-13', 'en')).toBe('2026-12-13');
		expect(logValueText('2026-13-45T99:99:99Z', 'en')).toBe('2026-13-45T99:99:99Z');
		expect(logValueText(null, 'en')).toBe('—');
	});

	it('shows known status values of the status fields as labels', () => {
		expect(logValueLabel('status', 'active', 'id')).toBe(m.admin_user_status_active());
		expect(logValueLabel('status', 'suspended', 'id')).toBe(m.admin_user_status_suspended());
		expect(logValueLabel('status', 'banned', 'en')).toBe(m.admin_user_status_banned());
		expect(logValueLabel('moderation_status', 'pending', 'id')).toBe(m.admin_moderation_pending());
		expect(logValueLabel('moderation_status', 'approved', 'id')).toBe(
			m.admin_moderation_approved()
		);
		expect(logValueLabel('moderation_status', 'flagged', 'id')).toBe(m.admin_moderation_flagged());
		expect(logValueLabel('moderation_status', 'rejected', 'id')).toBe(
			m.admin_moderation_rejected()
		);
		expect(logValueLabel('verification_status', 'pending', 'id')).toBe(m.org_status_pending());
		expect(logValueLabel('verification_status', 'verified', 'id')).toBe(m.org_status_verified());
		expect(logValueLabel('verification_status', 'rejected', 'id')).toBe(m.org_status_rejected());
		expect(logValueLabel('status', 'active', 'id')).not.toBe('active');
	});

	it('falls back to the raw value, a localized timestamp or a dash', () => {
		expect(logValueLabel('status', 'archived', 'id')).toBe('archived');
		expect(logValueLabel('status', 'toString', 'id')).toBe('toString');
		expect(logValueLabel('moderation_status', 'active', 'id')).toBe('active');
		expect(logValueLabel('verification_status', 'flagged', 'id')).toBe('flagged');
		expect(logValueLabel('other', 'suspended', 'id')).toBe('suspended');
		const at = '2026-12-13T10:15:30Z';
		expect(logValueLabel('suspended_until', at, 'en')).toBe(formatDateTime(at, 'en'));
		expect(logValueLabel('status', null, 'en')).toBe('—');
	});
});

// TC-ADMIN-701: totals not available yet (null) show as a dash.
describe('TC-ADMIN-701 dashboard figures', () => {
	it('formats totals and shows a dash for null', () => {
		expect(formatCount(null, 'id')).toBe('—');
		expect(formatCount(15000, 'id')).toBe('15.000');
		expect(formatCount(15000, 'en')).toBe('15,000');
		expect(formatGrowth(null, 'en')).toBe('—');
		expect(formatGrowth(12.5, 'en')).toBe('+12.5%');
	});
});

describe('admin errors', () => {
	it('words the server errors', () => {
		const conflict = new ApiError({ status: 409, code: 'INVALID_STATE', message: 'x' });
		expect(adminErrorMessage(conflict)).not.toBe('x');
		expect(
			isRoleRefused(new ApiError({ status: 403, code: 'ROLE_NOT_ALLOWED', message: '' }))
		).toBe(true);
		expect(isRoleRefused(conflict)).toBe(false);
		// A provider's 403 FORBIDDEN is an error of the call, not a non-admin caller.
		expect(isRoleRefused(new ApiError({ status: 403, code: 'FORBIDDEN', message: '' }))).toBe(
			false
		);
		expect(adminFieldMessage('reason', 'unknown_code', 'server text')).toBe('server text');
		expect(adminFieldMessage('reason', 'required', 'x')).not.toBe('x');
	});

	it('links only an http(s) website', () => {
		expect(safeWebsite('https://example.com')).toBe('https://example.com/');
		expect(safeWebsite('javascript:alert(1)')).toBeNull();
		expect(safeWebsite('example.com')).toBeNull();
		expect(safeWebsite(null)).toBeNull();
	});
});

describe('TC-ADMIN-708 verification queue refresh', () => {
	it('reads the queue again before its 5-minute presigned image URLs expire', async () => {
		const { REVIEW_URL_REFRESH_MS } = await import('./queries');
		expect(REVIEW_URL_REFRESH_MS).toBeGreaterThan(0);
		expect(REVIEW_URL_REFRESH_MS).toBeLessThan(5 * 60_000);
	});
});
