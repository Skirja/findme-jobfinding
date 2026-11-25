<script lang="ts">
	import type { Snippet } from 'svelte';
	import InboxIcon from '@lucide/svelte/icons/inbox';
	import { m } from '#lib/paraglide/messages.js';

	let {
		title = m.state_empty_title(),
		description,
		action,
		illustration,
		headingLevel = 2
	}: {
		title?: string;
		description?: string;
		action?: Snippet;
		/** Replaces the default icon, for example a component from `#lib/components/illustrations`. */
		illustration?: Snippet;
		/** h2 inside a page (default), h3 inside a section that already has an h2, h1 when the state is the whole page. */
		headingLevel?: 1 | 2 | 3;
	} = $props();
</script>

<div
	class="flex flex-col items-center gap-3 rounded-shape-xl bg-surface-container-low px-6 py-12 text-center text-on-surface"
>
	{#if illustration}
		{@render illustration()}
	{:else}
		<span
			class="flex size-16 items-center justify-center rounded-shape-lg bg-secondary-container text-on-secondary-container"
			aria-hidden="true"
		>
			<InboxIcon class="size-8" />
		</span>
	{/if}
	<svelte:element this={`h${headingLevel}`} class="text-title-lg">{title}</svelte:element>
	{#if description}
		<p class="max-w-prose text-body-md text-on-surface-variant">{description}</p>
	{/if}
	{@render action?.()}
</div>
