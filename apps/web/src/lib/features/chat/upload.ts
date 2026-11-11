import { api } from '#lib/api/index.js';
import { mediaType, putToStorage } from '#lib/features/profile/upload.js';

/**
 * Chat attachments (FR-404, ADR-0023 §9): JPG, PNG, WebP, PDF or DOCX of at most 5 MB. Presign,
 * PUT to storage, then send a `file` message with the object key; the server checks size, type
 * and magic bytes again.
 */
export const ATTACHMENT_MAX_MB = 5;
export const ATTACHMENT_MAX_BYTES = ATTACHMENT_MAX_MB * 1024 * 1024;
export const ATTACHMENT_TYPES: readonly string[] = [
	'image/jpeg',
	'image/png',
	'image/webp',
	'application/pdf',
	'application/vnd.openxmlformats-officedocument.wordprocessingml.document'
];
export const ATTACHMENT_ACCEPT = [
	...ATTACHMENT_TYPES,
	'.jpg',
	'.jpeg',
	'.png',
	'.webp',
	'.pdf',
	'.docx'
].join(',');

export type AttachmentProblem = 'type' | 'size' | 'empty';

/** Checks a picked file before any request; null when it may be uploaded. */
export function checkAttachment(file: {
	type: string;
	size: number;
	name?: string;
}): AttachmentProblem | null {
	if (file.size === 0) return 'empty';
	if (!ATTACHMENT_TYPES.includes(mediaType(file))) return 'type';
	if (file.size > ATTACHMENT_MAX_BYTES) return 'size';
	return null;
}

/** Presigns and uploads an attachment; resolves to the key of the `file` message. */
export async function uploadAttachment(
	conversationId: string,
	file: File,
	onProgress?: (fraction: number) => void
): Promise<string> {
	const res = await api.POST('/chat/conversations/{conversation_id}/attachments', {
		params: { path: { conversation_id: conversationId } },
		body: {
			content_type: mediaType(file),
			content_length: file.size,
			file_name: file.name || 'file'
		}
	});
	if (!res.data) throw new Error('empty presign response');
	const ticket = res.data.data;
	await putToStorage(ticket, file, onProgress);
	return ticket.object_key;
}
