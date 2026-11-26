import { describe, expect, it } from 'vitest';
import { ApiError } from '#lib/api/errors.js';
import { formatIDR } from '#lib/features/billing/format.js';
import { m } from '#lib/paraglide/messages.js';
import {
	adminErrorMessage,
	contentDeleteError,
	resolveSideActionError,
	s18FieldMessage
} from './errors';
import {
	contentStatusLabel,
	contentTypeLabel,
	formatMetricValue,
	growthFigures,
	logFieldLabel,
	logValueLabel,
	metricLabel,
	paymentMethodLabel,
	reportActionLabel,
	reportStatusLabel,
	transactionStatusLabel
} from './labels';
import {
	ADMIN_PER_PAGE,
	ANALYTICS_MAX_DAYS,
	addDays,
	analyticsFilterToSearch,
	analyticsQuery,
	analyticsRangeError,
	canPublish,
	chartPoints,
	contentFilterToSearch,
	contentQuery,
	defaultAnalyticsFilter,
	deletePlanOutcome,
	emptyContentFilter,
	emptyReportFilter,
	emptySubscriptionFilter,
	emptyTransactionFilter,
	isDay,
	isProtectedPlan,
	parseAnalyticsFilter,
	parseContentFilter,
	parseReportFilter,
	parseSubscriptionFilter,
	parseTransactionFilter,
	reportActions,
	reportFilterToSearch,
	reportQuery,
	reportTargetHref,
	subscriptionFilterToSearch,
	subscriptionQuery,
	todayUTC,
	transactionFilterToSearch,
	transactionQuery,
	transactionRangeInvalid
} from './params';
import {
	contentBody,
	contentForm,
	contentSchema,
	featureLines,
	NOTE_MAX,
	planBody,
	planForm,
	planSchema,
	resolveReportBody,
	resolveReportSchema
} from './schemas';
import type { AdminContent, AdminPlan, ContentForm, PlanForm } from './types';

const ID = '0192a3b4-0000-7000-8000-000000000001';
const ORG = '0192a3b4-0000-7000-8000-0000000000aa';

// ---- Reports (FR-714, FR-715) ----

// TC-ADMIN-714: the queue filters by status and target type, newest first, page-based.
describe('TC-ADMIN-714 report filters', () => {
	it('sends only what is set', () => {
		// U6 (owner decision, campus-admin-07): the queue opens on "Menunggu", so the default
		// filter asks for pending reports; every report is `status=all` (TC-UX-602).
		expect(reportQuery(emptyReportFilter())).toEqual({
			status: 'pending',
			page: 1,
			per_page: ADMIN_PER_PAGE
		});
		expect(reportFilterToSearch(emptyReportFilter()).toString()).toBe('');
	});

	it('round-trips through the URL and drops values the contract refuses', () => {
		const f = parseReportFilter(new URLSearchParams('status=reviewed&target_type=job&page=2'));
		expect(f).toEqual({ status: 'reviewed', targetType: 'job', page: 2 });
		expect(reportQuery(f)).toEqual({
			status: 'reviewed',
			target_type: 'job',
			page: 2,
			per_page: ADMIN_PER_PAGE
		});
		expect(parseReportFilter(reportFilterToSearch(f))).toEqual(f);
		expect(parseReportFilter(new URLSearchParams('status=open&target_type=post'))).toEqual(
			emptyReportFilter()
		);
		for (const t of ['user', 'organization', 'job', 'message', 'company_review']) {
			expect(parseReportFilter(new URLSearchParams(`target_type=${t}`)).targetType).toBe(t);
		}
	});

	it('links a reported account to its admin page only', () => {
		expect(reportTargetHref('user', ID)).toBe(`/admin/users/${ID}`);
		expect(reportTargetHref('job', ID)).toBeNull();
		expect(reportTargetHref('organization', ID)).toBeNull();
	});
});

