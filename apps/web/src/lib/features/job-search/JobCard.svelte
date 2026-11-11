<script lang="ts">
	import BanknoteIcon from '@lucide/svelte/icons/banknote';
	import MapPinIcon from '@lucide/svelte/icons/map-pin';
	import { resolve } from '$app/paths';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import VerifiedBadge from '#lib/features/organization/VerifiedBadge.svelte';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { typeAndLevel } from '#lib/features/jobs-manage/labels.js';
	import { ago, placeLabel, salaryRange } from './format';
	import SaveJobButton from '#lib/features/saved/SaveJobButton.svelte';
	import OrgLogo from './OrgLogo.svelte';
	import type { JobListItem } from './types';

	/** One search result (API §6.3): the job, its organization and key facts. */
	let { job }: { job: JobListItem } = $props();
	const locale = getLocale();
	const salary = $derived(salaryRange(job.salary_min, job.salary_max, job.currency, locale));
	const place = $derived(placeLabel(job.location_city, job.location_province, job.is_remote));
</script>

<article
	class={[
		'relative flex gap-4 rounded-xl border p-4 transition-colors hover:bg-muted/40',
		(job.is_sponsored || job.is_featured) && 'border-primary/40'
	]}
	data-testid="job-card"
>
	<OrgLogo url={job.organization.logo_url} name={job.organization.name} />
	<div class="flex min-w-0 flex-1 flex-col gap-2">
		<div class="flex flex-wrap items-center gap-2">
			{#if job.is_sponsored}
				<Badge>{m.search_badge_sponsored()}</Badge>
			{:else if job.is_featured}
				<Badge>{m.search_badge_featured()}</Badge>
			{/if}
			<Badge variant="outline">{typeAndLevel(job.employment_type, job.experience_level)}</Badge>
		</div>
		<h2 class="text-lg leading-snug font-semibold break-words">
			<a
				href={resolve(localized(`/jobs/${job.slug}`))}
				class="after:absolute after:inset-0 focus-visible:underline"
			>
				{job.title}
			</a>
		</h2>
		<div class="flex flex-wrap items-center gap-2 text-sm">
			<span class="font-medium">{job.organization.name}</span>
			{#if job.organization.verification_status === 'verified'}
				<VerifiedBadge type={job.organization.type} />
			{/if}
		</div>
		<div class="flex flex-wrap gap-x-4 gap-y-1 text-sm text-muted-foreground">
			{#if place}
				<span class="flex items-center gap-1">
					<MapPinIcon class="size-4" aria-hidden="true" />{place}
				</span>
			{/if}
			{#if salary}
				<span class="flex items-center gap-1">
					<BanknoteIcon class="size-4" aria-hidden="true" />{salary}
				</span>
			{/if}
		</div>
		<p class="text-xs text-muted-foreground">
			{m.search_posted({ when: ago(job.posted_at, locale) })}
		</p>
	</div>
	<div class="shrink-0 self-start">
		<SaveJobButton jobId={job.id} title={job.title} saved={job.is_saved} compact />
	</div>
</article>
