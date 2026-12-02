<script lang="ts">
	import { statusTone } from '#lib/design/status-tone.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { formatLocalDate } from '#lib/features/jobs-manage/labels.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { statusLabel } from './labels';
	import StudentEvidence from './StudentEvidence.svelte';
	import type { CampusStudent } from './types';

	/**
	 * The details of one affiliation request (FR-803, design doc §B.13): the student's data, the
	 * evidence inline and, while it is pending, the decision. Shown in the list-detail pane from
	 * 1280px and in a sheet below; the sheet carries the name in its own title (`showName`).
	 */
	let {
		student: s,
		showName = true,
		busy = false,
		onVerify,
		onReject
	}: {
		student: CampusStudent;
		showName?: boolean;
		busy?: boolean;
		onVerify: (s: CampusStudent) => void;
		onReject: (s: CampusStudent) => void;
	} = $props();

	const locale = getLocale();
	const evidenceHeading = $props.id();
</script>

<div class="flex flex-col gap-5">
	<div class="flex flex-col gap-2">
		{#if showName}
			<h2 class="text-headline-sm break-words text-on-surface">{s.full_name}</h2>
		{/if}
		<div class="flex flex-wrap items-center gap-2 text-body-sm text-on-surface-variant">
			<Badge variant={statusTone('affiliation', s.status)}>{statusLabel(s.status)}</Badge>
			<span>
				{m.campus_requested_at({ date: formatLocalDate(s.created_at, locale) })}
				{s.verified_at
					? `· ${m.campus_decided_at({ date: formatLocalDate(s.verified_at, locale) })}`
					: ''}
			</span>
		</div>
	</div>

	<dl class="grid grid-cols-[auto_minmax(0,1fr)] gap-x-4 gap-y-2 text-body-md">
		<dt class="text-on-surface-variant">{m.campus_student_number()}</dt>
		<dd class="break-words text-on-surface">{s.student_number}</dd>
		<dt class="text-on-surface-variant">{m.campus_academic_email()}</dt>
		<dd class="break-words text-on-surface">{s.academic_email ?? '—'}</dd>
		{#if s.rejection_reason}
			<dt class="text-on-surface-variant">{m.campus_reason()}</dt>
			<dd class="break-words text-on-surface">{s.rejection_reason}</dd>
		{/if}
	</dl>

	<section class="flex flex-col gap-2" aria-labelledby={evidenceHeading}>
		<h3 id={evidenceHeading} class="text-title-md text-on-surface">{m.campus_evidence_title()}</h3>
		{#key s.id}
			<StudentEvidence student={s} />
		{/key}
	</section>

	{#if s.status === 'pending'}
		<div class="flex flex-wrap gap-2">
			<Button class="max-sm:min-h-11" disabled={busy} onclick={() => onVerify(s)}>
				{m.campus_verify()}
			</Button>
			<Button
				variant="destructive"
				class="max-sm:min-h-11"
				disabled={busy}
				onclick={() => onReject(s)}
			>
				{m.campus_reject()}
			</Button>
		</div>
	{/if}
</div>
