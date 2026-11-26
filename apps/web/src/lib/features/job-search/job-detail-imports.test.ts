import { existsSync, readFileSync, statSync } from 'node:fs';
import { dirname, join, relative } from 'node:path';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';

// TC-NFR-807 (U3, NFR-107): the job detail page paints its largest content, the description,
// after the job request, so Lighthouse counts every script the route loads before it. A guest
// never fills in a form there: the report dialog and the apply form are loaded on demand, and
// nothing the route imports statically may reach form validation (zod, Superforms), which
// otherwise cost about 45 KB gz on the critical path. The walk starts at every module the
// page loads before its LCP: the client hooks, the root layout and the (public) layout.
//
// One exception: `hooks.client.ts` imports zod only to turn its JIT off (`z.config`, ADR-0034:
// the CSP forbids eval) before any schema is built. That pulls in zod's core config (about
// 4.6 KB transfer), never a schema; anything more from there still fails this test.

const src = join(dirname(fileURLToPath(import.meta.url)), '../../..');
const FORM_LIBRARIES = /^(?:zod|sveltekit-superforms|formsnap)(?:\/|$)/;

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

/** Every package import reachable from the entries, with each chain of modules leading to it. */
function packagesReachableFrom(entries: string[]): Map<string, string[][]> {
	const seen = new Map<string, string[]>(entries.map((e) => [e, [e]]));
	const queue = [...entries];
	const packages = new Map<string, string[][]>();
	while (queue.length > 0) {
		const file = queue.shift()!;
		const chain = seen.get(file)!;
		if (!/\.(?:svelte|ts|js)$/.test(file)) continue;
		for (const spec of imports(file)) {
			const local = resolveLocal(file, spec);
			if (local === null) {
				packages.set(spec, [...(packages.get(spec) ?? []), chain]);
				continue;
			}
			if (seen.has(local)) continue;
			seen.set(local, [...chain, local]);
			queue.push(local);
		}
	}
	return packages;
}

const hooks = join(src, 'hooks.client.ts');

/** The client hooks' zod import that only configures zod (see above). */
function isJitlessConfig(spec: string, chain: string[]): boolean {
	return spec === 'zod' && chain.length === 1 && chain[0] === hooks;
}

describe('TC-NFR-807 the job detail page carries no form validation code', () => {
	it('TC-NFR-807 nothing the job detail route imports statically reaches zod or Superforms', () => {
		const packages = packagesReachableFrom([
			hooks,
			join(src, 'routes/+layout.ts'),
			join(src, 'routes/+layout.svelte'),
			join(src, 'routes/(public)/+layout.svelte'),
			join(src, 'routes/(public)/jobs/[slug]/+page.svelte')
		]);
		expect(packages.size, 'the import walk found the route packages').toBeGreaterThan(5);
		const offenders = [...packages]
			.filter(([spec]) => FORM_LIBRARIES.test(spec))
			.flatMap(([spec, chains]) =>
				chains
					.filter((chain) => !isJitlessConfig(spec, chain))
					.map((chain) => `${spec} via ${chain.map((f) => relative(src, f)).join(' -> ')}`)
			);
		expect(offenders).toEqual([]);
	});

	it('TC-NFR-807 the client hooks use zod only to configure it', () => {
		const source = readFileSync(hooks, 'utf8');
		expect(imports(hooks).filter((spec) => FORM_LIBRARIES.test(spec))).toEqual(['zod']);
		expect(source).toMatch(/^import \{ z \} from 'zod';$/m);
		const code = source
			.replace(/^import \{ z \} from 'zod';$/m, '')
			.replace(/^\s*\/\/.*$/gm, '')
			.replace(/'[^']*'|"[^"]*"|`[^`]*`/g, '');
		const uses = [...code.matchAll(/\bz\b(?:\s*\.\s*\w+)?/g)].map((m) => m[0].replace(/\s/g, ''));
		expect(uses).toEqual(['z.config']);
	});
});
