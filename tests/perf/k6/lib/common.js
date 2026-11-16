// Shared k6 helpers for the Q3 performance gate (ADR-0035). Run every script through
// `node tests/perf/scripts/run-k6.mjs <script>`, which starts the grafana/k6 image with
// this directory mounted at /perf and the environment below.
import { check, fail } from 'k6';
import http from 'k6/http';
import { SharedArray } from 'k6/data';

/** The gateway as seen from the k6 container. */
export const BASE = __ENV.PERF_BASE_URL || 'http://host.docker.internal:8080';
export const API = `${BASE}/api/v1`;
/** `smoke` (1 VU, a few iterations, safe on the shared stack) or `load` (the NFR run). */
export const PROFILE = __ENV.PERF_PROFILE || 'smoke';
export const SMOKE = PROFILE === 'smoke';

/** Presigned URLs name the browser-facing S3 endpoint; the container reaches it here. */
const S3_FROM = __ENV.PERF_S3_FROM || 'http://localhost:3900';
const S3_TO = __ENV.PERF_S3_TO || 'http://host.docker.internal:3900';

/**
 * The minted perf tokens (5 050 JWTs, a few MB). A SharedArray is parsed once and shared
 * read-only by every VU; a plain open() in the init context would be parsed again in each
 * VU, and returning the list from setup() would copy it into each VU too. So setup()
 * returns only small data and the scripts read the accounts through seekerPool() and
 * employerPool().
 */
export const PERF_TOKENS = Boolean(__ENV.PERF_TOKENS);
const sharedSeekers = PERF_TOKENS
	? new SharedArray('perf-seekers', () => JSON.parse(open(__ENV.PERF_TOKENS)).seekers)
	: null;
const sharedEmployers = PERF_TOKENS
	? new SharedArray('perf-employers', () => JSON.parse(open(__ENV.PERF_TOKENS)).employers)
	: null;

/**
 * For setup(): nothing with the perf tokens (the VUs read the SharedArray), otherwise the
 * S1 demo seeker signed in for a smoke run without the perf dataset.
 */
export function setupSeekers() {
	return PERF_TOKENS ? null : [{ id: null, token: login('seeker@findme.local') }];
}

export function setupEmployers() {
	return PERF_TOKENS
		? null
		: [{ id: null, organization_id: null, token: login('employer@findme.local') }];
}

/** The seekers a VU uses: the perf SharedArray, or the smoke list setup() returned. */
export function seekerPool(data) {
	return sharedSeekers || data.seekers;
}

export function employerPool(data) {
	return sharedEmployers || data.employers;
}

/** Signs in through the API (10/min per IP: smoke only). */
export function login(email) {
	const res = http.post(
		`${API}/auth/login`,
		JSON.stringify({ email, password: __ENV.PERF_DEMO_PASSWORD || 'DemoPass123!' }),
		{ headers: { 'Content-Type': 'application/json' }, tags: { kind: 'setup' } }
	);
	if (res.status !== 200) fail(`login ${email}: HTTP ${res.status} ${res.body}`);
	return res.json('data.access_token');
}

export function auth(token, extra = {}) {
	return { Authorization: `Bearer ${token}`, ...extra };
}

export function jsonHeaders(token, extra = {}) {
	return { ...auth(token, extra), 'Content-Type': 'application/json' };
}

/** Records a check on the status; failed checks fail the run through `checks` thresholds. */
export function expectStatus(res, want, label) {
	return check(res, { [`${label} → ${want}`]: (r) => r.status === want });
}

/** A minimal one-page PDF that passes the magic-byte check and has extractable text. */
export function makePdf(text) {
	const content = `BT /F1 12 Tf 72 760 Td (${text}) Tj ET`;
	const objs = [
		'<< /Type /Catalog /Pages 2 0 R >>',
		'<< /Type /Pages /Kids [3 0 R] /Count 1 >>',
		'<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>',
		`<< /Length ${content.length} >>\nstream\n${content}\nendstream`,
		'<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>'
	];
	let out = '%PDF-1.4\n';
	const offsets = [];
	objs.forEach((o, i) => {
		offsets.push(out.length);
		out += `${i + 1} 0 obj\n${o}\nendobj\n`;
	});
	const xref = out.length;
	out += `xref\n0 ${objs.length + 1}\n0000000000 65535 f \n`;
	for (const off of offsets) out += `${String(off).padStart(10, '0')} 00000 n \n`;
	out += `trailer\n<< /Size ${objs.length + 1} /Root 1 0 R >>\nstartxref\n${xref}\n%%EOF\n`;
	return out;
}

/**
 * Uploads a resume the way the web app does (presign → PUT → confirm, ADR-0012) and
 * returns its id. The PUT goes to S3_TO with the presigned Host kept, so the signature
 * still matches.
 */
export function uploadResume(token, label) {
	const pdf = makePdf(`Perf Seeker ${label} Go SQL Svelte TypeScript Docker`);
	const size = pdf.length;
	const ticket = http.post(
		`${API}/users/profile/resumes/uploads`,
		JSON.stringify({
			content_type: 'application/pdf',
			content_length: size,
			file_name: 'cv-perf.pdf'
		}),
		{ headers: jsonHeaders(token), tags: { kind: 'setup' } }
	);
	if (ticket.status !== 201) fail(`resume upload ticket: HTTP ${ticket.status} ${ticket.body}`);
	const t = ticket.json('data');
	const target = t.url.replace(S3_FROM, S3_TO);
	const host = t.url.replace(/^https?:\/\/([^/]+).*$/, '$1');
	const put = http.put(target, pdf, {
		headers: { ...t.headers, Host: host },
		tags: { kind: 'setup' }
	});
	if (put.status !== 200) fail(`resume PUT: HTTP ${put.status} ${put.body}`);
	const confirm = http.post(
		`${API}/users/profile/resumes`,
		JSON.stringify({ object_key: t.object_key, is_primary: true }),
		{ headers: jsonHeaders(token), tags: { kind: 'setup' } }
	);
	if (confirm.status !== 201) fail(`resume confirm: HTTP ${confirm.status} ${confirm.body}`);
	return confirm.json('data.id');
}

/** A random-enough idempotency key (k6 has no crypto.randomUUID in every version). */
export function idempotencyKey(prefix) {
	return `${prefix}-${Date.now()}-${Math.floor(Math.random() * 1e9)}`;
}

/** Copies a pool (a SharedArray has index access only) for the small lists setup() maps. */
export function toList(pool) {
	const out = [];
	for (let i = 0; i < pool.length; i++) out.push(pool[i]);
	return out;
}

export function pick(list, i) {
	return list[i % list.length];
}
