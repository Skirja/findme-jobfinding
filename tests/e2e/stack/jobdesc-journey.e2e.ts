import { expect, test, type Page } from '@playwright/test';
import { submitRegister } from '../support/ratelimit';

const PASSWORD = 'SecurePass123!';

function uniqueEmail(tag: string): string {
	return `e2e-${tag}-${Date.now()}-${Math.floor(Math.random() * 1e6)}@example.test`;
}

async function registerEmployerWithCompany(page: Page, company: string) {
	await page.goto('/register');
	await page.getByLabel(/Pemberi kerja/).check();
	await page.getByLabel('Nama lengkap').fill('E2E Jobdesc Owner');
	await page.getByLabel('Email').fill(uniqueEmail('jobdesc'));
	await page.getByLabel('Kata sandi', { exact: true }).fill(PASSWORD);
	await page.getByLabel(/17 tahun/).check();
	await page.getByLabel(/Syarat Layanan dan Kebijakan Privasi/).check();
	await submitRegister(page, () => page.getByRole('button', { name: 'Buat akun' }).click());
	// U3 (UI-12, auth-comms-04): registering ends on "Cek email kamu"; the new account is signed in.
	await page.getByRole('link', { name: 'Lanjutkan', exact: true }).click();
	await expect(page).toHaveURL(/\/employer$/);
	await page.goto('/employer/organization');
	await page.getByLabel('Nama', { exact: true }).fill(company);
	await page.getByRole('button', { name: 'Buat organisasi' }).click();
	await expect(page.getByText('Langkah 2 dari 2')).toBeVisible();
}

// TC-AI-641, TC-AI-642: an employer generates a description and requirements draft from the
// title and keywords (stub provider), the draft fills the editor and stays editable, and the
// job saves with it.
test('TC-AI-641 generate a job description draft with AI and save it', async ({ page }) => {
	const company = `E2E Jobdesc ${Date.now()}`;
	await registerEmployerWithCompany(page, company);
	await page.goto('/employer/jobs/new');
	await page.getByLabel('Judul lowongan').fill('Frontend Intern AI');

	await page.getByRole('button', { name: 'Buat dengan AI' }).click();
	const dialog = page.getByRole('dialog');
	await expect(dialog.getByRole('heading', { name: 'Buat deskripsi dengan AI' })).toBeVisible();
	// The title comes from the editor; an invalid one is refused before any call.
	const title = dialog.getByLabel('Judul lowongan');
	await expect(title).toHaveValue('Frontend Intern AI');
	await title.fill('Dev');
	await dialog.getByRole('button', { name: 'Buat draf' }).click();
	await expect(dialog.getByText('Judul minimal 5 karakter.')).toBeVisible();

	await title.fill('Frontend Intern AI');
	await dialog.getByLabel('Kata kunci').fill('Svelte, TypeScript, svelte');
	await dialog.getByRole('button', { name: 'Buat draf' }).click();
	const draft = dialog.getByTestId('ai-draft');
	await expect(draft).toContainText('Frontend Intern AI');
	await expect(draft).toContainText(company);
	await expect(draft.getByText('Memahami TypeScript')).toBeVisible();
	await dialog.getByRole('button', { name: 'Pakai draf ini' }).click();
	await expect(dialog).toBeHidden();
	await expect(page.getByText('Draf sudah diisi di editor.')).toBeVisible();

	const description = page.getByLabel('Deskripsi pekerjaan');
	await expect(description).toHaveValue(/Kami membuka posisi Frontend Intern AI/);
	await expect(page.getByLabel('Persyaratan')).toHaveValue(/- Memahami Svelte/);
	// The draft is editable before saving.
	await description.fill(`${await description.inputValue()}\n\nDisunting oleh pemberi kerja.`);

	// A second generation warns that it replaces the current text.
	await page.getByRole('button', { name: 'Buat dengan AI' }).click();
	await dialog.getByRole('button', { name: 'Buat draf' }).click();
	await expect(dialog.getByTestId('ai-replace-warning')).toBeVisible();
	await dialog.getByRole('button', { name: 'Ubah masukan' }).click();
	await dialog.getByRole('button', { name: 'Batal' }).click();
	await expect(description).toHaveValue(/Disunting oleh pemberi kerja\.$/);

	await page.getByRole('button', { name: 'Simpan draf' }).click();
	await expect(page.getByText('Draf lowongan dibuat')).toBeVisible();
	await expect(page).toHaveURL(/\/employer\/jobs\/[0-9a-f-]{36}$/);
});
