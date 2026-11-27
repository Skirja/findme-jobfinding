<script lang="ts">
	import ArrowLeftIcon from '@lucide/svelte/icons/arrow-left';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page as appPage } from '$app/state';
	import { isApiError } from '#lib/api/index.js';
	import { Pager } from '#lib/components/patterns/index.js';
	import Meta from '#lib/components/seo/Meta.svelte';
	import { EmptySearch, NotFound } from '#lib/components/illustrations/index.js';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import { createPublicOrganizationQuery } from '#lib/features/organization/queries.js';
	import { localized, type LocalizedPath } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { session } from '#lib/session.svelte.js';
	import { reviewerView } from './errors';
	import { reviewsPath } from './params';
	import { createOrganizationReviewsQuery } from './queries';
	import RatingSummary from './RatingSummary.svelte';
	import ReviewCard from './ReviewCard.svelte';
	import ReviewForm from './ReviewForm.svelte';

	/**
	 * The reviews of a company (FR-1101..FR-1103, ADR-0032 §7): the rating summary, the
	 * approved reviews with numbered pages in the URL (the shared Pager, public-09), and the
	 * review form for a seeker. A campus or unknown organization is not found, with a way on
	 * to the job search (public-17).
	 */
	let { slug, page }: { slug: string; page: number } = $props();

	const org = createPublicOrganizationQuery(() => slug);
	const company = $derived(org.data?.type === 'company' ? org.data : null);
	const reviews = createOrganizationReviewsQuery(
		() => company?.id ?? null,
		() => page
	);
	const notFound = $derived(
		(org.isError &&
			isApiError(org.error) &&
			(org.error.code === 'NOT_FOUND' || org.error.code === 'VALIDATION_FAILED')) ||
			(!!org.data && org.data.type !== 'company') ||
			(reviews.isError && isApiError(reviews.error) && reviews.error.status === 404)
	);
	const view = $derived(reviewerView({ status: session.status, role: session.role }));
	const meta = $derived(reviews.data?.meta);
	const profileHref = $derived(resolve(localized(`/organizations/${slug}`)));
	const loginHref = $derived(
		`${localized('/login')}?next=${encodeURIComponent(appPage.url.pathname + appPage.url.search)}` as LocalizedPath
	);
	const href = (p: number) => resolve(localized(reviewsPath(slug, p)));

	// A page past the end (a stale link, or reviews hidden since) has reviews on earlier pages.
	const pastEnd = $derived(
		!!reviews.data && reviews.data.reviews.length === 0 && reviews.data.summary.count > 0
	);
</script>

{#if company}
	<Meta
		title={m.review_meta_title({ name: company.name })}
		description={m.review_meta_description({ name: company.name })}
		path={reviewsPath(slug, page)}
	/>
{/if}

<svelte:head>
	{#if !company}
		<title>{notFound ? `${m.review_not_found_title()} · FINDME` : 'FINDME'}</title>
	{/if}
	{#if notFound}
		<meta name="robots" content="noindex" />
	{/if}
</svelte:head>

<div class="mx-auto flex w-full max-w-4xl flex-col gap-6">
	{#if org.isPending}
		<Loading variant="detail" rows={6} />
	{:else if notFound}
		<div data-testid="reviews-not-found">
			<Empty
				headingLevel={1}
				title={m.review_not_found_title()}
				description={m.review_not_found_body()}
			>
				{#snippet illustration()}<NotFound />{/snippet}
				{#snippet action()}
					<a href={resolve(localized('/jobs'))} class={buttonVariants({ variant: 'outline' })}>
						{m.error_page_search_jobs()}
					</a>
				{/snippet}
			</Empty>
		</div>
	{:else if org.isError}
		<ErrorState error={org.error} retry={() => org.refetch()} />
	{:else if company}
		<header class="flex flex-col gap-2">
			<a
				href={profileHref}
				class="inline-flex items-center gap-1 self-start text-sm text-muted-foreground hover:text-foreground"
				data-testid="reviews-back"
			>
				<ArrowLeftIcon class="size-4" aria-hidden="true" />
				{m.review_back({ name: company.name })}
			</a>
			<h1 class="text-3xl font-extrabold tracking-tight break-words">
				{m.review_title({ name: company.name })}
			</h1>
		</header>

		{#if reviews.isPending}
			<Loading variant="list" rows={6} />
		{:else if reviews.isError && !reviews.data}
			<ErrorState error={reviews.error} retry={() => reviews.refetch()} />
		{:else if reviews.data}
			<RatingSummary summary={reviews.data.summary} />

			{#if view === 'form'}
				{#key company.id}
					<ReviewForm organizationId={company.id} />
				{/key}
			{:else if view === 'sign_in'}
				<div
					class="flex flex-col items-start gap-3 rounded-xl border p-4 sm:flex-row sm:items-center sm:justify-between"
					data-testid="review-sign-in"
				>
					<p class="text-sm text-muted-foreground">{m.review_sign_in_body()}</p>
					<a href={resolve(loginHref)} class={buttonVariants({ variant: 'outline' })}>
						{m.review_sign_in()}
					</a>
				</div>
			{/if}

			<section
				class="flex min-w-0 flex-col gap-4"
				aria-labelledby="review-list-title"
				aria-busy={reviews.isFetching}
			>
				<h2 id="review-list-title" class="text-lg font-semibold">{m.review_list_title()}</h2>
				{#if pastEnd}
					<Empty title={m.review_page_out_title()}>
						{#snippet illustration()}<EmptySearch />{/snippet}
						{#snippet action()}
							<a href={href(1)} class={buttonVariants({ variant: 'outline' })}>
								{m.blog_first_page()}
							</a>
						{/snippet}
					</Empty>
				{:else if reviews.data.reviews.length === 0}
					<Empty title={m.review_empty_title()} description={m.review_empty_body()} />
				{:else}
					<ul
						class={['flex flex-col gap-3', reviews.isPlaceholderData && 'opacity-60']}
						data-testid="review-list"
					>
						{#each reviews.data.reviews as review (review.id)}
							<li><ReviewCard {review} /></li>
						{/each}
					</ul>
				{/if}
				{#if meta && !pastEnd}
					<Pager
						{page}
						total={meta.total_pages}
						label={m.review_pages()}
						focusTarget="#review-list-title"
						{href}
						onchange={(p) => goto(href(p), { reset: false })}
					/>
				{/if}
			</section>
		{/if}
	{/if}
</div>
