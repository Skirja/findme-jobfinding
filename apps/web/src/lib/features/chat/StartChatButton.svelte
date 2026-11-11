<script lang="ts">
	import MessageCircleIcon from '@lucide/svelte/icons/message-circle';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { toast } from 'svelte-sonner';
	import { Button } from '#lib/components/ui/button/index.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { startConversation } from './queries';
	import { chatErrorMessage } from './text';

	/** Opens (or starts) the conversation with a user, optionally about a job (FR-403). */
	let {
		recipientId,
		jobId = null,
		size = 'sm'
	}: { recipientId: string; jobId?: string | null; size?: 'sm' | 'default' } = $props();

	let busy = $state(false);

	async function open() {
		busy = true;
		try {
			const id = await startConversation({
				recipient_id: recipientId,
				...(jobId ? { job_id: jobId } : {})
			});
			await goto(resolve(localized(`/messages/${id}`)));
		} catch (err) {
			toast.error(chatErrorMessage(err));
		} finally {
			busy = false;
		}
	}
</script>

<Button variant="outline" {size} disabled={busy} onclick={open} data-testid="start-chat">
	<MessageCircleIcon aria-hidden="true" />
	{m.chat_start()}
</Button>