// TC-ADMIN-715: the actions follow ADR-0030 §3 (target type and status).
describe('TC-ADMIN-715 report actions', () => {
	it('offers review only on a pending report, and the target-specific actions', () => {
		expect(reportActions({ target_type: 'user', status: 'pending' })).toEqual([
			'review',
			'warn',
			'suspend_user',
			'ban_user',
			'dismiss'
		]);
		expect(reportActions({ target_type: 'job', status: 'pending' })).toEqual([
			'review',
			'warn',
			'remove_job',
			'flag_job',
			'dismiss'
		]);
		expect(reportActions({ target_type: 'organization', status: 'reviewed' })).toEqual([
			'warn',
			'dismiss'
		]);
		expect(reportActions({ target_type: 'message', status: 'pending' })).toEqual([
			'review',
			'warn',
			'dismiss'
		]);
		expect(reportActions({ target_type: 'company_review', status: 'reviewed' })).toEqual([
			'warn',
			'dismiss'
		]);
	});

	it('offers nothing on a resolved or dismissed report', () => {
		expect(reportActions({ target_type: 'user', status: 'resolved' })).toEqual([]);
		expect(reportActions({ target_type: 'job', status: 'dismissed' })).toEqual([]);
	});

	it('needs a note for suspend and ban, and 1..365 days for suspend', () => {
		const ok = (action: string, note: string, duration_days: number) =>
			resolveReportSchema.safeParse({ action, note, duration_days }).success;
		expect(ok('warn', '', 7)).toBe(true);
		expect(ok('dismiss', '', 0)).toBe(true);
		expect(ok('review', 'x'.repeat(NOTE_MAX), 7)).toBe(true);
		expect(ok('warn', 'x'.repeat(NOTE_MAX + 1), 7)).toBe(false);
		expect(ok('ban_user', '  ', 7)).toBe(false);
		expect(ok('ban_user', 'Penipuan', 7)).toBe(true);
		expect(ok('suspend_user', '', 7)).toBe(false);
		expect(ok('suspend_user', 'Spam', 0)).toBe(false);
		expect(ok('suspend_user', 'Spam', 366)).toBe(false);
		expect(ok('suspend_user', 'Spam', 2.5)).toBe(false);
		expect(ok('suspend_user', 'Spam', 1)).toBe(true);
		expect(ok('suspend_user', 'Spam', 365)).toBe(true);
		expect(ok('delete_everything', '', 7)).toBe(false);
	});

	it('sends the note trimmed (left out when blank) and days only for suspend', () => {
		expect(resolveReportBody({ action: 'warn', note: '  ', duration_days: 7 })).toEqual({
			action: 'warn'
		});
		expect(resolveReportBody({ action: 'remove_job', note: ' Palsu ', duration_days: 7 })).toEqual({
			action: 'remove_job',
			note: 'Palsu'
		});
		expect(resolveReportBody({ action: 'suspend_user', note: ' Spam ', duration_days: 3 })).toEqual(
			{ action: 'suspend_user', note: 'Spam', duration_days: 3 }
		);
	});

	it('labels the statuses and actions', () => {
		expect(reportStatusLabel('pending')).toBe(m.admin_report_status_pending());
		expect(reportStatusLabel('dismissed')).toBe(m.admin_report_status_dismissed());
		expect(reportActionLabel('suspend_user')).toBe(m.admin_report_action_suspend_user());
		expect(reportActionLabel('flag_job')).toBe(m.admin_report_action_flag_job());
	});
});

// ---- Analytics (FR-716) ----

const TODAY = '2026-11-15';

