<script lang="ts">
	import { resolve } from '$app/paths';
	import { isApiError } from '#lib/api/errors.js';
	import { EmptyApplications } from '#lib/components/illustrations/index.js';
	import PageHeader from '#lib/components/shell/PageHeader.svelte';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import OrgLogo from '#lib/features/job-search/OrgLogo.svelte';
	import { formatLocalDate } from '#lib/features/jobs-manage/labels.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { backHref } from '#lib/url-state.svelte.js';
	import ApplicationBody from './ApplicationBody.svelte';
	import { createMyApplicationQuery } from './queries';
	import ResumeButton from './ResumeButton.svelte';
	import StatusBadge from './StatusBadge.svelte';

	/**
	 * One of the seeker's applications (FR-335): status timeline with what comes next, cover
	 * letter and resume. The back link returns to the list with the tab, sort and page it was
	 * left on (`backHref`, TC-UX-404).
	 */
	let { applicationId }: { applicationId: string } = $props();

	const app = createMyApplicationQuery(() => applicationId);
	const locale = getLocale();
	const back = { href: backHref('/seeker/applications'), label: m.apps_back_to_list() };
	// Another seeker's application, or a malformed id, reads as not found.
	const notFound = $derived(
		isApiError(app.error) &&
			(app.error.code === 'NOT_FOUND' || app.error.code === 'VALIDATION_FAILED')
	);
</script>

<svelte:head>
	<title>{app.data?.job.title ?? m.apps_detail_title()} | FINDME</title>
</svelte:head>

<div class="mx-auto flex w-full max-w-5xl flex-col gap-2">
	{#if app.data}
		{@const a = app.data}
		<PageHeader {back} title={a.job.title}>
			{#snippet actions()}
				<a
					href={resolve(localized(`/jobs/${a.job.slug}`))}
					class={buttonVariants({ variant: 'outline', class: 'max-sm:min-h-11' })}
				>
					{m.apps_view_job()}
				</a>
				<ResumeButton applicationId={a.id} fileName={a.resume.file_name} size="default" />
			{/snippet}
		</PageHeader>
		<div class="flex flex-col gap-6" data-testid="application-detail">
			<div class="flex flex-wrap items-center gap-3">
				<OrgLogo url={a.job.organization.logo_url} name={a.job.organization.name} decorative />
				<div class="flex min-w-0 flex-col gap-1">
					<span class="text-title-md break-words text-on-surface">{a.job.organization.name}</span>
					<span class="text-body-sm text-on-surface-variant">
						{m.apps_applied_on({ date: formatLocalDate(a.applied_at, locale) })}
						{a.job.status !== 'active' ? `· ${m.apps_job_no_longer_open()}` : ''}
					</span>
				</div>
				<StatusBadge status={a.status} />
			</div>
			<ApplicationBody app={a} />
		</div>
	{:else}
		<PageHeader {back} title={m.apps_detail_title()} />
		{#if app.isPending}
			<Loading variant="detail" rows={6} />
		{:else if notFound}
			<Empty title={m.apps_err_not_found()} description={m.apps_not_found_body()}>
				{#snippet illustration()}<EmptyApplications />{/snippet}
				{#snippet action()}
					<a href={resolve(back.href)} class={buttonVariants({ variant: 'outline' })}>
						{m.apps_back_to_list()}
					</a>
				{/snippet}
			</Empty>
		{:else if app.isError}
			<ErrorState error={app.error} retry={() => app.refetch()} />
		{/if}
	{/if}
</div>
