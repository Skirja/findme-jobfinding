<script lang="ts">
	import ArrowLeftIcon from '@lucide/svelte/icons/arrow-left';
	import HouseIcon from '@lucide/svelte/icons/house';
	import SearchIcon from '@lucide/svelte/icons/search';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import NotFound from '#lib/components/illustrations/NotFound.svelte';
	import ServerError from '#lib/components/illustrations/ServerError.svelte';
	import { Empty, Forbidden } from '#lib/components/state/index.js';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';

	// The 404 and 500 pages are whole pages (TC-UX-307, design doc §B.15): one h1, a decorative
	// illustration and ways out (home, job search, the previous page). A 500 also offers retry.
	const notFound = $derived(page.status === 404);
	const title = $derived(
		page.status === 403
			? m.state_forbidden_title()
			: notFound
				? m.state_not_found_title()
				: m.state_error_title()
	);

	/** Back to the previous page; a page opened directly has none, so it goes home instead. */
	function back() {
		if (history.length > 1) history.back();
		else location.assign(resolve(localized('/')));
	}
</script>

<svelte:head>
	<title>{title} | FINDME</title>
	<meta name="robots" content="noindex" />
</svelte:head>

{#if page.status === 403}
	<Forbidden asPageHeading />
{:else}
	<div class="mx-auto w-full max-w-2xl py-6 sm:py-12">
		<Empty
			{title}
			description={notFound ? m.state_not_found_body() : m.state_error_server()}
			headingLevel={1}
		>
			{#snippet illustration()}
				{#if notFound}
					<NotFound data-illustration class="w-48 sm:w-56" />
				{:else}
					<ServerError data-illustration class="w-48 sm:w-56" />
				{/if}
			{/snippet}
			{#snippet action()}
				<nav
					aria-label={m.error_page_actions()}
					class="mt-2 flex w-full flex-col gap-2 sm:w-auto sm:flex-row sm:flex-wrap sm:justify-center"
				>
					{#if !notFound}
						<Button onclick={() => location.reload()}>
							{m.state_error_retry()}
						</Button>
					{/if}
					<a
						href={resolve(localized('/'))}
						class={buttonVariants({ variant: notFound ? 'default' : 'outline' })}
					>
						<HouseIcon aria-hidden="true" />
						{m.error_page_home()}
					</a>
					<a href={resolve(localized('/jobs'))} class={buttonVariants({ variant: 'outline' })}>
						<SearchIcon aria-hidden="true" />
						{m.error_page_search_jobs()}
					</a>
					<Button variant="ghost" onclick={back}>
						<ArrowLeftIcon aria-hidden="true" />
						{m.error_page_back()}
					</Button>
				</nav>
			{/snippet}
		</Empty>
	</div>
{/if}
