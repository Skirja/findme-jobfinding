import { afterEach, describe, expect, it } from 'vitest';
import { cdp } from 'vitest/browser';
import type { TransitionConfig } from 'svelte/transition';
import { REDUCED_MOTION_MAX_MS } from '#lib/design/motion.js';
import { boardTransitions } from './board-motion';

// TC-UX-509 (design doc §B.10, §A.6, WCAG 2.3.3): a card moved on the board crossfades from its
// old column to its new one; under prefers-reduced-motion it only fades, within 200 ms, and
// never travels across the board.

function config(t: TransitionConfig | (() => TransitionConfig)): TransitionConfig {
	return typeof t === 'function' ? t() : t;
}

/** A card leaving one column and the same card entering another, as the board renders them. */
function move() {
	const motion = boardTransitions();
	const from = document.createElement('li');
	const to = document.createElement('li');
	from.style.cssText = 'position:fixed;left:0;top:0;width:200px;height:60px';
	to.style.cssText = 'position:fixed;left:600px;top:0;width:200px;height:60px';
	document.body.append(from, to);
	const out = motion.send(from, { key: 'a1' });
	const into = motion.receive(to, { key: 'a1' });
	return { out, into, cleanup: () => (from.remove(), to.remove()) };
}

describe('TC-UX-509 board card motion under reduced motion', () => {
	afterEach(async () => {
		await cdp().send('Emulation.setEmulatedMedia', { features: [] });
	});

	it('TC-UX-509 by default the entering card travels from its old place', () => {
		const { into, cleanup } = move();
		const entering = config(into);
		expect(entering.css?.(0, 1) ?? '').toMatch(/transform/);
		cleanup();
	});

	it('TC-UX-509 under reduced motion both sides only fade, within 200 ms', async () => {
		await cdp().send('Emulation.setEmulatedMedia', {
			features: [{ name: 'prefers-reduced-motion', value: 'reduce' }]
		});
		expect(window.matchMedia('(prefers-reduced-motion: reduce)').matches).toBe(true);
		const { out, into, cleanup } = move();
		for (const side of [config(out), config(into)]) {
			expect(side.duration ?? 0).toBeLessThanOrEqual(REDUCED_MOTION_MAX_MS);
			const css = side.css?.(0.5, 0.5) ?? '';
			expect(css).toMatch(/opacity/);
			expect(css).not.toMatch(/transform/);
		}
		cleanup();
	});
});
