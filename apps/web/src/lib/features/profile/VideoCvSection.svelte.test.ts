import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

// TC-USER-211 (U4, seeker-19): a picked or recorded video CV is shown for review first and is
// uploaded only when the seeker confirms; "Batal" drops it without any request. The upload
// progress is announced in steps (see announce.test.ts), not on every tick.

vi.mock('svelte-sonner', () => ({ toast: { success: vi.fn(), error: vi.fn() } }));
vi.mock('./video', async (importOriginal) => ({
	...(await importOriginal<object>()),
	readDuration: vi.fn(async () => 30)
}));

const upload = vi.hoisted(() => ({
	isPending: false,
	mutateAsync: vi.fn<
		(v: {
			file: File;
			durationSeconds: number;
			onProgress?: (f: number) => void;
		}) => Promise<unknown>
	>(async () => ({}))
}));

vi.mock('./queries', () => ({
	createVideosQuery: () => ({
		data: [],
		isPending: false,
		isError: false,
		error: null,
		refetch: async () => {}
	}),
	createVideoUpload: () => upload,
	createDeleteVideo: () => ({ isPending: false, mutateAsync: vi.fn(async () => ({})) })
}));

const { default: VideoCvSection } = await import('./VideoCvSection.svelte');
const { default: TooltipHost } = await import('./TooltipHost.testing.svelte');
const { m } = await import('#lib/paraglide/messages.js');

const clip = () =>
	new File([new Uint8Array([0x1a, 0x45, 0xdf, 0xa3, 1, 2, 3])], 'intro.webm', {
		type: 'video/webm'
	});

async function pick() {
	await render(TooltipHost, { component: VideoCvSection });
	await userEvent.upload(page.getByLabelText(m.profile_video_upload(), { exact: true }), clip());
}

beforeEach(() => {
	upload.mutateAsync.mockClear();
});

describe('TC-USER-211 video CV preview before upload', () => {
	it('TC-USER-211 shows the picked video for review and uploads nothing yet', async () => {
		await pick();
		const review = page.getByRole('region', { name: m.profile_video_preview_title() });
		await expect.element(review).toBeVisible();
		await expect.element(review).toHaveTextContent(m.profile_video_seconds({ seconds: 30 }));
		const video = review.element().querySelector('video');
		expect(video?.getAttribute('src') ?? '').toMatch(/^blob:/);
		expect(video?.hasAttribute('controls')).toBe(true);
		expect(upload.mutateAsync).not.toHaveBeenCalled();
	});

	it('TC-USER-211 uploads the reviewed video on confirm', async () => {
		await pick();
		await page.getByRole('button', { name: m.profile_video_preview_upload(), exact: true }).click();
		await expect.poll(() => upload.mutateAsync.mock.calls.length).toBe(1);
		const sent = upload.mutateAsync.mock.calls[0][0];
		expect(sent.file.name).toBe('intro.webm');
		expect(sent.durationSeconds).toBe(30);
		await expect
			.element(page.getByRole('region', { name: m.profile_video_preview_title() }))
			.not.toBeInTheDocument();
	});

	it('TC-USER-211 Batal drops the video without a request', async () => {
		await pick();
		const review = page.getByRole('region', { name: m.profile_video_preview_title() });
		await review.getByRole('button', { name: m.common_cancel(), exact: true }).click();
		await expect.element(review).not.toBeInTheDocument();
		expect(upload.mutateAsync).not.toHaveBeenCalled();
	});
});

// seeker-19 (U4): leaving the profile while recording turns the camera off and drops the take.
describe('TC-USER-211 recording ends with the section', () => {
	class FakeRecorder {
		static isTypeSupported = () => true;
		static last: FakeRecorder | null = null;
		state: 'inactive' | 'recording' = 'inactive';
		ondataavailable: ((e: { data: Blob }) => void) | null = null;
		onstop: (() => void) | null = null;
		constructor(public stream: MediaStream) {
			FakeRecorder.last = this;
		}
		start() {
			this.state = 'recording';
		}
		stop() {
			if (this.state === 'inactive') return;
			this.state = 'inactive';
			queueMicrotask(() => this.onstop?.());
		}
	}

	let stream: MediaStream;

	beforeEach(() => {
		stream = document.createElement('canvas').captureStream();
		vi.stubGlobal('MediaRecorder', FakeRecorder);
		vi.spyOn(navigator.mediaDevices, 'getUserMedia').mockResolvedValue(stream);
	});

	afterEach(() => {
		vi.unstubAllGlobals();
		vi.restoreAllMocks();
		FakeRecorder.last = null;
	});

	it('TC-USER-211 unmounting mid-recording stops the recorder and the camera', async () => {
		const created = vi.spyOn(URL, 'createObjectURL');
		const view = await render(TooltipHost, { component: VideoCvSection });
		await page.getByRole('button', { name: m.profile_video_record(), exact: true }).click();
		await expect.poll(() => FakeRecorder.last?.state).toBe('recording');
		const track = stream.getTracks()[0];
		expect(track.readyState).toBe('live');

		view.unmount();
		await expect.poll(() => FakeRecorder.last?.state).toBe('inactive');
		await expect.poll(() => track.readyState).toBe('ended');
		await new Promise((r) => setTimeout(r, 50));
		expect(created).not.toHaveBeenCalled();
	});
});
