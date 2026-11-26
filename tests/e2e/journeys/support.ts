import { expect, type Browser, type Page } from '@playwright/test';
import { submitLogin, submitRegister } from '../support/ratelimit';

export { submitThroughRateLimit } from '../support/ratelimit';

// Shared steps of the Q1 role journeys (ADR-0033). The journeys run against the docker stack
// (`pnpm dev:docker`) with the dev seeds; every account, organization and job they act on is
// created here with a unique name, so a run never depends on what an earlier run left behind.

export const MAILPIT = process.env.E2E_MAILPIT_URL ?? 'http://localhost:8025';
export const PASSWORD = 'SecurePass123!';
export const SEED_PASSWORD = 'DemoPass123!';
export const ADMIN = 'admin@findme.local';
/** The stub payment provider's dev callback token (ADR-0015). */
export const CALLBACK_TOKEN = process.env.E2E_XENDIT_CALLBACK_TOKEN ?? 'dev-xendit-callback-token';

/** A tag unique to this run and worker, used in names, emails and search words. */
export function stamp(): string {
	return `${Date.now()}${Math.floor(Math.random() * 1000)}`;
}

export function uniqueEmail(tag: string): string {
	return `e2e-q1-${tag}-${stamp()}@example.test`;
}

export type Role = 'seeker' | 'employer' | 'campus';

const ROLE_LABEL: Record<Role, RegExp> = {
	seeker: /Pencari kerja/,
	employer: /Pemberi kerja/,
	campus: /^Kampus/
};

/** Registers through the form and lands on the role's dashboard. */
export async function register(page: Page, role: Role, name: string, email: string) {
	await page.goto('/register');
	await page.getByLabel(ROLE_LABEL[role]).check();
	await page.getByLabel('Nama lengkap').fill(name);
	await page.getByLabel('Email').fill(email);
	await page.getByLabel('Kata sandi', { exact: true }).fill(PASSWORD);
	await page.getByLabel(/17 tahun/).check();
	await page.getByLabel(/Syarat Layanan dan Kebijakan Privasi/).check();
	const res = await submitRegister(page, () =>
		page.getByRole('button', { name: 'Buat akun' }).click()
	);
	expect(res.status()).toBe(201);
	// U3 (UI-12, auth-comms-04): registering ends on "Cek email kamu"; the new account is signed in.
	await page.getByRole('link', { name: 'Lanjutkan', exact: true }).click();
	await expect(page).toHaveURL(new RegExp(`/${role}$`));
}

/** Signs in through the form and lands on `home`. */
export async function login(page: Page, email: string, password: string, home: RegExp) {
	await page.goto('/login');
	await page.getByLabel('Email').fill(email);
	await page.getByLabel('Kata sandi').fill(password);
	const res = await submitLogin(page, () =>
		page.getByRole('button', { name: 'Masuk' }).last().click()
	);
	expect(res.status()).toBe(200);
	await expect(page).toHaveURL(home);
}

/**
 * A page in a fresh browser context (its own cookies). The test runner applies the project's
 * `use` options (base URL, device and viewport) to contexts made from the `browser` fixture.
 */
export async function newPage(browser: Browser): Promise<Page> {
	return (await browser.newContext()).newPage();
}

/** Polls Mailpit for the newest email to `to` and returns its first link with `path?token=`. */
export async function linkFromMail(page: Page, to: string, path: string): Promise<string> {
	let link = '';
	await expect
		.poll(
			async () => {
				const search = await page.request.get(`${MAILPIT}/api/v1/search`, {
					params: { query: `to:"${to}"` }
				});
				const { messages } = (await search.json()) as { messages: { ID: string }[] };
				if (!messages?.length) return '';
				const msg = await page.request.get(`${MAILPIT}/api/v1/message/${messages[0].ID}`);
				const { Text } = (await msg.json()) as { Text: string };
				link = Text.match(new RegExp(`https?://\\S*${path}\\?token=[\\w-]+`))?.[0] ?? '';
				return link;
			},
			{ timeout: 30_000 }
		)
		.not.toBe('');
	return link;
}

