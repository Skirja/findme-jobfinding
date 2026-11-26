import { describe, expect, it } from 'vitest';
import { m } from '#lib/paraglide/messages.js';
import {
	ADMIN_EMAIL_MAX,
	ADMIN_PER_PAGE,
	emptyLogFilter,
	emptyReportFilter,
	isAdminEmail,
	jobPublicOrganizationHref,
	logFilterToSearch,
	logQuery,
	orgFilterName,
	parseLogFilter,
	parseReportFilter,
	reportFilterNarrowed,
	reportFilterToSearch,
	reportQuery,
	reportTarget,
	revenueTransactionsHref
} from './params';
import {
	isDestructiveReportAction,
	resolveReportBody,
	resolveReportInitial,
	resolveReportSchema
} from './schemas';
import type { AdminReport } from './types';

// U6 admin (design doc §B.14 with the §Z corrections; audit H-11, H-12, campus-admin-05, -06,
// -07, -08, -15, -16). The helpers behind the dense admin tables; the pages themselves are
// covered by tests/e2e/ui/u6-admin.e2e.ts.

const ID = '0192a3b4-0000-7000-8000-000000000001';
const ADMIN = '0192a3b4-0000-7000-8000-0000000000ad';

function report(over: Partial<AdminReport>): AdminReport {
	return {
		id: ID,
		reporter_id: ADMIN,
		target_type: 'job',
		target_id: ID,
		reason: 'spam',
		description: null,
		status: 'pending',
		resolved_by: null,
		resolution_note: null,
		resolved_at: null,
		created_at: '2026-11-20T08:00:00Z',
		updated_at: '2026-11-20T08:00:00Z',
		target_label: null,
		target_ref: null,
		target_resolution: 'resolved',
		...over
	};
}

// campus-admin-07: the report queue opens on "Menunggu" like the review queue; "Semua" is
// an explicit choice kept in the URL.
describe('TC-UX-602 report queue defaults to pending', () => {
	it('TC-UX-602 reads no status as pending and status=all as every report', () => {
		expect(emptyReportFilter().status).toBe('pending');
		expect(parseReportFilter(new URLSearchParams('')).status).toBe('pending');
		expect(parseReportFilter(new URLSearchParams('status=all')).status).toBeNull();
		expect(parseReportFilter(new URLSearchParams('status=resolved')).status).toBe('resolved');
	});

	it('TC-UX-602 keeps the default out of the URL and writes "all" for every report', () => {
		expect(reportFilterToSearch(emptyReportFilter()).toString()).toBe('');
		const all = { ...emptyReportFilter(), status: null };
		expect(reportFilterToSearch(all).toString()).toBe('status=all');
		expect(parseReportFilter(reportFilterToSearch(all))).toEqual(all);
	});

	it('TC-UX-602 only a status other than the default or a target type narrows the queue', () => {
		const narrowed = (q: string) => reportFilterNarrowed(parseReportFilter(new URLSearchParams(q)));
		// The default queue and "Semua" are not filters "Hapus filter" could undo.
		expect(narrowed('')).toBe(false);
		expect(narrowed('status=all')).toBe(false);
		expect(narrowed('page=3')).toBe(false);
		expect(narrowed('status=resolved')).toBe(true);
		expect(narrowed('target_type=job')).toBe(true);
		expect(narrowed('status=all&target_type=user')).toBe(true);
		// Resetting always lands on the owner's default, never on the filter it came from.
		expect(reportFilterToSearch(emptyReportFilter()).toString()).toBe('');
	});

	it('TC-UX-602 asks the server for pending reports by default and every report for "all"', () => {
		expect(reportQuery(emptyReportFilter())).toEqual({
			status: 'pending',
			page: 1,
			per_page: ADMIN_PER_PAGE
		});
		expect(reportQuery({ ...emptyReportFilter(), status: null })).toEqual({
			page: 1,
			per_page: ADMIN_PER_PAGE
		});
	});
});

