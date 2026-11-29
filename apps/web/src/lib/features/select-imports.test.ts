import { readdirSync, readFileSync, statSync } from 'node:fs';
import { dirname, join, relative } from 'node:path';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';

// TC-UX-104 (U7, T7, design-system-07/12): a native <select> in a feature uses the shared field
// look (NativeSelect, h-10 with a 44 px target in the compact window class), never the old
// per-feature `selectClass` from features/profile/form, which was 32 px tall and had no
// compact touch target.

const features = dirname(fileURLToPath(import.meta.url));

function files(dir: string): string[] {
	return readdirSync(dir).flatMap((name) => {
		const path = join(dir, name);
		if (statSync(path).isDirectory()) return files(path);
		return /\.(?:svelte|ts)$/.test(name) && !/\.test\.ts$/.test(name) ? [path] : [];
	});
}

describe('TC-UX-104 native selects use the shared field', () => {
	it('TC-UX-104 no feature imports selectClass from features/profile/form', () => {
		const offenders = files(features)
			.filter((f) =>
				/import\s*\{[^}]*\bselectClass\b[^}]*\}\s*from\s*['"](?:#lib\/features\/profile\/form(?:\.js)?|\.\/form(?:\.js)?)['"]/.test(
					readFileSync(f, 'utf8')
				)
			)
			.map((f) => relative(features, f));
		expect(offenders).toEqual([]);
	});

	it('TC-UX-104 features/profile/form no longer exports the 32 px selectClass', () => {
		const code = readFileSync(join(features, 'profile/form.ts'), 'utf8');
		expect(code).not.toMatch(/export const selectClass/);
	});
});
