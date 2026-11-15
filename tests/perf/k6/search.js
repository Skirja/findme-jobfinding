// TC-NFR-101, TC-NFR-106, TC-NFR-109: job search (FR-311..FR-314) at a constant 100
// requests/second (load profile) over the 10k-job perf dataset, p95 < 200 ms end to end.
// Keywords, typos (trigram), filters, sorts and deep pages are mixed; the search is
// signed in, as most searches are, so the per-user limiter keys spread over the seekers.
import http from 'k6/http';
import { API, SMOKE, auth, expectStatus, pick, seekerPool, setupSeekers } from './lib/common.js';

const QUERIES = [
	'q=intern',
	'q=frontend%20developer',
	'q=engneer', // typo: trigram similarity still finds "engineer" (FR-318)
	'q=data%20analyst&sort=relevance',
	'q=flutter&is_remote=true',
	'location_city=Bandung&employment_type=internship',
	'experience_level=entry_level&salary_min=5000000&sort=salary:desc',
	'location_province=DKI%20Jakarta&sort=posted_at:desc',
	'employment_type=full_time&page=5',
	'q=marketing&employment_type=internship&location_city=Surabaya',
	'per_page=100',
	'page=40&per_page=20'
];

export const options = {
	scenarios: SMOKE
		? { search: { executor: 'per-vu-iterations', vus: 1, iterations: QUERIES.length } }
		: {
				search: {
					executor: 'constant-arrival-rate',
					rate: 100,
					timeUnit: '1s',
					duration: '3m',
					preAllocatedVUs: 100,
					maxVUs: 400
				}
			},
	thresholds: {
		'http_req_duration{kind:search}': ['p(95)<200'],
		'http_req_failed{kind:search}': ['rate<0.01'],
		checks: ['rate>0.99'],
		// The arrival rate must be met: dropped iterations mean the service fell behind.
		...(SMOKE ? {} : { dropped_iterations: ['count<1'] })
	}
};

export function setup() {
	return { seekers: setupSeekers() };
}

export default function (data) {
	const n = __ITER + __VU * 13;
	const seeker = pick(seekerPool(data), n);
	const res = http.get(`${API}/jobs?${pick(QUERIES, n)}`, {
		headers: auth(seeker.token),
		tags: { kind: 'search', name: 'jobs' }
	});
	expectStatus(res, 200, 'search');
}
