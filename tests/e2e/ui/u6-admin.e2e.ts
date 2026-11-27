import { expect, test, type Page, type Request, type Route } from '@playwright/test';

// U6 admin (design doc §B.14 with the §Z corrections; audit H-11, H-12, campus-admin-05, -07,
// -08, -19, -24). It runs against the static build with no backend: a signed-in admin is
// answered here with the envelopes of API §10, and every other API call answers 404. The copy
// is the Indonesian text of the spec.

const ADMIN = {
	id: '0192a3b4-0000-7000-8000-0000000000ad',
	email: 'budi.admin@findme.test',
	role: 'admin',
	email_verified: true
};
const NOW = '2026-11-26T08:00:00Z';
const META = { page: 1, per_page: 20, total: 0, total_pages: 1 };

function json(route: Route, status: number, body: unknown) {
	return route.fulfill({
		status,
		contentType: 'application/json',
		body: JSON.stringify(body)
	});
}

function list(route: Route, data: unknown[]) {
	return json(route, 200, {
		success: true,
		data,
		meta: { ...META, total: data.length }
	});
}

function query(req: Request): URLSearchParams {
	return new URL(req.url()).searchParams;
}

const uuid = (n: number) => `0192a3b4-0000-7000-8000-${String(n).padStart(12, '0')}`;

function report(n: number, over: Record<string, unknown>) {
	return {
		id: uuid(100 + n),
		reporter_id: uuid(200 + n),
		target_type: 'job',
		target_id: uuid(300 + n),
		reason: 'spam',
		description: null,
		status: 'pending',
		resolved_by: null,
		resolution_note: null,
		resolved_at: null,
		created_at: NOW,
		updated_at: NOW,
		target_label: null,
		target_ref: null,
		target_resolution: 'resolved',
		...over
	};
}

const REPORTS = [
	report(1, {
		target_label: 'Backend Intern',
		target_ref: '/jobs/backend-intern-abc',
		description: 'Gaji tidak masuk akal'
	}),
	report(2, {
		target_type: 'user',
		reason: 'inappropriate',
		target_label: 'Rina Wijaya',
		target_ref: `/admin/users/${uuid(302)}`
	}),
	report(3, {
		target_type: 'message',
		reason: 'inappropriate',
		target_resolution: 'generic'
	}),
	report(4, { target_type: 'organization', target_resolution: 'missing' })
];

const JOB = {
	id: uuid(401),
	organization_id: uuid(501),
	organization_name: 'PT Maju Jaya',
	organization_slug: 'pt-maju-jaya',
	title: 'Backend Intern',
	slug: 'backend-intern-abc',
	description: 'Kamu akan membangun layanan Go untuk pencarian lowongan.',
	requirements: 'Paham SQL dan Git.',
	status: 'active',
	moderation_status: 'pending',
	moderation_reason: null,
	employment_type: 'internship',
	location_city: 'Bandung',
	posted_at: NOW,
	created_at: NOW,
	moderated_at: null
};

const LOG = {
	id: uuid(601),
	admin_id: ADMIN.id,
	actor_email: 'b***@findme.test',
	action: 'ban',
	entity_type: 'user',
	entity_id: uuid(302),
	old_value: { status: 'active' },
	new_value: { status: 'banned' },
	note: 'Spam berulang',
	created_at: NOW
};

const TRANSACTION = {
	id: uuid(701),
	organization_id: uuid(501),
	organization_name: 'PT Maju Jaya dengan nama yang cukup panjang untuk layar kecil',
	invoice_id: uuid(702),
	invoice_number: 'INV-2026-11-000123',
	purpose: 'subscription',
	plan_name: 'Pro',
	amount_idr: 1_500_000,
	payment_method: 'va',
	status: 'success',
	processed_at: NOW,
	created_at: NOW
};

/** What the fake server received, per endpoint. */
interface Calls {
	reports: URLSearchParams[];
	resolve: unknown[];
	approve: string[];
	logs: URLSearchParams[];
}

