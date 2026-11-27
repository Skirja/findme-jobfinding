<script lang="ts">
	import type { Snippet } from 'svelte';
	import BuildingIcon from '@lucide/svelte/icons/building-2';
	import ChevronRightIcon from '@lucide/svelte/icons/chevron-right';
	import GlobeIcon from '@lucide/svelte/icons/globe';
	import MapPinIcon from '@lucide/svelte/icons/map-pin';
	import { resolve } from '$app/paths';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import { EmptyJobs } from '#lib/components/illustrations/index.js';
	import { Empty } from '#lib/components/state/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { typeLabel } from './labels';
	import type { PublicOrganization } from './types';
	import VerifiedBadge from './VerifiedBadge.svelte';

	/**
	 * The public organization profile (FR-225): logo, description, photos, extension, jobs.
	 * Each open job links to its page, and "see all" opens the search filtered to this
	 * organization (H-05). `actions` sit in the header, next to the name (public-20).
	 */
	let { org, actions }: { org: PublicOrganization; actions?: Snippet } = $props();

	const numbers = new Intl.NumberFormat(getLocale() === 'en' ? 'en-GB' : 'id-ID');
	const location = $derived(
		[org.location_city, org.location_province].filter((s): s is string => !!s).join(', ')
	);
	const academic = $derived(org.academic_metadata);
</script>

