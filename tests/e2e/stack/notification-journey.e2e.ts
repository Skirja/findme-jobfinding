import { expect, test, type Page } from '@playwright/test';
import { submitLogin, submitRegister } from '../support/ratelimit';

const MAILPIT = process.env.E2E_MAILPIT_URL ?? 'http://localhost:8025';
const PASSWORD = 'SecurePass123!';

function uniqueEmail(tag: string): string {
	return `e2e-${tag}-${Date.now()}-${Math.floor(Math.random() * 1e6)}@example.test`;
}

/** Polls Mailpit until an email to `to` with a subject matching `subject` arrived. */
async function expectMail(page: Page, to: string, subject: RegExp) {
	await expect
		.poll(
			async () => {
				const search = await page.request.get(`${MAILPIT}/api/v1/search`, {
					params: { query: `to:"${to}"` }
				});
				const { messages } = (await search.json()) as {
					messages: { Subject: string }[];
				};
				return (messages ?? []).some((m) => subject.test(m.Subject));
			},
			{ timeout: 30_000 }
		)
		.toBe(true);
}

// TC-NOTIF-901, 902, 903, 905, 906, 907, 909: a new seeker gets the welcome notification
// (findme.user.registered.v1 → Notification) in the bell and the center, and the welcome
// email through the email worker; they mark it read, change their preferences and delete it.
test('TC-NOTIF-909 welcome notification, bell, read, preferences, delete', async ({ page }) => {
	const email = uniqueEmail('notif');
	await page.goto('/register');
	await page.getByLabel(/Pencari kerja/).check();
	await page.getByLabel('Nama lengkap').fill('E2E Notif');
	await page.getByLabel('Email').fill(email);
	await page.getByLabel('Kata sandi', { exact: true }).fill(PASSWORD);
	await page.getByLabel(/17 tahun/).check();
	await page.getByLabel(/Syarat Layanan dan Kebijakan Privasi/).check();
	await submitRegister(page, () => page.getByRole('button', { name: 'Buat akun' }).click());
	// U3 (UI-12, auth-comms-04): registering ends on "Cek email kamu"; the new account is signed in.
	await page.getByRole('link', { name: 'Lanjutkan', exact: true }).click();
	await expect(page).toHaveURL(/\/seeker$/);

	// The event is consumed asynchronously; the bell polls fast right after registering, so the
	// welcome shows up without a reload (regression from the final S4 QA: it took up to 55 s).
	await expect(page.getByTestId('notification-bell')).toHaveAttribute(
		'aria-label',
		'Notifikasi, 1 belum dibaca',
		{ timeout: 10_000 }
	);
	await page.getByTestId('notification-bell').click();
	await expect(page).toHaveURL(/\/notifications$/);
	await expect(async () => {
		await page.reload();
		await expect(page.getByTestId('notification-item')).toHaveCount(1, {
			timeout: 2_000
		});
	}).toPass({ timeout: 30_000 });
	const item = page.getByTestId('notification-item');
	await expect(item.getByRole('heading', { name: 'Selamat datang di FINDME' })).toBeVisible();
	await expect(item).toHaveAttribute('data-read', 'false');
	await expect(page.getByTestId('notification-bell')).toHaveAttribute(
		'aria-label',
		'Notifikasi, 1 belum dibaca'
	);
	await expectMail(page, email, /Selamat datang di FINDME/);

	// The bell stays mounted across sign-out and sign-in; the new session's count shows at once
	// (regression from the S4 demo: the cleared cache left the bell on a removed query).
	await page.getByRole('button', { name: 'Menu akun' }).click();
	await page.getByRole('menuitem', { name: 'Keluar' }).click();
	await expect(page).toHaveURL(/\/login$/);
	await page.goto('/login?next=/notifications');
	await page.getByLabel('Email').fill(email);
	await page.getByLabel('Kata sandi', { exact: true }).fill(PASSWORD);
	await submitLogin(page, () => page.getByRole('button', { name: 'Masuk' }).last().click());
	await expect(page).toHaveURL(/\/notifications$/);
	await expect(page.getByTestId('notification-bell')).toHaveAttribute(
		'aria-label',
		'Notifikasi, 1 belum dibaca',
		{ timeout: 5_000 }
	);

	// FR-903: mark read; the unread filter is then empty and the bell clears.
	await item.getByRole('button', { name: 'Tandai sudah dibaca' }).click();
	await expect(item).toHaveAttribute('data-read', 'true');
	await expect(page.getByTestId('notification-bell')).toHaveAttribute('aria-label', 'Notifikasi');
	await page.getByRole('button', { name: 'Belum dibaca' }).click();
	await expect(
		page.getByText('Tidak ada notifikasi yang cocok dengan saringan ini.')
	).toBeVisible();
	await page.getByRole('button', { name: 'Semua', exact: true }).click();

	// FR-907: preferences persist.
	await page.getByRole('link', { name: 'Preferensi notifikasi' }).click();
	await expect(page).toHaveURL(/\/notifications\/preferences$/);
	const system = page.getByRole('checkbox', { name: 'Sistem' });
	await expect(system).toBeChecked();
	await system.click();
	await page.getByRole('button', { name: 'Simpan preferensi' }).click();
	await expect(page.getByText('Preferensi notifikasi disimpan.')).toBeVisible();
	await page.reload();
	await expect(page.getByRole('checkbox', { name: 'Sistem' })).not.toBeChecked();
	await expect(page.getByRole('checkbox', { name: 'Kirim notifikasi lewat email' })).toBeChecked();

	// FR-905: delete.
	await page.getByRole('link', { name: 'Kembali ke notifikasi' }).click();
	await page.getByRole('button', { name: 'Hapus notifikasi' }).click();
	await expect(page.getByText('Notifikasi dihapus.')).toBeVisible();
	await expect(page.getByText('Belum ada notifikasi')).toBeVisible();
});
