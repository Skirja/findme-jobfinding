<script lang="ts">
	import ArchiveIcon from '@lucide/svelte/icons/archive';
	import ArrowDownIcon from '@lucide/svelte/icons/arrow-down';
	import ArrowLeftIcon from '@lucide/svelte/icons/arrow-left';
	import BanIcon from '@lucide/svelte/icons/ban';
	import CheckIcon from '@lucide/svelte/icons/check';
	import CheckCheckIcon from '@lucide/svelte/icons/check-check';
	import PaperclipIcon from '@lucide/svelte/icons/paperclip';
	import SendIcon from '@lucide/svelte/icons/send';
	import { resolve } from '$app/paths';
	import { useQueryClient } from '@tanstack/svelte-query';
	import { tick, untrack } from 'svelte';
	import type { Attachment } from 'svelte/attachments';
	import { MediaQuery, createSubscriber } from 'svelte/reactivity';
	import { toast } from 'svelte-sonner';
	import ConfirmAction from '#lib/components/patterns/ConfirmAction.svelte';
	import IconButton from '#lib/components/patterns/IconButton.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { isApiError } from '#lib/api/errors.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { session } from '#lib/session.svelte.js';
	import { backHref } from '#lib/url-state.svelte.js';
	import { getChatLive } from './context';
	import { MAX_CONTENT, contentSchema } from './frames';
	import { degraded } from './connection.svelte';
	import PresenceDot from './PresenceDot.svelte';
	import {
		createConversationQuery,
		createMessagesQuery,
		createPresenceQuery,
		createStatusMutation,
		markRead,
		refreshConversation,
		sendRest,
		upsertMessage
	} from './queries';
	import { chatErrorMessage, fileSize, initials, nameOf, otherOf } from './text';
	import {
		dayLabel,
		enterSends,
		groupByDay,
		isNearBottom,
		lastSeenText,
		newestIncoming,
		timeOfDay
	} from './timeline';
	import type { Message } from './types';
	import { StorageUploadError } from '#lib/features/profile/upload.js';
	import { ATTACHMENT_ACCEPT, checkAttachment, uploadAttachment } from './upload';

	/**
	 * One conversation (UI-07, design doc §B.12): the header with the partner's presence or when
	 * they were last seen (FR-409), the history grouped by day with a time on every bubble, smart
	 * auto-scroll with a "Pesan baru" jump, one polite live region for the newest incoming
	 * message only, and the composer (Enter adds a new line on a coarse pointer).
	 */
	let { id }: { id: string } = $props();

	const live = getChatLive();
	const client = useQueryClient();
	const locale = getLocale();
	const me = $derived(session.user?.id ?? '');
	const conversation = createConversationQuery(
		() => id,
		() => live.live
	);
	const history = createMessagesQuery(
		() => id,
		() => live.live
	);
	const archive = createStatusMutation('archive');
	const block = createStatusMutation('block');
	// A phone keyboard has no Shift+Enter habit: there Enter adds a new line (auth-comms-08).
	const coarse = new MediaQuery('pointer: coarse');
	// The fallback banner waits a moment, so a socket that is still connecting never flashes it.
	const down = degraded(() => live.live);

	const c = $derived(conversation.data);
	const other = $derived(c ? otherOf(c, me) : null);
	const presence = createPresenceQuery(
		() => other?.id ?? null,
		() => live.live
	);
	const blocked = $derived(c?.status === 'blocked');
	/** Oldest first for display; the API pages newest first. */
	const messages = $derived((history.data?.pages.flatMap((p) => p.items) ?? []).slice().reverse());
	const days = $derived(groupByDay(messages));

	// The typing indicator expires on its own: reading the clock subscribes to a 1 s tick.
	const tick1s = createSubscriber((update) => {
		const timer = setInterval(update, 1000);
		return () => clearInterval(timer);
	});
	const typing = $derived.by(() => {
		tick1s();
		return live.isTyping(id, Date.now());
	});
	// "Terakhir dilihat 5 menit yang lalu" and the day labels move on while the page stays open.
	const tick30s = createSubscriber((update) => {
		const timer = setInterval(update, 30_000);
		return () => clearInterval(timer);
	});
	const now = $derived.by(() => {
		tick30s();
		return new Date();
	});
	const peerStatus = $derived(
		other
			? lastSeenText(
					other.presence,
					other.presence === 'offline' ? (presence.data?.last_seen ?? null) : null,
					locale,
					now
				)
			: ''
	);

	let text = $state('');
	let sending = $state(false);
	let uploading = $state<number | null>(null);
	let attachError = $state<string | null>(null);
	let fileInput: HTMLInputElement | null = null;
	let scroller = $state<HTMLDivElement | null>(null);
	// WCAG 2.1.1: the message list scrolls, so keyboard users must be able to focus it to
	// scroll (axe scrollable-region-focusable). Svelte's static a11y_no_noninteractive_tabindex
	// check rejects any tabindex on a non-interactive region, so it is set at runtime
	// (ADR-0035 §9). The region itself is not live: only the newest incoming message is.
	const keepScroller: Attachment<HTMLDivElement> = (node) => {
		node.tabIndex = 0;
		scroller = node;
		return () => {
			scroller = null;
		};
	};
	const keepFileInput: Attachment<HTMLInputElement> = (node) => {
		fileInput = node;
		return () => {
			fileInput = null;
		};
	};
	const length = $derived([...text.trim()].length);
	// The contract's text rule (contentSchema mirrors the OpenAPI constraint).
	const valid = $derived(contentSchema.safeParse(text).success);
	const tooLong = $derived(length > MAX_CONTENT);

	// Whether the tab is visible: reading it subscribes to visibilitychange, so messages that
	// arrived while the tab was hidden are marked read when the user comes back (FR-407).
	const visibility = createSubscriber((update) => {
		document.addEventListener('visibilitychange', update);
		return () => document.removeEventListener('visibilitychange', update);
	});
	const visible = $derived.by(() => {
		visibility();
		return document.visibilityState !== 'hidden';
	});

	// Smart auto-scroll (auth-comms-07): the view follows a new message only when the reader is
	// already at the bottom or sent it; otherwise a "Pesan baru" chip offers the jump. Browsers
	// without scroll anchoring (Safari) are covered too, because nothing moves on its own.
	let atBottom = true;
	let unseen = $state(0);
	let lastNewest = '';

	function onScroll() {
		if (!scroller) return;
		atBottom = isNearBottom(scroller);
		if (atBottom) unseen = 0;
	}

	function toBottom() {
		if (!scroller) return;
		scroller.scrollTop = scroller.scrollHeight;
		atBottom = true;
		unseen = 0;
	}

	/** "Pesan baru" goes away once used: focus moves to the message list it scrolled. */
	function jumpToNew() {
		toBottom();
		scroller?.focus({ preventScroll: true });
	}

	$effect(() => {
		const newest = messages.at(-1);
		if (!newest || !scroller || newest.id === lastNewest) return;
		const first = lastNewest === '';
		lastNewest = newest.id;
		untrack(() => {
			if (first || newest.sender_id === me || atBottom) toBottom();
			else unseen += 1;
		});
	});

	/** Loads an older page and keeps the message the reader was looking at in place. */
	async function loadOlder() {
		const el = scroller;
		const fromEnd = el ? el.scrollHeight - el.scrollTop : 0;
		await history.fetchNextPage();
		await tick();
		if (el) el.scrollTop = el.scrollHeight - fromEnd;
	}

	// The one live region (auth-comms-13): it announces a message from the partner that arrives
	// while the conversation is open, never the history that is already on screen.
	let announcement = $state('');
	let primed = false;
	let announced: string | null = null;
	$effect(() => {
		if (history.isPending || !other) return;
		const incoming = newestIncoming(messages, me);
		const name = nameOf(other);
		untrack(() => {
			if (!primed) {
				primed = true;
				announced = incoming?.id ?? null;
				return;
			}
			if (!incoming || incoming.id === announced) return;
			announced = incoming.id;
			const body =
				incoming.type === 'file'
					? m.chat_preview_file({ name: incoming.attachment?.file_name ?? incoming.content })
					: incoming.content;
			announcement = m.chat_incoming_announce({ name, text: body });
		});
	});

	// Mark the other participant's messages read while the conversation is on screen
	// (FR-407); the server sends the read receipt (FR-408).
	let lastRead = '';
	$effect(() => {
		const newest = messages.findLast((x) => x.sender_id !== me && x.read_at === null);
		if (!newest || newest.id === lastRead || !visible) return;
		lastRead = newest.id;
		const sent = live.socket.send({
			type: 'read',
			data: { conversation_id: id, message_id: newest.id }
		});
		const done = sent ? Promise.resolve() : markRead(id, newest.id);
		done
			.then(() => {
				client.setQueryData(['chat', 'messages', id], (old: typeof history.data) =>
					old
						? {
								...old,
								pages: old.pages.map((p) => ({
									...p,
									items: p.items.map((x) =>
										x.sender_id !== me && x.read_at === null
											? { ...x, read_at: new Date().toISOString() }
											: x
									)
								}))
							}
						: old
				);
				refreshConversation(client, id);
			})
			.catch(() => {
				lastRead = '';
			});
	});

	// Typing indicator out (FR-410): at most one "typing" frame every 3 s, "stopped" on idle.
	let typingSentAt = 0;
	let idleTimer: ReturnType<typeof setTimeout> | null = null;
	function onInput() {
		if (blocked) return;
		const at = Date.now();
		if (at - typingSentAt > 3000) {
			typingSentAt = at;
			live.socket.send({ type: 'typing', data: { conversation_id: id, is_typing: true } });
		}
		if (idleTimer) clearTimeout(idleTimer);
		idleTimer = setTimeout(stopTyping, 4000);
	}
	function stopTyping() {
		if (idleTimer) clearTimeout(idleTimer);
		idleTimer = null;
		if (typingSentAt === 0) return;
		typingSentAt = 0;
		live.socket.send({ type: 'typing', data: { conversation_id: id, is_typing: false } });
	}

	/** Sends over the socket when it is open, otherwise over REST (FR-404, FR-405). */
	async function deliver(body: {
		type: 'text' | 'file';
		content?: string;
		attachment_key?: string;
	}) {
		const m2: Message = live.live
			? await live.socket.sendMessage({ conversation_id: id, ...body })
			: await sendRest(id, body);
		upsertMessage(client, m2);
		refreshConversation(client, id);
	}

	async function send(e?: Event) {
		e?.preventDefault();
		const content = text.trim();
		if (!valid || sending || blocked) return;
		sending = true;
		stopTyping();
		try {
			await deliver({ type: 'text', content });
			text = '';
		} catch (err) {
			toast.error(chatErrorMessage(err));
			if (isApiError(err) && err.code === 'INVALID_STATE') void conversation.refetch();
		} finally {
			sending = false;
		}
	}

	function onKeydown(e: KeyboardEvent) {
		if (enterSends(e, coarse.current)) void send(e);
	}

	async function attach(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		input.value = '';
		if (!file) return;
		const problem = checkAttachment(file);
		if (problem) {
			toast.error(
				problem === 'size'
					? m.chat_file_too_large()
					: problem === 'empty'
						? m.chat_file_empty()
						: m.chat_file_type()
			);
			return;
		}
		uploading = 0;
		attachError = null;
		try {
			const key = await uploadAttachment(id, file, (f) => (uploading = f));
			await deliver({ type: 'file', attachment_key: key });
		} catch (err) {
			// Shown inline as well as in a toast, so a failed upload is never silent.
			attachError =
				err instanceof StorageUploadError ? m.chat_err_storage() : chatErrorMessage(err);
			toast.error(attachError);
		} finally {
			uploading = null;
		}
	}

	async function doArchive() {
		try {
			await archive.mutateAsync(id);
			toast.success(m.chat_archived());
		} catch (err) {
			toast.error(chatErrorMessage(err));
		}
	}

	async function doBlock() {
		await block.mutateAsync(id);
		toast.success(m.chat_blocked());
	}
