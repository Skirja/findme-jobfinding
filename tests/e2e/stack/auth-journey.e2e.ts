import { expect, test, type Page } from '@playwright/test';
import { submitForgotPassword, submitLogin, submitRegister } from '../support/ratelimit';

const MAILPIT = process.env.E2E_MAILPIT_URL ?? 'http://localhost:8025';
const PASSWORD = 'SecurePass123!';

function uniqueEmail(tag: string): string {
	return `e2e-${tag}-${Date.now()}-${Math.floor(Math.random() * 1e6)}@example.test`;
}

/** Polls Mailpit for the latest email to `to` and returns the first link containing `path`. */
async function linkFromMail(page: Page, to: string, path: string): Promise<string> {
	let link = '';
	await expect
		.poll(
			async () => {
				const search = await page.request.get(`${MAILPIT}/api/v1/search`, {
					params: { query: `to:"${to}"` }
				});
				const { messages } = (await search.json()) as {
					messages: { ID: string }[];
				};
				if (!messages?.length) return '';
				const msg = await page.request.get(`${MAILPIT}/api/v1/message/${messages[0].ID}`);
				const { Text } = (await msg.json()) as { Text: string };
				link = Text.match(new RegExp(`https?://\\S*${path}\\?token=[\\w-]+`))?.[0] ?? '';
				return link;
			},
			{ timeout: 15_000 }
		)
		.not.toBe('');
	return link;
}

async function register(page: Page, email: string) {
	await page.goto('/register');
	await page.getByLabel(/Pencari kerja/).check();
	await page.getByLabel('Nama lengkap').fill('E2E Seeker');
	await page.getByLabel('Email').fill(email);
	await page.getByLabel('Kata sandi', { exact: true }).fill(PASSWORD);
	await page.getByLabel(/17 tahun/).check();
	await page.getByLabel(/Syarat Layanan dan Kebijakan Privasi/).check();
	await submitRegister(page, () => page.getByRole('button', { name: 'Buat akun' }).click());
	// U3 (UI-12, auth-comms-04): registering ends on "Cek email kamu"; the new account is signed in.
	await page.getByRole('link', { name: 'Lanjutkan', exact: true }).click();
	await expect(page).toHaveURL(/\/seeker$/);
}

async function login(page: Page, email: string) {
	await page.goto('/login');
	await page.getByLabel('Email').fill(email);
	await page.getByLabel('Kata sandi').fill(PASSWORD);
	await submitLogin(page, () => page.getByRole('button', { name: 'Masuk' }).last().click());
	await expect(page).toHaveURL(/\/seeker$/);
}

// TC-AUTH-101, 103, 104, 107, 108, 116: register → verify (Mailpit) → refresh
// after reload → logout → login.
test('TC-AUTH-101 register, verify, survive a reload, log out and log in', async ({ page }) => {
	const email = uniqueEmail('journey');
	await register(page, email);

	const verify = await linkFromMail(page, email, '/verify-email');
	await page.goto(new URL(verify).pathname + new URL(verify).search);
	await expect(page.getByRole('heading', { name: 'Email terverifikasi' })).toBeVisible();

	// The access token lives in memory only; a reload restores it from the refresh cookie.
	await page.goto('/seeker');
	await page.reload();
	await expect(page).toHaveURL(/\/seeker$/);
	const cookies = await page.context().cookies();
	const rt = cookies.find((c) => c.name === '__Host-findme_rt');
	expect(rt?.httpOnly && rt.secure && rt.sameSite === 'Strict' && rt.path === '/').toBe(true);
	expect(
		await page.evaluate(() => JSON.stringify({ ...localStorage, ...sessionStorage }))
	).not.toMatch(/eyJ/);

	await page.getByRole('button', { name: 'Menu akun' }).click();
	await page.getByRole('menuitem', { name: 'Keluar' }).click();
	await expect(page).toHaveURL(/\/login$/);
	await page.goto('/seeker');
	await expect(page).toHaveURL(/\/login\?next=/);

	await login(page, email);
});

// TC-AUTH-104: wrong credentials show an error and stay on the page.
test('TC-AUTH-104 wrong password is rejected', async ({ page }) => {
	const email = uniqueEmail('wrong');
	await register(page, email);
	await page.context().clearCookies();
	await page.goto('/login');
	await page.getByLabel('Email').fill(email);
	await page.getByLabel('Kata sandi').fill('WrongPass123!');
	await submitLogin(page, () => page.getByRole('button', { name: 'Masuk' }).last().click());
	await expect(page.getByText('Email atau kata sandi salah.')).toBeVisible();
	await expect(page).toHaveURL(/\/login/);
});

// TC-AUTH-119, TC-AUTH-120: a second device shows up in the session list and
// revoke-all signs it out while this device stays signed in.
test('TC-AUTH-120 revoke all other sessions', async ({ page, browser }) => {
	const email = uniqueEmail('devices');
	await register(page, email);

	const other = await browser.newContext();
	const otherPage = await other.newPage();
	await login(otherPage, email);

	await page.goto('/account');
	await expect(page.getByText('Perangkat ini')).toBeVisible();
	// U4 (auth-comms-17): each per-device button is named after its device ("Keluarkan <device>, masuk
	// <date>"); one other device means one such button besides revoke-all.
	await expect(
		page.getByRole('button', { name: /^Keluarkan (?!semua perangkat lain)/ })
	).toHaveCount(1);
	await page.getByRole('button', { name: 'Keluarkan semua perangkat lain' }).click();
	// Revoke-all asks for confirmation first.
	await page
		.getByRole('dialog')
		.getByRole('button', { name: 'Keluarkan semua perangkat lain' })
		.click();
	await expect(page.getByText('Tidak ada perangkat lain yang masuk.')).toBeVisible();

	await otherPage.reload();
	await expect(otherPage).toHaveURL(/\/login\?next=/);
	await page.reload();
	await expect(page).toHaveURL(/\/account$/);
	await other.close();
});

// TC-AUTH-111, TC-AUTH-112: forgot password → reset via the emailed link →
// log in with the new password.
test('TC-AUTH-112 reset the password through the email link', async ({ page }) => {
	const email = uniqueEmail('reset');
	await register(page, email);
	await page.context().clearCookies();

	await page.goto('/forgot-password');
	await page.getByLabel('Email').fill(email);
	await submitForgotPassword(page, () =>
		page.getByRole('button', { name: 'Kirim tautan reset' }).click()
	);
	await expect(page.getByRole('heading', { name: 'Cek email kamu' })).toBeVisible();

	const reset = await linkFromMail(page, email, '/reset-password');
	await page.goto(new URL(reset).pathname + new URL(reset).search);
	await page.getByLabel('Kata sandi baru', { exact: true }).fill('NewSecurePass123!');
	await page.getByLabel('Ulangi kata sandi baru').fill('NewSecurePass123!');
	await page.getByRole('button', { name: 'Simpan kata sandi baru' }).click();
	await expect(page.getByRole('heading', { name: 'Kata sandi diganti' })).toBeVisible();

	await page.goto('/login');
	await page.getByLabel('Email').fill(email);
	await page.getByLabel('Kata sandi').fill('NewSecurePass123!');
	await submitLogin(page, () => page.getByRole('button', { name: 'Masuk' }).last().click());
	await expect(page).toHaveURL(/\/seeker$/);
});
