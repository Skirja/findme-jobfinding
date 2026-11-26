<script lang="ts">
	import ChevronRightIcon from '@lucide/svelte/icons/chevron-right';
	import CircleCheckIcon from '@lucide/svelte/icons/circle-check';
	import FilePenIcon from '@lucide/svelte/icons/file-pen';
	import ShieldXIcon from '@lucide/svelte/icons/shield-x';
	import TicketIcon from '@lucide/svelte/icons/ticket';
	import UsersIcon from '@lucide/svelte/icons/users';
	import { resolve } from '$app/paths';
	import { ErrorState } from '#lib/components/state/index.js';
	import { Skeleton } from '#lib/components/ui/skeleton/index.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import type { ActionItem } from './model';

	/**
	 * "Perlu tindakan" (design doc §B.9, H-07): what waits for the employer, each item a link to
	 * where it is done. Nothing waiting says so in a sentence, never with the generic Empty, and
	 * only for what was checked: with `checkedJobs` it names how many active jobs that was.
	 */
	let {
		items,
		checkedJobs = null,
		pending,
		error,
		retry
	}: {
		items: ActionItem[];
		/** How many active jobs were checked for new applicants when not all of them were. */
		checkedJobs?: number | null;
		pending: boolean;
		error: unknown;
		retry: () => unknown;
	} = $props();

	const headingId = $props.id();

	const icons = {
		unreviewed: UsersIcon,
		drafts: FilePenIcon,
		quota: TicketIcon,
		verification_rejected: ShieldXIcon
	};

	function text(item: ActionItem): string {
		switch (item.kind) {
			case 'unreviewed':
				return m.employer_dash_action_unreviewed({ count: item.count });
			case 'drafts':
				return m.employer_dash_action_drafts({ count: item.count });
			case 'quota':
				return m.employer_dash_action_quota();
			default:
				return m.employer_dash_action_verification_rejected();
		}
	}
</script>

<section
	aria-labelledby={headingId}
	class="flex flex-col gap-3 rounded-shape-xl bg-surface-container-low p-4 sm:p-5"
>
	<h2 id={headingId} class="text-title-lg text-on-surface">{m.employer_dash_actions_title()}</h2>
	{#if error}
		<ErrorState headingLevel={3} {error} {retry} />
	{:else if pending}
		<div class="flex flex-col gap-2" aria-hidden="true">
			<Skeleton class="h-11 w-full" />
			<Skeleton class="h-11 w-3/4" />
		</div>
	{:else if items.length === 0}
		<p class="flex items-center gap-2 text-body-md text-on-surface-variant">
			<CircleCheckIcon class="size-5 shrink-0 text-primary" aria-hidden="true" />
			{checkedJobs === null
				? m.employer_dash_actions_none()
				: m.employer_dash_actions_none_partial({ count: checkedJobs })}
		</p>
	{:else}
		<ul class="-mx-2 flex flex-col gap-1">
			{#each items as item (item.href)}
				{@const Icon = icons[item.kind]}
				<li>
					<a
						href={resolve(localized(item.href))}
						class="state-layer flex min-h-12 items-center gap-3 rounded-shape-lg px-2 py-2 hover:rounded-shape-xl"
					>
						<span
							class="flex size-10 shrink-0 items-center justify-center rounded-shape-md bg-secondary-container text-on-secondary-container"
							aria-hidden="true"
						>
							<Icon class="size-5" />
						</span>
						<span class="flex min-w-0 flex-1 flex-col">
							<span class="text-title-sm text-on-surface">{text(item)}</span>
							{#if item.kind === 'unreviewed'}
								<span class="truncate text-body-sm text-on-surface-variant">{item.title}</span>
							{/if}
						</span>
						<ChevronRightIcon class="size-5 shrink-0 text-on-surface-variant" aria-hidden="true" />
					</a>
				</li>
			{/each}
		</ul>
	{/if}
</section>