</script>

<section
	class="flex h-[calc(100dvh-var(--header-h)-var(--bottom-bar-h)-3rem)] min-h-80 min-w-0 flex-col rounded-shape-lg border border-outline-variant bg-surface"
	aria-label={m.chat_conversation_label()}
>
	{#if conversation.isPending}
		<div class="p-4"><Loading rows={3} /></div>
	{:else if conversation.isError}
		<div class="p-4">
			{#if isApiError(conversation.error) && conversation.error.status === 404}
				<Empty title={m.chat_err_not_found()} description={m.chat_not_found_body()} />
			{:else}
				<ErrorState error={conversation.error} retry={() => conversation.refetch()} />
			{/if}
		</div>
	{:else if c && other}
		<header class="flex items-center gap-2 border-b border-outline-variant px-2 py-2 sm:px-3">
			<IconButton
				href={resolve(backHref('/messages'))}
				label={m.chat_back()}
				class="shrink-0 md:hidden"
			>
				<ArrowLeftIcon aria-hidden="true" />
			</IconButton>
			<span class="relative shrink-0">
				{#if other.avatar_url}
					<img src={other.avatar_url} alt="" class="size-10 rounded-full object-cover" />
				{:else}
					<span
						class="flex size-10 items-center justify-center rounded-full bg-primary-container text-label-lg text-on-primary-container"
						aria-hidden="true"
					>
						{initials(nameOf(other))}
					</span>
				{/if}
				<PresenceDot status={other.presence} class="absolute -right-0.5 -bottom-0.5" />
			</span>
			<div class="flex min-w-0 flex-1 flex-col">
				<h2 class="truncate text-title-md text-on-surface" data-testid="chat-peer-name">
					{nameOf(other)}
				</h2>
				<p class="truncate text-body-sm text-on-surface-variant">
					<span data-testid="chat-peer-presence">{peerStatus}</span>
					{#if other.organization}· {other.organization}{/if}
					{#if c.job}
						·
						{#if c.job.slug}
							<a class="underline" href={resolve(localized(`/jobs/${c.job.slug}`))}>{c.job.title}</a
							>
						{:else}
							{m.chat_job_unavailable()}
						{/if}
					{/if}
				</p>
			</div>
			{#if c.status === 'active'}
				<IconButton
					label={m.chat_archive()}
					class="shrink-0"
					disabled={archive.isPending}
					onclick={doArchive}
				>
					<ArchiveIcon aria-hidden="true" />
				</IconButton>
			{/if}
			{#if !blocked}
				<ConfirmAction
					title={m.chat_block_title()}
					description={m.chat_block_body()}
					objectName={nameOf(other)}
					confirmLabel={m.chat_block()}
					pendingLabel={m.common_blocking()}
					variant="destructive"
					onconfirm={doBlock}
				>
					{#snippet trigger({ props })}
						<IconButton {...props} label={m.chat_block()} class="shrink-0 text-destructive">
							<BanIcon aria-hidden="true" />
						</IconButton>
					{/snippet}
				</ConfirmAction>
			{/if}
		</header>

		{#if down.current}
			<p
				class="border-b border-outline-variant bg-warning-container px-3 py-1.5 text-body-sm text-on-warning-container"
				role="status"
				data-testid="chat-fallback"
			>
				{m.chat_fallback()}
			</p>
		{/if}

		<div class="relative flex min-h-0 flex-1 flex-col">
			<div
				{@attach keepScroller}
				onscroll={onScroll}
				class="flex min-h-0 flex-1 flex-col gap-2 overflow-y-auto p-3"
				data-testid="chat-messages"
				role="region"
				aria-label={m.chat_messages_label()}
			>
				{#if history.hasNextPage}
					<Button
						variant="outline"
						size="sm"
						class="self-center"
						disabled={history.isFetchingNextPage}
						onclick={loadOlder}
					>
						{history.isFetchingNextPage ? m.chat_loading_more() : m.chat_load_older()}
					</Button>
				{/if}
				{#if history.isPending}
					<Loading rows={3} />
				{:else if history.isError}
					<ErrorState error={history.error} retry={() => history.refetch()} headingLevel={3} />
				{:else if messages.length === 0}
					<p class="m-auto text-body-md text-on-surface-variant">
						{blocked ? m.chat_no_messages_yet() : m.chat_start_hint()}
					</p>
				{:else}
					<div class="flex flex-col gap-4">
						{#each days as day (day.key)}
							<div class="flex flex-col gap-2" data-testid="chat-day">
								<h3
									class="sticky top-0 z-10 self-center rounded-shape-full bg-surface-container-high px-3 py-1 text-label-md text-on-surface-variant"
								>
									{dayLabel(day.date, locale, now)}
								</h3>
								<ol class="flex flex-col gap-2">
									{#each day.items as msg (msg.id)}
										{@const mine = msg.sender_id === me}
										<li
											class={['flex', mine ? 'justify-end' : 'justify-start']}
											data-testid="chat-message"
										>
											<div
												class={[
													'max-w-[85%] rounded-shape-lg px-3 py-2 text-body-md break-words whitespace-pre-wrap sm:max-w-[70%]',
													mine
														? 'rounded-br-shape-xs bg-primary text-primary-foreground'
														: 'rounded-bl-shape-xs bg-surface-container-high text-on-surface'
												]}
											>
												{#if msg.type === 'file' && msg.attachment}
													<span class="flex items-center gap-2">
														<PaperclipIcon class="size-4 shrink-0" aria-hidden="true" />
														{#if msg.attachment.url}
															<a
																href={msg.attachment.url}
																rel="external noopener"
																target="_blank"
																class="underline"
																download={msg.attachment.file_name}
															>
																{msg.attachment.file_name}
															</a>
														{:else}
															<span>{msg.attachment.file_name}</span>
														{/if}
														<span class="text-label-sm opacity-75"
															>({fileSize(msg.attachment.file_size, locale)})</span
														>
													</span>
													{#if msg.content !== msg.attachment.file_name}<span class="mt-1 block"
															>{msg.content}</span
														>{/if}
												{:else}
													{msg.content}
												{/if}
												<span
													class={[
														'mt-1 flex items-center justify-end gap-1 text-label-sm',
														mine ? 'text-primary-foreground' : 'text-on-surface-variant'
													]}
												>
													<time datetime={msg.sent_at}>{timeOfDay(msg.sent_at, locale)}</time>
													{#if mine}
														{#if msg.read_at}
															<CheckCheckIcon class="size-3.5" aria-hidden="true" />
															<span class="sr-only" data-testid="chat-read">{m.chat_read()}</span>
														{:else}
															<CheckIcon class="size-3.5" aria-hidden="true" />
															<span class="sr-only">{m.chat_sent()}</span>
														{/if}
													{/if}
												</span>
											</div>
										</li>
									{/each}
								</ol>
							</div>
						{/each}
					</div>
				{/if}
				{#if typing}
					<p class="text-body-sm text-on-surface-variant italic" data-testid="chat-typing">
						{m.chat_typing({ name: nameOf(other) })}
					</p>
				{/if}
				<p class="sr-only" aria-live="polite" data-testid="chat-live-incoming">{announcement}</p>
			</div>
			{#if unseen > 0}
				<Button
					size="sm"
					class="absolute bottom-3 left-1/2 -translate-x-1/2 rounded-shape-full shadow-e2"
					onclick={jumpToNew}
					data-testid="chat-jump"
				>
					<ArrowDownIcon aria-hidden="true" />
					{m.chat_new_messages()}
				</Button>
			{/if}
		</div>

		{#if blocked}
			<p
				class="border-t border-outline-variant px-3 py-3 text-body-md text-on-surface-variant"
				role="status"
				data-testid="chat-blocked"
			>
				{m.chat_blocked_notice()}
			</p>
		{:else}
			<form class="flex items-end gap-2 border-t border-outline-variant p-2" onsubmit={send}>
				<input
					{@attach keepFileInput}
					type="file"
					class="hidden"
					accept={ATTACHMENT_ACCEPT}
					onchange={attach}
					data-testid="chat-file"
				/>
				<IconButton
					label={m.chat_attach()}
					side="top"
					class="shrink-0"
					disabled={uploading !== null}
					onclick={() => fileInput?.click()}
				>
					<PaperclipIcon aria-hidden="true" />
				</IconButton>
				<div class="flex min-w-0 flex-1 flex-col gap-1">
					<label for="chat-input" class="sr-only">{m.chat_input_label()}</label>
					<Textarea
						id="chat-input"
						rows={1}
						class="max-h-40 min-h-11 resize-none"
						placeholder={m.chat_input_placeholder()}
						enterkeyhint={coarse.current ? 'enter' : 'send'}
						bind:value={text}
						oninput={onInput}
						onblur={stopTyping}
						onkeydown={onKeydown}
						aria-invalid={tooLong}
						aria-describedby="chat-input-hint"
					/>
					<span
						id="chat-input-hint"
						class={[
							'flex justify-between gap-2 text-body-sm',
							tooLong || attachError ? 'text-destructive' : 'text-on-surface-variant'
						]}
					>
						<span role={attachError ? 'alert' : undefined}>
							{#if uploading !== null}
								{m.chat_uploading({ percent: Math.round(uploading * 100) })}
							{:else if attachError}
								{attachError}
							{:else if tooLong}
								{m.chat_too_long({ max: MAX_CONTENT })}
							{:else if coarse.current}
								{m.chat_input_hint_coarse()}
							{:else}
								{m.chat_input_hint()}
							{/if}
						</span>
						<span class="shrink-0 tabular-nums" data-testid="chat-counter">
							{length}/{MAX_CONTENT}
						</span>
					</span>
				</div>
				<!-- The tooltip trigger makes every IconButton a plain button, so Send sends on click. -->
				<IconButton
					variant="default"
					label={m.chat_send()}
					side="top"
					class={coarse.current ? 'size-12 shrink-0' : 'shrink-0'}
					disabled={sending || !valid}
					onclick={() => send()}
				>
					<SendIcon aria-hidden="true" />
				</IconButton>
			</form>
		{/if}
	{/if}
</section>
