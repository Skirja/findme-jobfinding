// Loads (or removes, with --cleanup) the Q3 perf dataset into the compose Postgres
// (ADR-0035). EXCLUSIVE STACK ONLY: it bulk-inserts 10k jobs and 50k applications into
// the shared dev database. Run it after `pnpm db:reset`, never while others use the stack.
//
//   node tests/perf/scripts/seed.mjs            perf-seed.sql
//   node tests/perf/scripts/seed.mjs --cleanup  perf-cleanup.sql
import { readFileSync } from 'node:fs';
import { spawnSync } from 'node:child_process';

const file = process.argv.includes('--cleanup') ? 'perf-cleanup.sql' : 'perf-seed.sql';
const sql = readFileSync(new URL(`../seed/${file}`, import.meta.url), 'utf8');
const user = process.env.FINDME_POSTGRES_USER ?? 'postgres';
const db = process.env.FINDME_POSTGRES_DB ?? 'findme';
const res = spawnSync(
	'docker',
	[
		'compose',
		'exec',
		'-T',
		'postgres',
		'psql',
		'-q',
		'-v',
		'ON_ERROR_STOP=1',
		'-U',
		user,
		'-d',
		db
	],
	{ input: sql, stdio: ['pipe', 'inherit', 'inherit'] }
);
if (res.status !== 0) {
	console.error(`perf seed: ${file} failed`);
	process.exit(res.status ?? 1);
}
console.log(`perf seed: ${file} applied`);
