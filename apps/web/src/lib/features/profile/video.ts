/** Video CV helpers (FR-211: MP4 or WebM, at most 60 seconds). */
export const MAX_VIDEO_SECONDS = 60;

/** Reads a video file's duration in whole seconds (rounded up) from its metadata. */
export function readDuration(file: Blob): Promise<number> {
	return new Promise((resolve, reject) => {
		const url = URL.createObjectURL(file);
		const video = document.createElement('video');
		video.preload = 'metadata';
		video.onloadedmetadata = () => {
			URL.revokeObjectURL(url);
			const d = video.duration;
			if (Number.isFinite(d) && d > 0) resolve(Math.ceil(d));
			else reject(new Error('unknown duration'));
		};
		video.onerror = () => {
			URL.revokeObjectURL(url);
			reject(new Error('unreadable video'));
		};
		video.src = url;
	});
}

/** The first recording type this browser supports, or null. */
export function recordingType(isSupported: (t: string) => boolean): string | null {
	for (const t of [
		'video/webm;codecs=vp9,opus',
		'video/webm;codecs=vp8,opus',
		'video/webm',
		'video/mp4'
	]) {
		if (isSupported(t)) return t;
	}
	return null;
}
