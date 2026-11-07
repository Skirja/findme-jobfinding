<script lang="ts">
	import TriangleAlertIcon from '@lucide/svelte/icons/triangle-alert';
	import { Button } from '#lib/components/ui/button/index.js';
	import { isApiError } from '#lib/api/errors.js';
	import { m } from '#lib/paraglide/messages.js';

	let {
		error,
		retry,
		title = m.state_error_title()
	}: { error?: unknown; retry?: () => unknown; title?: string } = $props();

	// Show the server's message when it sent one; never echo raw exceptions.
	const description = $derived.by(() =>
		isApiError(error) && error.status > 0 ? error.message : m.state_error_body()
	);
</script>

<div
	role="alert"
	class="flex flex-col items-center gap-3 rounded-xl border border-destructive/30 bg-destructive/5 px-6 py-12 text-center"
>
	<TriangleAlertIcon class="size-10 text-destructive" aria-hidden="true" />
	<h2 class="text-lg font-semibold">{title}</h2>
	<p class="max-w-prose text-sm text-muted-foreground">{description}</p>
	{#if retry}
		<Button variant="outline" onclick={() => retry()}>{m.state_error_retry()}</Button>
	{/if}
</div>
