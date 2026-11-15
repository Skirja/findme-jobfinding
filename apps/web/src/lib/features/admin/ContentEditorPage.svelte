<script lang="ts">
	import ArrowLeftIcon from '@lucide/svelte/icons/arrow-left';
	import { resolve } from '$app/paths';
	import { Empty, ErrorState, Forbidden, Loading } from '#lib/components/state/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import ContentEditor from './ContentEditor.svelte';
	import { isNotFound, isRoleRefused } from './errors';
	import { isUuid } from './params';
	import { createContentQuery } from './queries';

	/** The CMS editor page (FR-720): a new item when `contentId` is null, else the item. */
	let { contentId }: { contentId: string | null } = $props();

	const item = createContentQuery(() => contentId ?? '');
	const malformed = $derived(contentId !== null && !isUuid(contentId));
	const title = $derived(
		contentId === null ? m.admin_cms_new() : (item.data?.title ?? m.admin_cms_edit())
	);
</script>

<svelte:head>
	<title>{title} | FINDME</title>
</svelte:head>

<div class="flex flex-col gap-6">
	<div class="flex flex-col gap-2">
		<a
			href={resolve(localized('/admin/cms'))}
			class="inline-flex items-center gap-1 text-sm text-muted-foreground hover:text-foreground"
		>
			<ArrowLeftIcon class="size-4" aria-hidden="true" />
			{m.admin_cms_back()}
		</a>
		<h1 class="text-3xl font-extrabold tracking-tight break-words">{title}</h1>
	</div>

	{#if contentId === null}
		<ContentEditor content={null} />
	{:else if malformed || (item.isError && isNotFound(item.error))}
		<Empty title={m.admin_cms_not_found()}>
			{#snippet action()}
				<a href={resolve(localized('/admin/cms'))} class={buttonVariants({ variant: 'outline' })}>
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
