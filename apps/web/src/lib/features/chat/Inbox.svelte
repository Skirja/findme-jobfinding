<script lang="ts">
	import SearchIcon from '@lucide/svelte/icons/search';
	import UsersIcon from '@lucide/svelte/icons/users';
	import { resolve } from '$app/paths';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import { EmptyInbox } from '#lib/components/illustrations/index.js';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { session } from '#lib/session.svelte.js';
	import { param, urlState } from '#lib/url-state.svelte.js';
	import { getChatLive } from './context';
	import { degraded } from './connection.svelte';
	import PresenceDot from './PresenceDot.svelte';
	import { createConversationsQuery } from './queries';
	import { clock, initials, nameOf, otherOf, previewOf } from './text';
	import { conversationStatuses, type ConversationStatus } from './types';

	/**
	 * The conversation list (UI-07, design doc §B.12). The tab lives in the URL (`?status=`,
	 * auth-comms-09) and every conversation link keeps it, so the list comes back the same after
	 * a reload, a shared link or Back. The empty inbox offers the role's next step (auth-comms-12).
	 */
	let { activeId = null }: { activeId?: string | null } = $props();

	const live = getChatLive();
	const down = degraded(() => live.live);
	const me = $derived(session.user?.id ?? '');
	const view = urlState({ status: param.enum(conversationStatuses, 'active') }, { push: true });
	const status = $derived(view.values.status);
	const list = createConversationsQuery(
		() => status,
		() => live.live
	);
	const items = $derived(list.data?.pages.flatMap((p) => p.items) ?? []);
	const tabLabel: Record<ConversationStatus, () => string> = {
		active: m.chat_tab_active,
		archived: m.chat_tab_archived,
		blocked: m.chat_tab_blocked
	};
	const emptyBody = $derived(
		status === 'archived'
			? m.chat_empty_archived()
			: status === 'blocked'
				? m.chat_empty_blocked()
				: session.role === 'employer'
					? m.chat_empty_active_employer()
					: m.chat_empty_active_seeker()
	);

	/** A conversation link that keeps the tab (the default tab adds nothing). */
	function conversationHref(id: string) {
		const query = status === 'active' ? '' : `?status=${status}`;
		return resolve(localized(`/messages/${id}${query}`));
	}
</script>

<section class="flex min-h-0 flex-col gap-3" aria-labelledby="chat-inbox-title">
	<div class="flex items-center justify-between gap-2">
		<h1 id="chat-inbox-title" class="text-headline-sm text-on-surface">{m.chat_title()}</h1>
		<!-- Not a live region: only the newest incoming message is announced (§B.12, auth-comms-13). -->
		<span class="text-label-md text-on-surface-variant" data-testid="chat-connection">
			{live.live ? m.chat_live() : down.current ? m.chat_fallback_short() : m.chat_connecting()}
		</span>
	</div>
	<div class="flex flex-wrap gap-1" role="group" aria-label={m.chat_tabs_label()}>
		{#each conversationStatuses as s (s)}
			<Button
				size="sm"
				variant={status === s ? 'secondary' : 'outline'}
				class={status === s
					? 'border-outline bg-secondary-container text-on-secondary-container'
					: ''}
				aria-pressed={status === s}
				onclick={() => view.set({ status: s })}
			>
				{tabLabel[s]()}
			</Button>
		{/each}
	</div>

	{#if list.isPending}
		<Loading variant="list" rows={4} />
	{:else if list.isError}
		<ErrorState error={list.error} retry={() => list.refetch()} />
	{:else if items.length === 0}
		<Empty title={m.chat_empty_title()} description={emptyBody}>
			{#snippet illustration()}<EmptyInbox />{/snippet}
			{#snippet action()}
				{#if status === 'active' && session.role === 'employer'}
					<a href={resolve(localized('/employer/applicants'))} class={buttonVariants()}>
						<UsersIcon aria-hidden="true" />
						{m.chat_empty_cta_employer()}
					</a>
				{:else if status === 'active' && session.role === 'seeker'}
					<a href={resolve(localized('/jobs'))} class={buttonVariants()}>
						<SearchIcon aria-hidden="true" />
						{m.chat_empty_cta_seeker()}
					</a>
				{/if}
			{/snippet}
		</Empty>
	{:else}
		<ul
			class="flex flex-col divide-y divide-outline-variant overflow-hidden rounded-shape-lg border border-outline-variant"
			aria-busy={list.isFetching}
			data-testid="chat-inbox"
		>
			{#each items as c (c.id)}
				{@const other = otherOf(c, me)}
				{@const name = nameOf(other)}
				<li>
					<a
						href={conversationHref(c.id)}
						class={[
							'state-layer flex min-h-16 items-center gap-3 px-3 py-3',
							c.id === activeId && 'bg-secondary-container text-on-secondary-container'
						]}
						aria-current={c.id === activeId ? 'page' : undefined}
						data-testid="chat-inbox-item"
					>
						<span class="relative shrink-0">
							{#if other.avatar_url}
								<img src={other.avatar_url} alt="" class="size-10 rounded-full object-cover" />
							{:else}
								<span
									class="flex size-10 items-center justify-center rounded-full bg-primary-container text-label-lg text-on-primary-container"
									aria-hidden="true"
								>
									{initials(name)}
								</span>
							{/if}
							<PresenceDot status={other.presence} class="absolute -right-0.5 -bottom-0.5" />
						</span>
						<span class="flex min-w-0 flex-1 flex-col">
							<span class="flex items-baseline justify-between gap-2">
								<span class="truncate text-title-sm">{name}</span>
								<span class="shrink-0 text-label-sm text-on-surface-variant">
									{clock(c.last_message_at ?? c.created_at, getLocale())}
								</span>
							</span>
							{#if other.organization || c.job}
								<span class="truncate text-body-sm text-on-surface-variant">
									{[other.organization, c.job?.title ?? (c.job ? m.chat_job_unavailable() : null)]
										.filter(Boolean)
										.join(' · ')}
								</span>
							{/if}
							<span class="flex items-center justify-between gap-2">
								<span
									class={[
										'truncate text-body-md',
										c.unread_count > 0 ? 'font-semibold text-on-surface' : 'text-on-surface-variant'
									]}
								>
									{previewOf(c, me)}
								</span>
								{#if c.unread_count > 0}
									<span
										class="min-w-5 shrink-0 rounded-full bg-primary px-1.5 text-center text-label-sm leading-5 text-primary-foreground"
										aria-label={m.chat_unread({ count: c.unread_count })}
										data-testid="chat-unread"
									>
										{c.unread_count > 99 ? '99+' : c.unread_count}
									</span>
								{/if}
							</span>
						</span>
					</a>
				</li>
			{/each}
		</ul>
		{#if list.hasNextPage}
			<Button
				variant="outline"
				disabled={list.isFetchingNextPage}
				onclick={() => list.fetchNextPage()}
			>
				{list.isFetchingNextPage ? m.chat_loading_more() : m.chat_load_more()}
			</Button>
		{/if}
	{/if}
</section>
