<script lang="ts">
	import ArrowRightIcon from '@lucide/svelte/icons/arrow-right';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { Empty, ErrorState, Forbidden, Loading } from '#lib/components/state/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { formatDateTime } from '#lib/features/billing/format.js';
	import { selectClass } from '#lib/features/profile/form.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import AdminPager from './AdminPager.svelte';
	import { isRoleRefused } from './errors';
	import { actionLabel, entityLabel, logFieldLabel, logValueLabel } from './labels';
	import {
		emptyLogFilter,
		ENTITY_TYPES,
		entityHref,
		isUuid,
		LOG_ACTIONS,
		logChanges,
		logFilterToSearch,
		parseLogFilter,
		queryString
	} from './params';
	import { createLogsQuery } from './queries';
	import type { LogFilter, ModerationAction, ModerationEntityType } from './types';

	/**
	 * The moderation audit log (FR-721): every admin action, newest first, filtered by action,
	 * entity and admin, with the status before and after. The filters live in the URL query.
	 */
	const filter = $derived(parseLogFilter(page.url.searchParams));
	const logs = createLogsQuery(() => filter);
	const items = $derived(logs.data?.items ?? []);
	const locale = $derived(getLocale());
	// The id boxes as typed; rebuilt from the URL on every navigation.
	let adminId = $derived(filter.adminId);
	let entityId = $derived(filter.entityId);
	let submitted = $state(false);
	const adminIdInvalid = $derived(submitted && adminId.trim() !== '' && !isUuid(adminId.trim()));
	const entityIdInvalid = $derived(submitted && entityId.trim() !== '' && !isUuid(entityId.trim()));
	const filtered = $derived(logFilterToSearch({ ...filter, page: 1 }).size > 0);

	function apply(f: LogFilter) {
		goto(resolve(localized('/admin/logs' + queryString(logFilterToSearch(f)))), {
			reset: f.page !== filter.page
		});
	}

	function searchIds(e: SubmitEvent) {
		e.preventDefault();
		submitted = true;
		const a = adminId.trim();
		const en = entityId.trim();
		if ((a && !isUuid(a)) || (en && !isUuid(en))) return;
		submitted = false;
		apply({ ...filter, adminId: a.toLowerCase(), entityId: en.toLowerCase(), page: 1 });
	}

	function reset() {
		submitted = false;
		adminId = '';
		entityId = '';
		apply(emptyLogFilter());
	}

	// A page past the end (rows left meanwhile, or a stale link) offers the last page.
	const pastEnd = $derived(
		!!logs.data && logs.data.items.length === 0 && logs.data.meta.total > 0 && filter.page > 1
	);
</script>

<svelte:head>
	<title>{m.admin_logs_title()} | FINDME</title>
</svelte:head>