// H-11: the target of a report shows with its label and link, resolved by the server.
describe('TC-UX-602 report target label and link', () => {
	it('TC-UX-602 shows the resolved label and links its page', () => {
		expect(
			reportTarget(
				report({ target_label: 'Backend Intern', target_ref: '/jobs/backend-intern-abc' })
			)
		).toEqual({ label: 'Backend Intern', href: '/jobs/backend-intern-abc', muted: false });
		expect(
			reportTarget(
				report({
					target_type: 'organization',
					target_label: 'PT Maju',
					target_ref: '/organizations/pt-maju'
				})
			)
		).toEqual({ label: 'PT Maju', href: '/organizations/pt-maju', muted: false });
	});

	it('TC-UX-602 a job that is not listed publicly has a label without a link', () => {
		expect(reportTarget(report({ target_label: 'Draf rahasia', target_ref: null }))).toEqual({
			label: 'Draf rahasia',
			href: null,
			muted: false
		});
	});

	it('TC-UX-602 a user without a name keeps the link to the admin account view', () => {
		expect(
			reportTarget(
				report({ target_type: 'user', target_label: null, target_ref: `/admin/users/${ID}` })
			)
		).toEqual({ label: m.admin_report_target_unnamed(), href: `/admin/users/${ID}`, muted: true });
	});

	it('TC-UX-602 a message and a company review get a generic label per type', () => {
		const msg = reportTarget(report({ target_type: 'message', target_resolution: 'generic' }));
		expect(msg).toEqual({ label: m.admin_report_target_message(), href: null, muted: true });
		const review = reportTarget(
			report({ target_type: 'company_review', target_resolution: 'generic' })
		);
		expect(review).toEqual({
			label: m.admin_report_target_company_review(),
			href: null,
			muted: true
		});
	});

	it('TC-UX-602 a deleted target and an unanswered lookup say so', () => {
		expect(reportTarget(report({ target_resolution: 'missing' }))).toEqual({
			label: m.admin_report_target_missing(),
			href: null,
			muted: true
		});
		expect(
			reportTarget(
				report({
					target_type: 'user',
					target_resolution: 'unavailable',
					target_ref: `/admin/users/${ID}`
				})
			)
		).toEqual({
			label: m.admin_report_target_unavailable(),
			href: `/admin/users/${ID}`,
			muted: true
		});
	});

	it('TC-UX-602 a user without a profile keeps the admin account link and says the profile is missing', () => {
		// The server always links a user target: the admin account view exists without a profile.
		expect(
			reportTarget(
				report({
					target_type: 'user',
					target_resolution: 'missing',
					target_ref: `/admin/users/${ID}`
				})
			)
		).toEqual({
			label: m.admin_report_target_no_profile(),
			href: `/admin/users/${ID}`,
			muted: true
		});
		// A deleted job or organization is still "deleted", without a link.
		for (const target_type of ['job', 'organization'] as const) {
			expect(reportTarget(report({ target_type, target_resolution: 'missing' }))).toEqual({
				label: m.admin_report_target_missing(),
				href: null,
				muted: true
			});
		}
	});

	it('TC-UX-602 links only an in-app path', () => {
		for (const ref of ['https://evil.example/x', '//evil.example/x', '/\\evil.example', 'jobs/x']) {
			expect(reportTarget(report({ target_label: 'X', target_ref: ref })).href).toBeNull();
		}
	});
});

// campus-admin-16: the organization of a job opens its public page.
describe('TC-UX-603 job moderation organization link', () => {
	it('TC-UX-603 links the public organization page by slug', () => {
		expect(jobPublicOrganizationHref({ organization_slug: 'pt-maju' })).toBe(
			'/organizations/pt-maju'
		);
		expect(jobPublicOrganizationHref({ organization_slug: '' })).toBeNull();
	});
});

