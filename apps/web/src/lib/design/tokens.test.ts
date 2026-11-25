import { describe, expect, it } from 'vitest';
import { blocks, declarations, readLayoutCss, themeTokens, topLevel } from './css-tokens.testing';

// TC-UX-101 (U1, UI-16..UI-18, §A.3–A.5 and §Z): the shape, type, elevation, state-layer,
// focus, forced-colours and font foundation that every U-slice builds on.

const css = readLayoutCss();
const root = topLevel(css, ':root');
const theme = themeTokens(css);
const all = blocks(css);

const RADIUS: Record<string, string> = {
	none: '0px',
	xs: '4px',
	sm: '8px',
	md: '12px',
	lg: '16px',
	'lg-plus': '20px',
	xl: '28px',
	'xl-plus': '32px',
	'2xl': '48px',
	full: '9999px'
};

/** §A.4 type scale: [size, line-height, weight]. */
const TYPE: Record<string, [string, string, string]> = {
	'display-lg': ['3.5625rem', '4rem', '700'],
	'display-md': ['2.8125rem', '3.25rem', '700'],
	'display-sm': ['2.25rem', '2.75rem', '700'],
	'headline-lg': ['2rem', '2.5rem', '700'],
	'headline-md': ['1.75rem', '2.25rem', '600'],
	'headline-sm': ['1.5rem', '2rem', '600'],
	'title-lg': ['1.375rem', '1.75rem', '600'],
	'title-md': ['1rem', '1.5rem', '600'],
	'title-sm': ['0.875rem', '1.25rem', '600'],
	'body-lg': ['1rem', '1.5rem', '400'],
	'body-md': ['0.875rem', '1.25rem', '400'],
	'body-sm': ['0.75rem', '1rem', '400'],
	'label-lg': ['0.875rem', '1.25rem', '600'],
	'label-md': ['0.75rem', '1rem', '600'],
	'label-sm': ['0.6875rem', '1rem', '600']
};

function block(prelude: string | RegExp, parent?: RegExp) {
	return all.filter(
		(b) =>
			(typeof prelude === 'string' ? b.prelude === prelude : prelude.test(b.prelude)) &&
			(!parent || b.parents.some((p) => parent.test(p)))
	);
}