// TC-ADMIN-716: metric and date range with the ADR-0030 §5 defaults and rules.
describe('TC-ADMIN-716 analytics filters', () => {
	it('knows a calendar day and the UTC today', () => {
		expect(isDay('2026-02-28')).toBe(true);
		expect(isDay('2026-02-30')).toBe(false);
		expect(isDay('2026-2-1')).toBe(false);
		expect(isDay('')).toBe(false);
		expect(todayUTC(new Date('2026-11-15T23:30:00-05:00'))).toBe('2026-11-16');
		expect(addDays('2026-03-01', -1)).toBe('2026-02-28');
		expect(addDays('2026-12-31', 1)).toBe('2027-01-01');
	});

	it('defaults to users over the last 30 days ending today', () => {
		const f = defaultAnalyticsFilter(TODAY);
		expect(f).toEqual({ metric: 'users', start: '2026-10-17', end: TODAY });
		expect(parseAnalyticsFilter(new URLSearchParams(''), TODAY)).toEqual(f);
		expect(analyticsFilterToSearch(f, TODAY).toString()).toBe('');
		expect(analyticsQuery(f)).toEqual({
			metric: 'users',
			start_date: '2026-10-17',
			end_date: TODAY
		});
	});

	it('round-trips through the URL and drops values the contract refuses', () => {
		const f = { metric: 'revenue' as const, start: '2026-01-01', end: '2026-01-31' };
		expect(parseAnalyticsFilter(analyticsFilterToSearch(f, TODAY), TODAY)).toEqual(f);
		const bad = parseAnalyticsFilter(
			new URLSearchParams('metric=visits&start_date=x&end_date=2026-13-01'),
			TODAY
		);
		expect(bad).toEqual(defaultAnalyticsFilter(TODAY));
		// Without a start the range is the 30 days ending on the chosen end.
		expect(parseAnalyticsFilter(new URLSearchParams('end_date=2026-06-30'), TODAY)).toEqual({
			metric: 'users',
			start: '2026-06-01',
			end: '2026-06-30'
		});
	});

	it('refuses a reversed range, a range over 366 days and a future date', () => {
		const f = (start: string, end: string) => ({ metric: 'jobs' as const, start, end });
		expect(analyticsRangeError(f('2026-11-01', '2026-11-15'), TODAY)).toBeNull();
		expect(analyticsRangeError(f(TODAY, TODAY), TODAY)).toBeNull();
		expect(analyticsRangeError(f('2026-11-10', '2026-11-01'), TODAY)).toBe('order');
		expect(analyticsRangeError(f('2026-11-01', '2026-11-16'), TODAY)).toBe('future');
		const longest = addDays(TODAY, -(ANALYTICS_MAX_DAYS - 1));
		expect(analyticsRangeError(f(longest, TODAY), TODAY)).toBeNull();
		expect(analyticsRangeError(f(addDays(longest, -1), TODAY), TODAY)).toBe('too_long');
	});

	it('keeps a day without stats as a gap, not a zero', () => {
		const pts = chartPoints([
			{ date: '2026-11-01', value: 18 },
			{ date: '2026-11-02', value: null },
			{ date: '2026-11-03', value: 0 }
		]);
		expect(pts.map((p) => p.value)).toEqual([18, null, 0]);
		expect(pts[0].date.toISOString()).toBe('2026-11-01T00:00:00.000Z');
	});

	it('shows revenue in IDR, counts as numbers and a dash for no data', () => {
		expect(formatMetricValue('revenue', 1500000, 'id')).toBe(formatIDR(1500000, 'id'));
		expect(formatMetricValue('users', 1500, 'en')).toBe('1,500');
		expect(formatMetricValue('jobs', null, 'en')).toBe('—');
		expect(metricLabel('applications')).toBe(m.admin_metric_applications());
	});
});

// TC-ADMIN-701 (S18 fields, ADR-0030 §6): each growth figure may be null on its own.
describe('TC-ADMIN-701 dashboard growth', () => {
	it('lists the three figures, null when the earlier window was empty', () => {
		expect(growthFigures(null).map((g) => g.value)).toEqual([null, null, null]);
		expect(
			growthFigures({ users_growth: 12.5, jobs_growth: null, applications_growth: -3 }).map(
				(g) => g.value
			)
		).toEqual([12.5, null, -3]);
	});
});

// ---- Billing (FR-717..FR-719) ----

// TC-ADMIN-717: subscription filters.
describe('TC-ADMIN-717 subscription filters', () => {
	it('maps status, plan and organization; keeps only uuids', () => {
		expect(subscriptionQuery(emptySubscriptionFilter())).toEqual({
			page: 1,
			per_page: ADMIN_PER_PAGE
		});
		const f = parseSubscriptionFilter(
			new URLSearchParams(`status=active&plan_id=${ID}&organization_id=${ORG}&page=3`)
		);
		expect(subscriptionQuery(f)).toEqual({
			status: 'active',
			plan_id: ID,
			organization_id: ORG,
			page: 3,
			per_page: ADMIN_PER_PAGE
		});
		expect(parseSubscriptionFilter(subscriptionFilterToSearch(f))).toEqual(f);
		expect(
			parseSubscriptionFilter(new URLSearchParams('status=trial&plan_id=abc')).status
		).toBeNull();
		expect(parseSubscriptionFilter(new URLSearchParams('plan_id=abc')).planId).toBe('');
	});
});

