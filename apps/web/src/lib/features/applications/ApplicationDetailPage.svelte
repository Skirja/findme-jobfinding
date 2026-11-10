<script lang="ts">
	import ArrowLeftIcon from '@lucide/svelte/icons/arrow-left';
	import { resolve } from '$app/paths';
	import { isApiError } from '#lib/api/errors.js';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import OrgLogo from '#lib/features/job-search/OrgLogo.svelte';
	import { formatLocalDate } from '#lib/features/jobs-manage/labels.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import ApplicationTimeline from './ApplicationTimeline.svelte';
	import { createMyApplicationQuery } from './queries';
	import ResumeButton from './ResumeButton.svelte';
	import StatusBadge from './StatusBadge.svelte';

	/** One of the seeker's applications (FR-335): status timeline, cover letter and resume. */
	let { applicationId }: { applicationId: string } = $props();

	const app = createMyApplicationQuery(() => applicationId);
	const locale = getLocale();
	const listHref = resolve(localized('/seeker/applications'));
	// Another seeker's application, or a malformed id, reads as not found.
	const notFound = $derived(
		isApiError(app.error) &&
			(app.error.code === 'NOT_FOUND' || app.error.code === 'VALIDATION_FAILED')
	);
	const answers = $derived(Object.entries(app.data?.answers ?? {}));
</script>

<svelte:head>
	<title>{app.data?.job.title ?? m.apps_detail_title()} | FINDME</title>
</svelte:head>

<div class="mx-auto flex w-full max-w-4xl flex-col gap-6">
	<a href={listHref} class="flex items-center gap-1 text-sm text-muted-foreground hover:underline">
		<ArrowLeftIcon class="size-4" aria-hidden="true" />
		{m.apps_back_to_list()}
	</a>

	{#if app.isPending}
		<Loading rows={8} />
	{:else if notFound}
		<Empty title={m.apps_err_not_found()} description={m.apps_not_found_body()}>
			{#snippet action()}
				<a href={listHref} class={buttonVariants({ variant: 'outline' })}>{m.apps_back_to_list()}</a
				>
			{/snippet}
		</Empty>
	{:else if app.isError}
		<ErrorState error={app.error} retry={() => app.refetch()} />
	{:else if app.data}
		{@const a = app.data}
		<header class="flex flex-col gap-3" data-testid="application-detail">
			<div class="flex items-center gap-3">
				<OrgLogo url={a.job.organization.logo_url} name={a.job.organization.name} />
				<span class="font-medium">{a.job.organization.name}</span>
			</div>
			<div class="flex flex-wrap items-center gap-3">
				<h1 class="text-3xl font-extrabold tracking-tight break-words">{a.job.title}</h1>
				<StatusBadge status={a.status} />
			</div>
			<p class="text-sm text-muted-foreground">
				{m.apps_applied_on({ date: formatLocalDate(a.applied_at, locale) })}
				{#if a.job.status !== 'active'}· {m.apps_job_no_longer_open()}{/if}
			</p>
			<div class="flex flex-wrap gap-2">
				<a
					href={resolve(localized(`/jobs/${a.job.slug}`))}
					class={buttonVariants({ variant: 'outline', size: 'sm' })}
				>
					{m.apps_view_job()}
				</a>
				<ResumeButton applicationId={a.id} fileName={a.resume.file_name} />
			</div>
		</header>

		<div class="grid gap-6 md:grid-cols-[16rem_1fr]">
			<section class="flex flex-col gap-3 rounded-xl border p-4">
				<h2 class="font-semibold">{m.apps_timeline()}</h2>
				<ApplicationTimeline
					status={a.status}
					appliedAt={a.applied_at}
					statusUpdatedAt={a.status_updated_at}
				/>
			</section>

			<div class="flex min-w-0 flex-col gap-6">
				<section class="flex flex-col gap-2">
					<h2 class="font-semibold">{m.apps_field_cover_letter()}</h2>
					{#if a.cover_letter}
						<p
							class="text-sm break-words whitespace-pre-line"
							data-testid="application-cover-letter"
						>
							{a.cover_letter}
						</p>
					{:else}
						<p class="text-sm text-muted-foreground">{m.apps_no_cover_letter()}</p>
					{/if}
				</section>

				<section class="flex flex-col gap-2">
					<h2 class="font-semibold">{m.apps_resume()}</h2>
					<p class="text-sm break-words">{a.resume.file_name}</p>
					<p class="text-xs text-muted-foreground">{m.apps_resume_snapshot_note()}</p>
				</section>

				{#if answers.length}
					<section class="flex flex-col gap-2">
						<h2 class="font-semibold">{m.apps_answers()}</h2>
						<dl class="flex flex-col gap-2 text-sm">
							{#each answers as [question, answer] (question)}
								<div>
									<dt class="text-muted-foreground">{question}</dt>
									<dd class="break-words whitespace-pre-line">{answer}</dd>
								</div>
							{/each}
						</dl>
					</section>
				{/if}
			</div>
		</div>
	{/if}
</div>
