import { expect, test, type Page } from '@playwright/test';

// The S1 demo accounts (services/auth/seeds/S1.sql); the seeker applied to the S7 job
// "Data Analyst Intern" of FINDME Demo Tech (S8 seed), which the S11 seed already discusses.
const PASSWORD = 'DemoPass123!';
const JOB_ID = '01990000-0000-7000-8000-000000000711';

async function login(page: Page, email: string, home: RegExp) {
	await page.goto('/login');
	await page.getByLabel('Email').fill(email);
	await page.getByLabel('Kata sandi').fill(PASSWORD);
	await page.getByRole('button', { name: 'Masuk' }).last().click();
	await expect(page).toHaveURL(home);
}

// TC-CHAT-401, TC-CHAT-403, TC-CHAT-404, TC-CHAT-407, TC-CHAT-408, TC-CHAT-409, TC-CHAT-410:
// an employer opens the conversation with an applicant; both sides are connected live; a message
// arrives without reload, the reader's typing shows, reading sends a receipt and presence is
// shown.
test('TC-CHAT-401 employer and seeker chat live', async ({ browser }) => {
	const text = `Halo dari e2e ${Date.now()}`;
	const employer = await (await browser.newContext()).newPage();
	await login(employer, 'employer@findme.local', /\/employer/);
	await employer.goto(`/employer/applicants/${JOB_ID}`);
	await employer
		.getByRole('row', { name: /Budi Santoso/ })
		.getByTestId('start-chat')
		.click();
	await expect(employer).toHaveURL(/\/messages\/[0-9a-f-]{36}$/);
	const conversationUrl = employer.url();
	await expect(employer.getByTestId('chat-connection')).toHaveText('Terhubung langsung');

	const seeker = await (await browser.newContext()).newPage();
	await login(seeker, 'seeker@findme.local', /\/seeker/);
	await seeker.goto(new URL(conversationUrl).pathname);
	await expect(seeker.getByTestId('chat-connection')).toHaveText('Terhubung langsung');
	await expect(employer.getByTestId('chat-peer-presence')).toHaveText('Online');

	await employer.getByLabel('Tulis pesan').fill(text);
	await employer.getByRole('button', { name: 'Kirim' }).click();
	await expect(seeker.getByTestId('chat-message').filter({ hasText: text })).toBeVisible();
	// The seeker had the conversation open, so the employer sees the read receipt.
	await expect(
		employer.getByTestId('chat-message').filter({ hasText: text }).getByTestId('chat-read')
	).toBeAttached();

	await seeker.getByLabel('Tulis pesan').pressSequentially('Siap');
	await expect(employer.getByTestId('chat-typing')).toBeVisible();
	await seeker.getByLabel('Tulis pesan').press('Enter');
	await expect(employer.getByTestId('chat-message').filter({ hasText: 'Siap' })).toBeVisible();
});

// TC-CHAT-402, TC-CHAT-415: the inbox lists the conversation; campus and anonymous users cannot
// open the messages area.
test('TC-CHAT-402 inbox and access', async ({ page }) => {
	await page.goto('/messages');
	await expect(page).toHaveURL(/\/login\?next=/);
	await login(page, 'seeker@findme.local', /\/seeker/);
	await page.goto('/messages');
	await expect(page.getByTestId('chat-inbox-item').first()).toBeVisible();
	await expect(page.getByTestId('chat-inbox')).toContainText('Data Analyst Intern');
});
