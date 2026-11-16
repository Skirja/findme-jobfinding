import { expect, test, type Page } from '@playwright/test';
import {
	auditPath,
	firstLink,
	firstLinkAcross,
	links,
	login,
	report,
	type Finding
} from './a11y.js';

// Q3 — WCAG 2.2 AA (NFR-302): axe-core on every page of the app, in the light and the dark
// color scheme (contrast in both themes), per role on the seeded stack. Dynamic routes take
// their id from the first row of their list page.

const UUID = '[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}';
const rx = (s: string) => new RegExp(`^${s}$`);

async function auditAll(page: Page, paths: string[]): Promise<Finding[]> {
	const findings: Finding[] = [];
	for (const p of paths) findings.push(...(await auditPath(page, p)));
	return findings;
}

test.describe('TC-NFR-302 axe WCAG 2.2 AA on every page', () => {
	test.describe.configure({ timeout: 600_000 });

	test('TC-NFR-302 public, marketing and auth pages', async ({ page }) => {
		const job = await firstLink(page, '/jobs', /^\/jobs\/[a-z0-9-]+$/);
		const org = await firstLink(page, job, /^\/organizations\/[a-z0-9-]+$/);
		const post = await firstLink(page, '/blog', /^\/blog\/[a-z0-9-]+$/);
		const findings = await auditAll(page, [
			'/',
			'/about',
			'/pricing',
			'/help',
			'/legal/privacy',
			'/legal/terms',
			'/en',
			'/en/pricing',
			'/jobs',
			'/en/jobs',
			job,
			org,
			`${org}/reviews`,
			'/blog',
			post,
			'/login',
			'/register',
			'/forgot-password',
			'/reset-password?token=q3-a11y',
			'/verify-email?token=q3-a11y',
			'/invitations/accept?token=q3-a11y',
			// Signed out, the OAuth callback shows its failed state (API §4.10).
			'/oauth/callback',
			'/halaman-yang-tidak-ada'
		]);
		expect(report(findings)).toBe('');
	});

	test('TC-NFR-302 seeker area', async ({ page }) => {
		await login(page, 'seeker');
		const application = await firstLink(
			page,
			'/seeker/applications',
			rx(`/seeker/applications/${UUID}`)
		);
		const assessment = await firstLink(
			page,
			'/seeker/assessments',
			rx(`/seeker/assessments/${UUID}`)
		);
		const conversation = await firstLink(page, '/messages', rx(`/messages/${UUID}`));
		const findings = await auditAll(page, [
			'/seeker',
			'/seeker/profile',
			'/seeker/profile/preview',
			'/seeker/applications',
			application,
			'/seeker/saved',
			'/seeker/saved/searches',
			'/seeker/recommendations',
			'/seeker/ai/resume',
			'/seeker/ai/career',
			'/seeker/assessments',
			assessment,
			'/seeker/campus',
			'/seeker/settings',
			'/account',
			'/notifications',
			'/notifications/preferences',
			'/messages',
			conversation,
			// The permission-denied state (TDD §7.5).
			'/admin'
		]);
		expect(report(findings)).toBe('');
	});

	test('TC-NFR-302 employer area', async ({ page }) => {
		await login(page, 'employer');
		const job = await firstLink(page, '/employer/jobs', rx(`/employer/jobs/${UUID}`));
		const applicants = await firstLink(page, '/employer/jobs', rx(`/employer/applicants/${UUID}`));
		// The seeded "Data Analyst Intern" (S7) has the demo seeker's application (S8).
		const applicant = await firstLink(
			page,
			'/employer/applicants/01990000-0000-7000-8000-000000000711',
			rx(`/employer/applicants/${UUID}/${UUID}`)
		);
		const findings = await auditAll(page, [
			'/employer',
			'/employer/organization',
			'/employer/jobs',
			'/employer/jobs/new',
			job,
			'/employer/applicants',
			applicants,
			applicant,
			'/employer/analytics',
			'/employer/billing',
			'/employer/billing/result',
			'/employer/talent'
		]);
		expect(report(findings)).toBe('');
	});

	test('TC-NFR-302 campus area', async ({ page }) => {
		await login(page, 'campus');
		const job = await firstLink(page, '/campus/jobs', rx(`/campus/jobs/${UUID}`));
		const lists = await links(page, '/campus/jobs', rx(`/campus/applicants/${UUID}`));
		expect(lists.length, 'seeded data: no campus job with an applicants link').toBeGreaterThan(0);
		const applicants = lists[0];
		const applicant = await firstLinkAcross(page, lists, rx(`/campus/applicants/${UUID}/${UUID}`));
		const findings = await auditAll(page, [
			'/campus',
			'/campus/organization',
			'/campus/jobs',
			'/campus/jobs/new',
			job,
			applicants,
			applicant,
			'/campus/students'
		]);
		expect(report(findings)).toBe('');
	});

	test('TC-NFR-302 talent pool (Pro employer)', async ({ page }) => {
		await login(page, 'talent');
		const candidate = await firstLink(page, '/employer/talent', rx(`/employer/talent/${UUID}`));
		// The Pro organization has a paid invoice (payment seed S18).
		const invoice = await firstLink(
			page,
			'/employer/billing',
			rx(`/employer/billing/invoices/${UUID}`)
		);
		const findings = await auditAll(page, ['/employer/talent', candidate, invoice]);
		expect(report(findings)).toBe('');
	});

	test('TC-NFR-302 admin area', async ({ page }) => {
		await login(page, 'admin');
		const user = await firstLink(page, '/admin/users', rx(`/admin/users/${UUID}`));
		const content = await firstLink(page, '/admin/cms', rx(`/admin/cms/${UUID}`));
		const findings = await auditAll(page, [
			'/admin/dashboard',
			'/admin/users',
			user,
			'/admin/organizations',
			'/admin/jobs',
			'/admin/reports',
			'/admin/reviews',
			'/admin/logs',
			'/admin/analytics',
			'/admin/billing',
			'/admin/billing/plans',
			'/admin/billing/transactions',
			'/admin/cms',
			'/admin/cms/new',
			content
		]);
		expect(report(findings)).toBe('');
	});
});
