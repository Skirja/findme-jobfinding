<script lang="ts">
	/* Test fixture (unsaved.svelte.test.ts): a form page with an unsaved-changes guard. */
	import { unsavedGuard } from '#lib/unsaved.svelte.js';
	import UnsavedDialog from './UnsavedDialog.svelte';

	let {
		dirty = false,
		sameRouteOk = false,
		message
	}: { dirty?: boolean; sameRouteOk?: boolean; message?: string } = $props();

	unsavedGuard(() => dirty, {
		get sameRouteOk() {
			return sameRouteOk;
		},
		get message() {
			return message;
		}
	});
</script>

<p>{dirty ? 'Belum disimpan' : 'Tersimpan'}</p>
<UnsavedDialog />
