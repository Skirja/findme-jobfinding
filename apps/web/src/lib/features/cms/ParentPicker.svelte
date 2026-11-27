<script lang="ts">
	import XIcon from '@lucide/svelte/icons/x';
	import IconButton from '#lib/components/patterns/IconButton.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { contentStatusLabel, contentTypeLabel } from '#lib/features/admin/labels.js';
	import { createContentQuery } from '#lib/features/admin/queries.js';
	import type { AdminContentSummary } from '#lib/features/admin/types.js';
	import { m } from '#lib/paraglide/messages.js';
	import { parentResults, parentSearchQuery } from './editor';
	import { createParentSearch } from './queries';

	/**
	 * The parent of a CMS item, picked by title (campus-admin-12): a search box over the titles
	 * of live content with results to choose, and the chosen parent as its title with a remove
	 * button. The item itself is never offered. `control` carries the field's id and ARIA
	 * attributes from `Form.Control`, so the form label names the search box. Enter in the
	 * search chooses the first result and never submits the editor's form.
	 */
	let {
		value = $bindable(),
		selfId,
		control
	}: {
		/** The parent's id, "" for none. */
		value: string;
		/** The edited item, left out of the results; null for a new item. */
		selfId: string | null;
		/** The attributes `Form.Control` gives its input. */
		control: Record<string, unknown>;
	} = $props();

	let query = $state('');
	// The search follows the input after a short pause.
	let debounced = $state('');
	let timer: ReturnType<typeof setTimeout> | undefined;
	/** The parent chosen from the results here, so its title shows without another request. */
	let picked = $state<Pick<AdminContentSummary, 'id' | 'title' | 'slug'> | null>(null);
	let input = $state<HTMLInputElement | null>(null);
	// Picking clears the search and its results, so the choice is announced on its own.
	let announced = $state('');

	const search = createParentSearch(() => parentSearchQuery(debounced));
	const results = $derived(parentResults(search.data ?? [], selfId));
	// A parent saved earlier is read by its id; one just chosen is already known.
	const known = $derived(picked !== null && picked.id === value ? picked : null);
	const saved = createContentQuery(() => (value !== '' && known === null ? value : ''));
	const parent = $derived(known ?? (saved.data ? saved.data : null));
	const searching = $derived(debounced.trim() !== '');
	// Every attribute of the form control except `name`: the search text is not the field value.
	const inputAttrs = $derived.by(() => {
		const rest = { ...control };
		delete rest.name;
		return rest;
	});

	function typed(text: string) {
		query = text;
		clearTimeout(timer);
		timer = setTimeout(() => (debounced = text), 250);
	}

	function pick(c: AdminContentSummary) {
		clearTimeout(timer);
		value = c.id;
		picked = { id: c.id, title: c.title, slug: c.slug };
		query = '';
		debounced = '';
		announced = m.admin_cms_parent_picked({ title: c.title });
		input?.focus();
	}

	function clear() {
		value = '';
		picked = null;
		announced = m.admin_cms_parent_cleared();
		input?.focus();
	}

	function keydown(event: KeyboardEvent) {
		if (event.key !== 'Enter') return;
		event.preventDefault();
		// Only results of what is in the box now: a slower search may still show older ones.
		const first = results[0];
		if (first && debounced === query && searching) pick(first);
	}
</script>

<div class="flex flex-col gap-2">
	<p role="status" class="sr-only">{announced}</p>
	{#if value !== ''}
		<div
			class="flex min-h-12 items-center justify-between gap-2 rounded-shape-md border border-outline-variant bg-surface-container-low py-1 pr-1 pl-3"
			data-testid="cms-parent-current"
		>
			{#if parent}
				<span class="flex min-w-0 flex-col">
					<span class="text-body-lg break-words text-on-surface">{parent.title}</span>
					<span class="font-mono text-body-sm break-all text-on-surface-variant"
						>/{parent.slug}</span
					>
				</span>
			{:else if saved.isError}
				<span class="text-body-md text-destructive">{m.admin_cms_parent_missing()}</span>
			{:else}
				<span class="text-body-md text-on-surface-variant">{m.admin_cms_parent_loading()}</span>
			{/if}
			<IconButton
				label={parent
					? m.admin_cms_parent_remove({ title: parent.title })
					: m.admin_cms_parent_remove_generic()}
				onclick={clear}
			>
				<XIcon aria-hidden="true" />
			</IconButton>
		</div>
	{/if}
	<Input
		{...inputAttrs}
		bind:ref={input}
		type="search"
		value={query}
		oninput={(e) => typed(e.currentTarget.value)}
		onkeydown={keydown}
		placeholder={m.admin_cms_parent_search()}
		autocomplete="off"
		data-testid="cms-parent"
	/>
	{#if searching}
		<div aria-live="polite">
			{#if search.isPending}
				<p class="text-body-md text-on-surface-variant">{m.admin_cms_parent_searching()}</p>
			{:else if search.isError}
				<p class="text-body-md text-destructive">{m.admin_cms_parent_error()}</p>
			{:else if results.length === 0}
				<p class="text-body-md text-on-surface-variant">{m.admin_cms_parent_no_match()}</p>
			{:else}
				<ul
					class="flex flex-col gap-1 rounded-shape-md border border-outline-variant p-1"
					aria-label={m.admin_cms_parent_results()}
				>
					{#each results as c (c.id)}
						<li>
							<Button
								variant="ghost"
								class="h-auto min-h-11 w-full flex-col items-start gap-0 py-2 text-left whitespace-normal"
								onclick={() => pick(c)}
							>
								<span class="text-body-lg break-words text-on-surface">{c.title}</span>
								<span class="text-body-sm text-on-surface-variant">
									{contentTypeLabel(c.type)} · {contentStatusLabel(c.status)} · /{c.slug}
								</span>
							</Button>
						</li>
					{/each}
				</ul>
			{/if}
		</div>
	{/if}
</div>
