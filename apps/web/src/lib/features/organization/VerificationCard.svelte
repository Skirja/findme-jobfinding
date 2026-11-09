<script lang="ts">
	import { toast } from 'svelte-sonner';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import SectionCard from '#lib/features/profile/SectionCard.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { orgErrorMessage } from './errors';
	import { statusLabel } from './labels';
	import { createRequestVerification } from './queries';
	import type { Organization } from './types';
	import VerifiedBadge from './VerifiedBadge.svelte';

	/** Verification status and the owner's request (FR-228). */
	let { organization }: { organization: Organization } = $props();

	const request = createRequestVerification();
	const status = $derived(organization.verification_status);
	const isOwner = $derived(organization.my_role === 'owner');
	const canRequest = $derived(status === 'unverified' || status === 'rejected');
	const description = $derived.by(() => {
		switch (status) {
			case 'pending':
				return m.org_verification_desc_pending();
			case 'verified':
				return m.org_verification_desc_verified();
			case 'rejected':
				return m.org_verification_desc_rejected();
			default:
				return m.org_verification_desc_unverified();
		}
	});

	async function ask() {
		try {
			await request.mutateAsync(undefined);
			toast.success(m.org_verification_requested());
		} catch (err) {
			toast.error(orgErrorMessage(err));
		}
	}
</script>

<SectionCard id="verification" title={m.org_verification_title()}>
	{#snippet action()}
		{#if status === 'verified'}
			<VerifiedBadge type={organization.type} />
		{:else}
			<Badge variant={status === 'rejected' ? 'destructive' : 'outline'}
				>{statusLabel(status)}</Badge
			>
		{/if}
	{/snippet}
	<div class="flex flex-col gap-3">
		<p class="text-sm text-muted-foreground">{description}</p>
		{#if organization.verification_note && status === 'rejected'}
			<p class="text-sm">{m.org_verification_note({ note: organization.verification_note })}</p>
		{/if}
		{#if canRequest}
			{#if isOwner}
				<Button class="self-start" disabled={request.isPending} onclick={ask}>
					{m.org_verification_request()}
				</Button>
			{:else}
				<p class="text-sm text-muted-foreground">{m.org_verification_owner_only()}</p>
			{/if}
		{/if}
	</div>
</SectionCard>
