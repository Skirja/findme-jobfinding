import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';
import { blocks, declarations, readLayoutCss, topLevel } from '#lib/design/css-tokens.testing.js';
import { SPLASH_DELAY_MS } from './splash';

// TC-UX-207 (U2, T13, UI-19, §Z P0-6): the splash and the page transition live in static
// files the CSP allows (no inline <style> or <script> in app.html), the splash colours are the
// M3 roles of layout.css, its loader is CSS-only, finite and reduced-motion aware, and the
// fade-through page transition takes at most 250 ms.

const read = (path: string) => readFileSync(fileURLToPath(new URL(path, import.meta.url)), 'utf8');

const appHtml = read('../../../app.html');
const splashCss = read('../../../../static/splash.css');
const layoutCss = readLayoutCss();

function ms(value: string | undefined): number {
	if (!value) return 0;
	const match = /^(\d+(?:\.\d+)?)(ms|s)$/.exec(value.trim());
	if (!match) throw new Error(`not a time: ${value}`);
	return Number(match[1]) * (match[2] === 's' ? 1000 : 1);
}

describe('TC-UX-207 app.html splash markup', () => {
	it('TC-UX-207 has no inline style or script, only same-origin static files', () => {
		expect(appHtml).not.toMatch(/<style[\s>]/i);
		for (const tag of appHtml.match(/<script\b[^>]*>/gi) ?? []) {
			expect(tag).toMatch(/\bsrc="%sveltekit\.assets%\/[\w-]+\.js"/);
		}
		expect(appHtml).toContain('<link rel="stylesheet" href="%sveltekit.assets%/splash.css" />');
		expect(appHtml).toContain('<script defer src="%sveltekit.assets%/splash.js"></script>');
	});

	it('TC-UX-207 the splash follows the app container and is hidden from assistive technology', () => {
		const body = /<body[^>]*>([\s\S]*)<\/body>/.exec(appHtml)?.[1] ?? '';
		const container = body.indexOf('%sveltekit.body%');
		const splash = body.search(/<div id="splash"[^>]*aria-hidden="true"/);
		expect(container).toBeGreaterThan(-1);
		expect(splash).toBeGreaterThan(container);
	});
});

describe('TC-UX-207 static/splash.css', () => {
	it('TC-UX-207 is hidden unless static/splash.js switched it on', () => {
		expect(topLevel(splashCss, '.splash').get('display')).toBe('none');
		const on = blocks(splashCss).find((b) => b.prelude.includes(".splash[data-state='on']"));
		expect(on).toBeDefined();
		expect(declarations(on!.body).get('display')).toBe('grid');
	});

	it('TC-UX-207 uses the surface and primary roles of layout.css in both themes', () => {
		for (const scheme of [':root', '.dark']) {
			const theme = topLevel(layoutCss, scheme);
			const splash = topLevel(splashCss, scheme);
			expect(splash.get('--splash-bg'), scheme).toBe(theme.get('--md-surface'));
			expect(splash.get('--splash-shape'), scheme).toBe(theme.get('--md-primary'));
			expect(splash.get('--splash-track'), scheme).toBe(theme.get('--md-primary-container'));
		}
	});

	it('TC-UX-207 the loader is CSS-only, finite, transform/opacity based and reduced-motion aware', () => {
		expect(splashCss).not.toMatch(/\binfinite\b/);
		const keyframes = blocks(splashCss).filter((b) =>
			b.parents.some((p) => p.startsWith('@keyframes'))
		);
		expect(keyframes.length).toBeGreaterThan(0);
		for (const frame of keyframes) {
			for (const property of declarations(frame.body).keys()) {
				expect(['transform', 'opacity', 'border-radius']).toContain(property);
			}
		}
		const reduced = blocks(splashCss).filter((b) =>
			b.parents.some((p) => /prefers-reduced-motion:\s*reduce/.test(p))
		);
		expect(reduced.length).toBeGreaterThan(0);
	});

	it('TC-UX-207 the leaving fade lasts at most 200 ms and lets clicks through', () => {
		const leaving = blocks(splashCss).find((b) =>
			b.prelude.includes(".splash[data-state='leaving']")
		);
		expect(leaving).toBeDefined();
		const d = declarations(leaving!.body);
		expect(d.get('opacity')).toBe('0');
		expect(d.get('pointer-events')).toBe('none');
		expect(ms(d.get('transition-duration'))).toBeLessThanOrEqual(200);
	});
});

