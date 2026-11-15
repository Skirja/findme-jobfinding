// `pnpm db:roundtrip` (dev only, TODO Q1, ADR-0033): runs every service's
// migrations down then up against the compose Postgres, then seeds again:
// `<svc> migrate reset` (every Down section, newest first), `<svc> migrate up`
// and `<svc> seed`, for the 8 services in order. It destroys the dev data of
// every schema like `pnpm db:reset`; never run it against a shared stack
// without exclusive access, and never against production.
//
// With FINDME_UPSTREAM=docker (pnpm dev:docker) the commands run through the
// <svc>-migrate images, which must be rebuilt from this tree first (they need
// the `migrate reset` subcommand); the app containers are restarted at the
// end so no connection keeps statements prepared against the dropped tables.
// Otherwise they run natively with `go run ./cmd/<svc>` and the native
// services (`pnpm dev`) should be restarted by hand.
import { spawnSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';

const SERVICES = ['auth', 'user', 'job', 'chat', 'payment', 'ai', 'admin', 'notification'];
const STEPS = [['migrate', 'reset'], ['migrate', 'up'], ['seed']];
const docker = process.env.FINDME_UPSTREAM === 'docker';

function run(cmd, args, cwd) {
	console.log(`db:roundtrip: ${cmd} ${args.join(' ')}${cwd ? ` (in ${cwd})` : ''}`);
	const res = spawnSync(cmd, args, { stdio: 'inherit', cwd });
	if (res.status !== 0) {
		console.error(`db:roundtrip: ${cmd} ${args.join(' ')} failed`);
		process.exit(res.status ?? 1);
	}
}

for (const svc of SERVICES) {
	for (const step of STEPS) {
		if (docker) {
			run('docker', ['compose', 'run', '--rm', '--no-deps', `${svc}-migrate`, ...step]);
		} else {
			const dir = fileURLToPath(new URL(`../services/${svc}`, import.meta.url));
			run('go', ['run', `./cmd/${svc}`, ...step], dir);
		}
	}
}
if (docker) {
	run('docker', ['compose', 'restart', ...SERVICES]);
}
console.log('db:roundtrip: every service migrated down, up and seeded');
