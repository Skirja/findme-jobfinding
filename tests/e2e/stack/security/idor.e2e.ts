import { expect, test, type APIRequestContext, type APIResponse } from '@playwright/test';
import {
	ACCOUNTS,
	bearer,
	login,
	operations,
	pdfBytes,
	registerSeeker,
	retry429,
	sample,
	upload,
	webmBytes,
	type Session
} from './api';

// Q2 security gate (ADR-0034): own versus other resource (IDOR, ASVS V8.2.2). For every
// operation that takes the id of a user-owned resource, a caller of the same role who does
// not own it is refused with 403 or 404 (404 when the API hides existence), and the owner
// then still sees the resource unchanged. Seeded resources (seed S8, S11, S13, S16, S17) are
// only read; resources the test writes belong to a fresh seeker and are removed at the end.

const SEEDED = {
	application: '01990000-0000-7000-8000-000000000801', // seeker@ → employer@ job 711
	employerJob: '01990000-0000-7000-8000-000000000711', // employer@ (FINDME Demo Tech)
	employerOwnerMember: '01990000-0000-7000-8000-000000000311',
	conversation: '01990000-0000-7000-8000-000000001101', // seeker@ ↔ employer@
	invoice: '01990000-0000-7000-8000-000000001801', // talent.employer@ (Pro)
	affiliation: '01990000-0000-7000-8000-000000001001' // pending at campus@
};

function body(op: string): unknown {
	const o = operations().find((x) => x.id === op);
	if (!o?.body) throw new Error(`no body for ${op}`);
	return sample(o.body.schema);
}

async function expectRefused(res: APIResponse, what: string) {
	expect([403, 404], `${what} → ${res.status()} ${await res.text()}`).toContain(res.status());
}

async function json<T>(res: APIResponse, what: string): Promise<T> {
	expect(res.ok(), `${what} → ${res.status()} ${await res.text()}`).toBeTruthy();
	return ((await res.json()) as { data: T }).data;
}

async function attack(
	request: APIRequestContext,
	attacker: Session,
	method: string,
	url: string,
	data?: unknown
): Promise<APIResponse> {
	return retry429(() =>
		request.fetch(url, { method, headers: bearer(attacker), data, maxRedirects: 0 })
	);
}

test.describe.configure({ mode: 'serial' });

let owner: Session; // fresh seeker, writes its own resources
let seeker: Session; // seeker@ (seeded resources)
let otherSeeker: Session; // andi@
let employer: Session; // employer@
let otherEmployer: Session; // talent.employer@
let campus: Session; // campus@
let otherCampus: Session; // pending.campus@

test.beforeAll(async ({ request }) => {
	// Seven sign-ins: the login limit (10/min per IP) may make some of them wait.
	test.setTimeout(240_000);
	owner = await registerSeeker(request, 'idor');
	seeker = await login(request, ACCOUNTS.seeker);
	otherSeeker = await login(request, ACCOUNTS.seekerB);
	employer = await login(request, ACCOUNTS.employer);
	otherEmployer = await login(request, ACCOUNTS.employerB);
	campus = await login(request, ACCOUNTS.campus);
	otherCampus = await login(request, ACCOUNTS.campusB);
});

test('TC-SEC-205 IDOR seeker profile sub-resources of another seeker', async ({ request }) => {
	test.setTimeout(120_000);
	const kinds = [
		{ path: 'educations', create: 'createEducation', update: 'updateEducation' },
		{ path: 'experiences', create: 'createExperience', update: 'updateExperience' },
		{ path: 'portfolios', create: 'createPortfolio', update: 'updatePortfolio' }
	];
	for (const k of kinds) {
		const base = `/api/v1/users/profile/${k.path}`;
		const created = await json<{ id: string }>(
			await request.post(base, { headers: bearer(owner), data: body(k.create) }),
			`create ${k.path}`
		);
		const before = await json<{ id: string }[]>(
			await request.get(base, { headers: bearer(owner) }),
			`list ${k.path}`
		);
		await expectRefused(
			await attack(request, otherSeeker, 'PATCH', `${base}/${created.id}`, body(k.update)),
			`other seeker PATCH ${k.path}`
		);
		await expectRefused(
			await attack(request, otherSeeker, 'DELETE', `${base}/${created.id}`),
			`other seeker DELETE ${k.path}`
		);
		const after = await json<{ id: string }[]>(
			await request.get(base, { headers: bearer(owner) }),
			`list ${k.path}`
		);
		expect(after).toEqual(before);
		expect(
			(await request.delete(`${base}/${created.id}`, { headers: bearer(owner) })).ok()
		).toBeTruthy();
	}

	// Skills: the owner adds a master skill; another seeker cannot change or remove it.
	const skills = await json<{ id: string }[]>(
		await request.get('/api/v1/users/skills', { headers: bearer(owner), params: { q: 'a' } }),
		'search skills'
	);
	expect(skills.length).toBeGreaterThan(0);
	const added = await json<{ id: string }>(
		await request.post('/api/v1/users/profile/skills', {
			headers: bearer(owner),
			data: { skill_id: skills[0].id, level: 'beginner' }
		}),
		'add skill'
	);
	await expectRefused(
		await attack(request, otherSeeker, 'PATCH', `/api/v1/users/profile/skills/${added.id}`, {
			level: 'expert'
		}),
		'other seeker PATCH skill'
	);
	await expectRefused(
		await attack(request, otherSeeker, 'DELETE', `/api/v1/users/profile/skills/${added.id}`),
		'other seeker DELETE skill'
	);
	const mine = await json<{ id: string; level: string }[]>(
		await request.get('/api/v1/users/profile/skills', { headers: bearer(owner) }),
		'list skills'
	);
	expect(mine.find((s) => s.id === added.id)?.level).toBe('beginner');
});

