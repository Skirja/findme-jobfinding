import { describe, expect, it } from 'vitest';
import { cn, tv } from './merge';

// TC-UX-101 (U1, ADR-0036 decision 3, "Class merging"): `cn` and `tv` know the FINDME Expressive
// text, radius, shadow and ease scales, so a token class is never read as a colour or dropped.

describe('TC-UX-101 class merging knows the design tokens', () => {
	it('TC-UX-101 a type-scale class and a text colour both survive', () => {
		expect(cn('text-label-lg', 'text-primary-foreground')).toBe(
			'text-label-lg text-primary-foreground'
		);
		expect(cn('text-body-md text-on-surface', 'text-label-lg')).toBe(
			'text-on-surface text-label-lg'
		);
	});

	it('TC-UX-101 later radius, shadow and ease classes replace earlier ones', () => {
		expect(cn('rounded-shape-md', 'rounded-none')).toBe('rounded-none');
		expect(cn('rounded-shape-full', 'rounded-shape-sm')).toBe('rounded-shape-sm');
		expect(cn('shadow-e1', 'shadow-e3')).toBe('shadow-e3');
		expect(cn('ease-standard', 'ease-effects')).toBe('ease-effects');
	});

	it('TC-UX-101 tv() merges a class override with the same scales', () => {
		const box = tv({ base: 'rounded-shape-lg text-body-md text-on-surface shadow-e1' });
		expect(box({ class: 'rounded-shape-sm text-label-lg shadow-e2' })).toBe(
			'text-on-surface rounded-shape-sm text-label-lg shadow-e2'
		);
	});
});
