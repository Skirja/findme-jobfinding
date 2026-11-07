// Runs the whole stack in containers (`pnpm dev:docker`, TDD §12.1).
// Traefik must route to the service containers, so FINDME_UPSTREAM is forced
// to "docker" here; `pnpm dev` keeps the default "host" for native services.
import { spawnSync } from 'node:child_process';

const args = ['compose', '--profile', 'all', 'up', '--build', ...process.argv.slice(2)];
const res = spawnSync('docker', args, {
	stdio: 'inherit',
	env: { ...process.env, FINDME_UPSTREAM: 'docker' }
});
process.exit(res.status ?? 1);
