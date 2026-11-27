// TC-UX-704 (U7): bundle budget of the U series, owner decision 2026-11-27 (ADR-0036 Amendment
// U7), locked. Measured as in ai_docs/design/baseline.md: `vite build` of apps/web, then the
// gzip (zlib default level) of every .js and .css file under build/_app, summed per type, in
// KB of 1 024 bytes. Baseline before the series: JS 773.7 KB, CSS 23.2 KB.
//
//   node --test scripts/bundle-budget.test.mjs   (part of `pnpm test` of @findme/web)
import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { readdirSync, readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { dirname, join, resolve } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';
import { gzipSync } from 'node:zlib';

const BASELINE_KB = { js: 773.7, css: 23.2 };
const LIMIT_KB = { js: BASELINE_KB.js + 130, css: BASELINE_KB.css + 15 };

const web = resolve(dirname(fileURLToPath(import.meta.url)), '..');
const app = join(web, 'build', '_app');

function build() {
	// vite's exports map hides its bin: find it through the package manifest.
	const manifest = createRequire(join(web, 'package.json')).resolve('vite/package.json');
	const vite = join(dirname(manifest), JSON.parse(readFileSync(manifest, 'utf8')).bin.vite);
	const run = spawnSync(process.execPath, [vite, 'build'], {
		cwd: web,
		encoding: 'utf8',
		maxBuffer: 64 * 1024 * 1024
	});
	assert.equal(run.status, 0, `vite build failed:\n${run.stdout}\n${run.stderr}`);
}

/** Gzip size in KB of every .js and .css file under dir. */
function measure(dir) {
	const total = { js: 0, css: 0 };
	for (const entry of readdirSync(dir, { recursive: true, withFileTypes: true })) {
		if (!entry.isFile()) continue;
		const type = entry.name.endsWith('.js') ? 'js' : entry.name.endsWith('.css') ? 'css' : null;
		if (!type) continue;
		total[type] += gzipSync(readFileSync(join(entry.parentPath, entry.name))).length;
	}
	return { js: total.js / 1024, css: total.css / 1024 };
}

test(
	'TC-UX-704 whole-app JS and CSS stay inside the locked U-series budget',
	{ timeout: 600_000 },
	() => {
		build();
		const size = measure(app);
		const shown = `JS ${size.js.toFixed(1)} KB gz (limit ${LIMIT_KB.js.toFixed(1)}), CSS ${size.css.toFixed(1)} KB gz (limit ${LIMIT_KB.css.toFixed(1)})`;
		assert.ok(size.js > 0 && size.css > 0, `nothing measured under ${app}`);
		assert.ok(size.js <= LIMIT_KB.js, `JS over budget: ${shown}`);
		assert.ok(size.css <= LIMIT_KB.css, `CSS over budget: ${shown}`);
	}
);
