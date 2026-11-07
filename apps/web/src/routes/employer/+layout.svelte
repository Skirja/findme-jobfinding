<script lang="ts">
	import GuardedArea from '#lib/components/shell/GuardedArea.svelte';
	import type { LayoutProps } from './$types';

	let { data, children }: LayoutProps = $props();
</script>

<svelte:head>
	<meta name="robots" content="noindex" />
</svelte:head>

<GuardedArea allowed={data.allowed}>
	{@render children()}
</GuardedArea>
