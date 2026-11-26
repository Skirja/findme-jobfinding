<script lang="ts">
	import ImagePlusIcon from '@lucide/svelte/icons/image-plus';
	import Trash2Icon from '@lucide/svelte/icons/trash-2';
	import { toast } from 'svelte-sonner';
	import { ConfirmAction } from '#lib/components/patterns/index.js';
	import IconButton from '#lib/components/patterns/IconButton.svelte';
	import { Progress } from '#lib/components/ui/progress/index.js';
	import { Empty } from '#lib/components/state/index.js';
	import SectionCard from '#lib/features/profile/SectionCard.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { imageProblemMessage, orgErrorMessage } from './errors';
	import FilePickButton from './FilePickButton.svelte';
	import { createDeletePhoto, createImageUpload } from './queries';
	import type { Organization } from './types';
	import { IMAGE_ACCEPT, MAX_PHOTOS, checkImage } from './upload';

	/**
	 * Photo gallery (FR-223): up to 10 images; managers add and delete. Deleting asks first and
	 * names the photo (employer-15); afterwards focus moves to the next photo's delete button, or
	 * the one before, or the section heading once the gallery is empty.
	 */
	let { organization, canEdit }: { organization: Organization; canEdit: boolean } = $props();

	const upload = createImageUpload('photo');
	const remove = createDeletePhoto();
	let progress = $state<number | null>(null);
	const full = $derived(organization.photos.length >= MAX_PHOTOS);

	let deleting = $state<{ id: string; name: string } | null>(null);
	let deleteOpen = $state(false);
	let neighbour: string | undefined;

	const alt = (n: number) => m.org_photo_alt({ n, name: organization.name });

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

	function askDelete(index: number) {
		const photos = organization.photos;
		neighbour = photos[index + 1]?.id ?? photos[index - 1]?.id;
		deleting = { id: photos[index].id, name: alt(index + 1) };
		deleteOpen = true;
	}

	async function confirmDelete() {
		if (!deleting) return;
		await remove.mutateAsync(deleting.id);
		toast.success(m.org_photo_deleted());
	}

	function afterDelete(): HTMLElement | null {
		const next = neighbour
			? document.querySelector<HTMLElement>(`[data-photo-id="${CSS.escape(neighbour)}"]`)
			: null;
		return next ?? document.querySelector<HTMLElement>('#photos h2');
	}
</script>

<SectionCard
	id="photos"
	title={m.org_photos_title()}
	description={m.org_photos_desc({ max: MAX_PHOTOS })}
>
	{#snippet action()}
		{#if canEdit}
			<FilePickButton
				accept={IMAGE_ACCEPT}
				label={full ? m.org_photos_full() : m.org_photos_add()}
				disabled={full || progress !== null}
				onchange={picked}
			>
				<ImagePlusIcon aria-hidden="true" />
			</FilePickButton>
		{/if}
	{/snippet}
	{#if progress !== null}
		<Progress value={progress} max={100} class="mb-4" aria-label={m.org_uploading()} />
	{/if}
	{#if organization.photos.length === 0}
		<Empty title={m.org_photos_empty()} headingLevel={3} />
	{:else}
		<ul class="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4">
			{#each organization.photos as photo, i (photo.id)}
				<li class="relative aspect-video overflow-hidden rounded-shape-lg border bg-muted">
					<img src={photo.url} alt={alt(i + 1)} class="size-full object-cover" loading="lazy" />
					{#if canEdit}
						<IconButton
							label={m.org_photo_delete_n({ n: i + 1 })}
							variant="secondary"
							side="top"
							class="absolute top-1 right-1"
							data-photo-id={photo.id}
							disabled={remove.isPending}
							onclick={() => askDelete(i)}
						>
							<Trash2Icon aria-hidden="true" />
						</IconButton>
					{/if}
				</li>
			{/each}
		</ul>
	{/if}
</SectionCard>

<ConfirmAction
	bind:open={deleteOpen}
	title={m.org_photo_delete_title()}
	objectName={deleting?.name ?? ''}
	description={m.org_photo_delete_body()}
	confirmLabel={m.org_photo_delete()}
	pendingLabel={m.common_deleting()}
	variant="destructive"
	onconfirm={confirmDelete}
	focusAfter={afterDelete}
/>
