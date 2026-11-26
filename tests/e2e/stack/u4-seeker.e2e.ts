import { devices, expect, test, type Locator, type Page, type Response } from '@playwright/test';
import { makePdf, register, uniqueEmail, uploadResume } from '../journeys/support.js';
import { login } from './a11y.js';
import { pathname, roleNav } from './u2-nav-spec.js';

// U4: the seeker area and chat on the seeded stack (UI-04, UI-07, UI-08, FR-203 display, FR-409,
// UC-04 as revised, design doc §B.6, §B.7, §B.8, §B.12 and §C U4 with the §Z corrections, audit
// findings H-06, seeker-07, -08, -10, -13, -18, -20, auth-comms-08, -14, -20). Written from the
// spec and the U4 contract, not from the implementation:
// - GET /users/profile carries `profile_completeness_items` (key, weight, completed): the
//   weights are the FR-203 weights, they sum to 100, and the completed ones sum to
//   `profile_completeness`.
// - GET /ai/assessments carries `duration_seconds`, `question_count` and `pass_score`.
// - Tiers from the percentage: Mulai (< 30), Berkembang (30–60), Siap Melamar (> 60, advice
//   only), Bintang (100).
// The data is the dev seed: the demo seeker Budi (auth seed S1, profile seed S2 at 75 %: no
// phone, avatar or resume; the verified skill "Go" of seed S14), his shortlisted application to
// "Data Analyst Intern" (job seed S8) and his conversation with FINDME Demo Tech (chat seed
// S11). Accounts made here are new and uniquely named, and nothing seeded is changed.

/** FR-203 (owner decision 2026-11-09): the weight of each completeness component. */
const FR_203: Record<string, number> = {
	full_name: 10,
	headline: 10,
	bio: 10,
	phone: 5,
	location: 5,
	avatar: 10,
	education: 15,
	experience: 10,
	skills: 15,
	resume: 10
};

/** The profile sections whose ids other pages and the missions link to (§B.7 with §Z). */
const PROFILE_ANCHORS = [
	'resumes',
	'experiences',
	'educations',
	'skills',
	'badges',
	'portfolios',
	'video'
];

/** Job seed S8: the demo seeker's application, shortlisted. */
const SEEDED_APPLICATION = { job: 'Data Analyst Intern', status: 'shortlisted' };
const SHORTLISTED = 'Masuk daftar pendek';
/** Chat seed S11: the demo seeker and the demo employer about "Data Analyst Intern". */
const SEEDED_CONVERSATION = '01990000-0000-7000-8000-000000001101';
/** An S7 job of FINDME Demo Tech that no seeded account applied to or saved. */
const OPEN_JOB = {
	title: 'Backend Engineer Intern (Go)',
	slug: 'backend-engineer-intern-go-findme-demo-tech'
};

const pixel = devices['Pixel 7'];
const PIXEL_7 = {
	viewport: pixel.viewport,
	userAgent: pixel.userAgent,
	deviceScaleFactor: pixel.deviceScaleFactor,
	isMobile: pixel.isMobile,
	hasTouch: pixel.hasTouch
};

/** A celebration card or one of its CSS particles (§B.6). */
const CELEBRATION = '[data-testid="celebration"], [data-celebration-particle]';

type CompletenessItem = { key: string; weight: number; completed: boolean };
type ProfileData = { profile_completeness: number; profile_completeness_items: CompletenessItem[] };
type AssessmentData = {
	id: string;
	skill: { name: string };
	duration_seconds: number;
	question_count: number;
	pass_score: number;
};
type MessageData = { content: string | null; sent_at: string };

/** A response of the REST API at `path` (below /api/v1) with this method. */
function isApi(res: Response, path: string | RegExp, method = 'GET'): boolean {
	const p = new URL(res.url()).pathname.replace(/^\/api\/v1/, '');
	const match = typeof path === 'string' ? p === path : path.test(p);
	return match && res.request().method() === method && res.ok();
}

