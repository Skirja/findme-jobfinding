import { api } from '#lib/api/index.js';
import type { UploadTicket } from './types';

/**
 * Uploads follow ADR-0012: ask the User service for a presigned PUT, send the file straight to
 * object storage, then confirm the `object_key`. The limits here mirror the server's
 * (FR-202, FR-208, FR-211); the server checks size, type and magic bytes again.
 */
export type UploadKind = 'avatar' | 'resume' | 'video';

export const UPLOAD_RULES: Record<UploadKind, { maxBytes: number; types: readonly string[] }> = {
	avatar: { maxBytes: 2 * 1024 * 1024, types: ['image/jpeg', 'image/png', 'image/webp'] },
	resume: {
		maxBytes: 5 * 1024 * 1024,
		types: [
			'application/pdf',
			'application/vnd.openxmlformats-officedocument.wordprocessingml.document'
		]
	},
	video: { maxBytes: 50 * 1024 * 1024, types: ['video/mp4', 'video/webm'] }
};

/** The accept attribute of a file input for kind. */
export function acceptOf(kind: UploadKind): string {
	return UPLOAD_RULES[kind].types.join(',');
}

export type FileProblem = 'type' | 'size' | 'empty';

/** Checks a picked file before any request; null when it may be uploaded. */
export function checkFile(
	kind: UploadKind,
	file: { type: string; size: number }
): FileProblem | null {
	const rule = UPLOAD_RULES[kind];
	if (file.size === 0) return 'empty';
	if (!rule.types.includes(file.type.split(';')[0].trim().toLowerCase())) return 'type';
	if (file.size > rule.maxBytes) return 'size';
	return null;
}

/** Strips codec parameters: `video/webm;codecs=vp9` is signed as `video/webm`. */
export function baseType(type: string): string {
	return type.split(';')[0].trim().toLowerCase();
}

export class StorageUploadError extends Error {
	constructor(readonly status: number) {
		super(`storage upload failed (${status})`);
		this.name = 'StorageUploadError';
	}
}

/**
 * Sends the file to the presigned URL with the signed headers. XMLHttpRequest instead of
 * `fetch` because it reports upload progress. The URL comes from the API, never from the user.
 */
export function putToStorage(
	ticket: UploadTicket,
	file: Blob,
	onProgress?: (fraction: number) => void,
	xhrFactory: () => XMLHttpRequest = () => new XMLHttpRequest()
): Promise<void> {
	return new Promise((resolve, reject) => {
		const xhr = xhrFactory();
		xhr.open(ticket.method, ticket.url);
		for (const [name, value] of Object.entries(ticket.headers)) xhr.setRequestHeader(name, value);
		xhr.upload.onprogress = (e) => {
			if (e.lengthComputable) onProgress?.(e.loaded / e.total);
		};
		xhr.onload = () =>
			xhr.status >= 200 && xhr.status < 300
				? resolve()
				: reject(new StorageUploadError(xhr.status));
		xhr.onerror = () => reject(new StorageUploadError(0));
		xhr.send(file);
	});
}

async function presign(kind: UploadKind, file: File, type: string): Promise<UploadTicket> {
	const body = { content_type: type, content_length: file.size, file_name: file.name || kind };
	const res =
		kind === 'avatar'
			? await api.POST('/users/profile/avatar/uploads', { body })
			: kind === 'resume'
				? await api.POST('/users/profile/resumes/uploads', { body })
				: await api.POST('/users/profile/video-cvs/uploads', { body });
	if (!res.data) throw new Error('empty presign response');
	return res.data.data;
}

/** Presigns and uploads a file; resolves to the object key to confirm. */
export async function uploadToStorage(
	kind: UploadKind,
	file: File,
	onProgress?: (fraction: number) => void
): Promise<string> {
	const ticket = await presign(kind, file, baseType(file.type));
	await putToStorage(ticket, file, onProgress);
	return ticket.object_key;
}
