<script lang="ts">
	import type { LayoutProps } from './$types';

	// The admin sections are reached from the navigation rail of the app shell (UI-06, ADR-0037).
	let { children }: LayoutProps = $props();
</script>

<svelte:head>
	<meta name="robots" content="noindex" />
</svelte:head>

<div class="flex flex-col gap-6">
	{@render children()}
</div>
