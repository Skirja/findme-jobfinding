<script lang="ts">
	import ImagePlusIcon from '@lucide/svelte/icons/image-plus';
	import Trash2Icon from '@lucide/svelte/icons/trash-2';
	import { toast } from 'svelte-sonner';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Progress } from '#lib/components/ui/progress/index.js';
	import { Empty } from '#lib/components/state/index.js';
	import SectionCard from '#lib/features/profile/SectionCard.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { imageProblemMessage, orgErrorMessage } from './errors';
	import { createDeletePhoto, createImageUpload } from './queries';
	import type { Organization } from './types';
	import { IMAGE_ACCEPT, MAX_PHOTOS, checkImage } from './upload';

	/** Photo gallery (FR-223): up to 10 images; managers add and delete. */
	let { organization, canEdit }: { organization: Organization; canEdit: boolean } = $props();

	const upload = createImageUpload('photo');
	const remove = createDeletePhoto();
	let progress = $state<number | null>(null);
	let input = $state<HTMLInputElement | null>(null);
	const full = $derived(organization.photos.length >= MAX_PHOTOS);

	async function picked(event: Event & { currentTarget: HTMLInputElement }) {
		const file = event.currentTarget.files?.[0];
		event.currentTarget.value = '';
		if (!file) return;
		const problem = checkImage('photo', file);
		if (problem) {
			toast.error(imageProblemMessage('photo', problem));
			return;
		}
		progress = 0;
		try {
			await upload.mutateAsync({ file, onProgress: (f) => (progress = Math.round(f * 100)) });
			toast.success(m.org_photo_added());
		} catch (err) {
			toast.error(orgErrorMessage(err));
		} finally {
			progress = null;
		}
	}

	async function del(id: string) {
		try {
			await remove.mutateAsync(id);
			toast.success(m.org_photo_deleted());
		} catch (err) {
			toast.error(orgErrorMessage(err));
		}
	}
</script>

<SectionCard
	id="photos"
	title={m.org_photos_title()}
	description={m.org_photos_desc({ max: MAX_PHOTOS })}
>
	{#snippet action()}
		{#if canEdit}
			<input
				bind:this={input}
				type="file"
				accept={IMAGE_ACCEPT}
				class="sr-only"
				aria-label={m.org_photos_add()}
				onchange={picked}
			/>
			<Button
				variant="outline"
				size="sm"
				disabled={full || progress !== null}
				onclick={() => input?.click()}
			>
				<ImagePlusIcon aria-hidden="true" />
				{full ? m.org_photos_full() : m.org_photos_add()}
			</Button>
		{/if}
	{/snippet}
	{#if progress !== null}
		<Progress value={progress} max={100} class="mb-4" aria-label={m.org_uploading()} />
	{/if}
	{#if organization.photos.length === 0}
		<Empty title={m.org_photos_empty()} />
	{:else}
		<ul class="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4">
			{#each organization.photos as photo, i (photo.id)}
				<li class="group relative aspect-video overflow-hidden rounded-lg border bg-muted">
					<img
						src={photo.url}
						alt={m.org_photo_alt({ n: i + 1, name: organization.name })}
						class="size-full object-cover"
						loading="lazy"
					/>
					{#if canEdit}
						<Button
							variant="secondary"
							size="icon"
							class="absolute top-1 right-1"
							aria-label={m.org_photo_delete()}
							disabled={remove.isPending}
							onclick={() => del(photo.id)}
						>
							<Trash2Icon aria-hidden="true" />
						</Button>
					{/if}
				</li>
			{/each}
		</ul>
	{/if}
</SectionCard>
