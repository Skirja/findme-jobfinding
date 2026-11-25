import { afterEach, describe, expect, it } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { createRawSnippet } from 'svelte';
import '../../../routes/layout.css';
import { m } from '#lib/paraglide/messages.js';
import NativeSelect from '#lib/components/patterns/NativeSelect.svelte';
import Pager from '#lib/components/patterns/Pager.svelte';
import { Alert } from '#lib/components/ui/alert/index.js';
import { Badge, type BadgeVariant } from '#lib/components/ui/badge/index.js';
import * as Breadcrumb from '#lib/components/ui/breadcrumb/index.js';
import { Button } from '#lib/components/ui/button/index.js';
import * as Card from '#lib/components/ui/card/index.js';
import { Toggle } from '#lib/components/ui/toggle/index.js';
import TabsFixture from '#lib/components/ui/tabs/tabs.fixture.svelte';
import { STATUS_TONES, toneContainerClass } from '#lib/design/status-tone.js';

/**
 * U1 primitives in a real browser with the app stylesheet: TC-UX-101 (colour roles and focus
 * foundation as rendered) and TC-UX-104 (shapes and hit areas of buttons and chips).
 */

const COMPACT = { width: 375, height: 812 };
const DESKTOP = { width: 1280, height: 800 };

const label = createRawSnippet(() => ({ render: () => '<span>Remote</span>' }));
const icon = createRawSnippet(() => ({
	render: () =>
		'<svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="8"></circle></svg>'
}));

const hosts: HTMLElement[] = [];
function host(): HTMLElement {
	const div = document.createElement('div');
	div.style.padding = '48px';
	document.body.appendChild(div);
	hosts.push(div);
	return div;
}

afterEach(async () => {
	for (const h of hosts.splice(0)) h.remove();
	document.documentElement.classList.remove('dark');
	await page.viewport(DESKTOP.width, DESKTOP.height);
});

function slot(container: HTMLElement, name: string): HTMLElement {
	const el = container.querySelector<HTMLElement>(`[data-slot="${name}"]`);
	if (!el) throw new Error(`no [data-slot="${name}"] rendered`);
	return el;
}

