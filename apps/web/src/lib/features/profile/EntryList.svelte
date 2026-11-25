<script lang="ts" generics="T extends { id: string }">
	import type { Snippet } from 'svelte';
	import PencilIcon from '@lucide/svelte/icons/pencil';
	import PlusIcon from '@lucide/svelte/icons/plus';
	import Trash2Icon from '@lucide/svelte/icons/trash-2';
	import { toast } from 'svelte-sonner';
	import { ConfirmAction } from '#lib/components/patterns/index.js';
	import IconButton from '#lib/components/patterns/IconButton.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { ErrorState, Loading } from '#lib/components/state/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import { unsavedGuard } from '#lib/unsaved.svelte.js';
	import type { EntryFormControls } from './entry-form';
	import SectionCard from './SectionCard.svelte';
	import SectionEmpty from './SectionEmpty.svelte';

	/**
	 * One list section of the profile editor (educations, experiences, portfolio): the list with
	 * its loading, error and empty states, an add/edit dialog whose draft is never dropped
	 * silently, and a delete confirmation that names the entry (H-06, T3, T4). After a delete,
	 * focus moves to the next entry (or the one before), or to the section heading once the list
	 * is empty.
	 */
	let {
		id,
		title,
		description,
		empty,
		addLabel,
		deleteTitle,
		items,
		pending,
		error,
		retry,
		item,
		nameOf,
		form,
		remove
	}: {
		id: string;
		title: string;
		description?: string;
		empty: string;
		/** The add action, for example "Tambah pengalaman". */
		addLabel: string;
		/** The delete question, for example "Hapus pengalaman?". */
		deleteTitle: string;
		items: T[] | undefined;
		pending: boolean;
		error: unknown;
		retry: () => unknown;
		item: Snippet<[T]>;
		/** The entry's name in the delete question and the contextual button labels. */
		nameOf: (entry: T) => string;
		form: Snippet<[T | undefined, EntryFormControls]>;
		remove: (id: string) => Promise<unknown>;
	} = $props();

	let editing = $state<{ entry?: T } | null>(null);
	let deleting = $state<T | null>(null);
	let deleteOpen = $state(false);
	let discardOpen = $state(false);
	// How the open form tells whether it holds unsaved input; read on demand only.
	let isDirty: (() => boolean) | null = null;

	const hasDraft = () => editing !== null && (isDirty?.() ?? false);

	const controls: EntryFormControls = {
		done: close,
		cancel: requestClose,
		track: (fn) => {
			isDirty = fn;
		}
	};

	function open(entry?: T) {
		isDirty = null;
		editing = { entry };
	}

	function close() {
		discardOpen = false;
		editing = null;
		isDirty = null;
	}

	/** Closes the dialog, or asks "Buang perubahan?" first while it holds a draft. */
	function requestClose() {
		if (hasDraft()) discardOpen = true;
		else close();
	}

	/** The entry that takes focus once the one being deleted is gone. */
	let neighbour: string | undefined;

	function askDelete(entry: T) {
		const list = items ?? [];
		const at = list.findIndex((e) => e.id === entry.id);
		neighbour = list[at + 1]?.id ?? list[at - 1]?.id;
		deleting = entry;
		deleteOpen = true;
	}

	function afterDelete(): HTMLElement | null {
		const row = neighbour
			? document.querySelector<HTMLElement>(
					`#${CSS.escape(id)} [data-entry-id="${CSS.escape(neighbour)}"]`
				)
			: null;
		return row ?? document.querySelector<HTMLElement>(`#${CSS.escape(id)} h2`);
	}

	async function confirmDelete() {
		const target = deleting;
		if (!target) return;
		await remove(target.id);
		toast.success(m.profile_deleted());
	}

	// An open draft also holds in-app navigation (Back) until it is saved or discarded.
	unsavedGuard(hasDraft);
</script>

<SectionCard {id} {title} {description}>
	{#snippet action()}
		{#if items && items.length > 0}
			<Button variant="outline" onclick={() => open()}>
				<PlusIcon aria-hidden="true" />
				{addLabel}
			</Button>
		{/if}
	{/snippet}
	{#if pending}
		<Loading rows={2} />
	{:else if error}
		<ErrorState {error} {retry} headingLevel={3} />
	{:else if !items || items.length === 0}
		<SectionEmpty title={empty}>
			{#snippet action()}
				<Button onclick={() => open()}>
					<PlusIcon aria-hidden="true" />
					{addLabel}
				</Button>
			{/snippet}
		</SectionEmpty>
	{:else}
		<ul class="flex flex-col divide-y divide-outline-variant">
			{#each items as entry (entry.id)}
				{@const name = nameOf(entry)}
				<li class="flex items-start justify-between gap-3 py-3" data-entry-id={entry.id}>
					<div class="min-w-0 flex-1">{@render item(entry)}</div>
					<div class="flex shrink-0 gap-1">
						<IconButton label={m.profile_edit_named({ name })} onclick={() => open(entry)}>
							<PencilIcon aria-hidden="true" />
						</IconButton>
						<IconButton label={m.profile_delete_named({ name })} onclick={() => askDelete(entry)}>
							<Trash2Icon aria-hidden="true" />
						</IconButton>
					</div>
				</li>
			{/each}
		</ul>
	{/if}
</SectionCard>

<Dialog.Root
	bind:open={
		() => editing !== null,
		(value) => {
			// Escape, a click outside and the close button all ask first while there is a draft.
			if (!value) requestClose();
		}
	}
>
	<Dialog.Content class="max-h-[90dvh] overflow-y-auto sm:max-w-xl">
		<Dialog.Header>
			<Dialog.Title>{editing?.entry ? m.profile_edit() : m.profile_add()} · {title}</Dialog.Title>
		</Dialog.Header>
		{#if editing}
			{@render form(editing.entry, controls)}
		{/if}
	</Dialog.Content>
</Dialog.Root>

<ConfirmAction
	bind:open={discardOpen}
	title={m.profile_discard_title()}
	objectName={`${editing?.entry ? m.profile_edit() : m.profile_add()} · ${title}`}
	description={m.profile_discard_body()}
	confirmLabel={m.profile_discard_confirm()}
	variant="destructive"
	onconfirm={close}
/>

<ConfirmAction
	bind:open={deleteOpen}
	title={deleteTitle}
	objectName={deleting ? nameOf(deleting) : ''}
	description={m.profile_confirm_delete_body()}
	confirmLabel={m.profile_delete()}
	pendingLabel={m.common_deleting()}
	variant="destructive"
	onconfirm={confirmDelete}
	focusAfter={afterDelete}
/>
