<script lang="ts">
	import { toast } from 'svelte-sonner';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import RejectOrgForm from './RejectOrgForm.svelte';
	import type { AdminOrganization } from './types';
	import VerifyOrgForm from './VerifyOrgForm.svelte';

	/** Verifies (optional note) or rejects (required reason) one organization (FR-709, FR-710). */
	let {
		target = $bindable()
	}: { target: { org: AdminOrganization; kind: 'verify' | 'reject' } | null } = $props();

	let last = $state<{ org: AdminOrganization; kind: 'verify' | 'reject' } | null>(null);
	const shown = $derived(target ?? last);

	function close() {
		last = target ?? last;
		target = null;
	}

	function done(kind: 'verify' | 'reject', name: string) {
		toast.success(
			kind === 'verify' ? m.admin_org_verified({ name }) : m.admin_org_rejected({ name })
		);
		close();
	}
</script>

<Dialog.Root
	open={target !== null}
	onOpenChange={(open) => {
		if (!open) close();
	}}
>
	<Dialog.Content data-testid="org-decision-dialog">
		{#if shown}
			<Dialog.Header>
				<Dialog.Title>
					{shown.kind === 'verify'
						? m.admin_org_verify_title({ name: shown.org.name })
						: m.admin_org_reject_title({ name: shown.org.name })}
				</Dialog.Title>
				<Dialog.Description>
					{shown.kind === 'verify' ? m.admin_org_verify_body() : m.admin_org_reject_body()}
				</Dialog.Description>
			</Dialog.Header>
		{/if}
		{#if target}
			{@const org = target.org}
			{#key `${org.id}:${target.kind}`}
				{#if target.kind === 'verify'}
					<VerifyOrgForm orgId={org.id} ondone={() => done('verify', org.name)} />
				{:else}
					<RejectOrgForm orgId={org.id} ondone={() => done('reject', org.name)} />
				{/if}
			{/key}
		{/if}
	</Dialog.Content>
</Dialog.Root>
