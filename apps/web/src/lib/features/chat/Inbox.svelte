<script lang="ts">
	import { resolve } from '$app/paths';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { session } from '#lib/session.svelte.js';
	import { getChatLive } from './context';
	import PresenceDot from './PresenceDot.svelte';
	import { createConversationsQuery } from './queries';
	import { clock, initials, nameOf, otherOf, previewOf } from './text';
	import { conversationStatuses, type ConversationStatus } from './types';

	let { activeId = null }: { activeId?: string | null } = $props();

	const live = getChatLive();
	const me = $derived(session.user?.id ?? '');
	let status = $state<ConversationStatus>('active');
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
	const emptyBody: Record<ConversationStatus, () => string> = {
		active: m.chat_empty_active,
		archived: m.chat_empty_archived,
		blocked: m.chat_empty_blocked
	};
</script>

<section class="flex min-h-0 flex-col gap-3" aria-labelledby="chat-inbox-title">
	<div class="flex items-center justify-between gap-2">
		<h1 id="chat-inbox-title" class="text-2xl font-extrabold tracking-tight">{m.chat_title()}</h1>
		<span class="text-xs text-muted-foreground" role="status" data-testid="chat-connection">
			{live.live ? m.chat_live() : m.chat_fallback_short()}
		</span>
	</div>
	<div class="flex flex-wrap gap-1" role="group" aria-label={m.chat_tabs_label()}>
		{#each conversationStatuses as s (s)}
			<Button
				size="sm"
				class="min-h-9"
				variant={status === s ? 'default' : 'outline'}
				aria-pressed={status === s}
				onclick={() => (status = s)}
			>
				{tabLabel[s]()}
			</Button>
		{/each}
	</div>

	{#if list.isPending}
		<Loading rows={4} />
	{:else if list.isError}
		<ErrorState error={list.error} retry={() => list.refetch()} />
	{:else if items.length === 0}
		<Empty title={m.chat_empty_title()} description={emptyBody[status]()} />
	{:else}
		<ul
			class="flex flex-col divide-y rounded-xl border"
			aria-busy={list.isFetching}
			data-testid="chat-inbox"
		>
			{#each items as c (c.id)}
				{@const other = otherOf(c, me)}
				{@const name = nameOf(other)}
				<li>
					<a
						href={resolve(localized(`/messages/${c.id}`))}
						class={[
							'flex min-h-16 items-center gap-3 px-3 py-3 transition-colors hover:bg-muted/60',
							c.id === activeId && 'bg-muted'
						]}
						aria-current={c.id === activeId ? 'page' : undefined}
						data-testid="chat-inbox-item"
					>
						<span class="relative shrink-0">
							{#if other.avatar_url}
								<img src={other.avatar_url} alt="" class="size-10 rounded-full object-cover" />
							{:else}
								<span
									class="flex size-10 items-center justify-center rounded-full bg-primary/10 text-sm font-semibold text-primary"
									aria-hidden="true"
								>
									{initials(name)}
								</span>
							{/if}
							<PresenceDot status={other.presence} class="absolute -right-0.5 -bottom-0.5" />
						</span>
						<span class="flex min-w-0 flex-1 flex-col">
							<span class="flex items-baseline justify-between gap-2">
								<span class="truncate font-semibold">{name}</span>
								<span class="shrink-0 text-xs text-muted-foreground">
									{clock(c.last_message_at ?? c.created_at, getLocale())}
								</span>
							</span>
							{#if other.organization || c.job}
								<span class="truncate text-xs text-muted-foreground">
									{[other.organization, c.job?.title ?? (c.job ? m.chat_job_unavailable() : null)]
										.filter(Boolean)
										.join(' · ')}
								</span>
							{/if}
							<span class="flex items-center justify-between gap-2">
								<span
									class={[
										'truncate text-sm',
										c.unread_count > 0 ? 'font-medium' : 'text-muted-foreground'
									]}
								>
									{previewOf(c, me)}
								</span>
								{#if c.unread_count > 0}
									<span
										class="min-w-5 shrink-0 rounded-full bg-primary px-1.5 text-center text-xs leading-5 font-bold text-primary-foreground"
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
