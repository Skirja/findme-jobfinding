<script lang="ts">
	import type { Snippet } from 'svelte';
	import { Forbidden } from '#lib/components/state/index.js';

	let { allowed, children }: { allowed: boolean; children: Snippet } = $props();
</script>

{#if allowed}
	{@render children()}
{:else}
	<Forbidden />
{/if}