/** OKLCH lightness of a computed colour. */
function lightness(color: string): number {
	const match = /^oklch\(([\d.]+)/.exec(color);
	if (!match) throw new Error(`expected an oklch() colour, got "${color}"`);
	return Number(match[1]);
}

type Rgba = [number, number, number, number];

/** sRGB(A) of any colour the browser can paint (oklch included), read back from a canvas. */
function rgba(color: string): Rgba {
	const ctx = document.createElement('canvas').getContext('2d', { willReadFrequently: true });
	if (!ctx) throw new Error('no 2d canvas');
	ctx.fillStyle = color;
	ctx.fillRect(0, 0, 1, 1);
	const [r, g, b, a] = ctx.getImageData(0, 0, 1, 1).data;
	return [r, g, b, a];
}

function luminance([r, g, b]: Rgba): number {
	const lin = (c: number) => {
		const v = c / 255;
		return v <= 0.04045 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4;
	};
	return 0.2126 * lin(r) + 0.7152 * lin(g) + 0.0722 * lin(b);
}

/** WCAG contrast of two opaque colours; a (partly) transparent one shows nothing, so 1. */
function contrast(a: string, b: string): number {
	const [x, y] = [rgba(a), rgba(b)];
	if (x[3] < 255 || y[3] < 255) return 1;
	const [hi, lo] = [luminance(x), luminance(y)].sort((p, q) => q - p);
	return (hi + 0.05) / (lo + 0.05);
}

/**
 * How strongly a selected item stands out from what surrounds it (WCAG 1.4.11): the better of its
 * fill and its border against the adjacent background.
 */
function indicatorContrast(el: Element, around: string): number {
	const style = getComputedStyle(el);
	const border = parseFloat(style.borderTopWidth) > 0 ? contrast(style.borderTopColor, around) : 1;
	return Math.max(contrast(style.backgroundColor, around), border);
}

/** True when every point of a size×size grid centred on `el` hit-tests to `el` or a child. */
function hitGridMisses(el: Element, size: number): string[] {
	const box = el.getBoundingClientRect();
	const cx = box.left + box.width / 2;
	const cy = box.top + box.height / 2;
	const half = size / 2 - 0.5;
	const steps = [-half, -half / 2, 0, half / 2, half];
	const misses: string[] = [];
	for (const dx of steps) {
		for (const dy of steps) {
			const hit = document.elementFromPoint(cx + dx, cy + dy);
			if (!hit || !(hit === el || el.contains(hit))) misses.push(`(${dx},${dy})`);
		}
	}
	return misses;
}

describe('TC-UX-101 rendered colour roles and focus', () => {
	it('TC-UX-101 an outlined Card sits one tone above the page in dark mode', async () => {
		document.documentElement.classList.add('dark');
		const { container } = await render(Card.Root, {
			target: host(),
			props: { children: label }
		});
		const card = getComputedStyle(slot(container, 'card')).backgroundColor;
		const pageBg = getComputedStyle(document.body).backgroundColor;
		expect(lightness(card)).toBeGreaterThan(lightness(pageBg));
	});

	it('TC-UX-101 NativeSelect shows a solid focus outline on keyboard focus', async () => {
		const { container } = await render(NativeSelect, {
			target: host(),
			props: { 'aria-label': 'Urutkan', options: [{ value: 'a', label: 'A' }] }
		});
		const select = slot(container, 'native-select');
		await userEvent.keyboard('{Tab}');
		expect(document.activeElement).toBe(select);
		const style = getComputedStyle(select);
		expect(style.outlineStyle).toBe('solid');
		expect(parseFloat(style.outlineWidth)).toBeGreaterThanOrEqual(2);
	});

	it('TC-UX-101 the breadcrumb landmark has a translated name', async () => {
		const screen = await render(Breadcrumb.Root, { target: host(), props: { children: label } });
		await expect
			.element(screen.getByRole('navigation', { name: m.common_breadcrumb() }))
			.toBeInTheDocument();
	});

	it('TC-UX-101 every status tone has a Badge variant with the tone container classes', async () => {
		for (const tone of STATUS_TONES) {
			const { container } = await render(Badge, {
				target: host(),
				props: { variant: tone satisfies BadgeVariant, children: label }
			});
			const badge = slot(container, 'badge');
			for (const cls of toneContainerClass[tone].split(' ')) {
				expect(badge.classList.contains(cls), `${tone}: ${cls}`).toBe(true);
			}
		}
	});
});

describe('TC-UX-101 selected and focus indicators', () => {
	for (const scheme of ['light', 'dark'] as const) {
		it(`TC-UX-101 ${scheme}: the selected tab stands out 3:1 from the tab list`, async () => {
			if (scheme === 'dark') document.documentElement.classList.add('dark');
			const { container } = await render(TabsFixture, { target: host() });
			const list = slot(container, 'tabs-list');
			const active = container.querySelector('[data-slot="tabs-trigger"][data-state="active"]');
			if (!active) throw new Error('no active tab');
			const around = getComputedStyle(list).backgroundColor;
			expect(indicatorContrast(active, around)).toBeGreaterThanOrEqual(3);
		});

		it(`TC-UX-101 ${scheme}: the Pager's current page stands out 3:1 from the page`, async () => {
			if (scheme === 'dark') document.documentElement.classList.add('dark');
			const { container } = await render(Pager, {
				target: host(),
				props: { page: 2, total: 3, onchange: () => {} }
			});
			const current = container.querySelector('[aria-current="page"]');
			if (!current) throw new Error('no current page');
			const around = getComputedStyle(document.body).backgroundColor;
			expect(indicatorContrast(current, around)).toBeGreaterThanOrEqual(3);
		});

		it(`TC-UX-101 ${scheme}: outlined buttons and toggles draw a 3:1 control boundary`, async () => {
			if (scheme === 'dark') document.documentElement.classList.add('dark');
			const around = getComputedStyle(document.body).backgroundColor;
			const button = await render(Button, {
				target: host(),
				props: { variant: 'outline', children: label }
			});
			const toggle = await render(Toggle, {
				target: host(),
				props: { variant: 'outline', children: label }
			});
			for (const el of [slot(button.container, 'button'), slot(toggle.container, 'toggle')]) {
				const style = getComputedStyle(el);
				expect(contrast(style.borderTopColor, around), el.dataset.slot).toBeGreaterThanOrEqual(3);
			}
		});
	}

	it('TC-UX-101 a tab panel reached with Tab shows the solid focus outline', async () => {
		const { container } = await render(TabsFixture, { target: host() });
		const panel = container.querySelector<HTMLElement>('[data-slot="tabs-content"]');
		if (!panel) throw new Error('no tab panel');
		await userEvent.keyboard('{Tab}');
		await userEvent.keyboard('{Tab}');
		expect(document.activeElement).toBe(panel);
		const style = getComputedStyle(panel);
		expect(style.outlineStyle).toBe('solid');
		expect(parseFloat(style.outlineWidth)).toBeGreaterThanOrEqual(2);
	});

	it('TC-UX-101 every status tone has an Alert variant with the tone container classes', async () => {
		for (const tone of STATUS_TONES) {
			const { container } = await render(Alert, {
				target: host(),
				props: { variant: tone, children: label }
			});
			const alert = slot(container, 'alert');
			for (const cls of toneContainerClass[tone].split(' ')) {
				expect(alert.classList.contains(cls), `${tone}: ${cls}`).toBe(true);
			}
		}
	});
});

describe('TC-UX-104 tabs at 375px', () => {
	for (const orientation of ['horizontal', 'vertical'] as const) {
		it(`TC-UX-104 a ${orientation} tab is at least 44px tall`, async () => {
			await page.viewport(COMPACT.width, COMPACT.height);
			const { container } = await render(TabsFixture, {
				target: host(),
				props: { orientation }
			});
			for (const trigger of container.querySelectorAll('[data-slot="tabs-trigger"]')) {
				expect(trigger.getBoundingClientRect().height).toBeGreaterThanOrEqual(44);
			}
		});
	}
});

describe('TC-UX-104 button shapes and hit areas', () => {
	for (const size of ['icon', 'icon-sm'] as const) {
		it(`TC-UX-104 Button size=${size} has a 48px target on desktop`, async () => {
			await page.viewport(DESKTOP.width, DESKTOP.height);
			const { container } = await render(Button, {
				target: host(),
				props: { size, children: icon, 'aria-label': 'Simpan' }
			});
			expect(hitGridMisses(slot(container, 'button'), 48)).toEqual([]);
		});
	}

	for (const size of ['default', 'sm', 'xs', 'icon', 'icon-sm', 'icon-xs'] as const) {
		it(`TC-UX-104 Button size=${size} stays a pill at 44px on phones`, async () => {
			await page.viewport(COMPACT.width, COMPACT.height);
			const isIcon = size.startsWith('icon');
			const { container } = await render(Button, {
				target: host(),
				props: { size, children: isIcon ? icon : label, 'aria-label': 'Simpan' }
			});
			const el = slot(container, 'button');
			const height = el.getBoundingClientRect().height;
			expect(parseFloat(getComputedStyle(el).borderTopLeftRadius)).toBeGreaterThanOrEqual(
				height / 2 - 0.5
			);
		});
	}

	it('TC-UX-104 the chip remove button is 24px with a 44px target', async () => {
		await page.viewport(COMPACT.width, COMPACT.height);
		const { container } = await render(Button, {
			target: host(),
			props: { size: 'icon-chip', variant: 'ghost', children: icon, 'aria-label': 'Hapus' }
		});
		const el = slot(container, 'button');
		const box = el.getBoundingClientRect();
		expect(box.width).toBe(24);
		expect(box.height).toBe(24);
		expect(hitGridMisses(el, 44)).toEqual([]);
	});
});

describe('TC-UX-104 filter chip', () => {
	it('TC-UX-104 a chip is 32px with an 8px corner and a 48px target', async () => {
		await page.viewport(DESKTOP.width, DESKTOP.height);
		const { container } = await render(Toggle, {
			target: host(),
			props: { size: 'chip', variant: 'outline', children: label }
		});
		const el = slot(container, 'toggle');
		expect(el.getBoundingClientRect().height).toBe(32);
		expect(getComputedStyle(el).borderTopLeftRadius).toBe('8px');
		expect(hitGridMisses(el, 48)).toEqual([]);
	});

	it('TC-UX-104 a selected chip widens its corner to 16px on secondary-container', async () => {
		const { container } = await render(Toggle, {
			target: host(),
			props: { size: 'chip', variant: 'outline', pressed: true, children: label }
		});
		const el = slot(container, 'toggle');
		expect(getComputedStyle(el).borderTopLeftRadius).toBe('16px');
		const probe = document.createElement('div');
		probe.className = 'bg-secondary-container';
		hosts[0].appendChild(probe);
		expect(getComputedStyle(el).backgroundColor).toBe(getComputedStyle(probe).backgroundColor);
	});

	it('TC-UX-104 a chip keeps a 44px target at 375px', async () => {
		await page.viewport(COMPACT.width, COMPACT.height);
		const { container } = await render(Toggle, {
			target: host(),
			props: { size: 'chip', children: label }
		});
		expect(hitGridMisses(slot(container, 'toggle'), 44)).toEqual([]);
	});
});