test('TC-SEC-205 IDOR resumes and video CVs of another seeker', async ({ request }) => {
	test.setTimeout(120_000);
	const resume = await upload(request, owner.token, {
		ticketPath: '/api/v1/users/profile/resumes/uploads',
		confirmPath: '/api/v1/users/profile/resumes',
		bytes: pdfBytes(),
		contentType: 'application/pdf',
		fileName: 'cv-q2.pdf'
	});
	const r = await json<{ id: string }>(resume.confirm as APIResponse, 'confirm resume');
	const video = await upload(request, owner.token, {
		ticketPath: '/api/v1/users/profile/video-cvs/uploads',
		confirmPath: '/api/v1/users/profile/video-cvs',
		bytes: webmBytes(),
		contentType: 'video/webm',
		fileName: 'intro.webm',
		confirmBody: { duration_seconds: 10 }
	});
	const v = await json<{ id: string }>(video.confirm as APIResponse, 'confirm video');

	const resumeBase = '/api/v1/users/profile/resumes';
	await expectRefused(
		await attack(request, otherSeeker, 'PATCH', `${resumeBase}/${r.id}/primary`),
		'other seeker primary resume'
	);
	await expectRefused(
		await attack(request, otherSeeker, 'POST', `${resumeBase}/${r.id}/parse`),
		'other seeker parse resume'
	);
	await expectRefused(
		await attack(request, otherSeeker, 'DELETE', `${resumeBase}/${r.id}`),
		'other seeker delete resume'
	);
	await expectRefused(
		await attack(request, otherSeeker, 'DELETE', `/api/v1/users/profile/video-cvs/${v.id}`),
		'other seeker delete video'
	);
	// The other seeker cannot confirm the owner's uploaded object as its own either.
	const stolen = await attack(request, otherSeeker, 'POST', resumeBase, {
		object_key: resume.objectKey
	});
	expect([404, 422], `confirm a foreign object key → ${stolen.status()}`).toContain(
		stolen.status()
	);

	const resumes = await json<{ id: string }[]>(
		await request.get(resumeBase, { headers: bearer(owner) }),
		'list resumes'
	);
	expect(resumes.map((x) => x.id)).toContain(r.id);
	const videos = await json<{ id: string }[]>(
		await request.get('/api/v1/users/profile/video-cvs', { headers: bearer(owner) }),
		'list videos'
	);
	expect(videos.map((x) => x.id)).toContain(v.id);
	expect(
		(await request.delete(`${resumeBase}/${r.id}`, { headers: bearer(owner) })).ok()
	).toBeTruthy();
	expect(
		(
			await request.delete(`/api/v1/users/profile/video-cvs/${v.id}`, { headers: bearer(owner) })
		).ok()
	).toBeTruthy();
});

test('TC-SEC-205 IDOR saved searches of another seeker', async ({ request }) => {
	const created = await json<{ id: string }>(
		await request.post('/api/v1/saved-searches', {
			headers: bearer(owner),
			data: body('createSavedSearch')
		}),
		'create saved search'
	);
	await expectRefused(
		await attack(
			request,
			otherSeeker,
			'PATCH',
			`/api/v1/saved-searches/${created.id}`,
			body('updateSavedSearch')
		),
		'other seeker PATCH saved search'
	);
	await expectRefused(
		await attack(request, otherSeeker, 'DELETE', `/api/v1/saved-searches/${created.id}`),
		'other seeker DELETE saved search'
	);
	const list = await json<{ id: string }[]>(
		await request.get('/api/v1/saved-searches', { headers: bearer(owner) }),
		'list saved searches'
	);
	expect(list.map((s) => s.id)).toContain(created.id);
	expect(
		(await request.delete(`/api/v1/saved-searches/${created.id}`, { headers: bearer(owner) })).ok()
	).toBeTruthy();
});

