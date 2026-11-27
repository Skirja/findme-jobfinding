<script lang="ts">
	import { EmptyApplications } from '#lib/components/illustrations/index.js';
	import { statusTone } from '#lib/design/status-tone.js';
	import PageHeader from '#lib/components/shell/PageHeader.svelte';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { formatLocalDate } from '#lib/features/jobs-manage/labels.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import AffiliationForm from './AffiliationForm.svelte';
	import { statusLabel } from './labels';
	import { createMyAffiliationsQuery } from './queries';
	import { createProfileQuery } from '#lib/features/profile/queries.js';
	import VerifiedStudentBadge from './VerifiedStudentBadge.svelte';

	/**
	 * The seeker's student affiliations (FR-803, FR-804): the requests and their status, the
	 * "Verified Student" badge a verified one gives, and the form to request one.
	 */
	const affiliations = createMyAffiliationsQuery();
	const locale = getLocale();
	const openCampuses = $derived(
		(affiliations.data ?? [])
			.filter((a) => a.status !== 'rejected')
			.map((a) => a.campus_organization_id)
	);
	// The badges come from the profile, which knows whether each campus is verified.
	const profile = createProfileQuery();
	const verified = $derived(profile.data?.verified_campuses ?? []);
</script>

<svelte:head>
	<title>{m.campus_affiliation_title()} | FINDME</title>
</svelte:head>

<div class="mx-auto flex w-full max-w-3xl flex-col gap-6">
	<PageHeader title={m.campus_affiliation_title()} description={m.campus_affiliation_subtitle()} />

	<section class="flex flex-col gap-3" aria-labelledby="my-affiliations">
		<h2 id="my-affiliations" class="text-lg font-semibold">{m.campus_my_affiliations()}</h2>
		{#if affiliations.isPending}
			<Loading rows={2} />
		{:else if affiliations.isError}
			<ErrorState error={affiliations.error} retry={() => affiliations.refetch()} />
		{:else if affiliations.data.length === 0}
			<Empty
				title={m.campus_affiliation_empty_title()}
				description={m.campus_affiliation_empty_body()}
			>
				{#snippet illustration()}<EmptyApplications />{/snippet}
			</Empty>
		{:else}
			{#if verified.length > 0}
				<div class="flex flex-wrap gap-2">
					<VerifiedStudentBadge campuses={verified} />
				</div>
			{/if}
			<ul class="flex flex-col divide-y rounded-xl border" data-testid="my-affiliations">
				{#each affiliations.data as a (a.id)}
					<li class="flex flex-col gap-1 p-4" data-testid="my-affiliation">
						<div class="flex flex-wrap items-center gap-2">
							<span class="font-semibold break-words">{a.campus_name ?? m.campus_unknown()}</span>
							<Badge variant={statusTone('affiliation', a.status)}>{statusLabel(a.status)}</Badge>
						</div>
						<p class="text-sm text-muted-foreground">
							{m.campus_student_number()}: {a.student_number}
							{#if a.academic_email}
								· {a.academic_email}
							{/if}
						</p>
						<p class="text-xs text-muted-foreground">
							{m.campus_requested_at({ date: formatLocalDate(a.created_at, locale) })}
							{#if a.verified_at}
								· {m.campus_decided_at({ date: formatLocalDate(a.verified_at, locale) })}
							{/if}
						</p>
						{#if a.status === 'pending'}
							<p class="text-sm">{m.campus_pending_note()}</p>
						{:else if a.status === 'verified'}
							<p class="text-sm">{m.campus_verified_note()}</p>
						{:else if a.rejection_reason}
							<p class="text-sm break-words">
								{m.campus_reason()}: {a.rejection_reason}
							</p>
							<p class="text-sm text-muted-foreground">{m.campus_rejected_note()}</p>
						{/if}
					</li>
				{/each}
			</ul>
		{/if}
	</section>

	<section
		class="flex flex-col gap-3 rounded-xl border p-4 sm:p-6"
		aria-labelledby="new-affiliation"
	>
		<h2 id="new-affiliation" class="text-lg font-semibold">{m.campus_new_affiliation()}</h2>
		<p class="text-sm text-muted-foreground">{m.campus_new_affiliation_body()}</p>
		<AffiliationForm {openCampuses} />
	</section>
</div>
