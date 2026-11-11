<script lang="ts">
	import type { Snippet } from 'svelte';
	import ChatProvider from '#lib/features/chat/ChatProvider.svelte';

	let { children }: { children: Snippet } = $props();
</script>

<ChatProvider>
	{@render children()}
</ChatProvider>