async function signInAdmin(page: Page): Promise<Calls> {
	const calls: Calls = { reports: [], resolve: [], approve: [], logs: [] };
	await page.route('**/api/v1/**', (route) =>
		json(route, 404, {
			success: false,
			message: 'NOT_FOUND',
			error: { code: 'NOT_FOUND' }
		})
	);
	await page.route('**/api/v1/auth/refresh', (route) =>
		json(route, 200, { success: true, data: { access_token: 'e2e-access' } })
	);
	await page.route('**/api/v1/auth/me', (route) =>
		json(route, 200, { success: true, data: ADMIN })
	);
	await page.route(/\/api\/v1\/admin\/reports(\?|$)/, (route) => {
		const q = query(route.request());
		calls.reports.push(q);
		const status = q.get('status');
		return list(
			route,
			REPORTS.filter((r) => status === null || r.status === status)
		);
	});
	await page.route('**/api/v1/admin/reports/*/resolve', (route) => {
		calls.resolve.push(route.request().postDataJSON());
		return json(route, 200, {
			success: true,
			data: { ...REPORTS[1], status: 'resolved' }
		});
	});
	await page.route(/\/api\/v1\/admin\/jobs(\?|$)/, (route) => list(route, [JOB]));
	await page.route('**/api/v1/admin/jobs/*/approve', (route) => {
		calls.approve.push(route.request().url());
		return json(route, 200, {
			success: true,
			data: { ...JOB, moderation_status: 'approved', moderated_at: NOW }
		});
	});
	await page.route(/\/api\/v1\/admin\/moderation-logs(\?|$)/, (route) => {
		calls.logs.push(query(route.request()));
		return list(route, [LOG]);
	});
	await page.route(/\/api\/v1\/admin\/transactions(\?|$)/, (route) => list(route, [TRANSACTION]));
	return calls;
}

async function open(page: Page, path: string) {
	await page.goto(path);
	await expect(page.getByRole('heading', { level: 1 })).toBeVisible({
		timeout: 15_000
	});
}

/** No horizontal page scroll (UI-13). */
async function expectNoHorizontalScroll(page: Page) {
	const overflow = await page.evaluate(
		() => document.documentElement.scrollWidth - document.documentElement.clientWidth
	);
	expect(overflow, 'the page scrolls sideways').toBeLessThanOrEqual(0);
}

test.describe('TC-UX-602 report queue with resolved targets', () => {
	test('TC-UX-602 the queue opens on pending and labels and links every target', async ({
		page
	}) => {
		const calls = await signInAdmin(page);
		await open(page, '/admin/reports');
		await expect(page.getByRole('heading', { level: 1, name: 'Laporan' })).toBeVisible();

		// campus-admin-07: "Menunggu" is the default, asked from the server and shown in the filter.
		await expect(page.getByLabel('Status', { exact: true })).toHaveValue('pending');
		await expect.poll(() => calls.reports.at(-1)?.get('status')).toBe('pending');

		const main = page.getByRole('main');
		const rows = main.getByTestId('admin-report-row');
		await expect(rows).toHaveCount(4);

		// H-11: a job by its title, linking its public page; a user by name, linking the admin view.
		await expect(rows.nth(0).getByRole('link', { name: 'Backend Intern' })).toHaveAttribute(
			'href',
			/\/jobs\/backend-intern-abc$/
		);
		await expect(rows.nth(1).getByRole('link', { name: 'Rina Wijaya' })).toHaveAttribute(
			'href',
			new RegExp(`/admin/users/${uuid(302)}$`)
		);
		// A message is never looked up: a generic label, no link. A deleted target says so.
		await expect(rows.nth(2)).toContainText('Pesan di chat');
		await expect(rows.nth(2).getByRole('link')).toHaveCount(0);
		await expect(rows.nth(3)).toContainText('Target sudah dihapus');
		// The bare UUID is no longer the label of anything.
		await expect(main.getByText(uuid(301), { exact: true })).toHaveCount(0);

		// "Semua" is an explicit choice kept in the URL.
		await page.getByLabel('Status', { exact: true }).selectOption('all');
		await expect(page).toHaveURL(/status=all/);
		await expect.poll(() => calls.reports.at(-1)?.has('status')).toBe(false);
	});

	test('TC-UX-602 the detail sheet shows the target and the whole report', async ({ page }) => {
		await signInAdmin(page);
		await open(page, '/admin/reports');
		const row = page.getByRole('main').getByTestId('admin-report-row').first();
		await row.getByRole('button', { name: /^Detail/ }).click();
		const sheet = page.getByRole('dialog', { name: 'Detail laporan' });
		await expect(sheet).toBeVisible();
		await expect(sheet.getByRole('link', { name: 'Backend Intern' })).toBeVisible();
		await expect(sheet).toContainText('Gaji tidak masuk akal');
		await expect(sheet.getByRole('button', { name: 'Tangani' })).toBeVisible();
	});
});

