<script lang="ts" module>
	import type { TargetStatus } from './types';

	/**
	 * One change to confirm; `from` is the control that asked for it. `deleted` marks one
	 * applicant whose account is gone (no profile, API.md): nobody is left to email.
	 */
	export type StatusChange = {
		count: number;
		name: string | null;
		status: TargetStatus;
		deleted?: boolean;
		from?: HTMLElement | null;
	};
</script>

<script lang="ts" generics="T extends StatusChange">
	import { tick } from 'svelte';
	import {
		focusAndReveal,
		resolveTarget,
		type FocusTarget
	} from '#lib/components/patterns/focus.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { isFinal, statusLabel } from './status';

	/**
	 * Confirms every status change of one or several applicants before it is sent (H-08,
	 * FR-337, FR-339), built like `ConfirmAction`: the question names the target status, the
	 * applicant (or how many) is shown on its own, and the dialog says that each applicant gets an
	 * email (FR-338) and that the pipeline only moves forward. "Batal" has focus first, so a stray
	 * Enter never moves anyone. `onConfirm` returns a message to show when the change failed, or
	 * null when it is done; a failed change keeps the dialog open with the message and "Batal"
	 * focused. An applicant whose account was deleted is not promised an email.
	 */
	let {
		change = $bindable(),
		onConfirm,
		focusAfter
	}: {
		change: T | null;
		onConfirm: () => Promise<string | null>;
		/**
		 * Where focus goes after a confirmed change, which can move or remove its trigger. On
		 * Cancel focus goes back to `change.from`.
		 */
		focusAfter?: (change: T) => FocusTarget;
	} = $props();

	let busy = $state(false);
	let error = $state<string | null>(null);
	let cancelButton = $state<HTMLButtonElement | null>(null);
	/** Set when the change was sent, until the dialog has handed focus on. */
	let confirmed = false;

	// The last change stays on screen while the dialog animates closed.
	let last: T | null = null;
	const shown = $derived.by(() => {
		if (change) last = change;
		return change ?? last;
	});
	const object = $derived(
		shown === null ? '' : (shown.name ?? m.apps_confirm_count({ count: shown.count }))
	);

	function close() {
		change = null;
		error = null;
	}

	async function confirm() {
		busy = true;
		error = null;
		try {
			const failed = await onConfirm();
			if (failed === null) {
				confirmed = true;
				close();
				return;
			}
			error = failed;
		} finally {
			busy = false;
		}
		// Both buttons were disabled while it ran, so focus fell to the body.
		await tick();
		cancelButton?.focus();
	}
</script>

<Dialog.Root
	open={change !== null}
	onOpenChange={(open) => {
		if (!open) close();
	}}
>
	<Dialog.Content
		showCloseButton={false}
		class="rounded-shape-xl"
		interactOutsideBehavior={busy ? 'ignore' : 'close'}
		escapeKeydownBehavior={busy ? 'ignore' : 'close'}
		onOpenAutoFocus={(e) => {
			e.preventDefault();
			cancelButton?.focus();
		}}
		onCloseAutoFocus={(e) => {
			const done = confirmed;
			confirmed = false;
			if (!shown) return;
			const from = shown.from?.isConnected ? shown.from : null;
			// Only a target on the page replaces the default return to the trigger.
			const target = resolveTarget(done ? focusAfter?.(shown) : from);
			if (!target) return;
			e.preventDefault();
			focusAndReveal(target);
		}}
		data-testid="status-confirm-dialog"
	>
		<Dialog.Header>
			<Dialog.Title class="text-headline-sm">
				{shown ? m.apps_confirm_move_title({ status: statusLabel(shown.status) }) : ''}
			</Dialog.Title>
			<Dialog.Description class="flex flex-col gap-2 text-body-md text-on-surface-variant">
				<span
					class="block rounded-shape-sm bg-surface-container-high px-3 py-2 font-semibold break-words text-on-surface"
				>
					{object}
				</span>
				{#if shown}
					<span class="block">
						{isFinal(shown.status) ? m.apps_confirm_final() : m.apps_confirm_forward()}
					</span>
					<span class="block" data-testid="status-confirm-email">
						{shown.deleted
							? m.apps_confirm_email_deleted()
							: shown.name !== null
								? m.apps_confirm_email_one({ name: shown.name })
								: m.apps_confirm_email()}
					</span>
				{/if}
			</Dialog.Description>
		</Dialog.Header>
		<FormAlert message={error} />
		<Dialog.Footer>
			<Button variant="outline" bind:ref={cancelButton} disabled={busy} onclick={close}>
				{m.apps_cancel()}
			</Button>
			<Button
				disabled={busy}
				variant={shown?.status === 'rejected' ? 'destructive' : 'default'}
				onclick={confirm}
				data-testid="status-confirm"
			>
				{busy ? m.apps_moving() : m.apps_confirm_move()}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
