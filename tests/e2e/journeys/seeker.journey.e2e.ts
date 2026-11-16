import { expect, test, type Page } from '@playwright/test';
import {
	applyToOpenJob,
	createOrganization,
	newPage,
	openJobFromSearch,
	PNG,
	publishJob,
	register,
	setApplicantStatus,
	stamp,
	startTrial,
	uniqueEmail,
	uploadResume,
	verifyEmail
} from './support';

// Q1 seeker journey (ADR-0033), run on the desktop and the mobile project: register → verify →
// profile + resume → search → apply → track status → chat → notifications → ATS analysis →
// career guide → assessment → badge → campus affiliation. The employer and the campus the
// seeker meets are created by the journey; the stack runs the stub AI provider, whose
// assessment answer for question n of attempt a is option (a + n) % 4 (`llm.StubCorrectIndex`).

/** Answers all ten questions of the open assessment attempt with the stub's correct option. */
async function answerCorrectly(page: Page) {
	const questions = page.getByTestId('assess-question');
	await expect(questions).toHaveCount(10, { timeout: 30_000 });
	for (let i = 0; i < 10; i++) {
		const q = questions.nth(i);
		const text = await q.locator('legend').innerText();
		const match = /Percobaan (\d+), soal (\d+)/.exec(text);
		expect(match, `stub question text: ${text}`).not.toBeNull();
		await q
			.getByTestId('assess-option')
			.nth((Number(match?.[1]) + Number(match?.[2])) % 4)
			.click();
	}
}