test('TC-SEC-205 IDOR applications, notifications, AI results and invitations of another seeker', async ({
	request
}) => {
	test.setTimeout(120_000);
	const app = SEEDED.application;
	await expectRefused(
		await attack(request, otherSeeker, 'GET', `/api/v1/applications/${app}`),
		'other seeker application'
	);
	await expectRefused(
		await attack(request, otherSeeker, 'GET', `/api/v1/applications/${app}/resume`),
		'other seeker application resume'
	);

	const notes = await json<{ id: string; read_at: string | null }[]>(
		await request.get('/api/v1/notifications', { headers: bearer(seeker) }),
		'notifications'
	);
	expect(notes.length).toBeGreaterThan(0);
	const note = notes[0];
	await expectRefused(
		await attack(request, otherSeeker, 'POST', `/api/v1/notifications/${note.id}/read`),
		'other user marks a notification read'
	);
	await expectRefused(
		await attack(request, otherSeeker, 'DELETE', `/api/v1/notifications/${note.id}`),
		'other user deletes a notification'
	);
	const notesAfter = await json<{ id: string; read_at: string | null }[]>(
		await request.get('/api/v1/notifications', { headers: bearer(seeker) }),
		'notifications'
	);
	expect(notesAfter.find((n) => n.id === note.id)?.read_at).toBe(note.read_at);

	const paths = await json<{ id: string }[]>(
		await request.get('/api/v1/ai/career-paths', { headers: bearer(seeker) }),
		'career paths'
	);
	expect(paths.length).toBeGreaterThan(0);
	await expectRefused(
		await attack(request, otherSeeker, 'GET', `/api/v1/ai/career-paths/${paths[0].id}`),
		'other seeker career path'
	);

	const recs = await json<{ id: string }[]>(
		await request.get('/api/v1/ai/recommendations', { headers: bearer(seeker) }),
		'recommendations'
	);
	expect(recs.length).toBeGreaterThan(0);
	await expectRefused(
		await attack(request, otherSeeker, 'POST', `/api/v1/ai/recommendations/${recs[0].id}/dismiss`),
		'other seeker dismisses a recommendation'
	);
	const recsAfter = await json<{ id: string }[]>(
		await request.get('/api/v1/ai/recommendations', { headers: bearer(seeker) }),
		'recommendations'
	);
	expect(recsAfter.map((r) => r.id)).toContain(recs[0].id);

	const assessments = await json<{ id: string }[]>(
		await request.get('/api/v1/ai/assessments', { headers: bearer(seeker) }),
		'assessments'
	);
	expect(assessments.length).toBeGreaterThan(0);
	await expectRefused(
		await attack(request, otherSeeker, 'POST', `/api/v1/ai/assessments/${assessments[0].id}/start`),
		'other seeker starts an assessment'
	);

	const invitations = await json<{ id: string; status: string }[]>(
		await request.get('/api/v1/talent-pool/invitations', { headers: bearer(seeker) }),
		'invitations'
	);
	expect(invitations.length).toBeGreaterThan(0);
	await expectRefused(
		await attack(
			request,
			otherSeeker,
			'PATCH',
			`/api/v1/talent-pool/invitations/${invitations[0].id}`,
			{
				status: 'declined'
			}
		),
		'other seeker answers an invitation'
	);
	const invitationsAfter = await json<{ id: string; status: string }[]>(
		await request.get('/api/v1/talent-pool/invitations', { headers: bearer(seeker) }),
		'invitations'
	);
	expect(invitationsAfter.find((i) => i.id === invitations[0].id)?.status).toBe(
		invitations[0].status
	);
});

