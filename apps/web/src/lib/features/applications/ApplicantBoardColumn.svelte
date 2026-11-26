<script lang="ts">
	import type { ResolvedPathname } from '$app/types';
	import { ErrorState, Loading } from '#lib/components/state/index.js';
	import type { JobArea } from '#lib/features/jobs-manage/types.js';
	import { m } from '#lib/paraglide/messages.js';
	import ApplicantBoardCard from './ApplicantBoardCard.svelte';
	import type { BoardMove, boardTransitions, CardTransition } from './board-motion';
	import { createApplicantsQuery } from './queries';
	import { statusLabel } from './status';
	import type { Applicant, ApplicantsFilter, ApplicationStatus, TargetStatus } from './types';

	/**
	 * One status column of the applicant board (design doc §B.10): the first page of that status
	 * under the pipeline's other filters, with its total. `moved` holds the cards the employer just
	 * moved, so a card leaves its old column and enters the new one in the same frame (crossfade)
	 * instead of waiting for both lists to refetch. A move counts only until this column has
	 * refetched after it: the refetched page and total already include it.
	 */
	let {
		status,
		jobId,
		area,
		filter,
		moved,
		busy,
		motion,
		seeAllHref,
		onMove
	}: {
		status: ApplicationStatus;
		jobId: string;
		area: JobArea;
		filter: Omit<ApplicantsFilter, 'status' | 'page'>;
		moved: Record<string, BoardMove>;
		busy: boolean;
		motion: ReturnType<typeof boardTransitions>;
		seeAllHref: ResolvedPathname;
		onMove: (a: Applicant, s: TargetStatus, trigger: HTMLElement | null) => void;
	} = $props();

	const query = createApplicantsQuery(
		() => jobId,
		() => ({ ...filter, status, page: 1 })
	);
	const headingId = $derived(`board-column-${status}`);
	// The board's shared crossfade pair, so a card leaving one column lands in another.
	const send: CardTransition = (node, params) => motion.send(node, params);
	const receive: CardTransition = (node, params) => motion.receive(node, params);

	const cards = $derived.by(() => {
		const fetched = query.data?.items ?? [];
		const ids = new Set(fetched.map((a) => a.id));
		const refetchedAt = query.dataUpdatedAt ?? 0;
		const pending = new Map(
			Object.values(moved)
				.filter((mv) => refetchedAt < mv.at)
				.map((mv) => [mv.applicant.id, mv.applicant])
		);
		const stay = fetched
			.filter((a) => (pending.get(a.id)?.status ?? status) === status)
			.map((a) => pending.get(a.id) ?? a);
		const arrived = [...pending.values()].filter((a) => a.status === status && !ids.has(a.id));
		return {
			list: [...arrived, ...stay],
			arrived: arrived.length,
			left: fetched.length - stay.length
		};
	});
	const total = $derived(
		query.data ? Math.max(0, query.data.meta.total + cards.arrived - cards.left) : null
	);
</script>

<section
	class="flex w-72 shrink-0 flex-col gap-3 rounded-shape-xl bg-surface-container-low p-3"
	aria-labelledby={headingId}
	data-testid="board-column"
	data-status={status}
	data-board-column={status}
>
	<div class="flex items-center justify-between gap-2 px-1">
		<h2 id={headingId} class="text-title-md text-on-surface">{statusLabel(status)}</h2>
		{#if total !== null}
			<span
				class="min-w-7 rounded-shape-full bg-secondary-container px-2 text-center text-label-lg text-on-secondary-container"
				aria-hidden="true">{total}</span
			>
			<span class="sr-only">{m.apps_applicants_total({ count: total })}</span>
		{/if}
	</div>

	{#if query.isPending}
		<Loading variant="card" rows={2} />
	{:else if query.isError}
		<ErrorState headingLevel={3} error={query.error} retry={() => query.refetch()} />
	{:else if cards.list.length === 0 && !total}
		<p class="px-1 py-4 text-body-md text-on-surface-variant">{m.apps_board_column_empty()}</p>
	{:else}
		<ul class="flex flex-col gap-2">
			{#each cards.list as a (a.id)}
				<li in:receive={{ key: a.id }} out:send={{ key: a.id }}>
					<ApplicantBoardCard
						applicant={a}
						{jobId}
						{area}
						{busy}
						onMove={(s, trigger) => onMove(a, s, trigger)}
					/>
				</li>
			{/each}
		</ul>
		{#if total !== null && total > cards.list.length}
			<div class="flex flex-col gap-1 px-1">
				<p class="text-body-sm text-on-surface-variant">
					{m.apps_board_shown({ shown: cards.list.length, total })}
				</p>
				<a href={seeAllHref} class="text-label-lg text-primary hover:underline">
					{m.apps_board_see_all()}
				</a>
			</div>
		{/if}
	{/if}
</section>
