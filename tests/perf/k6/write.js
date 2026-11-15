// TC-NFR-102: critical write endpoints (POST/PATCH/DELETE) p95 < 500 ms on the perf
// dataset. Seekers save and unsave jobs (FR-321) and edit their profile (FR-213); every
// fifth virtual user is an employer moving one of its applicants along the pipeline
// (FR-337). Pacing stays under the per-user limits (save/unsave 60/min, status 60/min).
import http from 'k6/http';
import { sleep } from 'k6';
import {
	API,
	SMOKE,
	auth,
	employerPool,
	expectStatus,
	jsonHeaders,
	pick,
	seekerPool,
	setupEmployers,
	setupSeekers,
	toList
} from './lib/common.js';

export const options = {
	scenarios: SMOKE
		? { write: { executor: 'per-vu-iterations', vus: 1, iterations: 2 } }
		: {
				write: {
					executor: 'ramping-vus',
					startVUs: 0,
					stages: [
						{ duration: '1m', target: 200 },
						{ duration: '3m', target: 200 },
						{ duration: '30s', target: 0 }
					],
					gracefulRampDown: '10s'
				}
			},
	thresholds: {
		'http_req_duration{kind:write}': ['p(95)<500'],
		'http_req_failed{kind:write}': ['rate<0.01'],
		checks: ['rate>0.99']
	}
};

const write = (name) => ({ tags: { kind: 'write', name } });

/** submitted → reviewed → shortlisted → interview: forward moves every pipeline allows. */
const NEXT = { submitted: 'reviewed', reviewed: 'shortlisted', shortlisted: 'interview' };

export function setup() {
	const smokeSeekers = setupSeekers();
	const s = seekerPool({ seekers: smokeSeekers });
	// Only jobs the first seeker has not saved, so a smoke run never removes a real save.
	const list = http.get(`${API}/jobs?per_page=100`, {
		headers: auth(s[0].token),
		tags: { kind: 'setup' }
	});
	expectStatus(list, 200, 'setup search');
	const jobs = list
		.json('data')
		.filter((j) => !j.is_saved)
		.map((j) => j.id);
	const owned = toList(employerPool({ employers: setupEmployers() })).map((emp) => {
		const my = http.get(`${API}/jobs/my`, { headers: auth(emp.token), tags: { kind: 'setup' } });
		expectStatus(my, 200, 'setup my jobs');
		return { token: emp.token, jobs: my.json('data').map((j) => j.id) };
	});
	// The smoke run uses the shared demo seeker: write its own headline back unchanged.
	let keep = null;
	if (SMOKE) {
		const me = http.get(`${API}/users/profile`, {
			headers: auth(s[0].token),
			tags: { kind: 'setup' }
		});
		expectStatus(me, 200, 'setup profile');
		keep = me.json('data.headline');
	}
	return { seekers: smokeSeekers, employers: owned, jobs, keep };
}

function seekerWrites(data) {
	const seeker = pick(seekerPool(data), __VU * 11 + __ITER);
	const job = pick(data.jobs, __VU + __ITER);
	const h = { headers: auth(seeker.token) };
	const saved = http.post(`${API}/jobs/${job}/save`, null, { ...h, ...write('jobs/{id}/save') });
	expectStatus(saved, saved.status === 200 ? 200 : 201, 'save');
	expectStatus(
		http.del(`${API}/jobs/${job}/save`, null, { ...h, ...write('jobs/{id}/save DELETE') }),
		200,
		'unsave'
	);
	const headline = SMOKE ? data.keep : `Mahasiswa tingkat akhir ${__ITER % 100}`;
	expectStatus(
		http.patch(`${API}/users/profile`, JSON.stringify({ headline }), {
			headers: jsonHeaders(seeker.token),
			...write('users/profile PATCH')
		}),
		200,
		'profile'
	);
}

function employerWrites(data) {
	const emp = pick(data.employers, __VU + __ITER);
	const job = emp.jobs.length ? pick(emp.jobs, __ITER) : null;
	if (!job) return;
	const list = http.get(`${API}/jobs/${job}/applicants?per_page=20`, {
		headers: auth(emp.token),
		tags: { kind: 'setup' }
	});
	if (list.status !== 200) return;
	const target = list.json('data').find((a) => NEXT[a.status]);
	if (!target) return;
	expectStatus(
		http.patch(
			`${API}/applications/${target.id}/status`,
			JSON.stringify({ status: NEXT[target.status] }),
			{
				headers: jsonHeaders(emp.token),
				...write('applications/{id}/status PATCH')
			}
		),
		200,
		'status'
	);
}

export default function (data) {
	if (__VU % 5 === 0) employerWrites(data);
	else seekerWrites(data);
	sleep(SMOKE ? 0.5 : 3);
}
