<script lang="ts">
	import ArrowRightIcon from '@lucide/svelte/icons/arrow-right';
	import XIcon from '@lucide/svelte/icons/x';
	import { resolve } from '$app/paths';
	import { EmptyApplications } from '#lib/components/illustrations/index.js';
	import IconButton from '#lib/components/patterns/IconButton.svelte';
	import { Empty } from '#lib/components/state/index.js';
	import * as Avatar from '#lib/components/ui/avatar/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import StartChatButton from '#lib/features/chat/StartChatButton.svelte';
	import { formatLocalDate } from '#lib/features/jobs-manage/labels.js';
	import type { JobArea } from '#lib/features/jobs-manage/types.js';
	import { initialsOf } from '#lib/features/profile/form.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import ApplicantStatusMenu from './ApplicantStatusMenu.svelte';
	import ResumeButton from './ResumeButton.svelte';
	import StatusBadge from './StatusBadge.svelte';
	import type { Applicant, TargetStatus } from './types';

	/**
	 * The preview pane of the applicant list from 1280px (design doc §B.10): the selected
	 * applicant's status with "Pindahkan ke…", chat, resume, ATS score, skill badges and cover
	 * letter, plus the way to the full profile. It shows the row of the current list page, so an
	 * applicant that left the page (another status, another filter) says so instead.
	 */
	let {
		applicant: a,
		jobId,
		area,
		busy,
		onMove,
		onclose
	}: {
		applicant: Applicant | undefined;
		jobId: string;
		area: JobArea;
		busy: boolean;
		onMove: (a: Applicant, s: TargetStatus, trigger: HTMLElement | null) => void;
		onclose: () => void;
	} = $props();

	const locale = getLocale();
</script>

<div class="flex flex-col gap-4">
	<div class="flex justify-end">
		<IconButton label={m.apps_preview_close()} onclick={onclose}>
			<XIcon aria-hidden="true" />
		</IconButton>
	</div>

	{#if a}
		{@const name = a.user.full_name ?? m.apps_deleted_account()}
		<div class="flex flex-col gap-3">
			<div class="flex items-center gap-3">
				<Avatar.Root class="size-12">
					{#if a.user.avatar_url}
						<Avatar.Image src={a.user.avatar_url} alt="" />
					{/if}
					<Avatar.Fallback>{a.user.full_name ? initialsOf(a.user.full_name) : '?'}</Avatar.Fallback>
				</Avatar.Root>
				<div class="flex min-w-0 flex-col">
					<h2 class="text-headline-sm break-words text-on-surface">{name}</h2>
					{#if a.user.headline}
						<p class="text-body-md break-words text-on-surface-variant">{a.user.headline}</p>
					{/if}
				</div>
			</div>
			<div class="flex flex-wrap items-center gap-2 text-body-sm text-on-surface-variant">
				<StatusBadge status={a.status} />
				<span>{m.apps_applied_on({ date: formatLocalDate(a.applied_at, locale) })}</span>
				<span>· {a.user.location_city ?? m.apps_city_unknown()}</span>
			</div>
			<div class="flex flex-wrap items-center gap-2">
				<ApplicantStatusMenu
					status={a.status}
					{name}
					disabled={busy}
					onChoose={(s, trigger) => onMove(a, s, trigger)}
				/>
				{#if area === 'employer' && a.user.full_name !== null}
					<StartChatButton recipientId={a.user.id} {jobId} />
				{/if}
				<ResumeButton applicationId={a.id} fileName={a.resume.file_name} />
			</div>
			{#if a.user.full_name}
				<a
					href={resolve(localized(`/${area}/applicants/${jobId}/${a.user.id}`))}
					class={buttonVariants({ variant: 'tonal', class: 'self-start max-sm:min-h-11' })}
				>
					{m.apps_view_profile()}
					<ArrowRightIcon aria-hidden="true" />
				</a>
			{/if}
		</div>

		<section class="flex flex-col gap-2" aria-labelledby="applicant-preview-ats">
			<h3 id="applicant-preview-ats" class="text-title-md text-on-surface">
				{m.apps_col_ats()}
			</h3>
			<p class="text-headline-sm text-on-surface">{a.ats_score ?? '—'}</p>
		</section>

		<section class="flex flex-col gap-2" aria-labelledby="applicant-preview-badges">
			<h3 id="applicant-preview-badges" class="text-title-md text-on-surface">
				{m.apps_col_skills()}
			</h3>
			{#if a.skill_badges.length}
				<ul class="flex flex-wrap gap-1">
					{#each a.skill_badges as b (b.id)}
						<li>
							<Badge variant="outline"
								>{b.skill.name} · {m.apps_badge_score({ score: b.score })}</Badge
							>
						</li>
					{/each}
				</ul>
			{:else}
				<p class="text-body-md text-on-surface-variant">{m.apps_no_badges()}</p>
			{/if}
		</section>

		<section class="flex flex-col gap-2" aria-labelledby="applicant-preview-letter">
			<h3 id="applicant-preview-letter" class="text-title-md text-on-surface">
				{m.apps_field_cover_letter()}
			</h3>
			<p class="text-body-md break-words whitespace-pre-line text-on-surface">
				{a.cover_letter ?? m.apps_no_cover_letter()}
			</p>
		</section>
	{:else}
		<Empty
			title={m.apps_preview_applicant_gone_title()}
			description={m.apps_preview_applicant_gone_body()}
		>
			{#snippet illustration()}<EmptyApplications />{/snippet}
		</Empty>
	{/if}
</div>