test.describe('TC-UX-606 destructive dialogs', () => {
	test('TC-UX-606 resolving a report starts with no action, has Cancel and a destructive ban', async ({
		page
	}) => {
		const calls = await signInAdmin(page);
		await open(page, '/admin/reports');
		const row = page.getByRole('main').getByTestId('admin-report-row').nth(1);
		await row.getByTestId('report-resolve').click();
		const dialog = page.getByTestId('report-resolve-dialog');
		await expect(dialog).toBeVisible();

		// campus-admin-05: no action is preselected, and nothing is sent without one.
		await expect(dialog.getByTestId('resolve-action')).toHaveValue('');
		await dialog.getByTestId('resolve-submit').click();
		await expect(dialog.getByText('Pilih tindakan dulu.')).toBeVisible();
		expect(calls.resolve).toHaveLength(0);

		// A punishing action is shown as destructive.
		await dialog.getByTestId('resolve-action').selectOption('ban_user');
		await expect(dialog.getByTestId('resolve-submit')).toHaveAttribute(
			'data-variant',
			'destructive'
		);
		await expect(dialog.getByTestId('resolve-submit')).toHaveText('Blokir akun');
		await dialog.getByTestId('resolve-action').selectOption('warn');
		await expect(dialog.getByTestId('resolve-submit')).toHaveAttribute('data-variant', 'default');

		// campus-admin-24: "Batal" closes it and changes nothing.
		await dialog.getByRole('button', { name: 'Batal' }).click();
		await expect(dialog).toBeHidden();
		expect(calls.resolve).toHaveLength(0);
	});

	test('TC-UX-606 removing a job has Cancel and a destructive action', async ({ page }) => {
		await signInAdmin(page);
		await open(page, '/admin/jobs');
		const row = page.getByRole('main').getByTestId('admin-job-row').first();
		await row.getByTestId('job-remove').click();
		const dialog = page.getByTestId('job-remove-dialog');
		await expect(dialog.getByTestId('remove-submit')).toHaveAttribute(
			'data-variant',
			'destructive'
		);
		await dialog.getByRole('button', { name: 'Batal' }).click();
		await expect(dialog).toBeHidden();
	});
});

test.describe('TC-UX-603 job moderation preview', () => {
	test('TC-UX-603 "Setujui" lives only in the preview, next to the job content', async ({
		page
	}) => {
		const calls = await signInAdmin(page);
		await open(page, '/admin/jobs');
		const main = page.getByRole('main');
		const row = main.getByTestId('admin-job-row').first();
		await expect(row).toContainText('Backend Intern');

		// §Z: no approve in the table, so nothing is approved by title alone (H-12).
		await expect(main.getByRole('button', { name: /^Setujui/ })).toHaveCount(0);
		// campus-admin-16: the organization opens its public page.
		await expect(row.getByRole('link', { name: 'PT Maju Jaya' })).toHaveAttribute(
			'href',
			/\/organizations\/pt-maju-jaya$/
		);

		await row.getByRole('button', { name: /^Pratinjau/ }).click();
		const sheet = page.getByRole('dialog', { name: 'Backend Intern' });
		await expect(sheet).toBeVisible();
		await expect(sheet).toContainText('Kamu akan membangun layanan Go untuk pencarian lowongan.');
		await expect(sheet).toContainText('Paham SQL dan Git.');
		await sheet.getByRole('button', { name: 'Setujui' }).click();
		await expect(page.getByText('Backend Intern disetujui.')).toBeVisible();
		expect(calls.approve).toHaveLength(1);
		expect(calls.approve[0]).toContain(`/admin/jobs/${JOB.id}/approve`);
	});
});

