import { existsSync, readFileSync, statSync } from 'node:fs';
import { dirname, join, relative } from 'node:path';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';

// TC-NFR-807 (U4, NFR-107): the job detail page counts every script it loads before its LCP,
// and most readers are guests who never apply. The "application sent" moment (AppliedMoment,
// with the shape morph and its spring) is shown only after a seeker applies, so the apply
// panel fetches it on demand, like the apply form (U3): nothing the job detail route imports
// statically may reach it or the shape morph engine.

const src = join(dirname(fileURLToPath(import.meta.url)), '../../..');

/** Static, value-level imports of a module (type-only and dynamic imports are left out). */
function imports(file: string): string[] {
	const code = readFileSync(file, 'utf8');
	const specs: string[] = [];
	const statement =
		/(?:^|[\n;])\s*(import|export)\s+(type\s)?([^'";]*?)\s*from\s*['"]([^'"]+)['"]/g;
	for (const m of code.matchAll(statement)) if (!m[2]) specs.push(m[4]);
	for (const m of code.matchAll(/(?:^|[\n;])\s*import\s*['"]([^'"]+)['"]/g)) specs.push(m[1]);
	return specs;
}

/** The file an app-internal specifier points at, or null for a package. */
function resolveLocal(from: string, spec: string): string | null {
	let base: string;
	if (spec.startsWith('#lib/') || spec.startsWith('$lib/')) base = join(src, 'lib', spec.slice(5));
	else if (spec.startsWith('.')) base = join(dirname(from), spec);
	else return null;
	const candidates = [
		base,
		base.replace(/\.js$/, '.ts'),
		base.replace(/\.js$/, ''),
		`${base}.ts`,
		join(base, 'index.ts')
	];
	return candidates.find((c) => existsSync(c) && statSync(c).isFile()) ?? null;
}

/** Every app module reachable through static imports from `entry`, with its import chain. */
function modulesReachableFrom(entry: string): Map<string, string[]> {
	const seen = new Map<string, string[]>([[entry, [entry]]]);
	const queue = [entry];
	while (queue.length > 0) {
		const file = queue.shift()!;
		if (!/\.(?:svelte|ts|js)$/.test(file)) continue;
		for (const spec of imports(file)) {
			const local = resolveLocal(file, spec);
			if (local === null || seen.has(local)) continue;
			seen.set(local, [...seen.get(file)!, local]);
			queue.push(local);
		}
	}
	return seen;
}

describe('TC-NFR-807 the job detail page loads the "application sent" moment on demand', () => {
	it('TC-NFR-807 nothing the job detail route imports statically reaches AppliedMoment or the shape morph', () => {
		const modules = modulesReachableFrom(join(src, 'routes/(public)/jobs/[slug]/+page.svelte'));
		expect(
			[...modules.keys()].some((f) => f.endsWith('ApplyPanel.svelte')),
			'the walk reaches the apply panel'
		).toBe(true);
		const offenders = [...modules]
			.filter(([file]) => /AppliedMoment\.svelte$|ShapeMorph\.svelte$/.test(file))
			.map(([, chain]) => chain.map((f) => relative(src, f)).join(' -> '));
		expect(offenders).toEqual([]);
	});
});
