<script lang="ts">
	import { page } from '$app/state';
	import ConversationView from '#lib/features/chat/ConversationView.svelte';
	import Inbox from '#lib/features/chat/Inbox.svelte';
	import { m } from '#lib/paraglide/messages.js';

	const id = $derived(page.params.id ?? '');
</script>

<svelte:head>
	<title>{m.chat_title()} | FINDME</title>
	<meta name="robots" content="noindex" />
</svelte:head>

<div
	class="mx-auto grid w-full max-w-6xl grid-cols-[minmax(0,1fr)] gap-4 md:grid-cols-[minmax(0,22rem)_1fr]"
>
	<div class="hidden md:block">
		<Inbox activeId={id} />
	</div>
	{#key id}
		<ConversationView {id} />
	{/key}
</div>
