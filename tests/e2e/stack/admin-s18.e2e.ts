import { expect, test, type Browser, type Page } from '@playwright/test';
import { submitLogin, submitRegister } from '../support/ratelimit';

// S18 (ADR-0030): reports, analytics, billing administration, plans and CMS. The S1 seed has
// admin@findme.local; every seeded password is DemoPass123!. The S16 seed has the active job
// `data-analyst-intern-nusantara-talenta`. Reporters, plans and content are created by the
// test (unique per run), so the seeded data stays as it is.
const SEED_PASSWORD = 'DemoPass123!';
const ADMIN = 'admin@findme.local';
const PASSWORD = 'SecurePass123!';
const SEEDED_JOB = '/jobs/data-analyst-intern-nusantara-talenta';

function stamp(): string {
	return `${Date.now()}${Math.floor(Math.random() * 1000)}`;
}

async function login(page: Page, email: string, password: string, home: RegExp) {
	await page.goto('/login');
	await page.getByLabel('Email').fill(email);
	await page.getByLabel('Kata sandi').fill(password);
	await submitLogin(page, () => page.getByRole('button', { name: 'Masuk' }).last().click());
	await expect(page).toHaveURL(home);
}

async function registerSeeker(page: Page, email: string) {
	await page.goto('/register');
	await page.getByLabel(/Pencari kerja/).check();
	await page.getByLabel('Nama lengkap').fill('Pelapor E2E');
	await page.getByLabel('Email').fill(email);
	await page.getByLabel('Kata sandi', { exact: true }).fill(PASSWORD);
	await page.getByLabel(/17 tahun/).check();
	await page.getByLabel(/Syarat Layanan dan Kebijakan Privasi/).check();
	await submitRegister(page, () => page.getByRole('button', { name: 'Buat akun' }).click());
	// U3 (UI-12, auth-comms-04): registering ends on "Cek email kamu"; the new account is signed in.
	await page.getByRole('link', { name: 'Lanjutkan', exact: true }).click();
	await expect(page).toHaveURL(/\/seeker$/);
}

// One admin sign-in per worker: a sign-in per test runs into the login rate limit of the
// shared admin account. The page keeps its session (refresh cookie) across navigations.
let sharedAdmin: Page | null = null;

async function adminPage(browser: Browser): Promise<Page> {
	if (sharedAdmin && !sharedAdmin.isClosed()) {
		// A full page load signs in again through the refresh cookie. Let that rotation finish
		// before the test navigates on: a refresh aborted by the next `goto` can lose the new
		// cookie after the server has rotated the old one, which signs the page out.
		const refreshed = sharedAdmin.waitForResponse(
			(r) => new URL(r.url()).pathname === '/api/v1/auth/refresh'
		);
		await sharedAdmin.goto('/admin/dashboard');
		expect((await refreshed).status()).toBe(200);
		await expect(sharedAdmin).toHaveURL(/\/admin\/dashboard$/);
		return sharedAdmin;
	}
	const ctx = await browser.newContext();
	const page = await ctx.newPage();
	await login(page, ADMIN, SEED_PASSWORD, /\/admin\/dashboard$/);
	sharedAdmin = page;
	return page;
}

test.afterAll(async () => {
	await sharedAdmin?.context().close();
	sharedAdmin = null;
});

