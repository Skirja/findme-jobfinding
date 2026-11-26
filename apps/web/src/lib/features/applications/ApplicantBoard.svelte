<script lang="ts">
	import type { ResolvedPathname } from '$app/types';
	import type { JobArea } from '#lib/features/jobs-manage/types.js';
	import { m } from '#lib/paraglide/messages.js';
	import ApplicantBoardColumn from './ApplicantBoardColumn.svelte';
	import { boardTransitions, type BoardMove } from './board-motion';
	import { STATUSES } from './status';
	import type { Applicant, ApplicantsFilter, ApplicationStatus, TargetStatus } from './types';

	/**
	 * The board view of the pipeline (`?view=board`, design doc §B.10): one column per status,
	 * scrolling sideways on narrow screens. A card moves through its "Pindahkan ke…" menu and the
	 * same confirmation as the list (H-08); there is no drag and drop, so every move works by
	 * keyboard and screen reader. The other filters (sort, skill, badge, score) still apply.
	 * The scroller is `relative`: it is then the containing block of the columns' visually
	 * hidden counts (`sr-only` is absolutely positioned), so its overflow clips them and they
	 * never widen the page (UI-13).
	 */
	let {
		jobId,
		area,
		filter,
		moved,
		busy,
		seeAllHref,
		onMove
	}: {
		jobId: string;
		area: JobArea;
		filter: Omit<ApplicantsFilter, 'status' | 'page'>;
		moved: Record<string, BoardMove>;
		busy: boolean;
		seeAllHref: (status: ApplicationStatus) => ResolvedPathname;
		onMove: (a: Applicant, s: TargetStatus, trigger: HTMLElement | null) => void;
	} = $props();

	const motion = boardTransitions();
</script>

<section
	class="relative -mx-4 overflow-x-auto px-4 pb-2 sm:mx-0 sm:px-0"
	aria-label={m.apps_board_label()}
	data-testid="applicant-board"
>
	<div class="flex w-max items-start gap-3">
		{#each STATUSES as s (s)}
			<ApplicantBoardColumn
				status={s}
				{jobId}
				{area}
				{filter}
				{moved}
				{busy}
				{motion}
				seeAllHref={seeAllHref(s)}
				{onMove}
			/>
		{/each}
	</div>
</section>
