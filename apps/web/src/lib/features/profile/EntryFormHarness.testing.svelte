<script lang="ts">
	import { untrack } from 'svelte';
	import type { EntryFormControls } from './entry-form';

	/* Test-only entry form (TC-USER-205): one field, Batal and Simpan, tracked as a draft. */
	let { name, controls }: { name: string; controls: EntryFormControls } = $props();

	const start = untrack(() => name);
	let value = $state(start);
	untrack(() => controls).track(() => value !== start);
</script>

<label>
	Posisi
	<input bind:value />
</label>
<button type="button" onclick={controls.cancel}>Batal</button>
<button type="button" onclick={controls.done}>Simpan</button>
