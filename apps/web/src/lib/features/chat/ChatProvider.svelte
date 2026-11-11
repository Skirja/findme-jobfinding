<script lang="ts">
	import type { Snippet } from 'svelte';
	import { useQueryClient } from '@tanstack/svelte-query';
	import { session } from '#lib/session.svelte.js';
	import { setChatLive } from './context';
	import { ChatLive } from './live.svelte';

	let { children }: { children: Snippet } = $props();

	// The guard of the messages area ran before this renders, so the user is known.
	const live = new ChatLive(useQueryClient(), session.user?.id ?? '');
	setChatLive(live);

	$effect(() => {
		live.socket.start();
		const onVisibility = () => live.socket.ping();
		document.addEventListener('visibilitychange', onVisibility);
		return () => {
			document.removeEventListener('visibilitychange', onVisibility);
			live.destroy();
		};
	});
</script>

{@render children()}
