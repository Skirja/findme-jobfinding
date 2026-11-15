// TC-NFR-101, TC-NFR-105: critical read endpoints (GET) p95 < 200 ms on the perf dataset
// (10k jobs, 50k applications), with up to 1000 concurrent users (load profile).
// A virtual user is a seeker or, one in ten, an employer, browsing with a 3 s think time.
import http from 'k6/http';
import { group, sleep } from 'k6';
import {
	API,
	SMOKE,
	auth,
	employerPool,
	expectStatus,
	pick,
	seekerPool,
	setupEmployers,
	setupSeekers,
	toList
} from './lib/common.js';

const KEYWORDS = [
	'intern',
	'engineer',
	'data',
	'designer',
	'flutter',
	'marketing',
	'golang',
	'analyst'
];
const CITIES = ['Bandung', 'Surabaya', 'Yogyakarta', 'Medan'];

export const options = {
	scenarios: SMOKE
		? { browse: { executor: 'per-vu-iterations', vus: 1, iterations: 2 } }
		: {
				browse: {
					executor: 'ramping-vus',
					startVUs: 0,
					stages: [
						{ duration: '1m', target: 300 },
						{ duration: '1m', target: 1000 },
						{ duration: '3m', target: 1000 },
						{ duration: '30s', target: 0 }
					],
					gracefulRampDown: '10s'
				}
			},
	thresholds: {
		'http_req_duration{kind:read}': ['p(95)<200'],
		'http_req_failed{kind:read}': ['rate<0.01'],
		checks: ['rate>0.99']
	}
};

export function setup() {
	const e = toList(employerPool({ employers: setupEmployers() }));
	const list = http.get(`${API}/jobs?per_page=50`, { tags: { kind: 'setup' } });
	expectStatus(list, 200, 'setup search');
	const jobs = list.json('data').map((j) => ({ id: j.id, slug: j.slug, org: j.organization.slug }));
	// Employer reads need their own jobs: take one per employer.
	const owned = e.map((emp) => {
		const my = http.get(`${API}/jobs/my?per_page=1`, {
			headers: auth(emp.token),
			tags: { kind: 'setup' }
		});
		expectStatus(my, 200, 'setup my jobs');
		const first = my.json('data')[0];
		return { token: emp.token, job: first ? first.id : null };
	});
	return { seekers: setupSeekers(), employers: owned, jobs };
}

const read = (name) => ({ tags: { kind: 'read', name } });

export default function (data) {
	const vu = __VU;
	const it = __ITER;
	if (vu % 10 === 0) {
		const emp = pick(data.employers, vu + it);
		group('employer', () => {
			expectStatus(
				http.get(`${API}/jobs/my`, { headers: auth(emp.token), ...read('jobs/my') }),
				200,
				'jobs/my'
			);
			if (emp.job) {
				expectStatus(
					http.get(`${API}/jobs/${emp.job}/applicants?per_page=20`, {
						headers: auth(emp.token),
						...read('jobs/{id}/applicants')
					}),
					200,
					'applicants'
				);
			}
			expectStatus(
				http.get(`${API}/organizations/me`, {
					headers: auth(emp.token),
					...read('organizations/me')
				}),
				200,
				'organizations/me'
			);
		});
	} else {
		const seeker = pick(seekerPool(data), vu * 7 + it);
		const h = { headers: auth(seeker.token) };
		const job = pick(data.jobs, vu + it);
		group('seeker', () => {
			const q = pick(KEYWORDS, vu + it);
			expectStatus(
				http.get(`${API}/jobs?q=${q}&per_page=20`, { ...h, ...read('jobs?q') }),
				200,
				'search'
			);
			expectStatus(
				http.get(
					`${API}/jobs?location_city=${pick(CITIES, it)}&employment_type=internship&sort=posted_at:desc`,
					{
						...h,
						...read('jobs?filters')
					}
				),
				200,
				'search filters'
			);
			expectStatus(
				http.get(`${API}/public/jobs/${job.slug}`, { ...h, ...read('public/jobs/{slug}') }),
				200,
				'job detail'
			);
			expectStatus(
				http.get(`${API}/organizations/by-slug/${job.org}`, {
					...h,
					...read('organizations/by-slug')
				}),
				200,
				'organization'
			);
			expectStatus(
				http.get(`${API}/categories`, { ...h, ...read('categories') }),
				200,
				'categories'
			);
			expectStatus(
				http.get(`${API}/applications?per_page=20`, { ...h, ...read('applications') }),
				200,
				'my applications'
			);
			expectStatus(
				http.get(`${API}/saved-jobs`, { ...h, ...read('saved-jobs') }),
				200,
				'saved jobs'
			);
			expectStatus(
				http.get(`${API}/users/profile`, { ...h, ...read('users/profile') }),
				200,
				'profile'
			);
			expectStatus(
				http.get(`${API}/notifications?per_page=20`, { ...h, ...read('notifications') }),
				200,
				'notifications'
			);
		});
	}
	sleep(SMOKE ? 0.5 : 3);
}
