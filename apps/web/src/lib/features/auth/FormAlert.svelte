<script lang="ts">
	import CircleAlertIcon from '@lucide/svelte/icons/circle-alert';
	import CircleCheckIcon from '@lucide/svelte/icons/circle-check';
	import InfoIcon from '@lucide/svelte/icons/info';
	import * as Alert from '#lib/components/ui/alert/index.js';

	let { message, tone = 'error' }: { message: string | null; tone?: 'error' | 'success' | 'info' } =
		$props();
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
		<Alert.Description>{message}</Alert.Description>
	</Alert.Root>
{/if}
