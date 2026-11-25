<script lang="ts">
	// Test-only host for the password field (TC-UX-308): the tooltip provider of the root layout,
	// a label as Form.Label renders it, the field and, optionally, the live checklist.
	import * as Tooltip from '#lib/components/ui/tooltip/index.js';
	import PasswordChecklist from './PasswordChecklist.svelte';
	import PasswordInput from './PasswordInput.svelte';

	let { checklist = true }: { checklist?: boolean } = $props();
	let value = $state('');
</script>

<Tooltip.Provider>
	<form onsubmit={(event) => event.preventDefault()}>
		<label for="password">Kata sandi</label>
		<PasswordInput id="password" name="password" autocomplete="new-password" bind:value />
		{#if checklist}
			<PasswordChecklist password={value} />
		{/if}
	</form>
</Tooltip.Provider>
