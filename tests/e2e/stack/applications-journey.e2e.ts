import { expect, test, type Page } from '@playwright/test';
import { submitRegister } from '../support/ratelimit';

const MAILPIT = process.env.E2E_MAILPIT_URL ?? 'http://localhost:8025';
const PASSWORD = 'SecurePass123!';

function uniqueEmail(tag: string): string {
	return `e2e-${tag}-${Date.now()}-${Math.floor(Math.random() * 1e6)}@example.test`;
}

/** A minimal one-page PDF that passes the magic-byte check. */
function makePdf(text: string): Buffer {
	const content = `BT /F1 12 Tf 72 760 Td (${text}) Tj ET`;
	const objs = [
		'<< /Type /Catalog /Pages 2 0 R >>',
		'<< /Type /Pages /Kids [3 0 R] /Count 1 >>',
		'<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>',
		`<< /Length ${content.length} >>\nstream\n${content}\nendstream`,
		'<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>'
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
	await register(page, /Pemberi kerja/, 'E2E Recruiter', uniqueEmail('apps-owner'), /\/employer$/);
	await page.goto('/employer/organization');
	await page.getByLabel('Nama', { exact: true }).fill(`E2E Apps ${Date.now()}`);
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

// TC-JOB-331, TC-JOB-333, TC-JOB-334, TC-JOB-335, TC-JOB-336, TC-JOB-337, TC-JOB-338,
// TC-JOB-341: a seeker uploads a resume and applies with a cover letter; a second apply is
// refused; the employer sees the applicant and shortlists them; the seeker sees the new
// status on the tracker and gets the status email.
test('TC-JOB-331 apply → employer shortlists → seeker tracks and is emailed', async ({
	page,
	browser
}) => {
	const word = `kolibri${Date.now() % 100000}`;
	const title = `Frontend ${word} Magang`;
	await publishJob(page, title);

	const seeker = await (await browser.newContext()).newPage();
	const seekerEmail = uniqueEmail('apps-seeker');
	await register(seeker, /Pencari kerja/, 'E2E Pelamar', seekerEmail, /\/seeker$/);
	await seeker.goto('/seeker/profile');
	await seeker.getByLabel('Unggah CV').setInputFiles({
		name: 'cv-apply.pdf',
		mimeType: 'application/pdf',
		buffer: makePdf('E2E Pelamar')
	});
	await expect(seeker.getByTestId('resume-list').getByText('cv-apply.pdf')).toBeVisible();

	await seeker.goto(`/jobs?q=${word}`);
	await seeker.getByRole('link', { name: title }).click();
	await seeker.getByTestId('apply-button').click();
	const dialog = seeker.getByTestId('apply-dialog');
	await expect(dialog.getByTestId('apply-resume-option')).toHaveCount(1);
	await dialog.getByTestId('apply-cover-letter').fill('Saya tertarik dengan posisi ini.');
	await dialog.getByTestId('apply-submit').click();
	await expect(seeker.getByTestId('applied-state')).toBeVisible();

	// FR-333: after a reload the job page still shows the application and offers no second
	// apply (the server's 409 is covered by the integration tests).
	await seeker.reload();
	await expect(seeker.getByTestId('applied-state')).toBeVisible();
	await expect(seeker.getByTestId('quick-apply-button')).toHaveCount(0);

	await seeker.goto('/seeker/applications');
	const mine = seeker.getByTestId('my-applications');
	await expect(mine.getByText(title)).toBeVisible();
	await expect(mine.getByTestId('application-status')).toHaveAttribute('data-status', 'submitted');

	// The employer shortlists the applicant (FR-336, FR-337).
	await page.goto('/employer/jobs');
	await page.getByTestId('applicants-link').first().click();
	const row = page.getByTestId('applicant-row');
	await expect(row).toHaveCount(1);
	await expect(row.getByTestId('applicant-name')).toHaveText('E2E Pelamar');
	await row.getByTestId('status-menu').click();
	await page.locator('[data-testid="status-option"][data-status="shortlisted"]').click();
	// Every status change is confirmed first: it emails the applicant (FR-338, H-08).
	await page.getByTestId('status-confirm').click();
	await expect(row.getByTestId('application-status')).toHaveAttribute('data-status', 'shortlisted');

	// The seeker sees the change on the detail timeline (FR-335) and gets an email (FR-338).
	await seeker.goto('/seeker/applications');
	await seeker.getByTestId('application-detail-link').first().click();
	await expect(seeker.getByTestId('application-status')).toHaveAttribute('data-status', 'shortlisted');
	await expect(
		seeker.locator('[data-testid="application-timeline"] [aria-current="step"]')
	).toHaveAttribute('data-status', 'shortlisted');
	await expect(seeker.getByTestId('application-cover-letter')).toContainText('Saya tertarik');
	await expect
		.poll(
			async () => {
				const search = await seeker.request.get(`${MAILPIT}/api/v1/search`, {
					params: { query: `to:"${seekerEmail}"` }
				});
				const { messages } = (await search.json()) as { messages: { Subject: string }[] };
				return (messages ?? []).some((m) => /Status lamaran/.test(m.Subject));
			},
			{ timeout: 30_000 }
		)
		.toBe(true);
});
