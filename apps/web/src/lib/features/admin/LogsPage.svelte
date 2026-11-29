<script lang="ts">
	import { EmptyInbox, EmptySearch } from '#lib/components/illustrations/index.js';
	import { tick } from 'svelte';
	import ArrowRightIcon from '@lucide/svelte/icons/arrow-right';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import NativeSelect from '#lib/components/patterns/NativeSelect.svelte';
	import Pager from '#lib/components/patterns/Pager.svelte';
	import PageHeader from '#lib/components/shell/PageHeader.svelte';
	import { Empty, ErrorState, Forbidden, Loading } from '#lib/components/state/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { formatDateTime } from '#lib/features/billing/format.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { isRoleRefused } from './errors';
	import { actionLabel, entityLabel, logFieldLabel, logValueLabel } from './labels';
	import {
		ADMIN_EMAIL_MAX,
		emptyLogFilter,
		ENTITY_TYPES,
		entityHref,
		isAdminEmail,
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
	 * entity and admin, with the status before and after. The acting admin shows as a masked
	 * email and is filtered by email instead of a UUID (campus-admin-08). The filters live in
	 * the URL query.
	 */
	const filter = $derived(parseLogFilter(page.url.searchParams));
	const logs = createLogsQuery(() => filter);
	const items = $derived(logs.data?.items ?? []);
	const locale = $derived(getLocale());
	// The search boxes as typed; rebuilt from the URL on every navigation.
	let adminEmail = $derived(filter.adminEmail);
	let entityId = $derived(filter.entityId);
	let submitted = $state(false);
	const adminEmailInvalid = $derived(
		submitted && adminEmail.trim() !== '' && !isAdminEmail(adminEmail.trim())
	);
	const entityIdInvalid = $derived(submitted && entityId.trim() !== '' && !isUuid(entityId.trim()));
	const filtered = $derived(logFilterToSearch({ ...filter, page: 1 }).size > 0);
	const actionOptions = $derived([
		{ value: '', label: m.admin_filter_all() },
		...LOG_ACTIONS.map((a) => ({ value: a, label: actionLabel(a) }))
	]);
	const entityOptions = $derived([
		{ value: '', label: m.admin_filter_all() },
		...ENTITY_TYPES.map((t) => ({ value: t, label: entityLabel(t) }))
	]);

	function apply(f: LogFilter) {
		goto(resolve(localized('/admin/logs' + queryString(logFilterToSearch(f)))), {
			reset: f.page !== filter.page
		});
	}

	async function search(e: SubmitEvent) {
		e.preventDefault();
		submitted = true;
		const a = adminEmail.trim();
		const en = entityId.trim();
		const badEmail = a !== '' && !isAdminEmail(a);
		if (badEmail || (en && !isUuid(en))) {
			// Focus the first field in error once it names its message (WCAG 3.3.1).
			await tick();
			document.getElementById(badEmail ? 'logs-admin-email' : 'logs-entity-id')?.focus();
			return;
		}
		submitted = false;
		apply({ ...filter, adminEmail: a, entityId: en.toLowerCase(), page: 1 });
	}

	function reset() {
		submitted = false;
		adminEmail = '';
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

<div class="flex flex-col gap-4">
	<PageHeader title={m.admin_logs_title()} description={m.admin_logs_subtitle()} />

	{#if logs.isError && isRoleRefused(logs.error)}
		<Forbidden />
	{:else}
		<div class="flex flex-col gap-3 rounded-shape-lg border border-outline-variant p-4">
			<div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
				<div class="flex flex-col gap-2">
					<Label for="logs-action">{m.admin_logs_action()}</Label>
					<NativeSelect
						id="logs-action"
						value={filter.action ?? ''}
						options={actionOptions}
						onchange={(e) =>
							apply({
								...filter,
								action: (e.currentTarget.value || null) as ModerationAction | null,
								page: 1
							})}
						data-testid="logs-action"
					/>
				</div>
				<div class="flex flex-col gap-2">
					<Label for="logs-entity-type">{m.admin_logs_entity_type()}</Label>
					<NativeSelect
						id="logs-entity-type"
						value={filter.entityType ?? ''}
						options={entityOptions}
						onchange={(e) =>
							apply({
								...filter,
								entityType: (e.currentTarget.value || null) as ModerationEntityType | null,
								page: 1
							})}
						data-testid="logs-entity-type"
					/>
				</div>
			</div>
			<form
				class="grid grid-cols-1 gap-3 sm:grid-cols-[1fr_1fr_auto] sm:items-start"
				onsubmit={search}
				novalidate
			>
				<div class="flex flex-col gap-2">
					<Label for="logs-admin-email">{m.admin_logs_admin_email()}</Label>
					<Input
						id="logs-admin-email"
						type="email"
						autocomplete="off"
						maxlength={ADMIN_EMAIL_MAX}
						bind:value={adminEmail}
						placeholder={m.admin_logs_email_placeholder()}
						aria-invalid={adminEmailInvalid || undefined}
						aria-describedby={adminEmailInvalid ? 'logs-admin-email-error' : undefined}
						data-testid="logs-admin-email"
					/>
					{#if adminEmailInvalid}
						<p id="logs-admin-email-error" class="text-body-sm text-destructive">
							{m.admin_v_email()}
						</p>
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
						<p id="logs-entity-id-error" class="text-body-sm text-destructive">
							{m.admin_v_uuid()}
						</p>
					{/if}
				</div>
				<Button type="submit" class="sm:mt-7" data-testid="logs-apply">
					{m.admin_filter_apply()}
				</Button>
			</form>
			{#if filter.adminId}
				<div
					class="flex flex-wrap items-center gap-2 text-body-md"
					data-testid="logs-admin-id-filter"
				>
					<span>{m.admin_logs_admin_id_filter()}</span>
					<Button
						variant="outline"
						size="sm"
						onclick={() => apply({ ...filter, adminId: '', page: 1 })}
					>
						{m.admin_logs_admin_id_clear()}
					</Button>
				</div>
			{/if}
		</div>

		<section
			class="flex min-w-0 flex-col gap-4"
			aria-label={m.admin_logs_title()}
			aria-busy={logs.isFetching}
		>
			{#if logs.isPending}
				<Loading variant="list" rows={6} />
			{:else if logs.isError}
				<ErrorState error={logs.error} retry={() => logs.refetch()} />
			{:else if pastEnd}
				<Empty title={m.admin_page_out_title()}>
					{#snippet illustration()}<EmptySearch />{/snippet}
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
					{#snippet illustration()}<EmptyInbox />{/snippet}
					{#snippet action()}
						{#if filtered}
							<Button variant="outline" onclick={reset}>{m.admin_filter_reset()}</Button>
						{/if}
					{/snippet}
				</Empty>
			{:else}
				<p class="text-body-md text-on-surface-variant" aria-live="polite">
					{m.admin_total({ count: logs.data.meta.total })}
				</p>
				<ul
					id="logs-list"
					tabindex="-1"
					class={[
						'flex flex-col divide-y divide-outline-variant rounded-shape-lg border border-outline-variant outline-none',
						logs.isPlaceholderData && 'opacity-60'
					]}
				>
					{#each items as l (l.id)}
						{@const href = entityHref(l.entity_type, l.entity_id)}
						{@const changes = logChanges(l.old_value, l.new_value)}
						<li class="flex min-w-0 flex-col gap-2 px-4 py-3" data-testid="log-entry">
							<div class="flex flex-wrap items-center gap-2">
								<Badge data-testid="log-action">{actionLabel(l.action)}</Badge>
								<span class="text-title-sm">{entityLabel(l.entity_type)}</span>
								{#if href}
									<a
										href={resolve(localized(href))}
										class="font-mono text-body-sm break-all text-primary hover:underline"
									>
										{l.entity_id}
									</a>
								{:else}
									<span class="font-mono text-body-sm break-all text-on-surface-variant"
										>{l.entity_id}</span
									>
								{/if}
								<span class="ml-auto text-body-sm text-on-surface-variant">
									{formatDateTime(l.created_at, locale)}
								</span>
							</div>
							{#if changes.length > 0}
								<ul class="flex flex-col gap-0.5 text-body-md" aria-label={m.admin_logs_changes()}>
									{#each changes as c (c.key)}
										<li class="break-words">
											<span class="text-on-surface-variant">{logFieldLabel(c.key)}:</span>
											<span class="font-medium">{logValueLabel(c.key, c.from, locale)}</span>
											<ArrowRightIcon class="inline size-3.5 align-[-0.125em]" aria-hidden="true" />
											<span class="sr-only">{m.admin_logs_to()}</span>
											<span class="font-medium">{logValueLabel(c.key, c.to, locale)}</span>
										</li>
									{/each}
								</ul>
							{/if}
							{#if l.note}
								<p class="text-body-md break-words whitespace-pre-line">
									<span class="text-on-surface-variant">{m.admin_logs_note()}:</span>
									{l.note}
								</p>
							{/if}
							<p class="text-body-sm break-all text-on-surface-variant" data-testid="log-actor">
								{l.actor_email
									? m.admin_logs_by_email({ email: l.actor_email })
									: m.admin_logs_by_unknown()}
							</p>
						</li>
					{/each}
				</ul>
				<Pager
					page={filter.page}
					total={logs.data.meta.total_pages}
					focusTarget="#logs-list"
					onchange={(p) => apply({ ...filter, page: p })}
				/>
			{/if}
		</section>
	{/if}
</div>
