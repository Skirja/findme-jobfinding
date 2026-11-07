// Runs a buf subcommand for the proto module, but skips it while the module
// has no .proto files yet (buf fails on an empty module). `breaking` is also
// skipped while main has no .proto files.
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

// `breaking` compares with a git ref: main by default, or the `ref=` given in
// --against (CI passes the commit before the push). Until that ref has a
// .proto there is nothing to break (buf fails on an empty module), so the
// first proto change skips it.
if (args[0] === 'breaking') {
	const ref = args.join(' ').match(/[#,]ref=([^,"\s]+)/)?.[1] ?? 'main';
	const tree = spawnSync('git', ['ls-tree', '-r', '--name-only', ref, '--', 'contracts/proto'], {
		cwd: '..',
		encoding: 'utf8'
	});
	if (tree.status !== 0) {
		console.error(tree.stderr);
		process.exit(tree.status ?? 1);
	}
	if (!tree.stdout.split('\n').some((path) => path.endsWith('.proto'))) {
		console.log(`buf breaking: ${ref} has no .proto files yet, skipping`);
		process.exit(0);
	}
}

const result = spawnSync('buf', args, { stdio: 'inherit', shell: process.platform === 'win32' });
process.exit(result.status ?? 1);
