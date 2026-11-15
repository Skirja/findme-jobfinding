// Mints RS256 access tokens for the perf accounts of perf-seed.sql (ADR-0035) with the
// DEV-ONLY Auth signing key (secrets/jwt-private.pem), so a k6 run does not sign in
// thousands of users through the 10/min login limit (NFR-210). The kid is looked up in
// the gateway's JWKS, so a token only verifies when this key is the one Auth serves.
// The tokens carry the claims Auth issues (ADR-0009): iss, aud, sub, sid, role, iat,
// nbf, exp. They live 15 minutes (NFR-202): mint right before a run.
//
//   node tests/perf/scripts/mint-tokens.mjs [--base http://localhost:8080] [--seekers 5000]
//
// Writes tests/perf/.tokens.json (gitignored).
import { createPrivateKey, createPublicKey, createSign, randomUUID } from 'node:crypto';
import { readFileSync, writeFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { parseArgs } from 'node:util';

const here = dirname(fileURLToPath(import.meta.url));
const root = resolve(here, '../../..');
const { values } = parseArgs({
	options: {
		base: { type: 'string', default: process.env.PERF_BASE_URL ?? 'http://localhost:8080' },
		seekers: { type: 'string', default: '5000' },
		employers: { type: 'string', default: '50' },
		key: { type: 'string', default: resolve(root, 'secrets', 'jwt-private.pem') },
		out: { type: 'string', default: resolve(here, '..', '.tokens.json') }
	}
});

const perfId = (kind, n) => `0199ffff-${kind}-7000-8000-${String(n).padStart(12, '0')}`;
const b64url = (buf) => Buffer.from(buf).toString('base64url');

const privateKey = createPrivateKey(readFileSync(values.key));
const jwk = createPublicKey(privateKey).export({ format: 'jwk' });

const jwks = await fetch(`${values.base}/.well-known/jwks.json`).then((r) => {
	if (!r.ok) throw new Error(`JWKS: HTTP ${r.status}`);
	return r.json();
});
const served = jwks.keys.find((k) => k.n === jwk.n && k.e === jwk.e);
if (!served) {
	console.error('the gateway JWKS does not serve secrets/jwt-private.pem: tokens would not verify');
	process.exit(1);
}

const now = Math.floor(Date.now() / 1000);
function mint(sub, role) {
	const header = { alg: 'RS256', typ: 'JWT', kid: served.kid };
	const claims = {
		iss: 'findme-auth',
		aud: ['findme-api'],
		sub,
		sid: randomUUID(),
		role,
		iat: now,
		nbf: now,
		exp: now + 15 * 60
	};
	const input = `${b64url(JSON.stringify(header))}.${b64url(JSON.stringify(claims))}`;
	const signature = createSign('RSA-SHA256').update(input).sign(privateKey);
	return `${input}.${b64url(signature)}`;
}

const seekers = [];
for (let n = 1; n <= Number(values.seekers); n++) {
	seekers.push({ id: perfId('0000', n), token: mint(perfId('0000', n), 'seeker') });
}
const employers = [];
for (let n = 1; n <= Number(values.employers); n++) {
	employers.push({
		id: perfId('0001', n),
		organization_id: perfId('0002', n),
		token: mint(perfId('0001', n), 'employer')
	});
}
writeFileSync(
	values.out,
	JSON.stringify({ minted_at: new Date(now * 1000).toISOString(), seekers, employers })
);
console.log(
	`wrote ${seekers.length} seeker and ${employers.length} employer tokens to ${values.out}`
);
