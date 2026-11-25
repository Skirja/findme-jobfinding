<script lang="ts">
	import MessageCircleIcon from '@lucide/svelte/icons/message-circle';
	import { resolve } from '$app/paths';
	import IconButton from '#lib/components/patterns/IconButton.svelte';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { session } from '#lib/session.svelte.js';
</script>

{#if session.hasRole('seeker', 'employer')}
	<!-- An icon link with the shared tooltip (design-system-22, U2). -->
	<IconButton
		href={resolve(localized('/messages'))}
		label={m.chat_nav()}
		data-testid="messages-link"
	>
		<MessageCircleIcon class="size-5" aria-hidden="true" />
	</IconButton>
{/if}
