<script lang="ts">
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { Empty, ErrorState, Forbidden } from '#lib/components/state/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
</script>

<svelte:head>
	<title>
		{page.status === 403
			? m.state_forbidden_title()
			: page.status === 404
				? m.state_not_found_title()
				: m.state_error_title()} | FINDME
	</title>
	<meta name="robots" content="noindex" />
</svelte:head>

{#if page.status === 403}
	<Forbidden asPageHeading />
{:else if page.status === 404}
	<Empty title={m.state_not_found_title()} description={m.state_not_found_body()} headingLevel={1}>
		{#snippet action()}
			<a href={resolve(localized('/'))} class={buttonVariants({ variant: 'outline' })}>
				{m.state_forbidden_home()}
			</a>
		{/snippet}
	</Empty>
{:else}
	<ErrorState headingLevel={1} retry={() => location.reload()} />
{/if}