test('TC-SEC-205 IDOR conversations of other participants', async ({ request }) => {
	const conv = SEEDED.conversation;
	const before = await json<unknown[]>(
		await request.get(`/api/v1/chat/conversations/${conv}/messages`, { headers: bearer(seeker) }),
		'messages'
	);
	for (const intruder of [otherSeeker, otherEmployer]) {
		const base = `/api/v1/chat/conversations/${conv}`;
		await expectRefused(await attack(request, intruder, 'GET', base), 'intruder conversation');
		await expectRefused(
			await attack(request, intruder, 'GET', `${base}/messages`),
			'intruder messages'
		);
		await expectRefused(
			await attack(request, intruder, 'POST', `${base}/messages`, {
				type: 'text',
				content: 'Q2 intruder'
			}),
			'intruder sends'
		);
		await expectRefused(
			await attack(request, intruder, 'POST', `${base}/attachments`, {
				content_type: 'application/pdf',
				content_length: 100,
				file_name: 'x.pdf'
			}),
			'intruder attachment'
		);
		for (const action of ['read', 'archive', 'block']) {
			await expectRefused(
				await attack(request, intruder, 'POST', `${base}/${action}`),
				`intruder ${action}`
			);
		}
	}
	const after = await json<unknown[]>(
		await request.get(`/api/v1/chat/conversations/${conv}/messages`, { headers: bearer(seeker) }),
		'messages'
	);
	expect(after).toEqual(before);
});

test('TC-SEC-205 IDOR jobs, applicants and members of another organization', async ({
	request
}) => {
	test.setTimeout(120_000);
	const job = SEEDED.employerJob;
	const before = await json<{ title: string; status: string }>(
		await request.get(`/api/v1/jobs/${job}`, { headers: bearer(employer) }),
		'own job'
	);
	const base = `/api/v1/jobs/${job}`;
	await expectRefused(await attack(request, otherEmployer, 'GET', base), 'other org job');
	await expectRefused(
		await attack(request, otherEmployer, 'PATCH', base, { title: 'Q2 hijacked title' }),
		'other org PATCH job'
	);
	for (const action of ['publish', 'close', 'duplicate']) {
		await expectRefused(
			await attack(request, otherEmployer, 'POST', `${base}/${action}`),
			`other org ${action}`
		);
	}
	await expectRefused(
		await attack(request, otherEmployer, 'GET', `${base}/applicants`),
		'other org applicants'
	);
	await expectRefused(await attack(request, otherEmployer, 'DELETE', base), 'other org DELETE job');
	const after = await json<{ title: string; status: string }>(
		await request.get(`/api/v1/jobs/${job}`, { headers: bearer(employer) }),
		'own job'
	);
	expect({ title: after.title, status: after.status }).toEqual({
		title: before.title,
		status: before.status
	});

	const app = SEEDED.application;
	const appBefore = await json<{ status: string }>(
		await request.get(`/api/v1/applications/${app}`, { headers: bearer(seeker) }),
		'application'
	);
	await expectRefused(
		await attack(request, otherEmployer, 'PATCH', `/api/v1/applications/${app}/status`, {
			status: 'rejected'
		}),
		'other org status change'
	);
	const bulk = await attack(request, otherEmployer, 'PATCH', '/api/v1/applications/bulk-status', {
		application_ids: [app],
		status: 'rejected'
	});
	expect(bulk.status(), `other org bulk status → ${bulk.status()}`).not.toBe(200);
	await expectRefused(
		await attack(request, otherEmployer, 'GET', `/api/v1/applications/${app}/resume`),
		'other org applicant resume'
	);
	const appAfter = await json<{ status: string }>(
		await request.get(`/api/v1/applications/${app}`, { headers: bearer(seeker) }),
		'application'
	);
	expect(appAfter.status).toBe(appBefore.status);

	await expectRefused(
		await attack(
			request,
			otherEmployer,
			'DELETE',
			`/api/v1/organizations/me/members/${SEEDED.employerOwnerMember}`
		),
		'other org removes a member'
	);
	const members = await json<{ id: string }[]>(
		await request.get('/api/v1/organizations/me/members', { headers: bearer(employer) }),
		'members'
	);
	expect(members.map((m) => m.id)).toContain(SEEDED.employerOwnerMember);

	await expectRefused(
		await attack(request, employer, 'GET', `/api/v1/payment/invoices/${SEEDED.invoice}`),
		'other org invoice'
	);
});

test('TC-SEC-205 IDOR student affiliations of another campus', async ({ request }) => {
	const id = SEEDED.affiliation;
	const base = `/api/v1/campus/student-affiliations/${id}`;
	await expectRefused(await attack(request, otherCampus, 'GET', `${base}/evidence`), 'evidence');
	await expectRefused(await attack(request, otherCampus, 'POST', `${base}/verify`), 'verify');
	await expectRefused(
		await attack(request, otherCampus, 'POST', `${base}/reject`, { reason: 'Q2 intruder' }),
		'reject'
	);
	const students = await json<{ id: string; status: string }[]>(
		await request.get('/api/v1/campus/students', {
			headers: bearer(campus),
			params: { status: 'pending' }
		}),
		'students'
	);
	expect(students.find((s) => s.id === id)?.status).toBe('pending');
});