// campus-admin-15: the organization filter chip names the organization, never its UUID.
describe('TC-ADMIN-718 organization filter chip', () => {
	const ORG = '0192a3b4-0000-7000-8000-000000000501';
	it('TC-ADMIN-718 shows the name from the listed rows, else a generic label', () => {
		const rows = [{ organization_id: ORG, organization_name: 'PT Maju' }];
		expect(orgFilterName(ORG, rows)).toBe('PT Maju');
		expect(orgFilterName(ORG, [])).toBe(m.admin_jobs_org_selected());
		expect(orgFilterName(ORG, [{ organization_id: ORG, organization_name: null }])).toBe(
			m.admin_jobs_org_selected()
		);
		expect(orgFilterName('', rows)).toBeNull();
	});
});

// campus-admin-08: the log filters by the acting admin's email instead of a UUID.
describe('TC-UX-604 log filter by admin email', () => {
	it('TC-UX-604 accepts an email up to 254 characters', () => {
		expect(isAdminEmail('budi@findme.test')).toBe(true);
		expect(isAdminEmail('Budi@FindMe.test')).toBe(true);
		expect(isAdminEmail('budi')).toBe(false);
		expect(isAdminEmail('budi@')).toBe(false);
		expect(isAdminEmail('')).toBe(false);
		const long = `${'a'.repeat(ADMIN_EMAIL_MAX - '@x.test'.length + 1)}@x.test`;
		expect(long.length).toBe(ADMIN_EMAIL_MAX + 1);
		expect(isAdminEmail(long)).toBe(false);
	});

	it('TC-UX-604 round-trips admin_email through the URL and sends it to the server', () => {
		const f = parseLogFilter(new URLSearchParams('admin_email=budi%40findme.test&action=ban'));
		expect(f.adminEmail).toBe('budi@findme.test');
		expect(parseLogFilter(logFilterToSearch(f))).toEqual(f);
		expect(logQuery(f)).toEqual({
			action: 'ban',
			admin_email: 'budi@findme.test',
			page: 1,
			per_page: ADMIN_PER_PAGE
		});
		expect(emptyLogFilter().adminEmail).toBe('');
		expect(parseLogFilter(new URLSearchParams('admin_email=bukan-email')).adminEmail).toBe('');
	});
});

// campus-admin-05: resolving a report starts with no action; the destructive ones are marked.
describe('TC-UX-606 resolve report has no default action', () => {
	it('TC-UX-606 starts with no action and refuses to send without one', () => {
		const initial = resolveReportInitial();
		expect(initial.action).toBe('');
		const parsed = resolveReportSchema.safeParse(initial);
		expect(parsed.success).toBe(false);
		expect(parsed.error?.issues.map((i) => i.message)).toContain(m.admin_v_action_required());
	});

	it('TC-UX-606 still sends a chosen action as before', () => {
		expect(
			resolveReportSchema.safeParse({ ...resolveReportInitial(), action: 'warn' }).success
		).toBe(true);
		expect(resolveReportBody({ action: 'dismiss', note: '', duration_days: 7 })).toEqual({
			action: 'dismiss'
		});
	});

	it('TC-UX-606 marks the actions that remove or punish as destructive', () => {
		expect(isDestructiveReportAction('ban_user')).toBe(true);
		expect(isDestructiveReportAction('suspend_user')).toBe(true);
		expect(isDestructiveReportAction('remove_job')).toBe(true);
		for (const a of ['review', 'warn', 'dismiss', 'flag_job', ''] as const) {
			expect(isDestructiveReportAction(a)).toBe(false);
		}
	});
});

// campus-admin-06: the revenue figure of this month opens the transactions of this month.
describe('TC-ADMIN-701 revenue KPI opens this month', () => {
	it('TC-ADMIN-701 links the transactions from the first day of the UTC month to today', () => {
		expect(revenueTransactionsHref('2026-11-26')).toBe(
			'/admin/billing/transactions?from=2026-11-01&to=2026-11-26'
		);
		expect(revenueTransactionsHref('2026-01-01')).toBe(
			'/admin/billing/transactions?from=2026-01-01&to=2026-01-01'
		);
	});
});
