<script lang="ts">
	import EllipsisIcon from '@lucide/svelte/icons/ellipsis';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { toast } from 'svelte-sonner';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { jobErrorMessage } from './errors';
	import { createCloseJob, createDeleteJob, createDuplicateJob } from './queries';
	import type { JobStatus, JobArea } from './types';

	/**
	 * The lifecycle actions of one job (FR-303, FR-304, FR-305, FR-309): edit, publish (asks the
	 * parent to open the publish confirmation), close, duplicate and delete. Close and delete
	 * ask for confirmation first.
	 */
	let {
		job,
		area = 'employer',
		showEdit = true,
		onPublish,
		onDeleted
	}: {
		job: { id: string; title: string; status: JobStatus };
		area?: JobArea;
		showEdit?: boolean;
		onPublish: () => void;
		onDeleted?: () => void;
	} = $props();

	const closeJob = createCloseJob();
	const duplicate = createDuplicateJob();
	const remove = createDeleteJob();
	let confirm = $state<'close' | 'delete' | null>(null);
	const busy = $derived(closeJob.isPending || duplicate.isPending || remove.isPending);

	function editHref(id: string) {
		return resolve(localized(`/${area}/jobs/${id}`));
	}

	async function run(action: () => Promise<void>) {
		try {
			await action();
		} catch (err) {
			toast.error(jobErrorMessage(err));
		}
	}

	const doDuplicate = () =>
		run(async () => {
			const copy = await duplicate.mutateAsync(job.id);
			toast.success(m.jobs_duplicated());
			await goto(editHref(copy.id));
		});

	const doConfirm = () =>
		run(async () => {
			if (confirm === 'close') {
				await closeJob.mutateAsync(job.id);
				toast.success(m.jobs_closed());
			} else if (confirm === 'delete') {
				await remove.mutateAsync(job.id);
				toast.success(m.jobs_deleted());
				onDeleted?.();
			}
			confirm = null;
		});
</script>

<DropdownMenu.Root>
	<DropdownMenu.Trigger
		class={buttonVariants({ variant: 'ghost', size: 'icon' })}
		aria-label={m.jobs_actions_for({ title: job.title })}
		disabled={busy}
	>
		<EllipsisIcon aria-hidden="true" />
	</DropdownMenu.Trigger>
	<DropdownMenu.Content align="end">
		{#if showEdit && (job.status === 'draft' || job.status === 'active')}
			<DropdownMenu.Item onSelect={() => goto(editHref(job.id))}>{m.jobs_edit()}</DropdownMenu.Item>
		{/if}
		{#if job.status === 'draft'}
			<DropdownMenu.Item onSelect={onPublish}>{m.jobs_publish()}</DropdownMenu.Item>
		{/if}
		{#if job.status === 'active'}
			<DropdownMenu.Item onSelect={() => (confirm = 'close')}>{m.jobs_close()}</DropdownMenu.Item>
		{/if}
		<DropdownMenu.Item onSelect={doDuplicate}>{m.jobs_duplicate()}</DropdownMenu.Item>
		<DropdownMenu.Separator />
		<DropdownMenu.Item class="text-destructive" onSelect={() => (confirm = 'delete')}>
			{m.jobs_delete()}
		</DropdownMenu.Item>
	</DropdownMenu.Content>
</DropdownMenu.Root>

<Dialog.Root
	open={confirm !== null}
	onOpenChange={(open) => {
		if (!open) confirm = null;
	}}
>
	<Dialog.Content>
		<Dialog.Header>
			<Dialog.Title>
				{confirm === 'close' ? m.jobs_close_title() : m.jobs_delete_title()}
			</Dialog.Title>
			<Dialog.Description>
				{confirm === 'close'
					? m.jobs_close_body({ title: job.title })
					: m.jobs_delete_body({ title: job.title })}
			</Dialog.Description>
		</Dialog.Header>
		<Dialog.Footer>
			<Dialog.Close class={buttonVariants({ variant: 'outline' })}>{m.jobs_cancel()}</Dialog.Close>
			<Button
				variant={confirm === 'delete' ? 'destructive' : 'default'}
				disabled={busy}
				onclick={doConfirm}
			>
				{confirm === 'close' ? m.jobs_close() : m.jobs_delete()}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
