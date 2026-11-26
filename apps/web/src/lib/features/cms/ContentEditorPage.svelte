<script lang="ts">
	import { resolve } from '$app/paths';
	import PageHeader from '#lib/components/shell/PageHeader.svelte';
	import { Empty, ErrorState, Forbidden, Loading } from '#lib/components/state/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import { isNotFound, isRoleRefused } from '#lib/features/admin/errors.js';
	import { isUuid } from '#lib/features/admin/params.js';
	import { createContentQuery } from '#lib/features/admin/queries.js';
	import { backHref } from '#lib/url-state.svelte.js';
	import { m } from '#lib/paraglide/messages.js';
	import ContentEditor from './ContentEditor.svelte';

	/** The CMS editor page (FR-720): a new item when `contentId` is null, else the item. */
	let { contentId }: { contentId: string | null } = $props();

	const item = createContentQuery(() => contentId ?? '');
	const malformed = $derived(contentId !== null && !isUuid(contentId));
	const title = $derived(
		contentId === null ? m.admin_cms_new() : (item.data?.title ?? m.admin_cms_edit())
	);
	// Back to the content list with the filters it had (campus-admin-11).
	const listHref = backHref('/admin/cms');
	const back = { href: listHref, label: m.admin_cms_back() };
</script>

<svelte:head>
	<title>{title} | FINDME</title>
</svelte:head>

<div class="flex flex-col">
	<PageHeader {title} {back} />

	{#if contentId === null}
		<ContentEditor content={null} />
	{:else if malformed || (item.isError && isNotFound(item.error))}
		<Empty title={m.admin_cms_not_found()}>
			{#snippet action()}
				<a href={resolve(listHref)} class={buttonVariants({ variant: 'outline' })}>
					{m.admin_cms_back()}
				</a>
			{/snippet}
		</Empty>
	{:else if item.isPending}
		<Loading rows={8} />
	{:else if item.isError && isRoleRefused(item.error)}
		<Forbidden />
	{:else if item.isError}
		<ErrorState error={item.error} retry={() => item.refetch()} />
	{:else}
		<ContentEditor content={item.data} />
	{/if}
</div>
