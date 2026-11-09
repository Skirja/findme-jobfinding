<script lang="ts">
	import MonitorSmartphoneIcon from '@lucide/svelte/icons/monitor-smartphone';
	import { toast } from 'svelte-sonner';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { ErrorState, Loading } from '#lib/components/state/index.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { m } from '#lib/paraglide/messages.js';
	import { authErrorMessage } from './errors';
	import {
		createRevokeAllSessions,
		createRevokeSession,
		createSessionsQuery,
		deviceLabel
	} from './queries';

	const sessions = createSessionsQuery();
	const revoke = createRevokeSession();
	const revokeAll = createRevokeAllSessions();

	// The current device first, then the others newest sign-in first (the API order).
	const ordered = $derived(
		[...(sessions.data ?? [])].sort((a, b) => Number(b.current) - Number(a.current))
	);
	const others = $derived(ordered.filter((s) => !s.current));
	let confirming = $state(false);
	const fmt = $derived(
		new Intl.DateTimeFormat(getLocale() === 'en' ? 'en-GB' : 'id-ID', {
			dateStyle: 'medium',
			timeStyle: 'short'
		})
	);

	async function revokeOne(id: string) {
		try {
			await revoke.mutateAsync(id);
			toast.success(m.auth_session_revoked());
		} catch (err) {
			toast.error(authErrorMessage(err));
		}
	}

	async function revokeOthers() {
		confirming = false;
		try {
			const count = await revokeAll.mutateAsync();
			toast.success(m.auth_sessions_revoked_all({ count }));
		} catch (err) {
			toast.error(authErrorMessage(err));
		}
	}
</script>

{#if sessions.isPending}
	<Loading rows={3} />
{:else if sessions.isError}
	<ErrorState error={sessions.error} retry={() => sessions.refetch()} />
{:else}
	<ul class="flex flex-col divide-y rounded-lg border">
		{#each ordered as s (s.id)}
			<li class="flex flex-col gap-2 p-4 sm:flex-row sm:items-center sm:justify-between">
				<div class="flex items-start gap-3">
					<MonitorSmartphoneIcon class="mt-0.5 size-5 text-muted-foreground" aria-hidden="true" />
					<div class="flex flex-col gap-0.5 text-sm">
						<span class="flex flex-wrap items-center gap-2 font-medium">
							{deviceLabel(s.user_agent) ?? m.auth_session_unknown_device()}
							{#if s.current}
								<Badge variant="secondary">{m.auth_session_current()}</Badge>
							{/if}
						</span>
						<span class="text-muted-foreground">
							{s.ip_address ?? ''}
							{s.ip_address ? '·' : ''}
							{m.auth_session_signed_in({ date: fmt.format(new Date(s.created_at)) })}
						</span>
						<span class="text-muted-foreground">
							{m.auth_session_last_used({ date: fmt.format(new Date(s.last_used_at)) })}
						</span>
					</div>
				</div>
				{#if !s.current}
					<Button
						variant="outline"
						size="sm"
						disabled={revoke.isPending}
						onclick={() => revokeOne(s.id)}
					>
						{m.auth_session_revoke()}
					</Button>
				{/if}
			</li>
		{/each}
	</ul>
	{#if others.length === 0}
		<p class="text-sm text-muted-foreground">{m.auth_sessions_empty()}</p>
	{:else}
		<Dialog.Root bind:open={confirming}>
			<Dialog.Trigger>
				{#snippet child({ props })}
					<Button
						{...props}
						variant="destructive"
						class="self-start"
						disabled={revokeAll.isPending}
					>
						{revokeAll.isPending ? m.auth_submitting() : m.auth_sessions_revoke_all()}
					</Button>
				{/snippet}
			</Dialog.Trigger>
			<Dialog.Content>
				<Dialog.Header>
					<Dialog.Title>{m.auth_sessions_confirm_title()}</Dialog.Title>
					<Dialog.Description>{m.auth_sessions_confirm_body()}</Dialog.Description>
				</Dialog.Header>
				<Dialog.Footer>
					<Button variant="outline" onclick={() => (confirming = false)}>{m.auth_cancel()}</Button>
					<Button variant="destructive" onclick={revokeOthers}
						>{m.auth_sessions_revoke_all()}</Button
					>
				</Dialog.Footer>
			</Dialog.Content>
		</Dialog.Root>
	{/if}
{/if}
