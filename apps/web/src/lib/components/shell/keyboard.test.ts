import { describe, expect, it } from 'vitest';
import { keyboardOpen } from './keyboard';

// TC-UX-204 (U2, ADR-0037 decision 4): the FAB steps aside while the on-screen keyboard covers
// the lower part of the screen, and only then. A pinch zoom also shrinks the visual viewport,
// but a zoomed page has no keyboard: the FAB must stay for low-vision users who zoom in.

describe('TC-UX-204 keyboardOpen', () => {
	it('TC-UX-204 a visual viewport below 75 % of the layout height at scale 1 is a keyboard', () => {
		expect(keyboardOpen({ height: 400, scale: 1 }, 800)).toBe(true);
		expect(keyboardOpen({ height: 599, scale: 1 }, 800)).toBe(true);
	});

	it('TC-UX-204 a full or barely shorter viewport is no keyboard', () => {
		expect(keyboardOpen({ height: 800, scale: 1 }, 800)).toBe(false);
		expect(keyboardOpen({ height: 700, scale: 1 }, 800)).toBe(false);
	});

	it('TC-UX-204 a pinch zoom without a keyboard keeps the FAB', () => {
		expect(keyboardOpen({ height: 400, scale: 2 }, 800)).toBe(false);
		expect(keyboardOpen({ height: 200, scale: 4 }, 800)).toBe(false);
		expect(keyboardOpen({ height: 533, scale: 1.5 }, 800)).toBe(false);
	});

	it('TC-UX-204 a keyboard on a zoomed page still counts', () => {
		expect(keyboardOpen({ height: 200, scale: 2 }, 800)).toBe(true);
	});
});
