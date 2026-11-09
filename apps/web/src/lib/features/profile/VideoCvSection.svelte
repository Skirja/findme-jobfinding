<script lang="ts">
	import CircleStopIcon from '@lucide/svelte/icons/circle-stop';
	import VideoIcon from '@lucide/svelte/icons/video';
	import { toast } from 'svelte-sonner';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Progress } from '#lib/components/ui/progress/index.js';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import { profileErrorMessage } from './errors';
	import { fileProblemMessage } from './files';
	import { createDeleteVideo, createVideoUpload, createVideosQuery } from './queries';
	import SectionCard from './SectionCard.svelte';
	import { acceptOf, baseType, checkFile } from './upload';
	import { MAX_VIDEO_SECONDS, readDuration, recordingType } from './video';

	const videos = createVideosQuery();
	const upload = createVideoUpload();
	const remove = createDeleteVideo();

	let progress = $state<number | null>(null);
	let input = $state<HTMLInputElement | null>(null);
	let preview = $state<HTMLVideoElement | null>(null);
	let recorder = $state<MediaRecorder | null>(null);
	let elapsed = $state(0);
	const canRecord = typeof MediaRecorder !== 'undefined' && !!navigator.mediaDevices?.getUserMedia;

	async function send(file: File, seconds: number) {
		const problem = checkFile('video', file);
		if (problem) {
			toast.error(fileProblemMessage('video', problem));
			return;
		}
		if (seconds > MAX_VIDEO_SECONDS) {
			toast.error(m.profile_video_too_long({ max: MAX_VIDEO_SECONDS }));
			return;
		}
		progress = 0;
		try {
			await upload.mutateAsync({
				file,
				durationSeconds: Math.max(1, seconds),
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
		try {
			await send(file, await readDuration(file));
		} catch {
			toast.error(m.profile_file_type());
		}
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
		if (preview) preview.srcObject = stream;
		const chunks: Blob[] = [];
		const rec = new MediaRecorder(stream, { mimeType: type });
		const started = Date.now();
		elapsed = 0;
		const tick = setInterval(() => {
			elapsed = Math.floor((Date.now() - started) / 1000);
			if (elapsed >= MAX_VIDEO_SECONDS) rec.stop();
		}, 250);
		rec.ondataavailable = (e) => {
			if (e.data.size > 0) chunks.push(e.data);
		};
		rec.onstop = () => {
			clearInterval(tick);
			for (const track of stream.getTracks()) track.stop();
			if (preview) preview.srcObject = null;
			recorder = null;
			const seconds = Math.min(MAX_VIDEO_SECONDS, Math.ceil((Date.now() - started) / 1000));
			const mime = baseType(type);
			const file = new File(chunks, `video-cv.${mime === 'video/mp4' ? 'mp4' : 'webm'}`, {
				type: mime
			});
			void send(file, seconds);
		};
		rec.start();
		recorder = rec;
	}
</script>

<SectionCard
	id="video"
	title={m.profile_video_title()}
	description={m.profile_video_hint({ max: MAX_VIDEO_SECONDS })}
>
	{#snippet action()}
		<div class="flex flex-wrap gap-2">
			<input
				bind:this={input}
				type="file"
				accept={acceptOf('video')}
				class="sr-only"
				aria-label={m.profile_video_upload()}
				onchange={picked}
			/>
			<Button
				variant="outline"
				size="sm"
				disabled={progress !== null || recorder !== null}
				onclick={() => input?.click()}
			>
				{m.profile_video_upload()}
			</Button>
			{#if canRecord}
				{#if recorder}
					<Button variant="destructive" size="sm" onclick={() => recorder?.stop()}>
						<CircleStopIcon aria-hidden="true" />
						{m.profile_video_stop()}
					</Button>
				{:else}
					<Button size="sm" disabled={progress !== null} onclick={startRecording}>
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
			bind:this={preview}
			class={['aspect-video w-full max-w-md rounded-lg bg-black', !recorder && 'hidden']}
			autoplay
			muted
			playsinline
		></video>
		{#if recorder}
			<p class="text-sm font-medium" aria-live="polite">
				{m.profile_video_recording({ seconds: elapsed, max: MAX_VIDEO_SECONDS })}
			</p>
		{/if}
		{#if progress !== null}
			<Progress value={progress} max={100} aria-label={m.profile_uploading()} />
		{/if}
		{#if videos.isPending}
			<Loading rows={1} />
		{:else if videos.isError}
			<ErrorState error={videos.error} retry={() => videos.refetch()} />
		{:else if (videos.data ?? []).length === 0}
			<Empty title={m.profile_video_empty()} />
		{:else}
			<ul class="grid gap-4 sm:grid-cols-2">
				{#each videos.data ?? [] as v (v.id)}
					<li class="flex flex-col gap-2">
						<video
							src={v.video_url}
							onerror={() => videos.refetch()}
							controls
							preload="metadata"
							class="aspect-video w-full rounded-lg bg-black"
						>
							<track kind="captions" />
						</video>
						<div class="flex items-center justify-between text-sm">
							<span class="text-muted-foreground"
								>{m.profile_video_seconds({ seconds: v.duration_seconds })}</span
							>
							<Button
								variant="ghost"
								size="sm"
								onclick={async () => {
									try {
										await remove.mutateAsync(v.id);
										toast.success(m.profile_deleted());
									} catch (err) {
										toast.error(profileErrorMessage(err));
									}
								}}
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
