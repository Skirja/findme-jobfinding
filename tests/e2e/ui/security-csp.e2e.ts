import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { expect, test, type Page } from '@playwright/test';

// Q2 security gate, NFR-208 (ADR-0034): every page carries a Content Security Policy that
// forbids inline and foreign scripts, and the app itself never violates it. Prerendered
// pages and the SPA fallback get the policy as a <meta> tag from SvelteKit.
const PAGES = ['/', '/en', '/about', '/pricing', '/help', '/login', '/register', '/jobs', '/blog'];

async function collectViolations(page: Page): Promise<() => Promise<string[]>> {
	await page.addInitScript(() => {
		const seen: string[] = [];
		(window as unknown as { __cspViolations: string[] }).__cspViolations = seen;
		document.addEventListener('securitypolicyviolation', (e) => {
			seen.push(`${e.violatedDirective} ${e.blockedURI} at ${e.sourceFile}:${e.lineNumber}`);
		});
	});
	return () =>
		page.evaluate(() => (window as unknown as { __cspViolations: string[] }).__cspViolations);
}

function directives(policy: string): Map<string, string[]> {
	const out = new Map<string, string[]>();
	for (const part of policy.split(';')) {
		const [name, ...values] = part.trim().split(/\s+/);
		if (name) out.set(name, values);
	}
	return out;
}

for (const path of PAGES) {
	test(`TC-SEC-208 ${path} has a strict script policy and no violation`, async ({ page }) => {
		const violations = await collectViolations(page);
		const response = await page.goto(path);
		await expect(page.locator('main')).toBeVisible();

		// Static hosting serves the policy as a <meta> tag (prerendered pages and the SPA
		// fallback); the SvelteKit preview server renders SPA routes itself and sends it as a
		// header. Exactly one of them carries it.
		const header = response?.headers()['content-security-policy'];
		const meta = page.locator('meta[http-equiv="content-security-policy"]');
		await expect(meta).toHaveCount(header ? 0 : 1);
		const policy = directives(header ?? (await meta.getAttribute('content')) ?? '');
		const scripts = policy.get('script-src') ?? [];
		expect(scripts).toContain("'self'");
		expect(scripts).not.toContain("'unsafe-inline'");
		expect(scripts).not.toContain("'unsafe-eval'");
		expect(scripts.filter((s) => s === '*' || /^https?:$/.test(s))).toEqual([]);
		expect(policy.get('default-src')).toEqual(["'self'"]);
		expect(policy.get('object-src')).toEqual(["'none'"]);
		expect(policy.get('base-uri')).toEqual(["'self'"]);
		expect(policy.get('form-action')).toEqual(["'self'"]);

		// Let the client app start (bootstrap, theme, i18n) before reading the violations.
		await page.waitForLoadState('networkidle');
		expect(await violations()).toEqual([]);
	});
}

test('TC-SEC-208 the saved dark mode applies before the app starts without an inline script', async ({
	page
}) => {
	const violations = await collectViolations(page);
	await page.addInitScript(() => localStorage.setItem('mode-watcher-mode', 'dark'));
	await page.route('**/_app/immutable/**', (route) => route.abort());
	await page.goto('/about');
	// The app bundle is blocked: only the same-origin theme script can have set the class.
	await expect(page.locator('html')).toHaveClass(/(^|\s)dark(\s|$)/);
	expect(await violations()).toEqual([]);
});

test('TC-SEC-208 the SPA fallback document served for app routes carries the policy', () => {
	// Production static hosting (Caddy) answers every SPA route (/login, /seeker/...) with
	// adapter-static's 200.html; the preview server above renders those routes itself, so the
	// fallback file is checked directly (the webServer builds it before the tests run).
	const fallback = readFileSync(
		fileURLToPath(new URL('../../../apps/web/build/200.html', import.meta.url)),
		'utf8'
	);
	const content = /<meta http-equiv="content-security-policy" content="([^"]*)"/.exec(fallback);
	expect(content, 'the CSP <meta> tag of 200.html').not.toBeNull();
	const policy = directives(content?.[1] ?? '');
	const scripts = policy.get('script-src') ?? [];
	expect(scripts).toContain("'self'");
	expect(scripts).not.toContain("'unsafe-inline'");
	expect(scripts).not.toContain("'unsafe-eval'");
	expect(policy.get('object-src')).toEqual(["'none'"]);
	// The same-origin chat socket is named explicitly, not left to CSP Level 3 'self' matching.
	expect((policy.get('connect-src') ?? []).filter((s) => /^wss?:\/\/[^/]+$/.test(s))).toHaveLength(
		1
	);
});
