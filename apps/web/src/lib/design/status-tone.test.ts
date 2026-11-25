import { describe, expect, it } from 'vitest';
import {
	STATUS_TONES,
	statusTone,
	statusTones,
	toneContainerClass,
	toneSolidClass,
	toneTextClass,
	type StatusTone
} from './status-tone';
import {
	contrastRatio,
	parseColor,
	readLayoutCss,
	resolveVars,
	topLevel
} from './css-tokens.testing';

// TC-UX-101 (U1, §A.2 rules): badge and status colours come from one shared tone map, and
// every tone class pair is a role pair that reaches 4.5:1 in light and dark.

const css = readLayoutCss();
const themeInline = topLevel(css, '@theme inline');
const light = new Map([...topLevel(css, ':root'), ...themeInline]);
const dark = new Map([...topLevel(css, ':root'), ...topLevel(css, '.dark'), ...themeInline]);

function utilityColor(vars: Map<string, string>, cls: string, prefix: 'bg' | 'text') {
	const name = cls.slice(prefix.length + 1);
	const raw = vars.get(`--color-${name}`);
	if (!raw) throw new Error(`${cls} is not a contract colour`);
	return parseColor(resolveVars(raw, vars));
}

function pairOf(classes: string) {
	const list = classes.split(/\s+/);
	const bg = list.find((c) => c.startsWith('bg-'));
	const text = list.find((c) => c.startsWith('text-'));
	if (!bg || !text) throw new Error(`"${classes}" needs one bg-* and one text-* class`);
	return [bg, text] as const;
}

describe('TC-UX-101 status tones (#lib/design/status-tone)', () => {
	it('TC-UX-101 defines the contract tones', () => {
		expect([...STATUS_TONES].sort()).toEqual(
			['destructive', 'info', 'neutral', 'primary', 'success', 'tertiary', 'warning'].sort()
		);
	});

	for (const [scheme, vars] of Object.entries({ light, dark })) {
		it(`TC-UX-101 ${scheme}: container and solid tone classes reach 4.5:1`, () => {
			const failing: string[] = [];
			for (const tone of STATUS_TONES) {
				for (const classes of [toneContainerClass[tone], toneSolidClass[tone]]) {
					const [bg, text] = pairOf(classes);
					const ratio = contrastRatio(
						utilityColor(vars, bg, 'bg'),
						utilityColor(vars, text, 'text')
					);
					if (ratio < 4.5) failing.push(`${tone} "${classes}": ${ratio.toFixed(2)}`);
				}
			}
			expect(failing).toEqual([]);
		});

		it(`TC-UX-101 ${scheme}: tone text classes reach 4.5:1 on the page and on cards`, () => {
			const failing: string[] = [];
			for (const tone of STATUS_TONES) {
				for (const surface of ['bg-background', 'bg-card']) {
					const ratio = contrastRatio(
						utilityColor(vars, surface, 'bg'),
						utilityColor(vars, toneTextClass[tone], 'text')
					);
					if (ratio < 4.5) failing.push(`${tone} on ${surface}: ${ratio.toFixed(2)}`);
				}
			}
			expect(failing).toEqual([]);
		});
	}

	it('TC-UX-101 maps every status of every domain to a known tone', () => {
		for (const [domain, map] of Object.entries(statusTones)) {
			for (const [status, tone] of Object.entries(map)) {
				expect(STATUS_TONES, `${domain}.${status}`).toContain(tone as StatusTone);
			}
		}
	});

	it('TC-UX-101 rejection stays neutral and an offer is a success (§A.3 markers)', () => {
		expect(statusTone('application', 'rejected')).toBe('neutral');
		expect(statusTone('application', 'offered')).toBe('success');
		expect(statusTone('invoice', 'paid')).toBe('success');
		expect(statusTone('invoice', 'failed')).toBe('destructive');
		expect(statusTone('moderation', 'pending')).toBe('warning');
	});

	it('TC-UX-101 an unknown status falls back to neutral', () => {
		expect(statusTone('application', 'something-new')).toBe('neutral');
	});
});
