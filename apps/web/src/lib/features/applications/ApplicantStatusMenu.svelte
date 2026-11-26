<script lang="ts">
	import ChevronDownIcon from '@lucide/svelte/icons/chevron-down';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import { nextStatuses, statusLabel } from './status';
	import type { ApplicationStatus, TargetStatus } from './types';

	/**
	 * "Pindahkan ke…" of one applicant (FR-337, design doc §B.10): only the valid next statuses.
	 * Choosing one only asks; the owner confirms it in `StatusConfirmDialog` (H-08) and gets the
	 * trigger back so focus can return to it on Cancel. A final status shows that instead.
	 */
	let {
		status,
		name,
		disabled = false,
		onChoose
	}: {
		status: ApplicationStatus;
		name: string;
		disabled?: boolean;
		onChoose: (s: TargetStatus, trigger: HTMLElement | null) => void;
	} = $props();

	const targets = $derived(nextStatuses(status));
	let trigger = $state<HTMLButtonElement | null>(null);
</script>

{#if targets.length === 0}
	<span class="text-label-md text-on-surface-variant" data-testid="status-final"
		>{m.apps_status_final()}</span
	>
{:else}
	<DropdownMenu.Root>
		<DropdownMenu.Trigger {disabled}>
			{#snippet child({ props })}
				<!-- The visible label starts the accessible name (WCAG 2.5.3). -->
				<Button
					{...props}
					bind:ref={trigger}
					variant="outline"
					size="sm"
					aria-label={m.apps_move_to_for({ name })}
					data-testid="status-menu"
				>
					{m.apps_move_to()}
					<ChevronDownIcon aria-hidden="true" />
				</Button>
			{/snippet}
		</DropdownMenu.Trigger>
		<DropdownMenu.Content align="end">
			{#each targets as t (t)}
				<DropdownMenu.Item
					onSelect={() => onChoose(t, trigger)}
					data-testid="status-option"
					data-status={t}
					variant={t === 'rejected' ? 'destructive' : 'default'}
				>
					{statusLabel(t)}
				</DropdownMenu.Item>
			{/each}
		</DropdownMenu.Content>
	</DropdownMenu.Root>
{/if}
