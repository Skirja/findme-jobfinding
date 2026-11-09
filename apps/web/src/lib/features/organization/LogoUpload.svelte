<script lang="ts">
	import BuildingIcon from '@lucide/svelte/icons/building-2';
	import { toast } from 'svelte-sonner';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Progress } from '#lib/components/ui/progress/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import { imageProblemMessage, orgErrorMessage } from './errors';
	import { createImageUpload } from './queries';
	import { IMAGE_ACCEPT, checkImage } from './upload';

	/** Logo upload (FR-222): presign, PUT to storage, confirm; replaces the previous logo. */
	let {
		url,
		name,
		disabled = false
	}: { url: string | null; name: string; disabled?: boolean } = $props();

	const upload = createImageUpload('logo');
	let progress = $state<number | null>(null);
	let input = $state<HTMLInputElement | null>(null);

	async function picked(event: Event & { currentTarget: HTMLInputElement }) {
		const file = event.currentTarget.files?.[0];
		event.currentTarget.value = '';
		if (!file) return;
		const problem = checkImage('logo', file);
		if (problem) {
			toast.error(imageProblemMessage('logo', problem));
			return;
		}
		progress = 0;
		try {
			await upload.mutateAsync({ file, onProgress: (f) => (progress = Math.round(f * 100)) });
			toast.success(m.org_logo_done());
		} catch (err) {
			toast.error(orgErrorMessage(err));
		} finally {
			progress = null;
		}
	}
</script>

<div class="flex items-center gap-4">
	<div
		class="flex size-20 shrink-0 items-center justify-center overflow-hidden rounded-xl border bg-muted"
	>
		{#if url}
			<img src={url} alt={name} class="size-full object-contain" />
		{:else}
			<BuildingIcon class="size-8 text-muted-foreground" aria-hidden="true" />
		{/if}
	</div>
	{#if !disabled}
		<div class="flex flex-col gap-2">
			<input
				bind:this={input}
				type="file"
				accept={IMAGE_ACCEPT}
				class="sr-only"
				aria-label={m.org_logo_change()}
				onchange={picked}
			/>
			<Button
				variant="outline"
				size="sm"
				disabled={progress !== null}
				onclick={() => input?.click()}
			>
				{m.org_logo_change()}
			</Button>
			{#if progress !== null}
				<Progress value={progress} max={100} class="w-40" aria-label={m.org_uploading()} />
			{:else}
				<p class="text-xs text-muted-foreground">{m.org_logo_hint()}</p>
			{/if}
		</div>
	{/if}
</div>
