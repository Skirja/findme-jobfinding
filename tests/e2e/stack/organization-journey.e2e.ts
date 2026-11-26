import { expect, test, type Page } from '@playwright/test';
import { submitRegister } from '../support/ratelimit';

const MAILPIT = process.env.E2E_MAILPIT_URL ?? 'http://localhost:8025';
const PASSWORD = 'SecurePass123!';

function uniqueEmail(tag: string): string {
	return `e2e-${tag}-${Date.now()}-${Math.floor(Math.random() * 1e6)}@example.test`;
}

/** Polls Mailpit for the latest email to `to` and returns the path and query of its link. */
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
	const u = new URL(link);
	return u.pathname + u.search;
}

/** A tiny valid PNG (1×1). */
const PNG = Buffer.from(
	'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==',
	'base64'
);

async function register(page: Page, role: RegExp, name: string, email: string, area: string) {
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
	await expect(page).toHaveURL(new RegExp(`/${area}$`));
}

// TC-ORG-221, 222, 225, 226, 227, 228: an employer sets up a company (onboarding wizard),
// uploads a logo, requests verification and invites a recruiter by email; the recruiter
// joins through the link and the owner removes them again. The public page has no badge.
test('TC-ORG-221 company onboarding, logo, invite, accept, remove, public page', async ({
	page,
	browser
}) => {
	const company = `E2E Org ${Date.now()}`;
	await register(page, /Pemberi kerja/, 'E2E Owner', uniqueEmail('owner'), 'employer');
	await expect(page.getByTestId('organization-prompt')).toBeVisible();
	await page.getByRole('link', { name: 'Siapkan organisasi' }).click();
	await expect(page).toHaveURL(/\/employer\/organization$/);

	// Step 1: the form checks the website before anything is sent.
	await page.getByLabel('Nama', { exact: true }).fill(company);
	await page.getByLabel('Situs web').fill('tech.id');
	await page.getByRole('button', { name: 'Buat organisasi' }).click();
	await expect(page.getByText(/Isi alamat lengkap/)).toBeVisible();
	await page.getByLabel('Situs web').fill('https://example.com');
	await page.getByLabel('Industri').fill('Teknologi');
	// A number input binds a number; the form must accept it (regression from the S3 demo).
	await page.getByLabel('Jumlah karyawan').fill('25');
	await page.getByRole('button', { name: 'Buat organisasi' }).click();

	// Step 2: the logo goes presign → PUT to Garage → confirm.
	await expect(page.getByText('Langkah 2 dari 2')).toBeVisible();
	await page.getByLabel('Unggah logo').setInputFiles({
		name: 'logo.png',
		mimeType: 'image/png',
		buffer: PNG
	});
	await expect(page.getByText('Logo diperbarui.')).toBeVisible();
	await page.getByRole('button', { name: 'Selesai' }).click();

	// Verification request (FR-228): pending, never a badge before an admin verifies.
	await page.getByRole('button', { name: 'Ajukan verifikasi' }).click();
	await expect(page.locator('#verification').getByText('Sedang ditinjau')).toBeVisible();

	// Invite a recruiter (FR-226).
	const recruiterEmail = uniqueEmail('recruiter');
	await page.getByRole('button', { name: 'Undang anggota' }).click();
	await page.getByLabel('Email').fill(recruiterEmail);
	await page.getByLabel('Peran').selectOption('recruiter');
	await page.getByRole('button', { name: 'Kirim undangan' }).click();
	await expect(page.getByTestId('invitation-list').getByText(recruiterEmail)).toBeVisible();
	const invite = await linkFromMail(page, recruiterEmail, '/invitations/accept');

	// The recruiter signs up and accepts.
	const other = await browser.newContext();
	const recruiter = await other.newPage();
	await register(recruiter, /Pemberi kerja/, 'E2E Recruiter', recruiterEmail, 'employer');
	await recruiter.goto(invite);
	await recruiter.getByRole('button', { name: 'Terima undangan' }).click();
	await expect(recruiter).toHaveURL(/\/employer\/organization$/);
	await expect(recruiter.getByText('Hanya pemilik dan pengelola')).toBeVisible();
	// The link works once.
	await recruiter.goto(invite);
	await recruiter.getByRole('button', { name: 'Terima undangan' }).click();
	await expect(recruiter.getByText(/Undangan tidak valid/)).toBeVisible();

	// The owner sees and removes the member (FR-227).
	await page.reload();
	const members = page.getByTestId('member-list');
	await expect(members.getByText(recruiterEmail)).toBeVisible();
	await members
		.getByRole('listitem')
		.filter({ hasText: recruiterEmail })
		.getByRole('button', { name: 'Keluarkan' })
		.click();
	await page.getByRole('dialog').getByRole('button', { name: 'Keluarkan' }).click();
	await expect(members.getByText(recruiterEmail)).toHaveCount(0);
	await recruiter.goto('/employer/organization');
	await expect(recruiter.getByText('Siapkan perusahaan kamu')).toBeVisible();
	await other.close();

	// Public page (FR-225), anonymous, with JSON-LD and no badge while pending.
	await page.getByRole('link', { name: 'Lihat halaman publik' }).click();
	await expect(page.getByRole('heading', { name: company, level: 1 })).toBeVisible();
	await expect(page.getByText('25 karyawan')).toBeVisible();
	await expect(page.getByTestId('verified-badge')).toHaveCount(0);
	const ld = await page.locator('script[type="application/ld+json"]').textContent();
	expect(JSON.parse(ld ?? '{}')).toMatchObject({
		'@type': 'Organization',
		name: company
	});
});

// TC-ORG-225, TC-ORG-228: the seeded verified company shows its badge to anonymous visitors;
// an unknown slug shows the not-found state.
test('TC-ORG-228 verified badge on the public page', async ({ page }) => {
	await page.goto('/organizations/findme-demo-tech');
	await expect(page.getByRole('heading', { name: 'FINDME Demo Tech', level: 1 })).toBeVisible();
	await expect(page.getByTestId('verified-badge')).toHaveText(/Perusahaan terverifikasi/);
	await expect(page.getByText('Mentoring mingguan')).toBeVisible();
	await page.goto('/organizations/universitas-demo-findme');
	await expect(page.getByText('Ilmu Komputer')).toBeVisible();
	await expect(page.getByTestId('verified-badge')).toHaveCount(0);
	await page.goto('/organizations/tidak-ada-organisasi-ini');
	await expect(page.getByText('Organisasi tidak ditemukan')).toBeVisible();
});