<div class="flex flex-col gap-6">
	<div class="flex flex-col gap-1">
		<h1 class="text-3xl font-extrabold tracking-tight">{m.admin_logs_title()}</h1>
		<p class="text-muted-foreground">{m.admin_logs_subtitle()}</p>
	</div>

	{#if logs.isError && isRoleRefused(logs.error)}
		<Forbidden />
	{:else}
		<div class="flex flex-col gap-3 rounded-xl border p-4">
			<div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
				<div class="flex flex-col gap-2">
					<Label for="logs-action">{m.admin_logs_action()}</Label>
					<select
						id="logs-action"
						class={selectClass}
						value={filter.action ?? ''}
						onchange={(e) =>
							apply({
								...filter,
								action: (e.currentTarget.value || null) as ModerationAction | null,
								page: 1
							})}
						data-testid="logs-action"
					>
						<option value="">{m.admin_filter_all()}</option>
						{#each LOG_ACTIONS as a (a)}
							<option value={a}>{actionLabel(a)}</option>
						{/each}
					</select>
				</div>
				<div class="flex flex-col gap-2">
					<Label for="logs-entity-type">{m.admin_logs_entity_type()}</Label>
					<select
						id="logs-entity-type"
						class={selectClass}
						value={filter.entityType ?? ''}
						onchange={(e) =>
							apply({
								...filter,
								entityType: (e.currentTarget.value || null) as ModerationEntityType | null,
								page: 1
							})}
						data-testid="logs-entity-type"
					>
						<option value="">{m.admin_filter_all()}</option>
						{#each ENTITY_TYPES as t (t)}
							<option value={t}>{entityLabel(t)}</option>
						{/each}
					</select>
				</div>
			</div>
			<form
				class="grid grid-cols-1 gap-3 sm:grid-cols-[1fr_1fr_auto] sm:items-start"
				onsubmit={searchIds}
				novalidate
			>
				<div class="flex flex-col gap-2">
					<Label for="logs-admin-id">{m.admin_logs_admin_id()}</Label>
					<Input
						id="logs-admin-id"
						bind:value={adminId}
						placeholder={m.admin_logs_id_placeholder()}
						aria-invalid={adminIdInvalid || undefined}
						aria-describedby={adminIdInvalid ? 'logs-admin-id-error' : undefined}
						data-testid="logs-admin-id"
					/>
					{#if adminIdInvalid}
						<p id="logs-admin-id-error" class="text-sm text-destructive">{m.admin_v_uuid()}</p>
					{/if}
				</div>
				<div class="flex flex-col gap-2">
					<Label for="logs-entity-id">{m.admin_logs_entity_id()}</Label>
					<Input
						id="logs-entity-id"
						bind:value={entityId}
						placeholder={m.admin_logs_id_placeholder()}
						aria-invalid={entityIdInvalid || undefined}
						aria-describedby={entityIdInvalid ? 'logs-entity-id-error' : undefined}
						data-testid="logs-entity-id"
					/>
					{#if entityIdInvalid}
						<p id="logs-entity-id-error" class="text-sm text-destructive">{m.admin_v_uuid()}</p>
					{/if}
				</div>
				<Button type="submit" class="sm:mt-6" data-testid="logs-apply"
					>{m.admin_filter_apply()}</Button
				>
			</form>
		</div>

		<section class="flex min-w-0 flex-col gap-4" aria-live="polite" aria-busy={logs.isFetching}>
			{#if logs.isPending}
				<Loading rows={6} />
			{:else if logs.isError}
				<ErrorState error={logs.error} retry={() => logs.refetch()} />
			{:else if pastEnd}
				<Empty title={m.admin_page_out_title()}>
					{#snippet action()}
						<Button
							variant="outline"
							onclick={() =>
								apply({ ...filter, page: Math.max(logs.data?.meta.total_pages ?? 1, 1) })}
						>
							{m.admin_page_out_action()}
						</Button>
					{/snippet}
				</Empty>
			{:else if items.length === 0}
				<Empty
					title={m.admin_logs_empty_title()}
					description={filtered ? m.admin_empty_filtered() : undefined}
				>
					{#snippet action()}
						{#if filtered}
							<Button variant="outline" onclick={reset}>{m.admin_filter_reset()}</Button>
						{/if}
					{/snippet}
				</Empty>
			{:else}
				<p class="text-sm text-muted-foreground">
					{m.admin_total({ count: logs.data.meta.total })}
				</p>
				<ul
					class={[
						'flex flex-col divide-y rounded-xl border',
						logs.isPlaceholderData && 'opacity-60'
					]}
				>
					{#each items as l (l.id)}
						{@const href = entityHref(l.entity_type, l.entity_id)}
						{@const changes = logChanges(l.old_value, l.new_value)}
						<li class="flex min-w-0 flex-col gap-2 px-4 py-3" data-testid="log-entry">
							<div class="flex flex-wrap items-center gap-2">
								<Badge data-testid="log-action">{actionLabel(l.action)}</Badge>
								<span class="text-sm font-medium">{entityLabel(l.entity_type)}</span>
								{#if href}
									<a
										href={resolve(localized(href))}
										class="font-mono text-xs break-all text-primary hover:underline"
									>
										{l.entity_id}
									</a>
								{:else}
									<span class="font-mono text-xs break-all text-muted-foreground"
										>{l.entity_id}</span
									>
								{/if}
								<span class="ml-auto text-xs text-muted-foreground">
									{formatDateTime(l.created_at, locale)}
								</span>
							</div>
							{#if changes.length > 0}
								<ul class="flex flex-col gap-0.5 text-sm" aria-label={m.admin_logs_changes()}>
									{#each changes as c (c.key)}
										<li class="break-words">
											<span class="text-muted-foreground">{logFieldLabel(c.key)}:</span>
											<span class="font-medium">{logValueLabel(c.key, c.from, locale)}</span>
											<ArrowRightIcon class="inline size-3.5 align-[-0.125em]" aria-hidden="true" />
											<span class="sr-only">{m.admin_logs_to()}</span>
											<span class="font-medium">{logValueLabel(c.key, c.to, locale)}</span>
										</li>
									{/each}
								</ul>
							{/if}
							{#if l.note}
								<p class="text-sm break-words whitespace-pre-line">
									<span class="text-muted-foreground">{m.admin_logs_note()}:</span>
									{l.note}
								</p>
							{/if}
							<p class="text-xs break-all text-muted-foreground">
								{m.admin_logs_by({ id: l.admin_id })}
							</p>
						</li>
					{/each}
				</ul>
				<AdminPager
					page={filter.page}
					total={logs.data.meta.total_pages}
					onpage={(p) => apply({ ...filter, page: p })}
				/>
			{/if}
		</section>
	{/if}
</div>
