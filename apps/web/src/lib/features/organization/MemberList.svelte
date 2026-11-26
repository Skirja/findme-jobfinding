<script lang="ts">
	import CrownIcon from '@lucide/svelte/icons/crown';
	import UserPlusIcon from '@lucide/svelte/icons/user-plus';
	import { toast } from 'svelte-sonner';
	import { ConfirmAction } from '#lib/components/patterns/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import SectionCard from '#lib/features/profile/SectionCard.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { session } from '#lib/session.svelte.js';
	import InviteForm from './InviteForm.svelte';
	import { canManage, memberRoleLabel } from './labels';
	import {
		createInvitationsQuery,
		createMembersQuery,
		createRemoveMember,
		createRevokeInvitation
	} from './queries';
	import type { Invitation, Member, Organization } from './types';

	/**
	 * Members and pending invitations (FR-226, FR-227); managers invite and remove. Removing a
	 * member and revoking an invitation ask first and name the email (employer-15); afterwards
	 * focus moves to the next row's button, or the list's heading once it is empty. The owner
	 * carries one owner badge and cannot be removed (employer-16). A row's button names its row in
	 * `aria-label`, after its visible label (WCAG 2.5.3), so the email is shown once in the list.
	 */
	let { organization }: { organization: Organization } = $props();

	const manager = $derived(canManage(organization.type, organization.my_role));
	const members = createMembersQuery();
	const invitations = createInvitationsQuery(() => manager);
	const removeMember = createRemoveMember();
	const revoke = createRevokeInvitation();
	const invitationsHeading = $props.id();

	let inviting = $state(false);
	let removing = $state<Member | null>(null);
	let removeOpen = $state(false);
	let revoking = $state<Invitation | null>(null);
	let revokeOpen = $state(false);
	let neighbour: string | undefined;

	const dateFormat = new Intl.DateTimeFormat(getLocale() === 'en' ? 'en-GB' : 'id-ID', {
		dateStyle: 'medium'
	});
	const day = (iso: string) => dateFormat.format(new Date(iso));

	const isMe = (member: Member) => member.user_id === session.user?.id;
	/** The row's name: "Kamu", the invited email, or (the owner has none) the role itself. */
	const nameOf = (member: Member) =>
		isMe(member) ? m.org_members_you() : (member.email ?? memberRoleLabel(member.role));
	const canRemove = (member: Member) => manager && member.role !== 'owner' && !isMe(member);

	function byData(attr: string, id: string | undefined): HTMLElement | null {
		if (!id) return null;
		return document.querySelector<HTMLElement>(`[${attr}="${CSS.escape(id)}"]`);
	}

	function askRemove(member: Member) {
		const removable = (members.data ?? []).filter(canRemove);
		const at = removable.findIndex((x) => x.id === member.id);
		neighbour = removable[at + 1]?.id ?? removable[at - 1]?.id;
		removing = member;
		removeOpen = true;
	}

	async function confirmRemove() {
		if (!removing) return;
		await removeMember.mutateAsync(removing.id);
		toast.success(m.org_member_removed());
	}

	function afterRemove(): HTMLElement | null {
		return (
			byData('data-member-id', neighbour) ?? document.querySelector<HTMLElement>('#members h2')
		);
	}

	function askRevoke(invitation: Invitation) {
		const list = invitations.data ?? [];
		const at = list.findIndex((x) => x.id === invitation.id);
		neighbour = list[at + 1]?.id ?? list[at - 1]?.id;
		revoking = invitation;
		revokeOpen = true;
	}

	async function confirmRevoke() {
		if (!revoking) return;
		await revoke.mutateAsync(revoking.id);
		toast.success(m.org_invitation_revoked());
	}

	function afterRevoke(): HTMLElement | null {
		return byData('data-invitation-id', neighbour) ?? document.getElementById(invitationsHeading);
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
			<ErrorState headingLevel={3} error={members.error} retry={() => members.refetch()} />
		{:else if !members.data || members.data.length === 0}
			<Empty title={m.org_members_empty()} headingLevel={3} />
		{:else}
			<ul class="flex flex-col divide-y" data-testid="member-list">
				{#each members.data as member (member.id)}
					{@const name = nameOf(member)}
					{@const role = memberRoleLabel(member.role)}
					<li class="flex flex-wrap items-center justify-between gap-3 py-3">
						<div class="min-w-0">
							<p class="flex items-center gap-2 font-medium">
								{#if member.role === 'owner' && name === role}
									<CrownIcon class="size-4 shrink-0 text-primary" aria-hidden="true" />
								{/if}
								<span class="truncate">{name}</span>
							</p>
							{#if member.role === 'owner'}
								<p class="text-sm text-muted-foreground">{m.org_owner_note()}</p>
							{:else if member.joined_at}
								<p class="text-sm text-muted-foreground">
									{m.org_members_joined({ date: day(member.joined_at) })}
								</p>
							{/if}
						</div>
						<div class="flex items-center gap-2">
							{#if name !== role}
								<Badge variant={member.role === 'owner' ? 'primary' : 'outline'}>
									{#if member.role === 'owner'}
										<CrownIcon aria-hidden="true" />
									{/if}
									{role}
								</Badge>
							{/if}
							{#if canRemove(member)}
								<Button
									variant="ghost"
									size="sm"
									data-member-id={member.id}
									aria-label={`${m.org_member_remove()} ${name}`}
									onclick={() => askRemove(member)}
								>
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
				<h3 id={invitationsHeading} class="text-sm font-semibold">{m.org_invitations_title()}</h3>
				{#if invitations.isPending}
					<Loading rows={1} />
				{:else if invitations.isError}
					<ErrorState
						headingLevel={3}
						error={invitations.error}
						retry={() => invitations.refetch()}
					/>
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
									data-invitation-id={inv.id}
									aria-label={`${m.org_invitation_revoke()} ${inv.email}`}
									onclick={() => askRevoke(inv)}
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

<ConfirmAction
	bind:open={removeOpen}
	title={m.org_member_remove_title()}
	objectName={removing ? nameOf(removing) : ''}
	description={m.org_member_remove_body()}
	confirmLabel={m.org_member_remove()}
	pendingLabel={m.org_member_removing()}
	variant="destructive"
	onconfirm={confirmRemove}
	focusAfter={afterRemove}
/>

<ConfirmAction
	bind:open={revokeOpen}
	title={m.org_invitation_revoke_title()}
	objectName={revoking?.email ?? ''}
	description={m.org_invitation_revoke_body()}
	confirmLabel={m.org_invitation_revoke_confirm()}
	pendingLabel={m.org_invitation_revoking()}
	variant="destructive"
	onconfirm={confirmRevoke}
	focusAfter={afterRevoke}
/>
