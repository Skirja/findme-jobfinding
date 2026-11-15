import { expect, type APIResponse } from '@playwright/test';
import {
	bearer,
	errorCode,
	pdfBytes,
	pngBytes,
	registerSeeker,
	upload,
	type Session,
	test
} from './api';

// Q2 security gate (ADR-0034): upload abuse (NFR-211, ASVS V5). Uploads go through a
// presigned PUT bound to the declared type and size, and confirm checks the stored bytes by
// size and magic, never by the declared type or the file name (API.md §1.8).

const RESUME = {
	ticketPath: '/api/v1/users/profile/resumes/uploads',
	confirmPath: '/api/v1/users/profile/resumes'
};
const AVATAR = {
	ticketPath: '/api/v1/users/profile/avatar/uploads',
	confirmPath: '/api/v1/users/profile/avatar'
};
const HTML = Buffer.from(
	'<!doctype html><html><body><script>alert(document.domain)</script></body></html>'
);

let seeker: Session;

test.beforeAll(async ({ request }) => {
	test.setTimeout(120_000);
	seeker = await registerSeeker(request, 'upload');
});

async function resumeCount(request: Parameters<typeof upload>[0]): Promise<number> {
	const res = await request.get(RESUME.confirmPath, { headers: bearer(seeker) });
	return ((await res.json()) as { data: unknown[] }).data.length;
}

async function expectCode(res: APIResponse | undefined, status: number, code?: string) {
	expect(res, 'response').toBeDefined();
	const r = res as APIResponse;
	expect(r.status(), await r.text()).toBe(status);
	if (code) expect(await errorCode(r)).toBe(code);
}

test('TC-SEC-211 a type or size outside the allowlist gets no upload ticket', async ({
	request
}) => {
	for (const [contentType, fileName] of [
		['text/html', 'cv.html'],
		['application/x-msdownload', 'cv.exe'],
		['image/svg+xml', 'cv.svg']
	]) {
		const r = await upload(request, seeker.token, {
			...RESUME,
			bytes: HTML,
			contentType,
			fileName
		});
		expect(r.put, `${contentType} got a ticket`).toBeUndefined();
		expect(r.ticket.status(), `${contentType} → ${r.ticket.status()}`).toBe(422);
	}
	const big = await upload(request, seeker.token, {
		...RESUME,
		bytes: pdfBytes(),
		contentType: 'application/pdf',
		fileName: 'big.pdf',
		declaredLength: 5 * 1024 * 1024 + 1
	});
	expect(big.put).toBeUndefined();
	expect(big.ticket.status()).toBe(422);
	const avatar = await upload(request, seeker.token, {
		...AVATAR,
		bytes: pngBytes(),
		contentType: 'image/png',
		fileName: 'a.png',
		declaredLength: 2 * 1024 * 1024 + 1
	});
	expect(avatar.put).toBeUndefined();
	expect(avatar.ticket.status()).toBe(422);
});

test('TC-SEC-211 the storage refuses a body larger than declared or of another type', async ({
	request
}) => {
	const ticket = await request.post(RESUME.ticketPath, {
		headers: bearer(seeker),
		data: { content_type: 'application/pdf', content_length: 200, file_name: 'cv.pdf' }
	});
	expect(ticket.status()).toBe(201);
	const t = (
		(await ticket.json()) as {
			data: { url: string; method: string; headers: Record<string, string>; object_key: string };
		}
	).data;
	const oversize = await request.fetch(t.url, {
		method: t.method,
		headers: t.headers,
		data: Buffer.concat([pdfBytes(), Buffer.alloc(10_000, 0x20)])
	});
	expect(oversize.ok(), `oversize PUT → ${oversize.status()}`).toBeFalsy();
	const otherType = await request.fetch(t.url, {
		method: t.method,
		headers: { ...t.headers, 'Content-Type': 'text/html' },
		data: Buffer.alloc(200, 0x20)
	});
	expect(otherType.ok(), `retyped PUT → ${otherType.status()}`).toBeFalsy();
	const before = await resumeCount(request);
	const confirm = await request.post(RESUME.confirmPath, {
		headers: bearer(seeker),
		data: { object_key: t.object_key }
	});
	expect(confirm.ok(), `confirm without a stored object → ${confirm.status()}`).toBeFalsy();
	expect(await resumeCount(request)).toBe(before);
});

test('TC-SEC-211 confirm checks the magic bytes, not the declared type or name', async ({
	request
}) => {
	const before = await resumeCount(request);
	for (const [bytes, label] of [
		[HTML, 'HTML declared as PDF'],
		[Buffer.concat([Buffer.from('MZ\x90\x00', 'latin1'), Buffer.alloc(400)]), 'EXE as PDF'],
		[pngBytes(), 'PNG as PDF']
	] as const) {
		const r = await upload(request, seeker.token, {
			...RESUME,
			bytes,
			contentType: 'application/pdf',
			fileName: 'cv.pdf'
		});
		expect(r.put?.ok(), `${label}: PUT`).toBeTruthy();
		await expectCode(r.confirm, 422, 'INVALID_FILE');
	}
	expect(await resumeCount(request)).toBe(before);
});

test('TC-SEC-211 a ticket confirms once and the stored file is renamed', async ({ request }) => {
	const r = await upload(request, seeker.token, {
		...RESUME,
		bytes: pdfBytes(),
		contentType: 'application/pdf',
		fileName: '..\\..\\evil<script>.pdf'
	});
	await expectCode(r.confirm, 201);
	const created = ((await (r.confirm as APIResponse).json()) as { data: { id: string } }).data;
	expect(r.objectKey).not.toContain('evil');
	expect(r.objectKey).not.toContain('..');
	const again = await request.post(RESUME.confirmPath, {
		headers: bearer(seeker),
		data: { object_key: r.objectKey }
	});
	expect(again.status()).toBe(422);
	expect(await errorCode(again)).toBe('UPLOAD_NOT_FOUND');
	expect(
		(await request.delete(`${RESUME.confirmPath}/${created.id}`, { headers: bearer(seeker) })).ok()
	).toBeTruthy();
});

test('TC-SEC-211 a polyglot image is stored and served as an image only', async ({ request }) => {
	// Valid PNG magic followed by an HTML document: accepted as a PNG, and it must never be
	// served as HTML.
	const polyglot = Buffer.concat([pngBytes(64), HTML]);
	const r = await upload(request, seeker.token, {
		...AVATAR,
		bytes: polyglot,
		contentType: 'image/png',
		fileName: 'avatar.png'
	});
	await expectCode(r.confirm, 200);
	const profile = (
		(await (await request.get('/api/v1/users/profile', { headers: bearer(seeker) })).json()) as {
			data: { avatar_url: string | null };
		}
	).data;
	expect(profile.avatar_url).toBeTruthy();
	const served = await request.get(profile.avatar_url as string);
	expect(served.status()).toBe(200);
	expect(served.headers()['content-type']).toBe('image/png');

	// The same bytes declared as another allowed image type are refused: the magic must be
	// of the declared type, so a file is never stored or served as a type it is not.
	const relabelled = await upload(request, seeker.token, {
		...AVATAR,
		bytes: polyglot,
		contentType: 'image/jpeg',
		fileName: 'avatar.jpg'
	});
	await expectCode(relabelled.confirm, 422, 'INVALID_FILE');
});