// TC-NFR-807 (U3, NFR-107, ADR-0037 decision 11 as amended): a load that is ready within 1 s
// never flashes the splash (no feedback is needed under the 1 s limit), so its wordmark is not
// the first contentful paint in front of the page's own content; a slower load still gets it.
describe('TC-NFR-807 the splash waits 1 s before it shows', () => {
	it('TC-NFR-807 switched on, it stays transparent for 1 s, then fades in', () => {
		const on = blocks(splashCss).find((b) => b.prelude.includes(".splash[data-state='on']"));
		expect(on).toBeDefined();
		const d = declarations(on!.body);
		expect(ms(d.get('animation-delay'))).toBe(1000);
		// hideSplash() keeps a splash that has started to show for a minimum from this delay.
		expect(SPLASH_DELAY_MS).toBe(ms(d.get('animation-delay')));
		expect(d.get('animation-fill-mode')).toBe('both');
		expect(ms(d.get('animation-duration'))).toBeLessThanOrEqual(200);
		const name = d.get('animation-name');
		const from = blocks(splashCss).find(
			(b) => b.parents.includes(`@keyframes ${name}`) && /^(?:from|0%)$/.test(b.prelude)
		);
		expect(from, `@keyframes ${name} starts transparent`).toBeDefined();
		expect(declarations(from!.body).get('opacity')).toBe('0');
	});
});

// TC-UX-203 (U3, UI-26, ADR-0037 decision 1 and Amendment U3): the 1 s wait is for guests. On a
// browser with the session hint the shell holds its frame behind the splash, so there the
// splash is opaque from the first paint and never lets the held frame show through.
describe('TC-UX-203 the hinted splash shows at once', () => {
	it('TC-UX-203 a splash marked with the hint runs no reveal animation', () => {
		const hinted = blocks(splashCss).find((b) =>
			b.prelude.includes(".splash[data-state='on'][data-hint]")
		);
		expect(hinted).toBeDefined();
		expect(declarations(hinted!.body).get('animation')).toBe('none');
	});
});

describe('TC-UX-207 view transition CSS', () => {
	const section = layoutCss.slice(layoutCss.indexOf('/* U2 view transitions */'));

	it('TC-UX-207 lives in the delimited U2 section at the end of layout.css', () => {
		expect(layoutCss).toContain('/* U2 view transitions */');
		expect(section).toContain('::view-transition-old(root)');
		expect(section).toContain('::view-transition-new(root)');
	});

	it('TC-UX-207 fade-through: outgoing fades out in 90 ms, incoming ends by 250 ms', () => {
		const rule = (pseudo: string) => {
			const block = blocks(section).find((b) => b.prelude === pseudo);
			expect(block, pseudo).toBeDefined();
			expect(block!.parents.some((p) => /prefers-reduced-motion:\s*no-preference/.test(p))).toBe(
				true
			);
			return declarations(block!.body);
		};
		const old = rule('::view-transition-old(root)');
		const incoming = rule('::view-transition-new(root)');
		expect(ms(old.get('animation-duration'))).toBe(90);
		expect(ms(incoming.get('animation-duration'))).toBe(210);
		expect(ms(old.get('animation-delay')) + ms(old.get('animation-duration'))).toBeLessThanOrEqual(
			250
		);
		expect(
			ms(incoming.get('animation-delay')) + ms(incoming.get('animation-duration'))
		).toBeLessThanOrEqual(250);
	});

	it('TC-UX-207 the incoming page scales from 0.92 and animates only opacity and transform', () => {
		const frames = blocks(section).filter((b) => b.parents.some((p) => p.startsWith('@keyframes')));
		expect(frames.length).toBeGreaterThan(0);
		for (const frame of frames) {
			for (const property of declarations(frame.body).keys()) {
				expect(['opacity', 'transform', 'scale']).toContain(property);
			}
		}
		expect(section).toMatch(/scale:\s*0\.92|scale\(0\.92\)/);
	});
});

describe('TC-UX-207 splash per ADR-0037 decision 11', () => {
	it('TC-UX-207 the splash shows the FINDME wordmark beside the shape', () => {
		const splash = appHtml.slice(appHtml.indexOf('<div id="splash"'), appHtml.indexOf('</body>'));
		expect(splash).toMatch(/class="splash-logo"[^>]*>FINDME</);
		expect(splash).toContain('class="splash-shape"');
	});

	it('TC-UX-207 under reduced motion the splash does not animate', () => {
		const reduced = blocks(splashCss).filter(
			(b) =>
				b.parents.some((p) => /prefers-reduced-motion:\s*reduce/.test(p)) &&
				b.prelude.includes('.splash-shape')
		);
		expect(reduced.length).toBeGreaterThan(0);
		for (const block of reduced) expect(declarations(block.body).get('animation')).toBe('none');
	});
});

describe('TC-UX-207 the chrome stays still during a page transition', () => {
	const section = layoutCss.slice(layoutCss.indexOf('/* U2 view transitions */'));

	it('TC-UX-207 the top app bar and the role navigation are named and never animate', () => {
		for (const name of ['app-header', 'app-nav']) {
			for (const pseudo of ['group', 'old', 'new']) {
				const selector = `::view-transition-${pseudo}(${name})`;
				const block = blocks(section).find((b) =>
					b.prelude.split(',').some((s) => s.trim() === selector)
				);
				expect(block, selector).toBeDefined();
				expect(declarations(block!.body).get('animation'), selector).toBe('none');
			}
		}
	});
});
