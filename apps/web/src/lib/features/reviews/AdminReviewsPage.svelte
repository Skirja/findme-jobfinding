<script lang="ts">
	import { EmptyInbox, EmptySearch } from '#lib/components/illustrations/index.js';
	import { statusTone } from '#lib/design/status-tone.js';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { toast } from 'svelte-sonner';
	import { Empty, ErrorState, Forbidden, Loading } from '#lib/components/state/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import Pager from '#lib/components/patterns/Pager.svelte';
	import PageHeader from '#lib/components/shell/PageHeader.svelte';
	import { adminErrorMessage, isRoleRefused } from '#lib/features/admin/errors.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { formatDateTime } from '#lib/features/billing/format.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { ratingCategoryLabel, reviewStatusLabel } from './labels';
	import {
		adminReviewSearch,
		canApproveReview,
		canRejectReview,
		parseAdminReviewFilter,
		REVIEW_STATUSES
	} from './params';
	import { createAdminReviewsQuery, createReviewDecision } from './queries';
	import ReviewRejectDialog from './ReviewRejectDialog.svelte';
	import { RATING_KEYS } from './schemas';
	import StarRating from './StarRating.svelte';
	import type { AdminCompanyReview, AdminReviewFilter } from './types';

	/**
	 * The company review moderation queue (FR-1104, ADR-0032 §5, §7): status tabs, an optional
	 * company filter, approve and reject with a reason. The state lives in the URL query.
	 */
	const filter = $derived(parseAdminReviewFilter(page.url.searchParams));
	const reviews = createAdminReviewsQuery(() => filter);
	const decide = createReviewDecision();
	const items = $derived(reviews.data?.items ?? []);
	const locale = $derived(getLocale());
	let rejecting = $state<AdminCompanyReview | null>(null);
	let approving = $state<string | null>(null);
	// The last failed approval, shown on its row.
	let rowError = $state<{ id: string; message: string } | null>(null);
	const orgName = $derived(
		filter.organizationId
			? (items.find((r) => r.organization_id === filter.organizationId)?.organization_name ?? null)
			: null
	);

	const href = (f: AdminReviewFilter) =>
		resolve(localized('/admin/reviews' + adminReviewSearch(f)));

	function apply(f: AdminReviewFilter) {
		goto(href(f), { reset: f.page !== filter.page });
	}

	async function approve(r: AdminCompanyReview) {
		approving = r.id;
		rowError = null;
		try {
			await decide.mutateAsync({ kind: 'approve', id: r.id });
			toast.success(m.review_admin_approved());
		} catch (err) {
			rowError = { id: r.id, message: adminErrorMessage(err) };
		} finally {
			approving = null;
		}
	}

	// A page past the end (rows left the tab meanwhile, or a stale link) offers the last page.
	const pastEnd = $derived(
		!!reviews.data &&
			reviews.data.items.length === 0 &&
			reviews.data.meta.total > 0 &&
			filter.page > 1
	);
</script>

<svelte:head>
	<title>{m.review_admin_title()} | FINDME</title>
</svelte:head>

