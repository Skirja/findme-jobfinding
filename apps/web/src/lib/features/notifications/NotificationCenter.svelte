<script lang="ts">
	import CheckCheckIcon from '@lucide/svelte/icons/check-check';
	import SettingsIcon from '@lucide/svelte/icons/settings';
	import { tick } from 'svelte';
	import { resolve } from '$app/paths';
	import { SvelteSet, createSubscriber } from 'svelte/reactivity';
	import { toast } from 'svelte-sonner';
	import {
		NativeSelect,
		Pager,
		focusAndReveal,
		undoToast
	} from '#lib/components/patterns/index.js';
	import PageHeader from '#lib/components/shell/PageHeader.svelte';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import { EmptyNotifications } from '#lib/components/illustrations/index.js';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { session } from '#lib/session.svelte.js';
	import { param, urlState } from '#lib/url-state.svelte.js';
	import { notifErrorMessage } from './errors';
	import NotificationItem from './NotificationItem.svelte';
	import {
		createDeleteNotification,
		createMarkAllRead,
		createMarkRead,
		createNotificationsQuery
	} from './queries';
	import { notificationTarget, typeLabel } from './text';
	import { notificationTypes, type Notification, type ReadFilter } from './types';

	/**
	 * The notification center (FR-901–FR-905). The read filter, the type and the page live in the
	 * URL (auth-comms-09, TDD §7.5) and every change the user makes adds a history entry, so Back
	 * walks them; stepping back from a page that no longer exists replaces the entry.
	 * "Buka" is a link: marking the notification read runs on the side (auth-comms-10). Deleting
	 * hides the item at once and commits after the undo window (auth-comms-18, T4).
	 */
	const PER_PAGE = 20;
	const READ_FILTERS = ['all', 'unread', 'read'] as const satisfies readonly ReadFilter[];
	/** The contract's `page` is an int32. */
	const MAX_PAGE = 2_147_483_647;

	const view = urlState(
		{
			read: param.enum(READ_FILTERS, 'all'),
			type: param.enum(['', ...notificationTypes], ''),
			page: param.number(1, { min: 1, max: MAX_PAGE, integer: true })
		},
		{ push: true }
	);
	const read = $derived(view.values.read);
	const type = $derived(view.values.type === '' ? null : view.values.type);
	const pageNo = $derived(view.values.page);

	/** IDs of the notifications with a request in flight. */
	const busy = new SvelteSet<string>();
	/** IDs hidden while their delete waits out the undo window. */
	const hidden = new SvelteSet<string>();

	// Relative times ("5 menit lalu") move on while the page stays open: reading the clock
	// subscribes to a 30 s tick.
	const everyHalfMinute = createSubscriber((update) => {
		const timer = setInterval(update, 30_000);
		return () => clearInterval(timer);
	});
	const clock = {
		get now() {
			everyHalfMinute();
			return new Date();
		}
	};

	const list = createNotificationsQuery(() => ({
		read,
		type,
		page: pageNo,
		perPage: PER_PAGE
	}));
	const markRead = createMarkRead();
	const markAll = createMarkAllRead();
	const remove = createDeleteNotification();

	const meta = $derived(list.data?.meta);
	const items = $derived((list.data?.items ?? []).filter((n) => !hidden.has(n.id)));
	const filtered = $derived(read !== 'all' || type !== null);
	const readFilters: { value: ReadFilter; label: () => string }[] = [
		{ value: 'all', label: m.notif_filter_all },
		{ value: 'unread', label: m.notif_filter_unread },
		{ value: 'read', label: m.notif_filter_read }
	];
	const typeOptions = $derived([
		{ value: '', label: m.notif_type_all() },
		...notificationTypes.map((t) => ({ value: t, label: typeLabel(t) }))
	]);

	function setRead(v: ReadFilter) {
		void view.set({ read: v, page: undefined });
	}

	function setType(v: string) {
		const next = notificationTypes.find((t) => t === v) ?? '';
		void view.set({ type: next, page: undefined });
	}

	// A later page can empty out: the last item deleted or read under "Belum dibaca", here or
	// in another tab (seen by the 30 s poll), or a stale link. Once the server's meta says so,
	// step back to the last page that still exists, replacing the history entry: Back must not
	// return to the page that is gone, which would step forward again at once.
	$effect(() => {
		if (!meta) return;
		const last = Math.max(1, meta.total_pages);
		if (pageNo > last) void view.set({ page: last === 1 ? undefined : last }, { push: false });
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

	/** Opening never waits for, nor depends on, marking the notification read. */
	function opened(n: Notification) {
		if (n.is_read) return;
		markRead.mutateAsync(n.id).catch(() => {
			// It simply stays unread; the user is already on the target page.
		});
	}

	/** The title of a notification in the list: where focus goes when it is the one to read. */
	function titleOf(id: string | undefined): HTMLElement | null {
		if (!id) return null;
		return document.querySelector<HTMLElement>(`[data-notification-id="${CSS.escape(id)}"] h3`);
	}

	async function del(n: Notification) {
		const at = items.findIndex((i) => i.id === n.id);
		// The delete button goes away with the item: focus moves on to the next notification, or
		// the one before, or the list's heading once none is left.
		const neighbour = items[at + 1]?.id ?? items[at - 1]?.id;
		hidden.add(n.id);
		undoToast(() => remove.mutateAsync(n.id), {
			message: m.notif_deleted(),
			onundo: () => {
				hidden.delete(n.id);
				return () => titleOf(n.id);
			},
			onerror: (err) => {
				hidden.delete(n.id);
				toast.error(notifErrorMessage(err));
			}
		});
		await tick();
		focusAndReveal(() => titleOf(neighbour) ?? document.getElementById('notification-results'));
	}

	/**
	 * "Tandai dibaca" goes away once the notification is read, and under "Belum dibaca" the whole
	 * item does: focus stays on that notification's title, or moves on as after a delete.
	 */
	async function readOne(n: Notification) {
		const at = items.findIndex((i) => i.id === n.id);
		const neighbour = items[at + 1]?.id ?? items[at - 1]?.id;
		const stays = read !== 'unread';
		if (!(await run(n.id, () => markRead.mutateAsync(n.id)))) return;
		await tick();
		focusAndReveal(
			() =>
				(stays ? titleOf(n.id) : null) ??
				titleOf(neighbour) ??
				document.getElementById('notification-results')
		);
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
	<PageHeader
		title={m.notif_title()}
		description={meta && meta.unread_count > 0
			? `${m.notif_description()} · ${m.notif_unread_count({ count: meta.unread_count })}`
			: m.notif_description()}
	>
		{#snippet actions()}
			<Button
				variant="outline"
				disabled={markAll.isPending || !meta || meta.unread_count === 0}
				onclick={readAll}
			>
				<CheckCheckIcon aria-hidden="true" />
				{m.notif_mark_all_read()}
			</Button>
			<a
				href={resolve(localized('/notifications/preferences'))}
				class={buttonVariants({ variant: 'ghost' })}
			>
				<SettingsIcon aria-hidden="true" />
				{m.notif_prefs_link()}
			</a>
		{/snippet}
	</PageHeader>
	{#if meta && meta.unread_count > 0}
		<p class="sr-only" data-testid="unread-count">
			{m.notif_unread_count({ count: meta.unread_count })}
		</p>
	{/if}

	<div class="flex flex-wrap items-end justify-between gap-3">
		<div class="flex flex-wrap gap-1" role="group" aria-label={m.notif_filter_label()}>
			{#each readFilters as f (f.value)}
				<Button
					size="sm"
					variant={read === f.value ? 'secondary' : 'outline'}
					class={read === f.value
						? 'border-outline bg-secondary-container text-on-secondary-container'
						: ''}
					aria-pressed={read === f.value}
					onclick={() => setRead(f.value)}
				>
					{f.label()}
				</Button>
			{/each}
		</div>
		<label class="flex items-center gap-2 text-body-md">
			<span class="text-on-surface-variant">{m.notif_filter_type()}</span>
			<NativeSelect
				class="w-auto min-w-44"
				value={type ?? ''}
				options={typeOptions}
				onchange={(e) => setType(e.currentTarget.value)}
			/>
		</label>
	</div>

	<h2 id="notification-results" class="sr-only" tabindex="-1">{m.notif_title()}</h2>
	{#if list.isPending}
		<Loading variant="list" rows={5} />
	{:else if list.isError}
		<ErrorState error={list.error} retry={() => list.refetch()} />
	{:else if items.length === 0}
		<Empty
			title={m.notif_empty_title()}
			description={filtered ? m.notif_empty_filtered() : m.notif_empty_body()}
		>
			{#snippet illustration()}<EmptyNotifications />{/snippet}
		</Empty>
	{:else}
		<ul class="flex flex-col gap-3" aria-busy={list.isFetching}>
			{#each items as n (n.id)}
				{@const target = session.role ? notificationTarget(n, session.role) : null}
				<NotificationItem
					now={clock.now}
					notification={n}
					busy={busy.has(n.id)}
					{target}
					onopen={() => opened(n)}
					onread={() => void readOne(n)}
					ondelete={() => void del(n)}
				/>
			{/each}
		</ul>
	{/if}
	{#if meta && meta.total_pages > 1}
		<Pager
			page={pageNo}
			total={meta.total_pages}
			label={m.notif_pager_label()}
			href={(p) => view.href({ page: p })}
			onchange={(p) => void view.set({ page: p })}
			focusTarget="#notification-results"
		/>
	{/if}
</div>
