import { expect, test, type Page } from '@playwright/test';
import { submitRegister } from '../support/ratelimit';

const PASSWORD = 'SecurePass123!';
// The stub provider (PAYMENT_PROVIDER=stub) sends checkout straight to the result page; the
// test plays the provider by posting its webhook with the dev callback token (ADR-0015).
const CALLBACK_TOKEN = process.env.E2E_XENDIT_CALLBACK_TOKEN ?? 'dev-xendit-callback-token';

function uniqueEmail(tag: string): string {
	return `e2e-${tag}-${Date.now()}-${Math.floor(Math.random() * 1e6)}@example.test`;
}

async function registerEmployerWithCompany(page: Page) {
	await page.goto('/register');
	await page.getByLabel(/Pemberi kerja/).check();
	await page.getByLabel('Nama lengkap').fill('E2E Billing Owner');
	await page.getByLabel('Email').fill(uniqueEmail('billing'));
	await page.getByLabel('Kata sandi', { exact: true }).fill(PASSWORD);
	await page.getByLabel(/17 tahun/).check();
	await page.getByLabel(/Syarat Layanan dan Kebijakan Privasi/).check();
	await submitRegister(page, () => page.getByRole('button', { name: 'Buat akun' }).click());
	// U3 (UI-12, auth-comms-04): registering ends on "Cek email kamu"; the new account is signed in.
	await page.getByRole('link', { name: 'Lanjutkan', exact: true }).click();
	await expect(page).toHaveURL(/\/employer$/);
	await page.goto('/employer/organization');
	await page.getByLabel('Nama', { exact: true }).fill(`E2E Billing ${Date.now()}`);
	await page.getByRole('button', { name: 'Buat organisasi' }).click();
	await expect(page.getByText('Langkah 2 dari 2')).toBeVisible();
}

/** Simulates the provider's webhook for an invoice shown on the result page. */
async function capture(page: Page, reference: string, amount: number) {
	const res = await page.request.post('/webhooks/xendit', {
		headers: {
			'x-callback-token': CALLBACK_TOKEN,
			'webhook-id': `e2e-${reference}`
		},
		data: {
			event: 'payment.capture',
			created: new Date().toISOString(),
			data: {
				payment_id: `py-${reference}`,
				payment_request_id: `pr-stub-${reference}`,
				reference_id: reference,
				request_amount: amount,
				currency: 'IDR',
				status: 'SUCCEEDED',
				channel_code: 'QRIS'
			}
		}
	});
	expect(res.status()).toBe(200);
}

// TC-PAY-512, TC-PAY-513, TC-PAY-520, TC-PAY-521, TC-PAY-511, TC-PAY-502, TC-PAY-503,
// TC-PAY-506, TC-PAY-508: one employer (the Auth register limit is shared by the whole stack
// suite) starts the free trial once, buys post credits that become usable only after their
// payment, cancels the trial, then subscribes: the stub checkout returns at once, the
// simulated webhook settles the invoice, the result page notices by polling and the
// dashboard shows the active plan with its usage.
test('TC-PAY-506 trial, credits, cancel, subscribe → webhook → active', async ({ page }) => {
	await registerEmployerWithCompany(page);
	await page.goto('/employer/billing');
	await expect(
		page.getByText('Organisasi kamu belum berlangganan.', { exact: false })
	).toBeVisible();

	// Free trial, once per organization.
	const starter = page
		.getByRole('listitem')
		.filter({ has: page.getByRole('heading', { name: 'Starter' }) });
	await starter.getByRole('button', { name: 'Coba gratis 14 hari' }).click();
	await expect(page.getByRole('dialog')).toContainText('hanya bisa memakai uji coba sekali');
	await page.getByRole('button', { name: 'Mulai uji coba' }).click();
	await expect(page.getByText('Uji coba Starter dimulai.')).toBeVisible();
	await expect(page.getByText('0 dari 3')).toBeVisible();
	await expect(page.getByRole('button', { name: 'Coba gratis 14 hari' })).toHaveCount(0);

	// Post credits.
	await page.getByLabel('Jumlah kredit').fill('0');
	await page.getByRole('button', { name: /^Beli/ }).click();
	await expect(page.getByText('Isi jumlah 1 sampai 50.')).toBeVisible();
	await page.getByLabel('Jumlah kredit').fill('2');
	await page.getByRole('button', { name: /^Beli/ }).click();
	await expect(page).toHaveURL(/\/employer\/billing\/result\?invoice_id=/);
	const credits = (await page.getByRole('heading', { name: /^INV-/ }).textContent())?.trim() ?? '';
	const amount = Number(
		(
			await page
				.getByText(/^Rp\s?[\d.]+$/)
				.first()
				.textContent()
		)?.replace(/\D/g, '') ?? '0'
	);
	expect(amount).toBeGreaterThan(0);
	await capture(page, credits, amount);
	// glossary-id.md §2 (U5, employer-17): the quota is "kuota posting" / "kredit posting".
	await expect(page.getByText('2 kredit posting siap dipakai.')).toBeVisible({
		timeout: 15_000
	});
	await page.getByRole('link', { name: 'Buka halaman tagihan' }).click();
	await expect(page.getByText('Kredit tersisa: 2')).toBeVisible();

	// Cancel the trial: it ends at once and is not offered again.
	await page.getByRole('button', { name: 'Batalkan langganan' }).click();
	await page.getByRole('button', { name: 'Ya, batalkan' }).click();
	await expect(page.getByText('Langganan dibatalkan.')).toBeVisible();
	await expect(page.getByRole('button', { name: 'Coba gratis 14 hari' })).toHaveCount(0);

	// Subscribe.
	const pro = page
		.getByRole('listitem')
		.filter({ has: page.getByRole('heading', { name: 'Pro' }) });
	await pro.getByRole('button', { name: 'Berlangganan' }).click();
	await expect(page).toHaveURL(/\/employer\/billing\/result\?invoice_id=/);
	await expect(page.getByText('Menunggu konfirmasi pembayaran')).toBeVisible();

	const reference =
		(await page.getByRole('heading', { name: /^INV-/ }).textContent())?.trim() ?? '';
	expect(reference).toMatch(/^INV-\d{4}-\d{6}$/);
	await capture(page, reference, 999000);

	await expect(page.getByText('Pembayaran berhasil')).toBeVisible({
		timeout: 15_000
	});
	await expect(page.getByText('Paket Pro kini aktif.')).toBeVisible();

	await page.getByRole('link', { name: 'Buka halaman tagihan' }).click();
	await expect(page).toHaveURL(/\/employer\/billing$/);
	await expect(page.getByText('0 dari 20')).toBeVisible();
	// Only a live subscription shows its last valid day.
	await expect(page.getByText('Berlaku sampai')).toBeVisible();
	await expect(page.getByRole('link', { name: new RegExp(reference) })).toBeVisible();

	// TC-PAY-505: only the absolute webhook path is the provider endpoint; an API path no
	// service owns answers the JSON 404 envelope, never the SPA.
	const twin = await page.request.post('/api/v1/webhooks/xendit', {
		headers: { 'x-callback-token': CALLBACK_TOKEN, 'webhook-id': `e2e-twin-${reference}` },
		data: {}
	});
	expect(twin.status()).toBe(404);
	expect(((await twin.json()) as { error: { code: string } }).error.code).toBe('NOT_FOUND');
});
