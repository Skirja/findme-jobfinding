// Generates the DEV-ONLY RS256 signing key of the Auth service at
// secrets/jwt-private.pem (FINDME_AUTH_JWT_PRIVATE_KEY_PATH). Production
// keys are generated and stored as secrets in D1; see services/auth/README.md
// for the rotation procedure.
//
//   node scripts/gen-jwt-key.mjs              write a new key (refuses to overwrite)
//   node scripts/gen-jwt-key.mjs --if-missing do nothing when the key exists
import { generateKeyPairSync } from 'node:crypto';
import { existsSync, mkdirSync, writeFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = resolve(dirname(fileURLToPath(import.meta.url)), '..');
const target = resolve(root, 'secrets', 'jwt-private.pem');

if (existsSync(target)) {
	if (process.argv.includes('--if-missing')) {
		process.exit(0);
	}
	console.error(`${target} exists; move it to jwt-previous.pem first to rotate`);
	process.exit(1);
}

const { privateKey } = generateKeyPairSync('rsa', { modulusLength: 2048 });
mkdirSync(dirname(target), { recursive: true });
// Readable by the distroless nonroot user of the auth container, which runs
// with another uid than the developer. Dev only: secrets/ is gitignored.
writeFileSync(target, privateKey.export({ type: 'pkcs8', format: 'pem' }), { mode: 0o644 });
console.log(`wrote ${target}`);
