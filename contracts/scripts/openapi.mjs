// Bundles every service root spec (redocly.yaml `apis`) into
// openapi/dist/<svc>.yaml and joins them into openapi/dist/findme.yaml, the
// input of the web client types (TDD §7.4). Run from the contracts/ directory.
import { spawnSync } from 'node:child_process';
import { readFileSync } from 'node:fs';

const SERVICES = ['auth', 'user', 'job', 'chat', 'payment', 'ai', 'admin', 'notification'];

function redocly(args) {
	// One command string: the arguments are fixed paths, and a string avoids
	// Node's DEP0190 warning for args + shell (needed for redocly.cmd on Windows).
	const result = spawnSync(['redocly', ...args].join(' '), { stdio: 'inherit', shell: true });
	if (result.status !== 0) {
		process.exit(result.status ?? 1);
	}
}

// Fail fast if redocly.yaml and this list drift apart.
const config = readFileSync('redocly.yaml', 'utf8');
for (const svc of SERVICES) {
	if (!config.includes(`root: openapi/${svc}.yaml`)) {
		console.error(`redocly.yaml has no api entry for ${svc}`);
		process.exit(1);
	}
}

redocly(['bundle', '--remove-unused-components=false']);
redocly([
	'join',
	...SERVICES.map((svc) => `openapi/dist/${svc}.yaml`),
	'-o',
	'openapi/dist/findme.yaml'
]);