/** Polls Mailpit until an email to `to` with a subject matching `subject` arrived. */
export async function expectMail(page: Page, to: string, subject: RegExp) {
	await expect
		.poll(
			async () => {
				const search = await page.request.get(`${MAILPIT}/api/v1/search`, {
					params: { query: `to:"${to}"` }
				});
				const { messages } = (await search.json()) as { messages: { Subject: string }[] };
				return (messages ?? []).some((m) => subject.test(m.Subject));
			},
			{ timeout: 30_000 }
		)
		.toBe(true);
}

/** Opens the emailed verification link and sees the confirmation. */
export async function verifyEmail(page: Page, email: string) {
	const link = new URL(await linkFromMail(page, email, '/verify-email'));
	await page.goto(link.pathname + link.search);
	await expect(page.getByRole('heading', { name: 'Email terverifikasi' })).toBeVisible();
}

/** A one-page PDF with one text line per entry and a valid cross-reference table. */
export function makePdf(lines: string[]): Buffer {
	const esc = (s: string) => s.replace(/\\/g, '\\\\').replace(/\(/g, '\\(').replace(/\)/g, '\\)');
	const content = `BT /F1 10 Tf 40 780 Td 12 TL\n${lines.map((l) => `(${esc(l)}) Tj T*`).join('\n')}\nET`;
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

/** A 1×1 PNG (student ID card evidence). */
export const PNG = Buffer.from(
	'89504e470d0a1a0a0000000d4948445200000001000000010806000000' +
		'1f15c4890000000d49444154789c6360000002000154a24f5d0000000049454e44ae426082',
	'hex'
);

/** Uploads a resume from the profile page and waits until it is listed. */
export async function uploadResume(page: Page, name: string, lines: string[]) {
	await page.goto('/seeker/profile');
	await page.getByLabel('Unggah CV').setInputFiles({
		name,
		mimeType: 'application/pdf',
		buffer: makePdf(lines)
	});
	await expect(page.getByTestId('resume-list').getByText(name)).toBeVisible({ timeout: 20_000 });
}

/** Creates the caller's organization (company or campus) through the wizard. */
export async function createOrganization(
	page: Page,
	area: 'employer' | 'campus',
	name: string,
	industry?: string
) {
	await page.goto(`/${area}/organization`);
	await page.getByLabel('Nama', { exact: true }).fill(name);
	if (industry) await page.getByLabel('Industri').fill(industry);
	await page.getByRole('button', { name: 'Buat organisasi' }).click();
	await expect(page.getByText('Langkah 2 dari 2')).toBeVisible();
}

/** Starts the Starter free trial of the caller's company. */
export async function startTrial(page: Page) {
	await page.goto('/employer/billing');
	await page
		.getByRole('listitem')
		.filter({ has: page.getByRole('heading', { name: 'Starter' }) })
		.getByRole('button', { name: 'Coba gratis 14 hari' })
		.click();
	await page.getByRole('button', { name: 'Mulai uji coba' }).click();
	await expect(page.getByText('Uji coba Starter dimulai.')).toBeVisible();
}

/** Plays the payment provider: posts the capture webhook of an invoice (stub provider). */
export async function captureInvoice(page: Page, reference: string, amount: number) {
	const res = await page.request.post('/webhooks/xendit', {
		headers: { 'x-callback-token': CALLBACK_TOKEN, 'webhook-id': `e2e-q1-${reference}` },
		data: {
			event: 'payment.capture',
			created: new Date().toISOString(),
			data: {
				payment_id: `py-${reference}`,
				payment_request_id: `pr-stub-${reference}`,
				reference_id: reference,
				request_amount: amount,
				currency: 'IDR',
				status: 'SUCCEEDED',
				channel_code: 'QRIS'
			}
		}
	});
	expect(res.status()).toBe(200);
}

/** Writes a job draft in the editor of `area` and publishes it; returns the job's path. */
export async function publishJob(
	page: Page,
	area: 'employer' | 'campus',
	title: string,
	city?: string
): Promise<string> {
	await page.goto(`/${area}/jobs/new`);
	await page.getByLabel('Judul lowongan').fill(title);
	await page
		.getByLabel('Deskripsi pekerjaan')
		.fill('Membangun antarmuka web bersama tim produk setiap minggu.\n- Svelte\n- TypeScript');
	if (city) await page.getByLabel('Kota').fill(city);
	await page.getByRole('button', { name: 'Simpan draf' }).click();
	await expect(page.getByText('Draf lowongan dibuat')).toBeVisible();
	await page.getByRole('button', { name: 'Terbitkan', exact: true }).click();
	await page.getByRole('dialog').getByRole('button', { name: 'Terbitkan sekarang' }).click();
	await expect(page.getByText('sudah terbit')).toBeVisible();
	return new URL(page.url()).pathname;
}

/** Searches the public listing for `word` and opens the job titled `title`. */
export async function openJobFromSearch(page: Page, word: string, title: string) {
	await page.goto(`/jobs?q=${word}`);
	await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
	await expect(async () => {
		await page.reload();
		await expect(page.getByRole('link', { name: title }).first()).toBeVisible({ timeout: 3_000 });
	}).toPass({ timeout: 30_000 });
	await page.getByRole('link', { name: title }).first().click();
	await expect(page.getByRole('heading', { level: 1, name: title })).toBeVisible();
}

/**
 * Waits until the public search page has rendered its answer: the result count is shown once
 * the search request has returned, whether it found jobs or not. A check that a job is absent
 * must come after this, or it passes while the results are still loading.
 */
export async function expectSearchSettled(page: Page) {
	await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
	await expect(
		page.getByRole('region', { name: 'Hasil pencarian' }).getByText(/^\d+ lowongan$/)
	).toBeVisible();
}

/** Applies to the open job page with the primary resume and a cover letter. */
export async function applyToOpenJob(page: Page, coverLetter: string) {
	await page.getByTestId('apply-button').click();
	const dialog = page.getByTestId('apply-dialog');
	await expect(dialog.getByTestId('apply-resume-option')).toHaveCount(1);
	await dialog.getByTestId('apply-cover-letter').fill(coverLetter);
	await dialog.getByTestId('apply-submit').click();
	await expect(page.getByTestId('applied-state')).toBeVisible();
}

/** Opts the signed-in seeker in to the talent pool from the job preferences. */
export async function optInToTalentPool(page: Page) {
	await page.goto('/seeker/settings');
	const optIn = page.getByTestId('pref-talent-pool');
	await optIn.click();
	await expect(optIn).toBeChecked();
	await page.locator('form').filter({ has: optIn }).getByRole('button', { name: 'Simpan' }).click();
	await expect(page.getByText('Perubahan tersimpan.')).toBeVisible();
}

/**
 * Sets the status of the applicant named `name` from the job's pipeline page. Every change
 * asks for confirmation first, since it emails the applicant (FR-337, FR-338, H-08, design doc
 * §B.10).
 */
export async function setApplicantStatus(page: Page, name: string, status: string) {
	const row = page.getByTestId('applicant-row').filter({ hasText: name });
	await row.getByTestId('status-menu').click();
	await page.locator(`[data-testid="status-option"][data-status="${status}"]`).click();
	await page.getByTestId('status-confirm').click();
	await expect(row.getByTestId('application-status')).toHaveAttribute('data-status', status);
}

/**
 * Opens a conversation with the applicant named `name` from the job's pipeline page (FR-401).
 * From 1280px the pipeline is a list-detail and the chat button sits in the preview pane of the
 * applicant (design doc §B.10); below that it sits in the applicant's row.
 */
export async function startChatWithApplicant(page: Page, name: string) {
	const row = page.getByRole('row', { name: new RegExp(name) });
	await expect(row).toBeVisible();
	if ((page.viewportSize()?.width ?? 0) >= 1280) {
		await row.getByRole('button', { name: `Pratinjau ${name}` }).click();
		await page.locator('#applicant-preview').getByTestId('start-chat').click();
	} else {
		await row.getByTestId('start-chat').click();
	}
}
