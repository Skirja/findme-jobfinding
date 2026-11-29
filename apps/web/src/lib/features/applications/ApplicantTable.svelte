<script lang="ts">
	import { MediaQuery } from 'svelte/reactivity';
	import { Checkbox } from '#lib/components/ui/checkbox/index.js';
	import * as Table from '#lib/components/ui/table/index.js';
	import type { JobArea } from '#lib/features/jobs-manage/types.js';
	import { m } from '#lib/paraglide/messages.js';
	import ApplicantRow from './ApplicantRow.svelte';
	import type { Applicant, TargetStatus } from './types';

	/**
	 * The applicant list of one page (FR-336, FR-339, FR-340): a table from `md`, cards below it,
	 * with a checkbox per row and "select all on this page" for the bulk toolbar. Its columns fit
	 * the page from 768px, so "Pindahkan ke…" never needs the table scrolled sideways: the ATS
	 * score, the badges and the status get columns of their own from 1024px, and sit under the
	 * name below it. `compact` is the list column of the ≥1280px list-detail layout (the status
	 * under the name, "Pratinjau" per row).
	 */
	let {
		items,
		jobId,
		area,
		compact,
		selected,
		failed,
		previewId,
		busy,
		dimmed,
		onToggle,
		onToggleAll,
		onPreview,
		onMove
	}: {
		items: Applicant[];
		jobId: string;
		area: JobArea;
		compact: boolean;
		selected: string[];
		failed: string[];
		previewId: string;
		busy: boolean;
		/** The previous page stays on screen, dimmed, while the next one loads. */
		dimmed: boolean;
		onToggle: (id: string, on: boolean) => void;
		onToggleAll: (on: boolean) => void;
		onPreview: (a: Applicant) => void;
		onMove: (a: Applicant, s: TargetStatus, trigger: HTMLElement | null) => void;
	} = $props();

	const wide = new MediaQuery('min-width: 1024px');
	const scoreColumns = $derived(!compact && wide.current);
	const allSelected = $derived(items.length > 0 && items.every((a) => selected.includes(a.id)));
	const someSelected = $derived(!allSelected && items.some((a) => selected.includes(a.id)));
</script>

<Table.Root
	id="applicants-list"
	tabindex={-1}
	class={['block outline-none md:table', dimmed && 'opacity-60']}
	data-testid="applicants-table"
>
	<Table.Header class="hidden md:table-header-group">
		<Table.Row>
			<Table.Head class="w-12">
				<Checkbox
					checked={allSelected}
					indeterminate={someSelected}
					onCheckedChange={(v) => onToggleAll(v === true)}
					aria-label={m.apps_select_all()}
					data-select-all
					data-testid="select-all"
				/>
			</Table.Head>
			<Table.Head>{m.apps_col_applicant()}</Table.Head>
			{#if scoreColumns}
				<Table.Head>{m.apps_col_ats()}</Table.Head>
				<Table.Head>{m.apps_col_skills()}</Table.Head>
				<Table.Head>{m.apps_col_status()}</Table.Head>
			{/if}
			<Table.Head class="text-right">{m.apps_col_actions()}</Table.Head>
		</Table.Row>
	</Table.Header>
	<Table.Body
		class="flex flex-col gap-3 md:table-row-group [&_tr:last-child]:border md:[&_tr:last-child]:border-0"
	>
		<tr class="md:hidden">
			<td>
				<label class="flex min-h-11 items-center gap-2 px-1 text-body-md">
					<Checkbox
						checked={allSelected}
						indeterminate={someSelected}
						onCheckedChange={(v) => onToggleAll(v === true)}
						data-select-all
					/>
					{m.apps_select_all()}
				</label>
			</td>
		</tr>
		{#each items as a (a.id)}
			<ApplicantRow
				applicant={a}
				{jobId}
				{area}
				{compact}
				{scoreColumns}
				{busy}
				checked={selected.includes(a.id)}
				failed={failed.includes(a.id)}
				current={a.id === previewId}
				onToggle={(on) => onToggle(a.id, on)}
				onPreview={() => onPreview(a)}
				onMove={(s, trigger) => onMove(a, s, trigger)}
			/>
		{/each}
	</Table.Body>
</Table.Root>
