<script lang="ts">
	import { EmptyInbox } from '#lib/components/illustrations/index.js';
	import PlusIcon from '@lucide/svelte/icons/plus';
	import { toast } from 'svelte-sonner';
	import { Empty, ErrorState, Forbidden, Loading } from '#lib/components/state/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { formatIDR } from '#lib/features/billing/format.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import PageHeader from '#lib/components/shell/PageHeader.svelte';
	import BillingNav from './BillingNav.svelte';
	import { adminErrorMessage, isRoleRefused } from './errors';
	import { deletePlanOutcome, isProtectedPlan } from './params';
	import PlanFormDialog from './PlanFormDialog.svelte';
	import { createAdminPlansQuery, createPlanDelete } from './queries';
	import type { AdminPlan } from './types';

	/**
	 * The plan editor (FR-719): every plan, offered or not, with create, edit and delete. A
	 * plan with pending, active or suspended subscriptions cannot be deleted (`PLAN_IN_USE`);
	 * one with only past subscriptions is deactivated instead of deleted.
	 */
	const plans = createAdminPlansQuery();
	const remove = createPlanDelete();
	const locale = $derived(getLocale());

	let formOpen = $state(false);
	let editing = $state<AdminPlan | null>(null);
	let editor = $state<ReturnType<typeof PlanFormDialog> | null>(null);
	let deleting = $state<AdminPlan | null>(null);
	let deleteError = $state<string | null>(null);

	function openForm(p: AdminPlan | null) {
		editing = p;
		editor?.start(p);
		formOpen = true;
	}

	async function confirmDelete() {
		const p = deleting;
		if (!p) return;
		deleteError = null;
		try {
			const res = await remove.mutateAsync(p.id);
			toast.success(
				deletePlanOutcome(res) === 'deleted'
					? m.admin_plan_deleted({ name: p.name })
					: m.admin_plan_deactivated({ name: p.name })
			);
			deleting = null;
		} catch (err) {
			deleteError = adminErrorMessage(err);
		}
	}
</script>

<svelte:head>
	<title>{m.admin_plans_title()} | FINDME</title>
</svelte:head>

<div class="flex flex-col gap-6">
	<PageHeader title={m.admin_billing_title()} description={m.admin_plans_subtitle()}>
		{#snippet actions()}
			{#if plans.isSuccess}
				<Button onclick={() => openForm(null)} data-testid="plan-new">
					<PlusIcon aria-hidden="true" />
					{m.admin_plan_new()}
				</Button>
			{/if}
		{/snippet}
	</PageHeader>
	<BillingNav />

	{#if plans.isPending}
		<Loading variant="card" rows={4} />
	{:else if plans.isError && isRoleRefused(plans.error)}
		<Forbidden />
	{:else if plans.isError}
		<ErrorState error={plans.error} retry={() => plans.refetch()} />
	{:else if plans.data.length === 0}
		<Empty title={m.admin_plans_empty()}>
			{#snippet illustration()}<EmptyInbox />{/snippet}
		</Empty>
	{:else}
		<ul class="grid grid-cols-1 gap-4 md:grid-cols-2" aria-busy={plans.isFetching}>
			{#each plans.data as p (p.id)}
				{@const locked = isProtectedPlan(p)}
				<li class="flex flex-col gap-3 rounded-xl border p-4" data-testid="admin-plan-row">
					<div class="flex flex-wrap items-center gap-2">
						<h2 class="font-semibold break-words">{p.name}</h2>
						<span class="font-mono text-xs text-muted-foreground">{p.slug}</span>
						<Badge variant={p.is_active ? 'success' : 'neutral'} data-testid="plan-active">
							{p.is_active ? m.admin_plan_active() : m.admin_plan_inactive()}
						</Badge>
					</div>
					<p class="text-2xl font-bold tabular-nums">{formatIDR(p.price_idr, locale)}</p>
					<p class="text-sm text-muted-foreground">
						<!-- post_limit 0 is the campus partnership's unlimited posting (ERD §8.1). -->
						{p.post_limit === 0
							? m.admin_plan_posts_unlimited({ days: p.duration_days })
							: m.billing_feature_posts({ count: p.post_limit, days: p.duration_days })} ·
						{m.admin_plan_active_subs({ count: p.active_subscriptions })}
					</p>
					{#if p.features.length > 0}
						<ul class="list-disc pl-5 text-sm">
							{#each p.features as f, i (i)}
								<li class="break-words">{f}</li>
							{/each}
						</ul>
					{/if}
					{#if locked}
						<p class="text-xs text-muted-foreground">{m.admin_plan_protected()}</p>
					{:else}
						<div class="mt-auto flex flex-wrap justify-end gap-2">
							<Button
								variant="outline"
								onclick={() => {
									deleteError = null;
									deleting = p;
								}}
								data-testid="plan-delete"
							>
								{m.admin_plan_delete()}
							</Button>
							<Button onclick={() => openForm(p)} data-testid="plan-edit">
								{m.admin_plan_edit()}
							</Button>
						</div>
					{/if}
				</li>
			{/each}
		</ul>
	{/if}
</div>

<PlanFormDialog bind:this={editor} bind:open={formOpen} plan={editing} />

<Dialog.Root
	open={deleting !== null}
	onOpenChange={(o) => {
		if (!o) deleting = null;
	}}
>
	<Dialog.Content data-testid="plan-delete-dialog">
		<Dialog.Header>
			<Dialog.Title>{m.admin_plan_delete_title({ name: deleting?.name ?? '' })}</Dialog.Title>
			<Dialog.Description>{m.admin_plan_delete_body()}</Dialog.Description>
		</Dialog.Header>
		<FormAlert message={deleteError} />
		<div class="flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
			<Button variant="outline" onclick={() => (deleting = null)}>{m.admin_cancel()}</Button>
			<Button
				variant="destructive"
				disabled={remove.isPending}
				onclick={confirmDelete}
				data-testid="plan-delete-confirm"
			>
				{remove.isPending ? m.common_deleting() : m.admin_plan_delete()}
			</Button>
		</div>
	</Dialog.Content>
</Dialog.Root>
