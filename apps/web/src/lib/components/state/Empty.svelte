<script lang="ts">
	import type { Snippet } from 'svelte';
	import InboxIcon from '@lucide/svelte/icons/inbox';
	import { m } from '#lib/paraglide/messages.js';

	let {
		title = m.state_empty_title(),
		description,
		action
	}: { title?: string; description?: string; action?: Snippet } = $props();
</script>

<div
	class="flex flex-col items-center gap-3 rounded-xl border border-dashed px-6 py-12 text-center"
>
	<InboxIcon class="size-10 text-muted-foreground" aria-hidden="true" />
	<h2 class="text-lg font-semibold">{title}</h2>
	{#if description}
		<p class="max-w-prose text-sm text-muted-foreground">{description}</p>
	{/if}
	{@render action?.()}
</div>
