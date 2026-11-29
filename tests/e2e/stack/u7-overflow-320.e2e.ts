import { expect, test, type Page } from '@playwright/test';
import { horizontalOverflow, VIEWPORT_320 } from '../support/overflow.js';
import { firstLink, firstLinkAcross, links, login, settle } from './a11y.js';

// TC-UX-702 (U7, UI-13, design doc §C U7): no page scrolls sideways at 320px, signed out and
// per role on the seeded stack (`pnpm db:reset`; seeded accounts *@findme.local, DemoPass123!).
// The page list is the one of the Q3 axe gate (a11y-q3.e2e.ts): dynamic routes take their id
// from the first row of their list page. Runs in the `mobile-320` project; the viewport is
// also set here so the spec means the same in any project.

test.use({ viewport: VIEWPORT_320, isMobile: true, hasTouch: true });

const UUID = '[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}';
const rx = (s: string) => new RegExp(`^${s}$`);

async function overflowing(page: Page, paths: string[]): Promise<string[]> {
	const found: string[] = [];
	for (const path of paths) {
		await page.goto(path);
		await settle(page);
		const line = await horizontalOverflow(page, path);
		if (line) found.push(line);
	}
	return found;
}

test.describe('TC-UX-702 no horizontal overflow at 320px on every page', () => {
	test.describe.configure({ timeout: 600_000 });

	test('TC-UX-702 public, marketing and auth pages', async ({ page }) => {
		const job = await firstLink(page, '/jobs', /^\/jobs\/[a-z0-9-]+$/);
		const org = await firstLink(page, job, /^\/organizations\/[a-z0-9-]+$/);
		const post = await firstLink(page, '/blog', /^\/blog\/[a-z0-9-]+$/);
		const found = await overflowing(page, [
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
			'/reset-password?token=u7-overflow',
			'/verify-email?token=u7-overflow',
			'/invitations/accept?token=u7-overflow',
			'/oauth/callback',
			'/halaman-yang-tidak-ada'
		]);
		expect(found).toEqual([]);
	});

	test('TC-UX-702 seeker area', async ({ page }) => {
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
		const found = await overflowing(page, [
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
			'/admin'
		]);
		expect(found).toEqual([]);
	});

	test('TC-UX-702 employer area', async ({ page }) => {
		await login(page, 'employer');
		const job = await firstLink(page, '/employer/jobs', rx(`/employer/jobs/${UUID}`));
		const applicants = await firstLink(page, '/employer/jobs', rx(`/employer/applicants/${UUID}`));
		// The seeded "Data Analyst Intern" (S7) has the demo seeker's application (S8).
		const applicant = await firstLink(
			page,
			'/employer/applicants/01990000-0000-7000-8000-000000000711',
			rx(`/employer/applicants/${UUID}/${UUID}`)
		);
		const found = await overflowing(page, [
			'/employer',
			'/employer/organization',
			'/employer/jobs',
			'/employer/jobs/new',
			job,
			'/employer/applicants',
			applicants,
			`${applicants}?view=board`,
			applicant,
			'/employer/analytics',
			'/employer/billing',
			'/employer/billing/result',
			'/employer/talent'
		]);
		expect(found).toEqual([]);
	});

	test('TC-UX-702 talent pool and invoice (Pro employer)', async ({ page }) => {
		await login(page, 'talent');
		const candidate = await firstLink(page, '/employer/talent', rx(`/employer/talent/${UUID}`));
		// The Pro organization has a paid invoice (payment seed S18).
		const invoice = await firstLink(
			page,
			'/employer/billing',
			rx(`/employer/billing/invoices/${UUID}`)
		);
		const found = await overflowing(page, ['/employer/talent', candidate, invoice]);
		expect(found).toEqual([]);
	});

	test('TC-UX-702 campus area', async ({ page }) => {
		await login(page, 'campus');
		const job = await firstLink(page, '/campus/jobs', rx(`/campus/jobs/${UUID}`));
		const lists = await links(page, '/campus/jobs', rx(`/campus/applicants/${UUID}`));
		expect(lists.length, 'seeded data: no campus job with an applicants link').toBeGreaterThan(0);
		const applicant = await firstLinkAcross(page, lists, rx(`/campus/applicants/${UUID}/${UUID}`));
		const found = await overflowing(page, [
			'/campus',
			'/campus/organization',
			'/campus/jobs',
			'/campus/jobs/new',
			job,
			lists[0],
			applicant,
			'/campus/students'
		]);
		expect(found).toEqual([]);
	});

	test('TC-UX-702 admin area', async ({ page }) => {
		await login(page, 'admin');
		const user = await firstLink(page, '/admin/users', rx(`/admin/users/${UUID}`));
		const content = await firstLink(page, '/admin/cms', rx(`/admin/cms/${UUID}`));
		const found = await overflowing(page, [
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
		expect(found).toEqual([]);
	});
});
