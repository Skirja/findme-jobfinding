<script lang="ts">
	import PlusIcon from '@lucide/svelte/icons/plus';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { Empty, ErrorState, Forbidden, Loading } from '#lib/components/state/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { formatDateTime } from '#lib/features/billing/format.js';
	import { selectClass } from '#lib/features/profile/form.js';
	import { localized } from '#lib/nav.js';
	import { rememberListPage } from '#lib/url-state.svelte.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import AdminPager from './AdminPager.svelte';
	import { isRoleRefused } from './errors';
	import { contentStatusLabel, contentStatusVariant, contentTypeLabel } from './labels';
	import {
		CONTENT_STATUSES,
		CONTENT_TYPES,
		contentFilterToSearch,
		emptyContentFilter,
		parseContentFilter,
		Q_MAX,
		queryString
	} from './params';
	import { createContentListQuery } from './queries';
	import type { ContentFilter, ContentStatus, ContentType } from './types';

	/**
	 * The CMS list (FR-720): live content newest `updated_at` first, filtered by type, status
	 * and a title search. The filters live in the URL query.
	 */
	const filter = $derived(parseContentFilter(page.url.searchParams));
	// A detail page goes back to this list with its filters (campus-admin-11).
	rememberListPage();
	const list = createContentListQuery(() => filter);
	const items = $derived(list.data?.items ?? []);
	const locale = $derived(getLocale());
	const filtered = $derived(filter.type !== null || filter.status !== null || filter.q !== '');
	let q = $derived(filter.q);

	function apply(f: ContentFilter) {
		goto(resolve(localized('/admin/cms' + queryString(contentFilterToSearch(f)))), {
			reset: f.page !== filter.page
		});
	}

	const pastEnd = $derived(
		!!list.data && list.data.items.length === 0 && list.data.meta.total > 0 && filter.page > 1
	);
</script>

<svelte:head>
	<title>{m.admin_cms_title()} | FINDME</title>
</svelte:head>

<div class="flex flex-col gap-6">
	<div class="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
		<div class="flex flex-col gap-1">
			<h1 class="text-3xl font-extrabold tracking-tight">{m.admin_cms_title()}</h1>
			<p class="text-muted-foreground">{m.admin_cms_subtitle()}</p>
		</div>
		<a href={resolve(localized('/admin/cms/new'))} class={buttonVariants()} data-testid="cms-new">
			<PlusIcon aria-hidden="true" />
			{m.admin_cms_new()}
		</a>
	</div>

	{#if list.isError && isRoleRefused(list.error)}
		<Forbidden />
	{:else}
		<form
			class="grid grid-cols-1 gap-3 sm:grid-cols-[1fr_1fr_2fr_auto] sm:items-end"
			onsubmit={(e) => {
				e.preventDefault();
				apply({ ...filter, q, page: 1 });
			}}
		>
			<div class="flex flex-col gap-2">
				<Label for="cms-type">{m.admin_content_type()}</Label>
				<select
					id="cms-type"
					class={selectClass}
					value={filter.type ?? ''}
					onchange={(e) =>
						apply({
							...filter,
							type: (e.currentTarget.value || null) as ContentType | null,
							page: 1
						})}
					data-testid="cms-type"
				>
					<option value="">{m.admin_filter_all()}</option>
					{#each CONTENT_TYPES as t (t)}
						<option value={t}>{contentTypeLabel(t)}</option>
					{/each}
				</select>
			</div>
			<div class="flex flex-col gap-2">
				<Label for="cms-status">{m.admin_content_status()}</Label>
				<select
					id="cms-status"
					class={selectClass}
					value={filter.status ?? ''}
					onchange={(e) =>
						apply({
							...filter,
							status: (e.currentTarget.value || null) as ContentStatus | null,
							page: 1
						})}
					data-testid="cms-status"
				>
					<option value="">{m.admin_filter_all()}</option>
					{#each CONTENT_STATUSES as s (s)}
						<option value={s}>{contentStatusLabel(s)}</option>
					{/each}
				</select>
			</div>
			<div class="flex flex-col gap-2">
				<Label for="cms-q">{m.admin_cms_search()}</Label>
				<Input id="cms-q" type="search" maxlength={Q_MAX} bind:value={q} data-testid="cms-q" />
			</div>
			<Button type="submit" variant="outline" data-testid="cms-apply"
				>{m.admin_filter_apply()}</Button
			>
		</form>

		<section class="flex min-w-0 flex-col gap-4" aria-live="polite" aria-busy={list.isFetching}>
			{#if list.isPending}
				<Loading rows={6} />
			{:else if list.isError}
				<ErrorState error={list.error} retry={() => list.refetch()} />
			{:else if pastEnd}
				<Empty title={m.admin_page_out_title()}>
					{#snippet action()}
						<Button
							variant="outline"
							onclick={() =>
								apply({ ...filter, page: Math.max(list.data?.meta.total_pages ?? 1, 1) })}
						>
							{m.admin_page_out_action()}
						</Button>
					{/snippet}
				</Empty>
			{:else if items.length === 0}
				<Empty
					title={m.admin_cms_empty()}
					description={filtered ? m.admin_empty_filtered() : undefined}
				>
					{#snippet action()}
						{#if filtered}
							<Button variant="outline" onclick={() => apply(emptyContentFilter())}>
								{m.admin_filter_reset()}
							</Button>
						{/if}
					{/snippet}
				</Empty>
			{:else}
				<p class="text-sm text-muted-foreground">
					{m.admin_total({ count: list.data.meta.total })}
				</p>
				<ul class={['flex flex-col gap-3', list.isPlaceholderData && 'opacity-60']}>
					{#each items as c (c.id)}
						<li class="flex min-w-0 flex-col gap-2 rounded-xl border p-4" data-testid="cms-row">
							<div class="flex flex-wrap items-center gap-2">
								<a
									href={resolve(localized(`/admin/cms/${c.id}`))}
									class="font-semibold break-words text-primary hover:underline"
								>
									{c.title}
								</a>
								<Badge variant={contentStatusVariant(c.status)} data-testid="cms-status-badge">
									{contentStatusLabel(c.status)}
								</Badge>
								<Badge variant="outline">{contentTypeLabel(c.type)}</Badge>
							</div>
							<p class="font-mono text-xs break-all text-muted-foreground">/{c.slug}</p>
							<p class="text-xs text-muted-foreground">
								{m.admin_cms_updated({ date: formatDateTime(c.updated_at, locale) })}
								{#if c.published_at}
									· {m.admin_cms_published_at({ date: formatDateTime(c.published_at, locale) })}
								{/if}
							</p>
						</li>
					{/each}
				</ul>
				<AdminPager
					page={filter.page}
					total={list.data.meta.total_pages}
					onpage={(p) => apply({ ...filter, page: p })}
				/>
			{/if}
		</section>
	{/if}
</div>
