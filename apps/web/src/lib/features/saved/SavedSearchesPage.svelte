<script lang="ts">
	import { toast } from 'svelte-sonner';
	import { SvelteSet } from 'svelte/reactivity';
	import { resolve } from '$app/paths';
	import { EmptySearch } from '#lib/components/illustrations/index.js';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { formatLocalDate } from '#lib/features/jobs-manage/labels.js';
	import NativeSelect from '#lib/components/patterns/NativeSelect.svelte';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { searchErrorMessage } from './errors';
	import { FREQUENCIES, searchPath } from './filters';
	import { filterSummary, frequencyLabel } from './labels';
	import {
		createDeleteSavedSearch,
		createSavedSearchesQuery,
		createUpdateSavedSearch
	} from './queries';
	import SavedSearchForm from './SavedSearchForm.svelte';
	import SavedTabs from './SavedTabs.svelte';
	import type { SavedSearchForm as FormValues } from './schemas';
	import type { AlertFrequency, SavedSearch } from './types';

	/**
	 * The seeker's saved searches (FR-354, FR-356): each with its filters, alert frequency (changed
	 * in place), a link to its results, rename and delete.
	 */
	const searches = createSavedSearchesQuery();
	const update = createUpdateSavedSearch();
	const remove = createDeleteSavedSearch();
	const locale = getLocale();

	let editing = $state<SavedSearch | null>(null);
	let deleting = $state<SavedSearch | null>(null);
	let deleteError = $state<string | null>(null);
	/** Rows whose frequency change is in flight. */
	const busy = new SvelteSet<string>();

	/** Changes the frequency in place; a failure puts the select back to the stored value. */
	async function setFrequency(s: SavedSearch, select: HTMLSelectElement) {
		busy.add(s.id);
		try {
			await update.mutateAsync({
				id: s.id,
				body: { alert_frequency: select.value as AlertFrequency }
			});
			toast.success(m.saved_search_updated_toast());
		} catch (err) {
			select.value = s.alert_frequency;
			toast.error(searchErrorMessage(err));
		} finally {
			busy.delete(s.id);
		}
	}

	async function saveEdit(v: FormValues) {
		if (!editing) return;
		await update.mutateAsync({ id: editing.id, body: v });
		editing = null;
		toast.success(m.saved_search_updated_toast());
	}

	async function confirmDelete() {
		if (!deleting) return;
		deleteError = null;
		try {
			await remove.mutateAsync(deleting.id);
			deleting = null;
			toast.success(m.saved_search_deleted_toast());
		} catch (err) {
			deleteError = searchErrorMessage(err);
		}
	}
</script>

<svelte:head>
	<title>{m.saved_searches_title()} | FINDME</title>
</svelte:head>

<div class="mx-auto flex w-full max-w-5xl flex-col gap-6">
	<div class="flex flex-col gap-1">
		<h1 class="text-3xl font-extrabold tracking-tight">{m.saved_searches_title()}</h1>
		<p class="text-muted-foreground">{m.saved_searches_subtitle()}</p>
	</div>
	<SavedTabs current="searches" />

	{#if searches.isPending}
		<Loading variant="list" rows={3} />
	{:else if searches.isError}
		<ErrorState error={searches.error} retry={() => searches.refetch()} />
	{:else if searches.data.length === 0}
		<Empty title={m.saved_searches_empty_title()} description={m.saved_searches_empty_body()}>
			{#snippet illustration()}<EmptySearch />{/snippet}
			{#snippet action()}
				<a href={resolve(localized('/jobs'))} class={buttonVariants()}>{m.apps_find_jobs()}</a>
			{/snippet}
		</Empty>
	{:else}
		<ul
			class="flex flex-col divide-y rounded-xl border"
			aria-label={m.saved_searches_title()}
			data-testid="saved-searches"
		>
			{#each searches.data as s (s.id)}
				<li
					class="flex flex-col gap-3 p-4 lg:flex-row lg:items-center lg:gap-4"
					data-testid="saved-search"
				>
					<div class="flex min-w-0 flex-1 flex-col gap-1">
						<span class="font-semibold break-words" data-testid="saved-search-title">{s.name}</span>
						<p class="text-sm break-words text-muted-foreground">
							{filterSummary(s.filter_params, locale)}
						</p>
						<p class="text-xs text-muted-foreground">
							{s.last_alert_at
								? m.saved_last_alert({ date: formatLocalDate(s.last_alert_at, locale) })
								: m.saved_no_alert_yet()}
						</p>
					</div>
					<div class="flex flex-wrap items-center gap-2">
						<label class="flex items-center gap-2 text-sm">
							<span class="sr-only">{m.saved_field_frequency()}</span>
							<NativeSelect
								class="w-40"
								value={s.alert_frequency}
								disabled={busy.has(s.id)}
								onchange={(e) => setFrequency(s, e.currentTarget)}
								aria-label={m.saved_frequency_of({ name: s.name })}
								data-testid="saved-search-row-frequency"
							>
								{#each FREQUENCIES as f (f)}
									<option value={f}>{frequencyLabel(f)}</option>
								{/each}
							</NativeSelect>
						</label>
						<a
							href={resolve(localized(searchPath(s.filter_params)))}
							class={buttonVariants({ variant: 'outline', size: 'sm' })}
							data-testid="saved-search-run"
						>
							{m.saved_show_results()}
						</a>
						<Button
							variant="ghost"
							size="sm"
							onclick={() => (editing = s)}
							data-testid="saved-search-edit"
						>
							{m.saved_rename()}
						</Button>
						<Button
							variant="ghost"
							size="sm"
							class="text-destructive"
							onclick={() => {
								deleteError = null;
								deleting = s;
							}}
							data-testid="saved-search-delete"
						>
							{m.saved_delete()}
						</Button>
					</div>
				</li>
			{/each}
		</ul>
	{/if}
</div>

<Dialog.Root
	open={editing !== null}
	onOpenChange={(open) => {
		if (!open) editing = null;
	}}
>
	<Dialog.Content class="sm:max-w-md" data-testid="edit-search-dialog">
		<Dialog.Header>
			<Dialog.Title>{m.saved_edit_title()}</Dialog.Title>
		</Dialog.Header>
		{#if editing}
			{#key editing.id}
				<SavedSearchForm
					initial={{ name: editing.name, alert_frequency: editing.alert_frequency }}
					submitLabel={m.saved_save_changes()}
					onSave={saveEdit}
				/>
			{/key}
		{/if}
	</Dialog.Content>
</Dialog.Root>

<Dialog.Root
	open={deleting !== null}
	onOpenChange={(open) => {
		if (!open) deleting = null;
	}}
>
	<Dialog.Content data-testid="delete-search-dialog">
		<Dialog.Header>
			<Dialog.Title>{m.saved_delete_title()}</Dialog.Title>
			<Dialog.Description>
				{#if deleting}{m.saved_delete_body({ name: deleting.name })}{/if}
			</Dialog.Description>
		</Dialog.Header>
		<FormAlert message={deleteError} />
		<Dialog.Footer>
			<Dialog.Close class={buttonVariants({ variant: 'outline' })}>{m.apps_cancel()}</Dialog.Close>
			<Button
				variant="destructive"
				disabled={remove.isPending}
				onclick={confirmDelete}
				data-testid="saved-search-delete-confirm"
			>
				{remove.isPending ? m.saved_deleting() : m.saved_delete()}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
