import { api } from '#lib/api/index.js';
import { mediaType, putToStorage } from '#lib/features/profile/upload.js';

/**
 * The student ID card or other evidence of an affiliation (FR-803, ADR-0012, ADR-0022): JPG,
 * PNG, WebP or PDF of at most 5 MB. Presign, PUT to storage; the affiliation request then
 * confirms the key. The server checks size, type and magic bytes again.
 */
export const EVIDENCE_MAX_MB = 5;
export const EVIDENCE_MAX_BYTES = EVIDENCE_MAX_MB * 1024 * 1024;
export const EVIDENCE_TYPES: readonly string[] = [
	'image/jpeg',
	'image/png',
	'image/webp',
	'application/pdf'
];
export const EVIDENCE_ACCEPT = [...EVIDENCE_TYPES, '.jpg', '.jpeg', '.png', '.webp', '.pdf'].join(
	','
);

export type EvidenceProblem = 'type' | 'size' | 'empty';

/** Checks a picked file before any request; null when it may be uploaded. */
export function checkEvidence(file: {
	type: string;
	size: number;
	name?: string;
}): EvidenceProblem | null {
	if (file.size === 0) return 'empty';
	if (!EVIDENCE_TYPES.includes(mediaType(file))) return 'type';
	if (file.size > EVIDENCE_MAX_BYTES) return 'size';
	return null;
}

/** Presigns and uploads the evidence; resolves to the object key to send. */
export async function uploadEvidence(
	file: File,
	onProgress?: (fraction: number) => void
): Promise<string> {
	const res = await api.POST('/users/student-affiliations/evidence/uploads', {
		body: {
			content_type: mediaType(file),
			content_length: file.size,
			file_name: file.name || 'evidence'
		}
	});
	if (!res.data) throw new Error('empty presign response');
	const ticket = res.data.data;
	await putToStorage(ticket, file, onProgress);
	return ticket.object_key;
}