// TC-ADMIN-714, TC-ADMIN-715, TC-ADMIN-721: a signed-in seeker reports a job (a second open
// report on it is refused); the admin finds it in the queue, sees only the job actions,
// resolves it with a warning, and the decision is in the moderation log.
test('TC-ADMIN-714 TC-ADMIN-715 report a job and resolve the report', async ({ browser, page }) => {
	test.setTimeout(120_000);
	const tag = stamp();
	const details = `Gaji tidak masuk akal ${tag}`;

	// Visitors are not offered the action.
	await page.goto(SEEDED_JOB);
	await expect(page.getByRole('heading', { level: 1 })).toBeVisible({
		timeout: 15_000
	});
	await expect(page.getByTestId('report-open')).toHaveCount(0);

	const seekerCtx = await browser.newContext();
	const seeker = await seekerCtx.newPage();
	await registerSeeker(seeker, `e2e-reporter-${tag}@example.test`);
	await seeker.goto(SEEDED_JOB);
	await seeker.getByTestId('report-open').click();
	const dialog = seeker.getByTestId('report-dialog');
	await dialog.getByTestId('report-reason-fraud').click();
	await dialog.getByTestId('report-description').fill(details);
	await dialog.getByTestId('report-submit').click();
	await expect(seeker.getByText('Terima kasih, laporanmu terkirim.')).toBeVisible();

	// ALREADY_REPORTED: the same open report is not sent twice.
	await seeker.getByTestId('report-open').click();
	// U3 (public-16): no reason is preselected any more, so the reporter picks one again.
	await dialog.getByTestId('report-reason-fraud').click();
	await dialog.getByTestId('report-submit').click();
	await expect(
		dialog.getByText('Kamu sudah melaporkan ini dan laporannya masih ditangani.')
	).toBeVisible();
	await seekerCtx.close();

	// FR-714: the queue, filtered by status and target type.
	const admin = await adminPage(browser);
	await admin.goto('/admin/reports?status=pending&target_type=job');
	const row = admin.getByTestId('admin-report-row').filter({ hasText: details });
	await expect(row).toHaveCount(1, { timeout: 15_000 });
	await expect(row.getByTestId('report-status')).toHaveText('Menunggu');
	await expect(row).toContainText('Penipuan');

	// FR-715: only the actions of a job report are offered. The empty "Pilih tindakan" option
	// is not an action: it stays chosen until the admin picks one (TC-UX-606, campus-admin-05).
	await row.getByTestId('report-resolve').click();
	const resolve = admin.getByTestId('report-resolve-dialog');
	await expect(resolve.getByTestId('resolve-action')).toHaveValue('');
	const options = resolve.getByTestId('resolve-action').locator('option:not([value=""])');
	await expect(options).toHaveText([
		'Tandai ditinjau',
		'Beri peringatan',
		'Hapus lowongan',
		'Tandai lowongan',
		'Abaikan'
	]);
	await resolve.getByTestId('resolve-action').selectOption('warn');
	await resolve.getByTestId('resolve-note').fill(`Peringatan ${tag}`);
	await resolve.getByTestId('resolve-submit').click();
	await expect(admin.getByText('Laporan ditangani: Beri peringatan.')).toBeVisible();

	await admin.goto('/admin/reports?status=resolved&target_type=job');
	const done = admin.getByTestId('admin-report-row').filter({ hasText: details });
	await expect(done.getByTestId('report-status')).toHaveText('Selesai', {
		timeout: 15_000
	});
	await expect(done.getByTestId('report-note')).toContainText(`Peringatan ${tag}`);
	await expect(done.getByTestId('report-resolve')).toHaveCount(0);

	// FR-721: the decision is logged on the report.
	await admin.goto('/admin/logs?entity_type=report&action=resolve');
	await expect(admin.getByTestId('log-entry').first().getByTestId('log-action')).toHaveText(
		'Selesaikan',
		{ timeout: 15_000 }
	);
});

// TC-ADMIN-701, TC-ADMIN-716: the dashboard links open reports; analytics shows a total for
// each metric and explains a range the server would refuse.
test('TC-ADMIN-701 TC-ADMIN-716 platform analytics', async ({ browser }) => {
	const admin = await adminPage(browser);
	await expect(admin.getByTestId('kpi-pending_reports')).toBeVisible({
		timeout: 15_000
	});
	await expect(admin.getByTestId('growth-users')).toBeVisible();

	await admin.goto('/admin/analytics');
	await expect(admin.getByTestId('analytics-total')).toBeVisible({
		timeout: 15_000
	});
	await admin.getByTestId('analytics-metric').selectOption('revenue');
	await expect(admin).toHaveURL(/metric=revenue/);
	await expect(admin.getByTestId('analytics-total')).toContainText(/pendapatan/);

	await admin.getByTestId('analytics-start').fill('2026-02-10');
	await admin.getByTestId('analytics-end').fill('2026-02-01');
	await expect(admin.getByText('Tanggal mulai setelah tanggal akhir.')).toBeVisible();
	await expect(admin.getByTestId('analytics-total')).toHaveCount(0);
});

// TC-ADMIN-717, TC-ADMIN-718: subscriptions and transactions of every organization, with
// filters; a reversed date range is not sent.
test('TC-ADMIN-717 TC-ADMIN-718 billing tables', async ({ browser }) => {
	const admin = await adminPage(browser);
	await admin.goto('/admin/billing');
	await expect(
		admin
			.getByTestId('admin-subscriptions')
			.or(admin.getByRole('heading', { name: 'Tidak ada langganan' }))
	).toBeVisible({ timeout: 15_000 });
	await admin.getByTestId('subs-status').selectOption('active');
	await expect(admin).toHaveURL(/status=active/);

	// The billing tabs in main; the admin rail has its own "Transaksi" item (ADR-0037 decision 5).
	await admin.getByRole('main').getByRole('link', { name: 'Transaksi' }).click();
	await expect(admin).toHaveURL(/\/admin\/billing\/transactions/);
	await expect(
		admin
			.getByTestId('admin-transactions')
			.or(admin.getByRole('heading', { name: 'Tidak ada transaksi' }))
	).toBeVisible({ timeout: 15_000 });
	await admin.getByTestId('tx-from').fill('2026-02-10');
	await admin.getByTestId('tx-to').fill('2026-02-01');
	await expect(admin.getByText('Tanggal mulai setelah tanggal akhir.')).toBeVisible();
});

