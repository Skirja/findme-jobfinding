<script lang="ts">
	import { tick, type Snippet } from 'svelte';
	import { errorMessage } from '#lib/components/state/error-message.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import { focusAndReveal, resolveTarget, type FocusTarget } from './focus';

	let {
		open = $bindable(false),
		title,
		description,
		objectName,
		confirmLabel,
		pendingLabel = m.common_processing(),
		cancelLabel = m.common_cancel(),
		variant = 'default',
		onconfirm,
		focusAfter,
		trigger
	}: {
		open?: boolean;
		/** The question, for example "Hapus CV?". */
		title: string;
		/** The consequence, for example that it cannot be undone. */
		description?: string;
		/** The name of the object acted on, always shown so the user knows what is affected. */
		objectName: string;
		/** The action verb on the confirm button, for example "Hapus CV". */
		confirmLabel: string;
		/** Shown on the confirm button while the action runs, for example `m.common_deleting()`. */
		pendingLabel?: string;
		cancelLabel?: string;
		variant?: 'default' | 'destructive';
		/** Runs the action. A rejection keeps the dialog open with a humane message. */
		onconfirm: () => unknown;
		/**
		 * Where focus goes once a confirmed action has closed the dialog, for an action that removes
		 * the element that opened it (a delete). By default focus returns to that element.
		 */
		focusAfter?: () => FocusTarget;
		/** An optional trigger; spread `props` onto the button that opens the dialog. */
		trigger?: Snippet<[{ props: Record<string, unknown> }]>;
	} = $props();

	let pending = $state(false);
	// Every opening starts clean, whoever opens it: the trigger, or the owner through `bind:open`
	// (bits-ui only reports changes it makes itself, so `onOpenChange` misses the latter). The
	// derived resets whenever `open` changes; a failed action overrides it until then.
	let failure: string | null = $derived.by(() => {
		void open;
		return null;
	});
	let cancelButton = $state<HTMLButtonElement | null>(null);
	/** Set when the action succeeded, until the dialog has handed focus back. */
	let confirmed = false;

	async function confirm() {
		pending = true;
		failure = null;
		try {
			await onconfirm();
			confirmed = true;
			open = false;
		} catch (err) {
			failure = errorMessage(err, { fallback: m.state_error_action() });
		} finally {
			pending = false;
		}
		if (failure) {
			// Both buttons were disabled while it ran, so focus fell to the body: bring it back to
			// Cancel, never the action.
			await tick();
			cancelButton?.focus();
		}
	}
</script>

<Dialog.Root bind:open>
	{#if trigger}
		<Dialog.Trigger>
			{#snippet child({ props })}
				{@render trigger({ props })}
			{/snippet}
		</Dialog.Trigger>
	{/if}
	<Dialog.Content
		showCloseButton={false}
		class="rounded-shape-xl"
		interactOutsideBehavior={pending ? 'ignore' : 'close'}
		escapeKeydownBehavior={pending ? 'ignore' : 'close'}
		onOpenAutoFocus={(e) => {
			// Never start on the action: a stray Enter must not confirm it.
			e.preventDefault();
			cancelButton?.focus();
		}}
		onCloseAutoFocus={(e) => {
			const done = confirmed;
			confirmed = false;
			// Only a target on the page replaces the default return to the trigger.
			const target = done ? resolveTarget(focusAfter?.()) : null;
			if (!target) return;
			e.preventDefault();
			focusAndReveal(target);
		}}
	>
		<Dialog.Header>
			<Dialog.Title class="text-headline-sm">{title}</Dialog.Title>
			<Dialog.Description class="flex flex-col gap-2 text-body-md text-on-surface-variant">
				<span
					class="block rounded-shape-sm bg-surface-container-high px-3 py-2 font-semibold break-words text-on-surface"
				>
					{objectName}
				</span>
				{#if description}
					<span class="block">{description}</span>
				{/if}
			</Dialog.Description>
		</Dialog.Header>

		{#if failure}
			<p
				role="alert"
				class="rounded-shape-sm bg-error-container px-3 py-2 text-body-md text-on-error-container"
			>
				{failure}
			</p>
		{/if}

		<Dialog.Footer>
			<Button
				variant="outline"
				bind:ref={cancelButton}
				disabled={pending}
				onclick={() => (open = false)}
			>
				{cancelLabel}
			</Button>
			<Button
				variant={variant === 'destructive' ? 'destructive' : 'default'}
				data-variant={variant}
				disabled={pending}
				onclick={confirm}
			>
				{pending ? pendingLabel : confirmLabel}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
