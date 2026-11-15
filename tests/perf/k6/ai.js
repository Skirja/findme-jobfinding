// TC-NFR-103: AI latency, measured apart from the API run because the provider dominates
// it. Resume analysis (FR-611) and job recommendations (FR-601) must answer within 5 s
// at p95. 20 perf seekers each analyze their uploaded resume and read their
// recommendations every 10 s for 3 minutes (the analyze limit is 10/min per user).
// The result depends on AI_PROVIDER: run it once with the configured provider (openai)
// for the gate; the stub run only proves the service path (ADR-0035).
import http from 'k6/http';
import { fail, sleep } from 'k6';
import exec from 'k6/execution';
import { API, auth, expectStatus, jsonHeaders, seekerPool, uploadResume } from './lib/common.js';

const USERS = Number(__ENV.PERF_AI_USERS || 20);

export const options = {
	setupTimeout: '5m',
	scenarios: {
		ai: { executor: 'constant-vus', vus: USERS, duration: __ENV.PERF_AI_DURATION || '3m' }
	},
	thresholds: {
		'http_req_duration{kind:ai}': ['p(95)<5000'],
		'http_req_failed{kind:ai}': ['rate<0.01'],
		checks: ['rate>0.99']
	}
};

export function setup() {
	if (!__ENV.PERF_TOKENS) fail('ai.js needs the perf dataset and PERF_TOKENS (see ADR-0035)');
	// Seekers 4001..4000+USERS: apart from apply.js (the last 200) and ws.js (the first 250).
	const pool = seekerPool({});
	if (pool.length < 4000 + USERS) fail(`ai.js needs ${4000 + USERS} perf seekers`);
	const resumes = [];
	for (let i = 0; i < USERS; i++)
		resumes.push(uploadResume(pool[4000 + i].token, pool[4000 + i].id));
	return { resumes };
}

export default function (data) {
	const i = exec.vu.idInTest - 1;
	const user = { token: seekerPool(data)[4000 + i].token, resume: data.resumes[i] };
	expectStatus(
		http.post(`${API}/ai/resume-analyze`, JSON.stringify({ resume_id: user.resume }), {
			headers: jsonHeaders(user.token),
			tags: { kind: 'ai', name: 'resume-analyze' },
			timeout: '30s'
		}),
		200,
		'resume analyze'
	);
	expectStatus(
		http.get(`${API}/ai/recommendations`, {
			headers: auth(user.token),
			tags: { kind: 'ai', name: 'recommendations' },
			timeout: '30s'
		}),
		200,
		'recommendations'
	);
	sleep(10);
}
