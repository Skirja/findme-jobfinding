<script lang="ts">
	import EyeIcon from '@lucide/svelte/icons/eye';
	import type { Attachment } from 'svelte/attachments';
	import { resolve } from '$app/paths';
	import * as Avatar from '#lib/components/ui/avatar/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Checkbox } from '#lib/components/ui/checkbox/index.js';
	import * as Table from '#lib/components/ui/table/index.js';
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
	 * One applicant of the pipeline list (FR-336, FR-340): name, ATS score, skill badges, status
	 * and the "Pindahkan ke…" menu, which every row shows without scrolling the table. The
	 * applicant's cell carries what needs no column of its own: the applied date, the resume,
	 * chat and letter buttons and, without `scoreColumns` (below 1024px), the ATS score with the
	 * status, and the badges. `compact` is the list column of the ≥1280px list-detail layout (design doc §B.10):
	 * the row is the name, the ATS score with the status, and the badges; the letter, resume and
	 * chat move to the preview pane, opened by a visible "Pratinjau" button (nothing is laid over
	 * the row) or by a click on the row's own surface.
	 */
	let {
		applicant: a,
		jobId,
		area,
		compact,
		scoreColumns,
		checked,
		failed,
		current,
		busy,
		onToggle,
		onPreview,
		onMove
	}: {
		applicant: Applicant;
		jobId: string;
		area: JobArea;
		compact: boolean;
		/** The ATS score, badges and status get columns of their own (not compact, from 1024px). */
		scoreColumns: boolean;
		checked: boolean;
		failed: boolean;
		/** Shown in the preview pane. */
		current: boolean;
		busy: boolean;
		onToggle: (on: boolean) => void;
		onPreview: () => void;
		onMove: (s: TargetStatus, trigger: HTMLElement | null) => void;
	} = $props();

	const locale = getLocale();
	const name = $derived(a.user.full_name ?? m.apps_deleted_account());
	let letterOpen = $state(false);

	/**
	 * Pointer convenience of the list-detail layout: a click on the row's own surface previews
	 * it. Clicks on its links, buttons and fields keep their meaning, and so does a drag that
	 * selects text; keyboard and assistive tech use the "Pratinjau" button.
	 */
	const previewOnClick: Attachment<HTMLElement> = (row) => {
		const click = (e: MouseEvent) => {
			if (e.defaultPrevented || e.button !== 0) return;
			if (
				e.target instanceof Element &&
				e.target.closest('a, button, input, select, textarea, label, [role="checkbox"]')
			)
				return;
			if (window.getSelection()?.isCollapsed === false) return;
			onPreview();
		};
		row.addEventListener('click', click);
		return () => row.removeEventListener('click', click);
	};
</script>

