<script lang="ts">
	import MonitorSmartphoneIcon from '@lucide/svelte/icons/monitor-smartphone';
	import { tick } from 'svelte';
	import { toast } from 'svelte-sonner';
	import ConfirmAction from '#lib/components/patterns/ConfirmAction.svelte';
	import { focusAndReveal } from '#lib/components/patterns/focus.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { ErrorState, Loading } from '#lib/components/state/index.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { m } from '#lib/paraglide/messages.js';
	import {
		createRevokeAllSessions,
		createRevokeSession,
		createSessionsQuery,
		deviceLabel,
		type AuthSession
	} from './queries';

	/**
	 * The signed-in devices (FR-119, FR-120). Each other device has its own "Keluarkan" whose
	 * accessible name says which device and when it signed in (auth-comms-17); signing a device
	 * out, or all of them, asks first and names what is affected (ConfirmAction, T4). A signed-out
	 * device takes its button with it, so focus moves on to the next device's button, or to the
	 * "no other devices" note once none is left.
	 */
	const sessions = createSessionsQuery();
	const revoke = createRevokeSession();
	const revokeAll = createRevokeAllSessions();

	// The current device first, then the others newest sign-in first (the API order).
	const ordered = $derived(
		[...(sessions.data ?? [])].sort((a, b) => Number(b.current) - Number(a.current))
	);
	const others = $derived(ordered.filter((s) => !s.current));
	const fmt = $derived(
		new Intl.DateTimeFormat(getLocale() === 'en' ? 'en-US' : 'id-ID', {
			dateStyle: 'medium',
			timeStyle: 'short'
		})
	);

	function device(s: AuthSession): string {
		return deviceLabel(s.user_agent) ?? m.auth_session_unknown_device();
	}

	const emptyId = $props.id();

	/** The sign-out button of a device, or the "no other devices" note once none is left. */
	function revokeButtonOf(id: string | undefined): HTMLElement | null {
		const button = id
			? document.querySelector<HTMLElement>(`[data-session-id="${CSS.escape(id)}"] button`)
			: null;
		return button ?? document.getElementById(emptyId);
	}

	async function revokeOne(id: string) {
		const at = others.findIndex((s) => s.id === id);
		const neighbour = others[at + 1]?.id ?? others[at - 1]?.id;
		await revoke.mutateAsync(id);
		toast.success(m.auth_session_revoked());
		await tick();
		if (!document.querySelector(`[data-session-id="${CSS.escape(id)}"]`)) {
			focusAndReveal(() => revokeButtonOf(neighbour));
		}
	}

	async function revokeOthers() {
		const count = await revokeAll.mutateAsync();
		toast.success(m.auth_sessions_revoked_all({ count }));
		await tick();
		focusAndReveal(() => document.getElementById(emptyId));
	}
</script>

{#if sessions.isPending}
	<Loading variant="list" rows={3} />
{:else if sessions.isError}
	<ErrorState error={sessions.error} retry={() => sessions.refetch()} headingLevel={3} />
{:else}
	<ul
		class="flex flex-col divide-y divide-outline-variant rounded-shape-md border border-outline-variant"
	>
		{#each ordered as s (s.id)}
			{@const name = device(s)}
			{@const signedIn = fmt.format(new Date(s.created_at))}
			<li
				class="flex flex-col gap-2 p-4 sm:flex-row sm:items-center sm:justify-between"
				data-session-id={s.id}
			>
				<div class="flex items-start gap-3">
					<MonitorSmartphoneIcon class="mt-0.5 size-5 text-on-surface-variant" aria-hidden="true" />
					<div class="flex flex-col gap-0.5 text-body-md">
						<span class="flex flex-wrap items-center gap-2 font-medium text-on-surface">
							{name}
							{#if s.current}
								<Badge variant="secondary">{m.auth_session_current()}</Badge>
							{/if}
						</span>
						<span class="text-on-surface-variant">
							{s.ip_address ?? ''}
							{s.ip_address ? '·' : ''}
							{m.auth_session_signed_in({ date: signedIn })}
						</span>
						<span class="text-on-surface-variant">
							{m.auth_session_last_used({ date: fmt.format(new Date(s.last_used_at)) })}
						</span>
					</div>
				</div>
				{#if !s.current}
					<ConfirmAction
						title={m.auth_session_revoke_title({ device: name })}
						description={m.auth_session_revoke_body()}
						objectName={name}
						confirmLabel={m.auth_session_revoke()}
						pendingLabel={m.auth_session_revoking()}
						variant="destructive"
						onconfirm={() => revokeOne(s.id)}
					>
						{#snippet trigger({ props })}
							<Button
								{...props}
								variant="outline"
								size="sm"
								class="self-start sm:self-auto"
								aria-label={m.auth_session_revoke_named({ device: name, date: signedIn })}
							>
								{m.auth_session_revoke()}
							</Button>
						{/snippet}
					</ConfirmAction>
				{/if}
			</li>
		{/each}
	</ul>
	{#if others.length === 0}
		<p id={emptyId} class="text-body-md text-on-surface-variant">{m.auth_sessions_empty()}</p>
	{:else}
		<ConfirmAction
			title={m.auth_sessions_confirm_title()}
			description={m.auth_sessions_confirm_body()}
			objectName={others.map(device).join(', ')}
			confirmLabel={m.auth_sessions_revoke_all()}
			pendingLabel={m.auth_session_revoking()}
			variant="destructive"
			onconfirm={revokeOthers}
		>
			{#snippet trigger({ props })}
				<Button {...props} variant="destructive" class="self-start">
					{m.auth_sessions_revoke_all()}
				</Button>
			{/snippet}
		</ConfirmAction>
	{/if}
{/if}
