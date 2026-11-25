<script lang="ts">
	import BanknoteIcon from '@lucide/svelte/icons/banknote';
	import CalendarIcon from '@lucide/svelte/icons/calendar';
	import EyeIcon from '@lucide/svelte/icons/eye';
	import MapPinIcon from '@lucide/svelte/icons/map-pin';
	import Share2Icon from '@lucide/svelte/icons/share-2';
	import UsersIcon from '@lucide/svelte/icons/users';
	import { toast } from 'svelte-sonner';
	import { resolve } from '$app/paths';
	import { Alert, AlertDescription, AlertTitle } from '#lib/components/ui/alert/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import { formatDate } from '#lib/features/billing/format.js';
	import JobDescription from '#lib/features/jobs-manage/JobDescription.svelte';
	import { employmentLabel } from '#lib/features/jobs-manage/labels.js';
	import VerifiedBadge from '#lib/features/organization/VerifiedBadge.svelte';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { typeAndLevel } from '#lib/features/jobs-manage/labels.js';
	import { ago, placeLabel, salaryRange } from './format';
	import ApplyPanel from '#lib/features/applications/ApplyPanel.svelte';
	import OrgLogo from './OrgLogo.svelte';
	import type { JobDetail } from './types';

	/**
	 * The public job detail (FR-315, FR-316): description, requirements, organization, apply
	 * (FR-331, FR-332), share, view and application counts and similar jobs.
	 */
	let { job, url }: { job: JobDetail; url: string } = $props();
	const locale = getLocale();
	const numbers = new Intl.NumberFormat(locale === 'en' ? 'en-GB' : 'id-ID');
	const salary = $derived(salaryRange(job.salary_min, job.salary_max, job.currency, locale));
	const place = $derived(placeLabel(job.location_city, job.location_province, job.is_remote));
	const open = $derived(job.status === 'active');
	const orgHref = $derived(resolve(localized(`/organizations/${job.organization.slug}`)));

	/** Copies text with the Clipboard API, or a selected textarea where that is refused. */
	async function copy(text: string): Promise<boolean> {
		try {
			await navigator.clipboard.writeText(text);
			return true;
		} catch {
			const area = document.createElement('textarea');
			area.value = text;
			area.setAttribute('readonly', '');
			area.style.position = 'fixed';
			area.style.opacity = '0';
			document.body.append(area);
			area.select();
			try {
				return document.execCommand('copy');
			} catch {
				return false;
			} finally {
				area.remove();
			}
		}
	}

	async function share() {
		const data = { title: job.title, text: `${job.title} · ${job.organization.name}`, url };
		if (typeof navigator.share === 'function') {
			try {
				await navigator.share(data);
				return;
			} catch (err) {
				if (err instanceof DOMException && err.name === 'AbortError') return;
			}
		}
		if (await copy(url)) toast.success(m.search_link_copied());
		else toast.error(m.search_link_copy_failed());
	}
</script>

