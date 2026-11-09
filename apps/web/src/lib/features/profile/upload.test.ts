import { describe, expect, it, vi } from 'vitest';
import {
	acceptOf,
	baseType,
	checkFile,
	mediaType,
	putToStorage,
	StorageUploadError
} from './upload';

// TC-USER-202, TC-USER-208, TC-USER-211 (web): type and size are checked before any request.
describe('checkFile', () => {
	it.each([
		['avatar', 'image/png', 1024, null],
		['avatar', 'image/gif', 1024, 'type'],
		['avatar', 'image/png', 2 * 1024 * 1024 + 1, 'size'],
		['resume', 'application/pdf', 5 * 1024 * 1024, null],
		['resume', 'application/msword', 10, 'type'],
		['video', 'video/webm;codecs=vp9', 10, null],
		['video', 'video/quicktime', 10, 'type'],
		['video', 'video/mp4', 50 * 1024 * 1024 + 1, 'size'],
		['resume', 'application/pdf', 0, 'empty']
	] as const)('%s %s %d -> %s', (kind, type, size, want) => {
		expect(checkFile(kind, { type, size })).toBe(want);
	});
	it('falls back to the extension when the browser reports no type', () => {
		const docx = { type: '', size: 10, name: 'CV Budi.DOCX' };
		expect(mediaType(docx)).toBe(
			'application/vnd.openxmlformats-officedocument.wordprocessingml.document'
		);
		expect(checkFile('resume', docx)).toBeNull();
		expect(checkFile('resume', { type: '', size: 10, name: 'cv.exe' })).toBe('type');
		expect(acceptOf('resume')).toContain('.docx');
	});
	it('signs the base media type', () => {
		expect(baseType('video/webm; codecs=vp9')).toBe('video/webm');
	});
});

class FakeXHR {
	method = '';
	url = '';
	headers: Record<string, string> = {};
	status = 200;
	body: unknown;
	upload: {
		onprogress: ((e: { lengthComputable: boolean; loaded: number; total: number }) => void) | null;
	} = {
		onprogress: null
	};
	onload: (() => void) | null = null;
	onerror: (() => void) | null = null;
	open(method: string, url: string) {
		this.method = method;
		this.url = url;
	}
	setRequestHeader(name: string, value: string) {
		this.headers[name] = value;
	}
	send(body: unknown) {
		this.body = body;
		this.upload.onprogress?.({ lengthComputable: true, loaded: 5, total: 10 });
		queueMicrotask(() => (this.status === 0 ? this.onerror?.() : this.onload?.()));
	}
}

const ticket = {
	object_key: 'user/resume/1',
	url: 'http://localhost:3900/findme-resumes/user/resume/1?X-Amz-Signature=x',
	method: 'PUT' as const,
	headers: { 'Content-Type': 'application/pdf' },
	expires_at: '2026-11-09T00:10:00Z'
};

// ADR-0012 (web): the file goes to the presigned URL with the signed headers.
describe('putToStorage', () => {
	it('PUTs with the signed headers and reports progress', async () => {
		const xhr = new FakeXHR();
		const progress = vi.fn();
		const blob = new Blob(['%PDF-1.7']);
		await putToStorage(ticket, blob, progress, () => xhr as unknown as XMLHttpRequest);
		expect(xhr.method).toBe('PUT');
		expect(xhr.url).toBe(ticket.url);
		expect(xhr.headers).toEqual(ticket.headers);
		expect(xhr.body).toBe(blob);
		expect(progress).toHaveBeenCalledWith(0.5);
	});
	it('rejects on a storage error status', async () => {
		const xhr = new FakeXHR();
		xhr.status = 403;
		await expect(
			putToStorage(ticket, new Blob(['x']), undefined, () => xhr as unknown as XMLHttpRequest)
		).rejects.toBeInstanceOf(StorageUploadError);
	});
});