{#snippet badges()}
	{#if a.skill_badges.length}
		<ul class="flex flex-wrap gap-1" aria-label={m.apps_col_skills()}>
			{#each a.skill_badges as b (b.id)}
				<li>
					<Badge variant="outline" title={m.apps_badge_score({ score: b.score })}>
						{b.skill.name} · {b.score}
					</Badge>
				</li>
			{/each}
		</ul>
	{:else}
		<span class="text-body-sm text-on-surface-variant">{m.apps_no_badges()}</span>
	{/if}
{/snippet}

{#snippet atsAndStatus()}
	<span class="flex flex-wrap items-center gap-x-2 gap-y-1">
		{@render ats()}
		<StatusBadge status={a.status} />
	</span>
{/snippet}

{#snippet ats()}
	<span class="text-body-sm text-on-surface-variant" data-testid="applicant-ats">
		{m.apps_col_ats()}:
		<span class="font-semibold text-on-surface">{a.ats_score ?? '—'}</span>
	</span>
{/snippet}

<Table.Row
	class={[
		'flex flex-col gap-2 rounded-shape-lg border border-outline-variant p-3 md:table-row md:rounded-none md:border-x-0 md:p-0',
		failed && 'bg-error-container/40',
		current && 'bg-secondary-container/40',
		compact && 'cursor-pointer'
	]}
	data-testid="applicant-row"
	data-application-id={a.id}
	data-failed={failed ? 'true' : undefined}
	data-state={checked ? 'selected' : undefined}
	{@attach compact ? previewOnClick : undefined}
>
	<Table.Cell class="p-0 md:w-12 md:p-2">
		<label class="inline-flex items-center justify-center max-sm:min-h-11 max-sm:min-w-11">
			<Checkbox
				{checked}
				onCheckedChange={(v) => onToggle(v === true)}
				aria-label={m.apps_select_one({ name })}
				data-testid="applicant-select"
			/>
		</label>
	</Table.Cell>
	<Table.Cell class="p-0 whitespace-normal md:p-2">
		<div class="flex items-start gap-3">
			<Avatar.Root class="size-10">
				{#if a.user.avatar_url}
					<Avatar.Image src={a.user.avatar_url} alt="" />
				{/if}
				<Avatar.Fallback>{a.user.full_name ? initialsOf(a.user.full_name) : '?'}</Avatar.Fallback>
			</Avatar.Root>
			<div class="flex min-w-0 flex-col gap-0.5">
				{#if a.user.full_name}
					<a
						href={resolve(localized(`/${area}/applicants/${jobId}/${a.user.id}`))}
						class="text-title-sm break-words text-on-surface hover:underline"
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
					<span
						class={['text-body-sm break-words text-on-surface-variant', compact && 'line-clamp-1']}
						>{a.user.headline}</span
					>
				{/if}
				{#if compact}
					{@render atsAndStatus()}
					<div class="pt-1">{@render badges()}</div>
				{:else}
					<span class="text-body-sm text-on-surface-variant">
						{a.user.location_city ?? m.apps_city_unknown()}
						{a.user.profile_completeness !== null
							? `· ${m.apps_completeness({ value: a.user.profile_completeness })}`
							: ''}
					</span>
					{#if !scoreColumns}
						{@render atsAndStatus()}
						<div class="pt-1">{@render badges()}</div>
					{/if}
					<span class="text-body-sm text-on-surface-variant">
						{m.apps_applied_on({ date: formatLocalDate(a.applied_at, locale) })}
					</span>
					<div class="flex flex-wrap items-center gap-2 pt-1">
						<ResumeButton applicationId={a.id} fileName={a.resume.file_name} />
						{#if area === 'employer' && a.user.full_name !== null}
							<StartChatButton recipientId={a.user.id} {jobId} />
						{/if}
						<Button
							variant="ghost"
							size="sm"
							aria-expanded={letterOpen}
							aria-controls={`letter-${a.id}`}
							onclick={() => (letterOpen = !letterOpen)}
							data-testid="cover-letter-toggle"
						>
							{letterOpen ? m.apps_letter_hide() : m.apps_letter_show()}
						</Button>
					</div>
				{/if}
			</div>
		</div>
	</Table.Cell>
	{#if scoreColumns}
		<Table.Cell class="p-0 md:p-2">{@render ats()}</Table.Cell>
		<Table.Cell class="p-0 whitespace-normal md:max-w-56 md:p-2">{@render badges()}</Table.Cell>
		<Table.Cell class="p-0 md:p-2"><StatusBadge status={a.status} /></Table.Cell>
	{/if}
	<Table.Cell class="p-0 md:p-2">
		<!-- In the list column the two buttons stack, so the column is one button wide. -->
		<div
			class={[
				'flex flex-wrap items-center gap-2 md:justify-end',
				compact && 'md:flex-col md:flex-nowrap md:items-end'
			]}
		>
			{#if compact}
				<!-- The visible label starts the accessible name (WCAG 2.5.3). -->
				<Button
					variant={current ? 'default' : 'tonal'}
					size="sm"
					aria-label={m.apps_preview_applicant_open({ name })}
					aria-controls="applicant-preview"
					aria-current={current ? 'true' : undefined}
					data-preview-id={a.id}
					onclick={onPreview}
				>
					<EyeIcon aria-hidden="true" />
					{m.apps_preview_button()}
				</Button>
			{/if}
			<ApplicantStatusMenu status={a.status} {name} disabled={busy} onChoose={onMove} />
		</div>
	</Table.Cell>
</Table.Row>
{#if !compact && letterOpen}
	<tr class="block md:table-row" id={`letter-${a.id}`}>
		<td colspan="6" class="block px-3 pb-3 md:table-cell md:px-12">
			<div
				class="rounded-shape-md bg-surface-container p-3 text-body-md break-words whitespace-pre-line"
				data-testid="cover-letter"
			>
				{a.cover_letter ?? m.apps_no_cover_letter()}
			</div>
		</td>
	</tr>
{/if}
