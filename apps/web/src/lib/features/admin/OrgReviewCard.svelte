<script lang="ts">
	import Building2Icon from '@lucide/svelte/icons/building-2';
	import ExternalLinkIcon from '@lucide/svelte/icons/external-link';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { formatDateTime } from '#lib/features/billing/format.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { organizationTypeLabel } from './labels';
	import { safeWebsite } from './params';
	import type { AdminOrganization } from './types';

	/**
	 * One organization of the verification queue (FR-708) with the profile material the owner
	 * submitted for review (ADR-0029 §4): logo, photos, description, website, location, size
	 * and, for a campus, its academic metadata.
	 */
	let { org, ondecide }: { org: AdminOrganization; ondecide: (kind: 'verify' | 'reject') => void } =
		$props();

	const locale = $derived(getLocale());
	const website = $derived(safeWebsite(org.website));
	const location = $derived(
		[org.location_city, org.location_province].filter((v) => v !== null && v !== '').join(', ')
	);
	const academic = $derived(org.academic_metadata);
</script>

<article class="flex min-w-0 flex-col gap-4 rounded-xl border p-4" data-testid="org-review">
	<header class="flex items-start gap-3">
		{#if org.logo_url}
			<img
				src={org.logo_url}
				alt={m.admin_org_logo_alt({ name: org.name })}
				class="size-14 shrink-0 rounded-lg border object-cover"
				loading="lazy"
			/>
		{:else}
			<div
				class="flex size-14 shrink-0 items-center justify-center rounded-lg border bg-muted"
				aria-hidden="true"
			>
				<Building2Icon class="size-6 text-muted-foreground" />
			</div>
		{/if}
		<div class="flex min-w-0 flex-col gap-1">
			<h2 class="text-lg font-semibold break-words">{org.name}</h2>
			<div class="flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
				<Badge variant="outline">{organizationTypeLabel(org.type)}</Badge>
				<span>{m.admin_org_requested({ date: formatDateTime(org.updated_at, locale) })}</span>
			</div>
		</div>
	</header>

	<dl class="grid grid-cols-1 gap-x-6 gap-y-3 text-sm sm:grid-cols-2">
		{#if org.industry}
			<div class="flex flex-col gap-0.5">
				<dt class="text-muted-foreground">{m.admin_org_industry()}</dt>
				<dd>{org.industry}</dd>
			</div>
		{/if}
		{#if location}
			<div class="flex flex-col gap-0.5">
				<dt class="text-muted-foreground">{m.admin_org_location()}</dt>
				<dd>{location}</dd>
			</div>
		{/if}
		{#if org.employee_count !== null}
			<div class="flex flex-col gap-0.5">
				<dt class="text-muted-foreground">{m.admin_org_employees()}</dt>
				<dd>{org.employee_count}</dd>
			</div>
		{/if}
		{#if org.website}
			<div class="flex min-w-0 flex-col gap-0.5">
				<dt class="text-muted-foreground">{m.admin_org_website()}</dt>
				<dd class="break-all">
					{#if website}
						<a
							href={website}
							target="_blank"
							rel="noopener noreferrer external"
							class="inline-flex items-center gap-1 text-primary hover:underline"
						>
							{org.website}
							<ExternalLinkIcon class="size-3.5 shrink-0" aria-hidden="true" />
							<span class="sr-only">{m.admin_new_tab()}</span>
						</a>
					{:else}
						{org.website}
					{/if}
				</dd>
			</div>
		{/if}
		{#if academic}
			{#if academic.accreditation}
				<div class="flex flex-col gap-0.5">
					<dt class="text-muted-foreground">{m.admin_org_accreditation()}</dt>
					<dd>{academic.accreditation}</dd>
				</div>
			{/if}
			{#if academic.student_count !== null}
				<div class="flex flex-col gap-0.5">
					<dt class="text-muted-foreground">{m.admin_org_students()}</dt>
					<dd>{academic.student_count}</dd>
				</div>
			{/if}
			{#if academic.faculties.length > 0}
				<div class="flex flex-col gap-0.5 sm:col-span-2">
					<dt class="text-muted-foreground">{m.admin_org_faculties()}</dt>
					<dd class="break-words">{academic.faculties.join(', ')}</dd>
				</div>
			{/if}
			{#if academic.study_programs.length > 0}
				<div class="flex flex-col gap-0.5 sm:col-span-2">
					<dt class="text-muted-foreground">{m.admin_org_programs()}</dt>
					<dd class="break-words">{academic.study_programs.join(', ')}</dd>
				</div>
			{/if}
		{/if}
	</dl>

	{#if org.description}
		<div class="flex flex-col gap-1 text-sm">
			<h3 class="text-muted-foreground">{m.admin_org_description()}</h3>
			<p class="max-h-48 overflow-y-auto break-words whitespace-pre-line">{org.description}</p>
		</div>
	{/if}

	{#if org.photo_urls.length > 0}
		<div class="flex flex-col gap-2">
			<h3 class="text-sm text-muted-foreground">{m.admin_org_photos()}</h3>
			<ul class="flex gap-2 overflow-x-auto pb-1">
				{#each org.photo_urls as url, i (url)}
					<li class="shrink-0">
						<img
							src={url}
							alt={m.admin_org_photo_alt({ n: i + 1, name: org.name })}
							class="h-24 w-36 rounded-lg border object-cover"
							loading="lazy"
						/>
					</li>
				{/each}
			</ul>
		</div>
	{/if}

	{#if !org.description && !org.industry && !org.website && org.photo_urls.length === 0}
		<p class="text-sm text-muted-foreground">{m.admin_org_sparse()}</p>
	{/if}

	<footer class="flex flex-wrap justify-end gap-2">
		<Button variant="outline" onclick={() => ondecide('reject')} data-testid="org-reject">
			{m.admin_org_reject()}
		</Button>
		<Button onclick={() => ondecide('verify')} data-testid="org-verify">
			{m.admin_org_verify()}
		</Button>
	</footer>
</article>