<article class="mx-auto flex w-full max-w-4xl flex-col gap-6">
	<header class="flex flex-col gap-4 sm:flex-row sm:items-center">
		<div
			class="flex size-24 shrink-0 items-center justify-center overflow-hidden rounded-2xl border bg-muted"
		>
			{#if org.logo_url}
				<!-- The name is the heading next to it, so the logo is decorative (public-22). -->
				<img src={org.logo_url} alt="" class="size-full object-contain" />
			{:else}
				<BuildingIcon class="size-10 text-muted-foreground" aria-hidden="true" />
			{/if}
		</div>
		<div class="flex min-w-0 flex-col gap-2">
			<div class="flex flex-wrap items-center gap-2">
				<h1 class="text-3xl font-extrabold tracking-tight break-words">{org.name}</h1>
				{#if org.verified}
					<VerifiedBadge type={org.type} />
				{/if}
			</div>
			<div class="flex flex-wrap items-center gap-x-4 gap-y-1 text-sm text-muted-foreground">
				<Badge variant="outline">{typeLabel(org.type)}</Badge>
				{#if org.industry}<span>{org.industry}</span>{/if}
				{#if location}
					<span class="flex items-center gap-1">
						<MapPinIcon class="size-4" aria-hidden="true" />{location}
					</span>
				{/if}
				{#if org.employee_count}
					<span>{m.org_public_employees({ count: numbers.format(org.employee_count) })}</span>
				{/if}
				{#if academic?.student_count}
					<span>{m.org_public_students({ count: numbers.format(academic.student_count) })}</span>
				{/if}
				{#if org.website}
					<a
						href={org.website}
						target="_blank"
						rel="external noopener noreferrer nofollow"
						class="flex items-center gap-1 hover:underline"
					>
						<GlobeIcon class="size-4" aria-hidden="true" />{m.org_public_website()}
					</a>
				{/if}
			</div>
			{#if actions}
				<div class="flex flex-wrap items-center gap-2">{@render actions()}</div>
			{/if}
		</div>
	</header>

	{#if org.description}
		<Card.Root>
			<Card.Header><h2 class="text-lg font-semibold">{m.org_public_about()}</h2></Card.Header>
			<Card.Content>
				<p class="whitespace-pre-line">{org.description}</p>
			</Card.Content>
		</Card.Root>
	{/if}

	{#if org.photos.length > 0}
		<section class="flex flex-col gap-3" aria-labelledby="org-photos">
			<h2 id="org-photos" class="text-lg font-semibold">{m.org_public_photos()}</h2>
			<ul class="grid grid-cols-2 gap-3 sm:grid-cols-3">
				{#each org.photos as photo, i (photo.id)}
					<li class="aspect-video overflow-hidden rounded-lg border bg-muted">
						<img
							src={photo.url}
							alt={m.org_photo_alt({ n: i + 1, name: org.name })}
							class="size-full object-cover"
							loading="lazy"
						/>
					</li>
				{/each}
			</ul>
		</section>
	{/if}

	{#if org.culture && (org.culture.values.length > 0 || org.culture.description)}
		<Card.Root>
			<Card.Header><h2 class="text-lg font-semibold">{m.org_public_culture()}</h2></Card.Header>
			<Card.Content class="flex flex-col gap-3">
				{#if org.culture.values.length > 0}
					<ul class="flex flex-wrap gap-2">
						{#each org.culture.values as value (value)}
							<li><Badge variant="secondary">{value}</Badge></li>
						{/each}
					</ul>
				{/if}
				{#if org.culture.description}
					<p class="whitespace-pre-line">{org.culture.description}</p>
				{/if}
			</Card.Content>
		</Card.Root>
	{/if}

	{#if org.benefits.length > 0}
		<Card.Root>
			<Card.Header><h2 class="text-lg font-semibold">{m.org_public_benefits()}</h2></Card.Header>
			<Card.Content>
				<ul class="list-inside list-disc space-y-1">
					{#each org.benefits as benefit (benefit)}
						<li>{benefit}</li>
					{/each}
				</ul>
			</Card.Content>
		</Card.Root>
	{/if}

	{#if academic && (academic.accreditation || academic.faculties.length > 0 || academic.study_programs.length > 0)}
		<Card.Root>
			<Card.Header><h2 class="text-lg font-semibold">{m.org_public_academic()}</h2></Card.Header>
			<Card.Content class="flex flex-col gap-4">
				{#if academic.accreditation}
					<p>{m.org_public_accreditation({ grade: academic.accreditation })}</p>
				{/if}
				{#each [[m.org_public_faculties(), academic.faculties], [m.org_public_programs(), academic.study_programs]] as const as [label, list] (label)}
					{#if list.length > 0}
						<div>
							<h3 class="mb-2 text-sm font-semibold">{label}</h3>
							<ul class="flex flex-wrap gap-2">
								{#each list as item (item)}
									<li><Badge variant="outline">{item}</Badge></li>
								{/each}
							</ul>
						</div>
					{/if}
				{/each}
			</Card.Content>
		</Card.Root>
	{/if}

	<section class="flex flex-col gap-3" aria-labelledby="org-jobs">
		<h2 id="org-jobs" class="text-lg font-semibold">{m.org_public_jobs()}</h2>
		{#if org.active_jobs.length === 0}
			<Empty title={m.org_public_jobs_empty()}>
				{#snippet illustration()}<EmptyJobs />{/snippet}
			</Empty>
		{:else}
			<ul
				class="flex flex-col divide-y divide-outline-variant overflow-hidden rounded-shape-lg border"
			>
				{#each org.active_jobs as job (job.id)}
					<li>
						<a
							href={resolve(localized(`/jobs/${job.slug}`))}
							class="state-layer flex min-h-12 items-center justify-between gap-3 px-4 py-3 text-title-sm text-on-surface hover:underline focus-visible:-outline-offset-2"
						>
							<span class="min-w-0 break-words">{job.title}</span>
							<ChevronRightIcon
								class="size-5 shrink-0 text-on-surface-variant"
								aria-hidden="true"
							/>
						</a>
					</li>
				{/each}
			</ul>
			<a
				href={resolve(localized(`/jobs?organization_id=${org.id}`))}
				class={[buttonVariants({ variant: 'outline' }), 'w-fit']}
			>
				{m.org_public_jobs_all()}
			</a>
		{/if}
	</section>
</article>
