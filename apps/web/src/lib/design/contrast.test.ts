import { describe, expect, it } from 'vitest';
import {
	contrastRatio,
	linearToSrgb255,
	parseColor,
	readLayoutCss,
	resolveVars,
	toHex,
	topLevel,
	type Rgb
} from './css-tokens.testing';

// TC-UX-101 (U1, UI-16, NFR-302): the FINDME Expressive colour roles of
// ai_docs/design/findme-expressive.md §A.2 exist in light and dark, match the palette, are
// mapped onto the shadcn variables, and every text pair reaches 4.5:1 and every non-text
// component (control outline, focus ring) 3:1 — computed from layout.css, no colour library.

const css = readLayoutCss();
const rootVars = topLevel(css, ':root');
const darkVars = new Map([...rootVars, ...topLevel(css, '.dark')]);
const themeInline = topLevel(css, '@theme inline');
const SCHEMES = { light: rootVars, dark: darkVars } as const;

function color(vars: Map<string, string>, name: string): Rgb {
	const raw = vars.get(name);
	if (raw === undefined) throw new Error(`${name} is not defined`);
	return parseColor(resolveVars(raw, vars));
}

const M3_ROLES = [
	'primary',
	'on-primary',
	'primary-container',
	'on-primary-container',
	'secondary',
	'on-secondary',
	'secondary-container',
	'on-secondary-container',
	'tertiary',
	'on-tertiary',
	'tertiary-container',
	'on-tertiary-container',
	'error',
	'on-error',
	'error-container',
	'on-error-container',
	'surface',
	'surface-dim',
	'surface-bright',
	'surface-container-lowest',
	'surface-container-low',
	'surface-container',
	'surface-container-high',
	'surface-container-highest',
	'on-surface',
	'on-surface-variant',
	'outline',
	'outline-variant',
	'inverse-surface',
	'inverse-on-surface',
	'inverse-primary',
	'brand-orange',
	'on-brand-orange'
] as const;

const SEMANTIC = ['success', 'warning', 'info'] as const;
const SEMANTIC_ROLES = SEMANTIC.flatMap((r) => [
	r,
	`on-${r}`,
	`${r}-container`,
	`on-${r}-container`
]);

const SURFACES = [
	'surface',
	'surface-dim',
	'surface-bright',
	'surface-container-lowest',
	'surface-container-low',
	'surface-container',
	'surface-container-high',
	'surface-container-highest'
] as const;

/** §A.2 hex palette (HCT port, standard contrast). */
const PALETTE: Record<keyof typeof SCHEMES, Record<string, string>> = {
	light: {
		primary: '#006A63',
		'on-primary': '#FFFFFF',
		'primary-container': '#9CF2E8',
		'on-primary-container': '#00504A',
		secondary: '#4A6360',
		'on-secondary': '#FFFFFF',
		'secondary-container': '#CCE8E3',
		'on-secondary-container': '#324B48',
		tertiary: '#9D4300',
		'on-tertiary': '#FFFFFF',
		'tertiary-container': '#FFDBCA',
		'on-tertiary-container': '#783200',
		error: '#BA1A1A',
		'on-error': '#FFFFFF',
		'error-container': '#FFDAD6',
		'on-error-container': '#93000A',
		surface: '#F4FBF8',
		'surface-dim': '#D5DBD9',
		'surface-bright': '#F4FBF8',
		'surface-container-lowest': '#FFFFFF',
		'surface-container-low': '#EFF5F3',
		'surface-container': '#E9EFED',
		'surface-container-high': '#E3EAE7',
		'surface-container-highest': '#DDE4E2',
		'on-surface': '#161D1C',
		'on-surface-variant': '#3F4947',
		outline: '#6F7977',
		'outline-variant': '#BEC9C6',
		'inverse-surface': '#2B3231',
		'inverse-on-surface': '#ECF2F0',
		'inverse-primary': '#80D5CB',
		'brand-orange': '#F97316',
		'on-brand-orange': '#341100',
		success: '#23773D',
		warning: '#955B00',
		info: '#276AA9'
	},
	dark: {
		primary: '#80D5CB',
		'on-primary': '#003733',
		'primary-container': '#00504A',
		'on-primary-container': '#9CF2E8',
		secondary: '#B1CCC8',
		'on-secondary': '#1C3532',
		'secondary-container': '#324B48',
		'on-secondary-container': '#CCE8E3',
		tertiary: '#FFB690',
		'on-tertiary': '#552100',
		'tertiary-container': '#783200',
		'on-tertiary-container': '#FFDBCA',
		error: '#FFB4AB',
		'on-error': '#690004',
		'error-container': '#93000A',
		'on-error-container': '#FFDAD6',
		surface: '#0E1514',
		'surface-dim': '#0E1514',
		'surface-bright': '#343A39',
		'surface-container-lowest': '#090F0E',
		'surface-container-low': '#161D1C',
		'surface-container': '#1A2120',
		'surface-container-high': '#252B2A',
		'surface-container-highest': '#303635',
		'on-surface': '#DDE4E2',
		'on-surface-variant': '#BEC9C6',
		outline: '#899391',
		'outline-variant': '#3F4947',
		'inverse-surface': '#DDE4E2',
		'inverse-on-surface': '#2B3231',
		'inverse-primary': '#006A63',
		'brand-orange': '#F97316',
		'on-brand-orange': '#341100'
	}
};

