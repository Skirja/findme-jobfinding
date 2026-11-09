<script lang="ts">
	import UserPlusIcon from '@lucide/svelte/icons/user-plus';
	import { toast } from 'svelte-sonner';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import SectionCard from '#lib/features/profile/SectionCard.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { session } from '#lib/session.svelte.js';
	import { orgErrorMessage } from './errors';
	import InviteForm from './InviteForm.svelte';
	import { canManage, memberRoleLabel } from './labels';
	import {
		createInvitationsQuery,
		createMembersQuery,
		createRemoveMember,
		createRevokeInvitation
	} from './queries';
	import type { Member, Organization } from './types';

	/** Members and pending invitations (FR-226, FR-227); managers invite and remove. */
	let { organization }: { organization: Organization } = $props();

	const manager = $derived(canManage(organization.type, organization.my_role));
	const members = createMembersQuery();
	const invitations = createInvitationsQuery(() => manager);
	const removeMember = createRemoveMember();
	const revoke = createRevokeInvitation();

	let inviting = $state(false);
	let removing = $state<Member | null>(null);

	const dateFormat = new Intl.DateTimeFormat(getLocale() === 'en' ? 'en-GB' : 'id-ID', {
		dateStyle: 'medium'
	});
	const day = (iso: string) => dateFormat.format(new Date(iso));

	async function confirmRemove() {
		const target = removing;
		removing = null;
		if (!target) return;
		try {
			await removeMember.mutateAsync(target.id);
			toast.success(m.org_member_removed());
		} catch (err) {
			toast.error(orgErrorMessage(err));
		}
	}

	async function revokeInvitation(id: string) {
		try {
			await revoke.mutateAsync(id);
			toast.success(m.org_invitation_revoked());
		} catch (err) {
			toast.error(orgErrorMessage(err));
		}
	}
</script>

<SectionCard id="members" title={m.org_members_title()} description={m.org_members_desc()}>
	{#snippet action()}
		{#if manager}
			<Button variant="outline" size="sm" onclick={() => (inviting = true)}>
				<UserPlusIcon aria-hidden="true" />
				{m.org_members_invite()}
			</Button>
		{/if}
	{/snippet}
	<div class="flex flex-col gap-6">
		{#if members.isPending}
			<Loading rows={2} />
		{:else if members.isError}
			<ErrorState error={members.error} retry={() => members.refetch()} />
		{:else if !members.data || members.data.length === 0}
			<Empty title={m.org_members_empty()} />
		{:else}
			<ul class="flex flex-col divide-y" data-testid="member-list">
				{#each members.data as member (member.id)}
					<li class="flex flex-wrap items-center justify-between gap-3 py-3">
						<div class="min-w-0">
							<p class="truncate font-medium">
								{member.user_id === session.user?.id
									? m.org_members_you()
									: (member.email ?? memberRoleLabel(member.role))}
							</p>
							{#if member.joined_at}
								<p class="text-sm text-muted-foreground">
									{m.org_members_joined({ date: day(member.joined_at) })}
								</p>
							{/if}
						</div>
						<div class="flex items-center gap-2">
							<Badge variant="outline">{memberRoleLabel(member.role)}</Badge>
							{#if manager && member.role !== 'owner' && member.user_id !== session.user?.id}
								<Button variant="ghost" size="sm" onclick={() => (removing = member)}>
									{m.org_member_remove()}
								</Button>
							{/if}
						</div>
					</li>
				{/each}
			</ul>
		{/if}

		{#if manager}
			<div class="flex flex-col gap-2">
				<h3 class="text-sm font-semibold">{m.org_invitations_title()}</h3>
				{#if invitations.isPending}
					<Loading rows={1} />
				{:else if invitations.isError}
					<ErrorState error={invitations.error} retry={() => invitations.refetch()} />
				{:else if !invitations.data || invitations.data.length === 0}
					<p class="text-sm text-muted-foreground">{m.org_invitations_empty()}</p>
				{:else}
					<ul class="flex flex-col divide-y" data-testid="invitation-list">
						{#each invitations.data as inv (inv.id)}
							<li class="flex flex-wrap items-center justify-between gap-3 py-2">
								<div class="min-w-0">
									<p class="truncate text-sm font-medium">{inv.email}</p>
									<p class="text-xs text-muted-foreground">
										{memberRoleLabel(inv.role)} · {m.org_invitation_expires({
											date: day(inv.expires_at)
										})}
									</p>
								</div>
								<Button
									variant="ghost"
									size="sm"
									disabled={revoke.isPending}
									onclick={() => revokeInvitation(inv.id)}
								>
									{m.org_invitation_revoke()}
								</Button>
							</li>
						{/each}
					</ul>
				{/if}
			</div>
		{/if}
	</div>
</SectionCard>

<Dialog.Root bind:open={inviting}>
	<Dialog.Content class="sm:max-w-md">
		<Dialog.Header>
			<Dialog.Title>{m.org_invite_title()}</Dialog.Title>
			<Dialog.Description>{m.org_invite_desc()}</Dialog.Description>
		</Dialog.Header>
		{#if inviting}
			<InviteForm type={organization.type} onDone={() => (inviting = false)} />
		{/if}
	</Dialog.Content>
</Dialog.Root>

<Dialog.Root
	open={removing !== null}
	onOpenChange={(open) => {
		if (!open) removing = null;
	}}
>
	<Dialog.Content>
		<Dialog.Header>
			<Dialog.Title>{m.org_member_remove_title()}</Dialog.Title>
			<Dialog.Description>{m.org_member_remove_body()}</Dialog.Description>
		</Dialog.Header>
		<Dialog.Footer>
			<Button variant="outline" onclick={() => (removing = null)}>{m.org_cancel()}</Button>
			<Button variant="destructive" onclick={confirmRemove}>{m.org_member_remove()}</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
