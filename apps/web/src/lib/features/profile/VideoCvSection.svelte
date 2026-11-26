<script lang="ts">
	import CircleStopIcon from '@lucide/svelte/icons/circle-stop';
	import UploadIcon from '@lucide/svelte/icons/upload';
	import VideoIcon from '@lucide/svelte/icons/video';
	import { onDestroy, tick } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { ConfirmAction, focusAndReveal } from '#lib/components/patterns/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { ErrorState, Loading } from '#lib/components/state/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import { recordingNotice } from './announce';
	import { profileErrorMessage } from './errors';
	import { fileProblemMessage } from './files';
	import { createDeleteVideo, createVideoUpload, createVideosQuery } from './queries';
	import SectionCard from './SectionCard.svelte';
	import SectionEmpty from './SectionEmpty.svelte';
	import UploadProgress from './UploadProgress.svelte';
	import { acceptOf, baseType, checkFile } from './upload';
	import { MAX_VIDEO_SECONDS, readDuration, recordingType } from './video';
	import type { VideoCv } from './types';

	/**
	 * The video CV (FR-211). A picked or recorded video is shown for review first and uploaded
	 * only when the seeker confirms (seeker-19); deleting one asks first (H-06).
	 */
	const videos = createVideosQuery();
	const upload = createVideoUpload();
	const remove = createDeleteVideo();
	const uid = $props.id();

	let progress = $state<number | null>(null);
	let input = $state<HTMLInputElement | null>(null);
	let uploadButton = $state<HTMLButtonElement | null>(null);
	let camera = $state<HTMLVideoElement | null>(null);
	let recorder = $state<MediaRecorder | null>(null);
	let elapsed = $state(0);
	/** What the live region says while recording: only near the limit (seeker-19). */
	let notice = $state<number | null>(null);
	/** The video waiting for review, with a local object URL for the preview. */
	let draft = $state<{ file: File; seconds: number; url: string } | null>(null);
	let deleting = $state<VideoCv | null>(null);
	let deleteOpen = $state(false);
	const canRecord = typeof MediaRecorder !== 'undefined' && !!navigator.mediaDevices?.getUserMedia;
	const busy = $derived(progress !== null || recorder !== null || draft !== null);

	/** Set once the section is gone: a recording that ends afterwards is dropped, not reviewed. */
	let destroyed = false;
	/** Ends the recording in progress: stops the recorder and turns the camera off. */
	let endRecording: (() => void) | null = null;

	// Leaving the profile mid-recording turns the camera off and drops the take.
	onDestroy(() => {
		destroyed = true;
		endRecording?.();
	});

	// A preview URL is released when it is replaced or the section goes away.
	$effect(() => {
		const url = draft?.url;
		return () => {
			if (url) URL.revokeObjectURL(url);
		};
	});

	/** Checks a video and puts it up for review; nothing is uploaded yet. */
	async function review(file: File, seconds: number) {
		const problem = checkFile('video', file);
		if (problem) {
			toast.error(fileProblemMessage('video', problem));
			return;
		}
		if (seconds > MAX_VIDEO_SECONDS) {
			toast.error(m.profile_video_too_long({ max: MAX_VIDEO_SECONDS }));
			return;
		}
		draft = { file, seconds: Math.max(1, seconds), url: URL.createObjectURL(file) };
		await tick();
		focusAndReveal(`#${CSS.escape(uid)}-review-title`);
	}

	async function discard() {
		draft = null;
		await tick();
		uploadButton?.focus();
	}

	async function send() {
		const reviewed = draft;
		if (!reviewed) return;
		draft = null;
		progress = 0;
		try {
			await upload.mutateAsync({
				file: reviewed.file,
				durationSeconds: reviewed.seconds,
				onProgress: (f) => (progress = Math.round(f * 100))
			});
			toast.success(m.profile_video_done());
		} catch (err) {
			toast.error(profileErrorMessage(err));
		} finally {
			progress = null;
		}
	}

	async function picked(event: Event & { currentTarget: HTMLInputElement }) {
		const file = event.currentTarget.files?.[0];
		event.currentTarget.value = '';
		if (!file) return;
		let seconds: number;
		try {
			seconds = await readDuration(file);
		} catch {
			toast.error(m.profile_file_type());
			return;
		}
		await review(file, seconds);
	}

	async function startRecording() {
		const type = recordingType((t) => MediaRecorder.isTypeSupported(t));
		if (!type) {
			toast.error(m.profile_video_unsupported());
			return;
		}
		let stream: MediaStream;
		try {
			stream = await navigator.mediaDevices.getUserMedia({ video: true, audio: true });
		} catch {
			toast.error(m.profile_video_permission());
			return;
		}
		// The section went away while the browser asked for the camera.
		if (destroyed) {
			for (const track of stream.getTracks()) track.stop();
			return;
		}
		if (camera) camera.srcObject = stream;
		const chunks: Blob[] = [];
		const rec = new MediaRecorder(stream, { mimeType: type });
		const started = Date.now();
		elapsed = 0;
		notice = null;
		const tickTimer = setInterval(() => {
			elapsed = Math.floor((Date.now() - started) / 1000);
			notice = recordingNotice(elapsed, MAX_VIDEO_SECONDS) ?? notice;
			if (elapsed >= MAX_VIDEO_SECONDS) rec.stop();
		}, 250);
		rec.ondataavailable = (e) => {
			if (e.data.size > 0) chunks.push(e.data);
		};
		endRecording = () => {
			clearInterval(tickTimer);
			for (const track of stream.getTracks()) track.stop();
			if (rec.state !== 'inactive') rec.stop();
		};
		rec.onstop = () => {
			clearInterval(tickTimer);
			for (const track of stream.getTracks()) track.stop();
			endRecording = null;
			if (destroyed) return;
			if (camera) camera.srcObject = null;
			recorder = null;
			notice = null;
			const seconds = Math.min(MAX_VIDEO_SECONDS, Math.ceil((Date.now() - started) / 1000));
			const mime = baseType(type);
			const file = new File(chunks, `video-cv.${mime === 'video/mp4' ? 'mp4' : 'webm'}`, {
				type: mime
			});
			void review(file, seconds);
		};
		rec.start();
		recorder = rec;
	}

	function askDelete(video: VideoCv) {
		deleting = video;
		deleteOpen = true;
	}

	async function confirmDelete() {
		if (!deleting) return;
		await remove.mutateAsync(deleting.id);
		toast.success(m.profile_deleted());
	}

	function videoName(seconds: number): string {
		return `${m.profile_video_title()} · ${m.profile_video_seconds({ seconds })}`;
	}
