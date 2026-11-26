<script lang="ts">
	import ArrowRightIcon from '@lucide/svelte/icons/arrow-right';
	import BanknoteIcon from '@lucide/svelte/icons/banknote';
	import MapPinIcon from '@lucide/svelte/icons/map-pin';
	import XIcon from '@lucide/svelte/icons/x';
	import { resolve } from '$app/paths';
	import { isApiError } from '#lib/api/index.js';
	import { EmptySearch } from '#lib/components/illustrations/index.js';
	import IconButton from '#lib/components/patterns/IconButton.svelte';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import { employmentLabel, levelLabel } from '#lib/features/jobs-manage/labels.js';
	import SaveJobButton from '#lib/features/saved/SaveJobButton.svelte';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { placeLabel, salaryRange } from './format';
	import OrgLogo from './OrgLogo.svelte';
	import { createPublicJobQuery } from './queries';

	/**
	 * The preview pane of the list-detail search from 1280px (design doc §B.4): the selected job's
	 * key facts and the start of its description, with the way to the full page. The detail read is
	 * the same query as the job page, so opening it next shows the job at once.
	 */
	let { slug, onclose }: { slug: string; onclose: () => void } = $props();

	const locale = getLocale();
	const job = createPublicJobQuery(() => slug);
	const notFound = $derived(
		job.isError &&
			isApiError(job.error) &&
			(job.error.code === 'NOT_FOUND' || job.error.code === 'VALIDATION_FAILED')
	);
	const detailHref = $derived(resolve(localized(`/jobs/${slug}`)));
	const excerpt = $derived(job.data?.description.replace(/\s+/g, ' ').trim() ?? '');
	const skills = $derived(
		(job.data?.required_skills ?? []).filter((s): s is { id: string; name: string } => !!s.name)
	);
</script>

<div class="flex flex-col gap-4">
	<div class="flex justify-end">
		<IconButton label={m.search_preview_close()} onclick={onclose}>
			<XIcon aria-hidden="true" />
		</IconButton>
	</div>

	{#if job.isPending}
		<Loading variant="detail" rows={4} />
	{:else if notFound}
		<Empty title={m.search_not_found_title()} description={m.search_not_found_body()}>
			{#snippet illustration()}<EmptySearch />{/snippet}
		</Empty>
	{:else if job.isError}
		<ErrorState error={job.error} retry={() => job.refetch()} />
	{:else if job.data}
		{@const j = job.data}
		{@const salary = salaryRange(j.salary_min, j.salary_max, j.currency, locale)}
		{@const place = placeLabel(j.location_city, j.location_province, j.is_remote)}
		<div class="flex items-start gap-4">
			<OrgLogo url={j.organization.logo_url} name={j.organization.name} size="lg" decorative />
			<div class="flex min-w-0 flex-col gap-1">
				<h2 class="text-headline-sm break-words text-on-surface">{j.title}</h2>
				<p class="text-body-md text-on-surface-variant">{j.organization.name}</p>
			</div>
		</div>

		<ul class="flex flex-wrap gap-2">
			<li>
				<Badge variant="outline" class="h-auto min-h-6 whitespace-normal">
					{employmentLabel(j.employment_type)}
				</Badge>
			</li>
			{#if levelLabel(j.experience_level) !== employmentLabel(j.employment_type)}
				<li>
					<Badge variant="outline" class="h-auto min-h-6 whitespace-normal">
						{levelLabel(j.experience_level)}
					</Badge>
				</li>
			{/if}
		</ul>

		<dl class="flex flex-col gap-2 text-body-md text-on-surface-variant">
			{#if place}
				<div class="flex items-center gap-2">
					<dt>
						<MapPinIcon class="size-4" aria-hidden="true" /><span class="sr-only"
							>{m.jobs_section_location()}</span
						>
					</dt>
					<dd>{place}</dd>
				</div>
			{/if}
			{#if salary}
				<div class="flex items-center gap-2">
					<dt>
						<BanknoteIcon class="size-4" aria-hidden="true" /><span class="sr-only"
							>{m.search_salary()}</span
						>
					</dt>
					<dd>{salary}</dd>
				</div>
			{/if}
		</dl>

		{#if excerpt}
			<p class="line-clamp-6 text-body-md text-on-surface">{excerpt}</p>
		{/if}

		{#if skills.length > 0}
			<div class="flex flex-col gap-2">
				<h3 class="text-title-sm text-on-surface">{m.search_skills()}</h3>
				<ul class="flex flex-wrap gap-2">
					{#each skills.slice(0, 8) as skill (skill.id)}
						<li><Badge variant="secondary">{skill.name}</Badge></li>
					{/each}
				</ul>
			</div>
		{/if}

		<div class="flex flex-wrap items-center gap-2">
			<a href={detailHref} class={buttonVariants()}>
				{m.search_preview_open()}
				<ArrowRightIcon aria-hidden="true" />
			</a>
			<SaveJobButton jobId={j.id} title={j.title} saved={j.is_saved} />
		</div>
	{/if}
</div>