// TC-ADMIN-719: the plan editor validates like the contract, creates and edits a plan, and a
// plan that was never used is deleted (not only deactivated).
test('TC-ADMIN-719 plan editor', async ({ browser }) => {
	test.setTimeout(90_000);
	const tag = stamp();
	const name = `E2E ${tag.slice(-6)}`;
	const slug = `e2e-plan-${tag}`;
	const admin = await adminPage(browser);
	await admin.goto('/admin/billing/plans');
	await expect(admin.getByTestId('admin-plan-row').first()).toBeVisible({
		timeout: 15_000
	});

	await admin.getByTestId('plan-new').click();
	const dialog = admin.getByTestId('plan-dialog');
	await dialog.getByTestId('plan-name').fill(name);
	await dialog.getByTestId('plan-slug').fill('Bukan Slug');
	await dialog.getByTestId('plan-submit').click();
	await expect(
		dialog.getByText('Gunakan huruf kecil, angka, dan tanda hubung tunggal saja.')
	).toBeVisible();
	await dialog.getByTestId('plan-slug').fill(slug);
	await dialog.getByTestId('plan-price').fill('150000');
	await dialog.getByTestId('plan-duration').fill('30');
	await dialog.getByTestId('plan-posts').fill('3');
	await dialog.getByTestId('plan-features').fill('3 lowongan\nDukungan email');
	await dialog.getByTestId('plan-submit').click();
	await expect(admin.getByText(`Paket ${name} dibuat.`)).toBeVisible();

	const row = admin.getByTestId('admin-plan-row').filter({ hasText: slug });
	await expect(row).toHaveCount(1);
	await expect(row.getByTestId('plan-active')).toHaveText('Ditawarkan');
	await expect(row).toContainText('Dukungan email');

	await row.getByTestId('plan-edit').click();
	await dialog.getByTestId('plan-is_active').click();
	await dialog.getByTestId('plan-submit').click();
	await expect(admin.getByText(`Paket ${name} disimpan.`)).toBeVisible();
	await expect(row.getByTestId('plan-active')).toHaveText('Tidak ditawarkan');

	await row.getByTestId('plan-delete').click();
	await admin.getByTestId('plan-delete-confirm').click();
	await expect(admin.getByText(`Paket ${name} dihapus.`)).toBeVisible();
	await expect(row).toHaveCount(0);
});

// TC-ADMIN-720: the CMS editor previews markdown safely, saves a draft, publishes it, refuses
// a slug in use, and deletes the item.
test('TC-ADMIN-720 content management', async ({ browser }) => {
	test.setTimeout(90_000);
	const tag = stamp();
	const slug = `e2e-tips-${tag}`;
	const title = `Tips CV ${tag}`;
	const admin = await adminPage(browser);
	await admin.goto('/admin/cms');
	await admin.getByTestId('cms-new').click();
	await expect(admin).toHaveURL(/\/admin\/cms\/new$/);

	await admin.getByTestId('cms-title').fill(title);
	await admin.getByTestId('cms-slug').fill(slug);
	await admin.getByTestId('cms-field-type').selectOption('blog');
	await admin.getByTestId('cms-body').fill('# Judul\n\nTeks **tebal** <script>alert(1)</script>');
	await admin.getByTestId('cms-tab-preview').click();
	const preview = admin.getByTestId('markdown-preview');
	await expect(preview.locator('h1')).toHaveText('Judul');
	await expect(preview.locator('strong')).toHaveText('tebal');
	await expect(preview.locator('script')).toHaveCount(0);
	await expect(preview).toContainText('<script>alert(1)</script>');

	await admin.getByTestId('cms-seo-title').fill('Tips CV terbaik');
	await admin.getByTestId('cms-save').click();
	await expect(admin.getByText('Konten dibuat.')).toBeVisible();
	await expect(admin).toHaveURL(/\/admin\/cms\/[0-9a-f-]{36}$/);
	await expect(admin.getByTestId('cms-current-status')).toHaveText('Draf');

	await admin.getByTestId('cms-publish').click();
	await expect(admin.getByText('Konten diterbitkan.')).toBeVisible();
	await expect(admin.getByTestId('cms-current-status')).toHaveText('Terbit');
	await expect(admin.getByTestId('cms-publish')).toHaveCount(0);

	// A slug used by live content is SLUG_TAKEN.
	const editUrl = admin.url();
	await admin.goto('/admin/cms/new');
	await admin.getByTestId('cms-title').fill(`${title} kedua`);
	await admin.getByTestId('cms-slug').fill(slug);
	await admin.getByTestId('cms-body').fill('Isi');
	await admin.getByTestId('cms-save').click();
	await expect(admin.getByText('Slug ini sudah dipakai. Pilih yang lain.')).toBeVisible();

	await admin.goto('/admin/cms?status=published');
	await expect(admin.getByTestId('cms-row').filter({ hasText: title })).toHaveCount(1, {
		timeout: 15_000
	});

	await admin.goto(editUrl);
	await admin.getByTestId('cms-delete').click();
	await admin.getByTestId('cms-delete-confirm').click();
	await expect(admin.getByText(`${title} dihapus.`)).toBeVisible();
	// Since U6 the editor leaves to the list it came from with its filter kept (`backHref`,
	// design doc §C U6 deviation, campus-admin-11), here the published list visited above.
	await expect(admin).toHaveURL(/\/admin\/cms\?status=published$/);
	await expect(admin.getByTestId('cms-row').filter({ hasText: title })).toHaveCount(0);
});
