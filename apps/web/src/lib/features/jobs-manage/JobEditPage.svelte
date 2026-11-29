<script lang="ts">
	import { NotFound } from '#lib/components/illustrations/index.js';
	import { tick } from 'svelte';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import PageHeader from '#lib/components/shell/PageHeader.svelte';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import { isApiError } from '#lib/api/errors.js';
	import type { JobOrganization } from '#lib/features/job-search/types.js';
	import {
		createMyOrganizationQuery,
		isNoOrganization
	} from '#lib/features/organization/queries.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { backHref } from '#lib/url-state.svelte.js';
	import JobActions from './JobActions.svelte';
	import JobEditor from './JobEditor.svelte';
	import JobSummary from './JobSummary.svelte';
	import { statusLabel, statusVariant } from './labels';
	import PublishDialog from './PublishDialog.svelte';
	import { createJobQuery } from './queries';
	import type { Job, JobArea } from './types';

	/**
	 * Create (no `jobId`) or edit a job (FR-301, FR-302), with its lifecycle actions. A job of
	 * another organization reads as not found. The back link returns to "Lowongan saya" with the
	 * filters it came from (H-02). "Simpan & terbitkan" opens the publish confirmation after the
	 * save; for a new job the page then opens the saved draft.
	 */
	let { jobId, area = 'employer' }: { jobId?: string; area?: JobArea } = $props();

	const org = createMyOrganizationQuery();
	const job = createJobQuery(() => jobId ?? '');
	let publishing = $state<{ id: string; title: string } | null>(null);
	/** The id of the saved new draft to open once its publish confirmation has closed. */
	let openAfterPublish: string | null = null;
	/** Set once the job was deleted: the editor goes, with its unsaved-changes guard. */
	let deleted = $state(false);
	const listPath = $derived(`/${area}/jobs`);
	const back = $derived({ href: backHref(listPath), label: m.jobs_back() });
	const editable = $derived(job.data?.status === 'draft' || job.data?.status === 'active');
	const notFound = $derived(isApiError(job.error) && job.error.status === 404);
	// A campus posts campus-only jobs for itself (FR-802): the editor fixes the audience.
	const campusAudience = $derived(
		area === 'campus' && org.data ? { id: org.data.id, name: org.data.name } : undefined
	);
	const organization = $derived<JobOrganization | undefined>(
		org.data
			? {
					id: org.data.id,
					type: org.data.type,
					name: org.data.name,
					slug: org.data.slug,
					logo_url: org.data.logo_url,
					verification_status: org.data.verification_status
				}
			: undefined
	);

	function editHref(id: string) {
		return resolve(localized(`/${area}/jobs/${id}`));
	}

	function saved(next: Job, created: boolean, publish: boolean) {
		if (publish) {
			if (created) openAfterPublish = next.id;
			publishing = { id: next.id, title: next.title };
			return;
		}
		if (created) void goto(editHref(next.id));
	}

	function publishClosed() {
		const id = openAfterPublish;
		openAfterPublish = null;
		if (id) void goto(editHref(id));
	}

	/** The confirmed delete already said the input goes: leave without asking again. */
	async function leaveDeleted() {
		deleted = true;
		await tick();
		await goto(resolve(back.href));
	}

	/** After the publish confirmation: the editor's main button of the moment, else the title. */
	function focusAfterPublish(): HTMLElement | null {
		return (
			document.querySelector<HTMLElement>('[data-editor-primary]') ??
			document.querySelector<HTMLElement>('main h1')
		);
	}
</script>

<svelte:head>
	<title
		>{!jobId
			? m.jobs_new_title()
			: job.data && !editable
				? m.jobs_view_title()
				: m.jobs_edit_title()} | FINDME</title
	>
</svelte:head>

<div class="mx-auto flex w-full max-w-7xl flex-col gap-4">
	{#if org.isPending || (jobId && job.isPending)}
		<PageHeader title={jobId ? m.jobs_edit_title() : m.jobs_new_title()} {back} />
		<Loading variant="detail" rows={8} />
	{:else if org.isError && isNoOrganization(org.error)}
		<PageHeader title={m.jobs_new_title()} {back} />
		<div
			class="flex flex-col items-start gap-3 rounded-shape-lg border border-outline-variant px-6 py-8"
		>
			<p class="text-body-lg text-on-surface">{m.jobs_err_no_organization()}</p>
			<a href={resolve(localized(`/${area}/organization`))} class={buttonVariants()}>
				{m.jobs_create_organization()}
			</a>
		</div>
	{:else if org.isError}
		<PageHeader title={jobId ? m.jobs_edit_title() : m.jobs_new_title()} {back} />
		<ErrorState error={org.error} retry={() => org.refetch()} />
	{:else if !jobId && organization}
		<PageHeader title={m.jobs_new_title()} description={m.jobs_new_body()} {back} />
		<JobEditor
			campus={campusAudience}
			companyName={org.data?.name}
			{organization}
			onSaved={saved}
			onPublish={(target) => (publishing = target)}
		/>
	{:else if notFound}
		<PageHeader title={m.jobs_edit_title()} {back} />
		<Empty title={m.jobs_err_not_found()}>
			{#snippet illustration()}<NotFound />{/snippet}
			{#snippet action()}
				<a href={resolve(back.href)} class={buttonVariants({ variant: 'outline' })}
					>{m.jobs_back()}</a
				>
			{/snippet}
		</Empty>
	{:else if job.isError}
		<PageHeader title={m.jobs_edit_title()} {back} />
		<ErrorState error={job.error} retry={() => job.refetch()} />
	{:else if job.data && organization}
		{@const j = job.data}
		<PageHeader title={j.title} {back}>
			{#snippet actions()}
				{#if j.status !== 'draft'}
					<a
						class={buttonVariants({ variant: 'outline' })}
						href={resolve(localized(`/${area}/applicants/${j.id}`))}
						data-testid="applicants-link"
					>
						{m.apps_applicants_link({ count: j.application_count })}
					</a>
				{/if}
				<JobActions
					job={j}
					{area}
					showEdit={false}
					showPublish={!editable}
					onPublish={() => (publishing = { id: j.id, title: j.title })}
					onDeleted={leaveDeleted}
				/>
			{/snippet}
		</PageHeader>
		<div class="-mt-4 flex flex-wrap items-center gap-2">
			<Badge variant={statusVariant(j.status)}>{statusLabel(j.status)}</Badge>
			{#if j.is_featured}<Badge variant="outline">{m.jobs_badge_featured()}</Badge>{/if}
			{#if j.is_sponsored}<Badge variant="outline">{m.jobs_badge_sponsored()}</Badge>{/if}
		</div>
		{#if j.status === 'draft'}
			<p class="rounded-shape-md bg-surface-container-high px-4 py-3 text-body-md text-on-surface">
				{m.jobs_draft_note()}
			</p>
		{/if}
		{#if editable && !deleted}
			{#key j.id}
				<JobEditor
					job={j}
					campus={campusAudience}
					companyName={org.data?.name}
					{organization}
					onSaved={saved}
					onPublish={(target) => (publishing = target)}
				/>
			{/key}
		{:else}
			<p class="rounded-shape-md bg-surface-container-high px-4 py-3 text-body-md text-on-surface">
				{m.jobs_readonly_note()}
			</p>
			<JobSummary job={j} />
		{/if}
	{/if}
</div>

<PublishDialog
	bind:job={publishing}
	{area}
	onClosed={publishClosed}
	focusAfter={focusAfterPublish}
/>
