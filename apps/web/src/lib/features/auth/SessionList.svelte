<script lang="ts">
	import MonitorSmartphoneIcon from '@lucide/svelte/icons/monitor-smartphone';
	import { toast } from 'svelte-sonner';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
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

	const others = $derived((sessions.data ?? []).filter((s) => !s.current));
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
		{#each sessions.data as s (s.id)}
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
		<Button
			variant="destructive"
			class="self-start"
			disabled={revokeAll.isPending}
			onclick={revokeOthers}
		>
			{revokeAll.isPending ? m.auth_submitting() : m.auth_sessions_revoke_all()}
		</Button>
	{/if}
{/if}