test.describe('TC-UX-604 moderation log by admin email', () => {
	test('TC-UX-604 entries show the masked admin email and filter by email', async ({ page }) => {
		const calls = await signInAdmin(page);
		await open(page, '/admin/logs');
		const entry = page.getByRole('main').getByTestId('log-entry').first();
		await expect(entry).toContainText('b***@findme.test');
		// campus-admin-08: the admin is no longer shown as a UUID.
		await expect(entry).not.toContainText(ADMIN.id);
		await expect(page.getByLabel('ID admin')).toHaveCount(0);

		const email = page.getByLabel('Email admin');
		await email.fill('bukan-email');
		await page.getByRole('button', { name: 'Terapkan' }).click();
		await expect(page.getByText('Masukkan email yang valid.')).toBeVisible();
		await expect(page).not.toHaveURL(/admin_email=/);

		await email.fill('budi.admin@findme.test');
		await page.getByRole('button', { name: 'Terapkan' }).click();
		await expect(page).toHaveURL(/admin_email=budi\.admin%40findme\.test/);
		await expect.poll(() => calls.logs.at(-1)?.get('admin_email')).toBe('budi.admin@findme.test');
	});
});

test.describe('TC-ADMIN-718 billing tables stack on compact', () => {
	test('TC-ADMIN-718 at 360px the transactions stack and the page does not scroll sideways', async ({
		page
	}) => {
		await signInAdmin(page);
		await page.setViewportSize({ width: 360, height: 800 });
		await open(page, '/admin/billing/transactions');
		const row = page.getByTestId('admin-transaction-row').first();
		await expect(row).toBeVisible();
		await expect(row).toContainText('INV-2026-11-000123');
		await expect(page.getByTestId('admin-transactions').locator('thead')).toBeHidden();
		await expectNoHorizontalScroll(page);
		const box = await row.boundingBox();
		expect(box && box.x + box.width).toBeLessThanOrEqual(360);
	});
});

/** The reports as a server that remembers a resolve, filtering by the `status` asked. */
async function statefulReports(page: Page) {
	const reports = REPORTS.map((r) => ({ ...r }));
	await page.route(/\/api\/v1\/admin\/reports(\?|$)/, (route) => {
		const status = query(route.request()).get('status');
		return list(
			route,
			reports.filter((r) => status === null || r.status === status)
		);
	});
	await page.route('**/api/v1/admin/reports/*/resolve', (route) => {
		const id = new URL(route.request().url()).pathname.split('/').at(-2);
		const r = reports.find((x) => x.id === id);
		if (!r) {
			return json(route, 404, {
				success: false,
				message: 'NOT_FOUND',
				error: { code: 'NOT_FOUND' }
			});
		}
		Object.assign(r, { status: 'resolved', resolution_note: 'Sudah ditegur', resolved_at: NOW });
		return json(route, 200, { success: true, data: r });
	});
}

/** The jobs as a server that remembers a decision, filtering by the `status` asked. */
async function statefulJobs(page: Page) {
	const jobs = [{ ...JOB }];
	await page.route(/\/api\/v1\/admin\/jobs(\?|$)/, (route) => {
		const status = query(route.request()).get('status');
		return list(
			route,
			jobs.filter((j) => status === null || j.moderation_status === status)
		);
	});
	const decide = (route: Route, change: Record<string, unknown>) => {
		Object.assign(jobs[0], change, { moderated_at: NOW });
		return json(route, 200, { success: true, data: jobs[0] });
	};
	await page.route('**/api/v1/admin/jobs/*/approve', (route) =>
		decide(route, { moderation_status: 'approved' })
	);
	await page.route('**/api/v1/admin/jobs/*/remove', (route) =>
		decide(route, { moderation_status: 'rejected', moderation_reason: 'Konten menyesatkan' })
	);
}

/** The element that has focus, described for an assertion message. */
function focused(page: Page) {
	return page.evaluate(() => {
		const el = document.activeElement;
		if (!el || el === document.body) return 'body';
		return el.id ? `#${el.id}` : (el.getAttribute('data-testid') ?? el.tagName.toLowerCase());
	});
}