</script>

<SectionCard
	id="video"
	title={m.profile_video_title()}
	description={m.profile_video_hint({ max: MAX_VIDEO_SECONDS })}
>
	{#snippet action()}
		<div class="flex flex-wrap gap-2">
			<!-- The visible button opens the picker; the input itself stays out of the tab order. -->
			<input
				bind:this={input}
				type="file"
				tabindex="-1"
				accept={acceptOf('video')}
				class="sr-only"
				aria-label={m.profile_video_upload()}
				onchange={picked}
			/>
			<Button
				variant="outline"
				bind:ref={uploadButton}
				disabled={busy}
				onclick={() => input?.click()}
			>
				<UploadIcon aria-hidden="true" />
				{m.profile_video_upload()}
			</Button>
			{#if canRecord}
				{#if recorder}
					<Button variant="destructive" onclick={() => recorder?.stop()}>
						<CircleStopIcon aria-hidden="true" />
						{m.profile_video_stop()}
					</Button>
				{:else}
					<Button disabled={busy} onclick={startRecording}>
						<VideoIcon aria-hidden="true" />
						{m.profile_video_record()}
					</Button>
				{/if}
			{/if}
		</div>
	{/snippet}
	<div class="flex flex-col gap-3">
		<!-- Live camera preview while recording; muted to avoid feedback. -->
		<video
			bind:this={camera}
			class={['aspect-video w-full max-w-md rounded-shape-lg bg-black', !recorder && 'hidden']}
			autoplay
			muted
			playsinline
		></video>
		{#if recorder}
			<p class="text-label-lg tabular-nums">
				{m.profile_video_recording({ seconds: elapsed, max: MAX_VIDEO_SECONDS })}
			</p>
		{/if}
		<p class="sr-only" aria-live="polite">
			{notice !== null ? m.profile_video_left({ seconds: notice }) : ''}
		</p>
		{#if draft}
			<section
				aria-labelledby="{uid}-review-title"
				class="flex flex-col gap-3 rounded-shape-lg bg-surface-container-low p-4"
			>
				<h3 id="{uid}-review-title" class="text-title-md text-on-surface">
					{m.profile_video_preview_title()}
				</h3>
				<p class="text-body-md text-on-surface-variant">{m.profile_video_preview_hint()}</p>
				<video
					src={draft.url}
					controls
					playsinline
					preload="metadata"
					class="aspect-video w-full max-w-md rounded-shape-lg bg-black"
				>
					<track kind="captions" />
				</video>
				<p class="text-body-sm text-on-surface-variant">
					{m.profile_video_seconds({ seconds: draft.seconds })}
				</p>
				<div class="flex flex-col-reverse gap-2 sm:flex-row">
					<Button variant="outline" onclick={discard}>{m.common_cancel()}</Button>
					<Button onclick={send}>
						<UploadIcon aria-hidden="true" />
						{m.profile_video_preview_upload()}
					</Button>
				</div>
			</section>
		{/if}
		{#if progress !== null}
			<UploadProgress value={progress} />
		{/if}
		{#if videos.isPending}
			<Loading rows={1} />
		{:else if videos.isError}
			<ErrorState error={videos.error} retry={() => videos.refetch()} headingLevel={3} />
		{:else if (videos.data ?? []).length === 0}
			{#if !draft}
				<SectionEmpty title={m.profile_video_empty()} />
			{/if}
		{:else}
			<ul class="grid gap-4 sm:grid-cols-2">
				{#each videos.data ?? [] as v (v.id)}
					<li class="flex flex-col gap-2">
						<video
							src={v.video_url}
							onerror={() => videos.refetch()}
							controls
							preload="metadata"
							class="aspect-video w-full rounded-shape-lg bg-black"
						>
							<track kind="captions" />
						</video>
						<div class="flex items-center justify-between text-body-md">
							<span class="text-on-surface-variant"
								>{m.profile_video_seconds({ seconds: v.duration_seconds })}</span
							>
							<Button
								variant="ghost"
								size="sm"
								aria-label={m.profile_delete_named({ name: videoName(v.duration_seconds) })}
								onclick={() => askDelete(v)}
							>
								{m.profile_delete()}
							</Button>
						</div>
					</li>
				{/each}
			</ul>
		{/if}
	</div>
</SectionCard>

<ConfirmAction
	bind:open={deleteOpen}
	title={m.profile_video_delete_title()}
	objectName={deleting ? videoName(deleting.duration_seconds) : ''}
	description={m.profile_video_delete_body()}
	confirmLabel={m.profile_video_delete_confirm()}
	pendingLabel={m.common_deleting()}
	variant="destructive"
	onconfirm={confirmDelete}
	focusAfter={() => '#video h2'}
/>
