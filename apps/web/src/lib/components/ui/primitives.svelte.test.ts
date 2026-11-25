import { afterEach, describe, expect, it } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { createRawSnippet } from 'svelte';
import '../../../routes/layout.css';
import { m } from '#lib/paraglide/messages.js';
import NativeSelect from '#lib/components/patterns/NativeSelect.svelte';
import { Badge, type BadgeVariant } from '#lib/components/ui/badge/index.js';
import * as Breadcrumb from '#lib/components/ui/breadcrumb/index.js';
import { Button } from '#lib/components/ui/button/index.js';
import * as Card from '#lib/components/ui/card/index.js';
import { Toggle } from '#lib/components/ui/toggle/index.js';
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
