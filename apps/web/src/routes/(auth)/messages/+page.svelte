<script lang="ts">
	import MessageSquareIcon from '@lucide/svelte/icons/message-square';
	import Inbox from '#lib/features/chat/Inbox.svelte';
	import { m } from '#lib/paraglide/messages.js';
</script>

<svelte:head>
	<title>{m.chat_title()} | FINDME</title>
	<meta name="robots" content="noindex" />
</svelte:head>

<div
	class="mx-auto grid w-full max-w-6xl grid-cols-[minmax(0,1fr)] gap-4 md:grid-cols-[minmax(0,22.5rem)_1fr]"
>
	<Inbox />
	<div
		class="hidden min-h-[60vh] flex-col items-center justify-center gap-3 rounded-shape-lg border border-dashed border-outline-variant text-center text-on-surface-variant md:flex"
	>
		<MessageSquareIcon class="size-10" aria-hidden="true" />
		<p class="text-body-md">{m.chat_pick_conversation()}</p>
	</div>
</div>
