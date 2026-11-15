<script lang="ts">
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { isApiError } from '#lib/api/index.js';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import Meta from '#lib/components/seo/Meta.svelte';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import JobDetailView from '#lib/features/job-search/JobDetailView.svelte';
	import { jobPostingJsonLd } from '#lib/features/job-search/jsonld.js';
	import { createPublicJobQuery } from '#lib/features/job-search/queries.js';
	import ReportButton from '#lib/features/report/ReportButton.svelte';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { localizeHref } from '#lib/paraglide/runtime.js';

	// Public SPA page (FR-315, FR-319, FR-320): the canonical URL, Open Graph tags and the
	// JobPosting JSON-LD are set client-side (TDD §6.5).
	const slug = $derived(page.params.slug ?? '');
	const job = createPublicJobQuery(() => slug);
	const path = $derived(`/jobs/${slug}`);
	const url = $derived(new URL(localizeHref(path), page.url.origin).href);
	const notFound = $derived(
		job.isError &&
			isApiError(job.error) &&
			(job.error.code === 'NOT_FOUND' || job.error.code === 'VALIDATION_FAILED')
	);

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
		<title>FINDME</title>
	{/if}
	{#if notFound || (job.data && job.data.status !== 'active')}
		<meta name="robots" content="noindex" />
	{/if}
</svelte:head>

{#if job.isPending}
	<Loading rows={8} />
{:else if notFound}
	<Empty title={m.search_not_found_title()} description={m.search_not_found_body()}>
		{#snippet action()}
			<a href={resolve(localized('/jobs'))} class={buttonVariants({ variant: 'outline' })}>
				{m.search_back_to_search()}
			</a>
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