test.describe('TC-UX-602 a decision shows where it was taken', () => {
	test('TC-UX-602 resolving from the sheet on the pending queue updates the sheet and keeps focus in it', async ({
		page
	}) => {
		await signInAdmin(page);
		await statefulReports(page);
		await open(page, '/admin/reports');
		const row = page.getByRole('main').getByTestId('admin-report-row').nth(1);
		await row.getByRole('button', { name: /^Detail/ }).click();
		const sheet = page.getByTestId('report-sheet');
		await expect(sheet).toBeVisible();
		await sheet.getByRole('button', { name: 'Tangani' }).click();
		const dialog = page.getByTestId('report-resolve-dialog');
		await dialog.getByTestId('resolve-action').selectOption('warn');
		await dialog.getByTestId('resolve-submit').click();
		await expect(page.getByText('Laporan ditangani: Beri peringatan.')).toBeVisible();
		await expect(dialog).toBeHidden();

		// The report left the pending queue, but the open sheet shows the decision, not the
		// snapshot taken when it opened, and offers no second resolve.
		await expect(page.getByRole('main').getByTestId('admin-report-row')).toHaveCount(3);
		await expect(sheet).toBeVisible();
		await expect(sheet).toContainText('Selesai');
		await expect(sheet).toContainText('Sudah ditegur');
		await expect(sheet.getByRole('button', { name: 'Tangani' })).toHaveCount(0);
		await expect
			.poll(() =>
				page.evaluate(
					() => !!document.activeElement?.closest('[data-testid="report-sheet"]')
				)
			)
			.toBe(true);
	});

	test('TC-UX-603 after approving in the preview it no longer offers "Setujui"', async ({
		page
	}) => {
		await signInAdmin(page);
		await statefulJobs(page);
		await open(page, '/admin/jobs?status=pending');
		const row = page.getByRole('main').getByTestId('admin-job-row').first();
		await row.getByRole('button', { name: /^Pratinjau/ }).click();
		const sheet = page.getByRole('dialog', { name: 'Backend Intern' });
		await sheet.getByRole('button', { name: 'Setujui' }).click();
		await expect(page.getByText('Backend Intern disetujui.')).toBeVisible();
		await expect(page.getByRole('main').getByTestId('admin-job-row')).toHaveCount(0);
		await expect(sheet).toBeVisible();
		await expect(sheet).toContainText('Disetujui');
		await expect(sheet.getByRole('button', { name: 'Setujui' })).toHaveCount(0);
	});
});

test.describe('TC-UX-606 focus after a destructive decision', () => {
	test('TC-UX-606 resolving from the row leaves focus in the queue, not on the page body', async ({
		page
	}) => {
		await signInAdmin(page);
		await statefulReports(page);
		await open(page, '/admin/reports');
		const rows = page.getByRole('main').getByTestId('admin-report-row');
		await rows.nth(1).getByTestId('report-resolve').click();
		const dialog = page.getByTestId('report-resolve-dialog');
		await dialog.getByTestId('resolve-action').selectOption('warn');
		await dialog.getByTestId('resolve-submit').click();
		await expect(dialog).toBeHidden();
		await expect(rows).toHaveCount(3);
		await expect.poll(() => focused(page)).toBe('#reports-list');
	});

	test('TC-UX-606 removing a job from the row leaves focus in the queue', async ({ page }) => {
		await signInAdmin(page);
		await statefulJobs(page);
		await open(page, '/admin/jobs');
		const row = page.getByRole('main').getByTestId('admin-job-row').first();
		await row.getByTestId('job-remove').click();
		const dialog = page.getByTestId('job-remove-dialog');
		await dialog.getByTestId('remove-reason').fill('Konten menyesatkan');
		await dialog.getByTestId('remove-submit').click();
		await expect(dialog).toBeHidden();
		await expect(row.getByTestId('job-moderation')).toHaveText('Dihapus');
		await expect(row.getByTestId('job-remove')).toHaveCount(0);
		await expect.poll(() => focused(page)).toBe('#jobs-list');
	});
});

test.describe('TC-UX-602 resetting the report filters', () => {
	test('TC-UX-602 "Hapus filter" goes back to the pending queue', async ({ page }) => {
		const calls = await signInAdmin(page);
		await open(page, '/admin/reports?status=resolved');
		await expect(page.getByText('Tidak ada laporan')).toBeVisible();
		await page.getByRole('button', { name: 'Hapus filter' }).click();
		await expect(page).not.toHaveURL(/status=/);
		await expect.poll(() => calls.reports.at(-1)?.get('status')).toBe('pending');
		await expect(page.getByRole('main').getByTestId('admin-report-row')).toHaveCount(4);
	});
});