test('TC-Q1-SEEKER full seeker journey', async ({ page, browser }) => {
	test.setTimeout(420_000);
	const tag = stamp();
	const word = `jalak${tag.slice(-7)}`;
	const title = `Frontend ${word} Magang`;
	const company = `E2E Q1 Seeker Co ${tag}`;
	const campusName = `Universitas Q1 ${tag}`;
	const seekerName = `Q1 Pencari ${tag}`;
	const seekerEmail = uniqueEmail('seeker');

	// The other side of the journey: a company with a published job and a campus.
	const employer = await newPage(browser);
	await register(employer, 'employer', 'Q1 Rekruter', uniqueEmail('seeker-employer'));
	await createOrganization(employer, 'employer', company);
	await startTrial(employer);
	await publishJob(employer, 'employer', title, 'Jakarta');
	const campus = await newPage(browser);
	await register(campus, 'campus', 'Q1 Staf Kampus', uniqueEmail('seeker-campus'));
	await createOrganization(campus, 'campus', campusName);

	// FR-101, FR-103: register and verify the email address.
	await register(page, 'seeker', seekerName, seekerEmail);
	await verifyEmail(page, seekerEmail);

	// FR-201, FR-203, FR-207: profile, a skill from the master list and a parsed resume.
	await page.goto('/seeker/profile');
	await page.getByLabel('Headline').fill('Mahasiswa Informatika');
	await page.getByLabel('Tentang saya').fill('Suka membangun aplikasi web yang mudah diakses.');
	await page.getByRole('button', { name: 'Simpan' }).first().click();
	await expect(page.getByText('Perubahan tersimpan.').first()).toBeVisible();
	await page.getByLabel('Cari keahlian…').fill('JavaScript');
	await page.getByRole('button', { name: '+ JavaScript' }).click();
	await expect(page.locator('#skills').getByText('JavaScript', { exact: true })).toBeVisible();
	await uploadResume(page, 'cv-q1.pdf', [
		seekerName,
		'Summary',
		'Frontend developer building accessible apps with Svelte and TypeScript.',
		'Experience',
		'- Frontend Intern at Tokopedia, Jun 2025 - Aug 2025',
		'Skills',
		'- JavaScript, TypeScript, Svelte, HTML, CSS, Git'
	]);
	await expect(page.getByTestId('resume-list').getByText('Sudah dibaca')).toBeVisible({
		timeout: 30_000
	});

	// FR-312, FR-331: search, open the job and apply with a cover letter.
	await openJobFromSearch(page, word, title);
	await applyToOpenJob(page, 'Saya tertarik membangun antarmuka bersama tim ini.');

	// FR-335: the tracker shows the application.
	await page.goto('/seeker/applications');
	const mine = page.getByTestId('my-applications');
	await expect(mine.getByText(title)).toBeVisible();
	await expect(mine.getByTestId('application-status')).toHaveAttribute('data-status', 'submitted');

	// FR-336, FR-337: the employer shortlists the applicant and opens a conversation.
	await employer.goto('/employer/jobs');
	await employer.getByTestId('applicants-link').first().click();
	await expect(employer.getByTestId('applicant-row')).toHaveCount(1);
	await setApplicantStatus(employer, seekerName, 'shortlisted');
	const hello = `Halo ${seekerName}, kapan bisa wawancara?`;
	await employer
		.getByRole('row', { name: new RegExp(seekerName) })
		.getByTestId('start-chat')
		.click();
	await expect(employer).toHaveURL(/\/messages\/[0-9a-f-]{36}$/);
	await employer.getByLabel('Tulis pesan').fill(hello);
	await employer.getByRole('button', { name: 'Kirim' }).click();
	await expect(employer.getByTestId('chat-message').filter({ hasText: hello })).toBeVisible();

	// FR-335: the seeker tracks the new status on the timeline.
	await page.goto('/seeker/applications');
	await page.getByTestId('application-detail-link').first().click();
	await expect(page.getByTestId('application-status')).toHaveAttribute(
		'data-status',
		'shortlisted'
	);
	await expect(
		page.locator('[data-testid="application-timeline"] [aria-current="step"]')
	).toHaveAttribute('data-status', 'shortlisted');

	// FR-401, FR-402: the conversation is in the inbox and the seeker replies.
	await page.goto('/messages');
	await page.getByTestId('chat-inbox-item').filter({ hasText: title }).click();
	await expect(page.getByTestId('chat-message').filter({ hasText: hello })).toBeVisible();
	await page.getByLabel('Tulis pesan').fill('Besok pagi bisa, terima kasih.');
	await page.getByRole('button', { name: 'Kirim' }).click();
	await expect(
		employer.getByTestId('chat-message').filter({ hasText: 'Besok pagi bisa' })
	).toBeVisible({ timeout: 15_000 });

	// FR-901, FR-902: the welcome and the status change are in the notification center.
	await page.goto('/notifications');
	await expect(async () => {
		await page.reload();
		await expect(
			page.getByTestId('notification-item').filter({ hasText: 'Status lamaran diperbarui' })
		).toHaveCount(1, { timeout: 3_000 });
	}).toPass({ timeout: 45_000 });
	await expect(
		page.getByTestId('notification-item').filter({ hasText: 'Selamat datang di FINDME' })
	).toHaveCount(1);
	await expect(page.getByTestId('notification-bell')).toHaveAttribute(
		'aria-label',
		/Notifikasi, \d+ belum dibaca/
	);

	// FR-611..FR-616: ATS analysis of the uploaded resume.
	await page.goto('/seeker/ai/resume');
	await expect(page.getByTestId('analyze-resume')).toHaveValue(/[0-9a-f-]{36}/);
	await page.getByTestId('analyze-submit').click();
	await expect(page.getByTestId('analysis-result')).toBeVisible({ timeout: 45_000 });
	await expect(page.getByTestId('ats-score')).toHaveText(/^\d{1,3}$/);
	await expect(page.getByTestId('analysis-file')).toContainText('cv-q1.pdf');

	// FR-621..FR-625: a career guide toward a target role.
	await page.goto('/seeker/ai/career');
	const role = page.getByTestId('career-role-input');
	await expect(async () => {
		await role.fill('Frontend Developer');
		await page.waitForTimeout(300);
		await expect(role).toHaveValue('Frontend Developer');
	}).toPass({ timeout: 10_000 });
	await page.getByTestId('career-submit').click();
	await expect(page.getByTestId('career-role')).toHaveText('Menuju Frontend Developer', {
		timeout: 45_000
	});
	await expect(page.getByTestId('career-steps').locator('> li')).not.toHaveCount(0);

	// FR-631..FR-637: pass the JavaScript assessment and earn the badge.
	await page.goto('/seeker/assessments');
	const card = page.getByTestId('assess-card').filter({ hasText: 'JavaScript' });
	await expect(card).toBeVisible({ timeout: 30_000 });
	await card.getByTestId('assess-open').click();
	await page.getByTestId('assess-start').click();
	await answerCorrectly(page);
	await page.getByTestId('assess-submit').click();
	await expect(page.getByTestId('assess-result')).toHaveAttribute('data-passed', 'true');
	await expect(page.getByTestId('assess-result-score')).toHaveText('Skor 100');
	await page.getByTestId('assess-view-badges').click();
	await expect(page).toHaveURL(/\/seeker\/profile/);
	const badge = page.locator('#badges').getByTestId('skill-badge');
	await expect(badge.getByTestId('skill-badge-name')).toHaveText('JavaScript');

	// FR-801: ask the campus to confirm the affiliation with a student ID card.
	await page.goto('/seeker/campus');
	await page.getByPlaceholder('Cari kampus berdasarkan nama').fill(campusName);
	await page.getByRole('button', { name: campusName }).click();
	await page.getByLabel('Nomor Induk Mahasiswa (NIM)').fill(tag.slice(-10));
	await page.getByLabel('KTM atau bukti lain').setInputFiles({
		name: 'ktm.png',
		mimeType: 'image/png',
		buffer: PNG
	});
	await page.getByRole('button', { name: 'Kirim permintaan' }).click();
	await expect(page.getByText('Permintaan terkirim')).toBeVisible();
	await expect(page.getByTestId('my-affiliation').filter({ hasText: campusName })).toContainText(
		'Menunggu'
	);

	// The campus sees the request in its queue.
	await campus.goto('/campus/students');
	await expect(campus.getByTestId('campus-student').filter({ hasText: seekerName })).toContainText(
		tag.slice(-10)
	);

	await employer.context().close();
	await campus.context().close();
});
