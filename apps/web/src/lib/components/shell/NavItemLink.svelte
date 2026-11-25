<script lang="ts">
	import { untrack } from 'svelte';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import * as Tooltip from '#lib/components/ui/tooltip/index.js';
	import { createConversationsQuery } from '#lib/features/chat/queries.js';
	import { createUnreadCountQuery } from '#lib/features/notifications/queries.js';
	import { badgeCount } from '#lib/features/notifications/text.js';
	import { isCurrent, localized, type NavItem } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { session } from '#lib/session.svelte.js';

	/**
	 * One destination of the role navigation. `rail` and `sheet` are full-width rows with the
	 * whole label; `compact` (collapsed rail, bottom bar) stacks the icon pill over the short
	 * label. The current item gets aria-current="page" on a secondary-container pill and a bold
	 * label, so it is told apart by more than the tonal fill. `tooltip` (collapsed rail) shows the
	 * full label on hover and focus, where a long one is cut off. Needs a Tooltip.Provider.
	 */
	let {
		item,
		variant,
		tooltip = false,
		onselect
	}: {
		item: NavItem;
		variant: 'rail' | 'compact' | 'sheet';
		tooltip?: boolean;
		onselect?: () => void;
	} = $props();

	// Each link is keyed by its item, so its badge source is fixed for the component's life.
	// The counts come from the queries the top bar already runs (same query keys, one request).
	const badge = untrack(() => item.badge);
	const unread =
		badge === 'notifications'
			? createUnreadCountQuery(() =>
					session.status === 'loading'
						? undefined
						: session.status === 'authenticated'
							? (session.user?.id ?? null)
							: null
				)
			: null;
	const conversations =
		badge === 'messages'
			? createConversationsQuery(
					() => 'active',
					() => true
				)
			: null;

	const count = $derived.by(() => {
		if (unread) return unread.data ?? 0;
		if (conversations) {
			return (conversations.data?.pages ?? [])
				.flatMap((p) => p.items)
				.reduce((sum, c) => sum + c.unread_count, 0);
		}
		return 0;
	});

	const current = $derived(isCurrent(page.url.pathname, item.href));
	const label = $derived(item.label());
	const shown = $derived(variant === 'compact' && item.short ? item.short() : label);
	// The accessible name is always the full label (it contains the short one, WCAG 2.5.3),
	// followed by the unread count.
	const name = $derived(count > 0 ? `${label}, ${m.shell_nav_badge({ count })}` : label);
	const Icon = $derived(item.icon);
</script>

{#snippet compact(props: Record<string, unknown>)}
	<a
		{...props}
		href={resolve(localized(item.href))}
		aria-current={current ? 'page' : undefined}
		aria-label={name === shown ? undefined : name}
		onclick={onselect}
		class="group flex min-h-14 w-full min-w-0 flex-col items-center justify-center gap-1 rounded-shape-md py-1.5 text-label-md text-on-surface-variant aria-[current=page]:font-bold aria-[current=page]:text-on-surface"
	>
		<span
			data-nav-indicator
			class="state-layer relative flex h-8 w-14 items-center justify-center rounded-shape-full group-hover:[--state-layer-opacity:0.08] group-aria-[current=page]:bg-secondary-container group-aria-[current=page]:text-on-secondary-container"
		>
			<Icon class="size-6" aria-hidden="true" />
			{#if count > 0}
				<span
					data-testid="nav-badge"
					aria-hidden="true"
					class="absolute -top-0.5 left-[calc(50%+4px)] h-4 min-w-4 rounded-shape-full bg-destructive px-1 text-center text-label-sm leading-4 text-destructive-foreground tabular-nums"
				>
					{badgeCount(count)}
				</span>
			{/if}
		</span>
		<!-- At 320 px five items share the bar: the label steps down to label-sm size. -->
		<span class="max-w-full truncate px-0.5 max-[359px]:text-[11px] max-[359px]:tracking-normal"
			>{shown}</span
		>
	</a>
{/snippet}

{#if variant === 'compact' && tooltip}
	<Tooltip.Root>
		<Tooltip.Trigger>
			{#snippet child({ props })}
				{@render compact(props)}
			{/snippet}
		</Tooltip.Trigger>
		<Tooltip.Content side="right">{label}</Tooltip.Content>
	</Tooltip.Root>
{:else if variant === 'compact'}
	{@render compact({})}
{:else}
	<a
		href={resolve(localized(item.href))}
		aria-current={current ? 'page' : undefined}
		aria-label={count > 0 ? name : undefined}
		onclick={onselect}
		class="state-layer flex h-14 w-full min-w-0 items-center gap-3 rounded-shape-full px-4 text-label-lg text-on-surface-variant aria-[current=page]:bg-secondary-container aria-[current=page]:font-bold aria-[current=page]:text-on-secondary-container"
	>
		<Icon class="size-6 shrink-0" aria-hidden="true" />
		<span class="min-w-0 flex-1 truncate">{shown}</span>
		{#if count > 0}
			<span data-testid="nav-badge" aria-hidden="true" class="shrink-0 text-label-md tabular-nums">
				{badgeCount(count)}
			</span>
		{/if}
	</a>
{/if}
