// `pnpm db:reset` (dev only, TDD §12.1 / ERD §16): drop and recreate the 8
// service schemas inside the compose Postgres, then migrate and seed every
// service. With FINDME_UPSTREAM=docker (pnpm dev:docker, CI e2e) migrations
// run through the <svc>-migrate images; otherwise natively via turbo.
import { readFileSync } from 'node:fs';
import { spawnSync } from 'node:child_process';

const SERVICES = ['auth', 'user', 'job', 'chat', 'payment', 'ai', 'admin', 'notification'];

function run(cmd, args, input) {
	const res = spawnSync(cmd, args, {
		stdio: [input === undefined ? 'inherit' : 'pipe', 'inherit', 'inherit'],
		input,
		shell: process.platform === 'win32' && cmd !== 'docker'
	});
	if (res.status !== 0) {
		console.error(`db:reset: ${cmd} ${args.join(' ')} failed`);
		process.exit(res.status ?? 1);
	}
}

const sql = readFileSync(new URL('../infra/postgres/reset-schemas.sql', import.meta.url), 'utf8');
const user = process.env.FINDME_POSTGRES_USER ?? 'postgres';
const db = process.env.FINDME_POSTGRES_DB ?? 'findme';
run('docker', ['compose', 'exec', '-T', 'postgres', 'psql', '-q', '-v', 'ON_ERROR_STOP=1', '-U', user, '-d', db], sql);
console.log('db:reset: schemas recreated');

if (process.env.FINDME_UPSTREAM === 'docker') {
	for (const svc of SERVICES) {
		run('docker', ['compose', 'run', '--rm', '--no-deps', `${svc}-migrate`, 'migrate', 'up']);
		run('docker', ['compose', 'run', '--rm', '--no-deps', `${svc}-migrate`, 'seed']);
	}
} else {
	run('pnpm', ['exec', 'turbo', 'run', 'db:migrate', 'db:seed']);
}
console.log('db:reset: done');
