// TC-NFR-410, TC-NFR-102: concurrent apply. 200 seekers quick-apply to the same job at the
// same instant, each sending its request twice in parallel with one Idempotency-Key
// (a double click), then once more with a new key. Expected (FR-333, FR-341):
//   - both copies answer 201 with the same application (replay), never 5xx;
//   - the new key is 409 (already applied);
//   - the job ends with exactly 200 applications and application_count = 200;
//   - p95 < 500 ms.
// Needs the perf dataset (perf-seed.sql) and minted tokens. Each run uses one of the ten
// apply-target jobs 10001..10010 that no seeded application touches: PERF_APPLY_TARGET=1..10.
import http from 'k6/http';
import { check, fail } from 'k6';
import { Counter } from 'k6/metrics';
import {
	API,
	auth,
	employerPool,
	expectStatus,
	idempotencyKey,
	seekerPool,
	uploadResume
} from './lib/common.js';

const APPLICANTS = Number(__ENV.PERF_APPLICANTS || 200);
const TARGET = Number(__ENV.PERF_APPLY_TARGET || 1);
const JOB = `0199ffff-0003-7000-8000-${String(10000 + TARGET).padStart(12, '0')}`;
// perf-seed.sql: job n belongs to company 1 + n % 50, owned by employer 1 + n % 50.
const OWNER = (10000 + TARGET) % 50;

const mismatched = new Counter('apply_replay_mismatch');

export const options = {
	setupTimeout: '10m',
	scenarios: {
		apply: { executor: 'per-vu-iterations', vus: APPLICANTS, iterations: 1, maxDuration: '2m' }
	},
	thresholds: {
		'http_req_duration{kind:apply}': ['p(95)<500'],
		'http_req_failed{kind:apply}': ['rate<0.01'],
		apply_replay_mismatch: ['count<1'],
		checks: ['rate==1']
	}
};

export function setup() {
	if (!__ENV.PERF_TOKENS) fail('apply.js needs the perf dataset and PERF_TOKENS (see ADR-0035)');
	// The last seekers of the dataset; each gets a primary resume for quick apply.
	const pool = seekerPool({});
	if (pool.length < APPLICANTS) fail(`apply.js needs ${APPLICANTS} perf seekers`);
	for (let i = pool.length - APPLICANTS; i < pool.length; i++)
		uploadResume(pool[i].token, pool[i].id);
	return {};
}

export default function (data) {
	const pool = seekerPool(data);
	const seeker = pool[pool.length - APPLICANTS + __VU - 1];
	const key = idempotencyKey(`perf-apply-${__VU}`);
	const req = {
		method: 'POST',
		url: `${API}/jobs/${JOB}/quick-apply`,
		body: null,
		params: {
			headers: auth(seeker.token, { 'Idempotency-Key': key }),
			tags: { kind: 'apply', name: 'quick-apply' }
		}
	};
	const [a, b] = http.batch([req, req]);
	expectStatus(a, 201, 'apply');
	expectStatus(b, 201, 'apply replay');
	if (a.status === 201 && b.status === 201 && a.json('data.id') !== b.json('data.id'))
		mismatched.add(1);

	const again = http.post(`${API}/jobs/${JOB}/quick-apply`, null, {
		headers: auth(seeker.token, { 'Idempotency-Key': idempotencyKey(`perf-apply-again-${__VU}`) }),
		tags: { kind: 'apply-conflict', name: 'quick-apply again' }
	});
	expectStatus(again, 409, 'second application');
}

export function teardown(data) {
	const h = { headers: auth(employerPool(data)[OWNER].token), tags: { kind: 'setup' } };
	const list = http.get(`${API}/jobs/${JOB}/applicants?per_page=1`, h);
	expectStatus(list, 200, 'applicants');
	check(list, {
		[`exactly ${APPLICANTS} applications`]: (r) => r.json('meta.total') === APPLICANTS
	});
	const job = http.get(`${API}/jobs/${JOB}`, h);
	expectStatus(job, 200, 'job');
	check(job, {
		[`application_count = ${APPLICANTS}`]: (r) => r.json('data.application_count') === APPLICANTS
	});
}