<div class="flex flex-col gap-6">
	<PageHeader title={m.review_admin_title()} description={m.review_admin_subtitle()} />

	{#if reviews.isError && isRoleRefused(reviews.error)}
		<Forbidden />
	{:else}
		<div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
			<nav aria-label={m.review_admin_tabs()} class="-mx-4 overflow-x-auto px-4 sm:mx-0 sm:px-0">
				<ul class="flex min-w-max gap-1 rounded-lg bg-muted p-1">
					{#each REVIEW_STATUSES as s (s)}
						{@const active = s === filter.status}
						<li>
							<a
								href={href({ ...filter, status: s, page: 1 })}
								aria-current={active ? 'page' : undefined}
								data-testid="review-tab-{s}"
								class={[
									'inline-flex h-8 items-center rounded-md px-3 text-sm font-medium whitespace-nowrap max-sm:min-h-11',
									active
										? 'bg-background text-foreground shadow-sm'
										: 'text-muted-foreground hover:text-foreground'
								]}
							>
								{reviewStatusLabel(s)}
							</a>
						</li>
					{/each}
				</ul>
			</nav>
			{#if filter.organizationId}
				<div class="flex flex-wrap items-center gap-2 text-sm" data-testid="reviews-org-filter">
					<span>{m.admin_jobs_org_filter({ name: orgName ?? filter.organizationId })}</span>
					<Button
						variant="outline"
						size="sm"
						onclick={() => apply({ ...filter, organizationId: '', page: 1 })}
					>
						{m.admin_jobs_org_clear()}
					</Button>
				</div>
			{/if}
		</div>

		<section class="flex min-w-0 flex-col gap-4" aria-live="polite" aria-busy={reviews.isFetching}>
			{#if reviews.isPending}
				<Loading variant="list" rows={6} />
			{:else if reviews.isError}
				<ErrorState error={reviews.error} retry={() => reviews.refetch()} />
			{:else if pastEnd}
				<Empty title={m.admin_page_out_title()}>
					{#snippet illustration()}<EmptySearch />{/snippet}
					{#snippet action()}
						<Button
							variant="outline"
							onclick={() =>
								apply({ ...filter, page: Math.max(reviews.data?.meta.total_pages ?? 1, 1) })}
						>
							{m.admin_page_out_action()}
						</Button>
					{/snippet}
				</Empty>
			{:else if items.length === 0}
				<Empty
					title={m.review_admin_empty_title({ status: reviewStatusLabel(filter.status) })}
					description={filter.organizationId ? m.admin_empty_filtered() : undefined}
				>
					{#snippet illustration()}<EmptyInbox />{/snippet}
				</Empty>
			{:else}
				<p class="text-sm text-muted-foreground">
					{m.admin_total({ count: reviews.data.meta.total })}
				</p>
				<ul
					id="reviews-list"
					class={['flex flex-col gap-3', reviews.isPlaceholderData && 'opacity-60']}
				>
					{#each items as r (r.id)}
						<li
							class="flex min-w-0 flex-col gap-3 rounded-xl border p-4"
							data-testid="admin-review-row"
						>
							<div class="flex flex-col gap-1">
								<div class="flex flex-wrap items-center gap-2">
									<StarRating value={r.rating_overall} />
									{#if r.title}
										<h2 class="font-semibold break-words">{r.title}</h2>
									{/if}
									<Badge variant={statusTone('review', r.status)} data-testid="review-status">
										{reviewStatusLabel(r.status)}
									</Badge>
								</div>
								<p class="flex flex-wrap gap-x-3 gap-y-1 text-sm">
									<a
										href={href({ ...filter, organizationId: r.organization_id, page: 1 })}
										class="text-primary hover:underline"
										data-testid="review-org-filter-link"
									>
										{r.organization_name}
									</a>
									<a
										href={resolve(localized(`/organizations/${r.organization_slug}/reviews`))}
										class="text-muted-foreground hover:text-foreground hover:underline"
										data-testid="review-public-link"
									>
										{m.review_admin_public_page()}
									</a>
									<a
										href={resolve(localized(`/admin/users/${r.user_id}`))}
										class="text-muted-foreground hover:text-foreground hover:underline"
										data-testid="review-author-link"
									>
										{m.review_admin_author()}
									</a>
								</p>
								<p class="text-xs text-muted-foreground">
									{m.admin_job_created({ date: formatDateTime(r.created_at, locale) })}
									{#if r.moderated_at}
										· {m.admin_job_moderated({ date: formatDateTime(r.moderated_at, locale) })}
									{/if}
								</p>
							</div>
							<p class="text-sm break-words whitespace-pre-line" data-testid="admin-review-body">
								{r.body}
							</p>
							<dl class="flex flex-wrap gap-x-6 gap-y-2 text-sm">
								{#each RATING_KEYS as key (key)}
									<div class="flex items-center gap-2">
										<dt class="text-muted-foreground">{ratingCategoryLabel(key)}</dt>
										<dd><StarRating value={r[key]} /></dd>
									</div>
								{/each}
							</dl>
							{#if rowError?.id === r.id}
								<FormAlert message={rowError.message} />
							{/if}
							{#if canApproveReview(r.status) || canRejectReview(r.status)}
								<div class="flex flex-wrap justify-end gap-2">
									{#if canRejectReview(r.status)}
										<Button
											variant="outline"
											onclick={() => (rejecting = r)}
											data-testid="review-reject"
										>
											{m.review_admin_reject()}
										</Button>
									{/if}
									{#if canApproveReview(r.status)}
										<Button
											disabled={approving !== null}
											onclick={() => approve(r)}
											data-testid="review-approve"
										>
											{approving === r.id ? m.admin_job_approving() : m.review_admin_approve()}
										</Button>
									{/if}
								</div>
							{/if}
						</li>
					{/each}
				</ul>
				<Pager
					page={filter.page}
					total={reviews.data.meta.total_pages}
					label={m.admin_pages()}
					focusTarget="#reviews-list"
					onchange={(p) => apply({ ...filter, page: p })}
				/>
			{/if}
		</section>
	{/if}
</div>

<ReviewRejectDialog bind:review={rejecting} />