<article class="mx-auto grid w-full max-w-6xl gap-6 lg:grid-cols-[1fr_20rem]">
	<div class="flex min-w-0 flex-col gap-6">
		{#if !open}
			<Alert data-testid="job-closed">
				<AlertTitle>{m.search_closed_title()}</AlertTitle>
				<AlertDescription>
					<p>{m.search_closed_body()}</p>
					<!-- public-18: point at similar jobs only when there are some. -->
					{#if job.similar_jobs.length}
						<a href="#similar-jobs" class="font-medium text-primary underline underline-offset-4">
							{m.search_closed_similar()}
						</a>
					{:else}
						<a
							href={resolve(localized('/jobs'))}
							class="font-medium text-primary underline underline-offset-4"
						>
							{m.apps_find_jobs()}
						</a>
					{/if}
				</AlertDescription>
			</Alert>
		{/if}

		<header class="flex flex-col gap-4">
			<div class="flex flex-wrap items-center gap-2">
				{#if job.is_sponsored}
					<Badge variant="tertiary">{m.search_badge_sponsored()}</Badge>
				{:else if job.is_featured}
					<Badge variant="primary">{m.search_badge_featured()}</Badge>
				{/if}
				<Badge variant="outline">{typeAndLevel(job.employment_type, job.experience_level)}</Badge>
				{#if job.category}<Badge variant="secondary">{job.category.name}</Badge>{/if}
				{#if job.visibility === 'campus_only'}
					<Badge variant="secondary" data-testid="campus-only-badge"
						>{m.search_badge_campus_only()}</Badge
					>
				{/if}
			</div>
			<h1 class="text-3xl font-extrabold tracking-tight break-words">{job.title}</h1>
			<a href={orgHref} class="flex w-fit items-center gap-3 hover:underline">
				<OrgLogo url={job.organization.logo_url} name={job.organization.name} decorative />
				<span class="font-medium">{job.organization.name}</span>
			</a>
			<div class="flex flex-wrap gap-x-5 gap-y-2 text-sm text-muted-foreground">
				{#if place}
					<span class="flex items-center gap-1"
						><MapPinIcon class="size-4" aria-hidden="true" />{place}</span
					>
				{/if}
				<span class="flex items-center gap-1" data-testid="job-salary">
					<BanknoteIcon class="size-4" aria-hidden="true" />{salary ?? m.jobs_summary_salary_none()}
				</span>
				{#if job.application_deadline}
					<span class="flex items-center gap-1">
						<CalendarIcon class="size-4" aria-hidden="true" />
						{m.search_deadline({ date: formatDate(job.application_deadline, locale) })}
					</span>
				{/if}
			</div>
			<div class="flex flex-wrap gap-x-5 gap-y-1 text-sm text-muted-foreground">
				<span class="flex items-center gap-1" data-testid="job-views">
					<EyeIcon class="size-4" aria-hidden="true" />
					{m.search_views({ count: job.view_count, n: numbers.format(job.view_count) })}
				</span>
				<span class="flex items-center gap-1" data-testid="job-applications">
					<UsersIcon class="size-4" aria-hidden="true" />
					{m.search_applicants({
						count: job.application_count,
						n: numbers.format(job.application_count)
					})}
				</span>
				<span>{m.search_posted({ when: ago(job.posted_at, locale) })}</span>
			</div>
		</header>

		<section class="flex flex-col gap-3">
			<h2 class="text-xl font-semibold">{m.jobs_field_description()}</h2>
			<JobDescription text={job.description} />
		</section>

		{#if job.requirements}
			<section class="flex flex-col gap-3">
				<h2 class="text-xl font-semibold">{m.jobs_field_requirements()}</h2>
				<JobDescription text={job.requirements} />
			</section>
		{/if}

		{#if job.required_skills.length || job.nice_to_have_skills.length}
			<section class="flex flex-col gap-3">
				<h2 class="text-xl font-semibold">{m.search_skills()}</h2>
				{#if job.required_skills.length}
					<div class="flex flex-col gap-2">
						<h3 class="text-sm text-muted-foreground">{m.jobs_field_required_skills()}</h3>
						<ul class="flex flex-wrap gap-2">
							{#each job.required_skills as s (s.id)}
								<li><Badge>{s.name ?? m.jobs_skill_unknown()}</Badge></li>
							{/each}
						</ul>
					</div>
				{/if}
				{#if job.nice_to_have_skills.length}
					<div class="flex flex-col gap-2">
						<h3 class="text-sm text-muted-foreground">{m.jobs_field_nice_skills()}</h3>
						<ul class="flex flex-wrap gap-2">
							{#each job.nice_to_have_skills as s (s.id)}
								<li><Badge variant="secondary">{s.name ?? m.jobs_skill_unknown()}</Badge></li>
							{/each}
						</ul>
					</div>
				{/if}
			</section>
		{/if}

		<section class="flex flex-col gap-3">
			<h2 class="text-xl font-semibold">{m.search_details()}</h2>
			<dl class="grid gap-x-6 gap-y-2 text-sm sm:grid-cols-2">
				<div>
					<dt class="text-muted-foreground">{m.jobs_field_experience_years()}</dt>
					<dd>{job.experience_years_min}</dd>
				</div>
				{#if job.duration_months !== null}
					<div>
						<dt class="text-muted-foreground">{m.jobs_field_duration()}</dt>
						<dd>{job.duration_months}</dd>
					</div>
				{/if}
				{#if job.start_date}
					<div>
						<dt class="text-muted-foreground">{m.jobs_field_start_date()}</dt>
						<dd>{formatDate(job.start_date, locale)}</dd>
					</div>
				{/if}
			</dl>
		</section>
	</div>

	<aside class="flex flex-col gap-4 lg:sticky lg:top-[calc(var(--header-h)+1rem)] lg:self-start">
		<div class="flex flex-col gap-3 rounded-xl border p-4">
			<!-- Below lg the apply panel is the sticky CTA bar (H-04); the share action stays here. -->
			<ApplyPanel jobId={job.id} jobTitle={job.title} {open} saved={job.is_saved} />
			<Button variant="outline" onclick={share}>
				<Share2Icon aria-hidden="true" />
				{m.search_share()}
			</Button>
		</div>

		<div class="flex flex-col gap-3 rounded-xl border p-4" data-testid="org-card">
			<div class="flex items-center gap-3">
				<OrgLogo url={job.organization.logo_url} name={job.organization.name} decorative />
				<div class="flex min-w-0 flex-col gap-1">
					<span class="font-semibold break-words">{job.organization.name}</span>
					{#if job.organization.verification_status === 'verified'}
						<VerifiedBadge type={job.organization.type} />
					{/if}
				</div>
			</div>
			<a href={orgHref} class={buttonVariants({ variant: 'outline', size: 'sm' })}>
				{m.search_view_organization()}
			</a>
		</div>

		{#if job.similar_jobs.length}
			<section
				id="similar-jobs"
				aria-labelledby="similar-jobs-title"
				class="flex flex-col gap-3 rounded-xl border p-4"
			>
				<h2 id="similar-jobs-title" class="font-semibold">{m.search_similar()}</h2>
				<ul class="flex flex-col gap-3">
					{#each job.similar_jobs as s (s.id)}
						<li class="flex flex-col gap-0.5 text-sm">
							<a href={resolve(localized(`/jobs/${s.slug}`))} class="font-medium hover:underline">
								{s.title}
							</a>
							<span class="text-muted-foreground">
								{s.organization_name} · {employmentLabel(s.employment_type)}
							</span>
						</li>
					{/each}
				</ul>
			</section>
		{/if}
	</aside>
</article>
