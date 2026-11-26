<script lang="ts">
	import CircleHelpIcon from '@lucide/svelte/icons/circle-help';
	import XIcon from '@lucide/svelte/icons/x';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import * as Sheet from '#lib/components/ui/sheet/index.js';
	import * as Tooltip from '#lib/components/ui/tooltip/index.js';
	import IconButton from '#lib/components/patterns/IconButton.svelte';

	/*
	 * Test-only modal (TC-UX-202): a dialog or sheet whose first and last tab stops are icon
	 * buttons with tooltips, the case where an open tooltip pauses the bits-ui focus trap.
	 */
	let { kind }: { kind: 'dialog' | 'sheet' } = $props();
	let open = $state(true);
</script>

<button type="button">Di luar</button>
<Tooltip.Provider delayDuration={0}>
	{#if kind === 'dialog'}
		<Dialog.Root bind:open>
			<Dialog.Content showCloseButton={false}>
				<Dialog.Title>Uji jebakan fokus</Dialog.Title>
				<IconButton label="Bantuan"><CircleHelpIcon aria-hidden="true" /></IconButton>
				<label>Nama <input /></label>
				<IconButton label="Tutup dialog" onclick={() => (open = false)}>
					<XIcon aria-hidden="true" />
				</IconButton>
			</Dialog.Content>
		</Dialog.Root>
	{:else}
		<Sheet.Root bind:open>
			<Sheet.Content side="bottom" showCloseButton={false}>
				<Sheet.Title>Uji jebakan fokus</Sheet.Title>
				<IconButton label="Bantuan"><CircleHelpIcon aria-hidden="true" /></IconButton>
				<label>Nama <input /></label>
				<IconButton label="Tutup dialog" onclick={() => (open = false)}>
					<XIcon aria-hidden="true" />
				</IconButton>
			</Sheet.Content>
		</Sheet.Root>
	{/if}
</Tooltip.Provider>
<button type="button">Di luar juga</button>
