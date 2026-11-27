<script lang="ts">
	import { toast } from 'svelte-sonner';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import BanForm from './BanForm.svelte';
	import { adminErrorMessage } from './errors';
	import { createUserAction } from './queries';
	import SuspendForm from './SuspendForm.svelte';
	import type { AdminUser, UserAction } from './types';

	/**
	 * One account action (FR-704..FR-707): suspend and ban take a reason, restore and delete
	 * ask for a confirmation. A refusal of the server (`409`, `404`, `403`) shows in the dialog.
	 */
	let { target = $bindable() }: { target: { user: AdminUser; action: UserAction } | null } =
		$props();

	const action = createUserAction();
	let confirmError = $state<string | null>(null);
	// The last target, so the title stays while the dialog fades out.
	let last = $state<{ user: AdminUser; action: UserAction } | null>(null);
	const shown = $derived(target ?? last);

	const titles: Record<UserAction, (p: { email: string }) => string> = {
		suspend: m.admin_user_suspend_title,
		ban: m.admin_user_ban_title,
		restore: m.admin_user_restore_title,
		delete: m.admin_user_delete_title
	};
	const bodies: Record<UserAction, () => string> = {
		suspend: m.admin_user_suspend_body,
		ban: m.admin_user_ban_body,
		restore: m.admin_user_restore_body,
		delete: m.admin_user_delete_body
	};
	const done: Record<UserAction, () => string> = {
		suspend: m.admin_user_suspended,
		ban: m.admin_user_banned,
		restore: m.admin_user_restored,
		delete: m.admin_user_deleted
	};

	function close() {
		last = target ?? last;
		target = null;
		confirmError = null;
	}

	function finished(kind: UserAction) {
		toast.success(done[kind]());
		close();
	}

	async function confirm() {
		if (!target || (target.action !== 'restore' && target.action !== 'delete')) return;
		const kind = target.action;
		confirmError = null;
		try {
			await action.mutateAsync({ kind, id: target.user.id });
			finished(kind);
		} catch (err) {
			confirmError = adminErrorMessage(err);
		}
	}
</script>

<Dialog.Root
	open={target !== null}
	onOpenChange={(open) => {
		if (!open) close();
	}}
>
	<Dialog.Content data-testid="user-action-dialog">
		{#if shown}
			<Dialog.Header>
				<Dialog.Title>{titles[shown.action]({ email: shown.user.email })}</Dialog.Title>
				<Dialog.Description>{bodies[shown.action]()}</Dialog.Description>
			</Dialog.Header>
		{/if}
		{#if target}
			{#key `${target.user.id}:${target.action}`}
				{#if target.action === 'suspend'}
					<SuspendForm userId={target.user.id} ondone={() => finished('suspend')} />
				{:else if target.action === 'ban'}
					<BanForm userId={target.user.id} ondone={() => finished('ban')} />
				{:else}
					<FormAlert message={confirmError} />
					<Dialog.Footer>
						<Dialog.Close class={buttonVariants({ variant: 'outline' })}>
							{m.admin_cancel()}
						</Dialog.Close>
						<Button
							disabled={action.isPending}
							variant={target.action === 'delete' ? 'destructive' : 'default'}
							data-variant={target.action === 'delete' ? 'destructive' : 'default'}
							onclick={confirm}
							data-testid="action-submit"
						>
							{action.isPending
								? target.action === 'delete'
									? m.common_deleting()
									: m.admin_restoring()
								: target.action === 'delete'
									? m.admin_user_delete()
									: m.admin_user_restore()}
						</Button>
					</Dialog.Footer>
				{/if}
			{/key}
		{/if}
	</Dialog.Content>
</Dialog.Root>
