<script lang="ts">
	import ArrowLeftIcon from '@lucide/svelte/icons/arrow-left';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { isApiError } from '#lib/api/errors.js';
	import {
		createMyOrganizationQuery,
		isNoOrganization
	} from '#lib/features/organization/queries.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import JobActions from './JobActions.svelte';
	import JobEditor from './JobEditor.svelte';
	import JobSummary from './JobSummary.svelte';
	import { statusLabel, statusVariant } from './labels';
	import PublishDialog from './PublishDialog.svelte';
	import { createJobQuery } from './queries';
	import type { JobArea } from './types';

	/**
	 * Create (no `jobId`) or edit a job (FR-301, FR-302), with its lifecycle actions. A job of
	 * another organization reads as not found.
	 */
	let { jobId, area = 'employer' }: { jobId?: string; area?: JobArea } = $props();

	const org = createMyOrganizationQuery();
	const job = createJobQuery(() => jobId ?? '');
	let publishing = $state<{ id: string; title: string } | null>(null);
	const listHref = $derived(resolve(localized(`/${area}/jobs`)));
	const editable = $derived(job.data?.status === 'draft' || job.data?.status === 'active');
	const notFound = $derived(isApiError(job.error) && job.error.status === 404);
	// A campus posts campus-only jobs for itself (FR-802): the editor fixes the audience.
	const campusAudience = $derived(
		area === 'campus' && org.data ? { id: org.data.id, name: org.data.name } : undefined
	);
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

<div class="mx-auto flex w-full max-w-3xl flex-col gap-6">
	<a href={listHref} class="flex items-center gap-1 text-sm text-muted-foreground hover:underline">
		<ArrowLeftIcon class="size-4" aria-hidden="true" />
		{m.jobs_back()}
	</a>

	{#if org.isPending || (jobId && job.isPending)}
		<Loading rows={8} />
	{:else if org.isError && isNoOrganization(org.error)}
		<div class="flex flex-col items-start gap-3 rounded-xl border px-6 py-8">
			<p>{m.jobs_err_no_organization()}</p>
			<a href={resolve(localized(`/${area}/organization`))} class={buttonVariants()}>
				{m.jobs_create_organization()}
			</a>
		</div>
	{:else if org.isError}
		<ErrorState error={org.error} retry={() => org.refetch()} />
	{:else if !jobId}
		<h1 class="text-3xl font-extrabold tracking-tight">{m.jobs_new_title()}</h1>
		<p class="text-muted-foreground">{m.jobs_new_body()}</p>
		<JobEditor
			campus={campusAudience}
			companyName={org.data?.name}
			onSaved={(saved) => goto(resolve(localized(`/${area}/jobs/${saved.id}`)))}
		/>
	{:else if notFound}
		<Empty title={m.jobs_err_not_found()}>
			{#snippet action()}
				<a href={listHref} class={buttonVariants({ variant: 'outline' })}>{m.jobs_back()}</a>
			{/snippet}
		</Empty>
	{:else if job.isError}
		<ErrorState error={job.error} retry={() => job.refetch()} />
	{:else if job.data}
		{@const j = job.data}
		<div class="flex flex-wrap items-start justify-between gap-3">
			<div class="flex min-w-0 flex-col gap-2">
				<h1 class="text-3xl font-extrabold tracking-tight break-words">{j.title}</h1>
				<div class="flex flex-wrap items-center gap-2">
					<Badge variant={statusVariant(j.status)}>{statusLabel(j.status)}</Badge>
					{#if j.is_featured}<Badge variant="outline">{m.jobs_badge_featured()}</Badge>{/if}
					{#if j.is_sponsored}<Badge variant="outline">{m.jobs_badge_sponsored()}</Badge>{/if}
				</div>
			</div>
			<div class="flex flex-wrap items-center gap-2">
				{#if j.status !== 'draft'}
					<a
						class={buttonVariants({ variant: 'outline' })}
						href={resolve(localized(`/${area}/applicants/${j.id}`))}
						data-testid="applicants-link"
					>
						{m.apps_applicants_link({ count: j.application_count })}
					</a>
				{/if}
				{#if j.status === 'draft'}
					<Button onclick={() => (publishing = { id: j.id, title: j.title })}>
						{m.jobs_publish()}
					</Button>
				{/if}
				<JobActions
					job={j}
					{area}
					showEdit={false}
					onPublish={() => (publishing = { id: j.id, title: j.title })}
					onDeleted={() => goto(listHref)}
				/>
			</div>
		</div>
		{#if j.status === 'draft'}
			<p class="rounded-lg border bg-muted/50 px-4 py-3 text-sm">{m.jobs_draft_note()}</p>
		{/if}
		{#if editable}
			{#key j.id}
				<JobEditor
					job={j}
					campus={campusAudience}
					companyName={org.data?.name}
					onSaved={() => undefined}
				/>
			{/key}
		{:else}
			<p class="rounded-lg border bg-muted/50 px-4 py-3 text-sm">{m.jobs_readonly_note()}</p>
			<JobSummary job={j} />
		{/if}
	{/if}
</div>

<PublishDialog bind:job={publishing} />
