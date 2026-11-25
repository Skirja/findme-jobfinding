<script lang="ts">
	import CheckIcon from '@lucide/svelte/icons/check';
	import Trash2Icon from '@lucide/svelte/icons/trash-2';
	import { resolve } from '$app/paths';
	import IconButton from '#lib/components/patterns/IconButton.svelte';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { notificationText, relativeTime, typeLabel } from './text';
	import type { Notification } from './types';

	let {
		notification,
		busy,
		target,
		onopen,
		onread,
		ondelete,
		now
	}: {
		notification: Notification;
		busy: boolean;
		/** The clock the relative time counts from; it ticks in the center. */
		now: Date;
		/** The unlocalized app path the notification leads to, if any. */
		target: string | null;
		/** Runs on the side when the link is followed; navigation never waits for it. */
		onopen: () => void;
		onread: () => void;
		ondelete: () => void;
	} = $props();

	// The title also names the item's actions, so they differ per notification (auth-comms-18).
	const text = $derived(notificationText(notification));
</script>

<li
	class={[
		'flex gap-3 rounded-shape-lg border p-4',
		notification.is_read
			? 'border-outline-variant bg-surface'
			: 'border-primary/30 bg-primary-container/40'
	]}
	data-testid="notification-item"
	data-notification-id={notification.id}
	data-read={notification.is_read}
>
	<span
		class={[
			'mt-2 size-2 shrink-0 rounded-full',
			notification.is_read ? 'bg-transparent' : 'bg-primary'
		]}
		aria-hidden="true"
	></span>
	<div class="flex min-w-0 flex-1 flex-col gap-1">
		<div class="flex flex-wrap items-center gap-2 text-label-md text-on-surface-variant">
			<Badge variant="secondary">{typeLabel(notification.type)}</Badge>
			{#if !notification.is_read}
				<Badge>{m.notif_new()}</Badge>
			{/if}
			<time datetime={notification.created_at}>
				{relativeTime(notification.created_at, getLocale(), now)}
			</time>
		</div>
		<h3 class="text-title-md break-words text-on-surface" tabindex="-1">{text.title}</h3>
		{#if text.body}
			<p class="text-body-md break-words text-on-surface-variant">{text.body}</p>
		{/if}
		<div class="mt-1 flex flex-wrap gap-2">
			{#if target}
				<a
					href={resolve(localized(target))}
					class={buttonVariants({ variant: 'outline', size: 'sm' })}
					aria-label={m.notif_open_named({ title: text.title })}
					data-testid="notification-open"
					onclick={onopen}
				>
					{m.notif_open()}
				</a>
			{/if}
			{#if !notification.is_read}
				<Button size="sm" variant="ghost" disabled={busy} onclick={onread}>
					<CheckIcon aria-hidden="true" />
					{m.notif_mark_read()}
				</Button>
			{/if}
		</div>
	</div>
	<IconButton
		class="shrink-0"
		disabled={busy}
		label={m.notif_delete_named({ title: text.title })}
		tooltip={m.notif_delete()}
		onclick={ondelete}
	>
		<Trash2Icon aria-hidden="true" />
	</IconButton>
</li>