describe('TC-UX-101 design foundation tokens (layout.css)', () => {
	it('TC-UX-101 shape scale is exposed as rounded-shape-* and --radius is 12px', () => {
		for (const [name, value] of Object.entries(RADIUS)) {
			expect(theme.get(`--radius-shape-${name}`), name).toBe(value);
		}
		expect(root.get('--radius')).toBe('0.75rem');
	});

	it('TC-UX-101 type scale defines size, line-height, letter-spacing and weight per style', () => {
		for (const [name, [size, lh, weight]] of Object.entries(TYPE)) {
			expect(theme.get(`--text-${name}`), name).toBe(size);
			expect(theme.get(`--text-${name}--line-height`), name).toBe(lh);
			expect(theme.get(`--text-${name}--font-weight`), name).toBe(weight);
			expect(theme.has(`--text-${name}--letter-spacing`), name).toBe(true);
		}
		expect(theme.get('--text-display-hero')).toMatch(/^clamp\(/);
		expect(theme.get('--text-display-hero--line-height')).toBe('1.05');
		expect(theme.get('--text-display-hero--font-weight')).toBe('800');
		expect(theme.get('--text-display-hero--letter-spacing')).toBe('-0.03em');
	});

	it('TC-UX-101 elevation shadow-e1..e5 follow the key (0.3) + ambient (0.15) formula', () => {
		for (const level of [1, 2, 3, 4, 5]) {
			const value = theme.get(`--shadow-e${level}`) ?? '';
			expect(value, `e${level}`).toMatch(/rgb\(0 0 0 \/ 0\.3\).*rgb\(0 0 0 \/ 0\.15\)/);
		}
	});

	it('TC-UX-101 state-layer utility paints currentColor at 8/10/10% and skips disabled', () => {
		const utility = block('@utility state-layer');
		expect(utility).toHaveLength(1);
		const body = utility[0].body.replace(/\s+/g, ' ');
		expect(body).toMatch(/&::before\s*\{[^}]*background(-color)?:\s*currentColor/);
		expect(body).toMatch(/:hover[^{]*\{[^}]*--state-layer-opacity:\s*0\.08/);
		expect(body).toMatch(/:focus-visible[^{]*\{[^}]*--state-layer-opacity:\s*0\.1\b/);
		expect(body).toMatch(/:active[^{]*\{[^}]*--state-layer-opacity:\s*0\.1\b/);
		expect(body).toMatch(/\[data-disabled\]/);
		expect(body).toMatch(/:disabled/);
		expect(body).toMatch(/pointer-events:\s*none/);
	});

	it('TC-UX-101 focus is a 2px solid ring outline with 2px offset (no translucent ring)', () => {
		expect(css).not.toMatch(/outline-ring\/50/);
		const focus = block(/:focus-visible/, /@layer base/);
		expect(focus.length).toBeGreaterThan(0);
		const decls = declarations(focus[0].body);
		expect(decls.get('outline')).toBe('2px solid var(--ring)');
		expect(decls.get('outline-offset')).toBe('2px');
	});

	it('TC-UX-101 forced-colors mode outlines current, selected and checked items', () => {
		const forced = block(/./, /@media \(forced-colors: active\)/);
		const selectors = forced.map((b) => b.prelude).join(' ');
		expect(selectors).toContain('[aria-current');
		expect(selectors).toMatch(/\[aria-selected=['"]true['"]\]/);
		expect(selectors).toMatch(/\[data-state=['"]checked['"]\]/);
		// Toggle, filter chip and toggle-group items (bits-ui): data-state="on", aria-pressed, or
		// role=radio with aria-checked in a single-choice group.
		expect(selectors).toMatch(/\[data-state=['"]on['"]\]/);
		expect(selectors).toMatch(/\[aria-pressed=['"]true['"]\]/);
		expect(selectors).toMatch(/\[aria-checked=['"]true['"]\]/);
		expect(forced.some((b) => /outline:/.test(b.body))).toBe(true);
	});

	it('TC-UX-101 Plus Jakarta Sans stays primary with a metric-matched local fallback', () => {
		const fontSans = topLevel(css, '@theme inline').get('--font-sans') ?? '';
		expect(fontSans).toMatch(/^'Plus Jakarta Sans Variable', 'Plus Jakarta Sans Fallback'/);
		const faces = block('@font-face').map((b) => declarations(b.body));
		const fallback = faces.find((d) => d.get('font-family') === "'Plus Jakarta Sans Fallback'");
		expect(fallback).toBeDefined();
		expect(fallback!.get('src')).toMatch(/^local\(/);
		for (const prop of [
			'size-adjust',
			'ascent-override',
			'descent-override',
			'line-gap-override'
		]) {
			expect(fallback!.get(prop), prop).toMatch(/^[\d.]+%$/);
		}
	});

	it('TC-UX-101 scrolling to a focus target clears the sticky header and bottom bar (WCAG 2.4.11)', () => {
		const html = all.filter((b) => b.prelude === 'html' && b.parents.includes('@layer base'));
		const decls = new Map(html.flatMap((b) => [...declarations(b.body)]));
		expect(decls.get('scroll-padding-top')).toMatch(/var\(--header-h\)/);
		expect(decls.get('scroll-padding-bottom')).toMatch(/var\(--bottom-bar-h\)/);
	});

	it('TC-UX-101 the metric fallback covers only the Plus Jakarta Sans subsets, Inter the rest', () => {
		const faces = block('@font-face').map((b) => declarations(b.body));
		const fallback = faces.find((d) => d.get('font-family') === "'Plus Jakarta Sans Fallback'");
		const range = fallback?.get('unicode-range') ?? '';
		expect(range).toContain('U+0000-00FF');
		expect(range).toContain('U+1EA0-1EF9');
		const fontSans = topLevel(css, '@theme inline').get('--font-sans') ?? '';
		expect(fontSans).toMatch(/'Plus Jakarta Sans Fallback', 'Inter Variable'/);
	});

	it('TC-UX-101 default heights for the sticky header and bottom bar exist before measurement', () => {
		expect(root.get('--header-h')).toBe('64px');
		expect(root.get('--bottom-bar-h')).toBe('64px');
	});
});
