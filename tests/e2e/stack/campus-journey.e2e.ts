import { expect, test, type Page } from '@playwright/test';
import { submitRegister } from '../support/ratelimit';

const PASSWORD = 'SecurePass123!';
const PNG = Buffer.from(
	'89504e470d0a1a0a0000000d4948445200000001000000010806000000' +
		'1f15c4890000000d49444154789c6360000002000154a24f5d0000000049454e44ae426082',
	'hex'
);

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

async function searchTitles(page: Page, word: string): Promise<string> {
	await page.goto(`/jobs?q=${word}`);
	await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
	await page.waitForLoadState('networkidle');
	return (await page.locator('main').innerText()) ?? '';
}

// TC-CAMPUS-801, TC-CAMPUS-802, TC-CAMPUS-803, TC-CAMPUS-804: a campus posts a campus-only
// internship; a seeker asks the campus to verify them with a student ID card; the campus
// verifies from its queue; the student then carries the Verified Student badge and sees and
// opens the campus-only job, which anonymous visitors never see.
test('TC-CAMPUS-803 affiliation → verification → campus-only job', async ({ browser }) => {
	const word = `kampus${Date.now() % 100000}`;
	const title = `Asisten Lab ${word}`;
	const campusName = `Universitas E2E ${Date.now()}`;

	// The campus creates its organization and a campus-only job.
	const campus = await (await browser.newContext()).newPage();
	await register(campus, /^Kampus/, 'E2E Staf Kampus', uniqueEmail('campus'), /\/campus$/);
	await campus.goto('/campus/organization');
	await campus.getByLabel('Nama', { exact: true }).fill(campusName);
	await campus.getByRole('button', { name: 'Buat organisasi' }).click();
	await expect(campus.getByText('Langkah 2 dari 2')).toBeVisible();
	await campus.goto('/campus/jobs/new');
	await expect(campus.getByTestId('job-audience')).toContainText(campusName);
	await campus.getByLabel('Judul lowongan').fill(title);
	await campus
		.getByLabel('Deskripsi pekerjaan')
		.fill('Membantu praktikum di laboratorium komputer kampus setiap minggu.\n- Jaringan');
	await campus.getByRole('button', { name: 'Simpan draf' }).click();
	await expect(campus.getByText('Draf lowongan dibuat')).toBeVisible();
	await campus.getByRole('button', { name: 'Terbitkan', exact: true }).click();
	await campus.getByRole('dialog').getByRole('button', { name: 'Terbitkan sekarang' }).click();
	await expect(campus.getByText('sudah terbit')).toBeVisible();

	// Anonymous visitors do not see it.
	const anon = await (await browser.newContext()).newPage();
	expect(await searchTitles(anon, word)).not.toContain(title);

	// The seeker requests the affiliation with evidence.
	const seeker = await (await browser.newContext()).newPage();
	await register(seeker, /Pencari kerja/, 'Sari Mahasiswa', uniqueEmail('student'), /\/seeker$/);
	expect(await searchTitles(seeker, word)).not.toContain(title);
	await seeker.goto('/seeker/campus');
	await seeker.getByPlaceholder('Cari kampus berdasarkan nama').fill(campusName);
	await seeker.getByRole('button', { name: campusName }).click();
	await seeker.getByLabel('Nomor Induk Mahasiswa (NIM)').fill('2306123456');
	await seeker.getByLabel('KTM atau bukti lain').setInputFiles({
		name: 'ktm.png',
		mimeType: 'image/png',
		buffer: PNG
	});
	await seeker.getByRole('button', { name: 'Kirim permintaan' }).click();
	await expect(seeker.getByText('Permintaan terkirim')).toBeVisible();
	await expect(seeker.getByTestId('my-affiliation')).toContainText('Menunggu');
	// The form is ready for another request.
	await expect(seeker.getByLabel('Nomor Induk Mahasiswa (NIM)')).toHaveValue('');
	await expect(seeker.getByPlaceholder('Cari kampus berdasarkan nama')).toBeVisible();

	// The campus verifies it from the queue.
	await campus.goto('/campus');
	await expect(campus.getByTestId('count-pending')).toHaveText('1');
	await campus.goto('/campus/students');
	const row = campus.getByTestId('campus-student').filter({ hasText: 'Sari Mahasiswa' });
	await expect(row).toContainText('2306123456');
	await row.getByRole('button', { name: 'Verifikasi' }).click();
	await campus.getByRole('dialog').getByRole('button', { name: 'Verifikasi' }).click();
	await expect(campus.getByText('Sari Mahasiswa terverifikasi.')).toBeVisible();

	// The student has the badge and sees the job.
	await seeker.goto('/seeker/campus');
	await expect(seeker.getByTestId('verified-student-badge')).toContainText(campusName);
	await seeker.goto('/seeker/profile');
	await expect(seeker.getByTestId('verified-student-badge')).toBeVisible();
	expect(await searchTitles(seeker, word)).toContain(title);
	await seeker.getByRole('link', { name: title }).first().click();
	await expect(seeker.getByTestId('campus-only-badge')).toBeVisible();

	// Still hidden from anonymous visitors.
	expect(await searchTitles(anon, word)).not.toContain(title);
});
