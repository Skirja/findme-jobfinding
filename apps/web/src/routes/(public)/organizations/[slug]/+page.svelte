<script lang="ts">
	import StarIcon from '@lucide/svelte/icons/star';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { isApiError } from '#lib/api/index.js';
	import { NotFound } from '#lib/components/illustrations/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import Meta from '#lib/components/seo/Meta.svelte';
	import { organizationJsonLd } from '#lib/features/organization/jsonld.js';
	import PublicOrganizationView from '#lib/features/organization/PublicOrganizationView.svelte';
	import { createPublicOrganizationQuery } from '#lib/features/organization/queries.js';
	import ReportButton from '#lib/features/report/ReportButton.svelte';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { localizeHref } from '#lib/paraglide/runtime.js';

	// Public SPA page (FR-225, TDD §6.5): SEO tags and JSON-LD are set client-side.
	const slug = $derived(page.params.slug ?? '');
	const org = createPublicOrganizationQuery(() => slug);
	const path = $derived(`/organizations/${slug}`);
	const notFound = $derived(
		org.isError &&
			isApiError(org.error) &&
			(org.error.code === 'NOT_FOUND' || org.error.code === 'VALIDATION_FAILED')
	);

	// The JSON-LD script is created with textContent (never parsed as HTML) and removed on leave.
	$effect(() => {
		const o = org.data;
		if (!o) return;
		const script = document.createElement('script');
		script.type = 'application/ld+json';
		script.textContent = organizationJsonLd(o, new URL(localizeHref(path), page.url.origin).href);
		document.head.append(script);
		return () => script.remove();
	});
</script>

{#if org.data}
	<Meta
		title={`${org.data.name} | FINDME`}
		description={org.data.description?.slice(0, 160) ||
			m.org_public_meta_description({ name: org.data.name })}
		{path}
	/>
{/if}

<svelte:head>
	{#if !org.data}
		<title>FINDME</title>
	{/if}
	{#if notFound}
		<meta name="robots" content="noindex" />
	{/if}
</svelte:head>

<!-- Company reviews (FR-1102, ADR-0032 §7) exist for companies only; public-20 puts the link
     next to the name instead of beside "Report". -->
{#snippet reviewsLink()}
	<a
		href={resolve(localized(`/organizations/${slug}/reviews`))}
		class={buttonVariants({ variant: 'tonal', size: 'sm' })}
		data-testid="org-reviews-link"
	>
		<StarIcon aria-hidden="true" />
		{m.review_link()}
	</a>
{/snippet}

<div class="flex flex-col gap-6">
	{#if org.isPending}
		<Loading variant="detail" rows={6} />
	{:else if notFound}
		<!-- public-17: the dead end offers the job search. -->
		<Empty
			headingLevel={1}
			title={m.org_public_not_found_title()}
			description={m.org_public_not_found_body()}
		>
			{#snippet illustration()}
				<NotFound />
			{/snippet}
			{#snippet action()}
				<a href={resolve(localized('/jobs'))} class={buttonVariants()}>{m.apps_find_jobs()}</a>
			{/snippet}
		</Empty>
	{:else if org.isError}
		<ErrorState error={org.error} retry={() => org.refetch()} />
	{:else if org.data}
		<PublicOrganizationView
			org={org.data}
			actions={org.data.type === 'company' ? reviewsLink : undefined}
		/>
		<div class="mx-auto flex w-full max-w-4xl justify-end">
			<ReportButton target={{ type: 'organization', id: org.data.id }} />
		</div>
	{/if}
</div>
