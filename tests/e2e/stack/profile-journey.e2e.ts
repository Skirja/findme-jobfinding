import { expect, test, type Page } from '@playwright/test';
import { submitLogin, submitRegister } from '../support/ratelimit';

const PASSWORD = 'SecurePass123!';

function uniqueEmail(tag: string): string {
	return `e2e-${tag}-${Date.now()}-${Math.floor(Math.random() * 1e6)}@example.test`;
}

/** A one-page PDF with one text line per entry and a valid cross-reference table. */
function makePdf(lines: string[]): Buffer {
	const esc = (s: string) => s.replace(/\\/g, '\\\\').replace(/\(/g, '\\(').replace(/\)/g, '\\)');
	const content = `BT /F1 12 Tf 72 760 Td 16 TL\n${lines.map((l) => `(${esc(l)}) Tj T*`).join('\n')}\nET`;
	const objs = [
		'<< /Type /Catalog /Pages 2 0 R >>',
		'<< /Type /Pages /Kids [3 0 R] /Count 1 >>',
		'<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>',
		`<< /Length ${content.length} >>\nstream\n${content}\nendstream`,
		'<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>'
	];
	let out = '%PDF-1.4\n';
	const offsets: number[] = [];
	objs.forEach((o, i) => {
		offsets.push(out.length);
		out += `${i + 1} 0 obj\n${o}\nendobj\n`;
	});
	const xref = out.length;
	out += `xref\n0 ${objs.length + 1}\n0000000000 65535 f \n`;
	for (const off of offsets) out += `${String(off).padStart(10, '0')} 00000 n \n`;
	out += `trailer\n<< /Size ${objs.length + 1} /Root 1 0 R >>\nstartxref\n${xref}\n%%EOF\n`;
	return Buffer.from(out, 'latin1');
}

async function registerSeeker(page: Page, email: string) {
	await page.goto('/register');
	await page.getByLabel(/Pencari kerja/).check();
	await page.getByLabel('Nama lengkap').fill('E2E Profil');
	await page.getByLabel('Email').fill(email);
	await page.getByLabel('Kata sandi', { exact: true }).fill(PASSWORD);
	await page.getByLabel(/17 tahun/).check();
	await page.getByLabel(/Syarat Layanan dan Kebijakan Privasi/).check();
	await submitRegister(page, () => page.getByRole('button', { name: 'Buat akun' }).click());
	// U3 (UI-12, auth-comms-04): registering ends on "Cek email kamu"; the new account is signed in.
	await page.getByRole('link', { name: 'Lanjutkan', exact: true }).click();
	await expect(page).toHaveURL(/\/seeker$/);
}

const completeness = (page: Page) => page.getByTestId('completeness');

// TC-USER-201, 203, 207, 208, 209, 212, 213: edit the profile, add a skill, upload a resume
// that is parsed in the background, and preview the profile as employers see it.
test('TC-USER-201 edit profile, add a skill, upload and parse a resume, preview', async ({
	page
}) => {
	await registerSeeker(page, uniqueEmail('profile'));
	await page.goto('/seeker/profile');
	await expect(completeness(page)).toContainText('10%');

	await page.getByLabel('Headline').fill('Mahasiswa Informatika');
	await page.getByLabel('Tentang saya').fill('Suka membangun aplikasi web.');
	await page.getByLabel('Nomor telepon').fill('0812');
	await page.getByRole('button', { name: 'Simpan' }).first().click();
	await expect(page.getByText('Gunakan format +62, contoh +628123456789.').first()).toBeVisible();
	await page.getByLabel('Nomor telepon').fill('+628123456789');
	await page.getByRole('button', { name: 'Simpan' }).first().click();
	await expect(completeness(page)).toContainText('35%');

	// Skills come from the S2 seed of the skills master.
	await page.getByLabel('Cari keahlian…').fill('JavaScript');
	await page.getByRole('button', { name: '+ JavaScript' }).click();
	await expect(page.locator('#skills').getByText('JavaScript', { exact: true })).toBeVisible();

	// Resume: presign → PUT to Garage → confirm → background parse.
	await page.getByLabel('Unggah CV').setInputFiles({
		name: 'cv-e2e.pdf',
		mimeType: 'application/pdf',
		buffer: makePdf([
			'E2E Profil',
			'e2e@example.test',
			'Skills',
			'Go, Svelte',
			'Work Experience',
			'Frontend Intern at Tokopedia, Jun 2025 - Aug 2025'
		])
	});
	const resumes = page.getByTestId('resume-list');
	await expect(resumes.getByText('cv-e2e.pdf')).toBeVisible();
	await expect(resumes.getByText('Utama')).toBeVisible();
	await expect(resumes.getByText('Sudah dibaca')).toBeVisible({ timeout: 20_000 });
	await expect(page.locator('#experiences').getByText('Frontend Intern · Tokopedia')).toBeVisible();

	// A file that is not a PDF is refused before any upload.
	await page.getByLabel('Unggah CV').setInputFiles({
		name: 'evil.pdf',
		mimeType: 'text/html',
		buffer: Buffer.from('<script>alert(1)</script>')
	});
	await expect(page.getByText('Jenis file tidak didukung.')).toBeVisible();

	await page.getByRole('link', { name: 'Lihat sebagai pemberi kerja' }).click();
	await expect(page.getByRole('heading', { name: 'E2E Profil' })).toBeVisible();
	await expect(page.getByText('+628123456789')).toHaveCount(0);
});

// TC-UI-1202: the language chosen while signed in is stored in the profile and applied after
// signing in on a browser without a choice of its own.
test('TC-UI-1202 language preference follows the profile', async ({ page, browser }) => {
	const email = uniqueEmail('lang');
	await registerSeeker(page, email);
	await page.goto('/seeker/settings');
	await page.getByRole('radio', { name: 'English' }).click();
	await expect(page).toHaveURL(/\/en\/seeker\/settings$/);
	await expect(page.getByRole('heading', { name: 'Preferences', level: 1 })).toBeVisible();

	const fresh = await browser.newContext();
	const other = await fresh.newPage();
	await other.goto('/login');
	await other.getByLabel('Email').fill(email);
	await other.getByLabel('Kata sandi').fill(PASSWORD);
	await submitLogin(other, () => other.getByRole('button', { name: 'Masuk' }).last().click());
	await expect(other).toHaveURL(/\/en\/seeker$/);
	await fresh.close();
});
