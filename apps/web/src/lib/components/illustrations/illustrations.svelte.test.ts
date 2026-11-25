import { describe, expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { SHAPE_NAMES, shapePath } from '#lib/design/shapes/index.js';
import * as illustrations from './index.js';

const NAMES = [
	'EmptyJobs',
	'EmptySearch',
	'EmptyApplications',
	'EmptySaved',
	'EmptyInbox',
	'EmptyNotifications',
	'NotFound',
	'ServerError',
	'Forbidden',
	'Success'
] as const;

const LIBRARY_PATHS = new Set(SHAPE_NAMES.map(shapePath));

describe('TC-UX-102 illustrations', () => {
	it('TC-UX-102 exports the ten illustrations', () => {
		expect(Object.keys(illustrations).sort()).toEqual([...NAMES].sort());
	});

	for (const name of NAMES) {
		it(`TC-UX-102 ${name} is decorative: 2–3 library shapes, one glyph, no text`, async () => {
			const view = await render(illustrations[name], {});
			const root = view.container.querySelector('svg');
			expect(root?.getAttribute('aria-hidden')).toBe('true');
			expect(root?.getAttribute('focusable')).toBe('false');
			expect(root?.querySelectorAll('text, title, desc, foreignObject').length).toBe(0);
			expect(view.container.textContent?.trim()).toBe('');

			const shapes = [...(root?.querySelectorAll(':scope > g path, :scope > path') ?? [])].filter(
				(p) => LIBRARY_PATHS.has(p.getAttribute('d') ?? '')
			);
			expect(shapes.length).toBeGreaterThanOrEqual(2);
			expect(shapes.length).toBeLessThanOrEqual(3);
			expect(root?.querySelectorAll('svg.lucide-icon').length).toBe(1);

			// Colours come from the M3 role tokens, never raw values.
			for (const el of root?.querySelectorAll('path, svg.lucide-icon') ?? []) {
				const fill = el.getAttribute('fill');
				expect(fill === null || fill === 'none' || fill === 'currentColor').toBe(true);
			}
			for (const shape of shapes) {
				expect(shape.getAttribute('class') ?? '').toMatch(/\bfill-[a-z-]+container\b/);
			}
		});
	}
});
