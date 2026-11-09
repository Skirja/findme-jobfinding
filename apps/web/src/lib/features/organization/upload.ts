import { api } from '#lib/api/index.js';
import { mediaType, putToStorage } from '#lib/features/profile/upload.js';

/**
 * Organization images follow ADR-0012 like the profile uploads: presign with the Job service,
 * PUT to object storage, then confirm. The limits mirror the server (FR-222: logo 2 MB,
 * FR-223: photos 5 MB; jpg, png or webp); the server checks size, type and magic bytes again.
 */
export type ImageKind = 'logo' | 'photo';

export const IMAGE_TYPES: readonly string[] = ['image/jpeg', 'image/png', 'image/webp'];

export const IMAGE_MAX_BYTES: Record<ImageKind, number> = {
	logo: 2 * 1024 * 1024,
	photo: 5 * 1024 * 1024
};

/** The accept attribute of an image input. */
export const IMAGE_ACCEPT = [...IMAGE_TYPES, '.jpg', '.jpeg', '.png', '.webp'].join(',');

/** At most this many photos per organization (FR-223). */
export const MAX_PHOTOS = 10;

export type ImageProblem = 'type' | 'size' | 'empty';

/** Checks a picked image before any request; null when it may be uploaded. */
export function checkImage(
	kind: ImageKind,
	file: { type: string; size: number; name?: string }
): ImageProblem | null {
	if (file.size === 0) return 'empty';
	if (!IMAGE_TYPES.includes(mediaType(file))) return 'type';
	if (file.size > IMAGE_MAX_BYTES[kind]) return 'size';
	return null;
}

/** Presigns and uploads an image; resolves to the object key to confirm. */
export async function uploadImage(
	kind: ImageKind,
	file: File,
	onProgress?: (fraction: number) => void
): Promise<string> {
	const body = {
		content_type: mediaType(file),
		content_length: file.size,
		file_name: file.name || kind
	};
	const res =
		kind === 'logo'
			? await api.POST('/organizations/me/logo/uploads', { body })
			: await api.POST('/organizations/me/photos/uploads', { body });
	if (!res.data) throw new Error('empty presign response');
	const ticket = res.data.data;
	await putToStorage(ticket, file, onProgress);
	return ticket.object_key;
}
