<script lang="ts">
	import MailOpenIcon from '@lucide/svelte/icons/mail-open';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { toast } from 'svelte-sonner';
	import { ErrorState, Loading } from '#lib/components/state/index.js';
	import * as Avatar from '#lib/components/ui/avatar/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import Pager from '#lib/features/billing/Pager.svelte';
	import { formatLocalDate } from '#lib/features/jobs-manage/labels.js';
	import { initialsOf } from '#lib/features/profile/form.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { talentErrorMessage } from './errors';
	import { canApply, canRespond, statusVariant } from './params';
	import { createMyInvitationsQuery, createRespondInvitation } from './queries';
	import type { CandidateInvitation, InvitationStatus } from './types';

	/**
	 * The seeker dashboard's invitations to apply (FR-362): who invited them to which job, the
	 * message, and the answer. Accepting opens the job page to apply; declining closes it.
	 */
	let page = $state(1);
	const list = createMyInvitationsQuery(() => page);
	const respond = createRespondInvitation();
	const locale = getLocale();
	const items = $derived(list.data?.items ?? []);
	const totalPages = $derived(list.data?.meta.total_pages ?? 0);

	// A page past the end (invitations of deleted jobs left meanwhile) has no rows and no
	// total: go back to the first page.
	$effect(() => {
		if (page > 1 && list.data && !list.isPlaceholderData && list.data.meta.total === 0) page = 1;
	});

	const STATUS: Record<InvitationStatus, () => string> = {
		sent: m.talent_status_sent,
		accepted: m.talent_status_accepted,
		declined: m.talent_status_declined,
		expired: m.talent_status_expired
	};

	/** Whether accepting opens the job page to apply (an open job not applied to yet). */
	function opensJob(i: CandidateInvitation): boolean {
		return i.job.status === 'active' && !i.applied;
	}

	async function accept(i: CandidateInvitation) {
		try {
			await respond.mutateAsync({ id: i.id, status: 'accepted' });
			if (opensJob(i)) await goto(resolve(localized(`/jobs/${i.job.slug}`)));
			else toast.success(m.talent_accepted({ title: i.job.title }));
		} catch (err) {
			toast.error(talentErrorMessage(err));
		}
	}

	async function decline(i: CandidateInvitation) {
		try {
			await respond.mutateAsync({ id: i.id, status: 'declined' });
			toast.success(m.talent_declined({ title: i.job.title }));
		} catch (err) {
			toast.error(talentErrorMessage(err));
		}
	}

	function busy(i: CandidateInvitation): boolean {
		return respond.isPending && respond.variables?.id === i.id;
	}
</script>

<section
	class="flex flex-col gap-3 rounded-xl border p-4"
	aria-labelledby="invitations-title"
	data-testid="invitations-widget"
>
	<h2 id="invitations-title" class="flex items-center gap-2 text-lg font-semibold">
		<MailOpenIcon class="size-5 text-primary" aria-hidden="true" />
		{m.talent_invitations_title()}
	</h2>
	{#if list.isPending}
		<Loading rows={2} />
	{:else if list.isError}
		<ErrorState error={list.error} retry={() => list.refetch()} />
	{:else if items.length === 0}
		<p class="text-sm text-muted-foreground" data-testid="invitations-empty">
			{m.talent_invitations_empty()}
		</p>
	{:else}
		<ul class="-mx-4 flex flex-col divide-y border-t">
			{#each items as i (i.id)}
				<li class="flex flex-col gap-3 px-4 py-4" data-testid="invitation">
					<div class="flex items-start gap-3">
						<Avatar.Root class="size-10 rounded-md">
							{#if i.organization.logo_url}
								<Avatar.Image src={i.organization.logo_url} alt="" />
							{/if}
							<Avatar.Fallback class="rounded-md">{initialsOf(i.organization.name)}</Avatar.Fallback
							>
						</Avatar.Root>
						<div class="flex min-w-0 flex-1 flex-col gap-1">
							<a
								href={resolve(localized(`/jobs/${i.job.slug}`))}
								class="font-semibold hover:underline">{i.job.title}</a
							>
							<p class="text-sm text-muted-foreground">
								{m.talent_invited_by({ organization: i.organization.name })}
							</p>
							<p class="text-xs text-muted-foreground">
								{m.talent_invitation_dates({
									sent: formatLocalDate(i.created_at, locale),
									expires: formatLocalDate(i.expires_at, locale)
								})}
							</p>
						</div>
						<Badge variant={statusVariant(i.status)} data-testid="invitation-status">
							{STATUS[i.status]()}
						</Badge>
					</div>
					{#if i.message}
						<p class="rounded-md bg-muted px-3 py-2 text-sm whitespace-pre-line">{i.message}</p>
					{/if}
					<div class="flex flex-wrap items-center justify-end gap-2">
						{#if i.applied}
							<Badge variant="secondary">{m.talent_invitation_applied()}</Badge>
						{:else if i.job.status !== 'active'}
							<span class="text-sm text-muted-foreground">{m.talent_invitation_job_closed()}</span>
						{/if}
						{#if canRespond(i)}
							<Button
								variant="outline"
								size="sm"
								class="min-h-11 sm:min-h-8"
								disabled={busy(i)}
								onclick={() => decline(i)}
								data-testid="invitation-decline"
							>
								{m.talent_decline()}
							</Button>
						{/if}
						{#if canRespond(i) || canApply(i)}
							<Button
								size="sm"
								class="min-h-11 sm:min-h-8"
								disabled={busy(i)}
								onclick={() =>
									canRespond(i) ? accept(i) : goto(resolve(localized(`/jobs/${i.job.slug}`)))}
								data-testid="invitation-apply"
							>
								{canRespond(i)
									? opensJob(i)
										? m.talent_accept_apply()
										: m.talent_accept()
									: m.talent_apply_now()}
							</Button>
						{/if}
					</div>
				</li>
			{/each}
		</ul>
		<Pager bind:page total={totalPages} />
	{/if}
</section>
