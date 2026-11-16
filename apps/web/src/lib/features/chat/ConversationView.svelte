<script lang="ts">
	import ArchiveIcon from '@lucide/svelte/icons/archive';
	import ArrowLeftIcon from '@lucide/svelte/icons/arrow-left';
	import BanIcon from '@lucide/svelte/icons/ban';
	import CheckIcon from '@lucide/svelte/icons/check';
	import CheckCheckIcon from '@lucide/svelte/icons/check-check';
	import PaperclipIcon from '@lucide/svelte/icons/paperclip';
	import SendIcon from '@lucide/svelte/icons/send';
	import { resolve } from '$app/paths';
	import { useQueryClient } from '@tanstack/svelte-query';
	import { createSubscriber } from 'svelte/reactivity';
	import { toast } from 'svelte-sonner';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { isApiError } from '#lib/api/errors.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { session } from '#lib/session.svelte.js';
	import { getChatLive } from './context';
	import { MAX_CONTENT, contentSchema } from './frames';
	import PresenceDot from './PresenceDot.svelte';
	import {
		createConversationQuery,
		createMessagesQuery,
		createStatusMutation,
		markRead,
		refreshConversation,
		sendRest,
		upsertMessage
	} from './queries';
	import {
		chatErrorMessage,
		clock,
		fileSize,
		initials,
		nameOf,
		otherOf,
		presenceLabel
	} from './text';
	import type { Message } from './types';
	import { StorageUploadError } from '#lib/features/profile/upload.js';
	import { ATTACHMENT_ACCEPT, checkAttachment, uploadAttachment } from './upload';

	let { id }: { id: string } = $props();

	const live = getChatLive();
	const client = useQueryClient();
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

	const c = $derived(conversation.data);
	const other = $derived(c ? otherOf(c, me) : null);
	const blocked = $derived(c?.status === 'blocked');
	/** Oldest first for display; the API pages newest first. */
	const messages = $derived((history.data?.pages.flatMap((p) => p.items) ?? []).slice().reverse());

	// The typing indicator expires on its own: reading the clock subscribes to a 1 s tick.
	const tick = createSubscriber((update) => {
		const timer = setInterval(update, 1000);
		return () => clearInterval(timer);
	});
	const typing = $derived.by(() => {
		tick();
		return live.isTyping(id, Date.now());
	});

	let text = $state('');
	let sending = $state(false);
	let uploading = $state<number | null>(null);
	let attachError = $state<string | null>(null);
	let confirmBlock = $state(false);
	let fileInput = $state<HTMLInputElement | null>(null);
	let scroller = $state<HTMLDivElement | null>(null);
	// WCAG 2.1.1: the message list scrolls, so keyboard users must be able to focus it to
	// scroll (axe scrollable-region-focusable). Svelte's static a11y_no_noninteractive_tabindex
	// check rejects any tabindex on a non-interactive region, so it is set at runtime
	// (ADR-0035 §9). The region itself is not live: only the message list announces.
	$effect(() => {
		if (scroller) scroller.tabIndex = 0;
	});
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

	// Keep the newest message in view when one arrives (not when older pages load).
	let lastNewest = '';
	$effect(() => {
		const newest = messages.at(-1)?.id ?? '';
		if (newest && newest !== lastNewest && scroller) {
			lastNewest = newest;
			scroller.scrollTop = scroller.scrollHeight;
		}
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
		const now = Date.now();
		if (now - typingSentAt > 3000) {
			typingSentAt = now;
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
		if (e.key === 'Enter' && !e.shiftKey && !e.isComposing) void send(e);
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
		try {
			await block.mutateAsync(id);
			confirmBlock = false;
			toast.success(m.chat_blocked());
		} catch (err) {
			toast.error(chatErrorMessage(err));
		}
	}
</script>

<section
	class="flex h-[calc(100dvh-9rem)] min-h-96 min-w-0 flex-col rounded-xl border md:h-[calc(100dvh-10rem)]"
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
		<header class="flex items-center gap-3 border-b px-3 py-2">
			<a
				href={resolve(localized('/messages'))}
				class={[buttonVariants({ variant: 'ghost', size: 'icon' }), 'size-11 md:hidden']}
				aria-label={m.chat_back()}
			>
				<ArrowLeftIcon aria-hidden="true" />
			</a>
			<span class="relative shrink-0">
				{#if other.avatar_url}
					<img src={other.avatar_url} alt="" class="size-10 rounded-full object-cover" />
				{:else}
					<span
						class="flex size-10 items-center justify-center rounded-full bg-primary/10 text-sm font-semibold text-primary"
						aria-hidden="true"
					>
						{initials(nameOf(other))}
					</span>
				{/if}
				<PresenceDot status={other.presence} class="absolute -right-0.5 -bottom-0.5" />
			</span>
			<div class="flex min-w-0 flex-1 flex-col">
				<h2 class="truncate font-semibold" data-testid="chat-peer-name">{nameOf(other)}</h2>
				<p class="truncate text-xs text-muted-foreground">
					<span data-testid="chat-peer-presence">{presenceLabel(other.presence)}</span>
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
				<Button
					variant="ghost"
					size="icon"
					class="size-11"
					aria-label={m.chat_archive()}
					title={m.chat_archive()}
					disabled={archive.isPending}
					onclick={doArchive}
				>
					<ArchiveIcon aria-hidden="true" />
				</Button>
			{/if}
			{#if !blocked}
				<Button
					variant="ghost"
					size="icon"
					class="size-11 text-destructive"
					aria-label={m.chat_block()}
					title={m.chat_block()}
					onclick={() => (confirmBlock = true)}
				>
					<BanIcon aria-hidden="true" />
				</Button>
			{/if}
		</header>

		{#if !live.live}
			<p
				class="border-b bg-amber-50 px-3 py-1.5 text-xs text-amber-900 dark:bg-amber-950 dark:text-amber-100"
				role="status"
				data-testid="chat-fallback"
			>
				{m.chat_fallback()}
			</p>
		{/if}

		<div
			bind:this={scroller}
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
					onclick={() => history.fetchNextPage()}
				>
					{history.isFetchingNextPage ? m.chat_loading_more() : m.chat_load_older()}
				</Button>
			{/if}
			{#if history.isPending}
				<Loading rows={3} />
			{:else if history.isError}
				<ErrorState error={history.error} retry={() => history.refetch()} />
			{:else if messages.length === 0}
				<p class="m-auto text-sm text-muted-foreground">
					{blocked ? m.chat_no_messages_yet() : m.chat_start_hint()}
				</p>
			{:else}
				<ol class="flex flex-col gap-2" aria-live="polite">
					{#each messages as msg (msg.id)}
						{@const mine = msg.sender_id === me}
						<li class={['flex', mine ? 'justify-end' : 'justify-start']} data-testid="chat-message">
							<div
								class={[
									'max-w-[85%] rounded-2xl px-3 py-2 text-sm break-words whitespace-pre-wrap sm:max-w-[70%]',
									mine ? 'bg-primary text-primary-foreground' : 'bg-muted'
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
										<span class="text-xs opacity-75"
											>({fileSize(msg.attachment.file_size, getLocale())})</span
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
										'mt-1 flex items-center justify-end gap-1 text-[11px]',
										mine ? 'text-primary-foreground/90' : 'text-muted-foreground'
									]}
								>
									<time datetime={msg.sent_at}>{clock(msg.sent_at, getLocale())}</time>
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
			{/if}
			{#if typing}
				<p class="text-xs text-muted-foreground italic" role="status" data-testid="chat-typing">
					{m.chat_typing({ name: nameOf(other) })}
				</p>
			{/if}
		</div>

		{#if blocked}
			<p
				class="border-t px-3 py-3 text-sm text-muted-foreground"
				role="status"
				data-testid="chat-blocked"
			>
				{m.chat_blocked_notice()}
			</p>
		{:else}
			<form class="flex items-end gap-2 border-t p-2" onsubmit={send}>
				<input
					bind:this={fileInput}
					type="file"
					class="hidden"
					accept={ATTACHMENT_ACCEPT}
					onchange={attach}
					data-testid="chat-file"
				/>
				<Button
					type="button"
					variant="ghost"
					size="icon"
					class="size-11 shrink-0"
					aria-label={m.chat_attach()}
					title={m.chat_attach()}
					disabled={uploading !== null}
					onclick={() => fileInput?.click()}
				>
					<PaperclipIcon aria-hidden="true" />
				</Button>
				<div class="flex min-w-0 flex-1 flex-col gap-1">
					<label for="chat-input" class="sr-only">{m.chat_input_label()}</label>
					<Textarea
						id="chat-input"
						rows={1}
						class="max-h-40 min-h-11 resize-none"
						placeholder={m.chat_input_placeholder()}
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
							'flex justify-between gap-2 text-xs',
							tooLong || attachError ? 'text-destructive' : 'text-muted-foreground'
						]}
					>
						<span role={attachError ? 'alert' : undefined}>
							{#if uploading !== null}
								{m.chat_uploading({ percent: Math.round(uploading * 100) })}
							{:else if attachError}
								{attachError}
							{:else if tooLong}
								{m.chat_too_long({ max: MAX_CONTENT })}
							{:else}
								{m.chat_input_hint()}
							{/if}
						</span>
						<span class="shrink-0 tabular-nums" data-testid="chat-counter">
							{length}/{MAX_CONTENT}
						</span>
					</span>
				</div>
				<Button
					type="submit"
					size="icon"
					class="size-11 shrink-0"
					aria-label={m.chat_send()}
					disabled={sending || !valid}
				>
					<SendIcon aria-hidden="true" />
				</Button>
			</form>
		{/if}
	{/if}
</section>

<Dialog.Root bind:open={confirmBlock}>
	<Dialog.Content data-testid="chat-block-dialog">
		<Dialog.Header>
			<Dialog.Title>{m.chat_block_title()}</Dialog.Title>
			<Dialog.Description>{m.chat_block_body()}</Dialog.Description>
		</Dialog.Header>
		<Dialog.Footer>
			<Dialog.Close class={buttonVariants({ variant: 'outline' })}>{m.chat_cancel()}</Dialog.Close>
			<Button
				variant="destructive"
				disabled={block.isPending}
				onclick={doBlock}
				data-testid="chat-block-confirm"
			>
				{m.chat_block()}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
