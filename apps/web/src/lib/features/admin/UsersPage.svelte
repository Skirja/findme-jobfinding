<script lang="ts">
	import { EmptySearch } from '#lib/components/illustrations/index.js';
	import { statusTone } from '#lib/design/status-tone.js';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { Empty, ErrorState, Forbidden, Loading } from '#lib/components/state/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { formatDateTime } from '#lib/features/billing/format.js';
	import NativeSelect from '#lib/components/patterns/NativeSelect.svelte';
	import { localized } from '#lib/nav.js';
	import { rememberListPage } from '#lib/url-state.svelte.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import Pager from '#lib/components/patterns/Pager.svelte';
	import PageHeader from '#lib/components/shell/PageHeader.svelte';
	import { isRoleRefused } from './errors';
	import { displayStatus, roleLabel, sortLabel, userStatusLabel } from './labels';
	import {
		cleanQ,
		emptyUserFilter,
		isUserFiltered,
		parseUserFilter,
		Q_MAX,
		queryString,
		ROLES,
		USER_SORTS,
		USER_STATUSES,
		userFilterToSearch
	} from './params';
	import { createUsersQuery } from './queries';
	import type { AdminUserRole, UserFilter, UserSort, UserStatusFilter } from './types';

	/**
	 * Account management (FR-702): every account filtered by role, status (deleted only on
	 * request) and an email search, sorted and paged. The filters live in the URL query.
	 */
	const filter = $derived(parseUserFilter(page.url.searchParams));
	// A detail page goes back to this list with its filters (campus-admin-11).
	rememberListPage();
	const users = createUsersQuery(() => filter);
	const items = $derived(users.data?.items ?? []);
	const locale = $derived(getLocale());
	// The search box as typed; rebuilt from the URL on every navigation.
	let q = $derived(filter.q);

	function apply(f: UserFilter) {
		goto(resolve(localized('/admin/users' + queryString(userFilterToSearch(f)))), {
			reset: f.page !== filter.page
		});
	}

	function refilter(change: Partial<UserFilter>) {
		apply({ ...filter, ...change, page: 1 });
	}

	function search(e: SubmitEvent) {
		e.preventDefault();
		const next = { ...filter, q: cleanQ(q), page: 1 };
		if (JSON.stringify(next) === JSON.stringify(filter)) void users.refetch();
		else apply(next);
	}

	function reset() {
		q = '';
		apply(emptyUserFilter());
	}

	// A page past the end (rows left meanwhile, or a stale link) offers the last page.
	const pastEnd = $derived(
		!!users.data && users.data.items.length === 0 && users.data.meta.total > 0 && filter.page > 1
	);
</script>

<svelte:head>
	<title>{m.admin_users_title()} | FINDME</title>
</svelte:head>

