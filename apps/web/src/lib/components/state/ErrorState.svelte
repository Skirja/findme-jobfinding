<script lang="ts">
	import TriangleAlertIcon from '@lucide/svelte/icons/triangle-alert';
	import { Button } from '#lib/components/ui/button/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import { errorMessage } from './error-message';

	let {
		error,
		retry,
		title = m.state_error_title(),
		description,
		headingLevel = 2
	}: {
		error?: unknown;
		retry?: () => unknown;
		title?: string;
		/** Overrides the message mapped from `error`; it must be a translated text. */
		description?: string;
		/** h2 inside a page (default), h3 inside a section that already has an h2, h1 when the state is the whole page. */
		headingLevel?: 1 | 2 | 3;
	} = $props();

	// Humane words from the status and code; the server's message is never shown (TC-UX-106).
	const body = $derived(description ?? errorMessage(error));
</script>

<div
	role="alert"
	class="flex flex-col items-center gap-3 rounded-shape-xl bg-error-container px-6 py-12 text-center text-on-error-container"
>
	<span
		class="flex size-16 items-center justify-center rounded-shape-lg bg-surface-container-lowest text-destructive"
		aria-hidden="true"
	>
		<TriangleAlertIcon class="size-8" />
	</span>
	<svelte:element this={`h${headingLevel}`} class="text-title-lg">{title}</svelte:element>
	<p class="max-w-prose text-body-md">{body}</p>
	{#if retry}
		<Button variant="outline" onclick={() => retry()}>{m.state_error_retry()}</Button>
	{/if}
</div>
