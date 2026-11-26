<script lang="ts">
	import BanknoteIcon from '@lucide/svelte/icons/banknote';
	import MapPinIcon from '@lucide/svelte/icons/map-pin';
	import { resolve } from '$app/paths';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import OrgLogo from '#lib/features/job-search/OrgLogo.svelte';
	import { placeLabel, salaryRange } from '#lib/features/job-search/format.js';
	import type { JobListItem } from '#lib/features/job-search/types.js';
	import { localized, type LocalizedPath } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';

	/**
	 * One featured job in the landing carousel: a fixed-size card (the carousel reserves its box
	 * while loading, so nothing shifts) whose title links to the job detail.
	 */
	let { job }: { job: JobListItem } = $props();

	const locale = getLocale();
	const salary = $derived(salaryRange(job.salary_min, job.salary_max, job.currency, locale));
	const place = $derived(placeLabel(job.location_city, job.location_province, job.is_remote));
</script>

<article class="flex h-full flex-col gap-3">
	<div class="flex items-start justify-between gap-2">
		<OrgLogo url={job.organization.logo_url} name={job.organization.name} decorative />
		{#if job.is_sponsored}
			<Badge variant="tertiary">{m.search_badge_sponsored()}</Badge>
		{:else}
			<Badge variant="primary">{m.search_badge_featured()}</Badge>
		{/if}
	</div>
	<div class="flex min-w-0 flex-col gap-1">
		<h3 class="line-clamp-2 text-title-md break-words">
			<a
				href={resolve(localized(`/jobs/${job.slug}`) as LocalizedPath)}
				class="after:absolute after:inset-0 after:rounded-[inherit] hover:underline"
			>
				{job.title}
			</a>
		</h3>
		<p class="truncate text-body-md text-on-surface-variant">{job.organization.name}</p>
	</div>
	<div class="mt-auto flex min-w-0 flex-col gap-1 text-body-sm text-on-surface-variant">
		{#if place}
			<span class="flex min-w-0 items-center gap-1">
				<MapPinIcon class="size-4 shrink-0" aria-hidden="true" />
				<span class="truncate">{place}</span>
			</span>
		{/if}
		{#if salary}
			<span class="flex min-w-0 items-center gap-1 tabular-nums">
				<BanknoteIcon class="size-4 shrink-0" aria-hidden="true" />
				<span class="truncate">{salary}</span>
			</span>
		{/if}
	</div>
</article>
