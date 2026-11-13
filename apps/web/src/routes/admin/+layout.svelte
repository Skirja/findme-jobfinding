<script lang="ts">
	import AdminNav from '#lib/features/admin/AdminNav.svelte';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();
</script>

<svelte:head>
	<meta name="robots" content="noindex" />
</svelte:head>

<div class="mx-auto flex w-full max-w-6xl flex-col gap-6">
	<AdminNav />
	{@render children()}
</div>
