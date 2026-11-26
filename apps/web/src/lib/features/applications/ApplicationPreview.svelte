<script lang="ts">
	import ArrowRightIcon from '@lucide/svelte/icons/arrow-right';
	import XIcon from '@lucide/svelte/icons/x';
	import { resolve } from '$app/paths';
	import { isApiError } from '#lib/api/errors.js';
	import { EmptyApplications } from '#lib/components/illustrations/index.js';
	import IconButton from '#lib/components/patterns/IconButton.svelte';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import OrgLogo from '#lib/features/job-search/OrgLogo.svelte';
	import { formatLocalDate } from '#lib/features/jobs-manage/labels.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import ApplicationBody from './ApplicationBody.svelte';
	import { createMyApplicationQuery } from './queries';
	import StatusBadge from './StatusBadge.svelte';

	/**
	 * The preview pane of the applications list from 1280px (design doc §B.8): the selected
	 * application's status, timeline with what comes next and the way to its own page. It reads
	 * the same query as the detail page, so opening that next shows it at once.
	 */
	let { applicationId, onclose }: { applicationId: string; onclose: () => void } = $props();

	const app = createMyApplicationQuery(() => applicationId);
	const locale = getLocale();
	const notFound = $derived(
		isApiError(app.error) &&
			(app.error.code === 'NOT_FOUND' || app.error.code === 'VALIDATION_FAILED')
	);
</script>

<div class="flex flex-col gap-4">
	<div class="flex justify-end">
		<IconButton label={m.apps_preview_close()} onclick={onclose}>
			<XIcon aria-hidden="true" />
		</IconButton>
	</div>

	{#if app.data}
		{@const a = app.data}
		<div class="flex flex-col gap-3">
			<div class="flex items-center gap-3">
				<OrgLogo url={a.job.organization.logo_url} name={a.job.organization.name} decorative />
				<span class="text-title-sm break-words text-on-surface-variant">
					{a.job.organization.name}
				</span>
			</div>
			<h2 class="text-headline-sm break-words text-on-surface">{a.job.title}</h2>
			<div class="flex flex-wrap items-center gap-2">
				<StatusBadge status={a.status} />
				<span class="text-body-sm text-on-surface-variant">
					{m.apps_applied_on({ date: formatLocalDate(a.applied_at, locale) })}
				</span>
			</div>
			<a
				href={resolve(localized(`/seeker/applications/${a.id}`))}
				class={buttonVariants({ class: 'self-start' })}
			>
				{m.apps_view_detail()}
				<ArrowRightIcon aria-hidden="true" />
			</a>
		</div>
		<ApplicationBody app={a} level={3} />
	{:else if app.isPending}
		<Loading variant="detail" rows={4} />
	{:else if notFound}
		<Empty title={m.apps_err_not_found()} description={m.apps_not_found_body()} headingLevel={2}>
			{#snippet illustration()}<EmptyApplications />{/snippet}
		</Empty>
	{:else if app.isError}
		<ErrorState error={app.error} retry={() => app.refetch()} />
	{/if}
</div>
