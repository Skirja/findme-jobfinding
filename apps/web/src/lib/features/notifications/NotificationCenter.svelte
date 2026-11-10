<script lang="ts">
	import CheckCheckIcon from '@lucide/svelte/icons/check-check';
	import SettingsIcon from '@lucide/svelte/icons/settings';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { SvelteSet, createSubscriber } from 'svelte/reactivity';
	import { toast } from 'svelte-sonner';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { selectClass } from '#lib/features/profile/form.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { session } from '#lib/session.svelte.js';
	import { notifErrorMessage } from './errors';
	import NotificationItem from './NotificationItem.svelte';
	import {
		createDeleteNotification,
		createMarkAllRead,
		createMarkRead,
		createNotificationsQuery
	} from './queries';
	import { notificationTarget, typeLabel } from './text';
	import {
		notificationTypes,
		type Notification,
		type NotificationType,
		type ReadFilter
	} from './types';

	const PER_PAGE = 20;
	let read = $state<ReadFilter>('all');
	let type = $state<NotificationType | null>(null);
	let page = $state(1);
	/** IDs of the notifications with a request in flight. */
	const busy = new SvelteSet<string>();

	// Relative times ("5 menit lalu") move on while the page stays open: reading the clock
	// subscribes to a 30 s tick.
	const tick = createSubscriber((update) => {
		const timer = setInterval(update, 30_000);
		return () => clearInterval(timer);
	});
	const clock = {
		get now() {
			tick();
			return new Date();
		}
	};

	const list = createNotificationsQuery(() => ({ read, type, page, perPage: PER_PAGE }));
	const markRead = createMarkRead();
	const markAll = createMarkAllRead();
	const remove = createDeleteNotification();

	const meta = $derived(list.data?.meta);
	const items = $derived(list.data?.items ?? []);
	const filtered = $derived(read !== 'all' || type !== null);
	const readFilters: { value: ReadFilter; label: () => string }[] = [
		{ value: 'all', label: m.notif_filter_all },
		{ value: 'unread', label: m.notif_filter_unread },
		{ value: 'read', label: m.notif_filter_read }
	];

	function setRead(v: ReadFilter) {
		read = v;
		page = 1;
	}

	function setType(v: string) {
		type = v === '' ? null : (v as NotificationType);
		page = 1;
	}

	// A later page can empty out: the last item deleted or read under "Belum dibaca", here or
	// in another tab (seen by the 30 s poll). Once the server's meta says so, step back to the
	// last page that still exists.
	$effect(() => {
		if (!meta) return;
		const last = Math.max(1, meta.total_pages);
		if (page > last) page = last;
	});

	async function run(id: string, fn: () => Promise<unknown>): Promise<boolean> {
		busy.add(id);
		try {
			await fn();
			return true;
		} catch (err) {
			toast.error(notifErrorMessage(err));
			return false;
		} finally {
			busy.delete(id);
		}
	}

	async function open(n: Notification, target: string) {
		if (!n.is_read && !(await run(n.id, () => markRead.mutateAsync(n.id)))) return;
		await goto(resolve(localized(target)));
	}

	async function del(n: Notification) {
		if (await run(n.id, () => remove.mutateAsync(n.id))) toast.success(m.notif_deleted());
	}

	async function readAll() {
		try {
			const n = await markAll.mutateAsync();
			toast.success(
				n === 0
					? m.notif_marked_none()
					: n === 1
						? m.notif_marked_one()
						: m.notif_marked_all({ count: n })
			);
		} catch (err) {
			toast.error(notifErrorMessage(err));
		}
	}
</script>

<div class="mx-auto flex w-full max-w-3xl flex-col gap-6">
	<div class="flex flex-wrap items-start justify-between gap-3">
		<div class="flex flex-col gap-1">
			<h1 class="text-3xl font-extrabold tracking-tight">{m.notif_title()}</h1>
			<p class="text-sm text-muted-foreground">
				{m.notif_description()}
				{#if meta && meta.unread_count > 0}
					<span class="font-medium text-foreground" data-testid="unread-count">
						· {m.notif_unread_count({ count: meta.unread_count })}
					</span>
				{/if}
			</p>
		</div>
		<div class="flex flex-wrap gap-2">
			<Button
				variant="outline"
				size="sm"
				disabled={markAll.isPending || !meta || meta.unread_count === 0}
				onclick={readAll}
			>
				<CheckCheckIcon aria-hidden="true" />
				{m.notif_mark_all_read()}
			</Button>
			<a
				href={resolve(localized('/notifications/preferences'))}
				class={buttonVariants({ variant: 'ghost', size: 'sm' })}
			>
				<SettingsIcon aria-hidden="true" />
				{m.notif_prefs_link()}
			</a>
		</div>
	</div>

	<div class="flex flex-wrap items-end justify-between gap-3">
		<div class="flex flex-wrap gap-1" role="group" aria-label={m.notif_filter_label()}>
			{#each readFilters as f (f.value)}
				<Button
					size="sm"
					variant={read === f.value ? 'default' : 'outline'}
					aria-pressed={read === f.value}
					onclick={() => setRead(f.value)}
				>
					{f.label()}
				</Button>
			{/each}
		</div>
		<label class="flex items-center gap-2 text-sm">
			<span class="text-muted-foreground">{m.notif_filter_type()}</span>
			<select
				class={[selectClass, 'w-auto']}
				value={type ?? ''}
				onchange={(e) => setType(e.currentTarget.value)}
			>
				<option value="">{m.notif_type_all()}</option>
				{#each notificationTypes as t (t)}
					<option value={t}>{typeLabel(t)}</option>
				{/each}
			</select>
		</label>
	</div>

	{#if list.isPending}
		<Loading rows={5} />
	{:else if list.isError}
		<ErrorState error={list.error} retry={() => list.refetch()} />
	{:else if items.length === 0}
		<Empty
			title={m.notif_empty_title()}
			description={filtered ? m.notif_empty_filtered() : m.notif_empty_body()}
		/>
	{:else}
		<ul class="flex flex-col gap-3" aria-busy={list.isFetching}>
			{#each items as n (n.id)}
				{@const target = session.role ? notificationTarget(n, session.role) : null}
				<NotificationItem
					now={clock.now}
					notification={n}
					busy={busy.has(n.id)}
					onopen={target ? () => open(n, target) : null}
					onread={() => run(n.id, () => markRead.mutateAsync(n.id))}
					ondelete={() => del(n)}
				/>
			{/each}
		</ul>
		{#if meta && meta.total_pages > 1}
			<nav class="flex items-center justify-between gap-3" aria-label={m.notif_title()}>
				<Button variant="outline" size="sm" disabled={page <= 1} onclick={() => (page -= 1)}>
					{m.notif_prev()}
				</Button>
				<span class="text-sm text-muted-foreground">
					{m.notif_page({ page, total: meta.total_pages })}
				</span>
				<Button
					variant="outline"
					size="sm"
					disabled={page >= meta.total_pages}
					onclick={() => (page += 1)}
				>
					{m.notif_next()}
				</Button>
			</nav>
		{/if}
	{/if}
</div>
