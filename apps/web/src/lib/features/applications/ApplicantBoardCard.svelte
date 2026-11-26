<script lang="ts">
	import { resolve } from '$app/paths';
	import * as Avatar from '#lib/components/ui/avatar/index.js';
	import { formatLocalDate } from '#lib/features/jobs-manage/labels.js';
	import type { JobArea } from '#lib/features/jobs-manage/types.js';
	import { initialsOf } from '#lib/features/profile/form.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import ApplicantStatusMenu from './ApplicantStatusMenu.svelte';
	import type { Applicant, TargetStatus } from './types';

	/**
	 * One applicant on the board (design doc §B.10): name to the profile, headline, ATS score and
	 * the "Pindahkan ke…" menu, which is how a card changes column (no drag and drop: the menu
	 * works by keyboard and screen reader). The card itself takes focus after it moved, so focus
	 * follows it to its new column.
	 */
	let {
		applicant: a,
		jobId,
		area,
		busy,
		onMove
	}: {
		applicant: Applicant;
		jobId: string;
		area: JobArea;
		busy: boolean;
		onMove: (s: TargetStatus, trigger: HTMLElement | null) => void;
	} = $props();

	const locale = getLocale();
	const name = $derived(a.user.full_name ?? m.apps_deleted_account());
</script>

<article
	class="flex flex-col gap-2 rounded-shape-lg bg-surface-container-lowest p-3 text-on-surface shadow-e1 outline-none focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring"
	tabindex="-1"
	aria-label={name}
	data-testid="board-card"
	data-board-card={a.id}
>
	<div class="flex items-start gap-2">
		<Avatar.Root class="size-8">
			{#if a.user.avatar_url}
				<Avatar.Image src={a.user.avatar_url} alt="" />
			{/if}
			<Avatar.Fallback>{a.user.full_name ? initialsOf(a.user.full_name) : '?'}</Avatar.Fallback>
		</Avatar.Root>
		<div class="flex min-w-0 flex-col">
			{#if a.user.full_name}
				<a
					href={resolve(localized(`/${area}/applicants/${jobId}/${a.user.id}`))}
					class="text-title-sm break-words hover:underline"
					aria-label={m.apps_view_profile_of({ name })}
					data-testid="applicant-name">{name}</a
				>
			{:else}
				<span
					class="text-title-sm break-words text-on-surface-variant italic"
					data-testid="applicant-name">{name}</span
				>
			{/if}
			{#if a.user.headline}
				<span class="text-body-sm break-words text-on-surface-variant">{a.user.headline}</span>
			{/if}
		</div>
	</div>
	<p class="text-body-sm text-on-surface-variant">
		{m.apps_col_ats()}: <span class="font-semibold text-on-surface">{a.ats_score ?? '—'}</span>
		· {formatLocalDate(a.applied_at, locale)}
	</p>
	<div class="flex">
		<ApplicantStatusMenu status={a.status} {name} disabled={busy} onChoose={onMove} />
	</div>
</article>
