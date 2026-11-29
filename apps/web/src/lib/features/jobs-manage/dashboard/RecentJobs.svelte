<script lang="ts">
	import { resolve } from '$app/paths';
	import { ErrorState, Loading } from '#lib/components/state/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import { statusTone } from '#lib/design/status-tone.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { formatLocalDate, statusLabel } from '../labels';
	import type { MyJob } from '../types';

	/**
	 * "Lowongan terbaru" (design doc §B.9): a compact table of the newest jobs, each title linking
	 * to the job and each published job's applicant count linking to its applicants.
	 */
	let {
		jobs,
		pending,
		error,
		retry
	}: {
		jobs: MyJob[];
		pending: boolean;
		error: unknown;
		retry: () => unknown;
	} = $props();

	const headingId = $props.id();
	const locale = getLocale();
	const numbers = new Intl.NumberFormat(locale === 'en' ? 'en-US' : 'id-ID');
</script>

<section
	aria-labelledby={headingId}
	class="flex flex-col gap-3 rounded-shape-xl bg-surface-container-low p-4 sm:p-5"
>
	<div class="flex flex-wrap items-center justify-between gap-2">
		<h2 id={headingId} class="text-title-lg text-on-surface">{m.employer_dash_recent_title()}</h2>
		<a
			href={resolve(localized('/employer/jobs'))}
			class={buttonVariants({ variant: 'ghost', size: 'sm', class: 'ml-auto' })}
		>
			{m.employer_dash_recent_all()}
		</a>
	</div>

	{#if error}
		<ErrorState headingLevel={3} {error} {retry} />
	{:else if pending}
		<Loading variant="table" rows={3} />
	{:else if jobs.length === 0}
		<p class="text-body-md text-on-surface-variant">{m.employer_dash_recent_empty()}</p>
	{:else}
		<table class="w-full text-left text-body-md" aria-labelledby={headingId}>
			<thead class="text-label-lg text-on-surface-variant">
				<tr class="border-b border-outline-variant">
					<th scope="col" class="py-2 pr-3 font-medium">{m.employer_dash_recent_col_job()}</th>
					<th scope="col" class="py-2 pr-3 font-medium">
						{m.employer_dash_recent_col_status()}
					</th>
					<th scope="col" class="py-2 pr-3 text-right font-medium">
						{m.employer_dash_recent_col_applicants()}
					</th>
					<th scope="col" class="py-2 font-medium max-sm:hidden">
						{m.employer_dash_recent_col_posted()}
					</th>
				</tr>
			</thead>
			<tbody>
				{#each jobs as job (job.id)}
					<tr class="border-b border-outline-variant last:border-b-0">
						<td class="py-2 pr-3 align-middle">
							<a
								href={resolve(localized(`/employer/jobs/${job.id}`))}
								class="inline-flex min-h-11 items-center font-medium break-words text-on-surface underline-offset-4 hover:underline sm:min-h-10"
							>
								{job.title}
							</a>
						</td>
						<td class="py-2 pr-3 align-middle">
							<Badge variant={statusTone('job', job.status)}>{statusLabel(job.status)}</Badge>
						</td>
						<td class="py-2 pr-3 text-right align-middle tabular-nums">
							{#if job.status === 'draft'}
								<span aria-hidden="true">—</span>
								<span class="sr-only">{m.jobs_not_posted()}</span>
							{:else}
								<a
									href={resolve(localized(`/employer/applicants/${job.id}`))}
									class="state-layer inline-flex min-h-11 min-w-11 items-center justify-end rounded-shape-md px-2 font-semibold text-primary sm:min-h-10"
									aria-label={m.employer_dash_recent_applicants({
										count: job.application_count,
										title: job.title
									})}
								>
									{numbers.format(job.application_count)}
								</a>
							{/if}
						</td>
						<td class="py-2 align-middle text-on-surface-variant max-sm:hidden">
							{job.posted_at ? formatLocalDate(job.posted_at, locale) : m.jobs_not_posted()}
						</td>
					</tr>
				{/each}
			</tbody>
		</table>
	{/if}
</section>