test.describe('TC-UX-604 log filter validation', () => {
	test('TC-UX-604 an invalid email moves focus to the field that names the error', async ({
		page
	}) => {
		await signInAdmin(page);
		await open(page, '/admin/logs');
		const email = page.getByLabel('Email admin');
		await email.fill('bukan-email');
		await page.getByRole('button', { name: 'Terapkan' }).click();
		await expect(email).toBeFocused();
		await expect(email).toHaveAccessibleDescription('Masukkan email yang valid.');
	});
});

test.describe('TC-ADMIN-718 organization filter chips', () => {
	test('TC-ADMIN-718 an organization not on the page is named generically, never by UUID', async ({
		page
	}) => {
		await signInAdmin(page);
		const other = uuid(999);
		await open(page, `/admin/billing/transactions?organization_id=${other}`);
		const chip = page.getByTestId('tx-org-filter');
		await expect(chip).toContainText('Organisasi: organisasi terpilih');
		await expect(chip).not.toContainText(other);
	});
});

test.describe('TC-ADMIN-719 plan price preview', () => {
	test('TC-ADMIN-719 the price field previews the amount in rupiah', async ({ page }) => {
		await signInAdmin(page);
		await page.route('**/api/v1/admin/plans', (route) =>
			json(route, 200, { success: true, data: [] })
		);
		await open(page, '/admin/billing/plans');
		await page.getByTestId('plan-new').click();
		const dialog = page.getByRole('dialog');
		await dialog.getByTestId('plan-price').fill('150000');
		await expect(dialog.getByTestId('plan-price-preview')).toHaveText(/Rp\s?150\.000/);
	});
});

test.describe('TC-ADMIN-720 back links keep the list filters', () => {
	test('TC-ADMIN-720 the CMS editor goes back to the filtered content list', async ({ page }) => {
		await signInAdmin(page);
		await page.route(/\/api\/v1\/admin\/content(\?|$)/, (route) => list(route, []));
		await open(page, '/admin/cms?status=draft');
		await page.goto(`/admin/cms/${uuid(801)}`);
		const back = page.getByRole('link', { name: 'Kembali ke konten' });
		await expect(back.first()).toBeVisible();
		for (const link of await back.all()) {
			await expect(link).toHaveAttribute('href', /\/admin\/cms\?status=draft$/);
		}
	});

	test('TC-ADMIN-702 the user detail goes back to the filtered user list', async ({ page }) => {
		await signInAdmin(page);
		await page.route(/\/api\/v1\/admin\/users(\?|$)/, (route) => list(route, []));
		await open(page, '/admin/users?role=admin');
		await page.goto(`/admin/users/${uuid(302)}`);
		await expect(page.getByRole('link', { name: 'Kembali ke pengguna' })).toHaveAttribute(
			'href',
			/\/admin\/users\?role=admin$/
		);
	});
});

/** The number of lines the text of `el` takes. */
function lineCount(el: Element) {
	const range = document.createRange();
	range.selectNodeContents(el);
	return new Set([...range.getClientRects()].map((r) => Math.round(r.top))).size;
}

