// Q2 security gate scans (ADR-0034, ai_docs/security-review.md). Read-only: it builds and
// changes nothing.
//
//   node scripts/security-scan.mjs [govulncheck] [audit] [trivy] [gitleaks] [logs]
//
// Without arguments every scan runs. Exit code 1 when any scan reports an unaddressed high or
// critical finding (or a leaked secret).
// - govulncheck: every Go module of go.work (go run, pinned version).
// - audit:       pnpm audit, failing on high and critical (production and dev dependencies).
// - trivy:       the local FINDME images (findme-<component>:<tag>, default tag `dev`), with
//                the Trivy docker image and the reviewed .trivyignore.
// - gitleaks:    the git history of the repository, with the gitleaks docker image and
//                .gitleaks.toml.
// - logs:        the logs of the running FINDME containers, searched for credentials (JWTs,
//                bearer tokens, refresh cookies, presigned signatures, one-time tokens in
//                URLs, the seeded passwords).
import { spawnSync } from 'node:child_process';
import { existsSync, readFileSync } from 'node:fs';
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const ROOT = resolve(dirname(fileURLToPath(import.meta.url)), '..');
const GOVULNCHECK = 'golang.org/x/vuln/cmd/govulncheck@v1.9.0';
const TRIVY = process.env.TRIVY_IMAGE ?? 'aquasec/trivy:0.69.3';
const GITLEAKS = process.env.GITLEAKS_IMAGE ?? 'zricethezav/gitleaks:v8.24.3';
const IMAGE_TAG = process.env.FINDME_IMAGE_TAG ?? 'dev';
const COMPONENTS = ['auth', 'user', 'job', 'chat', 'payment', 'ai', 'admin', 'notification', 'web'];

const results = [];

function run(cmd, args, opts = {}) {
	const r = spawnSync(cmd, args, {
		cwd: ROOT,
		encoding: 'utf8',
		maxBuffer: 256 * 1024 * 1024,
		env: { ...process.env, MSYS_NO_PATHCONV: '1' },
		...opts
	});
	return { status: r.status ?? 1, out: `${r.stdout ?? ''}${r.stderr ?? ''}`, error: r.error };
}

function report(name, ok, detail) {
	results.push({ name, ok });
	console.log(`${ok ? 'PASS' : 'FAIL'}  ${name}${detail ? `\n${detail}` : ''}`);
}

function goModules() {
	const work = readFileSync(join(ROOT, 'go.work'), 'utf8');
	return [...work.matchAll(/^\s+\.\/(\S+)\s*$/gm)].map((m) => m[1]);
}

function govulncheck() {
	for (const mod of goModules()) {
		const r = run('go', ['run', GOVULNCHECK, './...'], { cwd: join(ROOT, mod) });
		const vulns = [...r.out.matchAll(/^Vulnerability #\d+: (\S+)/gm)].map((m) => m[1]);
		report(`govulncheck ${mod}`, r.status === 0, r.status === 0 ? '' : vulns.join(', ') || r.out);
	}
}

function audit() {
	const r = run('pnpm', ['audit', '--audit-level', 'high', '--json'], { shell: true });
	let counts = {};
	try {
		counts = JSON.parse(r.out.slice(r.out.indexOf('{'))).metadata?.vulnerabilities ?? {};
	} catch {
		report('pnpm audit', false, r.out.slice(0, 2000));
		return;
	}
	const bad = (counts.high ?? 0) + (counts.critical ?? 0);
	report('pnpm audit', bad === 0, JSON.stringify(counts));
}

function dockerVolume(path) {
	// Docker Desktop on Windows takes a drive path with forward slashes.
	return path.replace(/\\/g, '/');
}

function trivy() {
	for (const c of COMPONENTS) {
		const image = `findme-${c}:${IMAGE_TAG}`;
		if (run('docker', ['image', 'inspect', image]).status !== 0) {
			report(`trivy ${image}`, false, 'image not found: build it first');
			continue;
		}
		const r = run('docker', [
			'run',
			'--rm',
			'-v',
			'/var/run/docker.sock:/var/run/docker.sock',
			'-v',
			'findme-trivy-cache:/root/.cache',
			'-v',
			`${dockerVolume(join(ROOT, '.trivyignore'))}:/work/.trivyignore:ro`,
			TRIVY,
			'image',
			'--skip-version-check',
			'--scanners',
			'vuln',
			'--severity',
			'HIGH,CRITICAL',
			'--ignorefile',
			'/work/.trivyignore',
			'--exit-code',
			'1',
			image
		]);
		const totals = [...r.out.matchAll(/^Total: .*$/gm)].map((m) => m[0]).join('\n');
		report(`trivy ${image}`, r.status === 0, r.status === 0 ? '' : totals || r.out.slice(-3000));
	}
}

function gitleaks() {
	// A git worktree keeps its .git elsewhere: scan the common repository it belongs to.
	const common = run('git', ['rev-parse', '--path-format=absolute', '--git-common-dir']).out.trim();
	const repo = dirname(common);
	const r = run('docker', [
		'run',
		'--rm',
		'-v',
		`${dockerVolume(repo)}:/repo:ro`,
		'-v',
		`${dockerVolume(join(ROOT, '.gitleaks.toml'))}:/config/.gitleaks.toml:ro`,
		GITLEAKS,
		'git',
		'/repo',
		'--config',
		'/config/.gitleaks.toml',
		'--redact',
		'--no-banner',
		'--log-opts=--all'
	]);
	report('gitleaks (git history)', r.status === 0, r.status === 0 ? '' : r.out.slice(-3000));
}

const LEAK_PATTERNS = [
	['JWT', /eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}/],
	['bearer token', /Bearer [A-Za-z0-9._~+/-]{16,}/],
	['refresh cookie', /findme_rt=[A-Za-z0-9_-]{8,}/],
	['presigned signature', /X-Amz-Signature=[0-9a-f]{16,}/i],
	['one-time token in a URL', /[?&](token|ticket|code|state)=[A-Za-z0-9_-]{12,}/],
	['seeded password', /DemoPass123!|SecurePass123!/],
	['private key', /-----BEGIN [A-Z ]*PRIVATE KEY-----/]
];

function logs() {
	const names = run('docker', ['ps', '--format', '{{.Names}}'])
		.out.split(/\r?\n/)
		.filter((n) => n.startsWith('findme-'));
	if (names.length === 0) {
		report('log leakage', false, 'no running findme-* container');
		return;
	}
	for (const name of names) {
		const r = run('docker', ['logs', name]);
		const hits = LEAK_PATTERNS.filter(([, re]) => re.test(r.out)).map(([label]) => label);
		report(`log leakage ${name}`, hits.length === 0, hits.join(', '));
	}
}

const SCANS = { govulncheck, audit, trivy, gitleaks, logs };
const wanted = process.argv.slice(2);
for (const name of wanted.length ? wanted : Object.keys(SCANS)) {
	if (!SCANS[name]) {
		console.error(`unknown scan ${name}; choose from ${Object.keys(SCANS).join(', ')}`);
		process.exit(2);
	}
	console.log(`\n== ${name}`);
	SCANS[name]();
}
if (!existsSync(join(ROOT, '.trivyignore'))) console.warn('.trivyignore is missing');
const failed = results.filter((r) => !r.ok);
console.log(`\n${results.length - failed.length} passed, ${failed.length} failed`);
process.exit(failed.length ? 1 : 0);
