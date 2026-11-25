import { readdirSync, readFileSync, statSync } from 'node:fs';
import { join } from 'node:path';
import { describe, expect, it } from 'vitest';

const DIR = import.meta.dirname;
const files = readdirSync(DIR).filter((f) => f.endsWith('.svelte'));

describe('TC-UX-102 illustration sources', () => {
	it('TC-UX-102 there are ten illustrations plus the shared frame', () => {
		expect(files.filter((f) => f !== 'Illustration.svelte').length).toBe(10);
	});

	for (const file of files) {
		it(`TC-UX-102 ${file} stays within 3 KB, without raster, raw colours or text`, () => {
			const source = readFileSync(join(DIR, file), 'utf8');
			expect(statSync(join(DIR, file)).size).toBeLessThanOrEqual(3 * 1024);
			expect(source).not.toMatch(/<image|data:image|\.png|\.jpe?g|\.webp/i);
			expect(source).not.toMatch(/#[0-9a-f]{3,8}\b|rgb\(|oklch\(|hsl\(/i);
			expect(source).not.toMatch(/<text\b/);
		});
	}

	it('TC-UX-102 idle motion is motion-safe only and stops within 5 seconds', () => {
		const frame = readFileSync(join(DIR, 'Illustration.svelte'), 'utf8');
		const animation = frame.match(/animation:\s*([^;]+);/)?.[1] ?? '';
		const [, seconds, iterations] = animation.match(/([\d.]+)s\b.*\s(\d+)$/) ?? [];
		expect(Number(seconds) * Number(iterations)).toBeLessThanOrEqual(5);
		const block = frame.slice(frame.indexOf('@media (prefers-reduced-motion: no-preference)'));
		expect(block).toContain('animation:');
		expect(frame.indexOf('animation:')).toBeGreaterThan(
			frame.indexOf('@media (prefers-reduced-motion: no-preference)')
		);
	});
});
