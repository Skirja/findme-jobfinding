<script lang="ts">
	import { toast } from 'svelte-sonner';
	import * as Avatar from '#lib/components/ui/avatar/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Progress } from '#lib/components/ui/progress/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import { profileErrorMessage } from './errors';
	import { fileProblemMessage } from './files';
	import { createAvatarUpload } from './queries';
	import { acceptOf, checkFile } from './upload';

	let { url, name }: { url: string | null; name: string } = $props();

	const upload = createAvatarUpload();
	let progress = $state<number | null>(null);
	let input = $state<HTMLInputElement | null>(null);
	const initials = $derived(
		name
			.split(/\s+/)
			.filter(Boolean)
			.slice(0, 2)
			.map((w) => w[0]?.toUpperCase())
			.join('')
	);

	async function picked(event: Event & { currentTarget: HTMLInputElement }) {
		const file = event.currentTarget.files?.[0];
		event.currentTarget.value = '';
		if (!file) return;
		const problem = checkFile('avatar', file);
		if (problem) {
			toast.error(fileProblemMessage('avatar', problem));
			return;
		}
		progress = 0;
		try {
			await upload.mutateAsync({ file, onProgress: (f) => (progress = Math.round(f * 100)) });
			toast.success(m.profile_avatar_done());
		} catch (err) {
			toast.error(profileErrorMessage(err));
		} finally {
			progress = null;
		}
	}
</script>

<div class="flex items-center gap-4">
	<Avatar.Root class="size-20 text-xl">
		{#if url}
			<Avatar.Image src={url} alt={m.profile_avatar_title()} />
		{/if}
		<Avatar.Fallback>{initials}</Avatar.Fallback>
	</Avatar.Root>
	<div class="flex flex-col gap-2">
		<input
			bind:this={input}
			type="file"
			accept={acceptOf('avatar')}
			class="sr-only"
			aria-label={m.profile_avatar_change()}
			onchange={picked}
		/>
		<Button variant="outline" size="sm" disabled={progress !== null} onclick={() => input?.click()}>
			{m.profile_avatar_change()}
		</Button>
		{#if progress !== null}
			<Progress value={progress} max={100} class="w-40" aria-label={m.profile_uploading()} />
		{:else}
			<p class="text-xs text-muted-foreground">{m.profile_avatar_hint()}</p>
		{/if}
	</div>
</div>
