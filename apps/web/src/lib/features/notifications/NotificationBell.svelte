<script lang="ts">
	import BellIcon from '@lucide/svelte/icons/bell';
	import { resolve } from '$app/paths';
	import IconButton from '#lib/components/patterns/IconButton.svelte';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { session } from '#lib/session.svelte.js';
	import { createUnreadCountQuery } from './queries';
	import { badgeCount } from './text';

	// The unread count is polled every 30 s and on focus (API §11); no WebSocket push.
	const unread = createUnreadCountQuery(() =>
		session.status === 'loading'
			? undefined
			: session.status === 'authenticated'
				? (session.user?.id ?? null)
				: null
	);
	const count = $derived(unread.data ?? 0);
</script>

{#if session.status === 'authenticated' && session.role}
	<!-- An icon link with the shared tooltip (design-system-22, U2). -->
	<IconButton
		href={resolve(localized('/notifications'))}
		class="relative"
		label={count > 0 ? m.notif_bell_label({ count }) : m.notif_bell_label_none()}
		data-testid="notification-bell"
	>
		<BellIcon class="size-5" aria-hidden="true" />
		{#if count > 0}
			<span
				class="absolute -top-0.5 -right-0.5 min-w-4 rounded-full bg-destructive px-1 text-center text-[10px] leading-4 font-bold text-white dark:text-background"
				aria-hidden="true"
			>
				{badgeCount(count)}
			</span>
		{/if}
	</IconButton>
	<!-- A polite status region so a new unread count is announced (WCAG 2.2 SC 4.1.3). -->
	<span class="sr-only" role="status" data-testid="notification-bell-status">
		{count > 0 ? m.notif_bell_label({ count }) : ''}
	</span>
{/if}
