// Runs a buf subcommand for the proto module, but skips it while the module
// has no .proto files yet (buf fails on an empty module).
import { spawnSync } from 'node:child_process';
import { readdirSync } from 'node:fs';
import { join } from 'node:path';

const PROTO_DIR = 'proto';

function hasProtoFiles(dir) {
	for (const entry of readdirSync(dir, { withFileTypes: true })) {
		const path = join(dir, entry.name);
		if (entry.isDirectory() ? hasProtoFiles(path) : entry.name.endsWith('.proto')) {
			return true;
		}
	}
	return false;
}

const args = process.argv.slice(2);
if (!hasProtoFiles(PROTO_DIR)) {
	console.log(`buf ${args[0]}: no .proto files in ${PROTO_DIR}/, skipping`);
	process.exit(0);
}

const result = spawnSync('buf', args, { stdio: 'inherit', shell: process.platform === 'win32' });
process.exit(result.status ?? 1);
