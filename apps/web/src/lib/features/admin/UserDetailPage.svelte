<script lang="ts">
	import { NotFound } from '#lib/components/illustrations/index.js';
	import { statusTone } from '#lib/design/status-tone.js';
	import ArrowLeftIcon from '@lucide/svelte/icons/arrow-left';
	import { resolve } from '$app/paths';
	import { Empty, ErrorState, Forbidden, Loading } from '#lib/components/state/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import { formatDateTime } from '#lib/features/billing/format.js';
	import { localized } from '#lib/nav.js';
	import { backHref } from '#lib/url-state.svelte.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { session } from '#lib/session.svelte.js';
	import PageHeader from '#lib/components/shell/PageHeader.svelte';
	import { isNotFound, isRoleRefused } from './errors';
	import { displayStatus, roleLabel, userStatusLabel } from './labels';
	import { isUuid, logFilterToSearch, emptyLogFilter, queryString, userActions } from './params';
	import { createUserQuery } from './queries';
	import UserActionDialog from './UserActionDialog.svelte';
	import type { AdminUser, UserAction } from './types';

	/**
	 * One account (FR-703) with its suspension end and reason, and the actions its state allows
	 * (FR-704..FR-707). Admin accounts, the admin's own account and deleted accounts have none.
	 */
	let { userId }: { userId: string } = $props();

	const valid = $derived(isUuid(userId));
	const user = createUserQuery(() => userId);
	const locale = $derived(getLocale());
	let target = $state<{ user: AdminUser; action: UserAction } | null>(null);

	const actions = $derived(user.data ? userActions(user.data, session.user?.id ?? null) : []);
	const status = $derived(user.data ? displayStatus(user.data) : null);
	const logsHref = $derived(
		resolve(
			localized(
				'/admin/logs' +
					queryString(
						logFilterToSearch({ ...emptyLogFilter(), entityType: 'user', entityId: userId })
					)
			)
		)
	);

	const labels: Record<UserAction, () => string> = {
		suspend: m.admin_user_suspend,
		ban: m.admin_user_ban,
		restore: m.admin_user_restore,
		delete: m.admin_user_delete
	};

	/** Why an account has no actions, or null when it has some. */
	const noActionReason = $derived.by(() => {
		const u = user.data;
		if (!u || actions.length > 0) return null;
		if (u.deleted_at !== null) return m.admin_user_no_action_deleted();
		if (u.id === session.user?.id) return m.admin_user_no_action_self();
		return m.admin_user_no_action_admin();
	});
</script>

<svelte:head>
	<title>{m.admin_user_title()} | FINDME</title>
</svelte:head>

<div class="flex flex-col gap-6">
	<a
		href={resolve(backHref('/admin/users'))}
		class={[buttonVariants({ variant: 'ghost', size: 'sm' }), '-ml-3 self-start']}
	>
		<ArrowLeftIcon aria-hidden="true" />
		{m.admin_user_back()}
	</a>

	{#if !valid || (user.isError && isNotFound(user.error))}
		<Empty title={m.admin_user_not_found()}>
			{#snippet illustration()}<NotFound />{/snippet}
		</Empty>
	{:else if user.isPending}
		<Loading variant="detail" rows={6} />
	{:else if user.isError && isRoleRefused(user.error)}
		<Forbidden asPageHeading />
	{:else if user.isError}
		<ErrorState error={user.error} retry={() => user.refetch()} />
	{:else if status}
		{@const u = user.data}
		<!-- An email has no spaces: it breaks anywhere instead of overflowing a phone. -->
		<div class="flex min-w-0 flex-col gap-2 [&_h1]:break-all">
			<PageHeader title={u.email} />
			<div class="-mt-4 flex flex-wrap items-center gap-2">
				<Badge variant="neutral">{roleLabel(u.role)}</Badge>
				<Badge variant={statusTone('user', status)} data-testid="user-status">
					{userStatusLabel(status)}
				</Badge>
			</div>
		</div>

		<dl class="grid grid-cols-1 gap-x-6 gap-y-4 rounded-xl border p-4 sm:grid-cols-2">
			<div class="flex flex-col gap-1">
				<dt class="text-sm text-muted-foreground">{m.admin_user_email_verified()}</dt>
				<dd>{u.email_verified ? m.admin_yes() : m.admin_no()}</dd>
			</div>
			<div class="flex flex-col gap-1">
				<dt class="text-sm text-muted-foreground">{m.admin_user_created()}</dt>
				<dd>{formatDateTime(u.created_at, locale)}</dd>
			</div>
			<div class="flex flex-col gap-1">
				<dt class="text-sm text-muted-foreground">{m.admin_users_col_last_login()}</dt>
				<dd>{u.last_login_at ? formatDateTime(u.last_login_at, locale) : m.admin_never()}</dd>
			</div>
			{#if u.suspended_until}
				<div class="flex flex-col gap-1">
					<dt class="text-sm text-muted-foreground">{m.admin_user_suspended_until()}</dt>
					<dd data-testid="user-suspended-until">{formatDateTime(u.suspended_until, locale)}</dd>
				</div>
			{/if}
			{#if u.deleted_at}
				<div class="flex flex-col gap-1">
					<dt class="text-sm text-muted-foreground">{m.admin_user_deleted_at()}</dt>
					<dd>{formatDateTime(u.deleted_at, locale)}</dd>
				</div>
			{/if}
			{#if u.status_reason}
				<div class="flex flex-col gap-1 sm:col-span-2">
					<dt class="text-sm text-muted-foreground">{m.admin_user_reason()}</dt>
					<dd class="break-words whitespace-pre-line" data-testid="user-reason">
						{u.status_reason}
					</dd>
				</div>
			{/if}
		</dl>

		<section class="flex flex-col gap-3" aria-labelledby="user-actions-title">
			<h2 id="user-actions-title" class="text-lg font-semibold">{m.admin_user_actions()}</h2>
			{#if noActionReason}
				<p class="text-sm text-muted-foreground" data-testid="user-no-actions">{noActionReason}</p>
			{:else}
				<div class="flex flex-wrap gap-2">
					{#each actions as a (a)}
						<Button
							variant={a === 'restore' ? 'default' : a === 'suspend' ? 'outline' : 'destructive'}
							onclick={() => (target = { user: u, action: a })}
							data-testid="user-action-{a}"
						>
							{labels[a]()}
						</Button>
					{/each}
				</div>
			{/if}
			<a
				href={logsHref}
				class="self-start text-sm text-primary hover:underline"
				data-testid="user-logs-link"
			>
				{m.admin_user_logs()}
			</a>
		</section>
	{/if}
</div>

<UserActionDialog bind:target />
