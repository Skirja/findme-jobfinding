<script lang="ts">
	import MessageCircleIcon from '@lucide/svelte/icons/message-circle';
	import { resolve } from '$app/paths';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { session } from '#lib/session.svelte.js';
</script>

{#if session.hasRole('seeker', 'employer')}
	<a
		href={resolve(localized('/messages'))}
		class={buttonVariants({ variant: 'ghost', size: 'icon' })}
		aria-label={m.chat_nav()}
		title={m.chat_nav()}
		data-testid="messages-link"
	>
		<MessageCircleIcon class="size-5" aria-hidden="true" />
	</a>
{/if}