/** Text pairs [background, foreground] that must reach 4.5:1 (WCAG 1.4.3). */
const TEXT_PAIRS: [string, string][] = [
	['primary', 'on-primary'],
	['primary-container', 'on-primary-container'],
	['secondary', 'on-secondary'],
	['secondary-container', 'on-secondary-container'],
	['tertiary', 'on-tertiary'],
	['tertiary-container', 'on-tertiary-container'],
	['error', 'on-error'],
	['error-container', 'on-error-container'],
	['brand-orange', 'on-brand-orange'],
	['inverse-surface', 'inverse-on-surface'],
	...SEMANTIC.flatMap((r): [string, string][] => [
		[r, `on-${r}`],
		[`${r}-container`, `on-${r}-container`]
	]),
	...SURFACES.flatMap((s): [string, string][] => [
		[s, 'on-surface'],
		[s, 'on-surface-variant'],
		[s, 'primary']
	]),
	// Status and error text (`text-success`, `text-destructive`) on the page and on cards.
	...['surface', 'surface-container-lowest', 'surface-container-low'].flatMap(
		(s): [string, string][] => [
			[s, 'error'],
			[s, 'tertiary'],
			...SEMANTIC.map((r): [string, string] => [s, r])
		]
	)
];

/** Non-text pairs [surface, component] that must reach 3:1 (WCAG 1.4.11). */
const NON_TEXT_PAIRS: [string, string][] = SURFACES.flatMap((s): [string, string][] => [
	[s, 'outline'],
	[s, 'primary']
]);

/** The shadcn variables keep working by pointing at the M3 roles (§A.2 mapping table). */
const SHADCN_MAP: Record<keyof typeof SCHEMES, Record<string, string>> = {
	light: {
		'--background': 'surface',
		'--foreground': 'on-surface',
		'--card': 'surface-container-lowest',
		'--card-foreground': 'on-surface',
		'--popover': 'surface-container',
		'--popover-foreground': 'on-surface',
		'--primary': 'primary',
		'--primary-foreground': 'on-primary',
		'--secondary': 'secondary-container',
		'--secondary-foreground': 'on-secondary-container',
		'--muted': 'surface-container-high',
		'--muted-foreground': 'on-surface-variant',
		'--accent': 'surface-container-highest',
		'--accent-foreground': 'on-surface',
		'--destructive': 'error',
		'--destructive-foreground': 'on-error',
		'--border': 'outline-variant',
		'--input': 'outline',
		'--ring': 'primary',
		'--chart-1': 'primary',
		'--chart-2': 'tertiary',
		'--chart-3': 'secondary',
		'--chart-4': 'info',
		'--chart-5': 'success',
		'--sidebar': 'surface-container-low',
		'--sidebar-foreground': 'on-surface',
		'--sidebar-primary': 'primary',
		'--sidebar-primary-foreground': 'on-primary',
		'--sidebar-accent': 'secondary-container',
		'--sidebar-accent-foreground': 'on-secondary-container',
		'--sidebar-border': 'outline-variant',
		'--sidebar-ring': 'primary'
	},
	dark: {} as Record<string, string>
};
SHADCN_MAP.dark = { ...SHADCN_MAP.light, '--card': 'surface-container-low' };

/** Tailwind colour names every U-slice agent may use (`bg-*`, `text-*`, `border-*`). */
const CONTRACT_COLORS = [
	'primary',
	'primary-foreground',
	'primary-container',
	'on-primary-container',
	'secondary',
	'secondary-foreground',
	'secondary-container',
	'on-secondary-container',
	'tertiary',
	'on-tertiary',
	'tertiary-container',
	'on-tertiary-container',
	'success',
	'on-success',
	'success-container',
	'on-success-container',
	'warning',
	'on-warning',
	'warning-container',
	'on-warning-container',
	'info',
	'on-info',
	'info-container',
	'on-info-container',
	'destructive',
	'destructive-foreground',
	'error-container',
	'on-error-container',
	'surface',
	'surface-dim',
	'surface-bright',
	'surface-container-lowest',
	'surface-container-low',
	'surface-container',
	'surface-container-high',
	'surface-container-highest',
	'on-surface',
	'on-surface-variant',
	'outline',
	'outline-variant',
	'inverse-surface',
	'inverse-on-surface',
	'brand-orange',
	'on-brand-orange',
	'background',
	'foreground',
	'card',
	'card-foreground',
	'popover',
	'popover-foreground',
	'muted',
	'muted-foreground',
	'accent',
	'accent-foreground',
	'border',
	'input',
	'ring'
];

