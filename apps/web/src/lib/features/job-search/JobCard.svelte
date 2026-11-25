<script lang="ts">
	import BanknoteIcon from '@lucide/svelte/icons/banknote';
	import EyeIcon from '@lucide/svelte/icons/eye';
	import MapPinIcon from '@lucide/svelte/icons/map-pin';
	import type { Attachment } from 'svelte/attachments';
	import { resolve } from '$app/paths';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { employmentLabel, levelLabel } from '#lib/features/jobs-manage/labels.js';
	import VerifiedBadge from '#lib/features/organization/VerifiedBadge.svelte';
	import SaveJobButton from '#lib/features/saved/SaveJobButton.svelte';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { ago, placeLabel, salaryRange } from './format';
	import OrgLogo from './OrgLogo.svelte';
	import type { JobListItem } from './types';

	/**
	 * One search result (API §6.3): the job, its organization and key facts. The title always
	 * links to the job. Below 1280px the whole card opens it; in the list-detail layout
	 * (`onselect`, design doc §B.4) a visible "Preview" button opens the preview pane, and
	 * `selected` marks the job shown there. Nothing is laid over the card in that layout, so its
	 * text keeps a readable background and every focus stop stays unobscured (NFR-302).
	 */
	let {
		job,
		onselect,
		selected = false,
		previewId,
		headingLevel = 2
	}: {
		job: JobListItem;
		onselect?: (job: JobListItem) => void;
		selected?: boolean;
		/** The id of the preview pane the select button controls. */
		previewId?: string;
		/** The level of the title: 3 under a results heading, 2 where the card list is the section. */
		headingLevel?: 2 | 3;
	} = $props();
	const locale = getLocale();
	const salary = $derived(salaryRange(job.salary_min, job.salary_max, job.currency, locale));
	const place = $derived(placeLabel(job.location_city, job.location_province, job.is_remote));
	const type = $derived(employmentLabel(job.employment_type));
	const level = $derived(levelLabel(job.experience_level));
	/** Badges wrap their text so a long label never spills out of the card at 320px. */
	const badgeClass = 'h-auto min-h-6 max-w-full whitespace-normal text-left';

	/**
	 * Pointer convenience of the list-detail layout: a click on the card's own surface previews
	 * the job too. Clicks on its links and buttons, and a drag that selects text, keep their own
	 * meaning; keyboard and assistive tech use the preview button. A disabled button takes no
	 * pointer events, so a click on the pending bookmark lands on its slot, which is skipped too.
	 */
	const previewOnClick: Attachment<HTMLElement> = (node) => {
		const select = onselect;
		if (!select) return;
		const click = (e: MouseEvent) => {
			if (e.defaultPrevented || e.button !== 0) return;
			if (
				e.target instanceof Element &&
				e.target.closest('a, button, input, select, textarea, [data-card-action]')
			)
				return;
			if (window.getSelection()?.isCollapsed === false) return;
			select(job);
		};
		node.addEventListener('click', click);
		return () => node.removeEventListener('click', click);
	};
</script>

<article
	class={[
		'relative flex gap-4 rounded-shape-lg border p-4 transition-colors hover:bg-on-surface/5',
		job.is_sponsored || job.is_featured ? 'border-primary/40' : 'border-outline-variant',
		selected && 'border-primary bg-secondary-container/40 hover:bg-secondary-container/50',
		onselect && 'cursor-pointer'
	]}
	data-testid="job-card"
	data-selected={selected ? '' : undefined}
	{@attach previewOnClick}
>
	<OrgLogo url={job.organization.logo_url} name={job.organization.name} decorative />
	<div class="flex min-w-0 flex-1 flex-col gap-2">
		<div class="flex min-w-0 flex-wrap items-center gap-2">
			{#if job.is_sponsored}
				<Badge variant="tertiary" class={badgeClass}>{m.search_badge_sponsored()}</Badge>
			{:else if job.is_featured}
				<Badge variant="primary" class={badgeClass}>{m.search_badge_featured()}</Badge>
			{/if}
			<Badge variant="outline" class={badgeClass}>{type}</Badge>
			{#if level !== type}
				<Badge variant="outline" class={badgeClass}>{level}</Badge>
			{/if}
		</div>
		<svelte:element this={`h${headingLevel}`} class="text-title-lg break-words text-on-surface">
			<a
				href={resolve(localized(`/jobs/${job.slug}`))}
				class={[
					// One box even when the title wraps, so its focus ring and its centre are the link; never
					// wider than the heading, so an unbreakable title wraps inside the card.
					'inline-block max-w-full focus-visible:underline',
					onselect ? 'hover:underline' : 'after:absolute after:inset-0'
				]}
			>
				{job.title}
			</a>
		</svelte:element>
		<div class="flex flex-wrap items-center gap-2 text-body-md">
			<span class="font-medium break-words text-on-surface">{job.organization.name}</span>
			{#if job.organization.verification_status === 'verified'}
				<!-- The shared badge does not wrap by itself; at 320px its label must. -->
				<span
					class="flex max-w-full min-w-0 [&>[data-slot=badge]]:h-auto [&>[data-slot=badge]]:min-h-6 [&>[data-slot=badge]]:max-w-full [&>[data-slot=badge]]:shrink [&>[data-slot=badge]]:text-left [&>[data-slot=badge]]:whitespace-normal"
				>
					<VerifiedBadge type={job.organization.type} />
				</span>
			{/if}
		</div>
		<div class="flex flex-wrap gap-x-4 gap-y-1 text-body-md text-on-surface-variant">
			{#if place}
				<span class="flex min-w-0 items-center gap-1 break-words">
					<MapPinIcon class="size-4 shrink-0" aria-hidden="true" />{place}
				</span>
			{/if}
			{#if salary}
				<span class="flex min-w-0 items-center gap-1">
					<BanknoteIcon class="size-4 shrink-0" aria-hidden="true" />{salary}
				</span>
			{/if}
		</div>
		<div class="flex flex-wrap items-center justify-between gap-2">
			<p class="text-body-sm text-on-surface-variant">
				{m.search_posted({ when: ago(job.posted_at, locale) })}
			</p>
			{#if onselect}
				<!-- The visible label starts the accessible name (WCAG 2.5.3). -->
				<Button
					variant={selected ? 'default' : 'tonal'}
					size="sm"
					aria-label={m.search_preview_job({ title: job.title })}
					aria-controls={previewId}
					aria-current={selected ? 'true' : undefined}
					data-preview-slug={job.slug}
					onclick={() => onselect(job)}
				>
					<EyeIcon aria-hidden="true" />
					{m.search_preview_button()}
				</Button>
			{/if}
		</div>
	</div>
	<div class="shrink-0 self-start" data-card-action>
		<SaveJobButton jobId={job.id} title={job.title} saved={job.is_saved} compact />
	</div>
</article>