/** The tier of a completeness percentage (U4 contract; UC-04: "Siap Melamar" is advice). */
function tierOf(percent: number): string {
	if (percent === 100) return 'Bintang';
	if (percent > 60) return 'Siap Melamar';
	if (percent >= 30) return 'Berkembang';
	return 'Mulai';
}

/** Opens the dashboard with a fresh document and returns the profile the page was given. */
async function openDashboard(page: Page): Promise<ProfileData> {
	const res = page.waitForResponse((r) => isApi(r, '/users/profile'));
	await page.goto('/seeker');
	return ((await (await res).json()) as { data: ProfileData }).data;
}

/** The dashboard shows the server's percentage and the tier it falls in (§B.6). */
async function expectProgress(page: Page, percent: number) {
	const main = page.getByRole('main');
	await expect(main.getByText(`${percent}%`, { exact: true }).first()).toBeVisible();
	await expect(main.getByText(new RegExp(tierOf(percent))).first()).toBeVisible();
}

/** The "Misi berikutnya" card or list (§B.6). */
function missionsCard(page: Page): Locator {
	const main = page.getByRole('main');
	return main
		.getByRole('region', { name: 'Misi berikutnya' })
		.or(main.getByRole('list', { name: 'Misi berikutnya' }))
		.first();
}

/** The missions still open: the list items that offer "+N%". */
function openMissions(page: Page): Locator {
	return missionsCard(page)
		.getByRole('listitem')
		.filter({ hasText: /\+\d+\s?%/ });
}

async function href(link: Locator, page: Page): Promise<URL> {
	const value = await link.getAttribute('href');
	expect(value, 'link without href').not.toBeNull();
	return new URL(value as string, page.url());
}

/** The element is on screen and its top is not under the sticky top app bar. */
async function expectRevealed(page: Page, target: Locator) {
	await expect(target).toBeInViewport();
	const barBottom = await page
		.getByRole('banner')
		.first()
		.evaluate((el) => el.getBoundingClientRect().bottom);
	await expect
		.poll(() => target.evaluate((el) => el.getBoundingClientRect().top), {
			message: 'the section heading is hidden under the top app bar'
		})
		.toBeGreaterThanOrEqual(barBottom - 1);
}

/** Selected the way a toggle, tab, segment or current link says so. */
async function expectSelected(control: Locator, selected = true) {
	await expect
		.poll(() =>
			control.evaluate((el) =>
				['aria-pressed', 'aria-selected', 'aria-checked', 'aria-current'].some((name) => {
					const value = el.getAttribute(name);
					return value !== null && value !== 'false';
				})
			)
		)
		.toBe(selected);
}

/** The application status filter (seeker-08: a connected group whose choice is `?status=`). */
function statusOption(page: Page, label: string): Locator {
	const group = page
		.getByRole('main')
		.getByRole('group', { name: 'Saring menurut status' })
		.or(page.getByRole('main').getByRole('tablist', { name: 'Saring menurut status' }));
	return group
		.locator('a, button, [role="tab"], [role="radio"]')
		.filter({ hasText: new RegExp(`^\\s*${label}`) });
}

/** A confirmation dialog (ConfirmAction, the unsaved guard). */
function askDialog(page: Page): Locator {
	return page.getByRole('dialog').or(page.getByRole('alertdialog'));
}

/** Records every DELETE the page sends to a path matching `path` (below /api/v1). */
function recordDeletes(page: Page, path: RegExp): string[] {
	const seen: string[] = [];
	page.on('request', (req) => {
		const p = new URL(req.url()).pathname.replace(/^\/api\/v1/, '');
		if (req.method() === 'DELETE' && path.test(p)) seen.push(p);
	});
	return seen;
}