// TC-ADMIN-718: transaction filters; `from` after `to` is refused before sending.
describe('TC-ADMIN-718 transaction filters', () => {
	it('maps every filter', () => {
		expect(transactionQuery(emptyTransactionFilter())).toEqual({
			page: 1,
			per_page: ADMIN_PER_PAGE
		});
		const f = parseTransactionFilter(
			new URLSearchParams(
				`status=success&payment_method=qris&organization_id=${ORG}&from=2026-11-01&to=2026-11-15`
			)
		);
		expect(transactionQuery(f)).toEqual({
			status: 'success',
			payment_method: 'qris',
			organization_id: ORG,
			from: '2026-11-01',
			to: '2026-11-15',
			page: 1,
			per_page: ADMIN_PER_PAGE
		});
		expect(parseTransactionFilter(transactionFilterToSearch(f))).toEqual(f);
		const bad = parseTransactionFilter(
			new URLSearchParams('status=paid&payment_method=cash&from=2026-02-30')
		);
		expect(bad).toEqual(emptyTransactionFilter());
	});

	it('flags a reversed range', () => {
		const f = { ...emptyTransactionFilter(), from: '2026-11-10', to: '2026-11-01' };
		expect(transactionRangeInvalid(f)).toBe(true);
		expect(transactionRangeInvalid({ ...f, to: '2026-11-10' })).toBe(false);
		expect(transactionRangeInvalid({ ...f, to: '' })).toBe(false);
	});

	it('labels statuses and methods', () => {
		expect(transactionStatusLabel('success')).toBe(m.admin_tx_status_success());
		expect(paymentMethodLabel('va')).toBe(m.admin_pay_method_va());
	});
});

const PLAN: AdminPlan = {
	id: ID,
	name: 'Pro',
	slug: 'pro',
	price_idr: 999000,
	duration_days: 30,
	post_limit: 15,
	is_featured_allowed: true,
	is_sponsored_allowed: false,
	has_analytics: true,
	has_talent_pool: false,
	features: ['15 lowongan', 'Analitik'],
	is_active: true,
	active_subscriptions: 4
};

function plan(over: Partial<PlanForm> = {}): PlanForm {
	return { ...planForm(null), name: 'Pro', slug: 'pro', ...over };
}

// TC-ADMIN-719: the plan form mirrors CreatePlanRequest / UpdatePlanRequest.
describe('TC-ADMIN-719 plan form', () => {
	it('starts with the contract defaults', () => {
		expect(planForm(null)).toMatchObject({
			is_active: true,
			is_featured_allowed: false,
			is_sponsored_allowed: false,
			has_analytics: false,
			has_talent_pool: false,
			features: ''
		});
		expect(planForm(PLAN)).toMatchObject({
			name: 'Pro',
			slug: 'pro',
			price_idr: 999000,
			features: '15 lowongan\nAnalitik'
		});
	});

	it('accepts the bounds', () => {
		expect(planSchema.safeParse(plan()).success).toBe(true);
		expect(
			planSchema.safeParse(
				plan({
					name: 'x'.repeat(50),
					slug: 'a-b-c-1',
					price_idr: 0,
					duration_days: 3650,
					post_limit: 100000
				})
			).success
		).toBe(true);
		expect(planSchema.safeParse(plan({ price_idr: 1_000_000_000 })).success).toBe(true);
		expect(
			planSchema.safeParse(
				plan({ features: Array.from({ length: 20 }, () => 'x'.repeat(100)).join('\n') })
			).success
		).toBe(true);
	});

	it('refuses what the contract refuses', () => {
		const bad = (over: Partial<PlanForm>) => planSchema.safeParse(plan(over)).success;
		expect(bad({ name: '  ' })).toBe(false);
		expect(bad({ name: 'x'.repeat(51) })).toBe(false);
		expect(bad({ slug: 'Pro' })).toBe(false);
		expect(bad({ slug: 'pro--plus' })).toBe(false);
		expect(bad({ slug: '-pro' })).toBe(false);
		expect(bad({ slug: 'x'.repeat(51) })).toBe(false);
		expect(bad({ price_idr: -1 })).toBe(false);
		expect(bad({ price_idr: 1_000_000_001 })).toBe(false);
		expect(bad({ price_idr: 10.5 })).toBe(false);
		expect(bad({ duration_days: 0 })).toBe(false);
		expect(bad({ duration_days: 3651 })).toBe(false);
		expect(bad({ post_limit: 0 })).toBe(false);
		expect(bad({ post_limit: 100001 })).toBe(false);
		expect(bad({ features: Array.from({ length: 21 }, () => 'x').join('\n') })).toBe(false);
		expect(bad({ features: 'x'.repeat(101) })).toBe(false);
	});

	it('sends trimmed values and one feature per non-blank line', () => {
		expect(featureLines(' a \n\n  b\r\n ')).toEqual(['a', 'b']);
		expect(planBody(plan({ name: ' Pro ', features: 'Satu\n\nDua' }))).toEqual({
			name: 'Pro',
			slug: 'pro',
			price_idr: 0,
			duration_days: 30,
			post_limit: 1,
			is_featured_allowed: false,
			is_sponsored_allowed: false,
			has_analytics: false,
			has_talent_pool: false,
			features: ['Satu', 'Dua'],
			is_active: true
		});
	});

	it('tells deleted from deactivated and protects the campus partnership plan', () => {
		expect(deletePlanOutcome({ id: ID, deleted: true, is_active: false })).toBe('deleted');
		expect(deletePlanOutcome({ id: ID, deleted: false, is_active: false })).toBe('deactivated');
		expect(isProtectedPlan({ slug: 'campus-partnership' })).toBe(true);
		expect(isProtectedPlan(PLAN)).toBe(false);
	});

	it('words PLAN_IN_USE and SLUG_TAKEN', () => {
		expect(
			adminErrorMessage(new ApiError({ status: 409, code: 'PLAN_IN_USE', message: 'x' }))
		).toBe(m.admin_err_plan_in_use());
		expect(adminErrorMessage(new ApiError({ status: 409, code: 'SLUG_TAKEN', message: 'x' }))).toBe(
			m.admin_err_slug_taken()
		);
		expect(s18FieldMessage('slug', 'invalid', 'x')).toBe(m.admin_v_slug());
		expect(s18FieldMessage('name', 'required', 'x')).toBe(m.admin_v_required());
		expect(s18FieldMessage('parent_id', 'invalid', 'x')).toBe(m.admin_v_parent());
		expect(s18FieldMessage('action', 'invalid', 'x')).toBe(m.admin_v_action());
		expect(s18FieldMessage('price_idr', 'out_of_range', 'x')).toBe(m.admin_v_range());
		expect(s18FieldMessage('name', 'weird', 'server text')).toBe('server text');
	});
});

