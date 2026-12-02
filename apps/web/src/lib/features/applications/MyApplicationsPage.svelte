<script lang="ts">
	import EyeIcon from '@lucide/svelte/icons/eye';
	import { tick } from 'svelte';
	import type { Attachment } from 'svelte/attachments';
	import { MediaQuery } from 'svelte/reactivity';
	import { resolve } from '$app/paths';
	import { EmptyApplications } from '#lib/components/illustrations/index.js';
	import NativeSelect from '#lib/components/patterns/NativeSelect.svelte';
	import Pager from '#lib/components/patterns/Pager.svelte';
	import PageHeader from '#lib/components/shell/PageHeader.svelte';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import OrgLogo from '#lib/features/job-search/OrgLogo.svelte';
	import { formatLocalDate } from '#lib/features/jobs-manage/labels.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { urlState } from '#lib/url-state.svelte.js';
	import ApplicationPreview from './ApplicationPreview.svelte';
	import { myApplicationsParams } from './list-params';
	import { createMyApplicationsQuery } from './queries';
	import StatusBadge from './StatusBadge.svelte';
	import StatusTabs from './StatusTabs.svelte';
	import type { ApplicationStatus, MyApplication, MyApplicationsSort } from './types';

	/**
	 * The seeker's application tracker (FR-334, design doc §B.8): status tabs, sort and paging live
	 * in the URL query (seeker-08), so a reload, a shared link and the back button keep them. From
	 * 1280px it is a list-detail layout: `?selected=<id>` shows the application in the preview pane,
	 * opened by a visible "Pratinjau" button on each row (nothing is laid over the row, so its text
	 * keeps a readable background and every focus stop stays unobscured, NFR-302); below that every
	 * application opens its own page.
	 */
	const view = urlState(myApplicationsParams);
	const listDetail = new MediaQuery('min-width: 1280px');
	const status = $derived(view.values.status === 'all' ? null : view.values.status);
	const selected = $derived(listDetail.current ? view.values.selected : '');

	const apps = createMyApplicationsQuery(() => ({
		status,
		sort: view.values.sort,
		page: view.values.page
	}));
	const locale = getLocale();
	const totalPages = $derived(apps.data?.meta.total_pages ?? 0);
	const sortOptions = $derived([
		{ value: 'applied_at:desc', label: m.apps_sort_applied() },
		{ value: 'status_updated_at:desc', label: m.apps_sort_updated() }
	]);

	let previewPane: HTMLElement | null = null;
	const keepPreview = (node: HTMLElement) => {
		previewPane = node;
		return () => (previewPane = null);
	};

	// A page past the end (a stale link, or fewer applications since) shows the last page.
	$effect(() => {
		if (totalPages > 0 && view.values.page > totalPages) void view.set({ page: totalPages });
	});

	function choose(s: ApplicationStatus | null) {
		void view.set({ status: s ?? 'all', page: undefined, selected: undefined });
	}

	function sortBy(e: Event & { currentTarget: HTMLSelectElement }) {
		const sort = e.currentTarget.value as MyApplicationsSort;
		void view.set({ sort, page: undefined });
	}

	async function select(a: MyApplication) {
		await view.set({ selected: a.id }, { push: true });
		previewPane?.focus({ preventScroll: true });
	}

	/**
	 * Pointer convenience of the list-detail layout: a click on a row's own surface previews it
	 * too. Clicks on its links and buttons, and a drag that selects text, keep their own meaning;
	 * keyboard and assistive tech use the "Pratinjau" button.
	 */
	function previewOnClick(a: MyApplication): Attachment<HTMLElement> {
		return (row) => {
			const click = (e: MouseEvent) => {
				if (e.defaultPrevented || e.button !== 0) return;
				if (e.target instanceof Element && e.target.closest('a, button, input, select, textarea'))
					return;
				if (window.getSelection()?.isCollapsed === false) return;
				void select(a);
			};
			row.addEventListener('click', click);
			return () => row.removeEventListener('click', click);
		};
	}

	async function closePreview() {
		const id = selected;
		await view.set({ selected: undefined }, { push: true });
		await tick();
		document.querySelector<HTMLElement>(`[data-preview-id="${CSS.escape(id)}"]`)?.focus();
	}
</script>

<svelte:head>
	<title>{m.apps_my_title()} | FINDME</title>
</svelte:head>

