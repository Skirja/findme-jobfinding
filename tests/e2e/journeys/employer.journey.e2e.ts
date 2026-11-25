import { expect, test } from '@playwright/test';
import {
	applyToOpenJob,
	captureInvoice,
	createOrganization,
	login,
	newPage,
	openJobFromSearch,
	optInToTalentPool,
	publishJob,
	register,
	SEED_PASSWORD,
	setApplicantStatus,
	stamp,
	uniqueEmail,
	uploadResume,
	verifyEmail
} from './support';

// Q1 employer journey (ADR-0033), run on the desktop and the mobile project: register →
// organization → subscribe (stub provider) → post job → review applicants → status changes →
// talent pool invite → analytics → chat. The applicant is a seeker the journey registers; the
// talent pool candidate is the seeded siti@findme.local (S16 seed, opted in).

test('TC-Q1-EMPLOYER full employer journey', async ({ page, browser }) => {
	test.setTimeout(420_000);
	const tag = stamp();
	const word = `elang${tag.slice(-7)}`;
	const title = `Backend ${word} Magang`;
	const company = `E2E Q1 Employer Co ${tag}`;
	const employerEmail = uniqueEmail('employer');
	const applicantName = `Q1 Pelamar ${tag}`;

	// FR-101, FR-103: register as an employer and verify the email address.
	await register(page, 'employer', 'Q1 Pemilik Perusahaan', employerEmail);
	await verifyEmail(page, employerEmail);

	// FR-221: the company profile.
	await createOrganization(page, 'employer', company, 'Teknologi');
	await page.getByRole('button', { name: 'Selesai' }).click();

	// FR-501..FR-506: subscribe to Pro; the stub checkout returns at once and the simulated
	// provider webhook settles the invoice.
	await page.goto('/employer/billing');
	await expect(page.getByText('Organisasi kamu belum berlangganan.')).toBeVisible();
	await page
		.getByRole('listitem')
		.filter({ has: page.getByRole('heading', { name: 'Pro' }) })
		.getByRole('button', { name: 'Berlangganan' })
		.click();
	await expect(page).toHaveURL(/\/employer\/billing\/result\?invoice_id=/);
	const reference =
		(await page.getByRole('heading', { name: /^INV-/ }).textContent())?.trim() ?? '';
	expect(reference).toMatch(/^INV-\d{4}-\d{6}$/);
	await captureInvoice(page, reference, 999000);
	await expect(page.getByText('Paket Pro kini aktif.')).toBeVisible({ timeout: 20_000 });
	await page.getByRole('link', { name: 'Buka halaman tagihan' }).click();
	await expect(page.getByText('0 dari 20')).toBeVisible();

	// FR-301..FR-304: write and publish a job.
	await publishJob(page, 'employer', title, 'Bandung');

	// A seeker in the talent pool finds the job and applies.
	const seeker = await newPage(browser);
	await register(seeker, 'seeker', applicantName, uniqueEmail('employer-applicant'));
	await uploadResume(seeker, 'cv-pelamar.pdf', [applicantName, 'Skills', '- Go, PostgreSQL']);
	await optInToTalentPool(seeker);
	await openJobFromSearch(seeker, word, title);
	await applyToOpenJob(seeker, 'Saya ingin belajar membangun layanan backend.');

	// FR-336, FR-340: the pipeline lists the applicant; the profile opens from it.
	await page.goto('/employer/jobs');
	await page.getByTestId('applicants-link').first().click();
	const row = page.getByTestId('applicant-row').filter({ hasText: applicantName });
	await expect(row).toHaveCount(1);
	await expect(row.getByTestId('application-status')).toHaveAttribute('data-status', 'submitted');
	const pipeline = page.url();
	await row.getByTestId('applicant-name').click();
	await expect(page.getByRole('heading', { name: applicantName })).toBeVisible();
	await page.goto(pipeline);

	// FR-337, FR-338: move the application forward to an interview, and the seeker sees it.
	await setApplicantStatus(page, applicantName, 'reviewed');
	await setApplicantStatus(page, applicantName, 'interview');
	await seeker.goto('/seeker/applications');
	await expect(
		seeker.getByTestId('my-applications').getByTestId('application-status')
	).toHaveAttribute('data-status', 'interview');

	// FR-401: chat with the applicant from the pipeline.
	const text = `Jadwal wawancara ${tag}`;
	await page
		.getByRole('row', { name: new RegExp(applicantName) })
		.getByTestId('start-chat')
		.click();
	await expect(page).toHaveURL(/\/messages\/[0-9a-f-]{36}$/);
	const conversation = new URL(page.url()).pathname;
	await page.getByLabel('Tulis pesan').fill(text);
	await page.getByRole('button', { name: 'Kirim' }).click();
	await seeker.goto(conversation);
	await expect(seeker.getByTestId('chat-message').filter({ hasText: text })).toBeVisible();
	await seeker.getByLabel('Tulis pesan').fill('Siap, terima kasih.');
	// U4 (auth-comms-08): on a coarse pointer (journeys-mobile) Enter adds a new line; Kirim sends.
	await seeker.getByRole('button', { name: 'Kirim' }).click();
	await expect(
		page.getByTestId('chat-message').filter({ hasText: 'Siap, terima kasih.' })
	).toBeVisible({
		timeout: 15_000
	});

	// FR-337: the offer is final and asks for confirmation.
	await page.goto(pipeline);
	await setApplicantStatus(page, applicantName, 'offered');

	// FR-361, FR-362: the Pro plan opens the talent pool; invite a seeded candidate to the job.
	await page.goto('/employer/talent');
	await page.getByTestId('talent-q').fill('Siti Rahma');
	const cards = page.getByTestId('talent-candidate');
	await expect(async () => {
		await page.getByTestId('talent-apply').click();
		await expect(cards).toHaveCount(1, { timeout: 3_000 });
	}).toPass({ timeout: 30_000 });
	await cards.first().getByTestId('talent-invite').click();
	const dialog = page.getByTestId('invite-dialog');
	await dialog.getByTestId('invite-job').selectOption({ label: title });
	await dialog.getByTestId('invite-message').fill('Profilmu cocok untuk tim backend kami.');
	await dialog.getByTestId('invite-submit').click();
	await expect(page.getByText('Undangan untuk Siti Rahma terkirim.')).toBeVisible();
	const siti = await newPage(browser);
	await login(siti, 'siti@findme.local', SEED_PASSWORD, /\/seeker/);
	await expect(siti.getByTestId('invitation').filter({ hasText: title })).toBeVisible({
		timeout: 15_000
	});

	// FR-339: analytics count the job and the application.
	await page.goto('/employer/analytics');
	const totals = page.getByTestId('analytics-totals');
	await expect(totals).toBeVisible({ timeout: 15_000 });
	await expect(totals.locator('dd').nth(0)).toHaveText('1');
	await expect(totals.locator('dd').nth(1)).toHaveText('1');
	await expect(totals.locator('dd').nth(2)).toHaveText('1');
	await expect(page.getByTestId('analytics-listing-row').filter({ hasText: title })).toHaveCount(1);

	await seeker.context().close();
	await siti.context().close();
});
