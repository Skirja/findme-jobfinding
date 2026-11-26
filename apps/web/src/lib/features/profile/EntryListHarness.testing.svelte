<script lang="ts">
	import EntryFormHarness from './EntryFormHarness.testing.svelte';
	import * as Tooltip from '#lib/components/ui/tooltip/index.js';
	import EntryList from './EntryList.svelte';

	/* Test-only owner of an EntryList (TC-UX-403, TC-USER-205): entries and a one-field form. */
	type Entry = { id: string; name: string };

	let {
		items,
		remove
	}: {
		items: Entry[];
		remove: (id: string) => Promise<unknown>;
	} = $props();
</script>

<Tooltip.Provider>
	<EntryList
		id="experiences"
		title="Pengalaman"
		empty="Belum ada pengalaman."
		addLabel="Tambah pengalaman"
		deleteTitle="Hapus pengalaman?"
		{items}
		pending={false}
		error={null}
		retry={() => {}}
		nameOf={(e) => e.name}
		{remove}
	>
		{#snippet item(e)}
			<p>{e.name}</p>
		{/snippet}
		{#snippet form(entry, controls)}
			<EntryFormHarness name={entry?.name ?? ''} {controls} />
		{/snippet}
	</EntryList>
</Tooltip.Provider>