<div class="flex flex-col gap-4">
	<PageHeader title={m.apps_my_title()} description={m.apps_my_subtitle()} />

	<div class="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
		<StatusTabs value={status} onChoose={choose} />
		<label class="flex items-center gap-2 text-body-md">
			<span class="shrink-0 text-on-surface-variant">{m.apps_sort()}</span>
			<NativeSelect
				class="sm:w-52"
				value={view.values.sort}
				options={sortOptions}
				onchange={sortBy}
				data-testid="my-applications-sort"
			/>
		</label>
	</div>

	<div
		class={[
			'grid gap-6',
			listDetail.current && 'grid-cols-[minmax(0,1fr)_minmax(0,28rem)] items-start'
		]}
	>
		<section class="flex min-w-0 flex-col gap-4" aria-label={m.apps_my_title()}>
			{#if apps.isPending}
				<Loading variant="list" rows={5} />
			{:else if apps.isError}
				<ErrorState error={apps.error} retry={() => apps.refetch()} />
			{:else if apps.data.items.length === 0}
				<Empty
					title={status === null ? m.apps_my_empty_title() : m.apps_empty_filtered()}
					description={status === null ? m.apps_my_empty_body() : undefined}
				>
					{#snippet illustration()}<EmptyApplications />{/snippet}
					{#snippet action()}
						{#if status === null}
							<a href={resolve(localized('/jobs'))} class={buttonVariants()}>
								{m.apps_find_jobs()}
							</a>
						{:else}
							<a
								href={view.href({ status: undefined })}
								class={buttonVariants({ variant: 'outline' })}
							>
								{m.apps_tab_all()}
							</a>
						{/if}
					{/snippet}
				</Empty>
			{:else}
				<ul
					id="my-applications-list"
					class={[
						'flex flex-col divide-y divide-outline-variant rounded-shape-lg border border-outline-variant outline-none',
						apps.isPlaceholderData && 'opacity-60'
					]}
					aria-label={m.apps_my_title()}
					data-testid="my-applications"
				>
					{#each apps.data.items as a (a.id)}
						{@const current = a.id === selected}
						<li
							class={[
								'flex flex-col gap-3 p-4 transition-colors sm:flex-row sm:items-center sm:gap-4',
								current && 'bg-secondary-container/40',
								listDetail.current && 'cursor-pointer hover:bg-on-surface/5'
							]}
							data-selected={current ? '' : undefined}
							{@attach listDetail.current ? previewOnClick(a) : undefined}
						>
							<OrgLogo
								url={a.job.organization.logo_url}
								name={a.job.organization.name}
								decorative
							/>
							<div class="flex min-w-0 flex-1 flex-col gap-1">
								<div class="flex flex-wrap items-center gap-2">
									<a
										class="inline-block max-w-full text-title-md break-words text-on-surface hover:underline"
										href={resolve(localized(`/jobs/${a.job.slug}`))}>{a.job.title}</a
									>
									<StatusBadge status={a.status} />
								</div>
								<p class="text-body-md text-on-surface-variant">
									{a.job.organization.name}
									{a.job.status !== 'active' ? `· ${m.apps_job_no_longer_open()}` : ''}
								</p>
								<p class="text-body-sm text-on-surface-variant">
									{m.apps_applied_on({ date: formatLocalDate(a.applied_at, locale) })} ·
									{m.apps_updated_on({ date: formatLocalDate(a.status_updated_at, locale) })}
								</p>
							</div>
							<div class="flex flex-wrap gap-2 self-start sm:self-center">
								{#if listDetail.current}
									<!-- The visible label starts the accessible name (WCAG 2.5.3). -->
									<Button
										variant={current ? 'default' : 'tonal'}
										size="sm"
										aria-label={m.apps_preview_open({ title: a.job.title })}
										aria-controls="application-preview"
										aria-current={current ? 'true' : undefined}
										data-preview-id={a.id}
										onclick={() => select(a)}
									>
										<EyeIcon aria-hidden="true" />
										{m.apps_preview_button()}
									</Button>
								{/if}
								<a
									href={resolve(localized(`/seeker/applications/${a.id}`))}
									class={[buttonVariants({ variant: 'outline', size: 'sm' }), 'max-sm:min-h-11']}
									data-testid="application-detail-link"
								>
									{m.apps_view_detail()}
								</a>
							</div>
						</li>
					{/each}
				</ul>
				<Pager
					page={view.values.page}
					total={totalPages}
					focusTarget="#my-applications-list"
					href={(p) => view.href({ page: p, selected: undefined })}
					onchange={(p) => view.set({ page: p, selected: undefined }, { push: true })}
				/>
			{/if}
		</section>

		{#if listDetail.current}
			<section
				{@attach keepPreview}
				id="application-preview"
				tabindex="-1"
				aria-label={m.apps_preview_label()}
				class="sticky top-[calc(var(--header-h)+1rem)] max-h-[calc(100dvh-var(--header-h)-2rem)] overflow-y-auto rounded-shape-xl border border-outline-variant p-4 outline-none"
			>
				{#if selected}
					{#key selected}
						<ApplicationPreview applicationId={selected} onclose={closePreview} />
					{/key}
				{:else}
					<Empty title={m.apps_preview_empty_title()} description={m.apps_preview_empty_body()}>
						{#snippet illustration()}<EmptyApplications />{/snippet}
					</Empty>
				{/if}
			</section>
		{/if}
	</div>
</div>
