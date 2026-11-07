// `gen` task of a Go service (TDD §9): oapi-codegen from the bundled spec,
// then sqlc once the service has a sqlc.yaml (added by slice F2).
// Usage, from services/<svc>: node ../../contracts/scripts/gen-go-service.mjs <svc>
import { spawnSync } from 'node:child_process';
import { existsSync } from 'node:fs';

const svc = process.argv[2];
if (!svc) {
	console.error('usage: gen-go-service.mjs <service>');
	process.exit(2);
}

function goTool(args) {
	const result = spawnSync('go', ['tool', ...args], { stdio: 'inherit' });
	if (result.status !== 0) {
		process.exit(result.status ?? 1);
	}
}

goTool([
	'oapi-codegen',
	'-config',
	'oapi-codegen.yaml',
	`../../contracts/openapi/dist/${svc}.yaml`
]);

if (existsSync('sqlc.yaml')) {
	goTool(['sqlc', 'generate']);
} else {
	console.log(`sqlc: no sqlc.yaml in services/${svc}, skipping`);
}
