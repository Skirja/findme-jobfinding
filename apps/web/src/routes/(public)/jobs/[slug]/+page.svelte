<script lang="ts">
	import ArrowLeftIcon from '@lucide/svelte/icons/arrow-left';
	import { useQueryClient } from '@tanstack/svelte-query';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { isApiError } from '#lib/api/index.js';
	import { NotFound } from '#lib/components/illustrations/index.js';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import Meta from '#lib/components/seo/Meta.svelte';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import { typeAndLevel } from '#lib/features/jobs-manage/labels.js';
	import JobDetailView from '#lib/features/job-search/JobDetailView.svelte';
	import OrgLogo from '#lib/features/job-search/OrgLogo.svelte';
	import { jobPostingJsonLd } from '#lib/features/job-search/jsonld.js';
	import { createPublicJobQuery, searchKeys } from '#lib/features/job-search/queries.js';
	import type { JobListItem, SearchPage } from '#lib/features/job-search/types.js';
	import { landingKeys } from '#lib/features/landing/queries.js';
	import ReportButton from '#lib/features/report/ReportButton.svelte';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { localizeHref } from '#lib/paraglide/runtime.js';
	import { backHref } from '#lib/url-state.svelte.js';

	// Public SPA page (FR-315, FR-319, FR-320): the canonical URL, Open Graph tags and the
	// JobPosting JSON-LD are set client-side (TDD §6.5).
	const slug = $derived(page.params.slug ?? '');
	const job = createPublicJobQuery(() => slug);
	const queryClient = useQueryClient();
	const path = $derived(`/jobs/${slug}`);
	const url = $derived(new URL(localizeHref(path), page.url.origin).href);
	// public-25: back to the search the visitor came from, with its filters (U2 backHref).
	const back = $derived(resolve(backHref('/jobs')));
	const notFound = $derived(
		job.isError &&
			isApiError(job.error) &&
			(job.error.code === 'NOT_FOUND' || job.error.code === 'VALIDATION_FAILED')
	);

	/**
	 * The list item of this job when the visitor came from /jobs or from the landing carousel
	 * (both are in the query cache): its title, organization and type show at once while the
	 * detail loads, so the largest text paints without waiting for the API (NFR-107, design
	 * doc §C U3).
	 */
	const preview = $derived.by((): JobListItem | null => {
		if (job.data) return null;
		const pages = queryClient.getQueriesData<SearchPage>({ queryKey: [...searchKeys.all, 'list'] });
		for (const [, result] of pages) {
			const hit = result?.items.find((item) => item.slug === slug);
			if (hit) return hit;
		}
		const featured = queryClient.getQueryData<JobListItem[]>(landingKeys.featured);
		return featured?.find((item) => item.slug === slug) ?? null;
	});

	const jsonLd = $derived.by(() => {
		const j = job.data;
		if (!j) return null;
		const orgUrl = new URL(localizeHref(`/organizations/${j.organization.slug}`), page.url.origin);
		return jobPostingJsonLd(j, url, orgUrl.href);
	});

	// The JSON-LD script is created with textContent (never parsed as HTML) and removed on leave.
	$effect(() => {
		if (!jsonLd) return;
		const script = document.createElement('script');
		script.type = 'application/ld+json';
		script.textContent = jsonLd;
		document.head.append(script);
		return () => script.remove();
	});
</script>

{#if job.data}
	<Meta
		title={`${job.data.title} · ${job.data.organization.name} | FINDME`}
		description={job.data.description.replace(/\s+/g, ' ').slice(0, 160)}
		{path}
	/>
{/if}

<svelte:head>
	{#if !job.data}
		<title>{preview ? `${preview.title} · ${preview.organization.name} | FINDME` : 'FINDME'}</title>
	{/if}
	{#if notFound || (job.data && job.data.status !== 'active')}
		<meta name="robots" content="noindex" />
	{/if}
</svelte:head>

{#if !notFound}
	<div class="mx-auto mb-4 w-full max-w-6xl">
		<a
			href={back}
			class="state-layer -ml-3 inline-flex min-h-10 w-fit items-center gap-2 rounded-shape-full px-3 text-label-lg text-primary max-sm:min-h-11"
			data-testid="job-back"
		>
			<ArrowLeftIcon class="size-[18px]" aria-hidden="true" />
			{m.search_back_to_search()}
		</a>
	</div>
{/if}

{#if job.isPending}
	{#if preview}
		<div class="mx-auto grid w-full max-w-6xl gap-6 lg:grid-cols-[1fr_20rem]" aria-busy="true">
			<div class="flex min-w-0 flex-col gap-6">
				<header class="flex flex-col gap-4">
					<div class="flex flex-wrap items-center gap-2">
						{#if preview.is_sponsored}
							<Badge variant="tertiary">{m.search_badge_sponsored()}</Badge>
						{:else if preview.is_featured}
							<Badge variant="primary">{m.search_badge_featured()}</Badge>
						{/if}
						<Badge variant="outline">
							{typeAndLevel(preview.employment_type, preview.experience_level)}
						</Badge>
					</div>
					<h1 class="text-3xl font-extrabold tracking-tight break-words">{preview.title}</h1>
					<div class="flex w-fit items-center gap-3">
						<OrgLogo
							url={preview.organization.logo_url}
							name={preview.organization.name}
							decorative
						/>
						<span class="font-medium">{preview.organization.name}</span>
					</div>
				</header>
				<Loading variant="lines" rows={8} />
			</div>
		</div>
	{:else}
		<Loading variant="detail" rows={8} />
	{/if}
{:else if notFound}
	<Empty
		headingLevel={1}
		title={m.search_not_found_title()}
		description={m.search_not_found_body()}
	>
		{#snippet illustration()}
			<NotFound />
		{/snippet}
		{#snippet action()}
			<a href={resolve(localized('/jobs'))} class={buttonVariants()}>{m.apps_find_jobs()}</a>
		{/snippet}
	</Empty>
{:else if job.isError}
	<ErrorState error={job.error} retry={() => job.refetch()} />
{:else if job.data}
	<JobDetailView job={job.data} {url} />
	<div class="mx-auto mt-4 flex w-full max-w-6xl justify-end">
		<ReportButton
			target={{ type: 'job', id: job.data.id, organizationId: job.data.organization.id }}
		/>
	</div>
{/if}
