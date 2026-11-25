<script lang="ts">
	import FlagIcon from '@lucide/svelte/icons/flag';
	import { ErrorState, Loading } from '#lib/components/state/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import { session } from '#lib/session.svelte.js';
	import { canReport } from './errors';
	import { targetLabel } from './labels';
	import { createViewerOrganizationQuery } from './queries';
	import type ReportFormComponent from './ReportForm.svelte';
	import type { ReportTarget } from './types';

	/**
	 * The "Report" action (ADR-0030 §10) for signed-in users other than the target's owner: a
	 * dialog with a reason and optional details, sent to `POST /reports`. The form is loaded
	 * when the reporter points at, focuses or opens the action, so pages a guest reads carry no
	 * form validation code (NFR-107).
	 */
	let { target }: { target: ReportTarget } = $props();

	const hasOrganization = $derived(
		session.status === 'authenticated' && (session.role === 'employer' || session.role === 'campus')
	);
	// Only an organization or a job can belong to the viewer's organization.
	const ownable = $derived(target.type === 'organization' || target.type === 'job');
	const viewerOrg = createViewerOrganizationQuery(() => hasOrganization && ownable);
	const visible = $derived(
		canReport(
			{
				signedIn: session.status === 'authenticated',
				userId: session.user?.id ?? null,
				organizationId: viewerOrg.data?.id ?? null
			},
			target
		) &&
			// Until an employer's organization is known, the action waits (it may be their own).
			!(hasOrganization && ownable && viewerOrg.isPending)
	);

	let open = $state(false);
	let ReportForm = $state<typeof ReportFormComponent | null>(null);
	let loadError = $state<unknown>(null);
	let loading = false;

	function load() {
		if (ReportForm || loading) return;
		loading = true;
		loadError = null;
		import('./ReportForm.svelte')
			.then(
				(mod) => (ReportForm = mod.default),
				(err: unknown) => (loadError = err)
			)
			.finally(() => (loading = false));
	}

	function show() {
		load();
		open = true;
	}

	// The form is mounted afresh on every opening, so closing needs no reset.
	function close() {
		open = false;
	}
</script>

{#if visible}
	<Button
		variant="ghost"
		size="sm"
		onclick={show}
		onpointerenter={load}
		onfocus={load}
		data-testid="report-open"
	>
		<FlagIcon aria-hidden="true" />
		{m.report_action()}
	</Button>

	<Dialog.Root
		{open}
		onOpenChange={(o) => {
			if (o) show();
			else close();
		}}
	>
		<Dialog.Content data-testid="report-dialog">
			<Dialog.Header>
				<Dialog.Title>{m.report_title({ target: targetLabel(target.type) })}</Dialog.Title>
				<Dialog.Description>{m.report_body()}</Dialog.Description>
			</Dialog.Header>
			{#if ReportForm}
				<ReportForm {target} onClose={close} />
			{:else if loadError}
				<ErrorState error={loadError} retry={load} />
			{:else}
				<Loading rows={4} />
			{/if}
		</Dialog.Content>
	</Dialog.Root>
{/if}
