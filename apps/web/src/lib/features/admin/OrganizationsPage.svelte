<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { Empty, ErrorState, Forbidden, Loading } from '#lib/components/state/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { selectClass } from '#lib/features/profile/form.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import AdminPager from './AdminPager.svelte';
	import { isRoleRefused } from './errors';
	import { organizationTypeLabel } from './labels';
	import OrgDecisionDialog from './OrgDecisionDialog.svelte';
	import OrgReviewCard from './OrgReviewCard.svelte';
	import {
		emptyOrganizationFilter,
		ORGANIZATION_TYPES,
		organizationFilterToSearch,
		parseOrganizationFilter,
		queryString
	} from './params';
	import { createPendingOrganizationsQuery } from './queries';
	import type { AdminOrganization, AdminOrganizationType, OrganizationFilter } from './types';

	/**
	 * The verification queue (FR-708..FR-710): pending organizations, oldest request first,
	 * each with the profile material its owner submitted. The filters live in the URL query.
	 */
	const filter = $derived(parseOrganizationFilter(page.url.searchParams));
	const queue = createPendingOrganizationsQuery(() => filter);
	const items = $derived(queue.data?.items ?? []);
	let target = $state<{ org: AdminOrganization; kind: 'verify' | 'reject' } | null>(null);

	function apply(f: OrganizationFilter) {
		goto(resolve(localized('/admin/organizations' + queryString(organizationFilterToSearch(f)))), {
			reset: f.page !== filter.page
		});
	}

	// A page past the end (rows left meanwhile, or a stale link) offers the last page.
	const pastEnd = $derived(
		!!queue.data && queue.data.items.length === 0 && queue.data.meta.total > 0 && filter.page > 1
	);
</script>

<svelte:head>
	<title>{m.admin_orgs_title()} | FINDME</title>
</svelte:head>

<div class="flex flex-col gap-6">
	<div class="flex flex-col gap-1">
		<h1 class="text-3xl font-extrabold tracking-tight">{m.admin_orgs_title()}</h1>
		<p class="text-muted-foreground">{m.admin_orgs_subtitle()}</p>
	</div>

	{#if queue.isError && isRoleRefused(queue.error)}
		<Forbidden />
	{:else}
		<div class="flex flex-col gap-2 sm:max-w-xs">
			<Label for="orgs-type">{m.admin_orgs_type()}</Label>
			<select
				id="orgs-type"
				class={selectClass}
				value={filter.type ?? ''}
				onchange={(e) =>
					apply({
						type: (e.currentTarget.value || null) as AdminOrganizationType | null,
						page: 1
					})}
				data-testid="orgs-type"
			>
				<option value="">{m.admin_filter_all()}</option>
				{#each ORGANIZATION_TYPES as t (t)}
					<option value={t}>{organizationTypeLabel(t)}</option>
				{/each}
			</select>
		</div>

		<section class="flex min-w-0 flex-col gap-4" aria-live="polite" aria-busy={queue.isFetching}>
			{#if queue.isPending}
				<Loading rows={6} />
			{:else if queue.isError}
				<ErrorState error={queue.error} retry={() => queue.refetch()} />
			{:else if pastEnd}
				<Empty title={m.admin_page_out_title()}>
					{#snippet action()}
						<Button
							variant="outline"
							onclick={() =>
								apply({ ...filter, page: Math.max(queue.data?.meta.total_pages ?? 1, 1) })}
						>
							{m.admin_page_out_action()}
						</Button>
					{/snippet}
				</Empty>
			{:else if items.length === 0}
				<Empty title={m.admin_orgs_empty_title()} description={m.admin_orgs_empty_body()}>
					{#snippet action()}
						{#if filter.type}
							<Button variant="outline" onclick={() => apply(emptyOrganizationFilter())}>
								{m.admin_filter_reset()}
							</Button>
						{/if}
					{/snippet}
				</Empty>
			{:else}
				<p class="text-sm text-muted-foreground">
					{m.admin_total({ count: queue.data.meta.total })}
				</p>
				<ul
					class={['grid grid-cols-1 gap-4 lg:grid-cols-2', queue.isPlaceholderData && 'opacity-60']}
				>
					{#each items as org (org.id)}
						<li class="min-w-0">
							<OrgReviewCard {org} ondecide={(kind) => (target = { org, kind })} />
						</li>
					{/each}
				</ul>
				<AdminPager
					page={filter.page}
					total={queue.data.meta.total_pages}
					onpage={(p) => apply({ ...filter, page: p })}
				/>
			{/if}
		</section>
	{/if}
</div>

<OrgDecisionDialog bind:target />