test.describe('TC-UX-603 dense tables and detail sheets (§B.14)', () => {
	test('TC-UX-603 at 1280px a job row keeps its actions and its date on one line', async ({
		page
	}) => {
		await signInAdmin(page);
		// A real queue has long titles and organization names next to the actions.
		await page.route(/\/api\/v1\/admin\/jobs(\?|$)/, (route) =>
			list(route, [
				{
					...JOB,
					title: 'Backend Engineer Intern untuk Tim Pencarian dan Rekomendasi Lowongan',
					organization_name: 'PT Maju Jaya Teknologi Nusantara Indonesia',
					moderation_status: 'flagged',
					moderation_reason: 'Deskripsi gaji tidak jelas dan perlu diperiksa ulang'
				}
			])
		);
		await page.setViewportSize({ width: 1280, height: 800 });
		await open(page, '/admin/jobs');
		const row = page.getByRole('main').getByTestId('admin-job-row').first();
		const preview = await row.getByTestId('job-preview').boundingBox();
		const remove = await row.getByTestId('job-remove').boundingBox();
		expect(preview && remove && Math.round(preview.y)).toBe(remove && Math.round(remove.y));
		// The column header already says "Dibuat": the cell shows the date alone, on one line.
		const date = row.locator('td').nth(3);
		await expect(date).not.toContainText('Dibuat', { useInnerText: true });
		expect(await date.evaluate(lineCount)).toBe(1);
	});

	test('TC-UX-603 at 1280px a pending report row keeps "Detail" and "Tangani" on one line', async ({
		page
	}) => {
		await signInAdmin(page);
		await page.route(/\/api\/v1\/admin\/reports(\?|$)/, (route) =>
			list(route, [
				{
					...REPORTS[0],
					target_label: 'Backend Engineer Intern untuk Tim Pencarian dan Rekomendasi Lowongan',
					description: 'Gaji yang dijanjikan tidak masuk akal dan perusahaan meminta biaya pendaftaran'
				}
			])
		);
		await page.setViewportSize({ width: 1280, height: 800 });
		await open(page, '/admin/reports');
		const row = page.getByRole('main').getByTestId('admin-report-row').first();
		const detail = await row.getByRole('button', { name: /^Detail/ }).boundingBox();
		const resolve = await row.getByTestId('report-resolve').boundingBox();
		expect(detail && resolve && Math.round(detail.y)).toBe(resolve && Math.round(resolve.y));
		const date = row.locator('td').nth(3);
		await expect(date).not.toContainText('Dilaporkan', { useInnerText: true });
		expect(await date.evaluate(lineCount)).toBe(1);
	});

	for (const [width, job, report] of [
		[320, 288, 288],
		[1280, 512, 448]
	] as const) {
		test(`TC-UX-603 at ${width}px the preview is ${job}px and the report detail ${report}px wide`, async ({
			page
		}) => {
			await signInAdmin(page);
			await page.setViewportSize({ width, height: 800 });
			await open(page, '/admin/jobs');
			await page.getByRole('main').getByTestId('job-preview').first().click();
			const preview = page.getByTestId('job-preview-sheet');
			await expect(preview).toBeVisible();
			expect(Math.round((await preview.boundingBox())?.width ?? 0)).toBe(job);

			await open(page, '/admin/reports');
			await page
				.getByRole('main')
				.getByTestId('admin-report-row')
				.first()
				.getByRole('button', { name: /^Detail/ })
				.click();
			const sheet = page.getByTestId('report-sheet');
			await expect(sheet).toBeVisible();
			expect(Math.round((await sheet.boundingBox())?.width ?? 0)).toBe(report);
		});
	}
});

test.describe('TC-UX-602 report target types in sentence case', () => {
	test('TC-UX-602 the type caption and the sheet description start with a capital', async ({
		page
	}) => {
		await signInAdmin(page);
		await open(page, '/admin/reports');
		const row = page.getByRole('main').getByTestId('admin-report-row').first();
		await expect(row.getByText('Lowongan', { exact: true })).toBeVisible();
		await row.getByRole('button', { name: /^Detail/ }).click();
		const sheet = page.getByRole('dialog', { name: 'Detail laporan' });
		await expect(sheet).toContainText('Lowongan · Spam');
	});
});

test.describe('TC-UX-606 resolve action placeholder', () => {
	test('TC-UX-606 the action select names what to choose while nothing is chosen', async ({
		page
	}) => {
		await signInAdmin(page);
		await open(page, '/admin/reports');
		await page.getByRole('main').getByTestId('admin-report-row').nth(1).getByTestId('report-resolve').click();
		const select = page.getByTestId('report-resolve-dialog').getByTestId('resolve-action');
		await expect(select).toHaveValue('');
		expect(await select.evaluate((el: HTMLSelectElement) => el.selectedOptions[0]?.text ?? '')).toBe(
			'Pilih tindakan'
		);
	});
});

test.describe('TC-ADMIN-718 billing card labels', () => {
	test('TC-ADMIN-718 at 360px every label of a stacked transaction is followed by a space', async ({
		page
	}) => {
		await signInAdmin(page);
		await page.setViewportSize({ width: 360, height: 800 });
		await open(page, '/admin/billing/transactions');
		const row = page.getByTestId('admin-transaction-row').first();
		await expect(row).toContainText('Tagihan: INV-2026-11-000123', { useInnerText: true });
		await expect(row).toContainText(/Jumlah: Rp/, { useInnerText: true });
		await expect(row).toContainText(/Untuk: \S/, { useInnerText: true });
		await expect(row).toContainText(/Metode: \S/, { useInnerText: true });
	});
});
