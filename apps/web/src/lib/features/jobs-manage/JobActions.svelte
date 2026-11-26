<script lang="ts">
	import EllipsisIcon from '@lucide/svelte/icons/ellipsis';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { toast } from 'svelte-sonner';
	import ConfirmAction from '#lib/components/patterns/ConfirmAction.svelte';
	import IconButton from '#lib/components/patterns/IconButton.svelte';
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { jobErrorMessage } from './errors';
	import { createCloseJob, createDeleteJob, createDuplicateJob } from './queries';
	import type { JobArea, JobStatus } from './types';

	/**
	 * The lifecycle actions of one job (FR-303, FR-304, FR-305, FR-309): edit, publish (asks the
	 * parent to open the publish confirmation), close, duplicate and delete. Close and delete are
	 * confirmed with `ConfirmAction`, which names the job; a failure keeps the dialog open with
	 * the reason. A list whose row goes away with the job (`onAsk`) confirms them itself, outside
	 * the row, so the dialog and its focus handling outlive the row.
	 */
	let {
		job,
		area = 'employer',
		showEdit = true,
		showPublish = true,
		onPublish,
		onDeleted,
		onAsk
	}: {
		job: { id: string; title: string; status: JobStatus };
		area?: JobArea;
		showEdit?: boolean;
		/** Off in the editor, whose action bar publishes (and saves unsaved input first, H-09). */
		showPublish?: boolean;
		onPublish: () => void;
		onDeleted?: () => unknown;
		/** Hands the close and delete confirmations to the owner instead. */
		onAsk?: (action: 'close' | 'delete') => void;
	} = $props();

	const closeJob = createCloseJob();
	const duplicate = createDuplicateJob();
	const remove = createDeleteJob();
	let confirmClose = $state(false);
	let confirmDelete = $state(false);
	const busy = $derived(closeJob.isPending || duplicate.isPending || remove.isPending);

	function editHref(id: string) {
		return resolve(localized(`/${area}/jobs/${id}`));
	}

	async function doDuplicate() {
		try {
			const copy = await duplicate.mutateAsync(job.id);
			toast.success(m.jobs_duplicated());
			await goto(editHref(copy.id));
		} catch (err) {
			toast.error(jobErrorMessage(err));
		}
	}

	async function doClose() {
		await closeJob.mutateAsync(job.id);
		toast.success(m.jobs_closed());
	}

	async function doDelete() {
		await remove.mutateAsync(job.id);
		toast.success(m.jobs_deleted());
		await onDeleted?.();
	}
</script>

<DropdownMenu.Root>
	<DropdownMenu.Trigger disabled={busy}>
		{#snippet child({ props })}
			<IconButton
				{...props}
				label={m.jobs_actions_for({ title: job.title })}
				data-job-actions={job.id}
			>
				<EllipsisIcon aria-hidden="true" />
			</IconButton>
		{/snippet}
	</DropdownMenu.Trigger>
	<DropdownMenu.Content align="end">
		{#if showEdit && (job.status === 'draft' || job.status === 'active')}
			<DropdownMenu.Item onSelect={() => goto(editHref(job.id))}>{m.jobs_edit()}</DropdownMenu.Item>
		{/if}
		{#if showPublish && job.status === 'draft'}
			<DropdownMenu.Item onSelect={onPublish}>{m.jobs_publish()}</DropdownMenu.Item>
		{/if}
		{#if job.status === 'active'}
			<DropdownMenu.Item onSelect={() => (onAsk ? onAsk('close') : (confirmClose = true))}>
				{m.jobs_close()}
			</DropdownMenu.Item>
		{/if}
		<DropdownMenu.Item onSelect={doDuplicate}>{m.jobs_duplicate()}</DropdownMenu.Item>
		<DropdownMenu.Separator />
		<DropdownMenu.Item
			variant="destructive"
			onSelect={() => (onAsk ? onAsk('delete') : (confirmDelete = true))}
		>
			{m.jobs_delete()}
		</DropdownMenu.Item>
	</DropdownMenu.Content>
</DropdownMenu.Root>

{#if !onAsk}
	<ConfirmAction
		bind:open={confirmClose}
		title={m.jobs_close_title()}
		objectName={job.title}
		description={m.jobs_close_body({ title: job.title })}
		confirmLabel={m.jobs_close()}
		onconfirm={doClose}
	/>
	<ConfirmAction
		bind:open={confirmDelete}
		title={m.jobs_delete_title()}
		objectName={job.title}
		description={m.jobs_delete_body({ title: job.title })}
		confirmLabel={m.jobs_delete()}
		pendingLabel={m.common_deleting()}
		variant="destructive"
		onconfirm={doDelete}
	/>
{/if}