// ---- CMS (FR-720) ----

function content(over: Partial<ContentForm> = {}): ContentForm {
	return {
		...contentForm(null),
		slug: 'tips-cv',
		title: 'Tips CV',
		body: '# Tips\n\nIsi.',
		...over
	};
}

const ITEM: AdminContent = {
	id: ID,
	slug: 'tips-cv',
	title: 'Tips CV',
	body: '# Tips',
	type: 'blog',
	status: 'draft',
	parent_id: null,
	metadata: { seo_title: 'Tips', og_image: 'https://cdn.example.test/a.png' },
	author_id: ORG,
	published_at: null,
	created_at: '2026-11-01T00:00:00Z',
	updated_at: '2026-11-02T00:00:00Z'
};

// TC-ADMIN-720: the content form mirrors CreateContentRequest / UpdateContentRequest.
describe('TC-ADMIN-720 content form', () => {
	it('words a refused delete of content that still has children', () => {
		expect(
			contentDeleteError(new ApiError({ status: 409, code: 'INVALID_STATE', message: 'x' }))
		).toBe(m.admin_cms_delete_has_children());
		expect(contentDeleteError(new ApiError({ status: 404, code: 'NOT_FOUND', message: 'x' }))).toBe(
			m.admin_err_not_found()
		);
		expect(contentDeleteError(new Error('network'))).toBe(m.admin_err_generic());
	});

	it('starts as a draft page and loads an item', () => {
		expect(contentForm(null)).toMatchObject({
			type: 'page',
			status: 'draft',
			parent_id: '',
			seo_title: '',
			seo_description: '',
			og_image: ''
		});
		expect(contentForm(ITEM)).toMatchObject({
			slug: 'tips-cv',
			type: 'blog',
			seo_title: 'Tips',
			seo_description: '',
			og_image: 'https://cdn.example.test/a.png'
		});
	});

	it('accepts the bounds', () => {
		expect(contentSchema.safeParse(content()).success).toBe(true);
		expect(
			contentSchema.safeParse(
				content({
					slug: 'a'.repeat(255),
					title: 'x'.repeat(255),
					body: 'x'.repeat(100000),
					seo_title: 'x'.repeat(255),
					seo_description: 'x'.repeat(500),
					og_image: 'https://a.test/' + 'x'.repeat(485),
					parent_id: ID
				})
			).success
		).toBe(true);
	});

	it('refuses what the contract refuses', () => {
		const bad = (over: Partial<ContentForm>) => contentSchema.safeParse(content(over)).success;
		expect(bad({ slug: 'Tips CV' })).toBe(false);
		expect(bad({ slug: 'a'.repeat(256) })).toBe(false);
		expect(bad({ title: ' ' })).toBe(false);
		expect(bad({ title: 'x'.repeat(256) })).toBe(false);
		expect(bad({ body: ' \n ' })).toBe(false);
		expect(bad({ body: 'x'.repeat(100001) })).toBe(false);
		expect(bad({ seo_title: 'x'.repeat(256) })).toBe(false);
		expect(bad({ seo_description: 'x'.repeat(501) })).toBe(false);
		expect(bad({ og_image: 'http://a.test/x.png' })).toBe(false);
		expect(bad({ og_image: 'javascript:alert(1)' })).toBe(false);
		expect(bad({ og_image: 'https://a.test/' + 'x'.repeat(486) })).toBe(false);
		expect(bad({ parent_id: 'abc' })).toBe(false);
		expect(bad({ type: 'news' as ContentForm['type'] })).toBe(false);
		expect(bad({ status: 'deleted' as ContentForm['status'] })).toBe(false);
	});

	it('sends trimmed values, only the metadata given and a null parent when blank', () => {
		expect(
			contentBody(content({ title: ' Tips CV ', seo_title: ' SEO ', og_image: '  ' }))
		).toEqual({
			slug: 'tips-cv',
			title: 'Tips CV',
			body: '# Tips\n\nIsi.',
			type: 'page',
			status: 'draft',
			parent_id: null,
			metadata: { seo_title: 'SEO' }
		});
		expect(contentBody(content({ parent_id: ID.toUpperCase() })).parent_id).toBe(ID);
	});

	it('maps the list filters and the publish rule', () => {
		const f = parseContentFilter(new URLSearchParams('type=faq&status=published&q=%20cv%20'));
		expect(f).toEqual({ type: 'faq', status: 'published', q: 'cv', page: 1 });
		expect(contentQuery(f)).toEqual({
			type: 'faq',
			status: 'published',
			q: 'cv',
			page: 1,
			per_page: ADMIN_PER_PAGE
		});
		expect(parseContentFilter(contentFilterToSearch(f))).toEqual(f);
		expect(contentQuery(emptyContentFilter())).toEqual({ page: 1, per_page: ADMIN_PER_PAGE });
		expect(parseContentFilter(new URLSearchParams('type=news&status=deleted'))).toEqual(
			emptyContentFilter()
		);
		expect(canPublish({ status: 'draft' })).toBe(true);
		expect(canPublish({ status: 'archived' })).toBe(true);
		expect(canPublish({ status: 'published' })).toBe(false);
		expect(contentTypeLabel('privacy')).toBe(m.admin_content_type_privacy());
		expect(contentStatusLabel('archived')).toBe(m.admin_content_status_archived());
	});
});