test('TC-UX-401 the dashboard missions add up to the completeness it shows (FR-203)', async ({
	page
}) => {
	await login(page, 'seeker');
	const profile = await openDashboard(page);
	const percent = profile.profile_completeness;
	const items = profile.profile_completeness_items;

	// The server's breakdown is the FR-203 rule, and the single source of the percentage.
	expect(items.map((i) => i.key).sort()).toEqual(Object.keys(FR_203).sort());
	for (const item of items) expect(item.weight, item.key).toBe(FR_203[item.key]);
	expect(
		items.filter((i) => i.completed).reduce((sum, i) => sum + i.weight, 0),
		'completed weights = profile_completeness'
	).toBe(percent);

	await expectProgress(page, percent);

	// One mission per open component, the largest weight first, and with the percentage they
	// make 100.
	const open = items
		.filter((i) => !i.completed)
		.map((i) => i.weight)
		.sort((a, b) => b - a);
	expect(open.length, 'seed S2: the demo seeker has open components').toBeGreaterThan(0);
	const missions = openMissions(page);
	await expect(missions).toHaveCount(open.length);
	const shown = (await missions.allInnerTexts()).map((t) => Number(/\+(\d+)\s?%/.exec(t)?.[1]));
	expect(shown, 'missions, largest open weight first').toEqual(open);
	expect(percent + shown.reduce((sum, w) => sum + w, 0)).toBe(100);

	// Every mission links to its section of the profile.
	for (const mission of await missions.all()) {
		const url = await href(mission.getByRole('link').first(), page);
		expect(url.pathname).toBe('/seeker/profile');
		expect(url.hash).toMatch(/^#[a-z][a-z-]*$/);
	}
	const first = missions.first().getByRole('link').first();
	const target = (await href(first, page)).hash;
	await first.click();
	await expect(page).toHaveURL(new RegExp(`/seeker/profile${target}$`));
	await expectRevealed(page, page.locator(target));
});

test('TC-UX-402 the threshold celebration never plays on load', async ({ page }) => {
	// Counts every celebration (its card or one of its particles) that is ever attached, however
	// briefly (≤ 900 ms, §B.6).
	await page.addInitScript((CELEBRATION) => {
		const w = window as unknown as { __celebrations: number };
		w.__celebrations = 0;
		new MutationObserver((records) => {
			for (const record of records) {
				for (const node of record.addedNodes) {
					if (
						node instanceof Element &&
						(node.matches(CELEBRATION) || node.querySelector(CELEBRATION) !== null)
					) {
						w.__celebrations++;
					}
				}
			}
		}).observe(document, { childList: true, subtree: true });
	}, CELEBRATION);
	const celebrations = () =>
		page.evaluate(() => (window as unknown as { __celebrations: number }).__celebrations);

	await login(page, 'seeker');
	const profile = await openDashboard(page);
	const percent = profile.profile_completeness;
	// Past a threshold already ("Siap Melamar" for the seeded 75 %): nothing was crossed now.
	await expectProgress(page, percent);
	await page.waitForTimeout(1500);
	expect(await celebrations(), 'a celebration played on load').toBe(0);

	await page.reload();
	await expectProgress(page, percent);
	await page.waitForTimeout(1500);
	expect(await celebrations(), 'a celebration played on reload').toBe(0);

	// Coming back to the dashboard in the same session without a change celebrates nothing.
	await roleNav(page)
		.getByRole('link', { name: /^Profil/ })
		.click();
	await expect.poll(() => pathname(page)).toBe('/seeker/profile');
	await roleNav(page)
		.getByRole('link', { name: /^Dasbor/ })
		.click();
	await expect.poll(() => pathname(page)).toBe('/seeker');
	await expectProgress(page, percent);
	await page.waitForTimeout(1500);
	expect(await celebrations(), 'a celebration played on an unchanged revisit').toBe(0);
	await expect(page.locator(CELEBRATION)).toHaveCount(0);
	// The polite live region announces a crossing only; on load it says nothing about the tier.
	await expect(
		page
			.getByRole('main')
			.locator('[aria-live], [role="status"]')
			.filter({ hasText: tierOf(percent) })
	).toHaveCount(0);
});

test('TC-UX-403 deleting a resume asks first and names the primary resume (H-06)', async ({
	page
}) => {
	await register(page, 'seeker', 'E2E U4 Hapus CV', uniqueEmail('u4-cv'));
	const file = 'cv-u4-hapus.pdf';
	await uploadResume(page, file, ['E2E U4 Hapus CV', 'Skills', 'Go, Svelte']);
	const deletes = recordDeletes(page, /^\/users\/profile\/resumes\/[0-9a-f-]{36}$/);
	const section = page.locator('#resumes');
	const row = section.getByRole('listitem').filter({ hasText: file });

	await row.getByRole('button', { name: /^Hapus/ }).click();
	const dialog = askDialog(page);
	await expect(dialog).toBeVisible();
	await expect(dialog).toContainText(file);
	// H-06: the only resume is the primary one, which applying uses; the dialog says so.
	await expect(dialog).toContainText(/utama|satu-satunya/i);
	const cancel = dialog.getByRole('button', { name: 'Batal', exact: true });
	await expect(cancel, 'focus starts on Batal, never on the action').toBeFocused();
	await cancel.click();
	await expect(dialog).toBeHidden();
	await expect(row).toBeVisible();
	expect(deletes, 'Batal deleted the resume').toEqual([]);

	await row.getByRole('button', { name: /^Hapus/ }).click();
	await expect(dialog).toBeVisible();
	const sent = page.waitForRequest(
		(req) => req.method() === 'DELETE' && /\/users\/profile\/resumes\//.test(req.url())
	);
	await dialog.getByRole('button', { name: /^Hapus/ }).click();
	await sent;
	await expect(dialog).toBeHidden();
	await expect(section.getByText(file)).toHaveCount(0);
});

test('TC-UX-403 removing a verified skill warns that its verification goes too (H-06)', async ({
	page
}) => {
	await login(page, 'seeker');
	await page.goto('/seeker/profile');
	const skills = page.locator('#skills');
	await expect(skills.getByText('Go', { exact: true })).toBeVisible();
	const deletes = recordDeletes(page, /^\/users\/profile\/skills\//);

	await skills.getByRole('button', { name: 'Hapus Go', exact: true }).click();
	const dialog = askDialog(page);
	await expect(dialog).toBeVisible();
	await expect(dialog).toContainText('Go');
	await expect(dialog).toContainText(/terverifikasi|lencana/i);
	const cancel = dialog.getByRole('button', { name: 'Batal', exact: true });
	await expect(cancel).toBeFocused();
	await cancel.click();
	await expect(dialog).toBeHidden();
	await expect(skills.getByText('Go', { exact: true })).toBeVisible();
	expect(deletes, 'Batal removed the verified skill').toEqual([]);
});

test('TC-UX-404 the applications status tab lives in the URL and survives the detail and Back', async ({
	page
}) => {
	// Below 1280 px a row opens the detail page (§B.8: list-detail only from 1280 px).
	await page.setViewportSize({ width: 1024, height: 800 });
	await login(page, 'seeker');
	await page.goto('/seeker/applications');
	const main = page.getByRole('main');
	await expect(main.getByText(SEEDED_APPLICATION.job).first()).toBeVisible();

	await statusOption(page, SHORTLISTED).click();
	await expect(page).toHaveURL(/\/seeker\/applications\?(.*&)?status=shortlisted(&|$)/);
	await expectSelected(statusOption(page, SHORTLISTED));
	await expectSelected(statusOption(page, 'Semua'), false);
	await expect(main.getByText(SEEDED_APPLICATION.job).first()).toBeVisible();
	const list = page.url();

	// The detail's own back link keeps the filter, and so does the browser's Back.
	await main.getByTestId('application-detail-link').first().click();
	await expect(page).toHaveURL(/\/seeker\/applications\/[0-9a-f-]{36}$/);
	const back = main.getByRole('link', { name: 'Kembali ke lamaran saya' }).first();
	const backUrl = await href(back, page);
	expect(backUrl.pathname).toBe('/seeker/applications');
	expect(backUrl.searchParams.get('status')).toBe(SEEDED_APPLICATION.status);
	await page.goBack();
	await expect(page).toHaveURL(list);
	await expectSelected(statusOption(page, SHORTLISTED));
	await expect(main.getByText(SEEDED_APPLICATION.job).first()).toBeVisible();

	await main.getByTestId('application-detail-link').first().click();
	await expect(page).toHaveURL(/\/seeker\/applications\/[0-9a-f-]{36}$/);
	await back.click();
	await expect(page).toHaveURL(list);
	await expectSelected(statusOption(page, SHORTLISTED));

	// A shared or reloaded link opens the same filter.
	await page.reload();
	await expectSelected(statusOption(page, SHORTLISTED));
	await statusOption(page, 'Semua').click();
	await expect(page).toHaveURL(/\/seeker\/applications$/);
	await expectSelected(statusOption(page, 'Semua'));
});

test('TC-UX-405 an assessment shows its rules before the start and guards leaving a run', async ({
	page
}) => {
	test.setTimeout(120_000);
	await page.setViewportSize({ width: 1280, height: 720 });
	await register(page, 'seeker', 'E2E U4 Asesmen', uniqueEmail('u4-assess'));
	await page.goto('/seeker/profile');
	await page.getByLabel('Cari keahlian…').fill('JavaScript');
	await page.getByRole('button', { name: '+ JavaScript' }).click();
	await expect(page.locator('#skills').getByText('JavaScript', { exact: true })).toBeVisible();

	// The list the page was given; the assessment of a new skill may arrive on a later read.
	let assessments: AssessmentData[] = [];
	page.on('response', async (res) => {
		if (!isApi(res, '/ai/assessments')) return;
		assessments = ((await res.json()) as { data: AssessmentData[] }).data;
	});
	await page.goto('/seeker/assessments');
	const card = page.getByTestId('assess-card').filter({ hasText: 'JavaScript' });
	await expect(card).toBeVisible({ timeout: 20_000 });
	await expect.poll(() => assessments.some((a) => a.skill.name === 'JavaScript')).toBe(true);
	const meta = assessments.find((a) => a.skill.name === 'JavaScript') as AssessmentData;
	expect(meta.duration_seconds).toBeGreaterThan(0);
	expect(meta.question_count).toBeGreaterThan(0);

	// Duration, number of questions and pass score, before the attempt is spent (contract).
	await card.getByTestId('assess-open').click();
	await expect(page).toHaveURL(new RegExp(`/seeker/assessments/${meta.id}$`));
	const main = page.getByRole('main');
	const start = main.getByRole('button', { name: 'Mulai', exact: true });
	await expect(start).toBeVisible();
	await expect(main).toContainText(
		new RegExp(`${Math.round(meta.duration_seconds / 60)}\\s?menit`)
	);
	await expect(main).toContainText(
		new RegExp(`soal\\D{0,24}${meta.question_count}\\b|\\b${meta.question_count}\\s?soal`, 'i')
	);
	await expect(main).toContainText(
		new RegExp(`lulus\\D{0,24}${meta.pass_score}\\b|\\b${meta.pass_score}\\D{0,24}lulus`, 'i')
	);

	await start.click();
	const timer = page.getByTestId('assess-timer');
	await expect(timer).toHaveText(/^\d{2}:\d{2}$/, { timeout: 20_000 });
	await page.getByTestId('assess-question').first().getByTestId('assess-option').first().click();

	// seeker-20: the timer stays readable at 320 px, below the top app bar, at the last question.
	await page.setViewportSize({ width: 320, height: 640 });
	await page.getByTestId('assess-question').last().scrollIntoViewIfNeeded();
	await expect(timer).toBeInViewport();
	expect(
		await timer.evaluate((el) => {
			const r = el.getBoundingClientRect();
			const hit = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2);
			return hit !== null && (el === hit || el.contains(hit));
		}),
		'the timer is covered'
	).toBe(true);
	await page.setViewportSize({ width: 1280, height: 720 });

	// Leaving a running attempt asks first; "Batal" is focused and keeps the attempt.
	const ask = askDialog(page);
	await roleNav(page)
		.getByRole('link', { name: /^Dasbor/ })
		.click();
	await expect(ask).toBeVisible();
	const stay = ask.getByRole('button', { name: 'Batal', exact: true });
	await expect(stay).toBeFocused();
	await stay.click();
	await expect(ask).toBeHidden();
	expect(pathname(page)).toBe(`/seeker/assessments/${meta.id}`);
	await expect(timer).toBeVisible();

	await roleNav(page)
		.getByRole('link', { name: /^Dasbor/ })
		.click();
	await expect(ask).toBeVisible();
	await ask.getByRole('button', { name: 'Tinggalkan', exact: true }).click();
	await expect.poll(() => pathname(page)).toBe('/seeker');
});

test.describe('TC-UX-406 chat on a phone (UI-07, auth-comms-08, -14, -20)', () => {
	test.use(PIXEL_7);

	test('TC-UX-406 a conversation has day separators and Enter makes a new line', async ({
		page
	}) => {
		const loaded: MessageData[] = [];
		page.on('response', async (res) => {
			if (!isApi(res, new RegExp(`^/chat/conversations/${SEEDED_CONVERSATION}/messages$`))) return;
			loaded.push(...((await res.json()) as { data: MessageData[] }).data);
		});
		const sentFrames: string[] = [];
		page.on('websocket', (ws) => ws.on('framesent', (f) => sentFrames.push(String(f.payload))));
		const posts: string[] = [];
		page.on('request', (req) => {
			if (req.method() === 'POST' && /\/chat\/conversations\/[^/]+\/messages$/.test(req.url())) {
				posts.push(req.postData() ?? '');
			}
		});

		await login(page, 'seeker');
		expect(
			await page.evaluate(() => matchMedia('(pointer: coarse)').matches),
			'the phone viewport has a coarse pointer'
		).toBe(true);
		await page.goto(`/messages/${SEEDED_CONVERSATION}`);

		// Compact: the conversation is full screen with a way back to the list and one h1.
		await expect(page.getByRole('heading', { level: 1 })).toHaveCount(1);
		await expect(
			page
				.getByRole('link', { name: 'Kembali ke daftar pesan' })
				.or(page.getByRole('button', { name: 'Kembali ke daftar pesan' }))
				.first()
		).toBeVisible();

		// auth-comms-14: one separator per day of the loaded messages, oldest first, named by day.
		const log = page.getByRole('region', { name: 'Pesan dalam percakapan' });
		await expect(log.getByTestId('chat-message').first()).toBeVisible();
		await expect.poll(() => loaded.length).toBeGreaterThan(0);
		const days = await page.evaluate(
			(sentAt) => {
				const key = (d: Date) => `${d.getFullYear()}-${d.getMonth()}-${d.getDate()}`;
				const now = new Date();
				const yesterday = new Date(now);
				yesterday.setDate(now.getDate() - 1);
				const seen = new Map<
					string,
					{ at: number; today: boolean; yesterday: boolean; date: number }
				>();
				for (const iso of sentAt) {
					const d = new Date(iso);
					const k = key(d);
					if (seen.has(k)) continue;
					seen.set(k, {
						at: d.getTime(),
						today: k === key(now),
						yesterday: k === key(yesterday),
						date: d.getDate()
					});
				}
				return [...seen.values()].sort((a, b) => a.at - b.at);
			},
			loaded.map((m) => m.sent_at)
		);
		// The day separators are headings of the message log (h3 below the peer's h2), so screen
		// reader users can jump between days; a role="separator" divider would serve as well.
		const separators = log.getByRole('heading').or(log.getByRole('separator'));
		await expect(separators).toHaveCount(days.length);
		for (const [i, day] of days.entries()) {
			const label = await separators
				.nth(i)
				.evaluate((el) => el.getAttribute('aria-label') ?? el.textContent ?? '');
			const expected = day.today
				? /Hari ini/
				: day.yesterday
					? /Kemarin/
					: new RegExp(`(^|\\D)${day.date}(\\D|$)`);
			expect(label, `separator ${i + 1}`).toMatch(expected);
		}

		// auth-comms-08: with a coarse pointer Enter is a new line; only the send button sends.
		const input = page.getByLabel('Tulis pesan');
		const first = `Baris satu ${Date.now()}`;
		await input.fill(first);
		await input.press('Enter');
		await input.pressSequentially('Baris dua');
		await expect(input).toHaveValue(`${first}\nBaris dua`);
		await page.waitForTimeout(1000);
		expect(
			posts.filter((p) => p.includes(first)),
			'Enter sent the message (REST)'
		).toEqual([]);
		expect(
			sentFrames.filter((f) => f.includes(first)),
			'Enter sent the message (WebSocket)'
		).toEqual([]);
		await expect(log.getByTestId('chat-message').filter({ hasText: first })).toHaveCount(0);

		// The send button is a large touch target.
		const send = page.getByRole('button', { name: 'Kirim', exact: true });
		const box = await send.boundingBox();
		expect(box?.height ?? 0).toBeGreaterThanOrEqual(44);
		expect(box?.width ?? 0).toBeGreaterThanOrEqual(44);
		await input.fill('');
	});
});

test('TC-UX-407 removing a saved job can be undone, and commits after the undo window', async ({
	page
}) => {
	await register(page, 'seeker', 'E2E U4 Tersimpan', uniqueEmail('u4-saved'));
	const jobPath = `/jobs/${OPEN_JOB.slug}`;
	await page.goto(jobPath);
	await expect(page.getByRole('heading', { level: 1, name: OPEN_JOB.title })).toBeVisible();
	const save = page.getByRole('main').getByTestId('save-job').first();
	await save.click();
	await expect(save).toHaveAttribute('aria-pressed', 'true');
	const deletes = recordDeletes(page, /^\/jobs\/[0-9a-f-]{36}\/save$/);

	await page.goto('/seeker/saved');
	const main = page.getByRole('main');
	const item = main.getByRole('listitem').filter({
		has: page.getByRole('link', { name: OPEN_JOB.title, exact: true })
	});
	await expect(item).toHaveCount(1);
	const remove = main.getByRole('button', {
		name: `Hapus ${OPEN_JOB.title} dari lowongan tersimpan`,
		exact: true
	});

	// seeker-18: the job leaves the list at once, and "Urungkan" brings it back before anything
	// reaches the server.
	await remove.click();
	await expect(item).toHaveCount(0);
	const undo = page.getByRole('button', { name: 'Urungkan', exact: true });
	await expect(undo).toBeVisible();
	await undo.click();
	await expect(item).toHaveCount(1);
	await page.waitForTimeout(6000);
	expect(deletes, 'an undone removal reached the server').toEqual([]);
	await page.reload();
	await expect(item).toHaveCount(1);

	// Left alone, the removal commits when the undo window ends.
	const sent = page.waitForRequest(
		(req) => req.method() === 'DELETE' && /\/jobs\/[0-9a-f-]{36}\/save$/.test(req.url()),
		{ timeout: 15_000 }
	);
	await remove.click();
	// The window pauses while the pointer rests on the toaster (WCAG 2.2.1): move it away.
	await page.mouse.move(0, 0);
	await expect(item).toHaveCount(0);
	await sent;
	await page.reload();
	await expect(main.getByText('Belum ada lowongan tersimpan')).toBeVisible();
	await expect(item).toHaveCount(0);
});

test('TC-UX-408 profile sections keep their anchors, and the section navigation follows them', async ({
	page
}) => {
	await login(page, 'seeker');
	await page.goto('/seeker/profile#skills');
	const nav = page.getByRole('navigation', { name: /bagian/i });
	await expect(nav).toBeVisible();

	for (const id of PROFILE_ANCHORS) {
		await expect(page.locator(`[id="${id}"]`), `#${id}`).toHaveCount(1);
		await expect(nav.locator(`a[href$="#${id}"]`), `section link to #${id}`).toHaveCount(1);
	}
	// seeker-07: the resumes come right after the basics, before experience.
	expect(
		await page.evaluate(() => {
			const resumes = document.getElementById('resumes');
			const experiences = document.getElementById('experiences');
			return Boolean(
				resumes &&
				experiences &&
				resumes.compareDocumentPosition(experiences) & Node.DOCUMENT_POSITION_FOLLOWING
			);
		}),
		'#resumes comes before #experiences'
	).toBe(true);

	// A link to a section lands on it, and the scrollspy marks it as the current location.
	await expectRevealed(page, page.locator('#skills'));
	const skillsLink = nav.locator('a[href$="#skills"]');
	await expect(skillsLink).toHaveAttribute('aria-current', 'location');

	const educationsLink = nav.locator('a[href$="#educations"]');
	await educationsLink.click();
	await expect(page).toHaveURL(/\/seeker\/profile#educations$/);
	await expectRevealed(page, page.locator('#educations'));
	await expect(educationsLink).toHaveAttribute('aria-current', 'location');
	await expect(skillsLink).not.toHaveAttribute('aria-current', 'location');
	await expect(nav.locator('a[aria-current="location"]')).toHaveCount(1);
});

test('TC-UX-408 "Unggah CV" from the apply dialog opens #resumes and the first upload leads back to the job', async ({
	page
}) => {
	await register(page, 'seeker', 'E2E U4 Unggah', uniqueEmail('u4-next'));
	const jobPath = `/jobs/${OPEN_JOB.slug}`;
	await page.goto(jobPath);
	await expect(page.getByRole('heading', { level: 1, name: OPEN_JOB.title })).toBeVisible();

	// seeker-13 with §Z: /seeker/profile?next=<job>#resumes.
	await page.getByTestId('apply-button').first().click();
	const upload = page.getByRole('dialog').getByRole('link', { name: 'Unggah CV' });
	const url = await href(upload, page);
	expect(url.pathname).toBe('/seeker/profile');
	expect(url.searchParams.get('next')).toBe(jobPath);
	expect(url.hash).toBe('#resumes');

	await upload.click();
	await expect.poll(() => pathname(page)).toBe('/seeker/profile');
	await expectRevealed(page, page.locator('#resumes'));
	await page.getByLabel('Unggah CV').setInputFiles({
		name: 'cv-u4-next.pdf',
		mimeType: 'application/pdf',
		buffer: makePdf(['E2E U4 Unggah', 'Skills', 'Go'])
	});
	// The CV lands. The profile may already have returned to the job (the "Unggah CV" hint
	// promises it, profile_resume_next_hint), so the CV is named in #resumes or, on the job, in
	// the quick-apply note; the job is checked again below.
	await expect(
		page.getByRole('main').getByText('cv-u4-next.pdf', { exact: false }).first()
	).toBeVisible({ timeout: 20_000 });

	// The profile honours `next` after the first resume: it returns to the job, or offers to.
	const onward = page.getByRole('main').locator(`a[href="${jobPath}"]`);
	await expect
		.poll(async () => pathname(page) === jobPath || (await onward.count()) > 0, {
			timeout: 20_000
		})
		.toBe(true);
	if (pathname(page) !== jobPath) await onward.first().click();
	await expect.poll(() => pathname(page)).toBe(jobPath);
	await expect(page.getByTestId('apply-button').first()).toBeEnabled();
	// Back on the job, quick apply names the CV just uploaded.
	await expect(page.getByRole('main').getByText(/cv-u4-next\.pdf/).first()).toBeVisible();

	// The profile's CV list holds the upload too (the return to the job can come before the list
	// is drawn, so it is checked by opening the profile again).
	await page.goto('/seeker/profile#resumes');
	await expect(page.locator('#resumes').getByText('cv-u4-next.pdf')).toBeVisible();
});
