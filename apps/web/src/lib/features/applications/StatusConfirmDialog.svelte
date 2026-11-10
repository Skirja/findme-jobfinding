<script lang="ts">
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { isFinal, statusLabel } from './status';
	import type { TargetStatus } from './types';

	/**
	 * Confirms a status change of one or several applicants before it is sent. `onConfirm`
	 * returns a message to show when the change failed, or null when it is done.
	 */
	let {
		change = $bindable(),
		onConfirm
	}: {
		change: { count: number; name: string | null; status: TargetStatus } | null;
		onConfirm: () => Promise<string | null>;
	} = $props();

	let busy = $state(false);
	let error = $state<string | null>(null);

	function close() {
		change = null;
		error = null;
	}

	async function confirm() {
		busy = true;
		error = null;
		try {
			const failed = await onConfirm();
			if (failed === null) close();
			else error = failed;
		} finally {
			busy = false;
		}
	}
</script>

<Dialog.Root
	open={change !== null}
	onOpenChange={(open) => {
		if (!open) close();
	}}
>
	<Dialog.Content data-testid="status-confirm-dialog">
		<Dialog.Header>
			<Dialog.Title>{m.apps_confirm_title()}</Dialog.Title>
			<Dialog.Description>
				{#if change}
					{change.name !== null
						? m.apps_confirm_one({ name: change.name, status: statusLabel(change.status) })
						: m.apps_confirm_many({ count: change.count, status: statusLabel(change.status) })}
				{/if}
			</Dialog.Description>
		</Dialog.Header>
		{#if change && isFinal(change.status)}
			<p class="text-sm text-muted-foreground">{m.apps_confirm_final()}</p>
		{/if}
		<p class="text-sm text-muted-foreground">{m.apps_confirm_email()}</p>
		<FormAlert message={error} />
		<Dialog.Footer>
			<Dialog.Close class={buttonVariants({ variant: 'outline' })}>{m.apps_cancel()}</Dialog.Close>
			<Button
				disabled={busy}
				variant={change?.status === 'rejected' ? 'destructive' : 'default'}
				onclick={confirm}
				data-testid="status-confirm"
			>
				{busy ? m.apps_saving() : m.apps_confirm()}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
