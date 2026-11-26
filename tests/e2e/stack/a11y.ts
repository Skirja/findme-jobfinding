import AxeBuilder from '@axe-core/playwright';
import { expect, test, type Page } from '@playwright/test';

/** WCAG 2.2 AA (NFR-302): every A and AA rule set axe-core ships, up to 2.2. */
export const WCAG_TAGS = ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22a', 'wcag22aa'];

export const DEMO_PASSWORD = 'DemoPass123!';

export const DEMO = {
	seeker: { email: 'seeker@findme.local', home: /\/seeker$/ },
	employer: { email: 'employer@findme.local', home: /\/employer$/ },
	talent: { email: 'talent.employer@findme.local', home: /\/employer$/ },
	campus: { email: 'campus@findme.local', home: /\/campus$/ },
	admin: { email: 'admin@findme.local', home: /\/admin(\/dashboard)?$/ }
} as const;

export async function login(page: Page, who: keyof typeof DEMO) {
	await page.goto('/login');
	await page.getByLabel('Email').fill(DEMO[who].email);
	await page.getByLabel('Kata sandi').fill(DEMO_PASSWORD);
	await submitSignIn(page, DEMO[who].home, () =>
		page.getByRole('button', { name: 'Masuk' }).last().click()
	);
}

/**
 * Submits the sign-in form until it lands on home. Login is limited to 10 requests per
 * minute per IP (NFR-210) and the shared dev stack serves several suites from one IP: on
 * the 429 message ("Coba lagi dalam N detik") it waits the Retry-After and submits again.
 */
export async function submitSignIn(page: Page, home: RegExp, submit: () => Promise<void>) {
	for (let attempt = 0; attempt < 8; attempt++) {
		await submit();
		const limited = page.getByText(/Coba lagi dalam \d+ detik/);
		await expect(page)
			.toHaveURL(home, { timeout: 10_000 })
			.catch(() => undefined);
		if (home.test(new URL(page.url()).pathname)) return;
		const text = (await limited.textContent({ timeout: 1_000 }).catch(() => null)) ?? '';
		const seconds = Number(/(\d+) detik/.exec(text)?.[1] ?? 0);
		expect(seconds, 'sign-in failed without a rate-limit message').toBeGreaterThan(0);
		// The documented limit is not the journey under test: the wait comes on top of the
		// test's timeout, as in support/ratelimit.ts (a timeout of 0 stays unlimited).
		const wait = (seconds + 1) * 1000;
		const info = test.info();
		if (info.timeout > 0) info.setTimeout(info.timeout + wait);
		await page.waitForTimeout(wait);
	}
	await expect(page).toHaveURL(home);
}

/**
 * Waits until the page has settled: the network is idle and no skeleton or busy region is
 * left, so axe sees the loaded state rather than the placeholder.
 */
export async function settle(page: Page) {
	await page.waitForLoadState('networkidle');
	await expect(page.locator('[aria-busy="true"]')).toHaveCount(0, { timeout: 15_000 });
	await expect(page.locator('main')).toBeVisible();
}

export type Finding = {
	page: string;
	scheme: string;
	rule: string;
	impact: string;
	nodes: string[];
};

/**
 * Waits until no finite animation is still running (page transitions, entrance fades, theme
 * transitions), so axe samples final colors instead of a half-faded frame (TDD §7.8). Endless
 * loaders cannot settle and are not waited for; no axe rule is relaxed.
 */
export async function animationsSettled(page: Page) {
	await expect
		.poll(
			() =>
				page.evaluate(
					() =>
						document
							.getAnimations()
							.filter(
								(a) =>
									a.playState === 'running' &&
									Number.isFinite(a.effect?.getComputedTiming().endTime ?? Infinity)
							).length
				),
			{ message: 'animations still running before the axe scan', timeout: 10_000 }
		)
		.toBe(0);
}

/**
 * The violations, plus the color-contrast checks axe could not decide (`incomplete`: a
 * translucent or layered background, a pseudo-element, an image). Those would otherwise
 * pass silently, so a contrast that axe cannot prove in either theme fails the audit too.
 */
async function scan(page: Page, label: string, scheme: string): Promise<Finding[]> {
	await animationsSettled(page);
	const result = await new AxeBuilder({ page }).withTags(WCAG_TAGS).analyze();
	const undecided = result.incomplete
		.filter((r) => r.id === 'color-contrast')
		.map((r) => ({ ...r, id: 'color-contrast (needs review)' }));
	return [...result.violations, ...undecided].map((v) => ({
		page: label,
		scheme,
		rule: v.id,
		impact: v.impact ?? 'unknown',
		nodes: v.nodes.slice(0, 5).map((n) => `${n.target.join(' ')} :: ${n.failureSummary ?? ''}`)
	}));
}

/**
 * Runs axe on the current page in the light and in the dark color scheme (mode-watcher
 * follows the system preference by default), which covers the 4.5:1 contrast rule in
 * both themes.
 */
export async function auditBothSchemes(page: Page, label: string): Promise<Finding[]> {
	await page.emulateMedia({ colorScheme: 'light' });
	await expect(page.locator('html')).not.toHaveClass(/\bdark\b/);
	await settle(page);
	const light = await scan(page, label, 'light');
	await page.emulateMedia({ colorScheme: 'dark' });
	await expect(page.locator('html')).toHaveClass(/\bdark\b/);
	// Let theme transitions finish before colors are sampled.
	await page.waitForTimeout(300);
	const dark = await scan(page, label, 'dark');
	await page.emulateMedia({ colorScheme: 'light' });
	return [...light, ...dark];
}

/** Opens path and audits it in both schemes. */
export async function auditPath(page: Page, path: string): Promise<Finding[]> {
	await page.emulateMedia({ colorScheme: 'light' });
	await page.goto(path);
	return auditBothSchemes(page, path);
}

/**
 * The href of the first link on listPath whose path matches pattern; the gate runs on the
 * seeded stack (`pnpm db:reset`), where every list below has at least one row.
 */
export async function firstLink(page: Page, listPath: string, pattern: RegExp): Promise<string> {
	const href = (await links(page, listPath, pattern))[0];
	expect(href, `seeded data: no link matching ${pattern} on ${listPath}`).toBeTruthy();
	return href as string;
}

/** Every distinct link path on listPath that matches pattern, in page order. */
export async function links(page: Page, listPath: string, pattern: RegExp): Promise<string[]> {
	await page.goto(listPath);
	await settle(page);
	const hrefs = await page
		.locator('main a[href]')
		.evaluateAll((as) => as.map((a) => new URL((a as HTMLAnchorElement).href).pathname));
	return [...new Set(hrefs.filter((h) => pattern.test(h)))];
}

/**
 * The first link matching pattern on any of the list pages, for a detail page whose list
 * depends on a parent (the applicants of one of several jobs).
 */
export async function firstLinkAcross(
	page: Page,
	listPaths: string[],
	pattern: RegExp
): Promise<string> {
	for (const listPath of listPaths) {
		const href = (await links(page, listPath, pattern))[0];
		if (href) return href;
	}
	throw new Error(`seeded data: no link matching ${pattern} on ${listPaths.join(', ')}`);
}

export function report(findings: Finding[]): string {
	return findings
		.map((f) => `${f.page} [${f.scheme}] ${f.rule} (${f.impact})\n    ${f.nodes.join('\n    ')}`)
		.join('\n');
}
