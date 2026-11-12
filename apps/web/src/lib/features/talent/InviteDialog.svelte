<script lang="ts">
	import { resolve } from '$app/paths';
	import { toast } from 'svelte-sonner';
	import { ErrorState, Loading } from '#lib/components/state/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import InviteForm from './InviteForm.svelte';
	import { invitableJobs } from './params';
	import { createOpenJobsQuery, type InviteResult } from './queries';

	/**
	 * Invites one candidate to apply (FR-362). The company's active jobs are read only while the
	 * dialog is open; without one the dialog points to the job list.
	 */
	let { candidate = $bindable() }: { candidate: { user_id: string; full_name: string } | null } =
		$props();

	const jobs = createOpenJobsQuery(() => candidate !== null);
	const invitable = $derived(invitableJobs(jobs.data ?? []));
	// The last closed candidate: the title keeps the name while the dialog fades out, and a
	// response that arrives after closing still names the right candidate.
	let closed = $state<{ user_id: string; full_name: string } | null>(null);
	const title = $derived(
		m.talent_invite_title({ name: candidate?.full_name ?? closed?.full_name ?? '' })
	);

	function close() {
		closed = candidate ?? closed;
		candidate = null;
	}

	function invited(r: InviteResult, userId: string) {
		const open = candidate?.user_id === userId;
		const name = (open ? candidate : closed?.user_id === userId ? closed : null)?.full_name ?? '';
		if (r.created) toast.success(m.talent_invited({ name }));
		else toast.info(m.talent_already_invited({ name }));
		// Only the dialog of the invited candidate closes.
		if (open) close();
	}
</script>

<Dialog.Root
	open={candidate !== null}
	onOpenChange={(open) => {
		if (!open) close();
	}}
>
	<Dialog.Content data-testid="invite-dialog">
		<Dialog.Header>
			<Dialog.Title>{title}</Dialog.Title>
			<Dialog.Description>{m.talent_invite_body()}</Dialog.Description>
		</Dialog.Header>
		{#if candidate}
			{#if jobs.isPending}
				<Loading rows={3} />
			{:else if jobs.isError}
				<ErrorState error={jobs.error} retry={() => jobs.refetch()} />
			{:else if invitable.length === 0}
				<div class="flex flex-col items-start gap-3 rounded-lg border px-4 py-4">
					<p class="text-sm">{m.talent_no_open_jobs()}</p>
					<a href={resolve(localized('/employer/jobs'))} class={buttonVariants({ size: 'sm' })}>
						{m.jobs_nav()}
					</a>
				</div>
			{:else}
				{#key candidate.user_id}
					<InviteForm userId={candidate.user_id} jobs={invitable} onInvited={invited} />
				{/key}
			{/if}
		{/if}
	</Dialog.Content>
</Dialog.Root>