describe('TC-ADMIN-721 report log values (ADR-0030 §3)', () => {
	it('labels the status and action of a report decision', () => {
		expect(logValueLabel('status', 'dismissed', 'id')).toBe(reportStatusLabel('dismissed'));
		expect(logValueLabel('status', 'reviewed', 'id')).toBe(reportStatusLabel('reviewed'));
		expect(logValueLabel('action', 'flag_job', 'id')).toBe(reportActionLabel('flag_job'));
		expect(logFieldLabel('action')).toBe(m.admin_logs_field_action());
		expect(logValueLabel('action', 'unknown', 'id')).toBe('unknown');
	});
});

describe('TC-ADMIN-715 refused side action (ADR-0030 §3)', () => {
	const conflict = new ApiError({ status: 409, code: 'INVALID_STATE', message: 'x' });
	it('says the target state refuses a side action', () => {
		for (const a of ['suspend_user', 'ban_user', 'remove_job', 'flag_job'] as const) {
			expect(resolveSideActionError(a, conflict)).toBe(m.admin_report_err_target_state());
		}
	});
	it('keeps the generic wording otherwise', () => {
		expect(resolveSideActionError('dismiss', conflict)).toBeNull();
		expect(
			resolveSideActionError(
				'flag_job',
				new ApiError({ status: 404, code: 'NOT_FOUND', message: 'x' })
			)
		).toBeNull();
	});
});
