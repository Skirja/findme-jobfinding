// Runs one k6 script of the Q3 gate in the grafana/k6 image (ADR-0035): k6 is not
// installed on the developer machine, and the image pins its version.
//
//   node tests/perf/scripts/run-k6.mjs <read|search|write|apply|ws|ai> [--profile smoke|load] [--tokens] [--via compose|host]
//
// --profile smoke (default): 1 VU, a few requests; read-only or self-restoring, safe on the
//   shared dev stack, signs in the S1 demo accounts. apply, ws and ai always need --tokens.
// --profile load: the NFR run. Exclusive stack only: perf dataset seeded, gateway limit
//   raised (FINDME_GATEWAY_RATELIMIT_AVERAGE), tokens minted right before.
// --tokens: mount tests/perf/.tokens.json (mint-tokens.mjs) as the perf accounts.
// --via compose (default): k6 joins the compose network and calls the gateway at
//   http://traefik:8080 (S3 at http://garage:3900), like a load balancer next to it. --via
//   host goes through the published port (host.docker.internal:8080); on Docker Desktop
//   that path crosses the Windows host and back and costs more CPU than the services under
//   test, so it is not used for the NFR numbers (ADR-0035).
// The k6 summary is written to tests/perf/results/<script>-<profile>.json (gitignored).
import { spawnSync } from 'node:child_process';
import { existsSync, mkdirSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { parseArgs } from 'node:util';

const K6_IMAGE = 'grafana/k6:2.3.0';
const SCRIPTS = ['read', 'search', 'write', 'apply', 'ws', 'ai'];

const here = dirname(fileURLToPath(import.meta.url));
const perf = resolve(here, '..');
const { values, positionals } = parseArgs({
	allowPositionals: true,
	options: {
		profile: { type: 'string', default: 'smoke' },
		tokens: { type: 'boolean', default: false },
		via: { type: 'string', default: 'compose' },
		network: { type: 'string', default: process.env.PERF_NETWORK ?? 'findme_default' },
		base: { type: 'string' }
	}
});
const VIA = {
	compose: { base: 'http://traefik:8080', s3: 'http://garage:3900' },
	host: { base: 'http://host.docker.internal:8080', s3: 'http://host.docker.internal:3900' }
};

const script = positionals[0];
if (!SCRIPTS.includes(script)) {
	console.error(`usage: run-k6.mjs <${SCRIPTS.join('|')}> [--profile smoke|load] [--tokens]`);
	process.exit(2);
}
if (!['smoke', 'load'].includes(values.profile)) {
	console.error('--profile is smoke or load');
	process.exit(2);
}
const via = VIA[values.via];
if (!via) {
	console.error('--via is compose or host');
	process.exit(2);
}
const base = values.base ?? process.env.PERF_BASE_URL ?? via.base;

const results = resolve(perf, 'results');
mkdirSync(results, { recursive: true });
const tokens = resolve(perf, '.tokens.json');
if (values.tokens && !existsSync(tokens)) {
	console.error('no tests/perf/.tokens.json: run mint-tokens.mjs first');
	process.exit(2);
}

const args = [
	'run',
	'--rm',
	...(values.via === 'compose'
		? ['--network', values.network]
		: ['--add-host=host.docker.internal:host-gateway']),
	'-v',
	`${resolve(perf, 'k6')}:/perf:ro`,
	'-v',
	`${results}:/results`,
	'-e',
	`PERF_PROFILE=${values.profile}`,
	'-e',
	`PERF_BASE_URL=${base}`,
	'-e',
	`PERF_S3_TO=${process.env.PERF_S3_TO ?? via.s3}`
];
for (const [k, v] of Object.entries(process.env)) {
	if (k.startsWith('PERF_') && !['PERF_BASE_URL', 'PERF_PROFILE', 'PERF_S3_TO', 'PERF_NETWORK'].includes(k))
		args.push('-e', `${k}=${v}`);
}
if (values.tokens)
	args.push('-v', `${tokens}:/tokens/tokens.json:ro`, '-e', 'PERF_TOKENS=/tokens/tokens.json');
args.push(
	K6_IMAGE,
	'run',
	'--summary-export',
	`/results/${script}-${values.profile}.json`,
	`/perf/${script}.js`
);

// Git Bash on Windows would rewrite the container paths; MSYS_NO_PATHCONV keeps them.
const res = spawnSync('docker', args, {
	stdio: 'inherit',
	env: { ...process.env, MSYS_NO_PATHCONV: '1' }
});
process.exit(res.status ?? 1);
