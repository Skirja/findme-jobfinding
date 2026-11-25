import { expect, test, type Page } from '@playwright/test';
import { submitRegister } from '../support/ratelimit';

const MAILPIT = process.env.E2E_MAILPIT_URL ?? 'http://localhost:8025';
const PASSWORD = 'SecurePass123!';

function uniqueEmail(tag: string): string {
	return `e2e-${tag}-${Date.now()}-${Math.floor(Math.random() * 1e6)}@example.test`;
}

async function register(page: Page, role: RegExp, name: string, email: string, home: RegExp) {
	await page.goto('/register');
	await page.getByLabel(role).check();
	await page.getByLabel('Nama lengkap').fill(name);
	await page.getByLabel('Email').fill(email);
	await page.getByLabel('Kata sandi', { exact: true }).fill(PASSWORD);
	await page.getByLabel(/17 tahun/).check();
	await page.getByLabel(/Syarat Layanan dan Kebijakan Privasi/).check();
	await submitRegister(page, () => page.getByRole('button', { name: 'Buat akun' }).click());
	// U3 (UI-12, auth-comms-04): registering ends on "Cek email kamu"; the new account is signed in.
	await page.getByRole('link', { name: 'Lanjutkan', exact: true }).click();
	await expect(page).toHaveURL(home);
}

/** An employer with a company and the Starter trial publishes one job. */
async function publishJob(page: Page, title: string) {
	await register(page, /Pemberi kerja/, 'E2E Recruiter', uniqueEmail('saved-owner'), /\/employer$/);
	await page.goto('/employer/organization');
	await page.getByLabel('Nama', { exact: true }).fill(`E2E Saved ${Date.now()}`);
	await page.getByRole('button', { name: 'Buat organisasi' }).click();
	await expect(page.getByText('Langkah 2 dari 2')).toBeVisible();

	await page.goto('/employer/billing');
	const starter = page
		.getByRole('listitem')
		.filter({ has: page.getByRole('heading', { name: 'Starter' }) });
	await starter.getByRole('button', { name: 'Coba gratis 14 hari' }).click();
	await page.getByRole('button', { name: 'Mulai uji coba' }).click();
	await expect(page.getByText('Uji coba Starter dimulai.')).toBeVisible();

	await page.goto('/employer/jobs/new');
	await page.getByLabel('Judul lowongan').fill(title);
	await page
		.getByLabel('Deskripsi pekerjaan')
		.fill('Membangun antarmuka web bersama tim produk setiap minggu.\n- Svelte\n- TypeScript');
	await page.getByLabel('Kota').fill('Jakarta');
	await page.getByRole('button', { name: 'Simpan draf' }).click();
	await expect(page.getByText('Draf lowongan dibuat')).toBeVisible();
	await page.getByRole('button', { name: 'Terbitkan', exact: true }).click();
	await page.getByRole('dialog').getByRole('button', { name: 'Terbitkan sekarang' }).click();
	await expect(page.getByText('sudah terbit')).toBeVisible();
}

// TC-JOB-354, TC-JOB-355, TC-JOB-351, TC-JOB-353, TC-JOB-352, TC-JOB-356: a seeker saves a
// search with instant alerts; a matching job is published and the seeker is notified in the
// app and by email; the seeker bookmarks the job, finds it under saved jobs and removes it,
// then changes and deletes the saved search.
test('TC-JOB-354 save search → instant alert → bookmark → manage saved items', async ({
	page,
	browser
}) => {
	const word = `merak${Date.now() % 100000}`;
	const title = `Frontend ${word} Magang`;

	const seeker = await (await browser.newContext()).newPage();
	const seekerEmail = uniqueEmail('saved-seeker');
	await register(seeker, /Pencari kerja/, 'E2E Penyimpan', seekerEmail, /\/seeker$/);

	// FR-354: save the search with instant alerts.
	await seeker.goto(`/jobs?q=${word}`);
	await seeker.getByTestId('save-search').click();
	const dialog = seeker.getByTestId('save-search-dialog');
	await expect(dialog.getByTestId('saved-search-name')).toHaveValue(word);
	await dialog.getByTestId('saved-search-frequency').selectOption('instant');
	await dialog.getByTestId('saved-search-submit').click();
	await expect(seeker.getByText('Pencarian disimpan.')).toBeVisible();

	// FR-355: a matching job is published; the seeker gets an in-app alert and an email.
	await publishJob(page, title);
	await expect
		.poll(
			async () => {
				const search = await seeker.request.get(`${MAILPIT}/api/v1/search`, {
					params: { query: `to:"${seekerEmail}"` }
				});
				const { messages } = (await search.json()) as { messages: { Subject: string }[] };
				return (messages ?? []).some((m) => /Lowongan baru untuk pencarian kamu/.test(m.Subject));
			},
			{ timeout: 30_000 }
		)
		.toBe(true);
	await seeker.goto('/notifications');
	await expect(seeker.getByText(title).first()).toBeVisible();

	// FR-351: bookmark from the search results; FR-353: it is listed under saved jobs. The
	// seeker searched this word before the job existed, and search pages are cached for up to
	// 10 s (ADR-0035 decision 12): the job shows once that page expires.
	const card = seeker.getByTestId('job-card').filter({ hasText: title });
	await expect(async () => {
		await seeker.goto(`/jobs?q=${word}`);
		await expect(card).toBeVisible({ timeout: 3_000 });
	}).toPass({ timeout: 30_000 });
	await card.getByTestId('save-job').click();
	await expect(card.getByTestId('save-job')).toHaveAttribute('aria-pressed', 'true');
	await seeker.goto('/seeker/saved');
	const saved = seeker.getByTestId('saved-job');
	await expect(saved).toHaveCount(1);
	await expect(saved.getByText(title)).toBeVisible();

	// FR-352: unsave from the saved list.
	await saved.getByTestId('save-job').click();
	await expect(seeker.getByText('Belum ada lowongan tersimpan')).toBeVisible();

	// FR-356: change the frequency, then delete the saved search.
	await seeker.goto('/seeker/saved/searches');
	const row = seeker.getByTestId('saved-search');
	await expect(row).toHaveCount(1);
	await expect(row.getByTestId('saved-search-title')).toHaveText(word);
	await row.getByTestId('saved-search-row-frequency').selectOption('weekly');
	await expect(seeker.getByText('Pencarian tersimpan diperbarui.')).toBeVisible();
	await seeker.reload();
	await expect(seeker.getByTestId('saved-search-row-frequency')).toHaveValue('weekly');
	await seeker.getByTestId('saved-search-delete').click();
	await seeker.getByTestId('saved-search-delete-confirm').click();
	await expect(seeker.getByText('Belum ada pencarian tersimpan')).toBeVisible();
});
