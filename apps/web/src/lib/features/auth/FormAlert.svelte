<script lang="ts">
	import CircleAlertIcon from '@lucide/svelte/icons/circle-alert';
	import CircleCheckIcon from '@lucide/svelte/icons/circle-check';
	import InfoIcon from '@lucide/svelte/icons/info';
	import type { Snippet } from 'svelte';
	import * as Alert from '#lib/components/ui/alert/index.js';

	let {
		message,
		tone = 'error',
		children
	}: {
		message: string | null;
		tone?: 'error' | 'success' | 'info';
		/** A way out under the message, such as a link (auth-comms-02). */
		children?: Snippet;
	} = $props();
</script>

{#if message}
	<Alert.Root variant={tone === 'error' ? 'destructive' : 'default'} aria-live="polite">
		{#if tone === 'error'}
			<CircleAlertIcon aria-hidden="true" />
		{:else if tone === 'info'}
			<InfoIcon aria-hidden="true" />
		{:else}
			<CircleCheckIcon aria-hidden="true" />
		{/if}
		<Alert.Description>
			{#if children}
				<p>{message}</p>
				{@render children()}
			{:else}
				{message}
			{/if}
		</Alert.Description>
	</Alert.Root>
{/if}
