import { expect, test } from '@playwright/test';
import {
	applyToOpenJob,
	createOrganization,
	newPage,
	PNG,
	publishJob,
	register,
	stamp,
	uniqueEmail,
	uploadResume
} from './support';

// Q1 campus journey (ADR-0033), run on the desktop and the mobile project: organization →
// verify students → campus-only internship → statistics. The student is a seeker the journey
// registers; everything is unique to the run.

test('TC-Q1-CAMPUS full campus journey', async ({ page, browser }) => {
	test.setTimeout(300_000);
	const tag = stamp();
	const word = `kampus${tag.slice(-7)}`;
	const title = `Asisten Lab ${word}`;
	const campusName = `Universitas Q1 Kampus ${tag}`;
	const student = `Q1 Mahasiswa ${tag}`;
	const nim = tag.slice(-10);

	// FR-221: the campus organization.
	await register(page, 'campus', 'Q1 Staf Kampus', uniqueEmail('campus'));
	await createOrganization(page, 'campus', campusName);
	await page.getByRole('button', { name: 'Selesai' }).click();
	await page.goto('/campus');
	await expect(page.getByText('Belum ada mahasiswa terverifikasi')).toBeVisible({
		timeout: 15_000
	});

	// FR-803: a campus-only internship for its own students.
	await publishJob(page, 'campus', title);

	// FR-801: a student asks for verification with evidence.
	const seeker = await newPage(browser);
	await register(seeker, 'seeker', student, uniqueEmail('campus-student'));
	await uploadResume(seeker, 'cv-mahasiswa.pdf', [student, 'Skills', '- Python, SQL']);
	await seeker.goto('/seeker/campus');
	await seeker.getByPlaceholder('Cari kampus berdasarkan nama').fill(campusName);
	await seeker.getByRole('button', { name: campusName }).click();
	await seeker.getByLabel('Nomor Induk Mahasiswa (NIM)').fill(nim);
	await seeker.getByLabel('KTM atau bukti lain').setInputFiles({
		name: 'ktm.png',
		mimeType: 'image/png',
		buffer: PNG
	});
	await seeker.getByRole('button', { name: 'Kirim permintaan' }).click();
	await expect(seeker.getByText('Permintaan terkirim')).toBeVisible();

	// The campus-only job is not public, also not to the student before verification.
	await seeker.goto(`/jobs?q=${word}`);
	await expect(seeker.getByRole('heading', { level: 1 })).toBeVisible();
	await seeker.waitForLoadState('networkidle');
	await expect(seeker.getByRole('link', { name: title })).toHaveCount(0);

	// FR-802: the campus verifies the student from its queue.
	await page.goto('/campus');
	await expect(page.getByTestId('count-pending')).toHaveText('1');
	await page.goto('/campus/students');
	const row = page.getByTestId('campus-student').filter({ hasText: student });
	await expect(row).toContainText(nim);
	await row.getByRole('button', { name: 'Verifikasi' }).click();
	await page.getByRole('dialog').getByRole('button', { name: 'Verifikasi' }).click();
	await expect(page.getByText(`${student} terverifikasi.`)).toBeVisible();

	// FR-803, FR-804: the verified student has the badge, sees the job and applies.
	await seeker.goto('/seeker/campus');
	await expect(seeker.getByTestId('verified-student-badge')).toContainText(campusName);
	await expect(async () => {
		await seeker.goto(`/jobs?q=${word}`);
		await expect(seeker.getByRole('link', { name: title }).first()).toBeVisible({
			timeout: 3_000
		});
	}).toPass({ timeout: 30_000 });
	await seeker.getByRole('link', { name: title }).first().click();
	await expect(seeker.getByTestId('campus-only-badge')).toBeVisible();
	await applyToOpenJob(seeker, 'Saya mahasiswa aktif dan ingin membantu praktikum.');

	// The campus reviews the applicant of its job.
	await page.goto('/campus/jobs');
	await page.getByTestId('applicants-link').first().click();
	await expect(page.getByTestId('applicant-row').filter({ hasText: student })).toHaveCount(1);

	// FR-805: the statistics count the verified student who applied.
	await page.goto('/campus');
	await expect(page.getByTestId('count-verified')).toHaveText('1');
	const stats = page.getByTestId('campus-stats');
	await expect(stats).toBeVisible({ timeout: 15_000 });
	await expect(stats.locator('dd').nth(0)).toHaveText('1');
	await expect(stats.locator('dd').nth(1)).toHaveText('1');
	await expect(page.getByText('1 lowongan aktif untuk mahasiswamu.')).toBeVisible();

	await seeker.context().close();
});
