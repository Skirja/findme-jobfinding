<script lang="ts">
	import CheckIcon from '@lucide/svelte/icons/check';
	import Trash2Icon from '@lucide/svelte/icons/trash-2';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { notificationText, relativeTime, typeLabel } from './text';
	import type { Notification } from './types';

	let {
		notification,
		busy,
		onopen,
		onread,
		ondelete,
		now
	}: {
		notification: Notification;
		busy: boolean;
		/** The clock the relative time counts from; it ticks in the center. */
		now: Date;
		/** Set when the notification leads somewhere. */
		onopen: (() => void) | null;
		onread: () => void;
		ondelete: () => void;
	} = $props();

	const text = $derived(notificationText(notification));
</script>

<li
	class={[
		'flex gap-3 rounded-xl border p-4',
		notification.is_read ? 'bg-background' : 'border-primary/30 bg-primary/5'
	]}
	data-testid="notification-item"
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
		<div class="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
			<Badge variant="secondary">{typeLabel(notification.type)}</Badge>
			{#if !notification.is_read}
				<Badge>{m.notif_new()}</Badge>
			{/if}
			<time datetime={notification.created_at}>
				{relativeTime(notification.created_at, getLocale(), now)}
			</time>
		</div>
		<h2 class="font-semibold break-words">{text.title}</h2>
		{#if text.body}
			<p class="text-sm break-words text-muted-foreground">{text.body}</p>
		{/if}
		<div class="mt-1 flex flex-wrap gap-2">
			{#if onopen}
				<Button size="sm" variant="outline" disabled={busy} onclick={onopen}
					>{m.notif_open()}</Button
				>
			{/if}
			{#if !notification.is_read}
				<Button size="sm" variant="ghost" disabled={busy} onclick={onread}>
					<CheckIcon aria-hidden="true" />
					{m.notif_mark_read()}
				</Button>
			{/if}
		</div>
	</div>
	<Button
		size="icon"
		variant="ghost"
		class="shrink-0"
		disabled={busy}
		aria-label={m.notif_delete()}
		onclick={ondelete}
	>
		<Trash2Icon aria-hidden="true" />
	</Button>
</li>