<div class="flex flex-col gap-6">
	<PageHeader title={m.admin_users_title()} description={m.admin_users_subtitle()} />

	{#if users.isError && isRoleRefused(users.error)}
		<Forbidden />
	{:else}
		<div class="flex flex-col gap-3 rounded-xl border p-4" data-testid="admin-users">
			<form class="flex flex-col gap-2 sm:flex-row sm:items-end" role="search" onsubmit={search}>
				<div class="flex min-w-0 flex-1 flex-col gap-2">
					<Label for="users-q">{m.admin_users_q()}</Label>
					<Input
						id="users-q"
						type="search"
						maxlength={Q_MAX}
						placeholder={m.admin_users_q_placeholder()}
						bind:value={q}
						data-testid="users-q"
					/>
				</div>
				<Button type="submit" data-testid="users-apply">{m.admin_filter_apply()}</Button>
			</form>
			<div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
				<div class="flex flex-col gap-2">
					<Label for="users-role">{m.admin_users_role()}</Label>
					<NativeSelect
						id="users-role"
						value={filter.role ?? ''}
						onchange={(e) =>
							refilter({ role: (e.currentTarget.value || null) as AdminUserRole | null })}
						data-testid="users-role"
					>
						<option value="">{m.admin_filter_all()}</option>
						{#each ROLES as r (r)}
							<option value={r}>{roleLabel(r)}</option>
						{/each}
					</NativeSelect>
				</div>
				<div class="flex flex-col gap-2">
					<Label for="users-status">{m.admin_users_status()}</Label>
					<NativeSelect
						id="users-status"
						value={filter.status ?? ''}
						onchange={(e) =>
							refilter({ status: (e.currentTarget.value || null) as UserStatusFilter | null })}
						data-testid="users-status"
					>
						<option value="">{m.admin_users_status_live()}</option>
						{#each USER_STATUSES as s (s)}
							<option value={s}>{userStatusLabel(s)}</option>
						{/each}
					</NativeSelect>
				</div>
				<div class="flex flex-col gap-2">
					<Label for="users-sort">{m.admin_users_sort()}</Label>
					<NativeSelect
						id="users-sort"
						value={filter.sort}
						onchange={(e) => refilter({ sort: e.currentTarget.value as UserSort })}
						data-testid="users-sort"
					>
						{#each USER_SORTS as s (s)}
							<option value={s}>{sortLabel(s)}</option>
						{/each}
					</NativeSelect>
				</div>
			</div>
		</div>

		<section class="flex min-w-0 flex-col gap-4" aria-live="polite" aria-busy={users.isFetching}>
			{#if users.isPending}
				<Loading variant="table" rows={6} />
			{:else if users.isError}
				<ErrorState error={users.error} retry={() => users.refetch()} />
			{:else if pastEnd}
				<Empty title={m.admin_page_out_title()}>
					{#snippet illustration()}<EmptySearch />{/snippet}
					{#snippet action()}
						<Button
							variant="outline"
							onclick={() =>
								apply({ ...filter, page: Math.max(users.data?.meta.total_pages ?? 1, 1) })}
						>
							{m.admin_page_out_action()}
						</Button>
					{/snippet}
				</Empty>
			{:else if items.length === 0}
				<Empty
					title={m.admin_users_empty_title()}
					description={isUserFiltered(filter) ? m.admin_empty_filtered() : undefined}
				>
					{#snippet illustration()}<EmptySearch />{/snippet}
					{#snippet action()}
						{#if isUserFiltered(filter)}
							<Button variant="outline" onclick={reset}>{m.admin_filter_reset()}</Button>
						{/if}
					{/snippet}
				</Empty>
			{:else}
				<p class="text-sm text-muted-foreground" data-testid="users-total">
					{m.admin_total({ count: users.data.meta.total })}
				</p>
				<ul
					id="users-list"
					class={[
						'flex flex-col divide-y rounded-xl border',
						users.isPlaceholderData && 'opacity-60'
					]}
				>
					<li
						class="hidden gap-4 px-4 py-2 text-xs font-medium text-muted-foreground md:grid md:grid-cols-[minmax(0,2fr)_8rem_8rem_minmax(0,1fr)]"
						aria-hidden="true"
					>
						<span>{m.admin_users_col_email()}</span>
						<span>{m.admin_users_role()}</span>
						<span>{m.admin_users_status()}</span>
						<span>{m.admin_users_col_last_login()}</span>
					</li>
					{#each items as u (u.id)}
						{@const status = displayStatus(u)}
						<li
							class="grid grid-cols-1 gap-1 px-4 py-3 md:grid-cols-[minmax(0,2fr)_8rem_8rem_minmax(0,1fr)] md:items-center md:gap-4"
							data-testid="admin-user-row"
						>
							<a
								href={resolve(localized(`/admin/users/${u.id}`))}
								class="truncate font-medium text-primary hover:underline"
							>
								{u.email}
							</a>
							<span class="text-sm">{roleLabel(u.role)}</span>
							<span
								><Badge variant={statusTone('user', status)}>{userStatusLabel(status)}</Badge></span
							>
							<span class="text-sm text-muted-foreground">
								<span class="md:sr-only">{m.admin_users_col_last_login()}: </span>
								{u.last_login_at ? formatDateTime(u.last_login_at, locale) : m.admin_never()}
							</span>
						</li>
					{/each}
				</ul>
				<Pager
					page={filter.page}
					total={users.data.meta.total_pages}
					label={m.admin_pages()}
					focusTarget="#users-list"
					onchange={(p) => apply({ ...filter, page: p })}
				/>
			{/if}
		</section>
	{/if}
</div>