describe('TC-UX-101 colour roles (light/dark contrast, §A.2)', () => {
	for (const [scheme, vars] of Object.entries(SCHEMES)) {
		it(`TC-UX-101 ${scheme}: every M3 and semantic role is defined as --md-<role>`, () => {
			const missing = [...M3_ROLES, ...SEMANTIC_ROLES].filter((r) => !vars.has(`--md-${r}`));
			expect(missing).toEqual([]);
		});

		it(`TC-UX-101 ${scheme}: roles match the §A.2 palette (±2/255 per channel)`, () => {
			const off: string[] = [];
			for (const [role, hex] of Object.entries(PALETTE[scheme as keyof typeof SCHEMES])) {
				const got = color(vars, `--md-${role}`).map(linearToSrgb255);
				const want = parseColor(hex).map(linearToSrgb255);
				if (got.some((c, i) => Math.abs(c - want[i]) > 2)) {
					off.push(`${role}: ${toHex(color(vars, `--md-${role}`))} != ${hex}`);
				}
			}
			expect(off).toEqual([]);
		});

		it(`TC-UX-101 ${scheme}: text pairs reach 4.5:1`, () => {
			const failing: string[] = [];
			for (const [bg, fg] of TEXT_PAIRS) {
				const ratio = contrastRatio(color(vars, `--md-${bg}`), color(vars, `--md-${fg}`));
				if (ratio < 4.5) failing.push(`${fg} on ${bg}: ${ratio.toFixed(2)}`);
			}
			expect(failing).toEqual([]);
		});

		it(`TC-UX-101 ${scheme}: control outlines and the focus ring reach 3:1 on every surface`, () => {
			const failing: string[] = [];
			for (const [bg, fg] of NON_TEXT_PAIRS) {
				const ratio = contrastRatio(color(vars, `--md-${bg}`), color(vars, `--md-${fg}`));
				if (ratio < 3) failing.push(`${fg} on ${bg}: ${ratio.toFixed(2)}`);
			}
			const ring = contrastRatio(color(vars, '--ring'), color(vars, '--background'));
			const input = contrastRatio(color(vars, '--input'), color(vars, '--background'));
			expect(failing).toEqual([]);
			expect(ring).toBeGreaterThanOrEqual(3);
			expect(input).toBeGreaterThanOrEqual(3);
		});

		it(`TC-UX-101 ${scheme}: shadcn variables point at their M3 roles`, () => {
			const wrong: string[] = [];
			for (const [shadcn, role] of Object.entries(SHADCN_MAP[scheme as keyof typeof SCHEMES])) {
				if (!vars.has(shadcn)) {
					wrong.push(`${shadcn} missing`);
					continue;
				}
				const got = toHex(color(vars, shadcn));
				const want = toHex(color(vars, `--md-${role}`));
				if (got !== want) wrong.push(`${shadcn}=${got}, expected ${role}=${want}`);
			}
			expect(wrong).toEqual([]);
		});

		it(`TC-UX-101 ${scheme}: shadcn foreground pairs reach 4.5:1`, () => {
			const pairs = [
				['--background', '--foreground'],
				['--card', '--card-foreground'],
				['--popover', '--popover-foreground'],
				['--primary', '--primary-foreground'],
				['--secondary', '--secondary-foreground'],
				['--muted', '--muted-foreground'],
				['--accent', '--accent-foreground'],
				['--destructive', '--destructive-foreground'],
				['--sidebar', '--sidebar-foreground'],
				['--sidebar-primary', '--sidebar-primary-foreground'],
				['--sidebar-accent', '--sidebar-accent-foreground'],
				['--card', '--muted-foreground'],
				['--muted', '--foreground']
			];
			const failing = pairs
				.map(([bg, fg]) => [bg, fg, contrastRatio(color(vars, bg), color(vars, fg))] as const)
				.filter(([, , r]) => r < 4.5)
				.map(([bg, fg, r]) => `${fg} on ${bg}: ${r.toFixed(2)}`);
			expect(failing).toEqual([]);
		});
	}

	it('TC-UX-101 the brand orange is separate from the neutral accent', () => {
		for (const vars of Object.values(SCHEMES)) {
			expect(toHex(color(vars, '--accent'))).not.toBe(toHex(color(vars, '--md-brand-orange')));
			// White text on #F97316 is only 2.80:1, so the orange is never a white-text surface.
			expect(contrastRatio(color(vars, '--md-brand-orange'), parseColor('#FFFFFF'))).toBeLessThan(
				4.5
			);
		}
	});

	it('TC-UX-101 every contract colour is exposed to Tailwind through @theme inline', () => {
		const missing = CONTRACT_COLORS.filter((c) => !themeInline.has(`--color-${c}`));
		expect(missing).toEqual([]);
		for (const vars of Object.values(SCHEMES)) {
			const merged = new Map([...vars, ...themeInline]);
			for (const c of CONTRACT_COLORS) {
				expect(() => color(merged, `--color-${c}`), c).not.toThrow();
			}
		}
	});
});
