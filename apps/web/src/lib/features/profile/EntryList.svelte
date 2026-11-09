<script lang="ts" generics="T extends { id: string }">
	import type { Snippet } from 'svelte';
	import PencilIcon from '@lucide/svelte/icons/pencil';
	import PlusIcon from '@lucide/svelte/icons/plus';
	import Trash2Icon from '@lucide/svelte/icons/trash-2';
	import { toast } from 'svelte-sonner';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import { profileErrorMessage } from './errors';
	import SectionCard from './SectionCard.svelte';

	/**
	 * One list section of the profile editor (educations, experiences, portfolio): the list with
	 * its loading, error and empty states, an add/edit dialog and a delete confirmation.
	 */
	let {
		id,
		title,
		description,
		empty,
		items,
		pending,
		error,
		retry,
		item,
		form,
		remove
	}: {
		id: string;
		title: string;
		description?: string;
		empty: string;
		items: T[] | undefined;
		pending: boolean;
		error: unknown;
		retry: () => unknown;
		item: Snippet<[T]>;
		form: Snippet<[T | undefined, () => void]>;
		remove: (id: string) => Promise<unknown>;
	} = $props();

	let editing = $state<{ entry?: T } | null>(null);
	let deleting = $state<T | null>(null);

	async function confirmDelete() {
		const target = deleting;
		deleting = null;
		if (!target) return;
		try {
			await remove(target.id);
			toast.success(m.profile_deleted());
		} catch (err) {
			toast.error(profileErrorMessage(err));
		}
	}
</script>

<SectionCard {id} {title} {description}>
	{#snippet action()}
		<Button variant="outline" size="sm" onclick={() => (editing = {})}>
			<PlusIcon aria-hidden="true" />
			{m.profile_add()}
		</Button>
	{/snippet}
	{#if pending}
		<Loading rows={2} />
	{:else if error}
		<ErrorState {error} {retry} />
	{:else if !items || items.length === 0}
		<Empty title={empty} />
	{:else}
		<ul class="flex flex-col divide-y">
			{#each items as entry (entry.id)}
				<li class="flex items-start justify-between gap-3 py-3">
					<div class="min-w-0 flex-1">{@render item(entry)}</div>
					<div class="flex shrink-0 gap-1">
						<Button
							variant="ghost"
							size="icon"
							aria-label={m.profile_edit()}
							onclick={() => (editing = { entry })}
						>
							<PencilIcon aria-hidden="true" />
						</Button>
						<Button
							variant="ghost"
							size="icon"
							aria-label={m.profile_delete()}
							onclick={() => (deleting = entry)}
						>
							<Trash2Icon aria-hidden="true" />
						</Button>
					</div>
				</li>
			{/each}
		</ul>
	{/if}
</SectionCard>

<Dialog.Root
	open={editing !== null}
	onOpenChange={(open) => {
		if (!open) editing = null;
	}}
>
	<Dialog.Content class="max-h-[90dvh] overflow-y-auto sm:max-w-xl">
		<Dialog.Header>
			<Dialog.Title>{editing?.entry ? m.profile_edit() : m.profile_add()} · {title}</Dialog.Title>
		</Dialog.Header>
		{#if editing}
			{@render form(editing.entry, () => (editing = null))}
		{/if}
	</Dialog.Content>
</Dialog.Root>

<Dialog.Root
	open={deleting !== null}
	onOpenChange={(open) => {
		if (!open) deleting = null;
	}}
>
	<Dialog.Content>
		<Dialog.Header>
			<Dialog.Title>{m.profile_confirm_delete_title()}</Dialog.Title>
			<Dialog.Description>{m.profile_confirm_delete_body()}</Dialog.Description>
		</Dialog.Header>
		<Dialog.Footer>
			<Button variant="outline" onclick={() => (deleting = null)}>{m.profile_cancel()}</Button>
			<Button variant="destructive" onclick={confirmDelete}>{m.profile_delete()}</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
