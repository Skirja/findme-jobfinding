<script lang="ts">
	/* The "Tinggalkan halaman ini?" question of unsavedGuard/confirmLeave; mounted once by the shell. */
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import { leavePrompt } from '#lib/unsaved.svelte.js';

	let stayButton = $state<HTMLButtonElement | null>(null);
</script>

<Dialog.Root
	bind:open={
		() => leavePrompt.open,
		(open) => {
			// Escape and a click outside close the dialog: both mean staying.
			if (!open) leavePrompt.respond(false);
		}
	}
>
	<Dialog.Content
		showCloseButton={false}
		class="rounded-shape-xl"
		onOpenAutoFocus={(e) => {
			// Never start on "Tinggalkan": a stray Enter must not drop the changes.
			e.preventDefault();
			stayButton?.focus();
		}}
	>
		<Dialog.Header>
			<Dialog.Title class="text-headline-sm">{m.shell_unsaved_title()}</Dialog.Title>
			<Dialog.Description class="text-body-md text-on-surface-variant">
				{leavePrompt.message}
			</Dialog.Description>
		</Dialog.Header>
		<Dialog.Footer>
			<Button variant="outline" bind:ref={stayButton} onclick={() => leavePrompt.respond(false)}>
				{m.shell_unsaved_stay()}
			</Button>
			<Button
				variant="destructive"
				data-variant="destructive"
				onclick={() => leavePrompt.respond(true)}
			>
				{m.shell_unsaved_leave()}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
